package ask

import (
	"context"
	"fmt"
	"time"

	"example.com/second-brain/internal/core/tenancy"
)

// How ready each role is (sb-agents(7), Proven, and what's missing; SB-8207): code shows,
// for a role, whether the brain holds what an agent needs to do its job: its duties covered
// by something written down, its procedures that passed their gate, the sources of its
// induction pack that are stale, what its agents had nothing to go on this month, and its
// agent's last knowledge check. Each count comes with the evidence behind it, as the reader
// may see it. It measures the role, never whoever holds it (LAW-44).

// Readiness is GET /v1/spaces/NAME/roles/ROLE/readiness.
type Readiness struct {
	Space      string          `json:"space"`
	Role       string          `json:"role"`
	Agent      string          `json:"agent,omitempty"`
	Duties     int             `json:"duties"`
	Covered    int             `json:"duties_covered"`
	Procedures int             `json:"procedures"`
	Gated      int             `json:"procedures_passed"`
	Stale      int             `json:"stale_sources"`
	Hidden     int             `json:"hidden"`
	Missing    int             `json:"missing_this_month"`
	Knowledge  *ReadinessCheck `json:"knowledge,omitempty"`
	Evidence   []string        `json:"evidence"`
	Method     string          `json:"method"`
}

// ReadinessCheck is a role's agent's last knowledge check.
type ReadinessCheck struct {
	Passed int        `json:"passed"`
	Of     int        `json:"of"`
	At     *time.Time `json:"at,omitempty"`
}

// ReadinessMethod is how readiness is worked out.
const ReadinessMethod = "duties covered are those with a procedure or a way written down; procedures passed are those whose gate passed (an agent may run them); stale sources are those of its induction pack past review, superseded or retired; missing counts this month's acts with nothing to go on, acts held by stale sources and questions to a person; the knowledge check is its agent's last"

// RoleReadiness is role's readiness in space name, for a member.
func (x Stewards) RoleReadiness(ctx context.Context, s tenancy.Scope, name, role string) (Readiness, error) {
	if err := x.member(ctx, s, name); err != nil {
		return Readiness{}, err
	}
	m, _, found, err := x.roleMeta(ctx, name, role)
	if err != nil {
		return Readiness{}, err
	}
	if !found {
		return Readiness{}, ErrNotFound
	}
	out := Readiness{Space: name, Role: role, Agent: m.Agent, Evidence: []string{}, Method: ReadinessMethod}
	lines, err := x.coverage(ctx, name, m)
	if err != nil {
		return Readiness{}, err
	}
	for _, l := range lines {
		out.Duties++
		if !l.Gap {
			out.Covered++
		}
		if l.Procedure != "" {
			out.Procedures++
		}
		switch {
		case l.Gap:
			out.Evidence = append(out.Evidence, l.Text+": nothing written down says how")
		case l.Covered == CoverAgent:
			out.Gated++
			out.Evidence = append(out.Evidence, l.Text+": procedure "+l.Procedure+" passed its gate")
		case l.Procedure != "":
			out.Evidence = append(out.Evidence, l.Text+": procedure "+l.Procedure+" hasn't passed its gate")
		default:
			out.Evidence = append(out.Evidence, l.Text+": "+l.Covered)
		}
	}
	pack, err := x.Induction(ctx, s, name, role)
	if err != nil {
		return Readiness{}, err
	}
	out.Hidden = pack.Hidden
	for _, l := range pack.Lines {
		if l.Stale != "" {
			out.Stale++
			out.Evidence = append(out.Evidence, l.Title+": "+l.Stale)
		}
	}
	now := x.Now().UTC()
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	ms, err := x.missing(ctx, name, from, from.AddDate(0, 1, 0))
	if err != nil {
		return Readiness{}, err
	}
	for _, l := range ms {
		if l.Role == role {
			out.Missing += l.Total
			out.Evidence = append(out.Evidence, fmt.Sprintf("%s: its agents had nothing to go on %d times this month", l.Duty, l.Total))
		}
	}
	if m.Agent != "" {
		if h, err := x.hiredFor(ctx, name, role, m.Agent); err == nil && h != nil && h.Knowledge != nil && h.Knowledge.At != nil {
			out.Knowledge = &ReadinessCheck{Passed: h.Knowledge.Passed, Of: h.Knowledge.Of, At: h.Knowledge.At}
		}
	}
	return out, nil
}
