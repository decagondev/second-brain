package ask

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"example.com/second-brain/internal/core/tenancy"
)

// Growing the staff (sb-agents(7), The staff works as a team; SB-8304, SB-8305).
//
// A business case before a hire: when a hiring is proposed, code forecasts what the agent
// will cost and save in a month from the role's last 30 days of work, its model spend and
// the minutes its procedures declare, with the evidence. When its probation ends, the books
// (SB-7705) are set against it, and a saving under half the forecast is told to who decided.
//
// Staff a new department: a steward proposes several roles' agents at once, one batch, and
// the space's decider decides it once. Each hiring is still its own, with its own pack,
// knowledge check and probation; one whose checklist doesn't pass is left out without
// holding the rest.

// CaseDays is how far back a business case looks.
const CaseDays = 30

// BusinessCase is a hiring's forecast, by code.
type BusinessCase struct {
	Items       int      `json:"items_a_month"`
	CostUSD     float64  `json:"forecast_cost_usd"`
	Minutes     int      `json:"forecast_minutes_saved"`
	Evidence    []string `json:"evidence"`
	ActualUSD   *float64 `json:"actual_cost_usd,omitempty"`
	ActualMins  *int     `json:"actual_minutes_saved,omitempty"`
	ShortOfCase bool     `json:"short_of_case,omitempty"`
}

// businessCase forecasts a month of role's work in space name for its agent.
func (x Stewards) businessCase(ctx context.Context, name, role string) (*BusinessCase, error) {
	bc := &BusinessCase{Evidence: []string{}}
	if x.Work == nil {
		return bc, nil
	}
	items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, name)
	if err != nil {
		return nil, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	from := x.Now().UTC().AddDate(0, 0, -CaseDays)
	cost, costed := 0.0, 0
	minutes := map[string]int{}
	for _, w := range items {
		if w.Role != role || w.At.Before(from) {
			continue
		}
		bc.Items++
		if w.CostUSD > 0 {
			cost += w.CostUSD
			costed++
		}
		if w.Procedure != "" {
			m, ok := minutes[w.Procedure]
			if !ok {
				m = x.procedureMinutes(ctx, name, w.Procedure)
				minutes[w.Procedure] = m
			}
			bc.Minutes += m
		}
	}
	if costed > 0 {
		bc.CostUSD = roundCents(cost / float64(costed) * float64(bc.Items))
		bc.Evidence = append(bc.Evidence, fmt.Sprintf("%d items for the role in the last %d days, %d of them with a model spend averaging $%.2f", bc.Items, CaseDays, costed, cost/float64(costed)))
	} else {
		bc.Evidence = append(bc.Evidence, fmt.Sprintf("%d items for the role in the last %d days, none with a model spend yet", bc.Items, CaseDays))
	}
	if bc.Minutes > 0 {
		bc.Evidence = append(bc.Evidence, fmt.Sprintf("%d minutes from the minutes: its procedures declare", bc.Minutes))
	} else {
		bc.Evidence = append(bc.Evidence, "no procedure it ran declares minutes:, so no minutes are forecast")
	}
	return bc, nil
}

func roundCents(v float64) float64 { return float64(int(v*100+0.5)) / 100 }

// errorsIsAny says whether err is any of targets.
func errorsIsAny(err error, targets ...error) bool {
	for _, t := range targets {
		if errors.Is(err, t) {
			return true
		}
	}
	return false
}

// caseAtProbationEnd sets h's case against its books since it was decided, and says whether
// the saving fell under half the forecast.
func (x Stewards) caseAtProbationEnd(ctx context.Context, h *Hire, now time.Time) (bool, error) {
	if h.Case == nil || h.Decided == nil {
		return false, nil
	}
	rows, err := x.staffRows(ctx, *h.Decided, now)
	if err != nil {
		return false, err
	}
	cost, mins := 0.0, 0
	for _, r := range rows {
		if r.Space == h.Space && r.Agent == h.Agent {
			cost += r.CostUSD
			mins += r.Minutes
		}
	}
	cost = roundCents(cost)
	h.Case.ActualUSD, h.Case.ActualMins = &cost, &mins
	h.Case.ShortOfCase = h.Case.Minutes > 0 && mins*2 < h.Case.Minutes
	return h.Case.ShortOfCase, nil
}

// BatchHire is one role and agent of a batch.
type BatchHire struct {
	Role  string `json:"role"`
	Agent string `json:"agent"`
}

// BatchRequest is POST /v1/spaces/NAME/hires/batch.
type BatchRequest struct {
	Hires []BatchHire `json:"hires"`
}

// MaxBatch is how many roles a batch takes.
const MaxBatch = 20

// BatchResponse is a batch proposed or decided.
type BatchResponse struct {
	Batch   string    `json:"batch"`
	Hires   []Hire    `json:"hires"`
	LeftOut []LeftOut `json:"left_out"`
}

// LeftOut is a hiring of a batch that wasn't hired, and why.
type LeftOut struct {
	Role string `json:"role"`
	Why  string `json:"why"`
}

// ProposeBatch is a steward of space name proposing several hirings at once (SB-8305).
func (x Stewards) ProposeBatch(ctx context.Context, s tenancy.Scope, name string, req BatchRequest) (BatchResponse, error) {
	if len(req.Hires) == 0 || len(req.Hires) > MaxBatch {
		return BatchResponse{}, fmt.Errorf("%w: a batch is 1 to %d roles", ErrInvalid, MaxBatch)
	}
	out := BatchResponse{Batch: x.NewID("hb_"), Hires: []Hire{}, LeftOut: []LeftOut{}}
	for _, b := range req.Hires {
		h, err := x.ProposeHire(ctx, s, name, b.Role, b.Agent)
		if err != nil {
			if errorsIsAny(err, ErrNotSteward, ErrUnavailable) {
				return BatchResponse{}, err
			}
			out.LeftOut = append(out.LeftOut, LeftOut{Role: b.Role, Why: firstLine(err.Error())})
			continue
		}
		h.Batch = out.Batch
		if h.Replay, err = x.replaySummary(ctx, name, ReplayChange{Kind: ChangeHire, Role: b.Role}); err != nil {
			return BatchResponse{}, err
		}
		if err := x.Work.PutHire(ctx, h); err != nil {
			return BatchResponse{}, fmt.Errorf("%w: hires: %v", ErrUnavailable, err)
		}
		out.Hires = append(out.Hires, h)
	}
	return out, nil
}

// DecideBatch is the space's decider deciding a batch once: each proposed hiring of it whose
// checklist passes is decided yes; the rest are left out, still proposed.
func (x Stewards) DecideBatch(ctx context.Context, s tenancy.Scope, name, batch string) (BatchResponse, error) {
	hs, err := x.hires(ctx)
	if err != nil {
		return BatchResponse{}, err
	}
	out := BatchResponse{Batch: batch, Hires: []Hire{}, LeftOut: []LeftOut{}}
	found := false
	for _, h := range hs {
		if h.Batch == batch && h.Space == name && h.State == HireProposed && h.Replay == nil {
			return BatchResponse{}, fmt.Errorf("%w: %s's hire has no replay: propose the batch again (SB-8604)", ErrInvalid, h.Role)
		}
	}
	for _, h := range hs {
		if h.Batch != batch || h.Space != name || h.State != HireProposed {
			continue
		}
		found = true
		d, err := x.DecideHire(ctx, s, name, h.ID, true)
		switch {
		case err == nil:
			out.Hires = append(out.Hires, d)
		case errorsIsAny(err, ErrNotSteward, ErrNotMember, ErrUnavailable):
			return BatchResponse{}, err
		default:
			out.LeftOut = append(out.LeftOut, LeftOut{Role: h.Role, Why: firstLine(err.Error())})
		}
	}
	if !found {
		return BatchResponse{}, ErrNotFound
	}
	return out, nil
}

// Staff a department from its template (sb-agents(7), The team on one page; SB-8405). A
// steward starts a batch (SB-8305) from the space's department template (SB-7106): each of
// its roles that names no agent yet is matched by code to the template's job (SB-7501) whose
// words share the most with the role's description and duties. The steward takes out what
// they don't want and proposes the rest; one decision decides them, and each agent still
// passes its own induction pack, knowledge check and probation.

// TemplateBatch is GET /v1/spaces/NAME/hires/template.
type TemplateBatch struct {
	Space    string      `json:"space"`
	Template string      `json:"template"`
	Hires    []BatchHire `json:"hires"`
	Why      []string    `json:"why"`    // for each hire, what its job does
	Unused   []string    `json:"unused"` // the template's jobs no role matched
	Method   string      `json:"method"`
}

// TemplateMethod is how a template batch is matched.
const TemplateMethod = "each role naming no agent, matched to the department template's job whose words share the most with the role's description and duties; a job matches one role at most"

// TemplateBatchOf is space name's batch from its template, for its stewards.
func (x Stewards) TemplateBatchOf(ctx context.Context, s tenancy.Scope, name string) (TemplateBatch, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return TemplateBatch{}, err
	}
	out := TemplateBatch{Space: name, Hires: []BatchHire{}, Why: []string{}, Unused: []string{}, Method: TemplateMethod}
	if x.Agent.SpaceOf != nil {
		if sp, found, err := x.Agent.SpaceOf(ctx, SpaceKey(name)); err == nil && found {
			out.Template = sp.Template
		}
	}
	var jobs []Job
	for _, j := range JobCatalog {
		if j.Template == out.Template && out.Template != "" {
			jobs = append(jobs, j)
		}
	}
	cand, err := x.candidates(ctx, []string{name}, RecordRole)
	if err != nil {
		return TemplateBatch{}, err
	}
	type match struct {
		role, job string
		score     float64
	}
	var ms []match
	seen := map[string]bool{}
	for _, r := range cand {
		m, ok := ParseRole(r.c.Text, r.c.SourceID)
		if !ok || m.Agent != "" || seen[m.Name] {
			continue
		}
		seen[m.Name] = true
		for _, j := range jobs {
			if sc := wordShare(r.c.Text, j.Does); sc > 0 {
				ms = append(ms, match{m.Name, j.Name, sc})
			}
		}
	}
	sort.Slice(ms, func(i, j int) bool {
		if ms[i].score != ms[j].score {
			return ms[i].score > ms[j].score
		}
		return ms[i].role+"/"+ms[i].job < ms[j].role+"/"+ms[j].job
	})
	roleUsed, jobUsed := map[string]bool{}, map[string]bool{}
	for _, m := range ms {
		if roleUsed[m.role] || jobUsed[m.job] || len(out.Hires) == MaxBatch {
			continue
		}
		roleUsed[m.role], jobUsed[m.job] = true, true
		j, _ := JobOf(m.job)
		out.Hires = append(out.Hires, BatchHire{Role: m.role, Agent: m.job})
		out.Why = append(out.Why, j.Does)
	}
	for _, j := range jobs {
		if !jobUsed[j.Name] {
			out.Unused = append(out.Unused, j.Name)
		}
	}
	return out, nil
}
