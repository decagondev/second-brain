package ask

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/budget"
	"example.com/second-brain/internal/core/policy"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/prompts"
	"example.com/second-brain/internal/core/spaces"
	"example.com/second-brain/internal/core/tenancy"
)

// The orchestrator (sb-agents(7), The orchestrator; SB-7301, SB-7303, LAW-38): an operator
// or a member of a restricted executive space gives chief-of-staff an instruction; it plans
// at most 10 work items for the heads that work now, from the instruction alone, and nothing
// runs until the operator presses Run. Each item goes to its head as a work item from the
// orchestrator, done as that head's person; the report brings back each item's cited result
// only where the operator can open every cite. The orchestrator never reads a department's
// documents, and delegation stops at the heads (two levels, one handoff, SB-7304).

// AgentChief is the orchestrator.
const AgentChief = "chief-of-staff"

// Orchestrator limits.
const (
	MaxWorkItems           = 10
	MaxOrchInstruction     = 1000
	DefaultOrchestratorUSD = 10.0
	PlanDueDays            = 2 // an item's due date, in working days, when the plan gives none
)

// The states of a plan.
const (
	PlanPlanned = "planned"
	PlanRunning = "running"
	PlanDone    = "done"
	PlanStopped = "stopped"
)

// WorkPlan is an orchestrator's plan, kept for its operator.
type WorkPlan struct {
	ID          string         `json:"id"`
	Tenant      string         `json:"tenant"`
	Owner       string         `json:"owner"` // the operator's user id
	Instruction string         `json:"instruction"`
	Items       []WorkPlanItem `json:"items"`
	State       string         `json:"state"`
	CeilingUSD  float64        `json:"ceiling_usd"`
	At          time.Time      `json:"at"`
	// Standing is the plan signed as a standing order, From the standing order a run was
	// copied from, and Serves the target of the plan on one page it was drafted for
	// (SPACE/NAME) (SB-7701, SB-7702).
	Standing *StandingOrder `json:"standing,omitempty"`
	From     string         `json:"from,omitempty"`
	Serves   string         `json:"serves,omitempty"`
}

// WorkPlanItem is one item of a plan: a head, its objective and expected output, the procedure
// if one fits, a due date and its boundaries.
type WorkPlanItem struct {
	N         int            `json:"n"`
	Space     string         `json:"space"`
	Head      string         `json:"head"`
	Objective string         `json:"objective"`
	Output    string         `json:"output"`
	Procedure string         `json:"procedure,omitempty"`
	Due       string         `json:"due"`
	Bounds    WorkPlanBounds `json:"boundaries"`
	Work      string         `json:"work,omitempty"` // its work item, once run
}

// WorkPlanBounds are an item's boundaries: the spaces it works in, the actions it may take (none:
// it drafts) and its cost ceiling.
type WorkPlanBounds struct {
	Spaces  []string `json:"spaces"`
	Actions []string `json:"actions"`
	USD     float64  `json:"usd"`
}

// ErrNotOperator is someone who may not use the orchestrator.
var ErrNotOperator = fmt.Errorf("%w: only operators and the executive team use the orchestrator", ErrNotMember)

// MayOrchestrate says whether s may use the orchestrator: an operator, or a member of a
// restricted executive space.
func (l Legwork) MayOrchestrate(ctx context.Context, s tenancy.Scope) bool {
	x := l.Stewards
	if s.Check() != nil || s.Tenant() != l.Agent.Tenant {
		return false
	}
	if x.Policy.Authorise(ctx, s, "admin", policy.Entity{Type: "Cell", ID: l.Agent.Tenant, Tenant: l.Agent.Tenant}, nil).Decision == policy.Allow {
		return true
	}
	if l.Agent.Auth.Spaces == nil {
		return false
	}
	all, _, err := l.Agent.Auth.Spaces(ctx)
	if err != nil {
		return false
	}
	for _, sp := range all {
		if sp.Tenant == l.Agent.Tenant && sp.Template == "executive" && sp.Label == "restricted" && spaces.Member(sp, s.Groups()) {
			return true
		}
	}
	return false
}

// workingHeads are the heads that work now, by space, sorted.
func (x Stewards) workingHeads(ctx context.Context) ([]Head, error) {
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	var out []Head
	for _, name := range names {
		roles, err := x.headRoles(ctx, name)
		if err != nil {
			return nil, err
		}
		for _, m := range roles {
			if !IsHead(m.Agent) { // the orchestrator delegates to heads only (LAW-38)
				continue
			}
			h, why, err := x.HeadOf(ctx, name, m.Name)
			if err != nil {
				return nil, err
			}
			if why == "" {
				out = append(out, h)
				break // a space's first working head takes the orchestrator's items
			}
		}
	}
	return out, nil
}

func (l Legwork) ceiling() float64 {
	if l.OrchestratorUSD != nil && l.OrchestratorUSD() > 0 {
		return l.OrchestratorUSD()
	}
	return DefaultOrchestratorUSD
}

// PlanWork is the orchestrator's plan for instruction, kept for s to edit and Run. It is made
// from the instruction and the list of heads alone: no document goes into it.
func (l Legwork) PlanWork(ctx context.Context, s tenancy.Scope, instruction string) (WorkPlan, error) {
	x := l.Stewards
	if !l.MayOrchestrate(ctx, s) {
		return WorkPlan{}, ErrNotOperator
	}
	instruction = strings.TrimSpace(instruction)
	if instruction == "" || utf8.RuneCountInString(instruction) > MaxOrchInstruction {
		return WorkPlan{}, fmt.Errorf("%w: an instruction is 1 to %d characters", ErrInvalid, MaxOrchInstruction)
	}
	if x.Work == nil {
		return WorkPlan{}, fmt.Errorf("%w: this cell keeps no plans", ErrUnavailable)
	}
	if l.Agent.AgentKilled == nil || l.Agent.AgentKilled(AgentChief) || l.Agent.Killed == nil || l.Agent.Killed(ctx) {
		return WorkPlan{}, ErrKilled
	}
	heads, err := x.workingHeads(ctx)
	if err != nil {
		return WorkPlan{}, err
	}
	if len(heads) == 0 {
		return WorkPlan{}, fmt.Errorf("%w: no head works now; a role holder lets one work as them first", ErrInvalid)
	}
	items, err := l.planItems(ctx, s, instruction, heads)
	if err != nil {
		return WorkPlan{}, err
	}
	p := WorkPlan{ID: l.NewID("op_"), Tenant: l.Agent.Tenant, Owner: s.User(), Instruction: instruction, Items: items, State: PlanPlanned,
		CeilingUSD: l.ceiling(), At: l.now()}
	for i := range p.Items {
		p.Items[i].Bounds.USD = p.CeilingUSD / float64(len(p.Items))
	}
	if err := l.auditPlan(ctx, s.User(), p, hashOf(instruction)); err != nil {
		return WorkPlan{}, err
	}
	return p, x.Work.PutPlan(ctx, p)
}

// planItems is the model's plan, from the instruction and the heads: at most MaxWorkItems
// items, each to a head that works now. A plan the model doesn't give is one item a head.
func (l Legwork) planItems(ctx context.Context, s tenancy.Scope, instruction string, heads []Head) ([]WorkPlanItem, error) {
	return PlanWorkItems(ctx, l.Agent.Model, s, instruction, heads, l.now(), l.Zone)
}

// PlanWorkItems is chief-of-staff's plan for instruction over heads, from the instruction and
// the heads alone (the evals harness runs it too).
func PlanWorkItems(ctx context.Context, model ports.Model, s tenancy.Scope, instruction string, heads []Head, now time.Time, zone *time.Location) ([]WorkPlanItem, error) {
	by := map[string]Head{}
	var list strings.Builder
	for _, h := range heads {
		by[h.Space] = h
		list.WriteString("- " + h.Space + " (" + h.Agent + ")\n")
	}
	p, err := prompts.Get(AgentChief)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	out, err := model.Complete(ctx, ports.ModelRequest{System: p.Text, JSON: true, User: s.User(), Space: s.Space(),
		Messages: []ports.Message{{Role: "user", Content: "Instruction: " + instruction + "\n\nHeads:\n" + list.String()}}})
	if err != nil {
		if errors.Is(err, budget.ErrBudget) {
			return nil, fmt.Errorf("%w: %v", ErrBudget, err)
		}
		return nil, fmt.Errorf("%w: model: %v", ErrUnavailable, err)
	}
	var v struct {
		Items []struct {
			Space     string `json:"space"`
			Objective string `json:"objective"`
			Output    string `json:"output"`
			DueDays   int    `json:"due_days"`
		} `json:"items"`
	}
	due := func(n int) string {
		if n < 1 || n > 30 {
			n = PlanDueDays
		}
		return AddWorkingDays(now, n, zone).Format("2006-01-02")
	}
	var items []WorkPlanItem
	seen := map[string]bool{}
	if json.Unmarshal([]byte(strings.TrimSpace(out.Text)), &v) == nil {
		for _, it := range v.Items {
			h, ok := by[strings.ToLower(strings.TrimSpace(it.Space))]
			if !ok || seen[h.Space] || strings.TrimSpace(it.Objective) == "" {
				continue // a head that doesn't work now, or twice: left out
			}
			seen[h.Space] = true
			items = append(items, WorkPlanItem{Space: h.Space, Head: h.Agent, Objective: cut(it.Objective, MaxStep), Output: cut(it.Output, MaxStep), Due: due(it.DueDays)})
		}
	}
	if len(items) == 0 { // no usable plan: one item a head, the instruction its objective
		for _, h := range heads {
			items = append(items, WorkPlanItem{Space: h.Space, Head: h.Agent, Objective: cut(instruction, MaxStep), Output: "A short cited answer", Due: due(0)})
		}
	}
	if len(items) > MaxWorkItems {
		items = items[:MaxWorkItems]
	}
	for i := range items {
		items[i].N = i + 1
		items[i].Bounds = WorkPlanBounds{Spaces: []string{items[i].Space}, Actions: []string{}}
	}
	return items, nil
}

func (l Legwork) auditPlan(ctx context.Context, actor string, p WorkPlan, sum string) error {
	if _, err := l.Stewards.Audit.Write(ctx, audit.Event{Actor: actor, Kind: "access", Subject: p.ID, State: "plan_" + p.State,
		PayloadSHA256: sum, Reason: "agent " + AgentChief + ": " + strconv.Itoa(len(p.Items)) + " items"}); err != nil {
		return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return nil
}

// ownPlan is plan id when it is s's.
func (l Legwork) ownPlan(ctx context.Context, s tenancy.Scope, id string) (WorkPlan, error) {
	if l.Stewards.Work == nil || s.Check() != nil {
		return WorkPlan{}, ErrNotOperator
	}
	p, found, err := l.Stewards.Work.GetPlan(ctx, l.Agent.Tenant, id)
	if err != nil {
		return WorkPlan{}, fmt.Errorf("%w: plans: %v", ErrUnavailable, err)
	}
	// A plan drafted for a target's owner (SB-7702) is theirs to run; any other is an
	// operator's.
	if p.Serves == "" && !l.MayOrchestrate(ctx, s) {
		return WorkPlan{}, ErrNotOperator
	}
	if !found || p.Owner != s.User() {
		return WorkPlan{}, ErrNotFound
	}
	return p, nil
}

// EditPlan is s changing their plan before Run: its items, each one of the plan's own heads
// (an item may be left out, its objective, output and due date changed).
func (l Legwork) EditPlan(ctx context.Context, s tenancy.Scope, id string, items []WorkPlanItem) (WorkPlan, error) {
	p, err := l.ownPlan(ctx, s, id)
	if err != nil {
		return WorkPlan{}, err
	}
	if p.State != PlanPlanned {
		return WorkPlan{}, fmt.Errorf("%w: only a plan that hasn't run can change", ErrInvalid)
	}
	by := map[string]WorkPlanItem{}
	for _, it := range p.Items {
		by[it.Space] = it
	}
	var out []WorkPlanItem
	for _, it := range items {
		was, ok := by[it.Space]
		if !ok || strings.TrimSpace(it.Objective) == "" {
			return WorkPlan{}, fmt.Errorf("%w: each item is one of the plan's heads, with an objective", ErrInvalid)
		}
		delete(by, it.Space)
		was.Objective, was.Output = cut(it.Objective, MaxStep), cut(it.Output, MaxStep)
		if _, err := time.Parse("2006-01-02", it.Due); err == nil {
			was.Due = it.Due
		}
		was.N = len(out) + 1
		out = append(out, was)
	}
	if len(out) == 0 {
		return WorkPlan{}, fmt.Errorf("%w: a plan has at least one item", ErrInvalid)
	}
	p.Items = out
	for i := range p.Items {
		p.Items[i].Bounds.USD = p.CeilingUSD / float64(len(p.Items))
	}
	return p, l.Stewards.Work.PutPlan(ctx, p)
}

// RunPlan is s pressing Run: each item goes to its head as a work item from the orchestrator,
// worked at once as that head's person while the plan is under its ceiling (LAW-38).
func (l Legwork) RunPlan(ctx context.Context, s tenancy.Scope, id string) (WorkPlanReport, error) {
	x := l.Stewards
	p, err := l.ownPlan(ctx, s, id)
	if err != nil {
		return WorkPlanReport{}, err
	}
	if p.State != PlanPlanned {
		return WorkPlanReport{}, fmt.Errorf("%w: this plan has run", ErrInvalid)
	}
	p.State = PlanRunning
	if err := l.auditPlan(ctx, s.User(), p, hashOf(p.Instruction)); err != nil {
		return WorkPlanReport{}, err
	}
	spent := 0.0
	for i, it := range p.Items {
		h, why, err := x.HeadOf(ctx, it.Space, "")
		if err != nil {
			return WorkPlanReport{}, err
		}
		if why != "" || h.Agent != it.Head {
			continue // its head stopped since the plan was made: the item doesn't run
		}
		w := x.newWork(h, FromOrchestrator, p.ID, it.Objective)
		w.Objective, w.Plan, w.Due, w.Chain = it.Objective, p.ID, it.Due, []string{it.Space}
		if err := x.putWork(ctx, &w); err != nil {
			return WorkPlanReport{}, err
		}
		p.Items[i].Work = w.ID
		if spent < p.CeilingUSD { // LAW-38: at its ceiling, what is left stays queued
			if err := x.workOn(ctx, &w); err != nil {
				return WorkPlanReport{}, err
			}
			spent += w.CostUSD
		}
	}
	if err := x.Work.PutPlan(ctx, p); err != nil {
		return WorkPlanReport{}, fmt.Errorf("%w: plans: %v", ErrUnavailable, err)
	}
	return l.Report(ctx, s, id)
}

// StopPlan is s pressing Stop: the plan's open items end, discarded.
func (l Legwork) StopPlan(ctx context.Context, s tenancy.Scope, id string) (WorkPlanReport, error) {
	x := l.Stewards
	p, err := l.ownPlan(ctx, s, id)
	if err != nil {
		return WorkPlanReport{}, err
	}
	if p.State == PlanStopped || p.State == PlanDone {
		return l.Report(ctx, s, id)
	}
	for _, it := range p.Items {
		if it.Work == "" {
			continue
		}
		w, found, err := x.Work.GetWork(ctx, l.Agent.Tenant, it.Work)
		if err != nil {
			return WorkPlanReport{}, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
		}
		if found && w.Open() {
			w.State, w.Outcome, w.Question, w.WaitsOn = WorkDone, OutcomeDiscarded, nil, nil
			if err := x.putWork(ctx, &w); err != nil {
				return WorkPlanReport{}, err
			}
		}
	}
	p.State = PlanStopped
	if err := l.auditPlan(ctx, s.User(), p, hashOf(p.Instruction)); err != nil {
		return WorkPlanReport{}, err
	}
	if err := x.Work.PutPlan(ctx, p); err != nil {
		return WorkPlanReport{}, fmt.Errorf("%w: plans: %v", ErrUnavailable, err)
	}
	return l.Report(ctx, s, id)
}

// WorkPlanReport is a plan with each item's state and, where the operator can open every cite,
// its accepted result.
type WorkPlanReport struct {
	Plan    WorkPlan     `json:"plan"`
	Items   []ReportItem `json:"items"`
	CostUSD float64      `json:"cost_usd"`
	Done    bool         `json:"done"`
}

// ReportItem is one item of a plan's report.
type ReportItem struct {
	N       int         `json:"n"`
	Space   string      `json:"space"`
	Head    string      `json:"head"`
	State   string      `json:"state"`
	Outcome string      `json:"outcome,omitempty"`
	Result  *WorkResult `json:"result,omitempty"`
	Hidden  int         `json:"hidden,omitempty"` // cites the operator can't open
	Note    string      `json:"note,omitempty"`
	Chain   []string    `json:"chain,omitempty"`
}

// Report is plan id's report for s, checked as them now (LAW-26, LAW-31): an item's result
// shows only when its person accepted it and s can open every one of its cites; otherwise it
// is counted, never shown.
func (l Legwork) Report(ctx context.Context, s tenancy.Scope, id string) (WorkPlanReport, error) {
	x := l.Stewards
	p, err := l.ownPlan(ctx, s, id)
	if err != nil {
		return WorkPlanReport{}, err
	}
	out := WorkPlanReport{Plan: p, Items: []ReportItem{}, Done: p.State != PlanPlanned}
	for _, it := range p.Items {
		ri := ReportItem{N: it.N, Space: it.Space, Head: it.Head, State: "not run"}
		if it.Work != "" {
			w, found, err := x.Work.GetWork(ctx, l.Agent.Tenant, it.Work)
			if err != nil {
				return WorkPlanReport{}, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
			}
			if found {
				ri.State, ri.Outcome, ri.Chain = w.State, w.Outcome, w.Chain
				out.CostUSD += w.CostUSD
				out.Done = out.Done && !w.Open()
				if accepted(w) && w.Result != nil {
					ok, err := l.Agent.openAll(ctx, s, docKeys(w.Result.Cites))
					if err != nil {
						return WorkPlanReport{}, err
					}
					if ok {
						ri.Result = w.Result
					} else {
						ri.Hidden, ri.Note = len(w.Result.Cites), it.Space+" finished; you can't open its sources"
					}
				} else if w.Open() {
					ri.Note = "waiting on its person"
				}
			}
		}
		out.Items = append(out.Items, ri)
	}
	return out, nil
}

func accepted(w WorkItem) bool { return w.Outcome == OutcomeAccepted || w.Outcome == OutcomeEdited }

// Plans are s's plans, newest first.
func (l Legwork) Plans(ctx context.Context, s tenancy.Scope) ([]WorkPlan, error) {
	if l.Stewards.Work == nil || s.Check() != nil {
		return nil, ErrNotOperator
	}
	ps, err := l.Stewards.Work.PlansOf(ctx, l.Agent.Tenant, s.User())
	if err != nil {
		return nil, fmt.Errorf("%w: plans: %v", ErrUnavailable, err)
	}
	if !l.MayOrchestrate(ctx, s) { // a target's owner sees the plans drafted for them (SB-7702)
		mine := []WorkPlan{}
		for _, p := range ps {
			if p.Serves != "" {
				mine = append(mine, p)
			}
		}
		if len(mine) == 0 {
			return nil, ErrNotOperator
		}
		ps = mine
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].At.After(ps[j].At) })
	return ps, nil
}

// TalkReply is the orchestrator's reply to someone who talks to it: a status by code, or a
// plan to Run in the web app.
type TalkReply struct {
	Kind  string   `json:"kind"` // status or plan
	Lines []string `json:"lines"`
	Plan  string   `json:"plan,omitempty"`
	Link  string   `json:"link,omitempty"`
}

var (
	chiefRe     = regexp.MustCompile(`(?i)^\s*@chief\b[\s,:]*`)
	waitingMeRe = regexp.MustCompile(`(?i)\bwait(ing|s)? on me\b|\bmy (work|items|questions)\b`)
	statusRe    = regexp.MustCompile(`(?i)^\s*(how('s| is| are)|what('s| is) the (status|state)|status of|where are we)\b`)
	topicStop   = map[string]bool{"how": true, "hows": true, "the": true, "going": true, "with": true, "our": true, "status": true, "state": true, "what": true, "whats": true,
		"are": true, "we": true, "where": true, "doing": true, "is": true, "of": true, "on": true, "for": true, "it": true}
)

// ChiefText is text addressed to the orchestrator, without its @chief; ok false for text that
// isn't.
func ChiefText(text string) (string, bool) {
	if loc := chiefRe.FindStringIndex(text); loc != nil {
		return strings.TrimSpace(text[loc[1]:]), true
	}
	return "", false
}

// Talk is s talking to the orchestrator in plain words (SB-7303): a question about work under
// way is answered by code from the work items' states, never by a model; anything else
// starts a plan, which runs only when they press Run in the web app (LAW-15).
func (l Legwork) Talk(ctx context.Context, s tenancy.Scope, text string) (TalkReply, error) {
	if t, ok := ChiefText(text); ok {
		text = t
	}
	if !l.MayOrchestrate(ctx, s) {
		return TalkReply{}, ErrNotOperator
	}
	text = strings.TrimSpace(text)
	if waitingMeRe.MatchString(text) {
		items, err := l.Stewards.MyWork(ctx, s)
		if err != nil {
			return TalkReply{}, err
		}
		r := TalkReply{Kind: "status", Lines: []string{fmt.Sprintf("%d items wait on you.", len(items))}}
		for _, it := range items {
			line := it.Space + ": " + it.Title
			if it.Question != nil {
				line += " (" + it.Question.Text + ")"
			} else {
				line += " (to accept)"
			}
			r.Lines = append(r.Lines, line)
		}
		return r, nil
	}
	if statusRe.MatchString(text) {
		return l.status(ctx, s, text)
	}
	p, err := l.PlanWork(ctx, s, text)
	if err != nil {
		return TalkReply{}, err
	}
	r := TalkReply{Kind: "plan", Plan: p.ID, Link: "/?plan=" + p.ID, Lines: []string{fmt.Sprintf("A plan of %d items is ready. Nothing runs until you press Run.", len(p.Items))}}
	for _, it := range p.Items {
		r.Lines = append(r.Lines, it.Space+": "+it.Objective)
	}
	return r, nil
}

// status counts by state the work items about text's topic that s can see: their plans'
// items and the items of the spaces they are a member of whose source they can open.
func (l Legwork) status(ctx context.Context, s tenancy.Scope, text string) (TalkReply, error) {
	x := l.Stewards
	var words []string
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return (r < 'a' || r > 'z') && (r < '0' || r > '9') }) {
		if len(w) >= 3 && !topicStop[w] {
			words = append(words, strings.TrimSuffix(w, "ing"))
		}
	}
	items, err := x.Work.WorkIn(ctx, l.Agent.Tenant, "")
	if err != nil {
		return TalkReply{}, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	plans, err := x.Work.PlansOf(ctx, l.Agent.Tenant, s.User())
	if err != nil {
		return TalkReply{}, fmt.Errorf("%w: plans: %v", ErrUnavailable, err)
	}
	mine := map[string]bool{}
	for _, p := range plans {
		mine[p.ID] = true
	}
	counts := map[string]int{}
	hidden := 0
	for _, w := range items {
		about := strings.ToLower(w.Title + " " + w.Objective + " " + w.Space)
		hit := len(words) == 0
		for _, wd := range words {
			hit = hit || strings.Contains(about, wd)
		}
		if !hit {
			continue
		}
		visible := mine[w.Plan]
		if !visible && x.member(ctx, s, w.Space) == nil {
			_, _, notSteward := x.steward(ctx, s, w.Space)
			if visible, err = x.sourceOpen(ctx, s, w, notSteward == nil); err != nil {
				return TalkReply{}, err
			}
		}
		if !visible {
			hidden++
			continue
		}
		state := w.State
		if w.State == WorkWaiting {
			state = "waiting on a person"
		}
		counts[state]++
	}
	r := TalkReply{Kind: "status", Lines: []string{}}
	states := make([]string, 0, len(counts))
	total := 0
	for st, n := range counts {
		states = append(states, st)
		total += n
	}
	sort.Strings(states)
	r.Lines = append(r.Lines, fmt.Sprintf("%d items about this.", total))
	for _, st := range states {
		r.Lines = append(r.Lines, fmt.Sprintf("%s: %d", st, counts[st]))
	}
	if hidden > 0 {
		r.Lines = append(r.Lines, fmt.Sprintf("%d more you can't open.", hidden))
	}
	return r, nil
}

// isOperator says whether s holds the operator role (sb-admin(3)).
func (l Legwork) isOperator(ctx context.Context, s tenancy.Scope) bool {
	return l.Stewards.Policy.Authorise(ctx, s, "admin", policy.Entity{Type: "Cell", ID: l.Agent.Tenant, Tenant: l.Agent.Tenant}, nil).Decision == policy.Allow
}
