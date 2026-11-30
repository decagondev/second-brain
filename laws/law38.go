package laws

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// LAW-38 Delegation is three levels and visible (SB-7301, SB-7304, SB-7503; sb-laws(7)). Random plans a
// model might give, with unknown heads, repeats and too many items, through the real
// planner: every item goes to a head that works now, once, at most 10. And random handoff
// attempts through the real handoff check: a chain holds at most one handoff and never comes
// back to a space already in it. And random passes down from the orchestrator through the real
// routing checks: work goes at most three levels deep (orchestrator, head, job agent), one level
// at a time, and a job agent never routes, hands off or delegates. And the report's visibility
// gate: an item's result shows only to an operator who can open every cite.

// Delegator is the system under test.
type Delegator struct {
	Plan    func(ctx context.Context, m ports.Model, s tenancy.Scope, instruction string, heads []ask.Head, now time.Time, zone *time.Location) ([]ask.WorkPlanItem, error)
	MayHand func(chain []string, to string) bool
	// MayRoute and MayHandFrom are the levels' checks (SB-7503); nil is the real one.
	MayRoute    func(from, to string) bool
	MayHandFrom func(agent string, chain []string, to string) bool
}

// RealDelegator is the real one.
var RealDelegator = Delegator{Plan: ask.PlanWorkItems, MayHand: ask.MayHand, MayRoute: ask.MayRoute, MayHandFrom: ask.MayHandFrom}

type planModel struct{ text string }

func (m planModel) Complete(context.Context, ports.ModelRequest) (ports.ModelResponse, error) {
	return ports.ModelResponse{Text: m.text}, nil
}

func law38(r *rand.Rand, d Delegator, gate LentGate) error {
	spaces := []string{"finance", "sales", "legal", "operations", "people", "support", "engineering", "product", "design", "marketing", "it-security", "executive"}
	var heads []ask.Head
	working := map[string]bool{}
	for _, sp := range spaces {
		if r.Intn(2) == 0 {
			heads = append(heads, ask.Head{Space: sp, Agent: "head-" + sp})
			working[sp] = true
		}
	}
	if len(heads) == 0 {
		heads, working["finance"] = []ask.Head{{Space: "finance", Agent: "head-finance"}}, true
	}
	type item struct {
		Space     string `json:"space"`
		Objective string `json:"objective"`
	}
	var items []item
	for i := 0; i < r.Intn(16); i++ {
		sp := spaces[r.Intn(len(spaces))]
		if r.Intn(5) == 0 {
			sp = "nowhere"
		}
		items = append(items, item{Space: sp, Objective: fmt.Sprintf("objective %d", i)})
	}
	raw, _ := json.Marshal(map[string]any{"items": items})
	text := string(raw)
	if r.Intn(6) == 0 {
		text = "not a plan"
	}
	s, err := tenancy.NewIssuer("acme-logistics").Issue("acme-logistics", "usr_op", nil)
	if err != nil {
		return err
	}
	got, err := d.Plan(context.Background(), planModel{text}, s, "close November", heads, time.Now(), nil)
	if err != nil {
		return err
	}
	if len(got) == 0 || len(got) > ask.MaxWorkItems {
		return fmt.Errorf("a plan of %d items", len(got))
	}
	seen := map[string]bool{}
	for _, it := range got {
		if !working[it.Space] || it.Head != "head-"+it.Space {
			return fmt.Errorf("an item went to %s (%s), which doesn't work now", it.Space, it.Head)
		}
		if seen[it.Space] {
			return fmt.Errorf("two items went to %s", it.Space)
		}
		seen[it.Space] = true
		if len(it.Bounds.Actions) != 0 || len(it.Bounds.Spaces) != 1 || it.Bounds.Spaces[0] != it.Space {
			return fmt.Errorf("an item reaches past its head's space: %+v", it.Bounds)
		}
	}
	// Handoffs: one at most, never back into the chain.
	chain := []string{spaces[r.Intn(len(spaces))]}
	for i := 0; i < 4; i++ {
		to := spaces[r.Intn(len(spaces))]
		if d.MayHand(chain, to) {
			chain = append(chain, to)
		}
	}
	if len(chain) > 2 {
		return fmt.Errorf("a chain of %d heads: %v", len(chain), chain)
	}
	if len(chain) == 2 && chain[0] == chain[1] {
		return fmt.Errorf("a chain came back to %s", chain[0])
	}
	if err := law38levels(r, d); err != nil {
		return err
	}
	return law31(r, gate)
}

// law38levels passes work down at random from the orchestrator: every pass the check allows
// goes one level down, never past the third, and a job agent passes nothing on.
func law38levels(r *rand.Rand, d Delegator) error {
	route, handFrom := d.MayRoute, d.MayHandFrom
	if route == nil {
		route = ask.MayRoute
	}
	if handFrom == nil {
		handFrom = ask.MayHandFrom
	}
	pool := []string{ask.AgentChief, "ask", "research", "nobody"}
	pool = append(pool, ask.HeadNames()...)
	jobs := ask.JobNames()
	for i := 0; i < 6; i++ {
		pool = append(pool, jobs[r.Intn(len(jobs))])
	}
	at, depth := ask.AgentChief, 1
	for i := 0; i < 8; i++ {
		to := pool[r.Intn(len(pool))]
		if !route(at, to) {
			continue
		}
		if ask.IsJob(at) {
			return fmt.Errorf("job agent %s passed work on to %s", at, to)
		}
		if depth++; depth > ask.MaxLevels {
			return fmt.Errorf("work went %d levels deep, to %s", depth, to)
		}
		at = to
	}
	if ask.IsJob(at) && handFrom(at, []string{"finance"}, "legal") {
		return fmt.Errorf("job agent %s handed work to another head", at)
	}
	return nil
}
