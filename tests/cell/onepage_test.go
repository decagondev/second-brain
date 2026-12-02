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
)

// SB-8403 to SB-8407 through a running cell. A request to a role with no agent keeps its
// role's promise: the asker is told, its holder is nudged and the stewards told when it is
// missed, and it counts with the role's promises. The operator's morning carries the team
// as counts. The flow lists procedures' steps, and the review list what the staff had
// nothing to go on. A steward's batch from the finance template matches the clerk to the
// accounts payable job. A holder picks a delegate from a list, and a new holder asks the
// last one for a handover brief, which reaches them once the last holder agrees.
func TestTheTeamOnOnePageThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	files := map[string]string{
		"Fin/roles/controller.md": "---\ntype: role\nholders: kim@acme.example\nagent: head-finance\n---\n# Controller\n\n- Pay supplier invoices [triggers: request:invoices] [within: 8h]\n",
		"Fin/roles/treasurer.md":  "---\ntype: role\nholders: ana@acme.example\n---\n# Treasurer\n\n- Review supplier contracts [triggers: request:contracts] [within: 16h]\n",
		"Fin/roles/ap-clerk.md": "---\ntype: role\nholders: ana@acme.example\nreports_to: controller\n---\n# Accounts payable clerk\n\n" +
			"- Match invoices to orders and receipts and file the exceptions\n",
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
    requests: { categories: [Invoices, Contracts], due_days: 5 }
    scope: { docs: ["/Fin/**", "/notes/fin/**"] }
`
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, m, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		return cfg
	})
	ctx := context.Background()
	people := []string{"sam", "kim", "ana", "lee", "op"}
	ids := map[string]string{}
	for _, n := range people {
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
	for name, members := range map[string][]string{"all": people, "leads": {"sam"}, "sb-operators": {"op"}} {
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

	// SB-8404: a request to the treasurer, who has no agent, keeps the role's 16 hours.
	as("lee")
	code, out := r.do(t, "POST", "/v1/requests", `{"text":"Please review the supplier contracts for C-1","space":"fin","role":"treasurer"}`)
	var door ask.DoorResponse
	if err := json.Unmarshal([]byte(out), &door); err != nil || code != 200 || door.Sent == nil || door.Work != "" || door.PromisedHours != 16 {
		t.Fatalf("front door: %d %s", code, out)
	}
	q, ok, err := r.cell.Traces.GetStewardQuestion(ctx, "acme-logistics", door.ID)
	if err != nil || !ok || q.Request == nil || q.Request.PromisedBy == nil || q.Request.Due.After(*q.Request.PromisedBy) {
		t.Fatalf("the question's promise: %+v %v", q.Request, err)
	}
	by := *q.Request.PromisedBy
	ns, err := x.Promises(ctx, ask.AddWorkingHours(q.At, 13, time.UTC))
	if err != nil || len(ns) != 1 || ns[0].Key != "promise-near/"+q.ID || len(ns[0].To) != 1 || ns[0].To[0] != ids["ana"] {
		t.Fatalf("the nudge: %+v %v", ns, err)
	}
	if ns, err := x.Promises(ctx, by.Add(time.Minute)); err != nil || len(ns) != 1 || ns[0].Key != "promise-missed/"+q.ID || ns[0].To[0] != ids["sam"] {
		t.Fatalf("missed: %+v %v", ns, err)
	}
	if ns, err := x.Promises(ctx, by.Add(time.Hour)); err != nil || len(ns) != 0 {
		t.Fatalf("told twice: %+v %v", ns, err)
	}
	as("sam")
	if code, out := r.do(t, "GET", "/v1/spaces/fin/promises", ""); code != 200 || !strings.Contains(out, `"role":"treasurer","promised":1`) {
		t.Fatalf("promises: %d %s", code, out)
	}

	// SB-8403: an item past its promise shows on the operator's morning as a count by role.
	now := time.Now().UTC()
	past := now.Add(-time.Hour)
	if err := x.Work.PutWork(ctx, ask.WorkItem{ID: "wk_late", Tenant: "acme-logistics", Space: "fin", Head: "head-finance", Role: "controller", From: ask.FromRequest,
		Source: "docs:Fin/invoices.md", Title: "Pay INV-7", State: ask.WorkQueued, At: now.Add(-48 * time.Hour), Updated: past, PromisedBy: &past}); err != nil {
		t.Fatal(err)
	}
	as("op")
	code, out = r.do(t, "GET", "/v1/orchestrator/brief", "")
	var brief ask.Brief
	if err := json.Unmarshal([]byte(out), &brief); err != nil || code != 200 || brief.Team == nil {
		t.Fatalf("the morning: %d %s", code, out)
	}
	missed := false
	for _, p := range brief.Team.Promises {
		missed = missed || (p.Space == "fin" && p.Role == "controller" && p.Missed == 1)
	}
	if !missed || strings.Contains(out, "@acme.example") {
		t.Fatalf("the team on the morning: %+v", brief.Team)
	}

	// SB-8406: the flow has steps; the review list has what was missing.
	if code, out := r.do(t, "GET", "/v1/admin/flow", ""); code != 200 || !strings.Contains(out, `"steps":`) {
		t.Fatalf("flow: %d %s", code, out)
	}
	as("sam")
	if code, out := r.do(t, "GET", "/v1/spaces/fin/review?section=missing", ""); code != 200 || !strings.Contains(out, `"lines":`) {
		t.Fatalf("review missing: %d %s", code, out)
	}

	// SB-8405: the finance template matches the clerk to accounts payable.
	code, out = r.do(t, "GET", "/v1/spaces/fin/hires/template", "")
	var tb ask.TemplateBatch
	if err := json.Unmarshal([]byte(out), &tb); err != nil || code != 200 || tb.Template != "finance" {
		t.Fatalf("template batch: %d %s", code, out)
	}
	clerk := false
	for _, h := range tb.Hires {
		clerk = clerk || (h.Role == "ap-clerk" && h.Agent == "job-accounts-payable")
	}
	if !clerk {
		t.Fatalf("the clerk's job: %+v", tb)
	}
	as("lee")
	if code, _ := r.do(t, "GET", "/v1/spaces/fin/hires/template", ""); code == 200 {
		t.Fatal("lee read the template batch")
	}

	// SB-8407: kim's delegate list leaves kim out; lee holds no stand-in.
	as("kim")
	code, out = r.do(t, "GET", "/v1/me/agents/fin/controller/delegates", "")
	if code != 200 || !strings.Contains(out, "ana@acme.example") || strings.Contains(out, "kim@acme.example") {
		t.Fatalf("delegates: %d %s", code, out)
	}
	as("lee")
	if code, _ := r.do(t, "GET", "/v1/me/agents/fin/controller/delegates", ""); code == 200 {
		t.Fatal("lee listed delegates")
	}

	// SB-8407: the controller changed hands from ana to kim; kim asks ana, once.
	if err := r.cell.Traces.PutStewardQuestion(ctx, ask.StewardQuestion{ID: "qs_hand", Tenant: "acme-logistics", Asker: ask.RuleAsker, Space: ask.SpaceKey("fin"), At: now,
		Question: "controller changed hands", Handover: &ask.RoleHandover{Role: "controller", From: []string{"ana@acme.example"}, To: []string{"kim@acme.example"}, At: now}}); err != nil {
		t.Fatal(err)
	}
	as("kim")
	code, out = r.do(t, "POST", "/v1/spaces/fin/roles/controller/handover", "")
	var asked ask.HandoverAskResponse
	if err := json.Unmarshal([]byte(out), &asked); err != nil || code != 200 || asked.Asked != "ana@acme.example" {
		t.Fatalf("ask for the handover: %d %s", code, out)
	}
	if code, _ := r.do(t, "POST", "/v1/spaces/fin/roles/controller/handover", ""); code == 200 {
		t.Fatal("asked twice")
	}
	if code, _ := r.do(t, "POST", "/v1/me/handover/"+asked.ID, `{"yes":true}`); code == 200 {
		t.Fatal("kim answered ana's ask")
	}
	as("ana")
	if code, out := r.do(t, "POST", "/v1/me/handover/"+asked.ID, `{"yes":true}`); code != 200 || !strings.Contains(out, `"answer":"agreed"`) {
		t.Fatalf("ana agrees: %d %s", code, out)
	}
	qs, err := r.cell.Traces.StewardQueue(ctx, "acme-logistics", ask.PersonKey(ids["kim"]))
	if err != nil {
		t.Fatal(err)
	}
	got := false
	for _, q := range qs {
		got = got || (q.Thread != nil && q.Thread.Kind == ask.DraftSuccessor && strings.Contains(q.Thread.Text, "Handover for controller in fin"))
	}
	if !got {
		t.Fatalf("kim's handover: %+v", qs)
	}
	if code, _ := r.do(t, "POST", "/v1/me/handover/"+asked.ID, `{"yes":false}`); code == 200 {
		t.Fatal("answered twice")
	}
}
