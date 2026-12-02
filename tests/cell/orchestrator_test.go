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

// SB-7301 to SB-7307 through a running cell. The operator's instruction is planned for the
// four heads that work, from the instruction alone, and nothing runs until Run; each item is
// drafted as its head's person, and the report shows finance's accepted, cited result and
// counts legal's, whose sources the operator can't open. Talking to the orchestrator answers
// what waits on them by code and makes a plan without running it. A sales item handed to
// legal makes one linked item; legal handing it back goes to the two holders. The morning
// brief counts what is done, waiting and blocked, with no model; the control room shows the
// heads, and a paused head's request waits; a rehearsal replays answered requests by code.
func TestOneOrchestratorThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	files := map[string]string{
		"Fin/roles/controller.md": "---\ntype: role\nholders: kim@acme.example\nagent: head-finance\n---\n# Controller\n",
		"Fin/variance.md":         "# November variance\n\nThe November freight variance is 4,000 dollars over budget.\n",
		"Ops/roles/ops-lead.md":   "---\ntype: role\nholders: op@acme.example\nagent: head-operations\n---\n# Ops lead\n",
		"Ops/carriers.md":         "# Carrier terms\n\nWe guarantee every carrier is paid within five days.\n",
		"Ops/rules/guarantee.md":  "---\ntype: rule\nowner: op@acme.example\napplies_to: heads\nnever_words: [guarantee]\n---\n# No guarantees\n\nA head never guarantees anything.\n",
		"Sales/roles/ae.md":       "---\ntype: role\nholders: lee@acme.example\nagent: head-sales\n---\n# Account executive\n",
		"Sales/pipeline.md":       "# November pipeline\n\nThe November pipeline closed two renewals with beta-freight.\n",
		"Legal/roles/counsel.md":  "---\ntype: role\nholders: ann@acme.example\nagent: head-legal\n---\n# Counsel\n",
		"Legal/obligations.md":    "# November obligations\n\nThe November notice for the gamma-parts lease is due on the 30th.\n",
	}
	for path, text := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		acl := "read domain:acme.example\nowner op@acme.example\n"
		switch {
		case strings.HasPrefix(path, "Legal/obligations"):
			acl = "read ann@acme.example\nowner ann@acme.example\n"
		case strings.HasPrefix(path, "Fin/variance"):
			acl = "read kim@acme.example\nread op@acme.example\nowner kim@acme.example\n"
		}
		_ = os.WriteFile(filepath.Join(share, filepath.Dir(path), ".acl"), []byte(acl), 0o644)
	}
	m := `tenant: acme-logistics
channel: stable
idp: oidc://login.acme.example
region: eu
connectors: { docs: folder }
agents: [ask]
orchestrator_usd: 5
spaces:
  finance:
    template: finance
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    requests: { categories: [Close], due_days: 2 }
    scope: { docs: ["/Fin/**"] }
  ops:
    template: operations
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    requests: { categories: [Ops], due_days: 2 }
    scope: { docs: ["/Ops/**"] }
  sales:
    template: sales
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    scope: { docs: ["/Sales/**"] }
  legal:
    template: legal
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    scope: { docs: ["/Legal/**"] }
  exec:
    template: executive
    label: restricted
    members: [group:exec]
    stewards: [group:exec]
    agents: []
    scope: { docs: ["/Exec/**"] }
`
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, m, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		return cfg
	})
	ctx := context.Background()
	ids := map[string]string{}
	for _, n := range []string{"op", "kim", "lee", "ann"} {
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
	for name, members := range map[string][]string{"all": {"op", "kim", "lee", "ann"}, "leads": {"op"}, "exec": {"op"}, "sb-operators": {"op"}} {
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
	for who, role := range map[string]string{"kim": "finance/controller", "op": "ops/ops-lead", "lee": "sales/ae", "ann": "legal/counsel"} {
		as(who)
		if code, out := r.do(t, "PUT", "/v1/me/agents/"+role, ""); code != 200 {
			t.Fatalf("%s lets the head work: %d %s", who, code, out)
		}
	}
	items := func() int {
		t.Helper()
		all, err := r.cell.Parts().Stewards.Work.WorkIn(ctx, "acme-logistics", "")
		if err != nil {
			t.Fatal(err)
		}
		return len(all)
	}

	// SB-7301: kim isn't one of the orchestrator's people; op plans, and nothing runs.
	as("kim")
	if code, _ := r.do(t, "POST", "/v1/orchestrator/plans", `{"instruction":"Close November and tell me what's off"}`); code != http.StatusForbidden {
		t.Fatalf("kim planned: %d", code)
	}
	as("op")
	code, out := r.do(t, "POST", "/v1/orchestrator/plans", `{"instruction":"Close November and tell me what's off"}`)
	var p ask.WorkPlan
	if err := json.Unmarshal([]byte(out), &p); err != nil || code != 200 || len(p.Items) != 4 || p.CeilingUSD != 5 {
		t.Fatalf("plan: %d %s", code, out)
	}
	if strings.Contains(out, "4,000") || items() != 0 {
		t.Fatalf("the plan read a document or something ran: %s", out)
	}
	code, out = r.do(t, "POST", "/v1/orchestrator/plans/"+p.ID+"/run", "")
	if code != 200 || items() != 4 {
		t.Fatalf("run: %d %s", code, out)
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
	accept := func(who, space string) {
		t.Helper()
		as(who)
		for _, it := range mine() {
			if it.Space == space && it.From == ask.FromOrchestrator && it.Result != nil {
				if code, out := r.do(t, "POST", "/v1/me/work/"+it.ID+"/accept", ""); code != 200 {
					t.Fatalf("%s accepts: %d %s", who, code, out)
				}
				return
			}
		}
		t.Fatalf("%s has no result to accept in %s: %+v", who, space, mine())
	}
	accept("kim", "finance")
	accept("ann", "legal")
	as("op")
	code, out = r.do(t, "GET", "/v1/orchestrator/plans/"+p.ID, "")
	var rep ask.WorkPlanReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil || code != 200 {
		t.Fatalf("report: %d %s", code, out)
	}
	for _, it := range rep.Items {
		switch it.Space {
		case "finance":
			if it.Result == nil || !strings.Contains(it.Result.Text, "4,000") || !strings.Contains(strings.Join(it.Result.Cites, ","), "Fin/variance.md") {
				t.Fatalf("finance's result: %s", out)
			}
		case "legal":
			if it.Result != nil || it.Hidden == 0 || !strings.Contains(it.Note, "legal finished; you can't open its sources") {
				t.Fatalf("legal's result: %s", out)
			}
		}
	}
	if strings.Contains(out, "gamma-parts lease") {
		t.Fatalf("the report shows what op can't open: %s", out)
	}

	// SB-7303: what waits on op, by code; an instruction plans and doesn't run.
	as("op")
	if code, out := r.do(t, "POST", "/v1/spaces/ops/requests", `{"category":"Ops","text":"Which carriers do we pay first?"}`); code != 200 {
		t.Fatalf("ops request: %d %s", code, out)
	}
	code, out = r.do(t, "POST", "/v1/orchestrator", `{"text":"@chief what's waiting on me?"}`)
	if code != 200 || !strings.Contains(out, `"kind":"status"`) || !strings.Contains(out, "2 items wait on you.") {
		t.Fatalf("waiting on me: %d %s", code, out)
	}
	before := items()
	code, out = r.do(t, "POST", "/v1/orchestrator", `{"text":"@chief prepare the board pack"}`)
	if code != 200 || !strings.Contains(out, `"kind":"plan"`) || !strings.Contains(out, `"link":"/?plan=op_`) || items() != before {
		t.Fatalf("an instruction: %d %s", code, out)
	}

	// SB-7304: lee hands sales's item to legal; ann handing it back goes to both of them.
	as("lee")
	var sales ask.WorkView
	for _, it := range mine() {
		if it.Space == "sales" {
			sales = it
		}
	}
	code, out = r.do(t, "POST", "/v1/me/work/"+sales.ID+"/hand", `{"to":"legal"}`)
	if code != 200 || !strings.Contains(out, `"from":"handoff"`) || !strings.Contains(out, `"chain":["sales","legal"]`) {
		t.Fatalf("hand to legal: %d %s", code, out)
	}
	as("ann")
	var handed ask.WorkView
	for _, it := range mine() {
		if it.From == ask.FromHandoff {
			handed = it
		}
	}
	if handed.Parent != sales.ID {
		t.Fatalf("the linked item: %+v", mine())
	}
	before = items()
	if code, out := r.do(t, "POST", "/v1/me/work/"+handed.ID+"/hand", `{"to":"sales"}`); code != 200 || items() != before {
		t.Fatalf("hand back: %d %s", code, out)
	}
	for _, who := range []string{"ann", "lee"} {
		as(who)
		if _, out := r.do(t, "GET", "/v1/spaces/me/questions", ""); !strings.Contains(out, "agree between you who does it") {
			t.Fatalf("%s wasn't asked: %s", who, out)
		}
	}

	// SB-7305: op's morning, by code.
	as("op")
	code, out = r.do(t, "GET", "/v1/orchestrator/brief", "")
	var b ask.Brief
	if err := json.Unmarshal([]byte(out), &b); err != nil || code != 200 || len(b.Done) != 2 || len(b.Blocked) != 1 || len(b.Waiting) < 2 {
		t.Fatalf("brief: %d %s", code, out)
	}
	if strings.Contains(out, "gamma-parts lease") {
		t.Fatalf("the brief shows what op can't open: %s", out)
	}
	if told, err := r.cell.RunBusiness(ctx, nextWorkingMorning()); err != nil {
		t.Fatal(err)
	} else {
		found := false
		for _, a := range told {
			if a.Kind == "operator" {
				// Done counts the last 24 hours, so before 09:00 UTC the items done today fall outside
				// tomorrow morning's brief; what is blocked is open, whatever the hour.
				found = found || (strings.HasPrefix(a.Text, "Your morning: ") && strings.Contains(a.Text, "1 blocked by a rule"))
			}
		}
		if !found {
			t.Fatalf("no morning brief told: %+v", told)
		}
	}

	// SB-7306: the control room shows four heads; a paused head's request waits, queued.
	code, out = r.do(t, "GET", "/v1/admin/work", "")
	var room ask.ControlRoom
	if err := json.Unmarshal([]byte(out), &room); err != nil || code != 200 || len(room.Heads) != 4 || room.Saved.Method == "" {
		t.Fatalf("control room: %d %s", code, out)
	}
	as("kim")
	if code, _ := r.do(t, "GET", "/v1/admin/work", ""); code != http.StatusForbidden {
		t.Fatalf("kim saw the control room: %d", code)
	}
	as("op")
	if code, out := r.do(t, "POST", "/v1/spaces/finance/agents/head-finance/pause", `{"reason":"Paused for the test"}`); code != 200 {
		t.Fatalf("pause: %d %s", code, out)
	}
	as("lee")
	if code, out := r.do(t, "POST", "/v1/spaces/finance/requests", `{"category":"Close","text":"What is the November variance?"}`); code != 200 || strings.Contains(out, `"work"`) {
		t.Fatalf("a request to a paused head: %d %s", code, out)
	}

	// SB-7307: the rehearsal replays the answered request by code; nothing is sent.
	as("op")
	if code, out := r.do(t, "POST", "/v1/spaces/finance/agents/head-finance/resume", `{"reason":"Resumed for the test"}`); code != 200 {
		t.Fatalf("resume: %d %s", code, out)
	}
	_, out = r.do(t, "GET", "/v1/spaces/finance/questions", "")
	var qs struct{ Items []ask.StewardItem }
	_ = json.Unmarshal([]byte(out), &qs)
	for _, q := range qs.Items {
		if q.Request != nil {
			if code, out := r.do(t, "POST", "/v1/spaces/finance/questions/"+q.ID+"/reply", `{"text":"See the variance.","cites":[]}`); code != 200 {
				t.Fatalf("reply: %d %s", code, out)
			}
		}
	}
	queued := len(qs.Items)
	code, out = r.do(t, "POST", "/v1/spaces/finance/heads/rehearse", "")
	var rh ask.Rehearsal
	if err := json.Unmarshal([]byte(out), &rh); err != nil || code != 200 || rh.Cases != 1 || rh.Agree+rh.Differ+rh.Asks+rh.Blocked != 1 {
		t.Fatalf("rehearse: %d %s", code, out)
	}
	if strings.Contains(out, "variance is") {
		t.Fatalf("the rehearsal keeps text: %s", out)
	}
	if _, out := r.do(t, "GET", "/v1/spaces/finance/questions", ""); strings.Count(out, `"id":"qs_`) != queued {
		t.Fatalf("the rehearsal queued something: %s", out)
	}
}

// nextWorkingMorning is 09:00 UTC on the next working day.
func nextWorkingMorning() time.Time {
	d := time.Now().UTC().AddDate(0, 0, 1)
	for d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		d = d.AddDate(0, 0, 1)
	}
	return time.Date(d.Year(), d.Month(), d.Day(), 9, 0, 0, 0, time.UTC)
}
