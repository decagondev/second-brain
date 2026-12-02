package cell

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/second-brain/internal/adapters/model/modeltest"
	"example.com/second-brain/internal/adapters/model/ollama/ollamatest"
	"example.com/second-brain/internal/adapters/oidc/oidctest"
	"example.com/second-brain/internal/cell/ingestsvc"
	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/cell/wire/celltest"
	"example.com/second-brain/internal/core/modelgate"
	"example.com/second-brain/internal/version"
)

// S90.2 through a running cell (SB-9105 to SB-9107, LAW-49 proposed). The main model is
// Ollama's cloud GLM, and the fallbacks a provider
// that isn't gated and then xAI. Until the main model is gated, an ask gets passages and
// health names the fix. Once it is, it answers; when it goes down, the ungated fallback is
// skipped and xAI answers, and the trace says which models were called and why.
func TestTiersAndFailoverThroughARunningCell(t *testing.T) {
	o := ollamatest.New(dockReply)
	t.Cleanup(o.Close)
	xkey := "xai-" + "tiers-" + "key"
	t.Setenv("SB_TEST_TIERS_XAI", xkey)
	x := modeltest.New(xkey, dockReply)
	t.Cleanup(x.Close)
	never := modeltest.New("", dockReply) // a provider whose model never passed its gate
	t.Cleanup(never.Close)
	down := false
	main := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down {
			http.Error(w, "overloaded", http.StatusServiceUnavailable)
			return
		}
		o.Config.Handler.ServeHTTP(w, r)
	}))
	t.Cleanup(main.Close)
	share := dockShare(t)
	var state string
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, anyModelManifest, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		cfg.Model.Provider, cfg.Model.Base, cfg.Model.ID, cfg.Model.Price.Stated = "ollama", main.URL+"/v1", "glm-5.2:cloud", true
		cfg.Model.Fallback = wire.FallbackList{
			{Provider: "vllm", Base: never.URL, ID: "unvetted"},
			{Provider: "xai", Base: x.URL, ID: "grok-4", Key: "env:SB_TEST_TIERS_XAI"},
		}
		cfg.Model.Fallback[1].Price.InPerM, cfg.Model.Fallback[1].Price.OutPerM = 3, 15
		state = cfg.State
		return cfg
	})
	r.signIn(t, "sam")
	sam := r.idp.User
	if fails := (&ingestsvc.Service{Cell: r.cell, Alert: &alerts{}}).SyncAll(context.Background()); len(fails) > 0 {
		t.Fatal(fails)
	}

	// Nothing gated: passages, and health names the fix.
	a, out := r.askDock(t)
	if a.Notice == nil || *a.Notice != "model_unavailable" || len(a.Answer.Claims) != 0 {
		t.Fatalf("ungated answered: %s", out)
	}
	r.operator(t)
	olga := r.idp.User
	_, h := r.do(t, "GET", "/v1/admin/health", "")
	if !strings.Contains(h, `"ungated":["main"`) || !strings.Contains(h, "sb model gate") {
		t.Fatalf("health doesn't name the ungated model: %s", h)
	}

	// Gate the main model and xAI, never the vLLM one.
	rel := "rel_" + version.Version
	for _, m := range [][2]string{{"ollama", "glm-5.2:cloud"}, {"xai", "grok-4"}} {
		if err := modelgate.Write(state, modelgate.Record{Provider: m[0], Model: m[1], Release: rel, Passed: true, Suites: modelgate.CoreSuites}); err != nil {
			t.Fatal(err)
		}
	}
	r.switchTo(t, sam)
	a, out = r.askDock(t)
	if a.Notice != nil || len(a.Answer.Claims) != 1 {
		t.Fatalf("gated main didn't answer: %s", out)
	}
	var tr struct {
		Models     []string
		FailedOver []string `json:"failed_over"`
	}
	_, body := r.do(t, "GET", "/v1/traces/"+a.Trace+"/how", "")
	if err := json.Unmarshal([]byte(body), &tr); err != nil || len(tr.Models) == 0 || tr.Models[0] != "ollama/glm-5.2:cloud" {
		t.Fatalf("trace models: %s", body)
	}

	// The main model goes down: the ungated vLLM model is skipped, xAI answers.
	down = true
	a, out = r.askDock(t)
	if a.Notice != nil || len(a.Answer.Claims) != 1 {
		t.Fatalf("failover didn't answer: %s", out)
	}
	if len(never.Bodies()) != 0 {
		t.Fatal("the ungated fallback was called")
	}
	if len(x.Bodies()) == 0 || x.Headers()[0].Get("Authorization") != "Bearer "+xkey {
		t.Fatal("xAI wasn't called with its own key")
	}
	_, body = r.do(t, "GET", "/v1/traces/"+a.Trace+"/how", "")
	tr.Models, tr.FailedOver = nil, nil
	if err := json.Unmarshal([]byte(body), &tr); err != nil || !strings.Contains(strings.Join(tr.Models, " "), "xai/grok-4") || len(tr.FailedOver) == 0 || tr.FailedOver[0] != "unavailable" {
		t.Fatalf("trace failover: %s", body)
	}
	r.switchTo(t, olga)
	_, h = r.do(t, "GET", "/v1/admin/health", "")
	if !strings.Contains(h, `"failovers":2`) {
		t.Fatalf("health: %s", h)
	}
}

// switchTo signs in again as a person already made.
func (r running) switchTo(t *testing.T, id string) {
	t.Helper()
	r.idp.User = id
	if code, _ := r.do(t, "GET", "/login", ""); code != http.StatusNotFound {
		t.Fatalf("sign-in as %s: %d", id, code)
	}
}
