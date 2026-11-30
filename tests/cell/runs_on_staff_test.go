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

// SB-7701 to SB-7706 through a running cell. An operator signs a plan as a daily standing
// order, which runs on the business tick without Run, and doesn't when its head is paused; an
// off-target key result on the plan on one page gets a drafted plan for its owner on Monday,
// which they can dismiss; Stop this agent stops its waiting act and Undo all undoes the one
// that ran, listing the one that can't be undone; the AI staff's books count it all; and the
// agent's review, for the person it stands in for, retires it and hands its items back.
func TestTheCompanyRunsOnItsStaffThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	now := time.Now().UTC()
	week := func(back int) string { return now.AddDate(0, 0, -7*back).Format(time.DateOnly) }
	files := map[string]string{
		"Sup/roles/support-lead.md": "---\ntype: role\nholders: kim@acme.example\nagent: head-support\n---\n# Support lead\n",
		"Sup/queue.md":              "# Payments queue\n\nThe payments queue was fixed on Friday under OPS-17.\n",
		"Sup/plan.md": "---\ntype: strategy\nowner: kim@acme.example\n---\n# Support plan\n\n## Purpose\nAnswer well.\n\n## Values\n- Be kind\n\n## Long-range target\nBest support by 2029.\n\n" +
			"## This year's targets\n- Customers: reach 1000 [metric: customers]\n\n## This quarter's priorities\n- Faster replies\n",
		"Sup/kpis.csv":             fmt.Sprintf("Week,Customers\n%s,100\n%s,80\n", week(1), week(0)),
		"Sup/metrics/customers.md": "---\ntype: metric\nowner: kim@acme.example\ntarget: 1000\nsource: sheet\nsheet: Sup/kpis.csv\ncolumn: Customers\nop: sum\ndate_column: Week\n---\n# Customers\n",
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
spaces:
  sup:
    template: support
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    requests: { categories: [Payments], due_days: 2 }
    scope: { docs: ["/Sup/**"] }
`
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, m, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		return cfg
	})
	ctx := context.Background()
	ids := map[string]string{}
	for _, n := range []string{"sam", "kim", "lee", "op"} {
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
	for name, members := range map[string][]string{"all": {"sam", "kim", "lee", "op"}, "leads": {"sam"}, "sb-operators": {"op"}} {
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
	as("kim")
	if code, out := r.do(t, "PUT", "/v1/me/agents/sup/support-lead", ""); code != 200 {
		t.Fatalf("let it work: %d %s", code, out)
	}

	// SB-7701: a daily standing order runs on the tick without Run; paused, it doesn't.
	as("op")
	code, out := r.do(t, "POST", "/v1/orchestrator/plans", `{"instruction":"Report the support backlog"}`)
	var plan ask.WorkPlan
	if err := json.Unmarshal([]byte(out), &plan); err != nil || code != 200 || len(plan.Items) == 0 {
		t.Fatalf("plan: %d %s", code, out)
	}
	if code, out := r.do(t, "PUT", "/v1/orchestrator/plans/"+plan.ID+"/standing", `{"every":"daily","days":120}`); code != http.StatusBadRequest {
		t.Fatalf("a standing order of 120 days: %d %s", code, out)
	}
	if code, out := r.do(t, "PUT", "/v1/orchestrator/plans/"+plan.ID+"/standing", `{"every":"daily","days":30}`); code != 200 || !strings.Contains(out, `"every":"daily"`) {
		t.Fatalf("sign: %d %s", code, out)
	}
	runs := func() int {
		t.Helper()
		_, out := r.do(t, "GET", "/v1/orchestrator/plans", "")
		return strings.Count(out, `"from":"`+plan.ID+`"`)
	}
	if _, err := r.cell.RunBusiness(ctx, time.Now()); err != nil {
		t.Fatal(err)
	}
	if n := runs(); n != 1 {
		t.Fatalf("the standing order ran %d times", n)
	}
	if _, err := r.cell.RunBusiness(ctx, time.Now()); err != nil {
		t.Fatal(err)
	}
	if n := runs(); n != 1 {
		t.Fatalf("the standing order ran twice in a day: %d", n)
	}
	as("sam") // a steward pauses it
	if code, out := r.do(t, "POST", "/v1/spaces/sup/agents/head-support/pause", `{"reason":"Paused for the test"}`); code != 200 {
		t.Fatalf("pause: %d %s", code, out)
	}
	if _, err := r.cell.RunBusiness(ctx, time.Now().Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	as("op")
	if n := runs(); n != 1 {
		t.Fatalf("the standing order ran with its head paused: %d", n)
	}
	as("sam")
	if code, out := r.do(t, "POST", "/v1/spaces/sup/agents/head-support/resume", `{"reason":"Resumed for the test"}`); code != 200 {
		t.Fatalf("resume: %d %s", code, out)
	}
	as("op")

	// SB-7702: on Monday the off-target key result gets a plan drafted for kim, the plan's owner.
	monday := time.Now().UTC()
	for monday.Weekday() != time.Monday {
		monday = monday.Add(24 * time.Hour)
	}
	if _, err := r.cell.RunBusiness(ctx, time.Date(monday.Year(), monday.Month(), monday.Day(), 9, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	as("kim")
	code, out = r.do(t, "GET", "/v1/orchestrator/plans", "")
	var drafted struct{ Plans []ask.WorkPlan }
	if err := json.Unmarshal([]byte(out), &drafted); err != nil || code != 200 || len(drafted.Plans) != 1 || drafted.Plans[0].Serves != "sup/Customers" {
		t.Fatalf("kim's drafted plans: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/orchestrator/plans/"+drafted.Plans[0].ID+"/dismiss", ""); code != 200 || !strings.Contains(out, `"state":"stopped"`) {
		t.Fatalf("dismiss: %d %s", code, out)
	}

	// SB-7704: an act that ran and one waiting; Stop this agent and Undo all.
	as("lee")
	code, out = r.do(t, "POST", "/v1/spaces/sup/requests", `{"category":"Payments","text":"Is the payments queue fixed?"}`)
	var req struct{ Work string }
	if err := json.Unmarshal([]byte(out), &req); err != nil || code != 200 || req.Work == "" {
		t.Fatalf("request: %d %s", code, out)
	}
	as("kim")
	if code, out := r.do(t, "POST", "/v1/me/work/"+req.Work+"/answer", `{"text":"Use the queue note."}`); code != 200 {
		t.Fatalf("answer: %d %s", code, out)
	}
	act := func(body string) ask.AgentAct {
		t.Helper()
		code, out := r.do(t, "POST", "/v1/me/work/"+req.Work+"/act", body)
		var a ask.AgentAct
		if err := json.Unmarshal([]byte(out), &a); err != nil || code != 200 {
			t.Fatalf("act: %d %s", code, out)
		}
		return a
	}
	tap := func(a ask.AgentAct) {
		t.Helper()
		if code, out := r.do(t, "POST", "/v1/me/acts/"+a.ID+"/do", `{"payload_sha256":"`+a.PayloadSHA256+`"}`); code != 200 || !strings.Contains(out, `"state":"ran"`) {
			t.Fatalf("tap: %d %s", code, out)
		}
	}
	posted := act(`{"tool":"chat-post","target":"#sup-ask"}`)
	tap(posted)
	noted := act(`{"tool":"support-note","target":"ZD-7"}`)
	tap(noted)
	waiting := act(`{"tool":"chat-post","target":"#sup-ask"}`)
	as("lee")
	if code, _ := r.do(t, "POST", "/v1/agents/stop/head-support", `{"reason":"Test"}`); code != http.StatusForbidden {
		t.Fatalf("lee stopped the head: %d", code)
	}
	as("op")
	started := time.Now()
	code, out = r.do(t, "POST", "/v1/agents/stop/head-support", `{"reason":"Posting wrong numbers"}`)
	var stop ask.StopReport
	if err := json.Unmarshal([]byte(out), &stop); err != nil || code != 200 || len(stop.Stopped) != 1 || stop.Stopped[0] != waiting.ID || len(stop.Paused) == 0 {
		t.Fatalf("stop: %d %s", code, out)
	}
	code, out = r.do(t, "POST", "/v1/agents/undo-all/head-support", "")
	if err := json.Unmarshal([]byte(out), &stop); err != nil || code != 200 || len(stop.Undone) != 1 || stop.Undone[0] != posted.ID || len(stop.Cannot) != 1 || stop.Cannot[0].ID != noted.ID {
		t.Fatalf("undo all: %d %s", code, out)
	}
	if time.Since(started) > 60*time.Second {
		t.Fatalf("stopping and undoing took %s", time.Since(started))
	}
	if !r.cell.RecordedTool("chat-post").Undone("chat-post-1") {
		_, out := r.do(t, "GET", "/v1/me/acts", "")
		t.Fatalf("the post wasn't undone at its tool: %s", out)
	}

	// SB-7705: the books count the head's month.
	code, out = r.do(t, "GET", "/v1/admin/staff/costs", "")
	if code != 200 || !strings.Contains(out, `"agent":"head-support"`) || !strings.Contains(out, `"tool_calls":2`) || !strings.Contains(out, `"method"`) {
		t.Fatalf("staff costs: %d %s", code, out)
	}

	// SB-7706: kim reviews the head she lets work as her, and retires it.
	as("lee")
	if code, _ := r.do(t, "GET", "/v1/spaces/sup/roles/support-lead/review", ""); code != http.StatusForbidden {
		t.Fatalf("lee read the review: %d", code)
	}
	as("kim")
	code, out = r.do(t, "GET", "/v1/spaces/sup/roles/support-lead/review", "")
	if code != 200 || !strings.Contains(out, `"agent":"head-support"`) || !strings.Contains(out, `"undone":1`) {
		t.Fatalf("review: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/sup/roles/support-lead/review", `{"choice":"retire"}`); code != 200 {
		t.Fatalf("retire: %d %s", code, out)
	}
	if code, out := r.do(t, "GET", "/v1/me/agents", ""); code != 200 || !strings.Contains(out, `"working":false`) {
		t.Fatalf("kim's agents after retiring: %d %s", code, out)
	}
}
