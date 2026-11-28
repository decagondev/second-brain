package ask_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/ports"
)

// scorer scores a passage 1 when it holds want, else 0, and keeps what it was shown.
type scorer struct {
	want  string
	err   error
	shown [][]string
}

func (r *scorer) Rerank(_ context.Context, _ string, ps []string) ([]float64, error) {
	r.shown = append(r.shown, ps)
	if r.err != nil {
		return nil, r.err
	}
	out := make([]float64, len(ps))
	for i, p := range ps {
		if strings.Contains(p, r.want) {
			out[i] = 1
		}
	}
	return out, nil
}

// SB-6302: in a space that turns it on, the reranker orders the allowed chunks and the
// answer reads them in its order; a refused chunk never reaches it; one that fails leaves
// the fused order and the trace says so; a space that doesn't turn it on never calls it.
func TestTheRerankerOrdersOnlyWhatWasAllowed(t *testing.T) {
	ctx := context.Background()
	m := &model{reply: `{"claims":[{"text":"Trains are fine.","cites":["C1"]}]}`}
	a, _ := setup(t, m)
	a.Index = append(a.Index.(index), ports.Chunk{ID: "chk_travel", Tenant: tenant, Kind: "docs", SourceID: "travel", Version: 2, Cite: "docs:travel@2", Text: "travel by train is allowed"})
	a.Auth.Connectors["docs"].(source)["travel|alice"] = ports.VerdictAllow
	r := &scorer{want: "train"}
	a.Reranker = r
	on := false
	a.RerankOn = func(string) bool { return on }
	alice := scope(t, "alice")
	q := ask.Request{Question: "can I take the train?"}

	resp, err := a.Ask(ctx, alice, q)
	if err != nil || resp.Answer.Claims[0].Cites[0].Cite != "docs:refunds@2" || len(r.shown) != 0 {
		t.Fatalf("off: %v %+v (reranker called %d times)", err, resp.Answer, len(r.shown))
	}
	on = true
	resp, err = a.Ask(ctx, alice, q)
	if err != nil || resp.Answer.Claims[0].Cites[0].Cite != "docs:travel@2" {
		t.Fatalf("on: the answer didn't read the reranked order: %v %+v", err, resp.Answer)
	}
	for _, ps := range r.shown {
		for _, p := range ps {
			if strings.Contains(p, "salaries") {
				t.Fatal("a refused chunk reached the reranker")
			}
		}
	}
	if panel, err := a.Context(ctx, alice, resp.Trace); err != nil || panel.Reranked != ask.Reranked {
		t.Fatalf("context view: %v %q", err, panel.Reranked)
	}
	r.err = errors.New("down")
	resp, err = a.Ask(ctx, alice, q)
	if err != nil || resp.Answer.Claims[0].Cites[0].Cite != "docs:refunds@2" {
		t.Fatalf("a failing reranker didn't leave the fused order: %v %+v", err, resp.Answer)
	}
	if panel, _ := a.Context(ctx, alice, resp.Trace); panel.Reranked != ask.KeptFused {
		t.Fatalf("trace says %q", panel.Reranked)
	}
}
