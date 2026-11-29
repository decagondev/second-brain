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

// SB-7201 to SB-7207 through a running cell. A head works only as its role's one holder who
// let it; an agent run waits for its procedure's gate, then does the agent steps in order,
// asks once when a check fails and goes on from its checkpoint, stops at the approval and
// goes on after it; the Work board counts what a member can't open; a request with nothing
// to follow asks, is accepted and drafts a precedent, which the next request follows once
// published; a rule blocks a draft and tells its owner; a question climbs; and a holder who
// is deprovisioned stops the head and hands its items to the stewards.
func TestAgentsFollowTheBookThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	files := map[string]string{
		"Fin/roles/controller.md": "---\ntype: role\nholders: kim@acme.example\nagent: head-finance\nreports_to: cfo\nanswer_within: 1\n---\n# Controller\n",
		"Fin/roles/cfo.md":        "---\ntype: role\nholders: sam@acme.example\n---\n# CFO\n",
		"Fin/procedures/close.md": "---\ntype: procedure\nowner: role:controller\n---\n# Month-end close\n\n1. Report the November ledger totals [agent] [sources: Fin/ledger.md]\n" +
			"2. Check the November bank reconciliation [agent] [check: never_words: [reconciliation]] [sources: Fin/bank.md]\n3. Approve the close [approve:controller]\n" +
			"4. Report the November close status [agent] [sources: Fin/status.md]\n",
		"Fin/ledger.md":          "# November ledger\n\nThe November ledger totals are 120 parcels billed for 48,000 dollars.\n",
		"Fin/bank.md":            "# Bank reconciliation\n\nThe November bank reconciliation is done and agrees with the ledger.\n",
		"Fin/status.md":          "# Close status\n\nThe November close status is complete once the controller approves it.\n",
		"Pay/payments.md":        "# Payment terms\n\nWe guarantee payment of every freight invoice within five days.\n",
		"Pay/rules/guarantee.md": "---\ntype: rule\nowner: role:payables\napplies_to: heads\nnever_words: [guarantee]\n---\n# No guarantees\n\nAn agent never guarantees anything on the company's behalf.\n",
		"Pay/rules/broken.md":    "---\ntype: rule\nowner: role:payables\napplies_to: head-sales\ncolour_at_most: blue\n---\n# Broken rule\n\nThis rule names no check.\n",
		"Pay/roles/payables.md":  "---\ntype: role\nholders: kim@acme.example\nagent: head-payables\n---\n# Payables\n",
		"Fin/secret/plan.md":     "---\ntype: procedure\n---\n# Secret plan\n\n1. Do the secret thing [agent]\n",
	}
	for path, text := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		acl := "read kim@acme.example\nread sam@acme.example\nowner kim@acme.example\n"
		if strings.Contains(path, "secret") {
			acl = "read kim@acme.example\nowner kim@acme.example\n"
		}
		if strings.Contains(path, "rules") || strings.Contains(path, "roles") {
			acl = "read domain:acme.example\nowner kim@acme.example\n"
		}
		_ = os.WriteFile(filepath.Join(share, filepath.Dir(path), ".acl"), []byte(acl), 0o644)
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
    requests: { categories: [Close], due_days: 2 }
    scope: { docs: ["/Fin/**", "/notes/fin/**"] }
  pay:
    template: finance
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    requests: { categories: [Payments], due_days: 2 }
    scope: { docs: ["/Pay/**", "/notes/pay/**"] }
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
	const run = `{"doc":"docs:Fin/procedures/close.md","agent":true}`

	// SB-7201: the rules that apply, the broken one's problems only for its owner.
	as("lee")
	code, out := r.do(t, "GET", "/v1/spaces/pay/rules", "")
	if code != 200 || strings.Count(out, `"doc":`) != 2 || strings.Contains(out, "problems") {
		t.Fatalf("lee's rules: %d %s", code, out)
	}
	// SB-7203: kim holds the controller role; the head can't run until she lets it.
	as("kim")
	if code, out := r.do(t, "GET", "/v1/me/agents", ""); code != 200 || !strings.Contains(out, `{"space":"fin","role":"controller","agent":"head-finance","working":false,"single":true}`) {
		t.Fatalf("kim's agents: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/fin/runs", run); code != http.StatusBadRequest || !strings.Contains(out, "let it work") {
		t.Fatalf("a run before kim let the head work: %d %s", code, out)
	}
	if code, out := r.do(t, "GET", "/v1/spaces/pay/rules", ""); !strings.Contains(out, `"problems"`) {
		t.Fatalf("kim, the owner, sees no problems: %d %s", code, out)
	}
	as("lee")
	if code, _ := r.do(t, "PUT", "/v1/me/agents/fin/controller", ""); code != http.StatusForbidden {
		t.Fatalf("lee let the controller's head work as her: %d", code)
	}
	as("kim")
	for _, p := range []string{"fin/controller", "pay/payables"} {
		if code, out := r.do(t, "PUT", "/v1/me/agents/"+p, ""); code != 200 {
			t.Fatalf("let it work: %d %s", code, out)
		}
	}
	// SB-7207: no cases yet, so no agent run; people's runs go on.
	if code, out := r.do(t, "POST", "/v1/spaces/fin/runs", run); code != http.StatusBadRequest || !strings.Contains(out, "0 of the 5") {
		t.Fatalf("an agent run with no cases: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/fin/runs", `{"doc":"docs:Fin/procedures/close.md"}`); code != 200 {
		t.Fatalf("a person's run: %d %s", code, out)
	}
	as("sam")
	for _, c := range []string{`1,"expect":"docs:Fin/ledger.md"`, `1,"expect":"docs:Fin/ledger.md"`, `2,"expect":"docs:Fin/bank.md"`, `4,"expect":"docs:Fin/status.md"`, `4,"expect":"docs:Fin/status.md"`} {
		if code, out := r.do(t, "POST", "/v1/spaces/fin/evals", `{"procedure":"docs:Fin/procedures/close.md","step":`+c+`}`); code != 200 {
			t.Fatalf("procedure case: %d %s", code, out)
		}
	}
	if _, err := r.cell.RunEvals(ctx); err != nil {
		t.Fatal(err)
	}

	// SB-7202, SB-7205: step 1 is done; step 2's check fails and asks kim once.
	as("kim")
	code, out = r.do(t, "POST", "/v1/spaces/fin/runs", run)
	var rv ask.RunView
	if err := json.Unmarshal([]byte(out), &rv); err != nil || code != 200 || len(rv.Steps) != 4 || rv.Steps[0].DoneAt == nil || rv.Steps[0].Output == "" || rv.Steps[1].DoneAt != nil {
		t.Fatalf("agent run: %d %s", code, out)
	}
	if !rv.Steps[0].Agent || rv.Steps[2].Approve != "controller" || !strings.Contains(strings.Join(rv.Steps[0].Cites, ","), "Fin/ledger.md") {
		t.Fatalf("steps: %s", out)
	}
	firstDone := *rv.Steps[0].DoneAt
	mine := func() []ask.WorkView {
		t.Helper()
		_, out := r.do(t, "GET", "/v1/me/work", "")
		var w struct{ Items []ask.WorkView }
		if err := json.Unmarshal([]byte(out), &w); err != nil {
			t.Fatal(err)
		}
		return w.Items
	}
	items := mine()
	if len(items) != 1 || items[0].Question == nil || items[0].Question.Why != "check_failed" || items[0].From != ask.FromStep {
		t.Fatalf("kim's work: %+v", items)
	}
	runItem := items[0].ID
	if code, out := r.do(t, "POST", "/v1/me/work/"+runItem+"/answer", `{"text":"The reconciliation is fine; go on."}`); code != 200 || !strings.Contains(out, `"state":"waiting"`) {
		t.Fatalf("answer: %d %s", code, out)
	}
	_, out = r.do(t, "GET", "/v1/spaces/fin/runs/"+rv.ID, "")
	if err := json.Unmarshal([]byte(out), &rv); err != nil || rv.Steps[1].DoneAt == nil || rv.Steps[2].DoneAt != nil || !rv.Steps[0].DoneAt.Equal(firstDone) {
		t.Fatalf("the run after the answer: %s", out)
	}
	// It waits at the approval, and goes on after it.
	if code, out := r.do(t, "POST", "/v1/me/actions/"+rv.Steps[2].Action+"/done", ""); code != 200 {
		t.Fatalf("approve: %d %s", code, out)
	}
	_, out = r.do(t, "GET", "/v1/spaces/fin/runs/"+rv.ID, "")
	if err := json.Unmarshal([]byte(out), &rv); err != nil || !rv.Done || rv.Steps[3].Output == "" {
		t.Fatalf("the run after approval: %s", out)
	}
	if items = mine(); len(items) != 1 || items[0].Result == nil || items[0].Question != nil {
		t.Fatalf("the finished run waits for kim: %+v", items)
	}

	// SB-7204: the board, with the secret procedure's run counted for sam.
	if _, err := r.cell.Parts().Stewards.TakeDraft(ctx, ask.Head{Space: "fin", Role: "controller", Agent: "head-finance", Email: "kim@acme.example", User: ids["kim"]},
		ask.FromMail, ask.StewardQuestion{ID: "qs_mailx", Question: "Mail: the November invoice", Thread: &ask.SavedThread{Text: "x", Sources: []string{"docs:Fin/secret/plan.md@1"}}}); err != nil {
		t.Fatal(err)
	}
	if code, out := r.do(t, "POST", "/v1/me/work/"+runItem+"/accept", ""); code != 200 || !strings.Contains(out, `"outcome":"accepted"`) {
		t.Fatalf("accept the run: %d %s", code, out)
	}

	// SB-7205, SB-7206: lee's request has nothing to follow, so kim is asked; she answers and
	// accepts, and a precedent is drafted for sam.
	as("lee")
	code, out = r.do(t, "POST", "/v1/spaces/fin/requests", `{"category":"Close","text":"What are the November ledger totals?"}`)
	if code != 200 || !strings.Contains(out, `"work":"wk_`) {
		t.Fatalf("request: %d %s", code, out)
	}
	as("kim")
	items = mine()
	var req ask.WorkView
	for _, it := range items {
		if it.From == ask.FromRequest {
			req = it
		}
	}
	if req.Question == nil || req.Question.Why != "nothing_fits" {
		t.Fatalf("the request's question: %+v", items)
	}
	if code, out := r.do(t, "POST", "/v1/me/work/"+req.ID+"/answer", `{"text":"Use the November ledger."}`); code != 200 {
		t.Fatalf("answer the request: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/me/work/"+req.ID+"/accept", `{"edited":false}`); code != 200 {
		t.Fatalf("accept the request: %d %s", code, out)
	}
	as("sam")
	code, out = r.do(t, "GET", "/v1/spaces/fin/work", "")
	var board ask.WorkBoard
	if err := json.Unmarshal([]byte(out), &board); err != nil || code != 200 || len(board.Done) != 2 || len(board.Waiting) != 1 || board.Hidden != 0 || board.Waiting[0].WaitsOn == nil {
		t.Fatalf("sam's board: %d %s", code, out)
	}
	as("lee") // the run's procedure and the mail aren't hers to open: counted, never named
	code, out = r.do(t, "GET", "/v1/spaces/fin/work", "")
	if err := json.Unmarshal([]byte(out), &board); err != nil || code != 200 || len(board.Done) != 1 || board.Hidden != 2 || strings.Contains(out, "kim@") || strings.Contains(out, "invoice") {
		t.Fatalf("lee's board: %d %s", code, out)
	}
	as("sam")
	_, out = r.do(t, "GET", "/v1/spaces/fin/questions", "")
	var q struct{ Items []ask.StewardItem }
	_ = json.Unmarshal([]byte(out), &q)
	prec := ""
	var precText string
	for _, it := range q.Items {
		if it.Thread != nil && it.Thread.Kind == ask.DraftPrecedent && strings.Contains(strings.Join(it.Thread.Front, "|"), "from: request") {
			prec, precText = it.ID, it.Thread.Text+"|"+strings.Join(it.Thread.Front, "|")
		}
	}
	if prec == "" || !strings.Contains(precText, "type: precedent") || !strings.Contains(precText, "Fin/ledger.md@") || it0(q.Items, prec).Thread.Agent != "head-finance" {
		t.Fatalf("no precedent draft: %s", out)
	}
	body, _ := json.Marshal(map[string]any{"text": it0(q.Items, prec).Thread.Text, "cites": []string{}})
	if code, out := r.do(t, "POST", "/v1/spaces/fin/questions/"+prec+"/reply", string(body)); code != 200 {
		t.Fatalf("reply: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/fin/questions/"+prec+"/note", `{"title":"November ledger totals","confirm":0}`); code != 200 {
		t.Fatalf("publish: %d %s", code, out)
	}
	sync()
	as("lee")
	if code, out := r.do(t, "POST", "/v1/spaces/fin/requests", `{"category":"Close","text":"What are the ledger totals for November again?"}`); code != 200 {
		t.Fatalf("second request: %d %s", code, out)
	}
	as("kim")
	followed := false
	for _, it := range mine() {
		followed = followed || (it.From == ask.FromRequest && strings.Contains(it.Precedent, "notes/fin") && it.Result != nil && it.Question == nil)
	}
	if !followed {
		t.Fatalf("the second request didn't follow the precedent: %+v", mine())
	}

	// SB-7201: a draft that guarantees is blocked, and kim, the rule's owner, is told.
	as("lee")
	if code, out := r.do(t, "POST", "/v1/spaces/pay/requests", `{"category":"Payments","text":"How fast do we pay a freight invoice?"}`); code != 200 || !strings.Contains(out, `"work":"wk_`) {
		t.Fatalf("payments request: %d %s", code, out)
	}
	as("kim")
	pay := ""
	for _, it := range mine() {
		if it.Question != nil && it.Question.Why == "nothing_fits" {
			pay = it.ID
		}
	}
	if code, out := r.do(t, "POST", "/v1/me/work/"+pay+"/answer", `{"text":"Use the payment terms."}`); code != 200 {
		t.Fatalf("answer: %d %s", code, out)
	}
	blocked := false
	for _, it := range mine() {
		blocked = blocked || (it.ID == pay && it.Question != nil && it.Question.Why == "rule_blocked" && it.Result == nil)
	}
	_, out = r.do(t, "GET", "/v1/spaces/me/questions", "")
	if !blocked || !strings.Contains(out, "A rule stopped guarantee") || strings.Contains(out, "five days") {
		t.Fatalf("the blocked draft: %+v %s", mine(), out)
	}

	// SB-7205: unanswered past a working day, kim's question climbs to sam, a steward.
	if _, err := r.cell.RunBusiness(ctx, time.Now().AddDate(0, 0, 4)); err != nil {
		t.Fatal(err)
	}
	as("sam")
	climbed := false
	for _, it := range mine() {
		climbed = climbed || it.ID == pay
	}
	if !climbed {
		t.Fatalf("the question didn't climb to sam: %+v", mine())
	}

	// SB-7203: kim is deprovisioned; the head stops and its items wait on the stewards.
	patch := `{"schemas":["urn:ietf:params:scim:api:messages:2.0:PatchOp"],"Operations":[{"op":"Replace","path":"active","value":false}]}`
	if code, body := r.do(t, "PATCH", "/scim/v2/Users/"+ids["kim"], patch, "Authorization", "Bearer scim-token", "Content-Type", "application/scim+json"); code != 200 {
		t.Fatalf("deactivate: %d %s", code, body)
	}
	if _, err := r.cell.RunBusiness(ctx, time.Now()); err != nil {
		t.Fatal(err)
	}
	stopped := 0
	for _, it := range mine() {
		if it.Question != nil && it.Question.Why == "head_stopped" {
			stopped++
		}
	}
	if stopped < 2 {
		t.Fatalf("sam has %d stopped items: %+v", stopped, mine())
	}
	if code, out := r.do(t, "POST", "/v1/spaces/fin/runs", run); code != http.StatusBadRequest {
		t.Fatalf("a run with no holder: %d %s", code, out)
	}
}

// it0 is the queue item with id.
func it0(items []ask.StewardItem, id string) ask.StewardItem {
	for _, it := range items {
		if it.ID == id {
			return it
		}
	}
	return ask.StewardItem{Thread: &ask.ThreadView{}}
}
