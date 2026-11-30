package cell

import (
	"context"
	"encoding/json"
	"fmt"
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
)

// SB-8001 to SB-8007 through a running cell. A step asked about in three of last month's
// runs gets a change suggested; a job corrected the same way in three spaces tells its
// owners; the stewards see what the staff relies on and which role an agent would help next;
// a holder's delegate taps their agent's act only while they are away; letting an agent work
// drafts a first-week briefing; and a decision naming beta-freight makes an act touching it
// wait for a tap, until a newer decision supersedes it.
func TestTheCompanyLearnsThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	soon := time.Now().AddDate(0, 0, 10).Format(time.DateOnly)
	files := map[string]string{
		"Fin/roles/controller.md":   "---\ntype: role\nholders: kim@acme.example\nagent: head-finance\n---\n# Controller\n\n- Close the month [procedure: close]\n",
		"Fin/roles/payables.md":     "---\ntype: role\nholders: sam@acme.example\n---\n# Payables\n\n- Match invoices to purchase orders and pay suppliers [procedure: pay-run] [triggers: request:invoices]\n",
		"Fin/procedures/close.md":   "---\ntype: procedure\nowner: kim@acme.example\nreview_by: " + soon + "\n---\n# Month-end close\n\n1. Report the ledger totals [agent] [sources: Fin/ledger.md]\n",
		"Fin/procedures/pay-run.md": "---\ntype: procedure\nowner: sam@acme.example\nminutes: 30\n---\n# Pay run\n\n1. Report the invoices that match their orders [agent] [sources: Fin/ledger.md]\n",
		"Fin/ledger.md":             "# Ledger\n\nThe November ledger totals are 120 parcels billed for 48,000 dollars. Invoice INV-7 matches PO-7.\n",
		"Fin/decisions/beta.md":     "---\ntype: decision\nowner: kim@acme.example\nsubjects: [beta-freight]\n---\n# No new terms for beta-freight\n\nNo new terms for beta-freight until the first quarter.\n",
	}
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(share, filepath.Dir(path), ".acl"), []byte("read domain:acme.example\nowner kim@acme.example\n"), 0o644)
	}
	for path, text := range files {
		write(path, text)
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
	for _, n := range []string{"sam", "kim", "lee"} {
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
	for name, members := range map[string][]string{"all": {"sam", "kim", "lee"}, "leads": {"sam"}} {
		var ms []string
		for _, x := range members {
			ms = append(ms, `{"value":"`+ids[x]+`"}`)
		}
		if code, body := r.do(t, "POST", "/scim/v2/Groups", `{"displayName":"`+name+`","members":[`+strings.Join(ms, ",")+`]}`,
			"Authorization", "Bearer scim-token", "Content-Type", "application/scim+json"); code != http.StatusCreated {
			t.Fatalf("SCIM group: %d %s", code, body)
		}
	}
	sync := func() {
		t.Helper()
		if fails := (&ingestsvc.Service{Cell: r.cell, Alert: &alerts{}}).SyncAll(ctx); len(fails) > 0 {
			t.Fatal(fails)
		}
	}
	sync()
	x := r.cell.Parts().Stewards
	queue := func(key, kind string) []ask.StewardQuestion {
		t.Helper()
		qs, err := r.cell.Traces.StewardQueue(ctx, "acme-logistics", key)
		if err != nil {
			t.Fatal(err)
		}
		var out []ask.StewardQuestion
		for _, q := range qs {
			if q.Thread != nil && q.Thread.Kind == kind {
				out = append(out, q)
			}
		}
		return out
	}

	// SB-8005: kim lets the head work as her; her first week is drafted for her, once.
	as("kim")
	for i := 0; i < 2; i++ {
		if code, out := r.do(t, "PUT", "/v1/me/agents/fin/controller", ""); code != 200 {
			t.Fatalf("let it work: %d %s", code, out)
		}
	}
	if bs := queue(ask.PersonKey(ids["kim"]), ask.DraftBriefing); len(bs) != 1 || !strings.Contains(bs[0].Thread.Text, "procedure: close") {
		t.Fatalf("kim's briefing: %+v", bs)
	}
	code, out := r.do(t, "GET", "/v1/spaces/fin/roles/controller/briefing", "")
	if code != 200 || !strings.Contains(out, `"documents":[`) || !strings.Contains(out, `"title":"close"`) {
		t.Fatalf("briefing: %d %s", code, out)
	}
	as("lee")
	if code, _ := r.do(t, "GET", "/v1/spaces/fin/roles/controller/briefing", ""); code != http.StatusForbidden {
		t.Fatalf("lee read kim's briefing: %d", code)
	}

	// SB-8006: an act touching beta-freight waits for a tap with the decision shown.
	as("kim")
	_, out = r.do(t, "GET", "/v1/search?space=fin&q=November+ledger+totals", "")
	var found struct{ Results []struct{ Cite string } }
	if err := json.Unmarshal([]byte(out), &found); err != nil || len(found.Results) == 0 {
		t.Fatalf("search: %s", out)
	}
	var cites []string
	for _, f := range found.Results {
		if strings.Contains(f.Cite, "Fin/ledger.md") {
			cites = []string{f.Cite}
		}
	}
	w := ask.WorkItem{ID: "wk_close", Space: "fin", Role: "controller", Procedure: "docs:Fin/procedures/close.md"}
	a, err := x.ProposeAct(ctx, w, "linear-issue", "FIN", []byte(`{"text":"Chase beta-freight for the PO.","fields":{"ticket.priority":"high"}}`), cites, "")
	if err != nil || len(a.Bound) != 1 || !strings.Contains(a.Why, "covers beta-freight") {
		t.Fatalf("a bound act: %+v %v", a, err)
	}
	plain, err := x.ProposeAct(ctx, w, "linear-issue", "FIN", []byte(`{"text":"Close the month.","fields":{"ticket.priority":"high"}}`), cites, "")
	if err != nil || len(plain.Bound) != 0 {
		t.Fatalf("an act touching no subject: %+v %v", plain, err)
	}
	write("Fin/decisions/beta-2.md", "---\ntype: decision\nowner: kim@acme.example\nsupersedes: docs:Fin/decisions/beta.md\n---\n# New terms for beta-freight\n\nNew terms for beta-freight are open again.\n")
	sync()
	if a, err := x.ProposeAct(ctx, w, "linear-issue", "FIN", []byte(`{"text":"Chase beta-freight for the PO.","fields":{"ticket.priority":"high"}}`), cites, ""); err != nil || len(a.Bound) != 0 {
		t.Fatalf("a superseded decision still binds: %+v %v", a, err)
	}

	// SB-8004: kim names sam; only while kim is away can sam tap her agent's act.
	if code, out := r.do(t, "PUT", "/v1/me/agents/fin/controller/delegate", `{"email":"sam@acme.example"}`); code != 200 || !strings.Contains(out, `"delegate":"sam@acme.example"`) {
		t.Fatalf("delegate: %d %s", code, out)
	}
	sam, err := r.cell.ScopeAs(ctx, ids["sam"], "spc_fin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := x.TapAct(ctx, sam, plain.ID, plain.PayloadSHA256); err == nil {
		t.Fatal("sam tapped kim's act while she was in")
	}
	away := x
	away.Away = func(_ context.Context, email string, _ time.Time) (bool, error) {
		return email == "kim@acme.example", nil
	}
	if acts, err := away.DelegatedActs(ctx, sam); err != nil || len(acts) == 0 {
		t.Fatalf("sam's delegated acts: %+v %v", acts, err)
	}
	ran, err := away.TapAct(ctx, sam, plain.ID, plain.PayloadSHA256)
	if err != nil || ran.State != ask.ActRan || ran.Delegate != ids["sam"] || ran.User != ids["kim"] {
		t.Fatalf("sam's tap for kim: %+v %v", ran, err)
	}

	// SB-8003: the close procedure is what the staff relied on, coming due.
	as("sam")
	code, out = r.do(t, "GET", "/v1/spaces/fin/relied", "")
	var rl ask.ReliedList
	if err := json.Unmarshal([]byte(out), &rl); err != nil || code != 200 || len(rl.Sources) == 0 || !strings.Contains(rl.Sources[0].Cite, "Fin/procedures/close.md") || !rl.Sources[0].Due || rl.Sources[0].Acts < 3 {
		t.Fatalf("relied: %d %s", code, out)
	}
	as("lee")
	if code, _ := r.do(t, "GET", "/v1/spaces/fin/relied", ""); code != http.StatusForbidden {
		t.Fatalf("lee read the relied list: %d", code)
	}

	// SB-8007: payables has no agent and a procedure that passed its gate.
	as("sam")
	for i := 0; i < 5; i++ {
		if code, out := r.do(t, "POST", "/v1/spaces/fin/evals", `{"procedure":"docs:Fin/procedures/pay-run.md","step":1,"expect":"docs:Fin/ledger.md"}`); code != 200 {
			t.Fatalf("procedure case: %d %s", code, out)
		}
	}
	if _, err := r.cell.RunEvals(ctx); err != nil {
		t.Fatal(err)
	}
	code, out = r.do(t, "GET", "/v1/spaces/fin/staffing", "")
	var st ask.StaffingList
	if err := json.Unmarshal([]byte(out), &st); err != nil || code != 200 || len(st.Lines) != 1 || st.Lines[0].Role != "payables" || st.Lines[0].Minutes != 30 || st.Lines[0].Suggest == "" {
		t.Fatalf("staffing: %d %s", code, out)
	}

	// SB-8001: step 1 of close was asked about in three of last month's runs.
	first := time.Date(time.Now().UTC().Year(), time.Now().UTC().Month(), 1, 9, 0, 0, 0, time.UTC)
	last := first.AddDate(0, -1, 5)
	for i := 0; i < 3; i++ {
		it := ask.WorkItem{ID: fmt.Sprintf("wk_run%d", i), Tenant: "acme-logistics", Space: "fin", Head: "head-finance", Role: "controller", From: ask.FromStep, Title: "close",
			Procedure: "docs:Fin/procedures/close.md", Run: fmt.Sprintf("run_%d", i), State: ask.WorkDone, Outcome: ask.OutcomeAccepted, At: last, Updated: last,
			Answered: []ask.AnsweredQuestion{{Question: "close: Step 1 found nothing to cite. What should it use?", Answer: "The ledger.", At: last}}}
		if err := x.Work.PutWork(ctx, it); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if _, err := x.ProcedureChanges(ctx, first.AddDate(0, 0, 1)); err != nil {
			t.Fatal(err)
		}
	}
	if cs := queue("spc_fin", ask.DraftProcedureChange); len(cs) != 1 || !strings.Contains(cs[0].Question, "step 1 of docs:Fin/procedures/close.md") {
		t.Fatalf("the change: %+v", cs)
	}

	// SB-8002: job-triage corrected the same way in three spaces.
	for i, sp := range []string{"sup", "ops", "it"} {
		it := ask.WorkItem{ID: fmt.Sprintf("wk_triage%d", i), Tenant: "acme-logistics", Space: sp, Head: "job-triage", Role: "triage", From: ask.FromRequest, Title: "t",
			State: ask.WorkDone, Outcome: ask.OutcomeEdited, At: last, Updated: last}
		if err := x.Work.PutWork(ctx, it); err != nil {
			t.Fatal(err)
		}
	}
	ls, err := x.JobLessons(ctx, first)
	if err != nil || len(ls) != 1 || ls[0].Job != "job-triage" || ls[0].Kind != ask.LessonEdited || len(ls[0].Spaces) != 3 || strings.Contains(ls[0].Text(), "\"t\"") {
		t.Fatalf("lessons: %+v %v", ls, err)
	}
}
