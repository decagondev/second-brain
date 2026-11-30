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

// SB-7501 to SB-7507 through a running cell. A role names a job agent, whose coverage shows
// what it does; it rehearses before anyone hires it, and its hiring can't be decided yes
// until its checklist passes, and only by who decides; hired, it starts on probation, and its
// head routes a request to it, which it does as its own person and can't hand on, with the
// result coming back to the head's item. The chart marks it as AI and names whom it stands in
// for only to the stewards. When its holder leaves, the manager covers the seat, one tap per
// act and no grants; and the control room shows the workload.
func TestAnAgentForEveryJobThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	clerk := "---\ntype: role\nholders: ana@acme.example\nagent: job-accounts-payable\nreports_to: controller\n---\n# Accounts payable clerk\n\n" +
		"- Match invoices to their orders [procedure: ap-match] [triggers: request:invoices]\n- Answer supplier questions [triggers: request:suppliers]\n" +
		"- Pay suppliers [person]\n- Keep the vendor list tidy\n"
	files := map[string]string{
		"Fin/roles/controller.md":    "---\ntype: role\nholders: kim@acme.example\nagent: head-finance\nreports_to: cfo\n---\n# Controller\n",
		"Fin/roles/cfo.md":           "---\ntype: role\nholders: sam@acme.example\n---\n# CFO\n",
		"Fin/roles/ap-clerk.md":      clerk,
		"Fin/procedures/ap-match.md": "---\ntype: procedure\nowner: role:controller\n---\n# Match an invoice\n\n1. Match the invoice to its order [agent] [sources: Fin/invoices.md]\n",
		"Fin/invoices.md":            "# Invoices\n\nInvoice INV-7 from Beta Freight matches purchase order PO-7 and its receipt.\n",
		"Fin/suppliers.md":           "# Supplier terms\n\nSuppliers are paid on the first working day after their invoice matches its order.\n",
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
    requests: { categories: [Invoices, Suppliers], due_days: 2 }
    max_working: 1
    scope: { docs: ["/Fin/**", "/notes/fin/**"] }
`
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, m, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		return cfg
	})
	ctx := context.Background()
	ids := map[string]string{}
	for _, n := range []string{"sam", "kim", "ana", "lee", "op"} {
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
	for name, members := range map[string][]string{"all": {"sam", "kim", "ana", "lee", "op"}, "leads": {"sam"}, "sb-operators": {"op"}} {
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
	mine := func() []ask.WorkView {
		t.Helper()
		_, out := r.do(t, "GET", "/v1/me/work", "")
		var w struct{ Items []ask.WorkView }
		if err := json.Unmarshal([]byte(out), &w); err != nil {
			t.Fatal(err)
		}
		return w.Items
	}

	// SB-7502: the clerk's coverage, by code.
	as("lee")
	code, out := r.do(t, "GET", "/v1/spaces/fin/roles/ap-clerk/coverage", "")
	var cov ask.CoverageResponse
	if err := json.Unmarshal([]byte(out), &cov); err != nil || code != 200 || len(cov.Lines) != 4 || cov.DraftCount != 2 || cov.PersonCount != 2 || !cov.Lines[3].Gap || !cov.Lines[2].Person {
		t.Fatalf("coverage: %d %s", code, out)
	}
	for _, p := range []string{"kim:fin/controller", "ana:fin/ap-clerk"} {
		who, path, _ := strings.Cut(p, ":")
		as(who)
		if code, out := r.do(t, "PUT", "/v1/me/agents/"+path, ""); code != 200 {
			t.Fatalf("let it work: %d %s", code, out)
		}
	}

	// SB-7504: before it is hired, the head does an invoice request itself, and sam answers
	// it, citing the invoices; the clerk's agent rehearses over it.
	as("lee")
	if code, out := r.do(t, "POST", "/v1/spaces/fin/requests", `{"category":"Invoices","text":"Does invoice INV-7 match its purchase order?"}`); code != 200 || !strings.Contains(out, `"work":"wk_`) {
		t.Fatalf("request: %d %s", code, out)
	}
	as("kim")
	var first ask.WorkView
	for _, it := range mine() {
		first = it
	}
	if first.Head != "head-finance" || first.Routed != "" {
		t.Fatalf("the head should do it before the clerk is hired: %+v", first)
	}
	as("sam")
	_, out = r.do(t, "GET", "/v1/search?space=fin&q=invoice+INV-7+purchase+order", "")
	var found struct{ Results []struct{ Cite string } }
	if err := json.Unmarshal([]byte(out), &found); err != nil || len(found.Results) == 0 {
		t.Fatalf("search: %s", out)
	}
	cite := ""
	for _, f := range found.Results {
		if strings.Contains(f.Cite, "invoices.md") {
			cite = f.Cite
		}
	}
	_, out = r.do(t, "GET", "/v1/spaces/fin/questions", "")
	var qs struct{ Items []ask.StewardItem }
	_ = json.Unmarshal([]byte(out), &qs)
	for _, q := range qs.Items {
		if q.Request != nil {
			if code, out := r.do(t, "POST", "/v1/spaces/fin/questions/"+q.ID+"/reply", `{"text":"It matches.","cites":["`+cite+`"]}`); code != 200 {
				t.Fatalf("reply: %d %s", code, out)
			}
		}
	}
	as("kim") // the head's own item is no longer needed: it takes one place of max_working 1
	if code, out := r.do(t, "POST", "/v1/me/work/"+first.ID+"/discard", ""); code != 200 {
		t.Fatalf("discard: %d %s", code, out)
	}
	as("sam")
	code, out = r.do(t, "POST", "/v1/spaces/fin/heads/rehearse", `{"role":"ap-clerk"}`)
	var rh ask.Rehearsal
	if err := json.Unmarshal([]byte(out), &rh); err != nil || code != 200 || rh.Head != "job-accounts-payable" || rh.Cases != 1 || rh.Agree != 1 {
		t.Fatalf("rehearse the clerk: %d %s", code, out)
	}

	// The hiring: its procedure hasn't passed its gate, so it can't be decided yes; lee can't
	// decide it at all; with the procedure taken off the role, sam hires it.
	code, out = r.do(t, "POST", "/v1/spaces/fin/roles/ap-clerk/hire", `{"agent":"job-accounts-payable"}`)
	var hire ask.Hire
	if err := json.Unmarshal([]byte(out), &hire); err != nil || code != 200 || hire.State != ask.HireProposed || hire.Passed() {
		t.Fatalf("propose the hire: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/fin/hires/"+hire.ID+"/decide", `{"yes":true}`); code != http.StatusBadRequest || !strings.Contains(out, "checklist") {
		t.Fatalf("a yes with a failing checklist: %d %s", code, out)
	}
	as("lee")
	if code, _ := r.do(t, "POST", "/v1/spaces/fin/hires/"+hire.ID+"/decide", `{"yes":true}`); code != http.StatusForbidden {
		t.Fatalf("lee decided a hiring: %d", code)
	}
	write("Fin/roles/ap-clerk.md", strings.Replace(clerk, " [procedure: ap-match]", "", 1))
	sync()
	// SB-7901, SB-7902: ana confirms the induction pack, sets the knowledge check and runs it.
	as("ana")
	if code, out := r.do(t, "POST", "/v1/spaces/fin/hires/"+hire.ID+"/induction", ""); code != 200 || !strings.Contains(out, `"induction":{`) {
		t.Fatalf("induction: %d %s", code, out)
	}
	if code, out := r.do(t, "PUT", "/v1/spaces/fin/hires/"+hire.ID+"/knowledge", `{"questions":[{"question":"When are suppliers paid?","expect":["docs:Fin/suppliers.md"]}]}`); code != 200 {
		t.Fatalf("knowledge: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/fin/hires/"+hire.ID+"/knowledge/run", ""); code != 200 || !strings.Contains(out, `"passed":1,"of":1`) {
		t.Fatalf("knowledge check: %d %s", code, out)
	}
	as("sam")
	code, out = r.do(t, "POST", "/v1/spaces/fin/hires/"+hire.ID+"/decide", `{"yes":true}`)
	if err := json.Unmarshal([]byte(out), &hire); err != nil || code != 200 || hire.State != ask.HireHired || !hire.OnProbation(time.Now()) || hire.DecidedBy != ids["sam"] {
		t.Fatalf("hire: %d %s", code, out)
	}

	// SB-7506: the chart marks the agent, on probation; only the stewards see whom it stands in for.
	as("lee")
	if code, out := r.do(t, "GET", "/v1/spaces/fin/roles", ""); code != 200 || !strings.Contains(out, `"name":"job-accounts-payable","mark":"AI","status":"probation"`) || strings.Contains(out, "stands_in") || strings.Contains(out, "[triggers") {
		t.Fatalf("lee's chart: %d %s", code, out)
	}
	if code, out := r.do(t, "GET", "/v1/spaces/fin/people", ""); code != 200 || !strings.Contains(out, `"role":"ap-clerk","agent":"job-accounts-payable","mark":"AI"`) {
		t.Fatalf("who's who: %d %s", code, out)
	}
	as("sam")
	if code, out := r.do(t, "GET", "/v1/spaces/fin/roles", ""); code != 200 || !strings.Contains(out, `"stands_in":"ana@acme.example"`) {
		t.Fatalf("sam's chart: %d %s", code, out)
	}

	// SB-7503: the head routes an invoice request to the clerk, who works it as ana and can't
	// hand it on; accepted, its result comes back to the head's item.
	as("lee")
	if code, out := r.do(t, "POST", "/v1/spaces/fin/requests", `{"category":"Invoices","text":"Does invoice INV-7 match its order and receipt?"}`); code != 200 {
		t.Fatalf("second request: %d %s", code, out)
	}
	as("ana")
	var job ask.WorkView
	for _, it := range mine() {
		if it.Head == "job-accounts-payable" {
			job = it
		}
	}
	if job.ID == "" || job.Via != "head-finance" || job.Parent == "" {
		t.Fatalf("ana's work: %+v", mine())
	}
	if code, out := r.do(t, "POST", "/v1/me/work/"+job.ID+"/hand", `{"to":"fin"}`); code != http.StatusBadRequest {
		t.Fatalf("a job agent handed work on: %d %s", code, out)
	}
	if job.Result == nil {
		if code, out := r.do(t, "POST", "/v1/me/work/"+job.ID+"/answer", `{"text":"Match it against the invoices."}`); code != 200 {
			t.Fatalf("answer: %d %s", code, out)
		}
	}
	if code, out := r.do(t, "POST", "/v1/me/work/"+job.ID+"/accept", `{"edited":false}`); code != 200 {
		t.Fatalf("accept: %d %s", code, out)
	}
	as("sam")
	_, out = r.do(t, "GET", "/v1/spaces/fin/work", "")
	var board ask.WorkBoard
	if err := json.Unmarshal([]byte(out), &board); err != nil {
		t.Fatal(err)
	}
	back := false
	for _, d := range board.Done {
		back = back || d.ID == job.Parent && d.Routed == job.ID && d.Outcome == ask.OutcomeAccepted
	}
	if !back {
		t.Fatalf("the result didn't come back to the head's item: %s", out)
	}

	// SB-7505: ana leaves; kim covers the seat, lee can't; the clerk then waits on kim, one
	// tap per act, and no grant covers it.
	patch := `{"schemas":["urn:ietf:params:scim:api:messages:2.0:PatchOp"],"Operations":[{"op":"Replace","path":"active","value":false}]}`
	if code, body := r.do(t, "PATCH", "/scim/v2/Users/"+ids["ana"], patch, "Authorization", "Bearer scim-token", "Content-Type", "application/scim+json"); code != 200 {
		t.Fatalf("deactivate: %d %s", code, body)
	}
	as("lee")
	if code, _ := r.do(t, "PUT", "/v1/me/agents/fin/ap-clerk/cover", ""); code != http.StatusForbidden {
		t.Fatalf("lee covered the seat: %d", code)
	}
	as("kim")
	if code, out := r.do(t, "PUT", "/v1/me/agents/fin/ap-clerk/cover", ""); code != 200 || !strings.Contains(out, `"covering":true`) {
		t.Fatalf("cover: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/me/agents/fin/ap-clerk/grants", `{"space":"fin","role":"ap-clerk","action":"note-reply","limits":{"per_day":5,"audience":"internal"},"days":30,"reason":"Cover"}`); code == 200 || !strings.Contains(out, "tap") {
		t.Fatalf("a grant on a covered seat: %d %s", code, out)
	}
	as("lee")
	if code, out := r.do(t, "POST", "/v1/spaces/fin/requests", `{"category":"Suppliers","text":"When are suppliers paid?"}`); code != 200 {
		t.Fatalf("third request: %d %s", code, out)
	}
	as("kim")
	covered := false
	for _, it := range mine() {
		covered = covered || it.Head == "job-accounts-payable" && it.Via == "head-finance" && it.Outcome == ""
	}
	if !covered {
		t.Fatalf("the covered clerk's item doesn't wait on kim: %+v", mine())
	}
	if code, out := r.do(t, "GET", "/v1/spaces/fin/roles", ""); !strings.Contains(out, `"status":"covering"`) {
		t.Fatalf("the chart: %d %s", code, out)
	}

	// SB-7507: the control room shows each agent's queue against max_working.
	as("op")
	code, out = r.do(t, "GET", "/v1/admin/work", "")
	if code != 200 || !strings.Contains(out, `"workload":[`) || !strings.Contains(out, `"agent":"job-accounts-payable","max_working":1`) {
		t.Fatalf("control room: %d %s", code, out)
	}
}
