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

// SB-7801 to SB-7806 through a running cell. A hire-to-start procedure in People runs its IT
// and Finance steps as those roles' agents' people, and the run's person sees the IT step but
// only a count for Finance's, whose sources they can't open; with IT's agent gone, its step is
// a person's. On Monday an undocumented duty gets a procedure drafted for its holder, once,
// and a metric that is on target but outside its usual range gets a plan drafted for its
// owner. A month whose cost per accepted item doubled is found for the owner's notice. Stop
// this agent opens an incident-review draft. When the heads' window ends, an unhired head
// stops and its open item goes to its role's holder.
func TestFinishTheStaffThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	now := time.Now().UTC()
	week := func(back int) string { return now.AddDate(0, 0, -7*back).Format(time.DateOnly) }
	helpdesk := "---\ntype: role\nholders: ian@acme.example\nagent: head-it-security\n---\n# IT helpdesk\n"
	files := map[string]string{
		"Ppl/roles/onboarding.md": "---\ntype: role\nholders: pia@acme.example\nagent: head-people\n---\n# Onboarding lead\n\n- Keep the welcome pack up to date\n",
		"Ppl/procedures/hire.md": "---\ntype: procedure\nowner: role:onboarding\n---\n# Hire to start\n\n1. Send the offer letter [agent] [sources: Ppl/offer.md]\n" +
			"2. Order the starter's laptop [agent role:it/helpdesk] [sources: It/laptops.md] (after: 1)\n3. Set up the starter's payroll [agent role:fin/payroll] [sources: Fin/payroll.md] (after: 2)\n",
		"Ppl/offer.md":   "# Offer letters\n\nThe offer letter is sent from the people team on the day the hire is approved.\n",
		"Ppl/welcome.md": "# Welcome pack\n\nThe welcome pack is kept up to date by checking each page against the handbook every quarter and fixing what changed.\n",
		"Ppl/plan.md": "---\ntype: strategy\nowner: pia@acme.example\n---\n# People plan\n\n## Purpose\nHire well.\n\n## Values\n- Be fair\n\n## Long-range target\nBest place to work by 2029.\n\n" +
			"## This year's targets\n- Starters: keep 50 a week [metric: starters]\n\n## This quarter's priorities\n- Faster offers\n",
		"Ppl/kpis.csv":            fmt.Sprintf("Week,Starters\n%s,100\n%s,100\n%s,100\n%s,100\n%s,60\n", week(4), week(3), week(2), week(1), week(0)),
		"Ppl/metrics/starters.md": "---\ntype: metric\nowner: pia@acme.example\ntarget: 50\nsource: sheet\nsheet: Ppl/kpis.csv\ncolumn: Starters\nop: sum\ndate_column: Week\n---\n# Starters\n",
		"It/roles/helpdesk.md":    helpdesk,
		"It/laptops.md":           "# Laptops\n\nA starter's laptop is ordered from the standard catalogue five working days before they start.\n",
		"Fin/roles/payroll.md":    "---\ntype: role\nholders: fay@acme.example\nagent: head-finance\n---\n# Payroll\n",
		"Fin/payroll.md":          "# Payroll set-up\n\nA starter is added to payroll by the payroll team before the first pay run after they start.\n",
	}
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		acl := "read domain:acme.example\nowner pia@acme.example\n"
		if strings.HasPrefix(path, "Fin/") && !strings.Contains(path, "roles") {
			acl = "read fay@acme.example\nowner fay@acme.example\n"
		}
		_ = os.WriteFile(filepath.Join(share, filepath.Dir(path), ".acl"), []byte(acl), 0o644)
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
  ppl:
    template: people
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    requests: { categories: [Starters], due_days: 2 }
    scope: { docs: ["/Ppl/**", "/notes/ppl/**"] }
  it:
    template: it-security
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    scope: { docs: ["/It/**"] }
  fin:
    template: finance
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    scope: { docs: ["/Fin/**"] }
`
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, m, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		return cfg
	})
	ctx := context.Background()
	ids := map[string]string{}
	for _, n := range []string{"sam", "pia", "ian", "fay", "lee", "op"} {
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
	for name, members := range map[string][]string{"all": {"sam", "pia", "ian", "fay", "lee", "op"}, "leads": {"sam", "pia"}, "sb-operators": {"op"}} {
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
	for _, p := range []string{"pia:ppl/onboarding", "ian:it/helpdesk", "fay:fin/payroll"} {
		who, path, _ := strings.Cut(p, ":")
		as(who)
		if code, out := r.do(t, "PUT", "/v1/me/agents/"+path, ""); code != 200 {
			t.Fatalf("let it work (%s): %d %s", p, code, out)
		}
	}
	mine := func() []ask.WorkView {
		t.Helper()
		_, out := r.do(t, "GET", "/v1/me/work", "")
		var w struct{ Items []ask.WorkView }
		if err := json.Unmarshal([]byte(out), &w); err != nil {
			t.Fatal(err)
		}
		return w.Items
	}

	// SB-7806: the procedure's gate, then a run across three departments.
	const doc = "docs:Ppl/procedures/hire.md"
	as("sam")
	for i := 0; i < 5; i++ {
		if code, out := r.do(t, "POST", "/v1/spaces/ppl/evals", `{"procedure":"`+doc+`","step":1,"expect":"docs:Ppl/offer.md"}`); code != 200 {
			t.Fatalf("procedure case: %d %s", code, out)
		}
	}
	if _, err := r.cell.RunEvals(ctx); err != nil {
		t.Fatal(err)
	}
	as("pia")
	code, out := r.do(t, "POST", "/v1/spaces/ppl/runs", `{"doc":"`+doc+`","agent":true}`)
	var rv ask.RunView
	if err := json.Unmarshal([]byte(out), &rv); err != nil || code != 200 || len(rv.Steps) != 3 {
		t.Fatalf("run: %d %s", code, out)
	}
	if rv.Steps[1].Owner != "ian@acme.example" || rv.Steps[2].Owner != "fay@acme.example" || !rv.Steps[1].Agent || !rv.Steps[2].Agent {
		t.Fatalf("the steps elsewhere should be their roles' agents' people's: %s", out)
	}
	var result *ask.WorkResult
	for _, it := range mine() {
		if it.Result != nil && it.From == ask.FromStep {
			result = it.Result
		}
	}
	if result == nil || !strings.Contains(result.Text, "Step 2:") || !strings.Contains(result.Text, "done in fin; 1 sources you can't open") || strings.Contains(result.Text, "pay run") {
		t.Fatalf("pia's result: %+v", result)
	}
	for _, c := range result.Cites {
		if strings.Contains(c, "Fin/") {
			t.Fatalf("a Finance cite reached pia: %v", result.Cites)
		}
	}
	as("fay")
	_, out = r.do(t, "GET", "/v1/spaces/ppl/runs/"+rv.ID, "")
	var fv ask.RunView
	if err := json.Unmarshal([]byte(out), &fv); err != nil || fv.Steps[2].DoneAt == nil {
		t.Fatalf("fay's view of the run: %s", out)
	}
	for _, c := range fv.Steps[2].Cites {
		if strings.Contains(c, "Ppl/") || strings.Contains(c, "It/") {
			t.Fatalf("the Finance step cited another department: %v", fv.Steps[2].Cites)
		}
	}
	// IT's role names no agent now: its step is ian's to do.
	write("It/roles/helpdesk.md", strings.Replace(helpdesk, "agent: head-it-security\n", "", 1))
	sync()
	as("pia")
	code, out = r.do(t, "POST", "/v1/spaces/ppl/runs", `{"doc":"`+doc+`","agent":true}`)
	var rv2 ask.RunView
	if err := json.Unmarshal([]byte(out), &rv2); err != nil || code != 200 || rv2.Steps[1].Agent || rv2.Steps[1].Owner != "ian@acme.example" || rv2.Steps[1].Action == "" {
		t.Fatalf("a step whose role has no agent: %d %s", code, out)
	}

	// SB-7802, SB-7803: Monday. The undocumented duty is drafted for pia once; the starters
	// metric is on target but outside its usual range, so a plan is drafted for pia too.
	monday := time.Now().UTC()
	for monday.Weekday() != time.Monday {
		monday = monday.Add(24 * time.Hour)
	}
	tick := time.Date(monday.Year(), monday.Month(), monday.Day(), 9, 0, 0, 0, time.UTC)
	duties := func() []ask.StewardQuestion {
		t.Helper()
		qs, err := r.cell.Traces.StewardQueue(ctx, "acme-logistics", "spc_ppl")
		if err != nil {
			t.Fatal(err)
		}
		var out []ask.StewardQuestion
		for _, q := range qs {
			if q.Thread != nil && q.Thread.Kind == ask.DraftProcedure {
				out = append(out, q)
			}
		}
		return out
	}
	if _, err := r.cell.RunBusiness(ctx, tick); err != nil {
		t.Fatal(err)
	}
	ds := duties()
	if len(ds) != 1 || ds[0].Asker != ids["pia"] || ds[0].Question != ask.DutyTitle("onboarding", "Keep the welcome pack up to date") || !strings.Contains(strings.Join(ds[0].Thread.Front, ","), "type: procedure") {
		t.Fatalf("the duty's draft: %+v", ds)
	}
	if _, err := r.cell.RunBusiness(ctx, tick.AddDate(0, 0, 7)); err != nil {
		t.Fatal(err)
	}
	if n := len(duties()); n != 1 {
		t.Fatalf("the duty was drafted %d times", n)
	}
	code, out = r.do(t, "GET", "/v1/orchestrator/plans", "")
	var drafted struct{ Plans []ask.WorkPlan }
	if err := json.Unmarshal([]byte(out), &drafted); err != nil || code != 200 || len(drafted.Plans) != 1 || drafted.Plans[0].Serves != "ppl/Starters" {
		t.Fatalf("pia's drafted plans: %d %s", code, out)
	}

	// SB-7804: last month's cost per accepted item doubled against the month before.
	x := r.cell.Parts().Stewards
	first := time.Date(now.Year(), now.Month(), 1, 12, 0, 0, 0, time.UTC)
	for i, c := range []struct {
		at   time.Time
		cost float64
	}{{first.AddDate(0, -2, 3), 0.5}, {first.AddDate(0, -1, 3), 1.5}} {
		w := ask.WorkItem{ID: fmt.Sprintf("wk_cost%d", i), Tenant: "acme-logistics", Space: "ppl", Head: "head-people", Role: "onboarding", From: ask.FromRequest,
			Title: "Cost", State: ask.WorkDone, Outcome: ask.OutcomeAccepted, CostUSD: c.cost, At: c.at, Updated: c.at}
		if err := x.Work.PutWork(ctx, w); err != nil {
			t.Fatal(err)
		}
	}
	doubled, err := x.DoubledCosts(ctx, now)
	if err != nil || len(doubled) != 1 || doubled[0].Row.Agent != "head-people" || doubled[0].PrevPerItemUSD != 0.5 || !strings.Contains(doubled[0].Text(), "up from $0.50") {
		t.Fatalf("doubled: %v %+v", err, doubled)
	}

	// SB-7805: the operator stops head-people; an incident review is drafted for them.
	as("op")
	code, out = r.do(t, "POST", "/v1/agents/stop/head-people", `{"reason":"Testing the review"}`)
	var stop ask.StopReport
	if err := json.Unmarshal([]byte(out), &stop); err != nil || code != 200 || stop.Review == "" {
		t.Fatalf("stop: %d %s", code, out)
	}
	qs, err := r.cell.Traces.StewardQueue(ctx, "acme-logistics", ask.SpaceKey(stop.ReviewSpace))
	if err != nil {
		t.Fatal(err)
	}
	reviewed := false
	for _, q := range qs {
		reviewed = reviewed || q.ID == stop.Review && q.Asker == ids["op"] && q.Thread != nil && q.Thread.Kind == ask.DraftReview && strings.Contains(q.Thread.Text, "# Incident review: head-people was stopped")
	}
	if !reviewed {
		t.Fatalf("no incident review drafted in %s", stop.ReviewSpace)
	}
	as("sam")
	if code, out := r.do(t, "POST", "/v1/spaces/ppl/agents/head-people/resume", `{"reason":"Resumed for the test"}`); code != 200 {
		t.Fatalf("resume: %d %s", code, out)
	}

	// SB-7801: a request reaches the head while its window lasts; once the window ends, the
	// unhired head stops and the item goes to pia, its role's holder.
	as("lee")
	if code, out := r.do(t, "POST", "/v1/spaces/ppl/requests", `{"category":"Starters","text":"When is the offer letter sent?"}`); code != 200 || !strings.Contains(out, `"work":"wk_`) {
		t.Fatalf("request: %d %s", code, out)
	}
	hs, err := x.Work.Hires(ctx, "acme-logistics")
	if err != nil {
		t.Fatal(err)
	}
	var grace *ask.Hire
	for i := range hs {
		if hs[i].ID == ask.HeadGraceID {
			grace = &hs[i]
		}
	}
	if grace == nil || grace.State != ask.HireGrace {
		t.Fatalf("no window for the heads: %+v", hs)
	}
	grace.Probation = now.AddDate(0, 0, -1).Format(time.DateOnly)
	if err := x.Work.PutHire(ctx, *grace); err != nil {
		t.Fatal(err)
	}
	if _, why, err := x.HeadOf(ctx, "ppl", "onboarding"); err != nil || why != ask.WhyNotHired {
		t.Fatalf("an unhired head after its window: %q %v", why, err)
	}
	if _, err := r.cell.RunBusiness(ctx, time.Now()); err != nil {
		t.Fatal(err)
	}
	as("pia")
	handed := false
	for _, it := range mine() {
		handed = handed || it.From == ask.FromRequest && it.Question != nil && it.Question.Why == "head_stopped" && strings.Contains(it.Question.Text, ask.WhyNotHired)
	}
	if !handed {
		t.Fatalf("the stopped head's item didn't reach pia: %+v", mine())
	}
}
