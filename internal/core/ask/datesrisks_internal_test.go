package ask

import (
	"strings"
	"testing"
	"time"
)

// SB-6801: a contract's dates read by code, each with its sentence, and nothing guessed.
func TestReadContractDates(t *testing.T) {
	fields, auto := ReadContractDates("This agreement is effective from 1 January 2026. It renews automatically on 2027-01-31 unless either party gives 30 days' written notice.")
	got := map[string]string{}
	for _, f := range fields {
		got[f.Name] = f.Date
		if f.Passage == "" {
			t.Errorf("%s has no passage", f.Name)
		}
	}
	if !auto || got[DateStart] != "2026-01-01" || got[DateRenewal] != "2027-01-31" || got[DateNoticeBy] != "2027-01-01" || got[DateEnd] != "" {
		t.Fatalf("read: %v %v", got, auto)
	}
	fields, auto = ReadContractDates("The term expires on March 31, 2027. Either party may end it with 90 days notice.")
	if auto || len(fields) != 2 || fields[0].Name != DateEnd || fields[0].Date != "2027-03-31" || fields[1].Date != "2026-12-31" {
		t.Fatalf("read: %+v", fields)
	}
	if fields, _ := ReadContractDates("No dates here at all."); len(fields) != 0 {
		t.Fatalf("guessed: %+v", fields)
	}
	if _, ok := parseDate("31 Smarch 2027"); ok {
		t.Fatal("a bad month is a date")
	}
}

// SB-6802: obligations, their next due date, reminders and the calendar file.
func TestObligations(t *testing.T) {
	m, ok := ParseObligation("---\ntype: obligation\ndue: 2026-12-08\nrecurs: Quarterly\nowner: Role:Payroll-Owner\n---\n")
	if !ok || m.Recurs != "quarterly" || m.Owner != "role:payroll-owner" {
		t.Fatalf("obligation: %+v %v", m, ok)
	}
	if _, ok := ParseObligation("---\ntype: obligation\ndue: soon\n---\n"); ok {
		t.Fatal("a bad due date")
	}
	d := func(s string) time.Time { t, _ := time.Parse(time.DateOnly, s); return t }
	if n, ok := m.NextDue(time.Time{}); !ok || n != d("2026-12-08") {
		t.Fatalf("first: %v", n)
	}
	if n, ok := m.NextDue(d("2026-12-08")); !ok || n != d("2027-03-08") {
		t.Fatalf("next: %v", n)
	}
	once := ObligationMeta{Due: d("2026-12-08")}
	if _, ok := once.NextDue(d("2026-12-08")); ok {
		t.Fatal("a one-off done has a next date")
	}
	if rs := remindersFor("k", "VAT", d("2026-12-08"), "a@x", "ops", d("2026-12-01")); len(rs) != 1 || !strings.Contains(rs[0].Text, "due in 7 days") {
		t.Fatalf("reminders: %+v", rs)
	}
	if rs := remindersFor("k", "VAT", d("2026-12-08"), "a@x", "ops", d("2026-11-20")); len(rs) != 0 {
		t.Fatalf("a reminder on no reminder day: %+v", rs)
	}
	ics := string(CalendarResponse{Space: "ops", Items: []CalendarItem{{Date: "2026-12-08", Kind: "notice_by", Title: "Carrier, Ltd; main"}}}.ICS())
	if !strings.Contains(ics, "DTSTART;VALUE=DATE:20261208") || !strings.Contains(ics, `SUMMARY:Carrier\, Ltd\; main (notice by)`) || !strings.HasSuffix(ics, "END:VCALENDAR\r\n") {
		t.Fatalf("ics: %q", ics)
	}
}

// SB-6803, SB-6804: vendors, their spend, and risks.
func TestRegisters(t *testing.T) {
	v, ok := ParseVendor("---\ntype: vendor\nowner: Sam@acme.example\nannual_cost: £1,200\ncontract: Ops/contracts/c.md\ndata: Personal, payroll\n---\n", "docs")
	if !ok || v.Owner != "sam@acme.example" || v.AnnualCost != 1200 || v.Contract != "docs:Ops/contracts/c.md" || !v.HoldsPersonal() {
		t.Fatalf("vendor: %+v", v)
	}
	if v, _ := ParseVendor("---\ntype: vendor\ncontract: drive:/Legal/c.pdf\n---\n", "docs"); v.Contract != "drive:Legal/c.pdf" {
		t.Fatalf("contract: %q", v.Contract)
	}
	spend := vendorSpend(map[string]string{"2026-10": "Chatly subscription: 100\nRent: 900", "2026-11": "chatly: 120\nchatly support: 30", "bad": "chatly: 5"}, "Chatly")
	if len(spend) != 2 || spend[0].Value != 100 || spend[1].Value != 150 {
		t.Fatalf("spend: %+v", spend)
	}
	r, ok := ParseRisk("---\ntype: risk\nlikelihood: 4\nimpact: 5\nreview_by: 2026-12-01\n---\n")
	if !ok || r.Score() != 20 || r.ReviewBy.IsZero() {
		t.Fatalf("risk: %+v", r)
	}
	if _, ok := ParseRisk("---\ntype: risk\nlikelihood: 6\nimpact: 1\n---\n"); ok {
		t.Fatal("a likelihood of 6")
	}
}

// SB-6805: a review's lines by section, bounded, with its label first.
func TestReviewLines(t *testing.T) {
	var b reviewBuilder
	for i := 0; i < MaxAgendaLines+2; i++ {
		b.add(ReviewRisks, "a  risk", "docs:r", "docs:r")
	}
	b.add(ReviewScorecard, "shipments: 280", "docs:m")
	if len(b.lines) != MaxAgendaLines+1 || len(b.lines[0].Sources) != 1 {
		t.Fatalf("lines: %+v", b.lines)
	}
	got := linesText(b.lines, reviewOrder, "confidential")
	if !strings.HasPrefix(got, LabelLine("confidential")+"\n\n## Scorecard\n- shipments: 280\n\n## Top risks\n- a risk") {
		t.Fatalf("text: %q", got)
	}
}
