package ask

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/tenancy"
)

// Promised times for requests (sb-agents(7), The staff works as a team; SB-8302). A role's
// responsibility may promise an answer within a number of working hours, [within: 8h], on
// top of its space's service levels (SB-4507). A request that responsibility takes is
// promised by then: the front door shows it, and the business tick tells the item's people
// (its holder, or their delegate while they are away) once at 75% of the time, and the
// holder of the role it reports to once when it is missed. Nothing is reassigned. Each
// role's share of promises kept is counted by role, never by person (LAW-44).

// The working day promises count in.
const (
	WorkStartHour = 9
	WorkEndHour   = 17
	// MaxPromiseHours is the longest promise a responsibility may make.
	MaxPromiseHours = 200
)

// AddWorkingHours is from plus n working hours (09:00 to 17:00, Monday to Friday, in zone).
func AddWorkingHours(from time.Time, n int, zone *time.Location) time.Time {
	if zone == nil {
		zone = time.UTC
	}
	t := from.In(zone)
	for n > 0 {
		day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, zone)
		start, end := day.Add(WorkStartHour*time.Hour), day.Add(WorkEndHour*time.Hour)
		switch {
		case t.Weekday() == time.Saturday || t.Weekday() == time.Sunday || !t.Before(end):
			t = day.AddDate(0, 0, 1).Add(WorkStartHour * time.Hour)
		case t.Before(start):
			t = start
		default:
			left := int(end.Sub(t) / time.Hour)
			if left == 0 {
				t = day.AddDate(0, 0, 1).Add(WorkStartHour * time.Hour)
				continue
			}
			step := min(left, n)
			t = t.Add(time.Duration(step) * time.Hour)
			n -= step
		}
	}
	return t.UTC()
}

// nudgeAt is when a promise from at to by is three quarters through, counted in working
// hours, so a promise over a weekend nudges in working time, not wall time (BUG-0042).
func nudgeAt(at, by time.Time, zone *time.Location) time.Time {
	n := 0
	for n < MaxPromiseHours && AddWorkingHours(at, n+1, zone).Before(by.Add(time.Second)) {
		n++
	}
	if n == 0 {
		return at.Add(by.Sub(at) * 3 / 4)
	}
	return AddWorkingHours(at, (n*3+3)/4, zone)
}

// promiseHours is the hours role of space name promises for a request of category; 0 when
// none of its responsibilities that take it promises any.
func (x Stewards) promiseHours(ctx context.Context, name, role, category string) int {
	_, text, found, err := x.roleMeta(ctx, name, role)
	if err != nil || !found {
		return 0
	}
	for _, r := range Responsibilities(text) {
		if r.Within > 0 && r.Takes(FromRequest, category) {
			return r.Within
		}
	}
	return 0
}

// Promises is the business tick's part for promised times (SB-8302): each open request item
// with a promise is given its time, nudges its people at 75% and climbs to its role's
// manager when missed, each once.
func (x Stewards) Promises(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	if x.Work == nil {
		return nil, nil
	}
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	var out []WorkNotice
	for _, name := range names {
		items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, name)
		if err != nil {
			return nil, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
		}
		qs, err := x.questionPromises(ctx, name, now, items)
		if err != nil {
			return nil, err
		}
		out = append(out, qs...)
		for _, w := range items {
			if w.From != FromRequest || w.Role == "" || !w.Open() {
				continue
			}
			changed := false
			if w.PromisedBy == nil {
				h := x.promiseHours(ctx, name, w.Role, w.Category)
				if h == 0 {
					continue
				}
				by := AddWorkingHours(w.At, h, x.Zone)
				w.PromisedBy, changed = &by, true
			}
			switch {
			case !now.Before(*w.PromisedBy) && !w.Climbed:
				w.Climbed, changed = true, true
				if to := x.managersOf(ctx, name, w.Role); len(to) > 0 {
					out = append(out, WorkNotice{To: to, Key: "promise-missed/" + w.ID,
						Text: fmt.Sprintf("A request to %s in %s, \"%s\", was promised by %s and is still open. It stays with the role: nothing moves it by itself.", w.Role, name, firstLine(w.Title), w.PromisedBy.Format(time.RFC3339))})
				}
			case !now.Before(nudgeAt(w.At, *w.PromisedBy, x.Zone)) && !w.Nudged:
				w.Nudged, changed = true, true
				if to := x.usersOf(ctx, x.withDelegates(ctx, name, w.Role, w.WaitsOn)); len(to) > 0 {
					out = append(out, WorkNotice{To: to, Key: "promise-near/" + w.ID,
						Text: fmt.Sprintf("A request to %s in %s, \"%s\", is promised by %s.", w.Role, name, firstLine(w.Title), w.PromisedBy.Format(time.RFC3339))})
				}
			}
			if changed {
				if err := x.Work.PutWork(ctx, w); err != nil {
					return nil, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
				}
			}
		}
	}
	return out, nil
}

// promisedQuestions are space name's requests to a role that no work item took and whose
// role promised a time (SB-8404): they keep the same clock as an agent's items.
func (x Stewards) promisedQuestions(ctx context.Context, name string, items []WorkItem) ([]StewardQuestion, error) {
	taken := map[string]bool{}
	for _, w := range items {
		if w.From == FromRequest {
			taken[w.Source] = true
		}
	}
	queue, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	var out []StewardQuestion
	for _, q := range queue {
		if q.Request != nil && q.Request.PromisedBy != nil && q.Role != nil && !taken[q.ID] {
			out = append(out, q)
		}
	}
	return out, nil
}

// questionPromises nudges a promised request's role holders (or their delegates) at 75% and
// tells the holder of the role it reports to when missed, each once (SB-8404). Nothing
// moves the question: it stays with its role.
func (x Stewards) questionPromises(ctx context.Context, name string, now time.Time, items []WorkItem) ([]WorkNotice, error) {
	qs, err := x.promisedQuestions(ctx, name, items)
	if err != nil {
		return nil, err
	}
	var out []WorkNotice
	for _, q := range qs {
		if q.Reply != nil {
			continue
		}
		r := q.Request
		by := *r.PromisedBy
		changed := false
		switch {
		case !now.Before(by) && !r.Climbed:
			r.Climbed, changed = true, true
			if to := x.managersOf(ctx, name, q.Role.Name); len(to) > 0 {
				out = append(out, WorkNotice{To: to, Key: "promise-missed/" + q.ID,
					Text: fmt.Sprintf("A request to %s in %s, \"%s\", was promised by %s and is still open. It stays with the role: nothing moves it by itself.", q.Role.Name, name, firstLine(q.Question), by.Format(time.RFC3339))})
			}
		case !now.Before(nudgeAt(q.At, by, x.Zone)) && !r.Nudged:
			r.Nudged, changed = true, true
			holders := []string{}
			if m, _, found, err := x.roleMeta(ctx, name, q.Role.Name); err == nil && found {
				holders, _, _ = x.activeHolders(ctx, m.Holders)
			}
			if to := x.usersOf(ctx, x.withDelegates(ctx, name, q.Role.Name, holders)); len(to) > 0 {
				out = append(out, WorkNotice{To: to, Key: "promise-near/" + q.ID,
					Text: fmt.Sprintf("A request to %s in %s, \"%s\", is promised by %s.", q.Role.Name, name, firstLine(q.Question), by.Format(time.RFC3339))})
			}
		}
		if changed {
			nudged, climbed := r.Nudged, r.Climbed
			if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, q.ID, func(u *StewardQuestion) error {
				if u.Request != nil {
					u.Request.Nudged, u.Request.Climbed = u.Request.Nudged || nudged, u.Request.Climbed || climbed
				}
				return nil
			}); err != nil {
				return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
			}
		}
	}
	return out, nil
}

// withDelegates are emails and, for role's stand-in whose person is away, their delegate.
func (x Stewards) withDelegates(ctx context.Context, name, role string, emails []string) []string {
	out := append([]string{}, emails...)
	if x.Work == nil || x.Away == nil {
		return out
	}
	cs, err := x.Work.StandIns(ctx, x.Agent.Tenant)
	if err != nil {
		return out
	}
	for _, c := range cs {
		if c.ID == name+"/"+role && c.Delegate != "" && !c.Cover {
			if away, err := x.Away(ctx, c.Email, x.Now()); err == nil && away {
				out = append(out, c.Delegate)
			}
		}
	}
	return out
}

// managersOf are the user ids of the active holders of the role role reports to in space
// name, or its stewards when it reports to none.
func (x Stewards) managersOf(ctx context.Context, name, role string) []string {
	m, _, found, err := x.roleMeta(ctx, name, role)
	if err == nil && found && m.ReportsTo != "" {
		if up, _, ok, err := x.roleMeta(ctx, name, m.ReportsTo); err == nil && ok {
			if active, _, err := x.activeHolders(ctx, up.Holders); err == nil && len(active) > 0 {
				return x.usersOf(ctx, active)
			}
		}
	}
	return x.usersOf(ctx, x.stewardEmails(ctx, name))
}

// PromiseLine is one role's promises in a month.
type PromiseLine struct {
	Role     string `json:"role"`
	Promised int    `json:"promised"`
	Kept     int    `json:"kept"`
	Missed   int    `json:"missed"`
	Open     int    `json:"open"`
}

// PromiseList is GET /v1/spaces/NAME/promises.
type PromiseList struct {
	Space string        `json:"space"`
	Month string        `json:"month"`
	Lines []PromiseLine `json:"lines"`
	// Commitments are this month's commitments to customers by role (SB-8502).
	Commitments []CommitmentLine `json:"commitments"`
}

// PromisesOf is space name's promises this month, by role, for its stewards.
func (x Stewards) PromisesOf(ctx context.Context, s tenancy.Scope, name string) (PromiseList, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return PromiseList{}, err
	}
	now := x.Now().UTC()
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	out := PromiseList{Space: name, Month: from.Format("2006-01"), Lines: []PromiseLine{}}
	if x.Work == nil {
		return out, nil
	}
	items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, name)
	if err != nil {
		return PromiseList{}, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	by := map[string]*PromiseLine{}
	for _, w := range items {
		if w.PromisedBy == nil || w.At.Before(from) {
			continue
		}
		l := by[w.Role]
		if l == nil {
			l = &PromiseLine{Role: w.Role}
			by[w.Role] = l
		}
		l.Promised++
		switch {
		case w.Open() && now.Before(*w.PromisedBy):
			l.Open++
		case !w.Open() && !w.Updated.After(*w.PromisedBy):
			l.Kept++
		default:
			l.Missed++
		}
	}
	qs, err := x.promisedQuestions(ctx, name, items) // SB-8404: requests no agent took count too
	if err != nil {
		return PromiseList{}, err
	}
	for _, q := range qs {
		if q.At.Before(from) {
			continue
		}
		l := by[q.Role.Name]
		if l == nil {
			l = &PromiseLine{Role: q.Role.Name}
			by[q.Role.Name] = l
		}
		l.Promised++
		switch p := *q.Request.PromisedBy; {
		case q.Reply == nil && now.Before(p):
			l.Open++
		case q.Reply != nil && !q.Reply.At.After(p):
			l.Kept++
		default:
			l.Missed++
		}
	}
	for _, l := range by {
		out.Lines = append(out.Lines, *l)
	}
	if out.Commitments, err = x.CommitmentLines(ctx, name, from, from.AddDate(0, 1, 0)); err != nil {
		return PromiseList{}, err
	}
	sort.Slice(out.Lines, func(i, j int) bool { return strings.Compare(out.Lines[i].Role, out.Lines[j].Role) < 0 })
	return out, nil
}
