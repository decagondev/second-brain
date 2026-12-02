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

// SB-8601 to SB-8606 through a running cell. Accounts payable has one holder, no delegate
// and no agent: its cover is single. The holder-leaves drill on it, run sealed, leaves its
// 12 items stuck, finds it, and writes nothing but its record: the items, questions and
// stand-ins are as they were. A role that changed hands drafts a drill a steward keeps. A
// hire replayed takes work off the stuck pile, and a batch carries its replay. Demand ahead
// shows its inputs; and the quarter's first working day drills, proposing the finding as
// an issue.
func TestDrillTheCompanyThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	for path, text := range map[string]string{
		"Fin/.acl":                "read domain:acme.example\n",
		"Fin/roles/controller.md": "---\ntype: role\nholders: kim@acme.example\nagent: head-finance\n---\n# Controller\n\n- Close the books\n",
		"Fin/roles/ap-clerk.md":   "---\ntype: role\nholders: ana@acme.example\nagent: job-accounts-payable\nreports_to: controller\n---\n# Accounts payable clerk\n\n- Match invoices to orders and receipts and file the exceptions\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	m := `tenant: acme-logistics
channel: stable
idp: oidc://login.acme.example
region: eu
connectors: { docs: folder }
agents: [ask]
spaces:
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
	for name, members := range map[string][]string{"all": {"sam", "kim", "ana", "lee"}, "leads": {"sam"}} {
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
	x := r.cell.Parts().Stewards
	now := time.Now().UTC()
	for i := 0; i < 12; i++ {
		at := now.AddDate(0, 0, -20+i)
		if err := r.cell.Traces.PutStewardQuestion(ctx, ask.StewardQuestion{ID: "qs_ap" + string(rune('a'+i)), Tenant: "acme-logistics", Asker: ids["lee"], Space: ask.SpaceKey("fin"),
			At: at, Question: "Pay INV-" + string(rune('a'+i)), Role: &ask.RoleRef{Name: "ap-clerk"}, Request: &ask.RequestMeta{Category: "Invoices", DueDays: 2, Due: at.AddDate(0, 0, 2)}}); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := func() string {
		t.Helper()
		qs, err := r.cell.Traces.StewardQueue(ctx, "acme-logistics", ask.SpaceKey("fin"))
		if err != nil {
			t.Fatal(err)
		}
		items, err := x.Work.WorkIn(ctx, "acme-logistics", "")
		if err != nil {
			t.Fatal(err)
		}
		var keep []ask.StewardQuestion
		for _, q := range qs {
			if q.Drill == nil {
				keep = append(keep, q)
			}
		}
		b, _ := json.Marshal([]any{keep, items})
		return string(b)
	}

	// SB-8603: the clerk's cover is single; lee, a member, sees it.
	as("lee")
	code, out := r.do(t, "GET", "/v1/spaces/fin/cover", "")
	if code != 200 || !strings.Contains(out, `"role":"ap-clerk","holders":1,"delegate":false,"agent":false,"reports_to":"controller","single":true`) || strings.Contains(out, "@") {
		t.Fatalf("cover: %d %s", code, out)
	}
	if code, _ := r.do(t, "POST", "/v1/spaces/fin/drills/holder-leaves/run", ""); code == 200 {
		t.Fatal("lee ran a drill")
	}

	// SB-8601: the holder-leaves drill, sealed.
	as("sam")
	before := snapshot()
	code, out = r.do(t, "POST", "/v1/spaces/fin/drills/holder-leaves/run", "")
	var run ask.DrillRun
	if err := json.Unmarshal([]byte(out), &run); err != nil || code != 200 {
		t.Fatalf("run: %d %s", code, out)
	}
	var ap ask.DrillRoleResult
	for _, rr := range run.Result.Roles {
		if rr.Role == "ap-clerk" {
			ap = rr
		}
	}
	if ap.Cases != 12 || ap.Stuck != 12 || ap.WithoutStuck != 0 || ap.ClimbsTo != "controller" || len(run.Result.Findings) == 0 || !strings.Contains(run.Result.Findings[0].Fix, "delegate") {
		t.Fatalf("the drill: %+v", run.Result)
	}
	if after := snapshot(); after != before {
		t.Fatalf("the drill changed the cell:\n%s\n%s", before, after)
	}
	code, out = r.do(t, "GET", "/v1/spaces/fin/drills", "")
	var list ask.DrillList
	if err := json.Unmarshal([]byte(out), &list); err != nil || code != 200 || len(list.BuiltIn) != 5 || len(list.Runs) != 1 || list.Runs[0].Stuck < 12 {
		t.Fatalf("drills: %d %s", code, out)
	}

	// SB-8602: a role that changed hands drafts a drill, kept by a steward, then run.
	if err := r.cell.Traces.PutStewardQuestion(ctx, ask.StewardQuestion{ID: "qs_hand", Tenant: "acme-logistics", Asker: ask.RuleAsker, Space: ask.SpaceKey("fin"), At: now,
		Question: "controller changed hands", Handover: &ask.RoleHandover{Role: "controller", From: []string{"zed@acme.example"}, To: []string{"kim@acme.example"}, At: now}}); err != nil {
		t.Fatal(err)
	}
	if code, out := r.do(t, "GET", "/v1/spaces/fin/drills", ""); code != 200 || !strings.Contains(out, `"name":"handover-qs_hand"`) {
		t.Fatalf("drafted: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/fin/drills/handover-qs_hand/run", ""); code == 200 {
		t.Fatalf("a drafted drill ran before it was kept: %s", out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/fin/drills", `{"name":"handover-qs_hand"}`); code != 200 {
		t.Fatalf("keep: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/fin/drills/handover-qs_hand/run", ""); code != 200 {
		t.Fatalf("run the kept drill: %d %s", code, out)
	}

	// SB-8604: hiring an agent for the clerk takes work off the pile; a batch carries it.
	code, out = r.do(t, "POST", "/v1/spaces/fin/replay", `{"kind":"hire","role":"ap-clerk"}`)
	var rep ask.ReplayResult
	if err := json.Unmarshal([]byte(out), &rep); err != nil || code != 200 || len(rep.Before) != 2 {
		t.Fatalf("replay: %d %s", code, out)
	}
	code, out = r.do(t, "POST", "/v1/spaces/fin/hires/batch", `{"hires":[{"role":"ap-clerk","agent":"job-accounts-payable"}]}`)
	var batch ask.BatchResponse
	if err := json.Unmarshal([]byte(out), &batch); err != nil || code != 200 || len(batch.Hires) != 1 || batch.Hires[0].Replay == nil || batch.Hires[0].Replay.Role != "ap-clerk" {
		t.Fatalf("batch: %d %s", code, out)
	}

	// SB-8605: demand ahead, with its inputs.
	if code, out := r.do(t, "GET", "/v1/spaces/fin/demand", ""); code != 200 || !strings.Contains(out, `"role":"ap-clerk"`) || !strings.Contains(out, `"forecast":[`) {
		t.Fatalf("demand: %d %s", code, out)
	}

	// SB-8606: the quarter's first working day drills, once, and proposes the finding.
	q := time.Date(now.Year()+1, time.January, 1, 9, 0, 0, 0, time.UTC)
	for q.Weekday() == time.Saturday || q.Weekday() == time.Sunday {
		q = q.AddDate(0, 0, 1)
	}
	for i := 0; i < 12; i++ { // the quarter's last 30 days of work for the clerk
		at := q.AddDate(0, 0, -20+i)
		if err := r.cell.Traces.PutStewardQuestion(ctx, ask.StewardQuestion{ID: "qs_q" + string(rune('a'+i)), Tenant: "acme-logistics", Asker: ids["lee"], Space: ask.SpaceKey("fin"),
			At: at, Question: "Pay INV-q" + string(rune('a'+i)), Role: &ask.RoleRef{Name: "ap-clerk"}, Request: &ask.RequestMeta{Category: "Invoices", DueDays: 2, Due: at.AddDate(0, 0, 2)}}); err != nil {
			t.Fatal(err)
		}
	}
	ns, err := x.DrillRhythm(ctx, q)
	if err != nil || len(ns) != 1 || !strings.HasPrefix(ns[0].Key, "drill/") {
		t.Fatalf("the rhythm: %+v %v", ns, err)
	}
	if ns, err := x.DrillRhythm(ctx, q); err != nil || len(ns) != 0 {
		t.Fatalf("drilled twice: %+v %v", ns, err)
	}
	code, out = r.do(t, "GET", "/v1/spaces/fin/issues", "")
	if code != 200 || !strings.Contains(out, "Proposed: name a delegate for ap-clerk") {
		t.Fatalf("issues: %d %s", code, out)
	}
}
