package cell

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/second-brain/internal/adapters/oidc/oidctest"
	"example.com/second-brain/internal/cell/ingestsvc"
	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/cell/wire/celltest"
)

// SB-6401 to SB-6406 through a running cell. An ask with Accept: text/event-stream streams
// its steps, then the same answer as without the stream; no step holds the answer; the
// sources step names only a document the asker can open. Typing suggests a title the asker
// can open and not one they can't, with no trace. The admin sees where answer time goes,
// with no question in it.
func TestStreamingSuggestAndTimeThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	for p, text := range map[string]string{
		"Ops/.acl":          "read domain:acme.example\n",
		"Ops/rota.md":       "# Night rota\n\nThe wombat shift starts at ten and ends at six.\n",
		"Ops/secret.md":     "# Wombat secret plan\n\nThe wombat bonus is held.\n",
		"Ops/secret.md.acl": "read sam@acme.example\n",
	} {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(share, p)), 0o755)
		if err := os.WriteFile(filepath.Join(share, p), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	m := `tenant: acme-logistics
channel: stable
idp: oidc://login.acme.example
region: eu
connectors: { docs: folder }
agents: [ask]
`
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, m, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		return cfg
	})
	ids := map[string]string{}
	for _, n := range []string{"lee", "kim"} {
		r.signIn(t, n)
		ids[n] = r.idp.User
	}
	if code, body := r.do(t, "POST", "/scim/v2/Groups", `{"displayName":"sb-operators","members":[{"value":"`+ids["kim"]+`"}]}`,
		"Authorization", "Bearer scim-token", "Content-Type", "application/scim+json"); code != http.StatusCreated {
		t.Fatalf("SCIM group: %d %s", code, body)
	}
	as := func(name string) {
		t.Helper()
		r.idp.User = ids[name]
		if code, body := r.do(t, "GET", "/login", ""); code != http.StatusNotFound {
			t.Fatalf("sign-in as %s: %d %s", name, code, body)
		}
	}
	if fails := (&ingestsvc.Service{Cell: r.cell, Alert: &alerts{}}).SyncAll(context.Background()); len(fails) > 0 {
		t.Fatal(fails)
	}
	as("lee")
	code, out := r.do(t, "POST", "/v1/ask", `{"question":"When does the wombat shift start?"}`, "Accept", "text/event-stream")
	if code != 200 || !strings.Contains(out, "event: step\ndata: {\"step\":\"searching\"") || !strings.Contains(out, "event: answer\ndata: {") {
		t.Fatalf("stream: %d %s", code, out)
	}
	answerAt := strings.Index(out, "event: answer")
	if answerAt < 0 {
		t.Fatalf("no answer event: %s", out)
	}
	steps := out[:answerAt]
	for _, want := range []string{`"step":"checking"`, `"step":"sources"`, `"step":"writing"`, `"step":"checking_cites"`} {
		if !strings.Contains(steps, want) {
			t.Fatalf("no %s in %s", want, steps)
		}
	}
	if strings.Contains(steps, `"claims"`) || strings.Contains(steps, "secret") {
		t.Fatalf("a step held the answer or a document lee can't open: %s", steps)
	}
	if !strings.Contains(out[answerAt:], `"claims"`) {
		t.Fatalf("the answer: %s", out[answerAt:])
	}
	if code, out := r.do(t, "GET", "/v1/suggest?q=rot", ""); code != 200 || !strings.Contains(out, `"title":"rota"`) {
		t.Fatalf("suggest: %d %s", code, out)
	}
	if code, out := r.do(t, "GET", "/v1/suggest?q=secr", ""); code != 200 || strings.Contains(out, `"title":"secret"`) {
		t.Fatalf("suggested a title lee can't open: %d %s", code, out)
	}
	as("kim")
	code, out = r.do(t, "GET", "/v1/admin/answer-time", "")
	if code != 200 || !strings.Contains(out, `"part":"model"`) || strings.Contains(out, "wombat") {
		t.Fatalf("answer time: %d %s", code, out)
	}
}
