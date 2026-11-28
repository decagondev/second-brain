package cell

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/second-brain/internal/adapters/oidc/oidctest"
	"example.com/second-brain/internal/cell/ingestsvc"
	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/cell/wire/celltest"
	"example.com/second-brain/internal/core/ask"
)

// SB-6306, SB-6307 through a running cell. The evals job drafts test questions from the
// space's documents; the steward keeps one, and the next run measures recall, which health
// shows with no question in it. A proposal that turns on the exact lane is refused until an
// operator compares it; after the comparison it is made and carries the result.
func TestTestQuestionsAndCompareThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("Ops/.acl", "read domain:acme.example\n")
	write("Ops/rota.md", "# Night rota\n\nThe wombat shift starts at ten and ends at six.\n")
	m := `tenant: acme-logistics
channel: stable
idp: oidc://login.acme.example
region: eu
connectors: { docs: folder }
agents: [ask]
spaces:
  ops:
    template: operations
    label: internal
    members: [group:ops]
    stewards: [group:ops-leads]
    agents: []
    scope: { docs: ["/Ops/**"] }
`
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, m, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		return cfg
	})
	ctx := context.Background()
	ids := map[string]string{}
	for _, n := range []string{"sam", "kim"} {
		r.signIn(t, n)
		ids[n] = r.idp.User
	}
	as := func(name string) {
		t.Helper()
		r.idp.User = ids[name]
		if code, body := r.do(t, "GET", "/login", ""); code != http.StatusNotFound {
			t.Fatalf("sign-in as %s: %d %s", name, code, body)
		}
	}
	for name, members := range map[string][]string{"ops": {"sam", "kim"}, "ops-leads": {"sam"}, "sb-operators": {"kim"}} {
		var ms []string
		for _, x := range members {
			ms = append(ms, `{"value":"`+ids[x]+`"}`)
		}
		if code, body := r.do(t, "POST", "/scim/v2/Groups", `{"displayName":"`+name+`","members":[`+strings.Join(ms, ",")+`]}`,
			"Authorization", "Bearer scim-token", "Content-Type", "application/scim+json"); code != http.StatusCreated {
			t.Fatalf("SCIM group: %d %s", code, body)
		}
	}
	if fails := (&ingestsvc.Service{Cell: r.cell, Alert: &alerts{}}).SyncAll(ctx); len(fails) > 0 {
		t.Fatal(fails)
	}
	// The extractive model can't draft, so the steward's own case comes from the store as
	// the drafter would leave it; the job's drafting is covered in internal/core/ask.
	if _, err := r.cell.RunEvals(ctx); err != nil {
		t.Fatal(err)
	}
	as("sam")
	code, out := r.do(t, "GET", "/v1/spaces/ops/test-questions", "")
	if code != 200 {
		t.Fatalf("test questions: %d %s", code, out)
	}
	if err := r.cell.Traces.PutEvalCase(ctx, pendingCase()); err != nil {
		t.Fatal(err)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/ops/test-questions/rq_wombat", `{"keep": true}`); code != 200 {
		t.Fatalf("keep: %d %s", code, out)
	}
	if _, err := r.cell.RunEvals(ctx); err != nil {
		t.Fatal(err)
	}
	as("kim")
	code, out = r.do(t, "GET", "/v1/admin/health", "")
	if code != 200 || !strings.Contains(out, `"recall":[{"space":"ops","cases":1`) || strings.Contains(out, "wombat") {
		t.Fatalf("health: %d %s", code, out)
	}
	as("sam")
	prop := `{"space":{"template":"operations","label":"internal","members":["group:ops"],"stewards":["group:ops-leads"],"agents":[],"scope":{"docs":["/Ops/**"]},"retrieval":["exact"]}}`
	if code, out := r.do(t, "POST", "/v1/spaces/ops/proposals", prop); code != http.StatusBadRequest || !strings.Contains(out, "sb retrieval compare") {
		t.Fatalf("a proposal with no comparison: %d %s", code, out)
	}
	as("kim")
	code, out = r.do(t, "POST", "/v1/admin/retrieval/compare", `{"space":"ops","with":"exact"}`)
	var cmp struct {
		ID    string
		After struct{ Cases int }
	}
	if err := json.Unmarshal([]byte(out), &cmp); err != nil || code != 200 || cmp.After.Cases != 1 {
		t.Fatalf("compare: %d %s", code, out)
	}
	as("sam")
	code, out = r.do(t, "POST", "/v1/spaces/ops/proposals", prop)
	if code != 200 || !strings.Contains(out, `"compared":[{"id":"`+cmp.ID+`","with":"exact"`) {
		t.Fatalf("the proposal after a comparison: %d %s", code, out)
	}
}

// pendingCase is a drafted test question on the rota, as the drafter leaves one.
func pendingCase() ask.EvalCase {
	return ask.EvalCase{ID: "rq_wombat", Tenant: "acme-logistics", Space: "spc_ops", Question: "When does the wombat shift start?",
		Expect: "docs:Ops/rota.md", ExpectVersion: 1, Pending: true, Agent: "ask"}
}
