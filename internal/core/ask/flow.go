package ask

import (
	"context"
	"fmt"
	"sort"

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
