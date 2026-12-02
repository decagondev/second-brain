package cell

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/second-brain/internal/adapters/model/modeltest"
	"example.com/second-brain/internal/adapters/model/ollama/ollamatest"
	"example.com/second-brain/internal/adapters/oidc/oidctest"
	"example.com/second-brain/internal/cell/ingestsvc"
	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/cell/wire/celltest"
)

const anyModelManifest = `tenant: acme-logistics
channel: stable
idp: oidc://login.acme.example
region: eu
connectors: { docs: folder }
agents: [ask]
`

const dockReply = `{"claims":[{"text":"The quokka dock opens at seven.","cites":["C1"]}]}`

func dockShare(t *testing.T) string {
	t.Helper()
	share := t.TempDir()
	if err := os.MkdirAll(filepath.Join(share, "Ops"), 0o755); err != nil {
		t.Fatal(err)
	}
	for p, text := range map[string]string{"Ops/dock.md": "The quokka dock opens at seven.", "Ops/.acl": "read domain:acme.example\n"} {
		if err := os.WriteFile(filepath.Join(share, p), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return share
}

type askAnswer struct {
	Trace  string
	Notice *string
	Answer struct{ Claims []struct{ Text string } }
}

func (r running) askDock(t *testing.T) (askAnswer, string) {
	t.Helper()
	// fresh: never a reused answer (SB-5603), so every ask reaches a model.
	code, out := r.do(t, "POST", "/v1/ask", `{"question":"When does the quokka dock open?","fresh":true}`)
	var a askAnswer
	if err := json.Unmarshal([]byte(out), &a); err != nil || code != 200 {
		t.Fatalf("ask: %d %s", code, out)
	}
	return a, out
}

// grepState fails if any file under dir holds s.
func grepState(t *testing.T, dir, s string) {
	t.Helper()
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if b, err := os.ReadFile(p); err == nil && strings.Contains(string(b), s) {
			t.Errorf("%s holds %q", p, s)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// SB-9101, SB-9102 (LAW-07): a registry provider named with an id, its key read from the
// environment at call time. The key reaches the provider and nowhere else: not the answer,
// the trace, health, the inventory or any file the cell keeps.
func TestRegistryProviderWithAnEnvironmentKey(t *testing.T) {
	keyValue := "xai-" + "law07-" + "k3y-value-9f2c"
	t.Setenv("SB_TEST_XAI_API_KEY", keyValue)
	f := modeltest.New(keyValue, dockReply)
	t.Cleanup(f.Close)
	share := dockShare(t)
	var state string
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, anyModelManifest, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		cfg.Model.Provider, cfg.Model.Base, cfg.Model.ID, cfg.Model.Key = "xai", f.URL, "grok-4", "env:SB_TEST_XAI_API_KEY"
		cfg.Model.Price.InPerM, cfg.Model.Price.OutPerM = 3, 15
		state = cfg.State
		celltest.Gate(t, cfg) // LAW-49 proposed: a model answers only once gated
		return cfg
	})
	r.signIn(t, "sam")
	if fails := (&ingestsvc.Service{Cell: r.cell, Alert: &alerts{}}).SyncAll(context.Background()); len(fails) > 0 {
		t.Fatal(fails)
	}
	a, out := r.askDock(t)
	if len(a.Answer.Claims) != 1 || !strings.Contains(a.Answer.Claims[0].Text, "seven") {
		t.Fatalf("answer: %s", out)
	}
	if got := f.Headers()[0].Get("Authorization"); got != "Bearer "+keyValue {
		t.Fatal("the provider didn't get the key from the environment")
	}
	var seen []string
	seen = append(seen, out)
	_, tr := r.do(t, "GET", "/v1/traces/"+a.Trace, "")
	seen = append(seen, tr)
	r.operator(t)
	for _, p := range []string{"/v1/admin/health", "/v1/admin/inventory", "/v1/admin/inventory?format=csv"} {
		_, body := r.do(t, "GET", p, "")
		seen = append(seen, body)
	}
	for _, s := range seen {
		if strings.Contains(s, keyValue) || strings.Contains(s, "law07") {
			t.Fatalf("the key leaked: %s", s)
		}
	}
	grepState(t, state, "law07")
}

// SB-9103, SB-9104: Ollama as the provider, with glm-5.2:cloud and nomic-embed-text as on
// the user's machine. The cell learns from Ollama that the model runs on Ollama's servers
// and the embedder's size; thinking is turned off on every call; the reasoning the model
// sends anyway never reaches the answer, the trace or a file.
func TestOllamaThroughARunningCell(t *testing.T) {
	f := ollamatest.New(dockReply)
	t.Cleanup(f.Close)
	f.Chat.Think("reasoning", "SECRET-REASONING about the dock")
	share := dockShare(t)
	var state string
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, anyModelManifest, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		cfg.Model.Provider, cfg.Model.Base, cfg.Model.ID, cfg.Model.Price.Stated = "ollama", f.URL+"/v1", "glm-5.2:cloud", true
		cfg.Embed.Provider, cfg.Embed.Base, cfg.Embed.Model = "ollama", f.URL+"/v1", "nomic-embed-text"
		state = cfg.State
		celltest.Gate(t, cfg) // LAW-49 proposed: a model answers only once gated
		return cfg
	})
	if r.cell.Config.Model.ProviderRegion != "ollama-cloud" || r.cell.Config.Embed.Dim != 768 || r.cell.Config.Model.Local {
		t.Fatalf("probe: %+v %+v", r.cell.Config.Model.ProviderRegion, r.cell.Config.Embed)
	}
	r.signIn(t, "sam")
	if fails := (&ingestsvc.Service{Cell: r.cell, Alert: &alerts{}}).SyncAll(context.Background()); len(fails) > 0 {
		t.Fatal(fails)
	}
	a, out := r.askDock(t)
	if len(a.Answer.Claims) != 1 || strings.Contains(out, "SECRET") {
		t.Fatalf("answer: %s", out)
	}
	bodies := f.Chat.Bodies()
	if len(bodies) == 0 || !strings.Contains(bodies[len(bodies)-1], `"reasoning_effort":"none"`) || !strings.Contains(bodies[len(bodies)-1], `"glm-5.2:cloud"`) {
		t.Fatalf("thinking wasn't turned off: %v", bodies)
	}
	if !strings.Contains(strings.Join(f.Paths(), " "), "/v1/embeddings") {
		t.Fatalf("Ollama didn't embed: %v", f.Paths())
	}
	if _, tr := r.do(t, "GET", "/v1/traces/"+a.Trace, ""); strings.Contains(tr, "SECRET") {
		t.Fatalf("the trace holds the reasoning: %s", tr)
	}
	grepState(t, state, "SECRET-REASONING")
}

// SB-9103: a model that isn't pulled stops the start, naming the command that fixes it.
func TestOllamaModelNotPulled(t *testing.T) {
	f := ollamatest.New(dockReply)
	t.Cleanup(f.Close)
	idp := oidctest.New(tenant, "sb-acme-logistics", "oidc-secret")
	t.Cleanup(idp.Server.Close)
	cfg := celltest.FixtureFor(t, idp, "https://cell.example", anyModelManifest, nil)
	cfg.Model.Provider, cfg.Model.Base, cfg.Model.ID = "ollama", f.URL+"/v1", "qwen3:4b"
	_, err := wire.Build(context.Background(), cfg, wire.Options{HTTP: idp.Server.Client()})
	if err == nil || !strings.Contains(err.Error(), "ollama pull qwen3:4b") {
		t.Fatalf("Build: %v", err)
	}
	cfg.Model.ID, cfg.Model.Local = "glm-5.2:cloud", true
	if _, err := wire.Build(context.Background(), cfg, wire.Options{HTTP: idp.Server.Client()}); err == nil || !strings.Contains(err.Error(), "cloud model") {
		t.Fatalf("Build: %v", err)
	}
}

func ollamatestNew(t *testing.T) *ollamatest.Fake {
	t.Helper()
	f := ollamatest.New(dockReply)
	t.Cleanup(f.Close)
	return f
}
