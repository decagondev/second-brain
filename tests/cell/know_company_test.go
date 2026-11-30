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

// SB-7901 to SB-7907 through a running cell. The clerk's induction pack cites its
// procedure, rule, precedent, decision and terms, and can't be confirmed while its procedure
// is past its review date; once it is reviewed, ana confirms it, and the knowledge check
// counts only answers that cite what each question expects. An act carries what it relied
// on, shows it to its person, and a stale procedure keeps it out of its grant and tells the
// procedure's owner. The front door sends a request to the one role that does it, and asks
// when two do. A job agent's item asks the legal head as its person, at most twice, unless
// its space turns that off. The same question answered twice drafts a note for the stewards.
func TestAgentsThatKnowTheCompanyThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	past := time.Now().AddDate(0, -1, 0).Format(time.DateOnly)
	future := time.Now().AddDate(1, 0, 0).Format(time.DateOnly)
	match := "---\ntype: procedure\nowner: kim@acme.example\nreview_by: %s\n---\n# Match an invoice\n\n1. Match the invoice to its purchase order [agent] [sources: Fin/invoices.md]\n"
	files := map[string]string{
		"Fin/roles/controller.md": "---\ntype: role\nholders: kim@acme.example\nagent: head-finance\n---\n# Controller\n",
		"Fin/roles/ap-clerk.md": "---\ntype: role\nholders: ana@acme.example\nagent: job-accounts-payable\nreports_to: controller\n---\n# Accounts payable clerk\n\n" +
			"- Match invoices to their purchase orders [procedure: ap-match] [triggers: request:invoices]\n- Pay supplier invoices on time [triggers: request:invoices]\n",
		"Fin/roles/payments.md":      "---\ntype: role\nholders: kim@acme.example\nagent: head-finance\n---\n# Payments\n\n- Answer supplier payment questions [triggers: request:invoices]\n",
		"Fin/procedures/ap-match.md": strings.Replace(match, "%s", past, 1),
		"Fin/rules/no-promises.md":   "---\ntype: rule\nowner: kim@acme.example\napplies_to: agents\nnever_words: [guarantee]\n---\n# No promises\n\nAn agent never promises a payment date.\n",
		"Fin/precedents/inv-3.md":    "---\ntype: precedent\nfrom: request\n---\n# Precedent: invoice INV-3\n\nAsked: does INV-3 match? Done: matched to PO-3.\n",
		"Fin/decisions/terms.md":     "---\ntype: decision\nowner: kim@acme.example\n---\n# Payment terms decision\n\nSuppliers are paid thirty days after their invoice matches its order.\n",
		"Fin/invoices.md":            "# Invoices\n\nInvoice INV-7 from Beta Freight matches purchase order PO-7 and its receipt.\n",
		"Legal/roles/counsel.md":     "---\ntype: role\nholders: leo@acme.example\nagent: head-legal\n---\n# Counsel\n",
		"Legal/contracts.md":         "# Supplier contracts\n\nThe Beta Freight contract sets payment terms of thirty days from a matched invoice.\n",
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
    glossary: { PO: purchase order }
    requests: { categories: [Invoices], due_days: 2 }
    scope: { docs: ["/Fin/**", "/notes/fin/**"] }
  legal:
    template: legal
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    consult: false
    scope: { docs: ["/Legal/**"] }
`
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, m, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		return cfg
	})
	ctx := context.Background()
	ids := map[string]string{}
	for _, n := range []string{"sam", "kim", "ana", "leo", "lee"} {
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
	for name, members := range map[string][]string{"all": {"sam", "kim", "ana", "leo", "lee"}, "leads": {"sam"}} {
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
	for _, p := range []string{"kim:fin/controller", "ana:fin/ap-clerk", "leo:legal/counsel"} {
		who, path, _ := strings.Cut(p, ":")
		as(who)
		if code, out := r.do(t, "PUT", "/v1/me/agents/"+path, ""); code != 200 {
			t.Fatalf("let it work (%s): %d %s", p, code, out)
		}
	}
	x := r.cell.Parts().Stewards

	// SB-7901: the pack, and a hire whose procedure is past its review date can't be confirmed.
	as("lee")
	code, out := r.do(t, "GET", "/v1/spaces/fin/roles/ap-clerk/induction", "")
	var pack ask.InductionPack
	if err := json.Unmarshal([]byte(out), &pack); err != nil || code != 200 || len(pack.Blocked) != 1 || !strings.Contains(pack.Blocked[0], "past its review date") {
		t.Fatalf("pack: %d %s", code, out)
	}
	kinds := map[string]int{}
	for _, l := range pack.Lines {
		kinds[l.Kind]++
	}
	if kinds[ask.PackProcedure] != 1 || kinds[ask.PackRule] != 1 || kinds[ask.PackPrecedent] != 1 || kinds[ask.PackDecision] != 1 || kinds[ask.PackTerm] != 1 || kinds[ask.PackResponsibility] != 2 {
		t.Fatalf("the pack's lines: %+v", pack.Lines)
	}
	as("sam")
	code, out = r.do(t, "POST", "/v1/spaces/fin/roles/ap-clerk/hire", `{"agent":"job-accounts-payable"}`)
	var hire ask.Hire
	if err := json.Unmarshal([]byte(out), &hire); err != nil || code != 200 {
		t.Fatalf("propose the hire: %d %s", code, out)
	}
	if code, _ := r.do(t, "POST", "/v1/spaces/fin/hires/"+hire.ID+"/induction", ""); code != http.StatusForbidden {
		t.Fatalf("sam confirmed ana's pack: %d", code)
	}
	as("ana")
	if code, out := r.do(t, "POST", "/v1/spaces/fin/hires/"+hire.ID+"/induction", ""); code != http.StatusBadRequest || !strings.Contains(out, "past its review date") {
		t.Fatalf("a pack with a stale procedure: %d %s", code, out)
	}
	write("Fin/procedures/ap-match.md", strings.Replace(match, "%s", future, 1))
	sync()
	code, out = r.do(t, "POST", "/v1/spaces/fin/hires/"+hire.ID+"/induction", "")
	if err := json.Unmarshal([]byte(out), &hire); err != nil || code != 200 || hire.Induction == nil || hire.Knowledge == nil || len(hire.Knowledge.Questions) == 0 {
		t.Fatalf("confirm: %d %s", code, out)
	}

	// SB-7902: one question expects a document nobody cites, so 1 of 2 isn't enough.
	if code, out := r.do(t, "PUT", "/v1/spaces/fin/hires/"+hire.ID+"/knowledge",
		`{"questions":[{"question":"Does invoice INV-7 match its purchase order?","expect":["docs:Fin/invoices.md"]},{"question":"Does invoice INV-7 match its purchase order?","expect":["docs:Fin/nothing.md"]}]}`); code != 200 {
		t.Fatalf("questions: %d %s", code, out)
	}
	code, out = r.do(t, "POST", "/v1/spaces/fin/hires/"+hire.ID+"/knowledge/run", "")
	if err := json.Unmarshal([]byte(out), &hire); err != nil || code != 200 || hire.Knowledge.Passed != 1 || hire.Knowledge.Of != 2 || hire.Knowledge.OK() {
		t.Fatalf("a check at half: %d %s", code, out)
	}
	if code, out := r.do(t, "PUT", "/v1/spaces/fin/hires/"+hire.ID+"/knowledge", `{"questions":[{"question":"Does invoice INV-7 match its purchase order?","expect":["docs:Fin/invoices.md"]}]}`); code != 200 {
		t.Fatalf("questions: %d %s", code, out)
	}
	code, out = r.do(t, "POST", "/v1/spaces/fin/hires/"+hire.ID+"/knowledge/run", "")
	if err := json.Unmarshal([]byte(out), &hire); err != nil || code != 200 || !hire.Knowledge.OK() {
		t.Fatalf("a check that passes: %d %s", code, out)
	}

	// SB-7903, SB-7904: an act for an item running the procedure relies on it; past its review
	// date, it keeps the act out of any grant and its owner is told.
	as("kim")
	_, out = r.do(t, "GET", "/v1/search?space=fin&q=invoice+INV-7+purchase+order", "")
	var found struct{ Results []struct{ Cite string } }
	if err := json.Unmarshal([]byte(out), &found); err != nil {
		t.Fatal(err)
	}
	var cites []string
	for _, f := range found.Results {
		if strings.Contains(f.Cite, "Fin/invoices.md") {
			cites = []string{f.Cite}
		}
	}
	if len(cites) == 0 {
		t.Fatalf("search: %s", out)
	}
	w := ask.WorkItem{ID: "wk_relied", Space: "fin", Role: "controller", Procedure: "docs:Fin/procedures/ap-match.md"}
	a, err := x.ProposeAct(ctx, w, "linear-issue", "FIN", []byte(`{"fields":{"ticket.priority":"high"}}`), cites, "")
	if err != nil || len(a.ReliedOn) != 1 || a.ReliedOn[0].Kind != "procedure" || a.ReliedOn[0].Stale != "" {
		t.Fatalf("relied on: %+v %v", a, err)
	}
	as("kim")
	if code, out := r.do(t, "GET", "/v1/me/acts", ""); code != 200 || !strings.Contains(out, `"relied_on":[{"cite":"docs:Fin/procedures/ap-match.md@`) {
		t.Fatalf("kim's acts: %d %s", code, out)
	}
	write("Fin/procedures/ap-match.md", strings.Replace(match, "%s", past, 1))
	sync()
	a, err = x.ProposeAct(ctx, w, "linear-issue", "FIN", []byte(`{"fields":{"ticket.priority":"high"}}`), cites, "")
	if err != nil || a.State != ask.ActProposed || len(a.ReliedOn) != 1 || !strings.Contains(a.ReliedOn[0].Stale, "past its review date") {
		t.Fatalf("a stale procedure: %+v %v", a, err)
	}
	ns, err := x.StaleNotices(ctx, time.Now())
	if err != nil || len(ns) != 1 || len(ns[0].To) != 1 || ns[0].To[0] != ids["kim"] {
		t.Fatalf("the owner's notice: %+v %v", ns, err)
	}
	write("Fin/procedures/ap-match.md", strings.Replace(match, "%s", future, 1))
	sync()

	// SB-7905: one role pays invoices; two answer supplier payments, so lee chooses.
	as("lee")
	code, out = r.do(t, "POST", "/v1/requests", `{"text":"Please match invoice INV-17 to its purchase order"}`)
	var door ask.DoorResponse
	if err := json.Unmarshal([]byte(out), &door); err != nil || code != 200 || door.Sent == nil || door.Sent.Space != "fin" || door.Sent.Role != "ap-clerk" || door.ID == "" {
		t.Fatalf("front door: %d %s", code, out)
	}
	if strings.Contains(out, "ana@") || strings.Contains(out, "kim@") {
		t.Fatalf("the front door named a person: %s", out)
	}
	code, out = r.do(t, "POST", "/v1/requests", `{"text":"About supplier invoices"}`)
	var tie ask.DoorResponse
	if err := json.Unmarshal([]byte(out), &tie); err != nil || code != 200 || tie.Sent != nil || len(tie.Choices) != 2 {
		t.Fatalf("two roles: %d %s", code, out)
	}
	code, out = r.do(t, "POST", "/v1/requests", `{"text":"About supplier invoices","space":"fin","role":"payments"}`)
	var chosen ask.DoorResponse
	if err := json.Unmarshal([]byte(out), &chosen); err != nil || code != 200 || chosen.Sent == nil || chosen.Sent.Role != "payments" {
		t.Fatalf("lee's choice: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/requests", `{"text":"Bake a cake"}`); code != 200 || !strings.Contains(out, `"choices":[]`) || strings.Contains(out, `"sent"`) {
		t.Fatalf("nobody does it: %d %s", code, out)
	}

	// SB-7906: the clerk's item asks the legal head as ana, twice at most.
	now := time.Now().UTC()
	job := ask.WorkItem{ID: "wk_job", Tenant: "acme-logistics", Space: "fin", Head: "job-accounts-payable", Role: "ap-clerk", From: ask.FromRequest, Title: "Pay Beta Freight",
		State: ask.WorkWaiting, WaitsOn: []string{"ana@acme.example"}, At: now, Updated: now}
	if err := x.Work.PutWork(ctx, job); err != nil {
		t.Fatal(err)
	}
	as("ana")
	consult := `{"space":"legal","question":"What payment terms does the Beta Freight contract set?"}`
	code, out = r.do(t, "POST", "/v1/me/work/wk_job/consult", consult)
	var c ask.ItemConsult
	if err := json.Unmarshal([]byte(out), &c); err != nil || code != 200 || c.Agent != "head-legal" || len(c.Cites) == 0 || !strings.Contains(strings.Join(c.Cites, ","), "Legal/contracts.md") {
		t.Fatalf("consult: %d %s", code, out)
	}
	if code, _ := r.do(t, "POST", "/v1/me/work/wk_job/consult", consult); code != 200 {
		t.Fatalf("a second consult: %d", code)
	}
	if code, out := r.do(t, "POST", "/v1/me/work/wk_job/consult", consult); code != http.StatusBadRequest || !strings.Contains(out, "at most 2") {
		t.Fatalf("a third consult: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/me/work/wk_job/consult", `{"space":"fin","question":"x"}`); code != http.StatusBadRequest {
		t.Fatalf("a consult of its own space: %d %s", code, out)
	}
	legal := job
	legal.ID, legal.Space, legal.Head, legal.Role = "wk_legaljob", "legal", "job-contract-intake", "counsel"
	if err := x.Work.PutWork(ctx, legal); err != nil {
		t.Fatal(err)
	}
	if code, out := r.do(t, "POST", "/v1/me/work/wk_legaljob/consult", `{"space":"fin","question":"When are suppliers paid?"}`); code != http.StatusBadRequest || !strings.Contains(out, "don't ask other departments") {
		t.Fatalf("a consult from a space that turned it off: %d %s", code, out)
	}

	// SB-7907: kim answers the same question on two items; the second drafts a note, once.
	learned := func() int {
		t.Helper()
		qs, err := r.cell.Traces.StewardQueue(ctx, "acme-logistics", "spc_fin")
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, q := range qs {
			if q.Thread != nil && q.Thread.Kind == ask.DraftLearned {
				n++
			}
		}
		return n
	}
	as("kim")
	for i, id := range []string{"wk_ask1", "wk_ask2", "wk_ask3"} {
		it := ask.WorkItem{ID: id, Tenant: "acme-logistics", Space: "fin", Head: "head-finance", Role: "controller", From: ask.FromRequest, Title: "Invoice from Beta Freight",
			State: ask.WorkWaiting, WaitsOn: []string{"kim@acme.example"}, At: now, Updated: now,
			Question: &ask.HeadQuestion{Text: "Which ledger does a Beta Freight invoice go to?", Why: "no_cite", At: now}}
		if err := x.Work.PutWork(ctx, it); err != nil {
			t.Fatal(err)
		}
		if code, out := r.do(t, "POST", "/v1/me/work/"+id+"/answer", `{"text":"Freight invoices go to the transport ledger."}`); code != 200 {
			t.Fatalf("answer: %d %s", code, out)
		}
		if want := min(i, 1); learned() != want {
			t.Fatalf("after %d answers, %d notes drafted", i+1, learned())
		}
	}
}
