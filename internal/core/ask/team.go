package ask

import (
	"context"
	"fmt"
	"sort"
	"time"

	"example.com/second-brain/internal/core/tenancy"
)

// The team on the operator's morning (sb-agents(7), The team on one page; SB-8403). The
// operator's morning (SB-7305) gains the staff as a team: each department's stand-up as
// counts (SB-8301), promises near and missed by role (SB-8302, SB-8404), the longest waits
// (SB-8303, SB-8406) and the roles whose agents had nothing to go on this month (SB-8205).
// Everything is a count by department or role: nothing names a person (LAW-44), and a
// wait in a space the operator isn't a member of is counts only (LAW-35).

// BriefTeam is the Team part of the operator's morning.
type BriefTeam struct {
	Standups []TeamStandup `json:"standups"`
	Promises []TeamPromise `json:"promises"`
	Waits    []FlowLine    `json:"waits"`
	Steps    []FlowStep    `json:"steps"`
	Missing  []TeamMissing `json:"missing"`
}

// TeamStandup is one department's stand-up since the last working morning, as counts.
type TeamStandup struct {
	Space   string `json:"space"`
	Done    int    `json:"done"`
	Waiting int    `json:"waiting"`
	Late    int    `json:"late"`
	Held    int    `json:"held"`
}

// TeamPromise is one role's open promises near their time (past 75%) and missed.
type TeamPromise struct {
	Space  string `json:"space"`
	Role   string `json:"role"`
	Near   int    `json:"near"`
	Missed int    `json:"missed"`
}

// TeamMissing is one role's count this month of what its agents had nothing to go on.
type TeamMissing struct {
	Space string `json:"space"`
	Role  string `json:"role"`
	Total int    `json:"total"`
}

// MaxTeamWaits is how many of the longest waits the morning shows.
const MaxTeamWaits = 3

// team is the Team part for operator s at now, from every space's items.
func (l Legwork) team(ctx context.Context, s tenancy.Scope, now time.Time, items []WorkItem) (*BriefTeam, error) {
	x := l.Stewards
	out := &BriefTeam{Standups: []TeamStandup{}, Promises: []TeamPromise{}, Waits: []FlowLine{}, Steps: []FlowStep{}, Missing: []TeamMissing{}}
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	acts, err := x.Work.ActsIn(ctx, l.Agent.Tenant, "")
	if err != nil {
		return nil, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	local := now.In(x.zone())
	since := lastWorkingMorning(local)
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	for _, name := range names {
		u, err := x.standup(ctx, name, local.Format(time.DateOnly), since, now, acts)
		if err != nil {
			return nil, err
		}
		if n := len(u.Done) + len(u.Waiting) + len(u.Late) + len(u.Held); n > 0 {
			out.Standups = append(out.Standups, TeamStandup{Space: name, Done: len(u.Done), Waiting: len(u.Waiting), Late: len(u.Late), Held: len(u.Held)})
		}
		var mine []WorkItem
		for _, w := range items {
			if w.Space == name {
				mine = append(mine, w)
			}
		}
		by := map[string]*TeamPromise{}
		count := func(role string, at, promised time.Time) {
			if promised.Sub(at) <= 0 {
				return
			}
			p := by[role]
			if p == nil {
				p = &TeamPromise{Space: name, Role: role}
				by[role] = p
			}
			switch {
			case !now.Before(promised):
				p.Missed++
			case now.Sub(at) >= promised.Sub(at)*3/4:
				p.Near++
			}
		}
		for _, w := range mine {
			if w.Open() && w.PromisedBy != nil {
				count(w.Role, w.At, *w.PromisedBy)
			}
		}
		qs, err := x.promisedQuestions(ctx, name, mine)
		if err != nil {
			return nil, err
		}
		for _, q := range qs {
			if q.Reply == nil {
				count(q.Role.Name, q.At, *q.Request.PromisedBy)
			}
		}
		for _, p := range by {
			if p.Near+p.Missed > 0 {
				out.Promises = append(out.Promises, *p)
			}
		}
		lines, err := x.missing(ctx, name, month, now)
		if err != nil {
			return nil, err
		}
		roles := map[string]int{}
		for _, m := range lines {
			roles[m.Role] += m.Total
		}
		for r, n := range roles {
			if n > 0 {
				out.Missing = append(out.Missing, TeamMissing{Space: name, Role: r, Total: n})
			}
		}
	}
	sort.Slice(out.Promises, func(i, j int) bool {
		if out.Promises[i].Missed != out.Promises[j].Missed {
			return out.Promises[i].Missed > out.Promises[j].Missed
		}
		return out.Promises[i].Space+"/"+out.Promises[i].Role < out.Promises[j].Space+"/"+out.Promises[j].Role
	})
	sort.Slice(out.Missing, func(i, j int) bool {
		if out.Missing[i].Total != out.Missing[j].Total {
			return out.Missing[i].Total > out.Missing[j].Total
		}
		return out.Missing[i].Space+"/"+out.Missing[i].Role < out.Missing[j].Space+"/"+out.Missing[j].Role
	})
	if l.isOperator(ctx, s) {
		f, err := l.Flow(ctx, s)
		if err != nil {
			return nil, err
		}
		out.Waits = f.Lines
		if len(out.Waits) > MaxTeamWaits {
			out.Waits = out.Waits[:MaxTeamWaits]
		}
		out.Steps = f.Steps
		if len(out.Steps) > MaxTeamWaits {
			out.Steps = out.Steps[:MaxTeamWaits]
		}
	}
	return out, nil
}
