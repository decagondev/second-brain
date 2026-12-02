package ask

import (
	"context"
	"fmt"
	"sort"
	"time"

	"example.com/second-brain/internal/core/tenancy"
)

// Where work waits (sb-agents(7), The staff works as a team; SB-8303). Over the last
// FlowDays, code groups the staff's items by space, role and where they came from (a
// request, a procedure's step, the plan…), and for each group the median and 90th
// percentile of how long its items took (or have been open), and how many wait on a
// person's answer now. Operators see where work waits longest. A space they aren't a
// member of shows as counts only (LAW-35); nothing is about a person (LAW-44).

// FlowDays is how far back the flow looks.
const FlowDays = 30

// FlowLine is one group of items.
type FlowLine struct {
	Space      string  `json:"space"`
	Role       string  `json:"role,omitempty"`
	From       string  `json:"from,omitempty"`
	Items      int     `json:"items"`
	MedianHrs  float64 `json:"median_hours"`
	P90Hrs     float64 `json:"p90_hours"`
	OnaPerson  int     `json:"waiting_on_a_person"`
	CountsOnly bool    `json:"counts_only,omitempty"`
}

// FlowView is GET /v1/admin/flow.
type FlowView struct {
	Days   int        `json:"days"`
	Lines  []FlowLine `json:"lines"`
	Method string     `json:"method"`
	// Steps are the procedures' steps, longest wait first (SB-8406): how long each step of
	// each procedure waited from the step before it (or its run's start) until done.
	Steps []FlowStep `json:"steps"`
}

// FlowMethod is how the flow is worked out.
const FlowMethod = "items of the last 30 days by space, role and where they came from; hours from an item's start to its last change when it is closed, or to now while it is open; waiting on a person counts open items with a question; spaces the reader isn't a member of are counts only"

// Flow is where work waits, for operators, longest 90th percentile first.
func (l Legwork) Flow(ctx context.Context, s tenancy.Scope) (FlowView, error) {
	if !l.isOperator(ctx, s) {
		return FlowView{}, ErrNotOperator
	}
	x := l.Stewards
	out := FlowView{Days: FlowDays, Lines: []FlowLine{}, Method: FlowMethod}
	if x.Work == nil {
		return out, nil
	}
	items, err := x.Work.WorkIn(ctx, l.Agent.Tenant, "")
	if err != nil {
		return FlowView{}, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	now := x.Now().UTC()
	from := now.AddDate(0, 0, -FlowDays)
	type group struct {
		line  FlowLine
		hours []float64
	}
	groups := map[string]*group{}
	member := map[string]bool{}
	for _, w := range items {
		if w.At.Before(from) {
			continue
		}
		in, ok := member[w.Space]
		if !ok {
			in = x.member(ctx, s, w.Space) == nil
			member[w.Space] = in
		}
		k := w.Space
		fl := FlowLine{Space: w.Space, CountsOnly: !in}
		if in {
			k += "/" + w.Role + "/" + w.From
			fl.Role, fl.From = w.Role, w.From
		}
		g := groups[k]
		if g == nil {
			g = &group{line: fl}
			groups[k] = g
		}
		end := now
		if !w.Open() {
			end = w.Updated
		}
		g.hours = append(g.hours, end.Sub(w.At).Hours())
		g.line.Items++
		if w.Open() && w.Question != nil {
			g.line.OnaPerson++
		}
	}
	for _, g := range groups {
		sort.Float64s(g.hours)
		g.line.MedianHrs, g.line.P90Hrs = roundTenth(quantile(g.hours, 0.5)), roundTenth(quantile(g.hours, 0.9))
		out.Lines = append(out.Lines, g.line)
	}
	steps, err := l.flowSteps(ctx, s, from, now, member)
	if err != nil {
		return FlowView{}, err
	}
	out.Steps = steps
	sort.Slice(out.Lines, func(i, j int) bool {
		if out.Lines[i].P90Hrs != out.Lines[j].P90Hrs {
			return out.Lines[i].P90Hrs > out.Lines[j].P90Hrs
		}
		return out.Lines[i].Space+out.Lines[i].Role+out.Lines[i].From < out.Lines[j].Space+out.Lines[j].Role+out.Lines[j].From
	})
	return out, nil
}

// quantile is the q quantile of sorted xs, by nearest rank; 0 for none.
func quantile(xs []float64, q float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	i := int(q*float64(len(xs))+0.999999) - 1
	if i < 0 {
		i = 0
	}
	if i >= len(xs) {
		i = len(xs) - 1
	}
	return xs[i]
}

func roundTenth(v float64) float64 { return float64(int(v*10+0.5)) / 10 }

// FlowStep is one step of one procedure over FlowDays (SB-8406): its text only for a member
// of the step's space (LAW-35), else counts only.
type FlowStep struct {
	Space      string  `json:"space"`
	Procedure  string  `json:"procedure,omitempty"` // KIND:ID
	Step       int     `json:"step"`
	Role       string  `json:"role,omitempty"`
	Text       string  `json:"text,omitempty"`
	Runs       int     `json:"runs"`
	Open       int     `json:"open"`
	MedianHrs  float64 `json:"median_hours"`
	P90Hrs     float64 `json:"p90_hours"`
	CountsOnly bool    `json:"counts_only,omitempty"`
}

// MaxFlowSteps is how many steps the flow lists.
const MaxFlowSteps = 20

// flowSteps are the procedures' steps since from, each with how long it waited: from the
// step it comes after being done (or the run's start) until it was done, or now.
func (l Legwork) flowSteps(ctx context.Context, s tenancy.Scope, from, now time.Time, member map[string]bool) ([]FlowStep, error) {
	out := []FlowStep{}
	if l.Actions == nil {
		return out, nil
	}
	names, err := l.Stewards.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	runs := map[string][]Action{}
	for _, name := range names {
		as, err := l.Actions.ActionsIn(ctx, l.Agent.Tenant, name)
		if err != nil {
			return nil, fmt.Errorf("%w: actions: %v", ErrUnavailable, err)
		}
		for _, a := range as {
			if a.Run != "" && a.Step > 0 && !a.At.Before(from) {
				runs[a.Run] = append(runs[a.Run], a)
			}
		}
	}
	type group struct {
		step  FlowStep
		hours []float64
	}
	groups := map[string]*group{}
	for _, steps := range runs {
		done := map[int]time.Time{}
		start := steps[0].At
		for _, a := range steps {
			if a.At.Before(start) {
				start = a.At
			}
			if a.DoneAt != nil {
				done[a.Step] = *a.DoneAt
			}
		}
		for _, a := range steps {
			began := start
			if a.After > 0 {
				t, ok := done[a.After]
				if !ok {
					continue // its step before isn't done: it isn't waiting yet
				}
				began = t
			} else if a.Step > 1 {
				if t, ok := done[a.Step-1]; ok {
					began = t
				}
			}
			end := now
			if a.DoneAt != nil {
				end = *a.DoneAt
			}
			in, ok := member[a.Space]
			if !ok {
				in = l.Stewards.member(ctx, s, a.Space) == nil
				member[a.Space] = in
			}
			k := fmt.Sprintf("%s/%s/%d", a.Space, a.Doc, a.Step)
			g := groups[k]
			if g == nil {
				g = &group{step: FlowStep{Space: a.Space, Step: a.Step, CountsOnly: !in}}
				if in {
					g.step.Procedure, g.step.Role, g.step.Text = a.Doc, a.Role, firstLine(a.Text)
				}
				groups[k] = g
			}
			g.step.Runs++
			if a.DoneAt == nil {
				g.step.Open++
			}
			g.hours = append(g.hours, end.Sub(began).Hours())
		}
	}
	for _, g := range groups {
		sort.Float64s(g.hours)
		g.step.MedianHrs, g.step.P90Hrs = roundTenth(quantile(g.hours, 0.5)), roundTenth(quantile(g.hours, 0.9))
		out = append(out, g.step)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].P90Hrs != out[j].P90Hrs {
			return out[i].P90Hrs > out[j].P90Hrs
		}
		return fmt.Sprintf("%s/%s/%03d", out[i].Space, out[i].Procedure, out[i].Step) < fmt.Sprintf("%s/%s/%03d", out[j].Space, out[j].Procedure, out[j].Step)
	})
	if len(out) > MaxFlowSteps {
		out = out[:MaxFlowSteps]
	}
	return out, nil
}
