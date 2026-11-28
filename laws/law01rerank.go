package laws

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"sync"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// LAW-01 for the reranker and the exact lane (SB-6302, SB-6305; sb-laws(7)): a reranker reads
// only passages the asker may open now, after the live check, and neither the reranker's
// order nor the exact lane lets in anything the checks refused. Random worlds through the
// real ask agent, with a reranker that scores at random and keeps what it was shown.

// seenReranker scores passages at random and keeps every passage it was shown.
type seenReranker struct {
	mu   sync.Mutex
	r    *rand.Rand
	seen []string
}

func (s *seenReranker) Rerank(_ context.Context, _ string, ps []string) ([]float64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seen = append(s.seen, ps...)
	out := make([]float64, len(ps))
	for i := range out {
		out[i] = s.r.Float64()
	}
	return out, nil
}

// RerankAgent is the system under test: the ask agent with a reranker.
type RerankAgent func(a ask.Agent, rr ports.Reranker) ask.Agent

// RealRerankAgent is the real agent: the reranker and the exact lane on in every space.
var RealRerankAgent RerankAgent = func(a ask.Agent, rr ports.Reranker) ask.Agent {
	a.Reranker = rr
	a.RerankOn = func(string) bool { return true }
	a.ExactOn = func(string) bool { return true }
	return a
}

func law01Rerank(r *rand.Rand, mk RerankAgent) error {
	w := Gen(r)
	ctx := context.Background()
	for _, u := range w.Users {
		base, err := askSystem{w: w}.agent(ctx, w, u.Tenant)
		if err != nil {
			return err
		}
		rr := &seenReranker{r: rand.New(rand.NewSource(r.Int63()))}
		a := mk(base, rr)
		scope, err := tenancy.NewIssuer(u.Tenant).Issue(u.Tenant, u.ID, u.Groups)
		if err != nil {
			return err
		}
		q := "anything"
		if len(w.Docs) > 0 && r.Intn(2) == 0 {
			q = "anything about " + w.Docs[r.Intn(len(w.Docs))].ID // an exact name, maybe one the asker can't open
		}
		resp, err := a.Ask(ctx, scope, ask.Request{Question: q})
		if err != nil {
			return err
		}
		for _, p := range rr.seen {
			id := strings.TrimSpace(p[strings.LastIndex(p, "anything ")+len("anything "):])
			if !w.truthAllow(u.ID, id) {
				return fmt.Errorf("the reranker read %s for %s, which the source does not allow now", id, u.ID)
			}
		}
		for _, c := range resp.Answer.Claims {
			for _, ci := range c.Cites {
				if d := docOf(ci.Cite); !w.truthAllow(u.ID, d) {
					return fmt.Errorf("%s was cited %s, which the source does not allow now", u.ID, d)
				}
			}
		}
	}
	return nil
}
