package ask

import (
	"strings"
	"testing"
	"time"
)

func TestParseControlAndPeriods(t *testing.T) {
	m, problems, ok := ParseControl("---\ntype: control\nowner: controller\nevery: quarter\nframeworks: SOC 2 CC6.1, ISO 27001 A.5\nevidence: procedure:Ops/close.md, policy:docs:Ops/sec.md>=90, access_review, review:docs:Ops/handbook.md\n---\n# x\n")
	if !ok || len(problems) != 0 || m.Owner != "role:controller" || len(m.Frameworks) != 2 || len(m.Evidence) != 4 {
		t.Fatalf("%+v %v", m, problems)
	}
	if m.Evidence[0].Doc != "docs:Ops/close.md" || m.Evidence[1].Level != 90 || m.Evidence[2].Kind != EvidenceAccessReview {
		t.Fatalf("%+v", m.Evidence)
	}
	_, problems, _ = ParseControl("---\ntype: control\nevery: fortnight\nevidence: vibes\n---\n")
	if len(problems) != 4 { // owner, every, the bad evidence, no evidence
		t.Fatalf("%v", problems)
	}
	at := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	for every, want := range map[string]string{"month": "2026-11", "quarter": "2026-Q4", "year": "2026"} {
		if p, from, to := ControlPeriod(every, at); p != want || !from.Before(at) || !to.After(at) {
			t.Fatalf("%s: %s %v %v", every, p, from, to)
		}
	}
}

func TestRecordConditions(t *testing.T) {
	cs, err := ParseWhere("renewal<2027-03-01, annual_cost>10000,owner=Sam@acme.example,name contains zoo")
	if err != nil || len(cs) != 4 {
		t.Fatal(cs, err)
	}
	for _, c := range []struct {
		c  Condition
		v  string
		ok bool
	}{
		{cs[0], "2027-02-01", true}, {cs[0], "2027-06-01", false},
		{cs[1], "12,000", true}, {cs[1], "5000", false},
		{cs[2], "sam@acme.example", true},
		{cs[3], "Zoom", true},
		{Condition{Field: "x", Op: "<", Value: "b"}, "a", false}, // no order on words
		{cs[1], "", false},
	} {
		if got := c.c.holds(c.v); got != c.ok {
			t.Errorf("%+v on %q: %v", c.c, c.v, got)
		}
	}
	if _, err := ParseWhere("nonsense"); err == nil {
		t.Fatal("parsed")
	}
	f := RecordFilter{Type: "vendor", Where: cs[:2]}
	if f.check() != "" || !strings.HasPrefix(f.String(), "vendors where renewal < 2027-03-01 and annual_cost > 10000") {
		t.Fatal(f.check(), f.String())
	}
	if (RecordFilter{Type: "spaceship"}).check() == "" {
		t.Fatal("a type that isn't one")
	}
}
