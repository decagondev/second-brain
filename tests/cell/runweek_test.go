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

// draftDay is the first working day from today, and meetingDay the working day after it:
// the business tick drafts an agenda on draftDay for a meeting on meetingDay.
func draftDay() (draft, meeting time.Time) {
	d := time.Now().UTC()
	d = time.Date(d.Year(), d.Month(), d.Day(), 9, 0, 0, 0, time.UTC)
	for d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		d = d.AddDate(0, 0, 1)
	}
	m := d.AddDate(0, 0, 1)
	for m.Weekday() == time.Saturday || m.Weekday() == time.Sunday {
		m = m.AddDate(0, 0, 1)
	}
	return d, m
}

// SB-6601 to SB-6607 through a running cell. Metrics are computed by code as their owner
// from a sheet and from tickets; the scorecard shows each against its target, counts the
// one whose sheet the member can't open (LAW-35) and lists a broken one for its owner only;
// a goal's key result moves with its metric; a metric red two weeks running proposes one
// issue; a member raises an issue, the steward ranks it and solves it with a decision; the
// day before the meeting an agenda waits for the steward, and the meeting's transcript
// proposes the issue it solved.
func TestRunTheWeekThroughARunningCell(t *testing.T) {
	now, meet := draftDay()
	week := func(back int) string { return now.AddDate(0, 0, -7*back).Format(time.DateOnly) }
	share := t.TempDir()
	files := map[string]string{
		"Ops/kpis.csv": fmt.Sprintf("Week,Shipments\n%s,600\n%s,300\n%s,280\n", week(2), week(1), week(0)),
		"Ops/metrics/shipments.md": "---\ntype: metric\nowner: sam@acme.example\nunit: count\ntarget: 500\ndirection: up\nsource: sheet\nsheet: Ops/kpis.csv\n" +
			"column: Shipments\nop: sum\ndate_column: Week\n---\n# Shipments\n\nParcels shipped each week.",
		"Ops/metrics/bugs.md":   "---\ntype: metric\nowner: sam@acme.example\ntarget: 3\ndirection: down\nsource: tickets\nconnector: docs\nlabel: bug\n---\n# Open bugs\n",
		"Ops/metrics/broken.md": "---\ntype: metric\nowner: sam@acme.example\nsource: sheet\nsheet: Ops/kpis.csv\ncolumn: Shipments\n---\n# Broken metric\n",
		"Ops/metrics/costs.md":  "---\ntype: metric\nowner: sam@acme.example\ntarget: 10\nsource: sheet\nsheet: Ops/secret/costs.csv\ncolumn: Cost\nop: sum\n---\n# Costs\n",
		"Ops/secret/costs.csv":  "Item,Cost\nzebra crates,7\n",
		"Ops/goals/ship.md":     "---\ntype: goal\nowner: sam@acme.example\nquarter: 2026-Q4\nstatus: on track\nkey_results: Shipments=500\n---\n# Ship more\n",
		"Ops/tickets/t1.md":     "OPS-1 Scanner jams\n\nLabels: bug\nStatus: Open\n\nThe scanner jams.",
		"Ops/decisions/dock.md": "---\ntype: decision\n---\n# Decision: a second dock\n\nWe open a second dock for late parcels.",
	}
	for path, text := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		acl := "read domain:acme.example\n"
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
    members: [group:ops]
    stewards: [group:ops-leads]
    agents: []
    meeting: ` + strings.ToLower(meet.Weekday().String()) + `
    scope: { docs: ["/Ops/**", "/notes/ops/**"] }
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
	for name, members := range map[string][]string{"ops": {"sam", "kim"}, "ops-leads": {"sam"}} {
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
	told, err := r.cell.RunBusiness(ctx, now)
	if err != nil {
		t.Fatal(err)
	}

	// SB-6603: kim sees shipments and bugs; costs (sam's sheet) is counted, broken not shown.
	as("kim")
	code, out := r.do(t, "GET", "/v1/spaces/ops/scorecard", "")
	var sc ask.ScorecardResponse
	if err := json.Unmarshal([]byte(out), &sc); err != nil || code != 200 || len(sc.Metrics) != 2 || sc.Hidden != 1 || len(sc.Problems) != 0 {
		t.Fatalf("kim's scorecard: %d %s", code, out)
	}
	if strings.Contains(out, "zebra") || strings.Contains(out, `"costs"`) || strings.Contains(out, `"broken"`) {
		t.Fatalf("kim was shown what she can't open, or a broken metric: %s", out)
	}
	var ship *ask.MetricRow
	for i := range sc.Metrics {
		if sc.Metrics[i].Title == "shipments" { // a document opening with front matter is titled by its file
			ship = &sc.Metrics[i]
		}
	}
	if ship == nil || len(ship.Points) != 3 || ship.Latest == nil || *ship.Latest != 280 || ship.Green == nil || *ship.Green || !ship.RedTwice {
		t.Fatalf("shipments: %s", out)
	}
	if code, csv := r.do(t, "GET", "/v1/spaces/ops/scorecard?format=csv", ""); code != 200 || !strings.Contains(csv, "ops,shipments,sam@acme.example,count,up,500,") {
		t.Fatalf("csv: %d %s", code, csv)
	}
	// SB-6604: the goal's key result is the metric's value, and it is at risk.
	code, out = r.do(t, "GET", "/v1/spaces/ops/goals", "")
	if code != 200 || !strings.Contains(out, `"key_results":[{"metric":"Shipments"`) || !strings.Contains(out, `"latest":280`) || !strings.Contains(out, `"at_risk":true`) {
		t.Fatalf("goal's key results: %d %s", code, out)
	}
	goalTold := 0
	for _, a := range told {
		if a.Kind == "goal" && len(a.To) == 1 && a.To[0] == ids["sam"] {
			goalTold++
		}
	}
	if goalTold != 1 {
		t.Fatalf("the goal's owner is told once: %+v", told)
	}
	// SB-6605: kim raises an issue; kim can't see the steward's list.
	if code, out := r.do(t, "POST", "/v1/spaces/ops/issues", `{"text":"The dock scanner jams every morning"}`); code != 200 {
		t.Fatalf("raise: %d %s", code, out)
	}
	if code, _ := r.do(t, "GET", "/v1/spaces/ops/issues", ""); code != http.StatusForbidden {
		t.Fatalf("a member saw the issues list: %d", code)
	}
	as("sam")
	code, out = r.do(t, "GET", "/v1/spaces/ops/scorecard", "")
	if code != 200 || !strings.Contains(out, `"title":"broken","reasons":["target must be a number"]`) || !strings.Contains(out, `"title":"costs"`) {
		t.Fatalf("sam's scorecard: %d %s", code, out)
	}
	code, out = r.do(t, "GET", "/v1/spaces/ops/issues", "")
	var is ask.IssuesResponse
	if err := json.Unmarshal([]byte(out), &is); err != nil || code != 200 || len(is.Open) != 3 {
		t.Fatalf("issues: %d %s", code, out)
	}
	scanner := ""
	for _, i := range is.Open {
		if i.Raised {
			scanner = i.ID
		}
	}
	if scanner == "" || !strings.Contains(out, "Off target two periods running: shipments") || !strings.Contains(out, "Goal at risk: ship") {
		t.Fatalf("proposed issues: %s", out)
	}
	if _, err := r.cell.RunBusiness(ctx, now); err != nil { // again: no second proposal
		t.Fatal(err)
	}
	if _, out := r.do(t, "GET", "/v1/spaces/ops/issues", ""); strings.Count(out, "Off target two periods running") != 1 {
		t.Fatalf("proposed twice: %s", out)
	}
	if code, out := r.do(t, "PUT", "/v1/spaces/ops/issues/"+scanner, `{"rank":1}`); code != 200 || !strings.Contains(out, `"rank":1`) {
		t.Fatalf("rank: %d %s", code, out)
	}
	// SB-6606: the agenda waits for sam, drafted by code, every section cited or counted.
	code, out = r.do(t, "GET", "/v1/spaces/ops/questions", "")
	var q struct{ Items []ask.StewardItem }
	if err := json.Unmarshal([]byte(out), &q); err != nil || code != 200 {
		t.Fatalf("queue: %d %s", code, out)
	}
	agenda := ""
	for _, it := range q.Items {
		if it.Thread != nil && it.Thread.Kind == ask.DraftMeeting {
			agenda = it.Thread.Text
		}
	}
	for _, want := range []string{"## Metrics off target", "- shipments: 280 count against a target of 500 [shipments]", "## Goals at risk", "## Headlines",
		"- dock [dock]", "## Issues", ". Off target two periods running: shipments"} {
		if !strings.Contains(agenda, want) {
			t.Fatalf("agenda lacks %q: %s", want, agenda)
		}
	}
	// SB-6607: the meeting's transcript proposes the scanner issue solved; sam confirms.
	if err := os.WriteFile(filepath.Join(share, "Ops/standup-transcript.md"), []byte("Sam: the dock scanner jams every morning.\nKim: we fixed the dock scanner, it no longer jams in the morning.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sync()
	if _, err := r.cell.RunBusiness(ctx, meet.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	_, out = r.do(t, "GET", "/v1/spaces/ops/issues", "")
	if !strings.Contains(out, `"proposed":{"decision":"docs:Ops/standup-transcript.md"`) {
		t.Fatalf("the transcript proposed nothing: %s", out)
	}
	if code, out := r.do(t, "PUT", "/v1/spaces/ops/issues/"+scanner, `{"solved":true,"decision":"docs:Ops/decisions/dock.md"}`); code != 200 || !strings.Contains(out, `"solved":{"by":"`) {
		t.Fatalf("solve: %d %s", code, out)
	}
	if code, out := r.do(t, "PUT", "/v1/spaces/ops/issues/"+scanner, `{"solved":true,"decision":"docs:Ops/nowhere.md"}`); code != http.StatusBadRequest {
		t.Fatalf("a decision nobody can open: %d %s", code, out)
	}
}
