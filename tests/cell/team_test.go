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

// SB-8301 to SB-8306 through a running cell. A project staffed with the controller's role
// shows the request that reaches it to its lead. The role promises an answer in eight
// working hours: the front door says so, its people are nudged at six and the stewards (it
// reports to no role) are told when it is missed, and the stewards see the role's promises. The finance head's
// holder gets the morning's stand-up; a space that turned it off gets none. Operators see
// where work waits. A hiring carries its business case, and a batch decided once leaves out
// what can't be hired.
func TestTheStaffWorksAsATeamThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	files := map[string]string{
		"Fin/roles/controller.md": "---\ntype: role\nholders: kim@acme.example\nagent: head-finance\n---\n# Controller\n\n- Pay supplier invoices [triggers: request:invoices] [within: 8h]\n",
		"Fin/roles/ap-clerk.md": "---\ntype: role\nholders: ana@acme.example\nagent: job-accounts-payable\nreports_to: controller\n---\n# Accounts payable clerk\n\n" +
			"- Match invoices to their orders\n",
		"Fin/invoices.md":       "# Invoices\n\nInvoice INV-7 from Beta Freight matches purchase order PO-7 and its receipt.\n",
		"Ops/roles/ops-lead.md": "---\ntype: role\nholders: lee@acme.example\nagent: head-operations\n---\n# Operations lead\n",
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
  ops:
    template: operations
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    standup: false
    scope: { docs: ["/Ops/**"] }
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
	for _, p := range []string{"kim:fin/controller", "lee:ops/ops-lead"} {
		who, path, _ := strings.Cut(p, ":")
		as(who)
		if code, out := r.do(t, "PUT", "/v1/me/agents/"+path, ""); code != 200 {
			t.Fatalf("let it work (%s): %d %s", p, code, out)
		}
	}

	// SB-8306: kim starts a project staffed with the clerk's role.
	as("kim")
	code, out := r.do(t, "POST", "/v1/spaces/fin/projects", `{"name":"Supplier onboarding","roles":["fin/controller"],"ends":"`+time.Now().AddDate(0, 2, 0).Format(time.DateOnly)+`"}`) // wall clock ok: the cell under test runs on the real clock
	var pv ask.ProjectView
	if err := json.Unmarshal([]byte(out), &pv); err != nil || code != 200 {
		t.Fatalf("project: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/fin/projects", `{"name":"Bad","roles":["fin/nobody"]}`); code != http.StatusBadRequest {
		t.Fatalf("a project with a role that doesn't exist: %d %s", code, out)
	}

	// SB-8302: the request is promised in eight working hours.
	as("lee")
	code, out = r.do(t, "POST", "/v1/requests", `{"text":"Please pay supplier invoices INV-9"}`)
	var door ask.DoorResponse
	if err := json.Unmarshal([]byte(out), &door); err != nil || code != 200 || door.Sent == nil || door.Sent.Role != "controller" || door.PromisedHours != 8 {
		t.Fatalf("front door: %d %s", code, out)
	}
	items, err := x.Work.WorkIn(ctx, "acme-logistics", "fin")
	if err != nil {
		t.Fatal(err)
	}
	var item ask.WorkItem
	for _, w := range items {
		if w.From == ask.FromRequest && w.Role == "controller" {
			item = w
		}
	}
	if item.ID == "" {
		t.Fatalf("no item for the controller: %+v", items)
	}
	due := ask.AddWorkingHours(item.At, 8, time.UTC)
	ns, err := x.Promises(ctx, ask.AddWorkingHours(item.At, 7, time.UTC))
	if err != nil || len(ns) != 1 || !strings.HasPrefix(ns[0].Key, "promise-near/") {
		t.Fatalf("the nudge: %+v %v", ns, err)
	}
	if ns, err := x.Promises(ctx, due.Add(time.Minute)); err != nil || len(ns) != 1 || !strings.HasPrefix(ns[0].Key, "promise-missed/") || len(ns[0].To) != 1 || ns[0].To[0] != ids["sam"] {
		t.Fatalf("missed: %+v %v", ns, err)
	}
	if ns, err := x.Promises(ctx, due.Add(time.Hour)); err != nil || len(ns) != 0 {
		t.Fatalf("told twice: %+v %v", ns, err)
	}
	as("sam")
	if code, out := r.do(t, "GET", "/v1/spaces/fin/promises", ""); code != 200 || !strings.Contains(out, `"role":"controller","promised":1`) {
		t.Fatalf("promises: %d %s", code, out)
	}

	// SB-8306: the role's work since the project started is the project's, for its lead
	// only: an item from a document kim can open shows; lee's request, which only its asker
	// and the stewards open, is counted (LAW-35).
	now := time.Now().UTC() // wall clock ok: the cell under test runs on the real clock
	if err := x.Work.PutWork(ctx, ask.WorkItem{ID: "wk_doc", Tenant: "acme-logistics", Space: "fin", Head: "head-finance", Role: "controller", From: ask.FromTicket,
		Source: "docs:Fin/invoices.md", Title: "Check the invoices", State: ask.WorkQueued, At: now, Updated: now}); err != nil {
		t.Fatal(err)
	}
	as("kim")
	code, out = r.do(t, "GET", "/v1/projects/"+pv.ID+"/work", "")
	if code != 200 || !strings.Contains(out, `"id":"wk_doc"`) || !strings.Contains(out, `"title":"Check the invoices"`) || strings.Contains(out, item.ID) ||
		!strings.Contains(out, `"hidden":1`) || !strings.Contains(out, `"roles":["fin/controller"]`) {
		t.Fatalf("the project's work: %d %s", code, out)
	}
	as("lee")
	if code, _ := r.do(t, "GET", "/v1/projects/"+pv.ID+"/work", ""); code == 200 {
		t.Fatal("lee read the project's work")
	}

	// SB-8301: tomorrow's working morning, kim's stand-up for fin; ops turned it off.
	morning := time.Now().UTC().Add(24 * time.Hour) // wall clock ok: the cell under test runs on the real clock
	for morning.Weekday() == time.Saturday || morning.Weekday() == time.Sunday {
		morning = morning.Add(24 * time.Hour)
	}
	morning = time.Date(morning.Year(), morning.Month(), morning.Day(), 9, 0, 0, 0, time.UTC)
	done := ask.WorkItem{ID: "wk_done", Tenant: "acme-logistics", Space: "fin", Head: "head-finance", Role: "controller", From: ask.FromRequest, Title: "Close the November ledger",
		State: ask.WorkDone, At: morning.Add(-20 * time.Hour), Updated: morning.Add(-2 * time.Hour)}
	if err := x.Work.PutWork(ctx, done); err != nil {
		t.Fatal(err)
	}
	ns, err = x.Standups(ctx, morning)
	if err != nil || len(ns) != 1 || ns[0].To[0] != ids["kim"] || !strings.Contains(ns[0].Key, "standup/fin/") {
		t.Fatalf("stand-ups: %+v %v", ns, err)
	}
	qs, err := r.cell.Traces.StewardQueue(ctx, "acme-logistics", ask.PersonKey(ids["kim"]))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, q := range qs {
		if q.Thread != nil && q.Thread.Kind == ask.DraftStandup {
			found = strings.Contains(q.Thread.Text, "Close the November ledger [wk_done]") && !strings.Contains(q.Thread.Text, "@")
		}
	}
	if !found {
		t.Fatalf("kim's stand-up: %+v", qs)
	}
	if ns, err := x.Standups(ctx, morning.Add(time.Hour)); err != nil || len(ns) != 0 {
		t.Fatalf("a second stand-up the same morning: %+v %v", ns, err)
	}

	// SB-8303: where work waits, for operators.
	as("op")
	if code, out := r.do(t, "GET", "/v1/admin/flow", ""); code != 200 || !strings.Contains(out, `"space":"fin"`) {
		t.Fatalf("flow: %d %s", code, out)
	}
	as("lee")
	if code, _ := r.do(t, "GET", "/v1/admin/flow", ""); code != http.StatusForbidden {
		t.Fatalf("lee read the flow: %d", code)
	}

	// SB-8304, SB-8305: a batch with the clerk and a role that doesn't exist; the clerk's
	// hiring carries its business case, and deciding the batch leaves it out (no rehearsal).
	as("sam")
	code, out = r.do(t, "POST", "/v1/spaces/fin/hires/batch", `{"hires":[{"role":"ap-clerk","agent":"job-accounts-payable"},{"role":"nobody","agent":"job-accounts-payable"}]}`)
	var batch ask.BatchResponse
	if err := json.Unmarshal([]byte(out), &batch); err != nil || code != 200 || len(batch.Hires) != 1 || len(batch.LeftOut) != 1 || batch.LeftOut[0].Role != "nobody" {
		t.Fatalf("batch: %d %s", code, out)
	}
	if c := batch.Hires[0].Case; c == nil || len(c.Evidence) == 0 {
		t.Fatalf("the business case: %+v", batch.Hires[0].Case)
	}
	code, out = r.do(t, "POST", "/v1/spaces/fin/hires/batch/"+batch.Batch+"/decide", "")
	var decided ask.BatchResponse
	if err := json.Unmarshal([]byte(out), &decided); err != nil || code != 200 || len(decided.Hires) != 0 || len(decided.LeftOut) != 1 || !strings.Contains(decided.LeftOut[0].Why, "checklist") {
		t.Fatalf("decide the batch: %d %s", code, out)
	}

	// SB-8306: closed, the project has no work.
	as("kim")
	if code, out := r.do(t, "POST", "/v1/projects/"+pv.ID+"/close", `{"lessons":[]}`); code != 200 {
		t.Fatalf("close: %d %s", code, out)
	}
	if code, out := r.do(t, "GET", "/v1/projects/"+pv.ID+"/work", ""); code != 200 || !strings.Contains(out, `"ended":true`) || !strings.Contains(out, `"items":[]`) {
		t.Fatalf("a closed project's work: %d %s", code, out)
	}
}
