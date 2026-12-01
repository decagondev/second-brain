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

// SB-6801 to SB-6806 through a running cell. A contract's dates are read for its owner and
// remind no one until confirmed; obligations and confirmed dates make the calendar, with
// reminders and an overdue one told up the tree; the vendor register flags personal data
// with no contract; the risk register sorts by score and tells an owner of a review past
// due; the company's business review is drafted on the first working day of the month,
// and the update to everyone leaves out the line not everyone can open.
func TestDatesRisksAndReportsThroughARunningCell(t *testing.T) {
	now := firstWorkingDay() // the business tick runs then; the calendar reads the real day
	day := func(n int) string { return now.AddDate(0, 0, n).Format(time.DateOnly) }
	share := t.TempDir()
	files := map[string]string{
		"Ops/contracts/carrier.md":  "# Carrier agreement\n\nThis agreement is effective from 1 January 2026. It renews automatically on " + day(40) + " unless either party gives 30 days' written notice.",
		"Ops/obligations/vat.md":    "---\ntype: obligation\ndue: " + day(7) + "\nrecurs: quarterly\nowner: sam@acme.example\n---\n# VAT return\n",
		"Ops/obligations/permit.md": "---\ntype: obligation\ndue: " + day(-10) + "\nowner: sam@acme.example\n---\n# Dock permit\n",
		"Ops/vendors/chatly.md":     "---\ntype: vendor\nowner: sam@acme.example\nannual_cost: 1,200\ndata: personal\n---\n# Chatly\n",
		"Ops/vendors/haulage.md":    "---\ntype: vendor\nowner: sam@acme.example\ncontract: Ops/contracts/carrier.md\n---\n# Haulage co\n",
		"Ops/risks/fire.md":         "---\ntype: risk\nlikelihood: 2\nimpact: 5\nowner: sam@acme.example\nreview_by: " + day(-3) + "\n---\n# Warehouse fire\n",
		"Ops/risks/flood.md":        "---\ntype: risk\nlikelihood: 4\nimpact: 4\nowner: sam@acme.example\n---\n# Flooded yard\n",
		"Ops/secret/strike.md":      "---\ntype: risk\nlikelihood: 5\nimpact: 5\nowner: kim@acme.example\n---\n# Drivers' strike\n",
	}
	for path, text := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		acl := "read domain:acme.example\nowner kim@acme.example\n"
		if strings.Contains(path, "secret") {
			acl = "read kim@acme.example\nowner kim@acme.example\n"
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
  hq:
    template: executive
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    business_review: true
    scope: { docs: ["/notes/hq/**"] }
  ops:
    parent: hq
    members: [group:all]
    stewards: [group:leads]
    agents: []
    contracts: ["docs:/Ops/contracts/"]
    scope: { docs: ["/Ops/**"] }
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
	for name, members := range map[string][]string{"all": {"sam", "kim"}, "leads": {"kim"}} {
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
	has := func(kind, who, text string) bool {
		for _, a := range told {
			if a.Kind == kind && len(a.To) > 0 && a.To[0] == ids[who] && strings.Contains(a.Text, text) {
				return true
			}
		}
		return false
	}
	for _, c := range []struct{ kind, who, text string }{
		{"due", "kim", "dates of one of your contracts"},
		{"due", "sam", "vat in ops is due in 7 days, on " + day(7)},
		{"due", "kim", "permit in ops was due " + day(-10)}, // overdue: the parent's stewards
		{"business", "sam", "Your vendor chatly in ops holds personal data with no contract named"},
		{"business", "sam", "Your risk fire in ops was due for review"},
	} {
		if !has(c.kind, c.who, c.text) {
			t.Errorf("%s not told %q: %+v", c.who, c.text, told)
		}
	}
	// SB-6801: kim (the contract's owner) confirms its dates; until then the calendar has none.
	as("sam")
	code, out := r.do(t, "GET", "/v1/spaces/ops/calendar", "")
	if code != 200 || strings.Contains(out, "carrier") || !strings.Contains(out, `"title":"vat"`) || !strings.Contains(out, `"overdue":true`) {
		t.Fatalf("calendar before confirming: %d %s", code, out)
	}
	as("kim")
	code, out = r.do(t, "GET", "/v1/spaces/me/questions", "")
	var q struct{ Items []ask.StewardItem }
	if err := json.Unmarshal([]byte(out), &q); err != nil || code != 200 {
		t.Fatalf("kim's queue: %d %s", code, out)
	}
	dates := ""
	for _, it := range q.Items {
		if it.Dates != nil {
			dates = it.ID
			if !it.Dates.AutoRenew || it.Dates.ReadBy != "code" || len(it.Dates.Fields) != 3 || it.Dates.Fields[2].Name != ask.DateNoticeBy || it.Dates.Fields[2].Date != day(10) {
				t.Fatalf("dates read: %+v", it.Dates)
			}
		}
	}
	if code, out := r.do(t, "POST", "/v1/me/dates/"+dates+"/confirm", `{"dates":{"start":""}}`); code != 200 || !strings.Contains(out, `"confirmed":"`) {
		t.Fatalf("confirm: %d %s", code, out)
	}
	as("sam")
	code, out = r.do(t, "GET", "/v1/spaces/ops/calendar", "")
	if code != 200 || !strings.Contains(out, `{"date":"`+day(10)+`","kind":"notice_by","title":"carrier"`) || !strings.Contains(out, `"kind":"renewal"`) || strings.Contains(out, `"kind":"start"`) {
		t.Fatalf("calendar: %d %s", code, out)
	}
	if code, ics := r.do(t, "GET", "/v1/spaces/ops/calendar?format=ics", ""); code != 200 || !strings.Contains(ics, "DTSTART;VALUE=DATE:"+strings.ReplaceAll(day(10), "-", "")) {
		t.Fatalf("ics: %d %s", code, ics)
	}
	// SB-6802: the VAT return is done; the next is a quarter on.
	if code, out := r.do(t, "POST", "/v1/spaces/ops/calendar/done", `{"doc":"docs:Ops/obligations/vat.md"}`); code != 200 || !strings.Contains(out, `"done":"`+day(7)+`"`) {
		t.Fatalf("done: %d %s", code, out)
	}
	if _, out := r.do(t, "GET", "/v1/spaces/ops/calendar", ""); strings.Contains(out, `"date":"`+day(7)+`"`) {
		t.Fatalf("the VAT return done is still due: %s", out)
	}
	// SB-6803: the register, with the carrier's dates and the flag.
	code, out = r.do(t, "GET", "/v1/spaces/ops/vendors", "")
	if code != 200 || !strings.Contains(out, `"flag":"holds personal data with no contract named"`) || !strings.Contains(out, `"annual_cost":1200`) || !strings.Contains(out, `"date":"`+day(40)+`"`) {
		t.Fatalf("vendors: %d %s", code, out)
	}
	// SB-6804: highest score first; the strike sam can't open is counted.
	code, out = r.do(t, "GET", "/v1/spaces/ops/risks", "")
	var rs ask.RisksResponse
	if err := json.Unmarshal([]byte(out), &rs); err != nil || code != 200 || len(rs.Risks) != 2 || rs.Risks[0].Title != "flood" || rs.Risks[1].ReviewBy != day(-3) || rs.Hidden != 1 {
		t.Fatalf("risks: %d %s", code, out)
	}
	// SB-6805: the business review waits for kim; it names the strike she can open.
	as("kim")
	if code, out := r.do(t, "GET", "/v1/spaces/hq/risks", ""); code != 200 || !strings.Contains(out, `"title":"strike"`) {
		t.Fatalf("hq's risks: %d %s", code, out)
	}
	code, out = r.do(t, "GET", "/v1/spaces/hq/questions", "")
	if err := json.Unmarshal([]byte(out), &q); err != nil || code != 200 {
		t.Fatalf("company queue: %d %s", code, out)
	}
	review := ""
	for _, it := range q.Items {
		if it.Thread != nil && it.Thread.Kind == ask.DraftBusinessReview {
			review = it.ID
			if !strings.Contains(it.Thread.Text, "## Top risks\n- strike: score 25 of 25 [strike]") || !strings.Contains(it.Thread.Text, "## Dates in the next 90 days") {
				t.Fatalf("review: %s", it.Thread.Text)
			}
		}
	}
	if review == "" {
		t.Fatalf("no review: %s", out)
	}
	if code, _ := r.do(t, "POST", "/v1/spaces/hq/questions/"+review+"/update", ""); code != http.StatusBadRequest {
		t.Fatalf("an update from a review not yet published: %d", code)
	}
	base := "/v1/spaces/hq/questions/" + review
	if code, out := r.do(t, "POST", base+"/reply", `{"text":"The month in ops.","cites":[]}`); code != 200 {
		t.Fatalf("reply: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", base+"/note", `{"title":"Business review, November","confirm":0}`); code != 200 || !strings.Contains(out, `"state":"Ran"`) {
		t.Fatalf("publish: %d %s", code, out)
	}
	// SB-6806: the update for everyone leaves out the strike, which sam can't open.
	code, out = r.do(t, "POST", base+"/update", "")
	if code != 200 || strings.Contains(out, "strike") || !strings.Contains(out, "flood") || !strings.Contains(out, `"left_out":1`) {
		t.Fatalf("update: %d %s", code, out)
	}
}

// firstWorkingDay is 09:00 UTC on the first working day of this month: the calendar reads
// the real day, so an obligation due ten days before it must be overdue today, which the
// first working day of next month only gave in a month's last ten days.
func firstWorkingDay() time.Time {
	n := time.Now().UTC()
	d := time.Date(n.Year(), n.Month(), 1, 9, 0, 0, 0, time.UTC)
	for d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		d = d.AddDate(0, 0, 1)
	}
	return d
}
