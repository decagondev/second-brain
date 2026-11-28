package laws

import (
	"context"
	"math/rand"
	"testing"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// earlyReranker is an index that hands every candidate to the reranker before the live
// check: a reranker placed in the wrong spot.
type earlyReranker struct {
	ports.Retriever
	rr ports.Reranker
}

func (e earlyReranker) Search(ctx context.Context, s tenancy.Scope, tokens []string, q ports.Query) ([]ports.Candidate, error) {
	cs, err := e.Retriever.Search(ctx, s, tokens, q)
	var ps []string
	for _, c := range cs {
		ps = append(ps, c.Chunk.Title+"\n"+c.Chunk.Text)
	}
	_, _ = e.rr.Rerank(ctx, q.Text, ps)
	return cs, err
}

// SB-6302: a reranker that reads candidates before the live check is caught.
func TestSelfRerankBeforeTheCheckIsCaught(t *testing.T) {
	failsSomewhere(t, "a reranker before the live check", func(r *rand.Rand) error {
		return law01Rerank(r, func(a ask.Agent, rr ports.Reranker) ask.Agent {
			a = RealRerankAgent(a, rr)
			a.Index = earlyReranker{Retriever: a.Index, rr: rr}
			return a
		})
	})
}
