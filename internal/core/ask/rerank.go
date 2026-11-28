package ask

import (
	"context"
	"sort"
	"time"

	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/retrieve"
	"example.com/second-brain/internal/core/tenancy"
)

// A reranker (sb-ask(3), Finding the right passages; SB-6302): in a space whose manifest
// turns `rerank` on, and only while the cell's reranker is gated (LAW-06), the chunks every
// check allowed (at most RerankPool, best first) are scored against the question by
// sb-cell(5) model.rerank and the context is cut from the new order. The reranker never
// sees a chunk the checks refused (LAW-01). A reranker that fails, times out or is over
// budget leaves the fused order, and the trace says which happened. Search results keep
// the fused order: a reranker is for what an answer reads.

// RerankPool is the most allowed chunks scored; any after them keep their place below.
const RerankPool = 50

// RerankTimeout bounds one rerank call.
const RerankTimeout = 3 * time.Second

// What happened to an answer's order, in its trace.
const (
	Reranked  = "reranked"
	KeptFused = "kept_fused"
)

// rerankOn says the reranker is used for an ask in s's space.
func (a Agent) rerankOn(ctx context.Context, s tenancy.Scope) bool {
	if a.Reranker == nil {
		return false
	}
	if f := settingsOf(ctx).Rerank; f != nil { // SB-6307: a comparison forces it
		return *f
	}
	return a.RerankOn != nil && a.RerankOn(s.Space())
}

// withRerank reorders the allowed chunks of each retrieval under ctx by their score for q,
// leaving in into what happened.
func (a Agent) withRerank(ctx context.Context, s tenancy.Scope, q string, into *string) context.Context {
	if !a.rerankOn(ctx, s) {
		return ctx
	}
	return retrieve.WithReorder(ctx, func(ctx context.Context, allowed []ports.Chunk) []ports.Chunk {
		if len(allowed) < 2 {
			return allowed
		}
		pool := allowed
		if len(pool) > RerankPool {
			pool = pool[:RerankPool]
		}
		texts := make([]string, len(pool))
		for i, c := range pool {
			texts[i] = c.Title + "\n" + c.Text
		}
		step(ctx, Step{Step: StepReranking})
		rctx, cancel := context.WithTimeout(ctx, RerankTimeout)
		defer cancel()
		scores, err := a.Reranker.Rerank(rctx, q, texts)
		if err != nil || len(scores) != len(pool) {
			*into = KeptFused
			return allowed
		}
		idx := make([]int, len(pool))
		for i := range idx {
			idx[i] = i
		}
		sort.SliceStable(idx, func(i, j int) bool { return scores[idx[i]] > scores[idx[j]] })
		out := make([]ports.Chunk, 0, len(allowed))
		for _, i := range idx {
			out = append(out, pool[i])
		}
		*into = Reranked
		return append(out, allowed[len(pool):]...)
	})
}
