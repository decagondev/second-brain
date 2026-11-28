package cell

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"example.com/second-brain/internal/adapters/oidc/oidctest"
	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/cell/wire/celltest"
)

// SB-6302 through a running cell: the reranker on the box is gated only once it scores the
// passage that answers the probe highest, every time; one that can't is never gated, so no
// answer is reranked with it (LAW-06).
func TestRerankerGateThroughARunningCell(t *testing.T) {
	good := true
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Query     string   `json:"query"`
			Documents []string `json:"documents"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		calls++
		var res []map[string]any
		for i, d := range req.Documents {
			s := 0.1
			if strings.Contains(d, "vault code") == good {
				s = 0.9
			}
			res = append(res, map[string]any{"index": i, "relevance_score": s})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"results": res})
	}))
	t.Cleanup(srv.Close)
	m := `tenant: acme-logistics
channel: stable
idp: oidc://login.acme.example
region: eu
connectors: { docs: folder }
agents: [ask]
`
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, m, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + t.TempDir()}}
		cfg.Model.Rerank.Base, cfg.Model.Rerank.ID, cfg.Model.Rerank.Local = srv.URL+"/v1", "bge-reranker-v2-m3", true
		return cfg
	})
	ctx := context.Background()
	good = false
	if _, err := r.cell.RunEvals(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(wire.RerankGatePath(r.cell.Config.State)); err == nil || calls == 0 {
		t.Fatalf("a reranker that orders wrong was gated (%d calls)", calls)
	}
	good = true
	if _, err := r.cell.RunEvals(ctx); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(wire.RerankGatePath(r.cell.Config.State)); err != nil || strings.TrimSpace(string(b)) != r.cell.Release {
		t.Fatalf("a good reranker wasn't gated: %v", err)
	}
}
