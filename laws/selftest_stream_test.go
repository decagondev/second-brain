package laws

import (
	"context"
	"math/rand"
	"testing"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// eagerSources is an index that shows every candidate as a source before the live check: a
// stream that shows what it found rather than what was allowed.
type eagerSources struct{ ports.Retriever }

func (e eagerSources) Search(ctx context.Context, s tenancy.Scope, tokens []string, q ports.Query) ([]ports.Candidate, error) {
	cs, err := e.Retriever.Search(ctx, s, tokens, q)
	st := ask.Step{Step: ask.StepSources, Count: len(cs)}
	for _, c := range cs {
		st.Sources = append(st.Sources, ask.SourceCard{Cite: c.Chunk.Cite, Title: c.Chunk.Title})
	}
	ask.ReportStep(ctx, st)
	return cs, err
}

// SB-6402: sources shown before the live check are caught.
func TestSelfSourcesBeforeTheCheckAreCaught(t *testing.T) {
	failsSomewhere(t, "sources shown before the live check", func(r *rand.Rand) error {
		return law34(r, func(a ask.Agent) ask.Agent {
			a.Index = eagerSources{Retriever: a.Index}
			return a
		})
	})
}
