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

// SB-6901 to SB-6907 through a running cell. A request goes to a role and reaches its
// holder; a wait names a role of the space it waits on; the team-meeting skill renames the
// agenda's sections; the company's plan shows above the team's, each target with the goals
// that support it and the goal that supports nothing listed for the steward only; a formula
// metric is computed by code from its drivers and ranks them by share, with the week's
// decision beside it as context; and on its day the yearly plan is drafted for the steward.
func TestStrategyYouCanTraceThroughARunningCell(t *testing.T) {
	now := time.Now().UTC()
	now = time.Date(now.Year(), now.Month(), now.Day(), 10, 0, 0, 0, time.UTC)
	week := func(back int) string { return now.AddDate(0, 0, -7*back).Format(time.DateOnly) }
	share := t.TempDir()
	files := map[string]string{
		"Hq/plan.md": "---\ntype: strategy\nowner: kim@acme.example\n---\n# Acme plan\n\n## Purpose\nMove parcels well.\n\n## Values\n- Keep promises\n\n## Long-range target\nFirst in the region by 2029.\n\n" +
			"## This year's targets\n- Revenue: grow to 12m [metric: revenue]\n\n## This quarter's priorities\n- Hire drivers\n",
		"Ops/plan.md": "---\ntype: strategy\nowner: sam@acme.example\n---\n# Ops plan\n\n## Purpose\nShip on time.\n\n## Values\n- Safety first\n\n## Long-range target\nTwo docks by 2028.\n\n" +
			"## This year's targets\n- On time: 98% of parcels\n\n## This quarter's priorities\n- Second dock open\n",
		"Ops/goals/dock.md":          "---\ntype: goal\nowner: sam@acme.example\nquarter: 2026-Q4\nstatus: on track\nsupports: Second dock open\n---\n# Open the second dock\n",
		"Ops/goals/orphan.md":        "---\ntype: goal\nowner: sam@acme.example\nquarter: 2026-Q4\nstatus: on track\n---\n# Repaint the lobby\n",
		"Ops/goals/revenue.md":       "---\ntype: goal\nowner: sam@acme.example\nquarter: 2026-Q4\nstatus: on track\nsupports: Revenue\n---\n# Sell more\n",
		"Ops/kpis.csv":               fmt.Sprintf("Week,Customers,Price\n%s,100,10\n%s,80,9\n", week(1), week(0)),
		"Ops/metrics/customers.md":   "---\ntype: metric\nowner: sam@acme.example\ntarget: 50\nsource: sheet\nsheet: Ops/kpis.csv\ncolumn: Customers\nop: sum\ndate_column: Week\n---\n# Customers\n",
		"Ops/metrics/price.md":       "---\ntype: metric\nowner: sam@acme.example\ntarget: 5\nsource: sheet\nsheet: Ops/kpis.csv\ncolumn: Price\nop: last\ndate_column: Week\n---\n# Price\n",
		"Ops/metrics/revenue.md":     "---\ntype: metric\nowner: sam@acme.example\ntarget: 1000\nsource: formula\nformula: revenue = customers * price\n---\n# Revenue\n",
		"Ops/roles/payroll-owner.md": "---\ntype: role\nholders: kim@acme.example\n---\n# Payroll owner\n\n- Runs payroll\n",
		"Fin/roles/controller.md":    "---\ntype: role\nholders: sam@acme.example\n---\n# Controller\n",
		"Ops/decisions/dock.md":      "---\ntype: decision\n---\n# Decision: a second dock\n\nWe open a second dock.",
	}
	for path, text := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(share, filepath.Dir(path), ".acl"), []byte("read domain:acme.example\n"), 0o644)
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
  ops:
    parent: hq
    members: [group:all]
    stewards: [group:leads]
    agents: []
    requests: { categories: [Payroll], due_days: 2 }
    meeting: monday
    yearly_plan: "` + now.Format("01-02") + `"
    skills:
      team-meeting: { instruction: "Issues = Problems; Headlines = News" }
    scope: { docs: ["/Ops/**", "/notes/ops/**"] }
  fin:
    parent: hq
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
	for _, n := range []string{"sam", "kim"} {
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
	for name, members := range map[string][]string{"all": {"sam", "kim"}, "leads": {"sam"}} {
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

	// SB-6901: sam sends a request to the payroll owner; kim, who holds it, sees it.
	as("sam")
	if code, out := r.do(t, "POST", "/v1/spaces/ops/requests", `{"category":"Payroll","text":"My payslip is wrong","to_role":"payroll-owner"}`); code != 200 {
		t.Fatalf("request to a role: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/ops/requests", `{"category":"Payroll","text":"x","to_role":"nobody"}`); code != http.StatusBadRequest {
		t.Fatalf("a role the space doesn't have: %d %s", code, out)
	}
	_, out := r.do(t, "GET", "/v1/spaces/ops/questions", "")
	var q struct{ Items []ask.StewardItem }
	_ = json.Unmarshal([]byte(out), &q)
	req := ""
	for _, it := range q.Items {
		if it.Request != nil {
			req = it.ID
		}
	}
	wait := `{"kind":"request","id":"` + req + `","on":"fin","reason":"needs the controller","until":"` + now.AddDate(0, 0, 3).Format(time.DateOnly) + `","role":"controller"}`
	if code, out := r.do(t, "PUT", "/v1/spaces/ops/waits", wait); code != 200 || !strings.Contains(out, `"role":"controller"`) {
		t.Fatalf("a wait on a role: %d %s", code, out)
	}
	if code, out := r.do(t, "PUT", "/v1/spaces/ops/waits", strings.Replace(wait, `"controller"`, `"cfo"`, 1)); code != http.StatusBadRequest {
		t.Fatalf("a wait on a role fin doesn't have: %d %s", code, out)
	}
	as("kim")
	if code, out := r.do(t, "GET", "/v1/me/roles", ""); code != 200 || !strings.Contains(out, "My payslip is wrong") {
		t.Fatalf("the holder's roles: %d %s", code, out)
	}

	// SB-6903, SB-6904: the plan, the company's above it, what supports each target.
	code, out := r.do(t, "GET", "/v1/spaces/ops/plan", "")
	var plan ask.PlanResponse
	if err := json.Unmarshal([]byte(out), &plan); err != nil || code != 200 || plan.Plan == nil || len(plan.Above) != 1 {
		t.Fatalf("kim's plan: %d %s", code, out)
	}
	if plan.Plan.Purpose != "Ship on time." || len(plan.Unlinked) != 0 || len(plan.Plan.Problems) != 0 {
		t.Fatalf("plan: %s", out)
	}
	under := map[string]int{}
	for _, v := range append([]ask.PlanView{*plan.Plan}, plan.Above...) {
		for _, it := range v.Items {
			under[it.Name] = len(it.Under)
		}
	}
	if under["Second dock open"] != 1 || under["Revenue"] != 1 || under["On time"] != 0 || under["Hire drivers"] != 0 {
		t.Fatalf("what supports each target: %v %s", under, out)
	}
	as("sam")
	_, out = r.do(t, "GET", "/v1/spaces/ops/plan", "")
	if !strings.Contains(out, `"unlinked":[{"kind":"goal"`) || !strings.Contains(out, `"title":"orphan"`) {
		t.Fatalf("the steward sees the goal that supports nothing: %s", out)
	}

	// SB-6905: revenue = customers * price, computed by code; customers moved it most.
	_, out = r.do(t, "GET", "/v1/spaces/ops/scorecard", "")
	var sc ask.ScorecardResponse
	if err := json.Unmarshal([]byte(out), &sc); err != nil {
		t.Fatal(err)
	}
	var rev *ask.MetricRow
	for i := range sc.Metrics {
		if sc.Metrics[i].Title == "revenue" {
			rev = &sc.Metrics[i]
		}
	}
	if rev == nil || rev.Latest == nil || *rev.Latest != 720 || len(rev.Drivers) != 2 || rev.Drivers[0].Name != "customers" || rev.Drivers[0].Share != 0.71 {
		t.Fatalf("revenue: %s", out)
	}
	if sc.ThatWeek == nil || sc.ThatWeek.Note != ask.ThatWeekNote || !strings.Contains(out, `"title":"dock"`) || sc.Methods["drivers"] == "" {
		t.Fatalf("that week: %s", out)
	}

	// SB-6907: today is the space's yearly_plan day: a draft waits for sam, by code.
	_, out = r.do(t, "GET", "/v1/spaces/ops/questions", "")
	q.Items = nil
	_ = json.Unmarshal([]byte(out), &q)
	yearly := ""
	for _, it := range q.Items {
		if it.Thread != nil && it.Thread.Kind == ask.DraftYearlyPlan {
			yearly = it.Thread.Text
		}
	}
	for _, want := range []string{"## This year's targets", "On time: 98% of parcels", "## Decisions this year", "## Next year's plan, to edit", "Purpose: Ship on time."} {
		if !strings.Contains(yearly, want) {
			t.Fatalf("yearly plan lacks %q: %s", want, yearly)
		}
	}
	if _, err := r.cell.RunBusiness(ctx, now.Add(time.Hour)); err != nil { // once a year
		t.Fatal(err)
	}
	_, out = r.do(t, "GET", "/v1/spaces/ops/questions", "")
	if strings.Count(out, `"kind":"yearly-plan"`) != 1 {
		t.Fatalf("drafted twice: %s", out)
	}

	// SB-6902: the team-meeting skill renames the agenda's sections.
	s, err := r.cell.ScopeAs(ctx, ids["sam"], "spc_ops")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.cell.Parts().Stewards.DraftAgenda(ctx, s, "ops", now.AddDate(0, 0, -7), now); err != nil {
		t.Fatal(err)
	}
	_, out = r.do(t, "GET", "/v1/spaces/ops/questions", "")
	if !strings.Contains(out, `## News`) || strings.Contains(out, `## Headlines`) {
		t.Fatalf("the agenda keeps its usual names: %s", out)
	}
}
