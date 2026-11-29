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

// SB-7001 to SB-7007 through a running cell. The company's chart says who decides, and a
// team inherits it; a proposal of a kind asks the chart's consulted role for input, and on
// its day its decider gets the input summed up by code and agrees, which drafts the
// decision for the stewards; a proposal by consent with no objection passes, and one with
// an objection goes to its author, who amends it; a decision whose metric crossed its line
// comes back to its decider; the role it informs is told and says Got it; an issue gets a
// brief; an agreement between two teams is measured on the scorecard; and the team health
// check shows its totals only from five answers.
func TestDecideAndChangeThroughARunningCell(t *testing.T) {
	now := time.Now().UTC()
	now = time.Date(now.Year(), now.Month(), now.Day(), 10, 0, 0, 0, time.UTC)
	later := now.AddDate(0, 0, 14)
	share := t.TempDir()
	day := now.Format(time.DateOnly)
	files := map[string]string{
		"Hq/rights.md": "---\ntype: decision-rights\n---\n# Who decides\n\n- Discounts over 20% | decides: sales-lead | consulted: finance-lead | informed: finance-lead\n" +
			"- Office moves | decides: sales-lead | consulted: finance-lead | consent: yes\n",
		"Hq/roles/sales-lead.md":      "---\ntype: role\nholders: sam@acme.example\n---\n# Sales lead\n",
		"Hq/roles/finance-lead.md":    "---\ntype: role\nholders: kim@acme.example\n---\n# Finance lead\n",
		"Sales/proposals/discount.md": "---\ntype: proposal\nkind: Discounts over 20%\n---\n# Discount for Beta Freight\n\nOffer 25% to win the renewal.",
		"Sales/proposals/office.md":   "---\ntype: proposal\nkind: Office moves\nmode: consent\n---\n# Move to the second floor\n",
		"Sales/proposals/parking.md":  "---\ntype: proposal\nkind: Office moves\nmode: consent\n---\n# Give up two parking spaces\n",
		"Sales/decisions/pricing.md":  "---\ntype: decision\ndecider: role:sales-lead\nrevisit_if: churn > 3\ninforms: role:finance-lead\n---\n# Decision: list prices\n\nWe keep list prices.",
		"Sales/kpis.csv":              "Week,Churn\n" + day + ",5\n",
		"Sales/metrics/churn.md":      "---\ntype: metric\nowner: sam@acme.example\ntarget: 3\ndirection: down\nsource: sheet\nsheet: Sales/kpis.csv\ncolumn: Churn\nop: last\ndate_column: Week\n---\n# Churn\n",
		"Sales/agreements/ops.md":     "---\ntype: agreement\nfrom: ops\nto: sales\ncategory: Pricing\nfirst_reply_days: 2\n---\n# Ops to sales\n",
	}
	for path, text := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(share, filepath.Dir(path), ".acl"), []byte("read domain:acme.example\nowner lee@acme.example\n"), 0o644)
	}
	m := `tenant: acme-logistics
channel: stable
idp: oidc://login.acme.example
region: eu
connectors: { docs: folder }
agents: [ask]
notes: true
spaces:
  hq:
    template: executive
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    scope: { docs: ["/Hq/**"] }
  sales:
    parent: hq
    members: [group:all]
    stewards: [group:leads]
    agents: []
    requests: { categories: [Pricing], due_days: 2 }
    health_check: quarterly
    scope: { docs: ["/Sales/**", "/notes/sales/**"] }
  ops:
    parent: hq
    members: [group:opsteam]
    stewards: [group:leads]
    agents: []
    scope: { docs: ["/Ops/**"] }
`
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, m, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		return cfg
	})
	ctx := context.Background()
	people := []string{"sam", "kim", "lee", "ana", "bo", "cy"}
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
	for name, members := range map[string][]string{"all": people, "leads": {"sam"}, "opsteam": {"kim"}} {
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
	if _, err := r.cell.RunBusiness(ctx, now); err != nil {
		t.Fatal(err)
	}
	mine := func() []ask.StewardItem {
		t.Helper()
		code, out := r.do(t, "GET", "/v1/spaces/me/questions", "")
		var q struct{ Items []ask.StewardItem }
		if err := json.Unmarshal([]byte(out), &q); err != nil || code != 200 {
			t.Fatalf("own queue: %d %s", code, out)
		}
		return q.Items
	}
	part := func(items []ask.StewardItem, p, title string) string {
		for _, it := range items {
			if it.Proposal != nil && it.Proposal.Part == p && strings.Contains(it.Proposal.Title, title) && !it.Proposal.Done {
				return it.ID
			}
		}
		return ""
	}

	// SB-7001: sales inherits the company's chart; sam holds the decider role.
	as("kim")
	code, out := r.do(t, "GET", "/v1/spaces/sales/decision-rights", "")
	var rights ask.RightsResponse
	if err := json.Unmarshal([]byte(out), &rights); err != nil || code != 200 || len(rights.Rows) != 2 || !rights.Rows[0].Inherited || rights.Rows[0].Holders[0] != "sam@acme.example" {
		t.Fatalf("rights: %d %s", code, out)
	}
	// SB-7002: kim, the finance lead, is asked for input on the discount and gives it.
	items := mine()
	discount, parking := part(items, ask.ProposalInputRole, "discount"), part(items, ask.ProposalInputRole, "parking")
	if discount == "" || parking == "" || part(items, ask.ProposalInputRole, "office") == "" {
		t.Fatalf("kim wasn't asked: %+v", items)
	}
	if code, out := r.do(t, "POST", "/v1/me/proposals/"+discount+"/input", `{"comment":"Fine by finance if it is one year only"}`); code != 200 {
		t.Fatalf("input: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/me/proposals/"+discount+"/input", `{"objection":"x"}`); code != http.StatusBadRequest {
		t.Fatalf("an objection to a proposal that isn't by consent: %d %s", code, out)
	}
	// SB-7003: kim objects to giving up parking; lee, its author, amends it.
	if code, out := r.do(t, "POST", "/v1/me/proposals/"+parking+"/input", `{"objection":"Two of us drive in from the depot every day"}`); code != 200 {
		t.Fatalf("objection: %d %s", code, out)
	}
	as("lee")
	answer := part(mine(), ask.ProposalAnswerRole, "parking")
	if answer == "" {
		t.Fatal("the author wasn't told of the objection")
	}
	if code, out := r.do(t, "POST", "/v1/me/proposals/"+answer+"/answer", `{"amend":true}`); code != 200 || !strings.Contains(out, `"round":1`) {
		t.Fatalf("amend: %d %s", code, out)
	}
	// Two weeks on: the discount goes to sam; the office move and the amended parking pass.
	if _, err := r.cell.RunBusiness(ctx, later); err != nil {
		t.Fatal(err)
	}
	as("sam")
	items = mine()
	decide := ""
	for _, it := range items {
		if it.Proposal != nil && it.Proposal.Part == ask.ProposalDecideRole {
			decide = it.ID
			if !strings.Contains(it.Proposal.Summary, "kim@acme.example: Fine by finance if it is one year only") {
				t.Fatalf("summary: %s", it.Proposal.Summary)
			}
		}
	}
	if decide == "" {
		t.Fatalf("sam wasn't asked to decide: %+v", items)
	}
	if code, out := r.do(t, "POST", "/v1/me/proposals/"+decide+"/decide", `{"decision":"agree","reason":"Keeps the account"}`); code != 200 || !strings.Contains(out, `"decision":"agree"`) {
		t.Fatalf("decide: %d %s", code, out)
	}
	_, out = r.do(t, "GET", "/v1/spaces/sales/questions", "")
	for _, want := range []string{"Agreed by sam@acme.example: discount", "Passed by consent: nobody of the 1 asked objected", "Why: Keeps the account"} {
		if !strings.Contains(out, want) {
			t.Fatalf("decision drafts lack %q: %s", want, out)
		}
	}
	if strings.Count(out, `"decision":"passed by consent"`) != 2 || !strings.Contains(out, `## Input\n\n- kim@acme.example: Fine by finance`) {
		t.Fatalf("office and the amended parking pass by consent: %s", out)
	}
	// SB-7004: churn is 5, past the pricing decision's 3: it comes back to sam.
	revisit := part(items, ask.ProposalRevisit, "pricing")
	if revisit == "" {
		t.Fatalf("no revisit: %+v", items)
	}
	if code, out := r.do(t, "POST", "/v1/me/proposals/"+revisit+"/revisit", `{"action":"change"}`); code != 200 {
		t.Fatalf("revisit: %d %s", code, out)
	}
	if _, out := r.do(t, "GET", "/v1/spaces/me/questions", ""); !strings.Contains(out, "type: proposal") {
		t.Fatalf("no proposal drafted from the decision: %s", out)
	}
	// SB-7005: kim, the finance lead, was told of the decision; sam sees her Got it.
	as("kim")
	gotIt := part(mine(), ask.ProposalInformed, "pricing")
	if gotIt == "" {
		t.Fatal("the role it informs wasn't told")
	}
	if code, out := r.do(t, "POST", "/v1/me/proposals/"+gotIt+"/got-it", ""); code != 200 {
		t.Fatalf("got it: %d %s", code, out)
	}
	if code, _ := r.do(t, "GET", "/v1/spaces/sales/informed?doc=docs:Sales/decisions/pricing.md", ""); code != http.StatusForbidden {
		t.Fatalf("someone who isn't its decider saw who confirmed: %d", code)
	}
	// SB-7006: kim sends a pricing request from ops; nobody answers it within 2 days.
	if code, out := r.do(t, "POST", "/v1/spaces/sales/requests", `{"category":"Pricing","text":"A quote for Gamma Parts"}`); code != 200 {
		t.Fatalf("request: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/sales/issues", `{"text":"Churn is too high this month"}`); code != 200 {
		t.Fatalf("raise: %d %s", code, out)
	}
	as("sam")
	if code, out := r.do(t, "GET", "/v1/spaces/sales/informed?doc=docs:Sales/decisions/pricing.md", ""); code != 200 || !strings.Contains(out, `"informed":1,"confirmed":1`) {
		t.Fatalf("informed: %d %s", code, out)
	}
	_, out = r.do(t, "GET", "/v1/spaces/sales/issues", "")
	var is ask.IssuesResponse
	_ = json.Unmarshal([]byte(out), &is)
	churn := ""
	for _, i := range is.Open {
		if strings.Contains(i.Text, "Churn is too high") {
			churn = i.ID
		}
	}
	code, out = r.do(t, "POST", "/v1/spaces/sales/issues/"+churn+"/brief", "")
	if code != 200 || !strings.Contains(out, "## The numbers") || !strings.Contains(out, "churn: 5 count against a target of 3, computed by code") || !strings.Contains(out, "## Possible causes") {
		t.Fatalf("brief: %d %s", code, out)
	}
	_, out = r.do(t, "GET", "/v1/spaces/sales/scorecard", "")
	if !strings.Contains(out, `"title":"ops","from":"ops","to":"sales","category":"Pricing","days":2,"met":0,"total":1,"green":false}]`) {
		t.Fatalf("agreement: %s", out)
	}

	// SB-7007: four answers show nothing; the fifth shows the totals.
	ratings := func(first string) string {
		rs := []string{`"` + first + `"`}
		for i := 1; i < len(ask.HealthStatements); i++ {
			rs = append(rs, `"green"`)
		}
		return `{"ratings":[` + strings.Join(rs, ",") + `],"comment":"zebra"}`
	}
	for i, p := range []string{"kim", "lee", "ana", "bo"} {
		as(p)
		first := "red"
		if i == 3 {
			first = "amber"
		}
		if code, out := r.do(t, "POST", "/v1/spaces/sales/health-check", ratings(first)); code != 200 {
			t.Fatalf("%s answers: %d %s", p, code, out)
		}
	}
	if code, out := r.do(t, "POST", "/v1/spaces/sales/health-check", ratings("green")); code != http.StatusBadRequest {
		t.Fatalf("a second answer: %d %s", code, out)
	}
	if _, out := r.do(t, "GET", "/v1/spaces/sales/health-check", ""); !strings.Contains(out, `"answers":4,"enough":false`) || strings.Contains(out, `"counts"`) {
		t.Fatalf("four answers showed counts: %s", out)
	}
	as("cy")
	if code, out := r.do(t, "POST", "/v1/spaces/sales/health-check", ratings("red")); code != 200 {
		t.Fatalf("cy answers: %d %s", code, out)
	}
	code, out = r.do(t, "GET", "/v1/spaces/sales/health-check", "")
	if code != 200 || !strings.Contains(out, `"answers":5,"counts":[[0,1,4],[5,0,0]`) || !strings.Contains(out, `"enough":true`) {
		t.Fatalf("five answers: %d %s", code, out)
	}
	b, err := os.ReadFile(filepath.Join(r.cell.Config.State, "health", "spc_sales.json"))
	if err != nil || strings.Contains(string(b), "zebra") || strings.Contains(string(b), `"red"`) {
		t.Fatalf("the store holds what someone answered: %s %v", b, err)
	}
	if _, err := r.cell.RunBusiness(ctx, later); err != nil {
		t.Fatal(err)
	}
	as("sam")
	if _, out := r.do(t, "GET", "/v1/spaces/sales/issues", ""); !strings.Contains(out, fmt.Sprintf(`most rated \"%s\" red`, ask.HealthStatements[0])) {
		t.Fatalf("a mostly red statement proposed no issue: %s", out)
	}
}
