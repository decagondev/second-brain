package ask

import (
	"context"
	"fmt"
	"strings"
	"time"

	"example.com/second-brain/internal/core/tenancy"
)

// Is the system running? (sb-departments(7), Prove it runs; SB-7104): for a space and the
// teams under it, how much of its operating system ran over the last quarter, each part a
// share with its counts, computed by code from the records and the queue. Nothing names a
// person, and no part counts what anyone answered or wrote.

// The parts, in order.
const (
	OpMetrics    = "metrics with an owner and a target"
	OpKeyResults = "goals with key results"
	OpTraced     = "goals that trace to the plan"
	OpMeetings   = "meeting agendas published"
	OpIssues     = "issues solved"
	OpProcedures = "scheduled procedures started"
	OpRoles      = "roles filled"
	OpRisks      = "risks reviewed on time"
	OpControls   = "controls met"
	OpHealth     = "health check answered"
)

// OperatingPart is one part of a space's operating system over the quarter.
type OperatingPart struct {
	Part  string  `json:"part"`
	Count int     `json:"count"`
	Total int     `json:"total"`
	Share float64 `json:"share"` // percent
}

// OperatingRow is one space's parts; a part with nothing to count is left out.
type OperatingRow struct {
	Space string          `json:"space"`
	Parts []OperatingPart `json:"parts"`
}

// OperatingResponse is GET /v1/spaces/NAME/operating: the space, then each team under it the
// reader is a member of.
type OperatingResponse struct {
	Space string         `json:"space"`
	From  string         `json:"from"`
	Rows  []OperatingRow `json:"rows"`
}

// OperatingDays is how far back the operating view counts.
const OperatingDays = 91

// Operating is space name's operating view for one of its members (SB-7104).
func (x Stewards) Operating(ctx context.Context, s tenancy.Scope, name string) (OperatingResponse, error) {
	if err := x.member(ctx, s, name); err != nil {
		return OperatingResponse{}, err
	}
	now := x.Now()
	out := OperatingResponse{Space: name, From: now.AddDate(0, 0, -OperatingDays).UTC().Format("2006-01-02"), Rows: []OperatingRow{}}
	for _, sp := range x.branchOf(ctx, s, name, true) {
		parts, err := x.OperatingParts(ctx, sp, now)
		if err != nil {
			return out, err
		}
		out.Rows = append(out.Rows, OperatingRow{Space: sp, Parts: parts})
	}
	return out, nil
}

// OperatingParts are space name's parts at now, counted from its records (unchecked:
// counts only) and its queue.
func (x Stewards) OperatingParts(ctx context.Context, name string, now time.Time) ([]OperatingPart, error) {
	since := now.AddDate(0, 0, -OperatingDays)
	var out []OperatingPart
	add := func(part string, n, all int) {
		if all > 0 {
			out = append(out, OperatingPart{Part: part, Count: n, Total: all, Share: percentOf(n, all)})
		}
	}
	recs := map[string][]record{}
	for _, typ := range []string{RecordMetric, RecordGoal, RecordRole, RecordRisk, RecordControl} {
		rs, err := x.candidates(ctx, []string{name}, typ)
		if err != nil {
			return nil, err
		}
		recs[typ] = rs
	}
	n := 0
	for _, r := range recs[RecordMetric] {
		if _, problems, _ := ParseMetric(r.c.Text); len(problems) == 0 {
			n++
		}
	}
	add(OpMetrics, n, len(recs[RecordMetric]))
	kr, traced := 0, 0
	for _, r := range recs[RecordGoal] {
		if strings.TrimSpace(r.fm["key_results"]) != "" {
			kr++
		}
		if strings.TrimSpace(r.fm["supports"]) != "" {
			traced++
		}
	}
	add(OpKeyResults, kr, len(recs[RecordGoal]))
	add(OpTraced, traced, len(recs[RecordGoal]))
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	agendas, published, raised, solved, offers, started := 0, 0, 0, 0, 0, 0
	for _, q := range qs {
		if q.At.Before(since) {
			continue
		}
		switch {
		case q.Thread != nil && q.Thread.Kind == DraftMeeting:
			agendas++
			if q.Reply != nil && q.Reply.Note != "" {
				published++
			}
		case q.Issue != nil:
			raised++
			if q.Issue.Solved != nil {
				solved++
			}
		case q.Offer != nil:
			offers++
			if q.Offer.Run != "" {
				started++
			}
		}
	}
	add(OpMeetings, published, agendas)
	add(OpIssues, solved, raised)
	add(OpProcedures, started, offers)
	filled := 0
	for _, r := range recs[RecordRole] {
		m, ok := ParseRole(r.c.Text, r.c.SourceID)
		if !ok {
			continue
		}
		active, _, err := x.activeHolders(ctx, m.Holders)
		if err != nil {
			return nil, err
		}
		if len(active) > 0 {
			filled++
		}
	}
	add(OpRoles, filled, len(recs[RecordRole]))
	today := now.Format("2006-01-02")
	onTime, dated := 0, 0
	for _, r := range recs[RecordRisk] {
		if d := strings.TrimSpace(r.fm["review_by"]); d != "" {
			dated++
			if d >= today {
				onTime++
			}
		}
	}
	add(OpRisks, onTime, dated)
	met, controls := 0, 0
	for _, r := range recs[RecordControl] {
		m, problems, _ := ParseControl(r.c.Text)
		if len(problems) > 0 {
			continue
		}
		controls++
		st, err := x.controlStatus(ctx, r, m, now)
		if err != nil {
			return nil, err
		}
		if st.Status == ControlMet {
			met++
		}
	}
	add(OpControls, met, controls)
	if x.Health != nil && x.HealthOn != nil && x.HealthOn(name) && x.Members != nil {
		rs, err := x.Health.HealthRounds(ctx, x.Agent.Tenant, SpaceKey(name))
		if err != nil {
			return nil, fmt.Errorf("%w: health: %v", ErrUnavailable, err)
		}
		members, err := x.Members(ctx, SpaceKey(name))
		if err == nil && len(rs) > 0 {
			add(OpHealth, len(rs[len(rs)-1].Answered), len(members))
		}
	}
	return out, nil
}

// Fallen are the parts below half, for the admin's week: counts only.
func Fallen(parts []OperatingPart) int {
	n := 0
	for _, p := range parts {
		if p.Share < 50 {
			n++
		}
	}
	return n
}
