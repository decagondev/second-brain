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

	"example.com/second-brain/internal/adapters/connectors/bamboohr/bamboohrtest"
	"example.com/second-brain/internal/adapters/oidc/oidctest"
	"example.com/second-brain/internal/cell/ingestsvc"
	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/cell/wire/celltest"
	"example.com/second-brain/internal/core/ask"
)

const workforceManifest = `tenant: acme-logistics
channel: stable
idp: oidc://login.acme.example
region: eu
connectors: { docs: folder, hris: bamboohr }
agents: [ask]
spaces:
  finance:
    template: finance
    label: internal
    agents: [ask]
    members: [group:finance]
    stewards: [group:fin-leads]
    scope: { docs: ["/Fin/**"], hris: ["**"] }
`

// SB-8901 to SB-8906 through a running cell, on a recorded BambooHR. The first read only
// records; then a leaver and a joiner are proposed to the stewards, and confirming the
// leaver asks them for what only they know. The accounts-payable holder's time off, with no
// delegate, is told to the controller a week ahead. Both of the role's duties rest on its
// holder. The plan counts its seats and the two people requested. The holder learns the role
// and chooses to tell the controller; the controller drafts a hiring kit. On the leaver's
// last day their grants and delegations end.
func TestOneWorkforceThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	for path, text := range map[string]string{
		"Fin/.acl":                      "read domain:acme.example\nowner kim@acme.example\n",
		"Fin/roles/accounts-payable.md": "---\ntype: role\nholders: kim@acme.example\nreports_to: controller\n---\n# Accounts payable\n\nPays the company's suppliers.\n\n- Pay supplier invoices on time\n- Reconcile the payments queue weekly\n",
		"Fin/roles/controller.md":       "---\ntype: role\nholders: sam@acme.example\n---\n# Controller\n\n- Close the books each month\n",
		"Fin/pay-supplier-invoices.md":  "# Pay supplier invoices\n\nPay supplier invoices on time: check each one against its order, then pay it in the ledger.",
		"Fin/requisitions/ap.md":        "---\ntype: requisition\nrole: accounts-payable\nseats: 2\n---\n# Two more in accounts payable\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().UTC() // wall clock ok: fixture dates relative to today
	day := func(d time.Time) string { return d.Format(time.DateOnly) }
	b := bamboohrtest.New()
	t.Cleanup(b.Server.Close)
	b.PutEmployee("1", map[string]string{"displayName": "Kim", "workEmail": "kim@acme.example", "jobTitle": "Accounts payable clerk", "department": "Finance", "hireDate": "2025-01-06", "payRate": "PAY-KIM"}, true)
	b.PutEmployee("2", map[string]string{"displayName": "Sam", "workEmail": "sam@acme.example", "jobTitle": "Controller", "department": "Finance", "hireDate": "2024-03-01"}, true)
	b.PutTimeOff(bamboohrtest.Away{EmployeeID: "1", Start: day(now.AddDate(0, 0, 3)), End: day(now.AddDate(0, 0, 10)), Kind: "Medical"})
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, workforceManifest, map[string]string{"connectors/hris": b.CredsJSON()})
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}, "hris": {Base: b.Base()}}
		return cfg
	})
	ids := map[string]string{}
	for _, n := range []string{"zed", "kim", "sam"} {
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
	for name, members := range map[string][]string{"finance": {"kim", "sam", "zed"}, "fin-leads": {"sam"}} {
		var ms []string
		for _, x := range members {
			ms = append(ms, `{"value":"`+ids[x]+`"}`)
		}
		if code, body := r.do(t, "POST", "/scim/v2/Groups", `{"displayName":"`+name+`","members":[`+strings.Join(ms, ",")+`]}`,
			"Authorization", "Bearer scim-token", "Content-Type", "application/scim+json"); code != http.StatusCreated {
			t.Fatalf("SCIM group: %d %s", code, body)
		}
	}
	ctx := context.Background()
	svc := &ingestsvc.Service{Cell: r.cell, Alert: &alerts{}}
	sync := func() {
		t.Helper()
		if fails := svc.SyncAll(ctx); len(fails) > 0 {
			t.Fatal(fails)
		}
	}
	sync()
	x := r.cell.Parts().Stewards

	// SB-8901: the first read records; a leaver and a joiner are then proposed.
	if ns, err := x.PeopleChanges(ctx, now); err != nil || len(ns) != 0 {
		t.Fatalf("first read: %+v %v", ns, err)
	}
	b.PutEmployee("1", map[string]string{"displayName": "Kim", "workEmail": "kim@acme.example", "jobTitle": "Accounts payable clerk", "department": "Finance",
		"hireDate": "2025-01-06", "terminationDate": day(now.AddDate(0, 0, 20)), "payRate": "PAY-KIM"}, true)
	b.PutEmployee("3", map[string]string{"displayName": "Zed", "workEmail": "zed@acme.example", "jobTitle": "Accounts payable clerk", "department": "Finance", "hireDate": day(now)}, true)
	sync()
	ns, err := x.PeopleChanges(ctx, now)
	if err != nil || len(ns) != 2 {
		t.Fatalf("changes: %+v %v", ns, err)
	}
	as("sam")
	code, out := r.do(t, "GET", "/v1/spaces/finance/questions", "")
	if code != 200 || !strings.Contains(out, "kim@acme.example is a leaver") || !strings.Contains(out, "zed@acme.example is a joiner") || strings.Contains(out, "PAY-KIM") {
		t.Fatalf("queue: %d %s", code, out)
	}
	var queue struct {
		Items []struct{ ID, Question string } `json:"items"`
	}
	_ = json.Unmarshal([]byte(out), &queue)
	leaver := ""
	for _, q := range queue.Items {
		if strings.Contains(q.Question, "leaver") {
			leaver = q.ID
		}
	}
	if code, out := r.do(t, "POST", "/v1/spaces/finance/people-changes/"+leaver, `{"confirm":true}`); code != 200 || !strings.Contains(out, `"state":"confirmed"`) {
		t.Fatalf("confirm: %d %s", code, out)
	}
	as("kim")
	if code, out := r.do(t, "GET", "/v1/me/capture", ""); code != 200 || !strings.Contains(out, "accounts-payable") {
		t.Fatalf("capture for the leaver: %d %s", code, out)
	}

	// SB-8902: kim's time off, with no delegate, goes to the controller a week ahead.
	ns, err = x.CoverAhead(ctx, now)
	if err != nil || len(ns) != 1 || ns[0].To[0] != ids["sam"] || !strings.Contains(ns[0].Text, "accounts-payable") || strings.Contains(ns[0].Text, "Medical") {
		t.Fatalf("cover ahead: %+v %v", ns, err)
	}

	// SB-8903: both duties rest on the holder; the holder sees them.
	var risk ask.KnowledgeRisk
	code, out = r.do(t, "GET", "/v1/spaces/finance/knowledge-risk", "")
	if err := json.Unmarshal([]byte(out), &risk); err != nil || code != 200 {
		t.Fatalf("risk: %d %s", code, out)
	}
	found := false
	for _, rr := range risk.Roles {
		if rr.Role == "accounts-payable" {
			found = rr.Flag && rr.Rests == 2 && rr.Duties == 2 && len(rr.Items) == 2
		}
	}
	if !found {
		t.Fatalf("risk: %s", out)
	}

	// SB-8904: the plan, by seat.
	var plan ask.WorkforcePlan
	code, out = r.do(t, "GET", "/v1/spaces/finance/workforce", "")
	if err := json.Unmarshal([]byte(out), &plan); err != nil || code != 200 || plan.People != 2 || len(plan.Seats) != 2 || strings.Contains(out, "kim@") {
		t.Fatalf("plan: %d %s", code, out)
	}
	for _, s := range plan.Seats {
		if s.Role == "accounts-payable" && s.Requested != 2 {
			t.Fatalf("requested: %s", out)
		}
	}

	// SB-8905: kim learns the role and chooses to tell the controller.
	code, out = r.do(t, "GET", "/v1/spaces/finance/roles/accounts-payable/learn", "")
	if code != 200 || !strings.Contains(out, "Pay supplier invoices on time") {
		t.Fatalf("learn: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/finance/roles/accounts-payable/learn/finished", ""); code != 200 || !strings.Contains(out, `"told":1`) {
		t.Fatalf("finished: %d %s", code, out)
	}
	as("zed")
	if code, _ := r.do(t, "GET", "/v1/spaces/finance/roles/accounts-payable/learn", ""); code != http.StatusForbidden {
		t.Fatalf("a member who holds no seat saw the path: %d", code)
	}

	// SB-8906: the controller drafts a hiring kit; no candidate in it.
	as("sam")
	code, out = r.do(t, "POST", "/v1/spaces/finance/roles/accounts-payable/hiring-kit", "")
	var kit ask.HiringKit
	if err := json.Unmarshal([]byte(out), &kit); err != nil || code != 200 || len(kit.Duties) != 2 || len(kit.Questions) != 4 {
		t.Fatalf("kit: %d %s", code, out)
	}

	// SB-8901: on the leaver's last day, their grants and delegations end.
	if ns, err := x.PeopleChanges(ctx, now.AddDate(0, 0, 21)); err != nil || len(ns) != 1 || !strings.Contains(ns[0].Text, "last day") {
		t.Fatalf("last day: %+v %v", ns, err)
	}
}
