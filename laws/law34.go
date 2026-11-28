package laws

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/tenancy"
)

// LAW-34 Nothing shows before it's checked (SB-6401, SB-6402, SB-6404; sb-laws(7)): while an
// answer is written, the asker sees only the steps' names, counts and the sources every
// check allowed; the answer's text reaches them only whole, after its citation check.
// Random worlds through the real ask agent, its steps collected as a stream would send
// them.

// StreamAgent is the system under test: the ask agent whose steps are watched.
type StreamAgent func(a ask.Agent) ask.Agent

// RealStreamAgent is the real agent.
var RealStreamAgent StreamAgent = func(a ask.Agent) ask.Agent { return a }

func law34(r *rand.Rand, mk StreamAgent) error {
	w := Gen(r)
	ctx := context.Background()
	for _, u := range w.Users {
		base, err := askSystem{w: w}.agent(ctx, w, u.Tenant)
		if err != nil {
			return err
		}
		a := mk(base)
		scope, err := tenancy.NewIssuer(u.Tenant).Issue(u.Tenant, u.ID, u.Groups)
		if err != nil {
			return err
		}
		var steps []ask.Step
		q := "anything"
		if len(w.Docs) > 0 && r.Intn(2) == 0 {
			q = w.Docs[r.Intn(len(w.Docs))].ID
		}
		resp, err := a.Ask(ask.WithProgress(ctx, func(s ask.Step) { steps = append(steps, s) }), scope, ask.Request{Question: q})
		if err != nil {
			return err
		}
		cited := false
		for _, c := range resp.Answer.Claims {
			cited = cited || len(c.Cites) > 0
		}
		last := ""
		for _, s := range steps {
			last = s.Step
			b, _ := json.Marshal(s)
			if strings.Contains(string(b), `"claims"`) || strings.Contains(string(b), `"answer"`) {
				return fmt.Errorf("a step carried the answer: %s", b)
			}
			cards := s.Sources
			if s.Document != nil {
				cards = append(cards, *s.Document)
			}
			for _, c := range cards {
				if d := docOf(c.Cite); !w.truthAllow(u.ID, d) {
					return fmt.Errorf("%s was shown %s while the answer was written, which the source does not allow now", u.ID, d)
				}
			}
		}
		if cited && last != ask.StepCheckingCites {
			return fmt.Errorf("the answer came after %q, not after its citation check", last)
		}
	}
	return nil
}
