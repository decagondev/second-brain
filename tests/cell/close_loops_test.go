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

// SB-8101 to SB-8107 through a running cell. A steward sees which agents on the chart may
// be proposed for hire, and a holder names and clears a delegate. The knowledge check's
// questions are drafted by the small tier, each citing a document of the pack. A request no
// role's words match is routed by the small tier, or goes to the stewards of the asker's own
// space. Planning carries the staffing list, and operators see it across spaces. A new
// holder's briefing names who held the role before and lists their documents. A holder
// publishes the procedure drafted for their own duty, and the stewards are told; nobody else
// can.
func TestCloseTheLoopsThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	future := time.Now().AddDate(1, 0, 0).Format(time.DateOnly)
	files := map[string]string{
		"Fin/roles/controller.md": "---\ntype: role\nholders: kim@acme.example\nagent: head-finance\n---\n# Controller\n",
		"Fin/roles/ap-clerk.md": "---\ntype: role\nholders: ana@acme.example\nagent: job-accounts-payable\nreports_to: controller\n---\n# Accounts payable clerk\n\n" +
			"- Match invoices to their purchase orders [procedure: ap-match] [triggers: request:invoices]\n",
		"Fin/roles/payments.md":      "---\ntype: role\nholders: kim@acme.example\n---\n# Payments\n\n- Answer supplier payment questions [procedure: pay-run] [triggers: request:invoices]\n",
		"Fin/procedures/ap-match.md": "---\ntype: procedure\nowner: kim@acme.example\nreview_by: " + future + "\n---\n# Match an invoice\n\n1. Match the invoice to its purchase order [agent] [sources: Fin/invoices.md]\n",
		"Fin/procedures/pay-run.md":  "---\ntype: procedure\nowner: kim@acme.example\n---\n# Pay run\n\n1. Report the invoices that match their orders [agent] [sources: Fin/invoices.md]\n",
		"Fin/invoices.md":            "# Invoices\n\nInvoice INV-7 from Beta Freight matches purchase order PO-7 and its receipt.\n",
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
	for name, members := range map[string][]string{"all": {"sam", "kim", "ana", "lee"}, "leads": {"sam"}, "sb-operators": {"sam"}} {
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
	queue := func(kind string) []ask.StewardQuestion {
		t.Helper()
		qs, err := r.cell.Traces.StewardQueue(ctx, "acme-logistics", "spc_fin")
		if err != nil {
			t.Fatal(err)
		}
		var out []ask.StewardQuestion
		for _, q := range qs {
			if kind == "" && q.Thread == nil || q.Thread != nil && q.Thread.Kind == kind {
				out = append(out, q)
			}
		}
		return out
	}

	// SB-8101: the steward sees the unhired job agent as one to propose; ana doesn't.
	as("sam")
	if code, out := r.do(t, "GET", "/v1/spaces/fin/roles", ""); code != 200 || !strings.Contains(out, `"name":"job-accounts-payable"`) || !strings.Contains(out, `"hirable":true`) {
		t.Fatalf("the steward's chart: %d %s", code, out)
	}
	as("ana")
	if code, out := r.do(t, "GET", "/v1/spaces/fin/roles", ""); code != 200 || strings.Contains(out, `"hirable"`) {
		t.Fatalf("ana's chart: %d %s", code, out)
	}
	// ...and ana, letting her agent work, names kim as her delegate, then clears it.
	if code, out := r.do(t, "PUT", "/v1/me/agents/fin/ap-clerk", ""); code != 200 {
		t.Fatalf("let it work: %d %s", code, out)
	}
	if code, out := r.do(t, "PUT", "/v1/me/agents/fin/ap-clerk/delegate", `{"email":"kim@acme.example"}`); code != 200 {
		t.Fatalf("delegate: %d %s", code, out)
	}
	if code, out := r.do(t, "GET", "/v1/me/agents", ""); code != 200 || !strings.Contains(out, `"delegate":"kim@acme.example"`) {
		t.Fatalf("ana's agents: %d %s", code, out)
	}
	if code, out := r.do(t, "PUT", "/v1/me/agents/fin/ap-clerk/delegate", `{"email":""}`); code != 200 {
		t.Fatalf("clear: %d %s", code, out)
	}
	if code, out := r.do(t, "GET", "/v1/me/agents", ""); code != 200 || strings.Contains(out, `"delegate"`) {
		t.Fatalf("a cleared delegate: %d %s", code, out)
	}

	// SB-8102: sam proposes the hire; ana confirms the pack and gets questions the small
	// tier drafted, each expecting a document of the pack.
	as("sam")
	code, out := r.do(t, "POST", "/v1/spaces/fin/roles/ap-clerk/hire", `{"agent":"job-accounts-payable"}`)
	var hire ask.Hire
	if err := json.Unmarshal([]byte(out), &hire); err != nil || code != 200 {
		t.Fatalf("propose the hire: %d %s", code, out)
	}
	as("ana")
	code, out = r.do(t, "POST", "/v1/spaces/fin/hires/"+hire.ID+"/induction", "")
	if err := json.Unmarshal([]byte(out), &hire); err != nil || code != 200 || hire.Knowledge == nil || len(hire.Knowledge.Questions) == 0 {
		t.Fatalf("confirm: %d %s", code, out)
	}
	for _, q := range hire.Knowledge.Questions {
		if q.By != ask.DraftedByModel || len(q.Expect) != 1 || !strings.HasPrefix(q.Expect[0], "docs:Fin/procedures/") {
			t.Fatalf("a question: %+v", q)
		}
	}

	// SB-8103: "for the clerk" shares no word with a responsibility; the small tier routes it
	// by the role's name. A cake goes to the stewards of lee's own space.
	as("lee")
	code, out = r.do(t, "POST", "/v1/requests", `{"text":"Something for the clerk"}`)
	var door ask.DoorResponse
	if err := json.Unmarshal([]byte(out), &door); err != nil || code != 200 || door.Sent == nil || door.Sent.Role != "ap-clerk" || door.By != ask.DoorByModel {
		t.Fatalf("the small tier's choice: %d %s", code, out)
	}
	code, out = r.do(t, "POST", "/v1/requests", `{"text":"Bake a cake"}`)
	door = ask.DoorResponse{}
	if err := json.Unmarshal([]byte(out), &door); err != nil || code != 200 || door.Sent != nil || door.Stewards != "fin" || door.Question == "" {
		t.Fatalf("to the stewards: %d %s", code, out)
	}
	found := false
	for _, q := range queue("") {
		found = found || q.ID == door.Question && q.Asker == ids["lee"] && q.Question == "Bake a cake"
	}
	if !found {
		t.Fatal("the cake isn't in fin's queue")
	}

	// SB-8104: payments has a procedure that passed its gate; planning carries it, and only
	// operators see the company's list.
	as("sam")
	for i := 0; i < 5; i++ {
		if code, out := r.do(t, "POST", "/v1/spaces/fin/evals", `{"procedure":"docs:Fin/procedures/pay-run.md","step":1,"expect":"docs:Fin/invoices.md"}`); code != 200 {
			t.Fatalf("procedure case: %d %s", code, out)
		}
	}
	if _, err := r.cell.RunEvals(ctx); err != nil {
		t.Fatal(err)
	}
	if code, out := r.do(t, "GET", "/v1/spaces/fin/planning", ""); code != 200 || !strings.Contains(out, `"staffing":[`) || !strings.Contains(out, `"role":"payments"`) {
		t.Fatalf("planning: %d %s", code, out)
	}
	if code, out := r.do(t, "GET", "/v1/admin/staffing", ""); code != 200 || !strings.Contains(out, `"space":"fin","role":"payments"`) {
		t.Fatalf("the company's staffing: %d %s", code, out)
	}
	as("lee")
	if code, _ := r.do(t, "GET", "/v1/admin/staffing", ""); code != http.StatusForbidden {
		t.Fatalf("lee read the company's staffing: %d", code)
	}

	// SB-8105: the role changed hands from kim to ana; ana's briefing names kim and lists
	// the documents kim owns that ana can open.
	now := time.Now().UTC()
	if err := r.cell.Traces.PutStewardQuestion(ctx, ask.StewardQuestion{ID: "qs_hand", Tenant: "acme-logistics", Asker: ask.IssueAsker, Space: "spc_fin", At: now,
		Question: "The role ap-clerk changed hands: move its open items?", Handover: &ask.RoleHandover{Role: "ap-clerk", From: []string{"kim@acme.example"}, To: []string{"ana@acme.example"}, At: now}}); err != nil {
		t.Fatal(err)
	}
	as("ana")
	code, out = r.do(t, "GET", "/v1/spaces/fin/roles/ap-clerk/briefing", "")
	var b ask.Briefing
	if err := json.Unmarshal([]byte(out), &b); err != nil || code != 200 || len(b.LastHolders) != 1 || b.LastHolders[0] != "kim@acme.example" || len(b.Handover) == 0 ||
		!strings.Contains(b.Text, "who held the role before you") {
		t.Fatalf("briefing: %d %s", code, out)
	}

	// SB-8107: a procedure drafted for ana's duty: ana publishes it and the stewards are
	// told; lee can't reply to it.
	if err := r.cell.Traces.PutStewardQuestion(ctx, ask.StewardQuestion{ID: "qs_duty", Tenant: "acme-logistics", Asker: ids["ana"], Space: "spc_fin", At: now,
		Question: ask.DutyTitle("ap-clerk", "Pay supplier invoices on time"),
		Thread: &ask.SavedThread{Kind: ask.DraftProcedure, Text: "1. Pay each matched invoice within thirty days.",
			Front: []string{"type: procedure", "name: ap-clerk-pay-supplier-invoices", "owner: ana@acme.example"}}}); err != nil {
		t.Fatal(err)
	}
	if code, out := r.do(t, "GET", "/v1/me/roles", ""); code != 200 || !strings.Contains(out, `"duties":[{"id":"qs_duty"`) {
		t.Fatalf("ana's duties: %d %s", code, out)
	}
	as("lee")
	if code, _ := r.do(t, "POST", "/v1/spaces/fin/questions/qs_duty/reply", `{"text":"x","cites":[]}`); code != http.StatusForbidden {
		t.Fatalf("lee replied to ana's duty: %d", code)
	}
	as("ana")
	if code, out := r.do(t, "POST", "/v1/spaces/fin/questions/qs_duty/reply", `{"text":"1. Pay each matched invoice within thirty days.","cites":[]}`); code != 200 {
		t.Fatalf("ana's reply: %d %s", code, out)
	}
	code, out = r.do(t, "POST", "/v1/spaces/fin/questions/qs_duty/note", `{"title":"Pay supplier invoices on time"}`)
	var p struct{ Narrower int }
	if err := json.Unmarshal([]byte(out), &p); err != nil || code != 200 {
		t.Fatalf("preview: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/fin/questions/qs_duty/note", `{"title":"Pay supplier invoices on time","confirm":0}`); code != 200 || !strings.Contains(out, `"state":"Ran"`) {
		t.Fatalf("publish: %d %s", code, out)
	}
	if told := queue(ask.DraftDutyPublished); len(told) != 1 || !strings.Contains(told[0].Thread.Text, "ana@acme.example published") {
		t.Fatalf("the stewards weren't told: %+v", told)
	}
	if code, _ := r.do(t, "POST", "/v1/spaces/fin/questions/qs_hand/reply", `{"text":"x","cites":[]}`); code != http.StatusForbidden {
		t.Fatalf("ana replied as a steward to another question: %d", code)
	}
}
