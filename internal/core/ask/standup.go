package ask

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

// A stand-up for each department (sb-agents(7), The staff works as a team; SB-8301). Each
// working morning, code drafts a department's stand-up from its staff's work since the last
// working morning: items done, items waiting on a person, items past a promised time and
// acts waiting for a tap, each line naming its item. It goes to the holder of the space's
// head's role as a draft in their own queue (LAW-29): they may post it to the department's
// channel themselves, which a confidential label keeps from (LAW-32). It counts roles and
// agents' work, never ranks a person (LAW-44). sb-space(5) standup: false turns it off.

// DraftStandup is a department's daily stand-up draft.
const DraftStandup = "standup"

// StandupHour is the hour (in the cell's zone) from which the morning's stand-up is drafted.
const StandupHour = 8

// MaxStandupLines is how many lines each part of a stand-up has at most.
const MaxStandupLines = 10

// Standup is one department's stand-up.
type Standup struct {
	Space   string   `json:"space"`
	Day     string   `json:"day"`
	Done    []string `json:"done"`
	Waiting []string `json:"waiting"`
	Late    []string `json:"late"`
	Held    []string `json:"held"`
	Label   string   `json:"label,omitempty"`
}

// Text is the stand-up as a draft's text.
func (u Standup) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Stand-up for %s, %s\n\nDrafted by code from the staff's work since the last working morning.\n\n", u.Space, u.Day)
	part := func(head string, xs []string) {
		if len(xs) == 0 {
			fmt.Fprintf(&b, "## %s\n\nNone.\n\n", head)
			return
		}
		fmt.Fprintf(&b, "## %s\n\n", head)
		for _, x := range xs {
			b.WriteString("- " + x + "\n")
		}
		b.WriteString("\n")
	}
	part("Done", u.Done)
	part("Waiting on a person", u.Waiting)
	part("Past a promised time", u.Late)
	part("Acts waiting for a tap", u.Held)
	return b.String()
}

// Standups is the business tick's part for stand-ups (SB-8301): on a working morning, each
// department with a head whose role has one active holder gets today's stand-up drafted in
// that holder's queue, once.
func (x Stewards) Standups(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	zone := x.zone()
	local := now.In(zone)
	if x.Work == nil || x.Standup == nil || local.Weekday() == time.Saturday || local.Weekday() == time.Sunday || local.Hour() < StandupHour {
		return nil, nil
	}
	day := local.Format(time.DateOnly)
	since := lastWorkingMorning(local)
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return nil, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	var out []WorkNotice
	for _, name := range names {
		if !x.Standup(name) {
			continue
		}
		roles, err := x.headRoles(ctx, name)
		if err != nil {
			return nil, err
		}
		holder := ""
		for _, m := range roles {
			if !IsHead(m.Agent) {
				continue
			}
			if active, _, err := x.activeHolders(ctx, m.Holders); err == nil && len(active) == 1 {
				holder = active[0]
				break
			}
		}
		if holder == "" {
			continue
		}
		users := x.usersOf(ctx, []string{holder})
		if len(users) != 1 {
			continue
		}
		u, err := x.standup(ctx, name, day, since, now, acts)
		if err != nil {
			return nil, err
		}
		if len(u.Done)+len(u.Waiting)+len(u.Late)+len(u.Held) == 0 {
			continue
		}
		key := PersonKey(users[0])
		queue, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, key)
		if err != nil {
			return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		title := firstLine("Stand-up for " + name + ", " + day)
		dup := false
		for _, q := range queue {
			dup = dup || q.Question == title
		}
		if dup {
			continue
		}
		q := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: key, At: now.UTC(), Question: title,
			Thread: &SavedThread{Kind: DraftStandup, Text: u.Text(), Dept: name, Label: u.Label}}
		if err := x.Store.PutStewardQuestion(ctx, q); err != nil {
			return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		out = append(out, WorkNotice{To: users, Key: "standup/" + name + "/" + day, Text: "Today's stand-up for " + name + " is drafted in your queue; post it to the department's channel if you want to."})
	}
	return out, nil
}

// standup is space name's stand-up for day, from items and acts since since.
func (x Stewards) standup(ctx context.Context, name, day string, since, now time.Time, acts []AgentAct) (Standup, error) {
	u := Standup{Space: name, Day: day, Done: []string{}, Waiting: []string{}, Late: []string{}, Held: []string{}}
	items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, name)
	if err != nil {
		return u, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Updated.Before(items[j].Updated) })
	line := func(w WorkItem, what string) string {
		role := w.Role
		if role == "" {
			role = w.Head
		}
		return fmt.Sprintf("%s (%s): %s [%s]", role, w.Head, what, w.ID)
	}
	add := func(xs *[]string, s string) {
		if len(*xs) < MaxStandupLines {
			*xs = append(*xs, s)
		}
	}
	for _, w := range items {
		switch {
		case w.State == WorkDone && !w.Updated.Before(since):
			add(&u.Done, line(w, firstLine(w.Title)))
		case w.Open() && w.Question != nil:
			add(&u.Waiting, line(w, firstLine(w.Title)+" waits on its person's answer"))
		}
		if w.Open() && w.PromisedBy != nil && now.After(*w.PromisedBy) {
			add(&u.Late, line(w, firstLine(w.Title)+" was promised by "+w.PromisedBy.In(x.zone()).Format("Mon 15:04")))
		}
		if w.Result != nil && w.Result.Label != "" {
			u.Label = w.Result.Label
		}
	}
	for _, a := range acts {
		if a.Space == name && a.State == ActProposed {
			add(&u.Held, fmt.Sprintf("%s: %s waits for a tap [%s]", a.Head, a.Tool, a.ID))
		}
	}
	return u, nil
}

// lastWorkingMorning is StandupHour on the working day before local.
func lastWorkingMorning(local time.Time) time.Time {
	d := time.Date(local.Year(), local.Month(), local.Day(), StandupHour, 0, 0, 0, local.Location()).AddDate(0, 0, -1)
	for d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		d = d.AddDate(0, 0, -1)
	}
	return d
}
