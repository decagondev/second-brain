package ask

import (
	"context"
	"sort"

	"example.com/second-brain/internal/core/tenancy"
)

// The AI staff on the org chart (sb-departments(7), Roles and the accountability chart;
// SB-7506): each role's agent shows beside its holder, marked as AI (LAW-28), with its level
// for each action, its status and its owner. Whom it stands in for is shown only to the
// space's stewards; who's who says what each agent does there, from its role's coverage.

// The statuses of a role's agent.
const (
	StaffWorking   = "working"
	StaffProbation = "probation"
	StaffCovering  = "covering"
	StaffPaused    = "paused"
	StaffRetired   = "retired"
	StaffStopped   = "not_working"
)

// RoleAgent is a role's agent on the chart.
type RoleAgent struct {
	Name   string         `json:"name"`
	Mark   string         `json:"mark"` // always "AI" (LAW-28)
	Status string         `json:"status"`
	Why    string         `json:"why,omitempty"` // why it isn't working
	Levels map[string]int `json:"levels"`
	Owner  string         `json:"owner,omitempty"`
	Does   string         `json:"does,omitempty"`
	// StandsIn is the person it works as, for the space's stewards only.
	StandsIn string `json:"stands_in,omitempty"`
	// Coverage counts its role's responsibilities by who does them (SB-7502).
	Coverage map[string]int `json:"coverage,omitempty"`
	// Hirable is, for the space's stewards only, an agent with no decided hiring that may be
	// proposed from the chart (SB-8101): a head in its window or a job agent not yet hired.
	Hirable bool `json:"hirable,omitempty"`
}

// MarkAI is the mark every agent carries on the chart (LAW-28).
const MarkAI = "AI"

// roleAgent is role m's agent in space name as s sees it on the chart.
func (x Stewards) roleAgent(ctx context.Context, name string, m RoleMeta, steward bool) (*RoleAgent, error) {
	if m.Agent == "" {
		return nil, nil
	}
	ra := &RoleAgent{Name: m.Agent, Mark: MarkAI, Levels: map[string]int{}, Owner: AgentOwner(m.Agent)}
	if j, ok := JobOf(m.Agent); ok {
		ra.Does = j.Does
	} else if IsHead(m.Agent) {
		ra.Does = "the head of the department: triages its work, runs its procedures and routes work to its team"
	} else if m.Agent == AgentJob {
		ra.Does = "works from this role's job description"
	}
	h, why, err := x.headOf(ctx, name, m, true)
	if err != nil {
		return nil, err
	}
	hire, err := x.hiredFor(ctx, name, m.Name, m.Agent)
	if err != nil {
		return nil, err
	}
	switch {
	case why == WhyHeadPaused:
		ra.Status = StaffPaused
	case why == WhyNotHired && x.retiredFrom(ctx, name, m.Name, m.Agent):
		ra.Status = StaffRetired
	case why != "":
		ra.Status, ra.Why = StaffStopped, why
	case h.Covering:
		ra.Status = StaffCovering
	case hire != nil && hire.OnProbation(x.Now()):
		ra.Status = StaffProbation
	default:
		ra.Status = StaffWorking
	}
	if steward && why == "" {
		ra.StandsIn = h.Email
	}
	if steward && hire == nil && ra.Status != StaffRetired && ra.Status != StaffPaused {
		ra.Hirable = true // SB-8101
	}
	if x.Work != nil {
		as, err := x.Work.Autonomies(ctx, x.Agent.Tenant)
		if err != nil {
			return nil, err
		}
		probation := ra.Status == StaffProbation
		for _, a := range as {
			if a.Space == name && a.Head == m.Agent {
				lv := a.Level
				switch {
				case probation:
					lv = 0
				case h.Covering && lv > 1:
					lv = 1
				}
				ra.Levels[a.Action] = lv
			}
		}
	}
	if cov, err := x.coverage(ctx, name, m); err == nil && len(cov) > 0 {
		ra.Coverage = map[string]int{}
		for _, c := range cov {
			ra.Coverage[c.Covered]++
		}
	}
	return ra, nil
}

// retiredFrom says whether agent's last hiring onto role in space name was retired.
func (x Stewards) retiredFrom(ctx context.Context, name, role, agent string) bool {
	hs, err := x.hires(ctx)
	if err != nil {
		return false
	}
	last := ""
	for _, h := range hs {
		if h.Space == name && h.Role == role && h.Agent == agent && h.State != HireProposed {
			last = h.State
		}
	}
	return last == HireRetired
}

// StaffLine is one agent on a space's who's who: the role it works in and what it does.
type StaffLine struct {
	Role   string `json:"role"`
	Agent  string `json:"agent"`
	Mark   string `json:"mark"`
	Status string `json:"status"`
	Does   string `json:"does,omitempty"`
}

// staffLines are space name's agents for who's who, from the roles s can open.
func (x Stewards) staffLines(ctx context.Context, s tenancy.Scope, name string) ([]StaffLine, error) {
	recs, _, err := x.records(ctx, s, name, RecordRole, false)
	if err != nil {
		return nil, err
	}
	_, _, notSteward := x.steward(ctx, s, name)
	out := []StaffLine{}
	for _, r := range recs {
		m, ok := ParseRole(r.c.Text, r.c.SourceID)
		if !ok || m.Agent == "" {
			continue
		}
		ra, err := x.roleAgent(ctx, name, m, notSteward == nil)
		if err != nil {
			return nil, err
		}
		out = append(out, StaffLine{Role: m.Name, Agent: ra.Name, Mark: ra.Mark, Status: ra.Status, Does: ra.Does})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Role < out[j].Role })
	return out, nil
}
