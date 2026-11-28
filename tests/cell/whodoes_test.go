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

// SB-6701 to SB-6707 through a running cell. The space's roles show as a chart, a holder
// nobody knows counted and a role with no holder vacant; a member asks a role and its holder
// replies; a procedure is started and its steps go to the role's holder, in order; a
// scheduled one is offered to the steward on its first working day; when a role changes
// hands, the new holder gets a brief and the steward moves the open steps; a step skipped
// in three runs proposes an edit to the procedure's owner; the admin's week counts the
// vacant role.
func TestWhoDoesWhatThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	files := map[string]string{
		"Ops/roles/payroll-owner.md": "---\ntype: role\nholders: sam@acme.example\nreports_to: ops-lead\n---\n# Payroll owner\n\n- Run payroll each month\n- Answer pay questions\n",
		"Ops/roles/ops-lead.md":      "---\ntype: role\nholders: kim@acme.example\n---\n# Ops lead\n",
		"Ops/roles/safety.md":        "---\ntype: role\nholders: gone@acme.example\n---\n# Safety officer\n",
		"Ops/close.md": "---\ntype: procedure\nschedule: monthly\n---\n# Month-end close\n\n1. Export the ledger [role:payroll-owner]\n" +
			"2. Check the totals [role:payroll-owner] (after: 1)\n3. Send the summary\n",
	}
	for path, text := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		acl := "read domain:acme.example\nowner kim@acme.example\n"
		_ = os.WriteFile(filepath.Join(share, filepath.Dir(path), ".acl"), []byte(acl), 0o644)
	}
	m := `tenant: acme-logistics
channel: stable
idp: oidc://login.acme.example
region: eu
connectors: { docs: folder }
agents: [ask]
spaces:
  ops:
    template: operations
    label: internal
    members: [group:ops]
    stewards: [group:ops-leads]
    agents: []
    scope: { docs: ["/Ops/**"] }
`
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, m, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		return cfg
	})
	ctx := context.Background()
	ids := map[string]string{}
	for _, n := range []string{"sam", "kim", "ann"} {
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
	for name, members := range map[string][]string{"ops": {"sam", "kim", "ann"}, "ops-leads": {"kim"}, "sb-operators": {"kim"}} {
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
	first := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC) // the first working day of December
	told, err := r.cell.RunBusiness(ctx, first)
	if err != nil {
		t.Fatal(err)
	}
	vacant := 0
	for _, a := range told {
		if a.Kind == "business" && strings.Contains(a.Text, "The role safety in ops has no holder") {
			vacant++
		}
	}
	if vacant != 1 {
		t.Fatalf("the stewards are told once of the vacant role: %+v", told)
	}

	// SB-6701, SB-6707: the chart, a holder nobody knows counted, the vacant role.
	as("ann")
	code, out := r.do(t, "GET", "/v1/spaces/ops/roles", "")
	var rs ask.RolesResponse
	if err := json.Unmarshal([]byte(out), &rs); err != nil || code != 200 || rs.Vacant != 1 || len(rs.Roles) != 2 {
		t.Fatalf("roles: %d %s", code, out)
	}
	if !strings.Contains(out, `"name":"ops-lead"`) || !strings.Contains(out, `"under":[{"cite"`) || !strings.Contains(out, `"responsibilities":["Run payroll each month","Answer pay questions"]`) ||
		!strings.Contains(out, `"unknown":1,"vacant":true`) || strings.Contains(out, "gone@") {
		t.Fatalf("chart: %s", out)
	}
	// SB-6702: ann asks the payroll owner; sam (its holder) sees it and replies; kim can't.
	code, out = r.do(t, "POST", "/v1/spaces/ops/roles/payroll-owner/questions", `{"text":"When is payday this month?"}`)
	var asked struct{ ID string }
	if err := json.Unmarshal([]byte(out), &asked); err != nil || code != 200 {
		t.Fatalf("ask a role: %d %s", code, out)
	}
	if code, _ := r.do(t, "POST", "/v1/spaces/ops/roles/nobody/questions", `{"text":"Hello?"}`); code != http.StatusBadRequest {
		t.Fatalf("a role that isn't there: %d", code)
	}
	as("sam")
	if code, out := r.do(t, "GET", "/v1/me/roles", ""); code != 200 || !strings.Contains(out, `"name":"payroll-owner","questions":[{"id":"`+asked.ID) {
		t.Fatalf("sam's roles: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/ops/roles/payroll-owner/questions/"+asked.ID+"/reply", `{"text":"On the 28th."}`); code != 200 {
		t.Fatalf("reply as role: %d %s", code, out)
	}
	// SB-6703: sam starts the close; the role's steps are his, in order.
	code, out = r.do(t, "POST", "/v1/spaces/ops/runs", `{"doc":"docs:Ops/close.md"}`)
	var run ask.RunView
	if err := json.Unmarshal([]byte(out), &run); err != nil || code != 200 || len(run.Steps) != 3 || run.Steps[0].Owner != "sam@acme.example" || run.Steps[1].After != 1 {
		t.Fatalf("run: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/me/actions/"+run.Steps[1].Action+"/done", ""); code != http.StatusBadRequest || !strings.Contains(out, "comes after step 1") {
		t.Fatalf("a step out of order: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/me/actions/"+run.Steps[0].Action+"/done", `{"note":"the export button moved"}`); code != 200 {
		t.Fatalf("step 1: %d %s", code, out)
	}
	if code, out := r.do(t, "GET", "/v1/spaces/ops/runs/"+run.ID, ""); code != 200 || !strings.Contains(out, `"note":"the export button moved"`) {
		t.Fatalf("the run: %d %s", code, out)
	}
	// SB-6704: the scheduled close was offered to kim on the first working day; kim starts it.
	as("kim")
	code, out = r.do(t, "GET", "/v1/spaces/ops/questions", "")
	var q struct{ Items []ask.StewardItem }
	if err := json.Unmarshal([]byte(out), &q); err != nil || code != 200 {
		t.Fatalf("queue: %d %s", code, out)
	}
	offer := ""
	for _, it := range q.Items {
		if it.Offer != nil && it.Offer.Period == "2026-12" {
			offer = it.ID
		}
	}
	if offer == "" {
		t.Fatalf("no offer: %s", out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/ops/runs", `{"offer":"`+offer+`"}`); code != 200 {
		t.Fatalf("start the offer: %d %s", code, out)
	}
	// SB-6705: payroll passes from sam to ann; ann gets a brief, kim moves the open steps.
	if err := os.WriteFile(filepath.Join(share, "Ops/roles/payroll-owner.md"), []byte(strings.Replace(files["Ops/roles/payroll-owner.md"], "sam@acme.example", "ann@acme.example", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	sync()
	if _, err := r.cell.RunBusiness(ctx, first.AddDate(0, 0, 1)); err != nil {
		t.Fatal(err)
	}
	as("ann")
	if code, out := r.do(t, "GET", "/v1/spaces/me/questions", ""); code != 200 || !strings.Contains(out, "You now hold the role payroll-owner in ops") || !strings.Contains(out, "close: 2 of its steps") {
		t.Fatalf("ann's brief: %d %s", code, out)
	}
	as("kim")
	_, out = r.do(t, "GET", "/v1/spaces/ops/questions", "")
	_ = json.Unmarshal([]byte(out), &q)
	hand := ""
	for _, it := range q.Items {
		if it.Handover != nil && it.Handover.Role == "payroll-owner" {
			hand = it.ID
		}
	}
	if code, out := r.do(t, "POST", "/v1/spaces/ops/handovers/"+hand+"/move", ""); code != 200 || !strings.Contains(out, `"moved_count":3`) {
		t.Fatalf("move: %d %s", code, out)
	}
	as("ann")
	if code, out := r.do(t, "GET", "/v1/spaces/ops/runs/"+run.ID, ""); code != 200 || !strings.Contains(out, `"n":2,"text":"Check the totals","role":"payroll-owner","after":1,"action":"`) || !strings.Contains(out, `"owner":"ann@acme.example"`) {
		t.Fatalf("moved steps: %d %s", code, out)
	}
	// SB-6706: three runs that skip step 3 propose an edit to the procedure's owner, kim.
	as("sam")
	for i := 0; i < 3; i++ {
		_, out := r.do(t, "POST", "/v1/spaces/ops/runs", `{"doc":"docs:Ops/close.md"}`)
		var v ask.RunView
		if err := json.Unmarshal([]byte(out), &v); err != nil {
			t.Fatal(out)
		}
		for _, st := range v.Steps {
			as(map[string]string{"ann@acme.example": "ann", "sam@acme.example": "sam"}[st.Owner])
			body := ""
			if st.N == 3 {
				body = `{"skipped":true,"note":"nobody reads the summary"}`
			}
			if code, out := r.do(t, "POST", "/v1/me/actions/"+st.Action+"/done", body); code != 200 {
				t.Fatalf("step %d: %d %s", st.N, code, out)
			}
		}
		as("sam")
	}
	if _, err := r.cell.RunBusiness(ctx, first.AddDate(0, 0, 2)); err != nil {
		t.Fatal(err)
	}
	as("kim")
	if code, out := r.do(t, "GET", "/v1/spaces/me/questions", ""); code != 200 || !strings.Contains(out, "Suggested edit to close, step 3") || !strings.Contains(out, "nobody reads the summary") {
		t.Fatalf("kim's suggested edit: %d %s", code, out)
	}
}
