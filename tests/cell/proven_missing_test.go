package cell

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/second-brain/internal/adapters/oidc/oidctest"
	"example.com/second-brain/internal/cell/ingestsvc"
	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/cell/wire/celltest"
	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/tenancy"
)

// SB-8205 to SB-8207 through a running cell. The controller's agent proposes three acts with
// nothing to go on and asks kim a question on a payment: the duty they belong to is counted
// for the stewards, by role and duty only, and early next month kim is asked once to write
// it down. The role's readiness shows its duties, the gap and what was missing, with the
// evidence. When the role passes from kim to ana, kim is asked what only she knows; the
// answer she confirms becomes a draft for the stewards, and declining drafts nothing.
func TestProvenAndMissingThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	files := map[string]string{
		"Fin/roles/controller.md": "---\ntype: role\nholders: kim@acme.example\nagent: head-finance\n---\n# Controller\n\n" +
			"- Approve supplier payments [triggers: request:invoices]\n- Close the month\n",
		"Fin/invoices.md": "# Invoices\n\nInvoice INV-7 from Beta Freight matches purchase order PO-7 and its receipt.\n",
	}
	for path, text := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(share, filepath.Dir(path), ".acl"), []byte("read domain:acme.example\nowner kim@acme.example\n"), 0o644)
	}
	m := `tenant: acme-logistics
channel: stable
idp: oidc://login.acme.example
region: eu
connectors: { docs: folder }
agents: [ask]
notes: true
spaces:
  fin:
    template: finance
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    requests: { categories: [Invoices], due_days: 2 }
    scope: { docs: ["/Fin/**", "/notes/fin/**"] }
`
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, m, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		return cfg
	})
	ctx := context.Background()
	ids := map[string]string{}
	for _, n := range []string{"sam", "kim", "ana", "lee"} {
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
	for name, members := range map[string][]string{"all": {"sam", "kim", "ana", "lee"}, "leads": {"sam"}} {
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
	x := r.cell.Parts().Stewards
	as("kim")
	if code, out := r.do(t, "PUT", "/v1/me/agents/fin/controller", ""); code != 200 {
		t.Fatalf("let it work: %d %s", code, out)
	}

	// SB-8205: three acts with nothing to go on, and a question to kim, on a payment.
	now := time.Now().UTC()
	pay := ask.WorkItem{ID: "wk_pay", Tenant: "acme-logistics", Space: "fin", Head: "head-finance", Role: "controller", From: ask.FromRequest, Title: "Pay Beta Freight",
		Category: "Invoices", State: ask.WorkWaiting, WaitsOn: []string{"kim@acme.example"}, At: now, Updated: now,
		Question: &ask.HeadQuestion{Text: "Which account pays Beta Freight?", Why: "no_cite", At: now}}
	if err := x.Work.PutWork(ctx, pay); err != nil {
		t.Fatal(err)
	}
	_, out := r.do(t, "GET", "/v1/search?space=fin&q=invoice+INV-7+purchase+order", "")
	var found struct{ Results []struct{ Cite string } }
	if err := json.Unmarshal([]byte(out), &found); err != nil || len(found.Results) == 0 {
		t.Fatalf("search: %s", out)
	}
	cites := []string{found.Results[0].Cite} // a plain document: nothing an act may rely on (LAW-43)
	for i := 0; i < 3; i++ {
		a, err := x.ProposeAct(ctx, pay, "linear-issue", "FIN", []byte(`{"fields":{"ticket.priority":"high"}}`), cites, "")
		if err != nil || len(a.ReliedOn) != 0 {
			t.Fatalf("an act with nothing to go on: %+v %v", a, err)
		}
	}
	as("sam")
	code, out := r.do(t, "GET", "/v1/spaces/fin/missing", "")
	var ml ask.MissingList
	if err := json.Unmarshal([]byte(out), &ml); err != nil || code != 200 || len(ml.Lines) != 1 || ml.Lines[0].Duty != "Approve supplier payments" ||
		ml.Lines[0].Held != 3 || ml.Lines[0].Asked != 1 || ml.Lines[0].Total != 4 || strings.Contains(out, "kim@") {
		t.Fatalf("missing: %d %s", code, out)
	}
	as("lee")
	if code, _ := r.do(t, "GET", "/v1/spaces/fin/missing", ""); code != http.StatusForbidden {
		t.Fatalf("lee read the missing list: %d", code)
	}
	next := time.Date(now.Year(), now.Month(), 1, 9, 0, 0, 0, time.UTC).AddDate(0, 1, 0)
	away := x
	away.Now = func() time.Time { return next }
	ns, err := away.MissingNotices(ctx, next)
	if err != nil || len(ns) != 1 || len(ns[0].To) != 1 || ns[0].To[0] != ids["kim"] || !strings.Contains(ns[0].Text, "Which account pays Beta Freight?") {
		t.Fatalf("kim's notice: %+v %v", ns, err)
	}

	// SB-8207: the controller's readiness, for a member.
	code, out = r.do(t, "GET", "/v1/spaces/fin/roles/controller/readiness", "")
	var rd ask.Readiness
	if err := json.Unmarshal([]byte(out), &rd); err != nil || code != 200 || rd.Duties != 2 || rd.Covered != 1 || rd.Missing != 4 ||
		!strings.Contains(strings.Join(rd.Evidence, "|"), "Close the month: nothing written down says how") {
		t.Fatalf("readiness: %d %s", code, out)
	}

	// SB-8206: the role passes from kim to ana; kim is asked what only she knows.
	scopeOf := func(email string) (tenancy.Scope, bool) {
		s, ok, err := x.ScopeOf(ctx, email)
		return s, ok && err == nil
	}
	if err := x.HandOver(ctx, "fin", "controller", []string{"kim@acme.example"}, []string{"ana@acme.example"}, scopeOf); err != nil {
		t.Fatal(err)
	}
	as("kim")
	code, out = r.do(t, "GET", "/v1/me/capture", "")
	var caps struct{ Captures []ask.CaptureView }
	if err := json.Unmarshal([]byte(out), &caps); err != nil || code != 200 || len(caps.Captures) != 1 {
		t.Fatalf("kim's capture: %d %s", code, out)
	}
	c := caps.Captures[0]
	qs := map[string]int{}
	for _, q := range c.Questions {
		qs[q.From]++
	}
	if qs["gap"] != 1 || qs["missing"] != 1 || len(c.Questions) > ask.MaxCapture {
		t.Fatalf("the questions: %+v", c.Questions)
	}
	as("ana")
	if code, _ := r.do(t, "POST", "/v1/me/capture/"+c.ID, `{"answers":[{"n":1,"text":"x"}]}`); code == http.StatusOK {
		t.Fatalf("ana answered kim's capture: %d", code)
	}
	as("kim")
	code, out = r.do(t, "POST", "/v1/me/capture/"+c.ID, `{"answers":[{"n":1,"text":"The month closes on the third working day, after the ledger is reconciled."},{"n":2,"text":"  "}]}`)
	if code != 200 || !strings.Contains(out, `"drafted":1`) {
		t.Fatalf("kim's answers: %d %s", code, out)
	}
	qq, err := r.cell.Traces.StewardQueue(ctx, "acme-logistics", "spc_fin")
	if err != nil {
		t.Fatal(err)
	}
	drafts := 0
	for _, q := range qq {
		if q.Thread != nil && q.Thread.Kind == ask.DraftCaptured {
			drafts++
			if q.Asker != ids["kim"] || !strings.Contains(q.Thread.Text, "third working day") {
				t.Fatalf("the draft: %+v", q)
			}
		}
	}
	if drafts != 1 {
		t.Fatalf("%d drafts", drafts)
	}
	if code, _ := r.do(t, "POST", "/v1/me/capture/"+c.ID, `{"decline":true}`); code != http.StatusBadRequest {
		t.Fatalf("a second answer: %d", code)
	}
	// Back to kim, then to ana again: this time kim declines, and nothing is drafted.
	if err := x.HandOver(ctx, "fin", "controller", []string{"kim@acme.example"}, []string{"ana@acme.example"}, scopeOf); err != nil {
		t.Fatal(err)
	}
	_, out = r.do(t, "GET", "/v1/me/capture", "")
	caps.Captures = nil
	if err := json.Unmarshal([]byte(out), &caps); err != nil || len(caps.Captures) != 1 {
		t.Fatalf("the second capture: %s", out)
	}
	if code, out := r.do(t, "POST", "/v1/me/capture/"+caps.Captures[0].ID, `{"decline":true}`); code != 200 || !strings.Contains(out, `"drafted":0`) {
		t.Fatalf("decline: %d %s", code, out)
	}
	if code, out := r.do(t, "GET", "/v1/me/capture", ""); code != 200 || !strings.Contains(out, `"captures":[]`) {
		t.Fatalf("after declining: %d %s", code, out)
	}
}
