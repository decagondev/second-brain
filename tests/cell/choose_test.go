package cell

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/second-brain/internal/adapters/model/modeltest"
	"example.com/second-brain/internal/adapters/oidc/oidctest"
	"example.com/second-brain/internal/cell/ingestsvc"
	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/cell/wire/celltest"
)

// W92 through a running cell (SB-9301, SB-9303, SB-9304, SB-9306). The main model is
// Ollama's cloud GLM, the small one Llama on the machine, and asks are routed to small;
// xAI is a fallback with a $0.000001 cap. The model settings view shows each model, where it
// runs and its data note; the inventory and the How say where; a proposal answers commands
// and never takes a key; a capped provider is skipped.
func TestChooseAndWatchModelsThroughARunningCell(t *testing.T) {
	o := ollamatestNew(t)
	xkey := "xai-" + "choose-" + "key"
	t.Setenv("SB_TEST_CHOOSE_XAI", xkey)
	x := modeltest.New(xkey, dockReply)
	t.Cleanup(x.Close)
	share := dockShare(t)
	var state string
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, anyModelManifest, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		cfg.Model.Provider, cfg.Model.Base, cfg.Model.ID, cfg.Model.Price.Stated = "ollama", o.URL+"/v1", "glm-5.2:cloud", true
		cfg.Model.Data = "Ollama's cloud keeps no prompts (checked 2026-12-02)"
		cfg.Model.Small.Provider, cfg.Model.Small.Base, cfg.Model.Small.ID = "ollama", o.URL+"/v1", "llama3.1:8b"
		cfg.Model.Routes = map[string]string{"ask": "small"}
		cfg.Model.Fallback = wire.FallbackList{{Provider: "xai", Base: x.URL, ID: "grok-4", Key: "env:SB_TEST_CHOOSE_XAI"}}
		cfg.Model.Fallback[0].Price.InPerM, cfg.Model.Fallback[0].Price.OutPerM = 3, 15
		cfg.Model.Providers = map[string]wire.ProviderLimit{"xai": {CapUSD: 0.000001}}
		celltest.Gate(t, cfg)
		state = cfg.State
		return cfg
	})
	r.signIn(t, "sam")
	sam := r.idp.User
	if fails := (&ingestsvc.Service{Cell: r.cell, Alert: &alerts{}}).SyncAll(context.Background()); len(fails) > 0 {
		t.Fatal(fails)
	}
	// SB-9301: the ask goes to the small model.
	a, out := r.askDock(t)
	if len(a.Answer.Claims) != 1 {
		t.Fatalf("answer: %s", out)
	}
	var how struct {
		Models []string
		Places map[string]string
	}
	_, hb := r.do(t, "GET", "/v1/traces/"+a.Trace+"/how", "")
	if err := json.Unmarshal([]byte(hb), &how); err != nil || len(how.Models) == 0 || how.Models[0] != "ollama/llama3.1:8b" || how.Places["ollama/llama3.1:8b"] != "this machine" {
		t.Fatalf("how: %s", hb)
	}

	r.operator(t)
	_, body := r.do(t, "GET", "/v1/admin/models", "")
	var v wire.ModelsView
	if err := json.Unmarshal([]byte(body), &v); err != nil || len(v.Models) != 3 {
		t.Fatalf("models: %s", body)
	}
	main := v.Models[0]
	if main.Where != "Ollama's servers (through the local Ollama)" || !strings.Contains(main.Data, "keeps no prompts") || !strings.HasPrefix(main.Gate, "passed") || main.Key != "none" {
		t.Fatalf("main row: %+v", main)
	}
	if v.Models[1].Where != "this machine" || v.Models[2].Key != "environment SB_TEST_CHOOSE_XAI" || strings.Contains(body, xkey) {
		t.Fatalf("rows: %s", body)
	}
	if len(v.Routes) != 1 || v.Routes[0].Feature != "ask" || v.Routes[0].Served != "small" {
		t.Fatalf("routes: %+v", v.Routes)
	}
	// SB-9303: the inventory says where each model runs.
	seed := filepath.Join(r.cell.Config.Vault, "vault", "tenants", tenant, "audit", "anchor-seed") // the inventory is signed
	if err := os.MkdirAll(filepath.Dir(seed), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(seed, []byte(base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))), 0o600); err != nil {
		t.Fatal(err)
	}
	_, inv := r.do(t, "GET", "/v1/admin/inventory", "")
	if !strings.Contains(inv, `"where":"Ollama's servers (through the local Ollama)"`) || !strings.Contains(inv, `"model":"glm-5.2:cloud"`) {
		t.Fatalf("inventory: %s", inv)
	}
	// SB-9306: a proposal answers the change and the commands, and never asks for a key.
	code, pb := r.do(t, "POST", "/v1/admin/models/proposals", `{"route":"main","provider":"anthropic","model":"claude-sonnet-5-5"}`)
	if code != 200 || !strings.Contains(pb, "sb model gate") || !strings.Contains(pb, "ANTHROPIC_API_KEY") {
		t.Fatalf("proposal: %d %s", code, pb)
	}
	if code, _ := r.do(t, "POST", "/v1/admin/models/proposals", `{"route":"main","provider":"mystery","model":"m"}`); code == 200 {
		t.Fatal("an unknown provider was proposed")
	}
	entries, _ := os.ReadDir(filepath.Join(state, "models", "proposals"))
	if len(entries) != 1 {
		t.Fatalf("proposals kept: %d", len(entries))
	}
	// SB-9304: the month's spend by provider.
	if code, costs := r.do(t, "GET", "/v1/admin/costs/providers", ""); code != 200 || !strings.Contains(costs, `"month":"`) {
		t.Fatalf("costs: %d %s", code, costs)
	}
	_ = sam
}
