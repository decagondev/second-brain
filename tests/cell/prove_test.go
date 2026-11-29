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
	"example.com/second-brain/internal/core/audit"
)

// SB-7101 to SB-7106 through a running cell. A control is missing until its procedure's run
// is done, then met, with the run as its evidence; the signed evidence pack holds no
// document text and verifies, and a member who isn't an admin can't make one; the
// operating view counts the space's parts; a question to the records is turned into a
// filter, shown, and run by code over the records the asker can open; and an empty space
// lists the parts it lacks and drafts starters, marked as the brain's.
func TestProveItRunsThroughARunningCell(t *testing.T) {
	now := time.Now().UTC()
	share := t.TempDir()
	files := map[string]string{
		"Ops/controls/close.md":   "---\ntype: control\nowner: role:controller\nevery: quarter\nframeworks: SOC 2 CC6.1\nevidence: procedure:docs:Ops/procedures/close.md\n---\n# Month-end close is done\n",
		"Ops/controls/broken.md":  "---\ntype: control\nevery: fortnight\n---\n# Broken control\n",
		"Ops/procedures/close.md": "---\ntype: procedure\n---\n# Close the books\n\n1. Export the ledger\n2. Check the totals (after: 1)\n",
		"Ops/roles/controller.md": "---\ntype: role\nholders: kim@acme.example\n---\n# Controller\n",
		"Ops/vendors/zoom.md":     "---\ntype: vendor\nowner: sam@acme.example\nannual_cost: 12000\nrenewal: 2027-02-01\n---\n# Zoom\n",
		"Ops/vendors/chatly.md":   "---\ntype: vendor\nowner: sam@acme.example\nannual_cost: 5000\nrenewal: 2027-02-15\n---\n# Chatly\n",
		"Ops/vendors/boxes.md":    "---\ntype: vendor\nowner: sam@acme.example\nannual_cost: 20000\nrenewal: 2027-06-01\n---\n# Boxes\n",
		"Ops/secret/zebra.md":     "---\ntype: vendor\nowner: sam@acme.example\nannual_cost: 30000\nrenewal: 2027-01-10\n---\n# Zebra Freight\n",
		"New/kpis.csv":            "Month,Parcels\n2026-10,100\n2026-11,120\n",
		"New/how-to-ship.md":      "# How to ship a parcel\n\n1. Weigh it\n2. Print the label\n3. Book the courier\n",
	}
	for path, text := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		acl := "read domain:acme.example\nowner sam@acme.example\n"
		if strings.Contains(path, "secret") {
			acl = "read sam@acme.example\n"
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
  ops:
    template: operations
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    scope: { docs: ["/Ops/**", "/notes/ops/**"] }
  new:
    members: [group:all]
    stewards: [group:leads]
    agents: []
    scope: { docs: ["/New/**", "/notes/new/**"] }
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

	// SB-7101: the close control is missing; its owner, kim, sees why; the broken one is hers
	// to fix only if she owns it (it has no owner, so the steward sees it).
	as("kim")
	code, out := r.do(t, "GET", "/v1/spaces/ops/controls", "")
	var cs ask.ControlsResponse
	if err := json.Unmarshal([]byte(out), &cs); err != nil || code != 200 || len(cs.Controls) != 1 || cs.Controls[0].Status != ask.ControlMissing || len(cs.Controls[0].Why) != 1 {
		t.Fatalf("kim's controls: %d %s", code, out)
	}
	code, out = r.do(t, "POST", "/v1/spaces/ops/runs", `{"doc":"docs:Ops/procedures/close.md"}`)
	var run ask.RunView
	if err := json.Unmarshal([]byte(out), &run); err != nil || code != 200 || len(run.Steps) != 2 {
		t.Fatalf("run: %d %s", code, out)
	}
	for _, st := range run.Steps {
		if code, out := r.do(t, "POST", "/v1/me/actions/"+st.Action+"/done", ""); code != 200 {
			t.Fatalf("step %d: %d %s", st.N, code, out)
		}
	}
	_, out = r.do(t, "GET", "/v1/spaces/ops/controls", "")
	if err := json.Unmarshal([]byte(out), &cs); err != nil || cs.Controls[0].Status != ask.ControlMet || cs.Controls[0].Evidence[0].Ref != run.ID {
		t.Fatalf("the control after the run: %s", out)
	}
	// SB-7103: the pack lists the run, holds no document text, verifies; kim isn't an admin.
	if code, _ := r.do(t, "GET", "/v1/admin/evidence?framework=SOC+2+CC6.1", ""); code != http.StatusForbidden {
		t.Fatalf("a member made an evidence pack: %d", code)
	}
	p, err := r.cell.Parts().Stewards.Evidence(ctx, "soc 2 cc6.1", now.AddDate(0, -1, 0), now.AddDate(0, 0, 1))
	if err != nil || len(p.Controls) == 0 || p.Controls[len(p.Controls)-1].Status != ask.ControlMet {
		t.Fatalf("pack: %+v %v", p, err)
	}
	sg, err := audit.NewSigner("acme-logistics", make([]byte, 32)) // the fixture has no anchor seed
	if err != nil {
		t.Fatal(err)
	}
	sp, err := ask.SignPack(p, sg, now)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(sp)
	if strings.Contains(string(raw), "Export the ledger") || strings.Contains(string(raw), "Month-end close is done") {
		t.Fatalf("the pack holds document text: %s", raw)
	}
	if _, err := ask.VerifyPack(raw, sp.Key); err != nil {
		t.Fatal(err)
	}
	if _, err := ask.VerifyPack([]byte(strings.Replace(string(raw), ask.ControlMet, ask.ControlMissing, 1)), ""); err == nil {
		t.Fatal("a changed pack verified")
	}

	// SB-7104: the operating view counts roles filled and controls met.
	code, out = r.do(t, "GET", "/v1/spaces/ops/operating", "")
	if code != 200 || !strings.Contains(out, `{"part":"roles filled","count":1,"total":1,"share":100}`) || !strings.Contains(out, `{"part":"controls met","count":1,"total":1,"share":100}`) {
		t.Fatalf("operating: %d %s", code, out)
	}
	if strings.Contains(out, "kim") || strings.Contains(out, "sam") {
		t.Fatalf("the operating view names a person: %s", out)
	}

	// SB-7105: the question becomes a filter, shown; Zebra, which kim can't open, is counted.
	code, out = r.do(t, "POST", "/v1/records/ask", `{"question":"Which vendors renew before March and cost over $10k?"}`)
	var rr ask.RecordsResponse
	if err := json.Unmarshal([]byte(out), &rr); err != nil || code != 200 || len(rr.Rows) != 1 || rr.Rows[0].Title != "zoom" || rr.Hidden != 1 {
		t.Fatalf("ask the records: %d %s", code, out)
	}
	if !strings.Contains(rr.Filter, "vendors where annual_cost > 10000") || strings.Contains(out, "Zebra") {
		t.Fatalf("filter: %s", out)
	}
	if code, out := r.do(t, "GET", "/v1/records?type=vendor&where=colour=blue", ""); code != 200 || !strings.Contains(out, `"unknown":["colour"]`) {
		t.Fatalf("a field no record has: %d %s", code, out)
	}
	if code, out := r.do(t, "GET", "/v1/records?type=spaceship", ""); code != http.StatusBadRequest {
		t.Fatalf("a type that isn't one: %d %s", code, out)
	}

	// SB-7106: the empty space lists what it lacks; sam drafts starters, marked as the brain's.
	if code, _ := r.do(t, "GET", "/v1/spaces/new/setup", ""); code != http.StatusForbidden {
		t.Fatalf("a member saw setup: %d", code)
	}
	as("sam")
	code, out = r.do(t, "GET", "/v1/spaces/new/setup", "")
	var su ask.SetupResponse
	if err := json.Unmarshal([]byte(out), &su); err != nil || code != 200 || su.Missing != len(ask.SetupParts) {
		t.Fatalf("setup: %d %s", code, out)
	}
	for part, want := range map[string]string{"metrics": "column: Parcels", "procedures": "3. Book the courier", "roles": "type: role", "plan": "type: strategy", "meeting": "meeting: tuesday"} {
		code, out := r.do(t, "POST", "/v1/spaces/new/setup/"+part, "")
		if code != 200 || !strings.Contains(out, want) {
			t.Fatalf("setup %s: %d %s", part, code, out)
		}
	}
	_, out = r.do(t, "GET", "/v1/spaces/new/questions", "")
	if strings.Count(out, `"kind":"setup"`) != 5 || !strings.Contains(out, `"agent":"setup"`) {
		t.Fatalf("drafts: %s", out)
	}
}
