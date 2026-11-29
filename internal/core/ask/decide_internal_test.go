package ask

import (
	"strings"
	"testing"
)

func TestParseDecisionRightsAndProposal(t *testing.T) {
	rows, ok := ParseDecisionRights("---\ntype: decision-rights\n---\n# Who decides\n\n- Discounts over 20% | decides: sales-lead | agree: role:finance-lead | consulted: ana@acme.example, ops-lead | informed: sales-team | consent: yes\n- Hiring | decides: ceo@acme.example\n")
	if !ok || len(rows) != 2 {
		t.Fatalf("%v %+v", ok, rows)
	}
	r := rows[0]
	if r.Kind != "discounts-over-20" || r.Decides != "role:sales-lead" || r.Agree[0] != "role:finance-lead" || r.Consulted[0] != "ana@acme.example" || r.Consulted[1] != "role:ops-lead" || !r.Consent {
		t.Fatalf("%+v", r)
	}
	if rows[1].Decides != "ceo@acme.example" || rows[1].Consent {
		t.Fatalf("%+v", rows[1])
	}
	p, ok := ParseProposal("---\ntype: proposal\ndecider: role:sales-lead\nconsulted: kim@acme.example, finance-lead\ndecide_by: 2026-12-04\nkind: Discounts over 20%\nmode: consent\n---\n# x\n")
	if !ok || p.Decider != "role:sales-lead" || len(p.Consulted) != 2 || p.DecideBy != "2026-12-04" || p.Kind != "discounts-over-20" || p.Mode != "consent" {
		t.Fatalf("%+v", p)
	}
	if p, _ := ParseProposal("---\ntype: proposal\ndecide_by: soon\nmode: vote\n---\n"); p.DecideBy != "" || p.Mode != "" {
		t.Fatalf("a bad date or mode is left out: %+v", p)
	}
}

func TestRevisitIfAndSummary(t *testing.T) {
	r, ok := ParseRevisitIf("churn > 3%")
	if !ok || r.Metric != "churn" || r.Op != ">" || r.Value != 3 || !r.Holds(3.5) || r.Holds(3) {
		t.Fatalf("%+v", r)
	}
	if _, ok := ParseRevisitIf("when it feels wrong"); ok {
		t.Fatal("parsed")
	}
	reason, key := revisitReason(map[string]string{"revisit_if": "churn > 3"}, map[string]float64{"churn": 5}, "2026-11-29")
	if !strings.Contains(reason, "computed by code") || key != "if-churn > 3" {
		t.Fatal(reason, key)
	}
	if reason, _ := revisitReason(map[string]string{"revisit_by": "2026-12-31"}, nil, "2026-11-29"); reason != "" {
		t.Fatal("a date to come came back")
	}
	s := summaryOf(ProposalMeta{Title: "Discount", DecideBy: "2026-12-04", Asked: []string{"a@x", "b@x", "c@x"},
		Inputs: []ProposalInput{{Email: "a@x", Comment: "Fine"}, {Email: "b@x", Objection: "No", Answer: "We will check", Withdrawn: false}}})
	for _, want := range []string{"\n- a@x: Fine", "\n- b@x objects: No (the author answered: We will check)", "\n- No input from c@x"} {
		if !strings.Contains(s, want) {
			t.Fatalf("summary lacks %q: %s", want, s)
		}
	}
}

func TestRecordHealthKeepsOnlyCounts(t *testing.T) {
	rs, err := RecordHealth(nil, "2026-Q4", "usr_b", []int{2, 0, 0, 0, 0, 0, 0, 1}, true)
	if err != nil {
		t.Fatal(err)
	}
	rs, err = RecordHealth(rs, "2026-Q4", "usr_a", []int{2, 0, 0, 0, 0, 0, 0, 0}, false)
	if err != nil || rs[0].Counts[0] != [3]int{0, 0, 2} || rs[0].Comments != 1 || strings.Join(rs[0].Answered, ",") != "usr_a,usr_b" {
		t.Fatalf("%+v %v", rs, err)
	}
	if _, err := RecordHealth(rs, "2026-Q4", "usr_a", make([]int, 8), false); err == nil {
		t.Fatal("answered twice")
	}
	if tt := TotalsOf(rs[0]); tt.Enough || tt.Counts != nil {
		t.Fatalf("two answers shown: %+v", tt)
	}
	if _, err := RecordHealth(rs, "2026-Q4", "usr_c", []int{3, 0, 0, 0, 0, 0, 0, 0}, false); err == nil {
		t.Fatal("a rating of 3")
	}
}
