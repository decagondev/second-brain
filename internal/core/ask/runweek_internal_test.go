package ask

import (
	"strings"
	"testing"
	"time"

	"example.com/second-brain/internal/core/ports"
)

// SB-6601: a metric's front matter, and what is wrong with it.
func TestParseMetric(t *testing.T) {
	m, problems, ok := ParseMetric("---\ntype: metric\nowner: Sam@acme.example\ntarget: 1,200\nsource: sheet\nsheet: Ops/kpis.csv\ncolumn: Shipments\n---\n# Shipments")
	if !ok || len(problems) != 0 || m.Owner != "sam@acme.example" || m.Target != 1200 || m.Unit != "count" || m.Direction != "up" || m.Cadence != "weekly" || m.Params["op"] != OpSum {
		t.Fatalf("parsed: %+v %v %v", m, problems, ok)
	}
	if _, _, ok := ParseMetric("---\ntype: goal\n---\n"); ok {
		t.Fatal("a goal is a metric")
	}
	for text, want := range map[string]string{
		"---\ntype: metric\ntarget: 1\nsource: brain\nmeasure: questions_open\n---\n":                                 "owner is missing",
		"---\ntype: metric\nowner: a@x\nsource: brain\nmeasure: questions_open\n---\n":                                "target must be a number",
		"---\ntype: metric\nowner: a@x\ntarget: 1\nunit: miles\nsource: brain\nmeasure: questions_open\n---\n":        "unit must be one of",
		"---\ntype: metric\nowner: a@x\ntarget: 1\ndirection: sideways\nsource: brain\nmeasure: x\n---\n":             "direction must be up or down",
		"---\ntype: metric\nowner: a@x\ntarget: 1\ncadence: daily\nsource: brain\nmeasure: x\n---\n":                  "cadence must be weekly or monthly",
		"---\ntype: metric\nowner: a@x\ntarget: 1\nsource: brain\nmeasure: vibes\n---\n":                              "measure must be one of",
		"---\ntype: metric\nowner: a@x\ntarget: 1\n---\n":                                                             "source is missing",
		"---\ntype: metric\nowner: a@x\ntarget: 1\nsource: crystal\n---\n":                                            "source must be one of",
		"---\ntype: metric\nowner: a@x\ntarget: 1\nsource: sheet\nsheet: a.csv\n---\n":                                "column is missing",
		"---\ntype: metric\nowner: a@x\ntarget: 1\nsource: sheet\nsheet: a.csv\ncolumn: c\nop: median\n---\n":         "op must be one of",
		"---\ntype: metric\nowner: a@x\ntarget: 1\nsource: quickbooks\n---\n":                                         "line is missing",
		"---\ntype: metric\nowner: a@x\ntarget: 1\nsource: hubspot\nop: average\nobject: deals\nfield: Amount\n---\n": "op must be count or sum",
		"---\ntype: metric\nowner: a@x\ntarget: 1\nsource: tickets\nconnector: t\nstatus: maybe\n---\n":               "status must be open or closed",
	} {
		_, problems, _ := ParseMetric(text)
		if !strings.Contains(strings.Join(problems, "; "), want) {
			t.Errorf("%q: %v, want %q", text, problems, want)
		}
	}
	if m, _, _ := ParseMetric("---\ntype: metric\nowner: a@x\ntarget: 1\nsource: quickbooks\nline: Total Income\n---\n"); m.Cadence != "monthly" || m.Params["connector"] != "accounting" {
		t.Fatalf("quickbooks defaults: %+v", m)
	}
}

// SB-6602: values from a sheet's rows, by period, and the last value.
func TestSheetValuesAndPeriods(t *testing.T) {
	sh := sheet{Name: "kpis", Rows: [][]string{{"Week", "Shipments"}, {"2026-11-16", "10"}, {"2026-11-23", "x"}, {"2026-11-24", "20"}}}
	if v, ok := sheetValue(sh, tablePlan{Op: "last", Column: "Shipments"}); !ok || v != 20 {
		t.Fatalf("last: %v %v", v, ok)
	}
	if _, ok := sheetValue(sh, tablePlan{Op: "last", Column: "Nope"}); ok {
		t.Fatal("a missing column has a value")
	}
	if v, ok := sheetValue(sh, tablePlan{Op: OpSum, Column: "Shipments"}); !ok || v != 30 {
		t.Fatalf("sum: %v", v)
	}
	if _, ok := dateOf("soon"); ok {
		t.Fatal("a word is a date")
	}
	now := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	if got := PeriodOf(now, "weekly"); got != "2026-W49" {
		t.Fatalf("week: %s", got)
	}
	ps := lastPeriods(now, "monthly")
	if len(ps) != MetricPeriods || ps[len(ps)-1] != "2026-11" || ps[0] != "2025-11" {
		t.Fatalf("months: %v", ps)
	}
	if v, ok := lineValue("Total Income: 1,250.50\nOther: x", "total income"); !ok || v != 1250.5 {
		t.Fatalf("line: %v %v", v, ok)
	}
	if _, ok := lineValue("Other: x", "Other"); ok {
		t.Fatal("a word is a number")
	}
}

// SB-6604: key results read, matched to metrics and summed up for a check-in.
func TestKeyResults(t *testing.T) {
	krs := keyResultsOf("Shipments=500, Open bugs = 3, nonsense, Bad=x, a=1, b=2, c=3, d=4")
	if len(krs) != MaxKeyResults || krs[1].Metric != "Open bugs" || krs[1].Target != 3 {
		t.Fatalf("read: %+v", krs)
	}
	v, w := 280.0, 2.0
	rows := []MetricRow{{Title: "shipments", Cite: "docs:s@1", Direction: "up", Latest: &v, RedTwice: true, key: "docs:Ops/shipments.md"},
		{Title: "bugs", Cite: "docs:b@1", Direction: "down", Latest: &w, key: "docs:Ops/open bugs"}}
	got := fillKeyResults(krs[:2], rows)
	if got[0].Hidden || got[0].Met || !got[0].RedTwice || got[1].Hidden || !got[1].Met {
		t.Fatalf("filled: %+v", got)
	}
	if !atRisk(got) {
		t.Fatal("a key result red twice isn't at risk")
	}
	if line := keyResultLine(got); !strings.Contains(line, "Shipments is 280 against a quarter target of 500") {
		t.Fatalf("line: %s", line)
	}
	if keyResultLine([]KeyResult{{Metric: "x", Hidden: true}}) != "" {
		t.Fatal("a hidden key result is quoted")
	}
}

// SB-6603: the scorecard's CSV, and a formula never reaches a spreadsheet.
func TestScorecardCSV(t *testing.T) {
	sc := ScorecardResponse{Metrics: []MetricRow{{Space: "ops", Title: "=HYPERLINK(1)", Owner: "a@x", Unit: "count", Direction: "up", Target: 5,
		Points: []MetricPoint{{Period: "2026-W48", Value: 6}}}}}
	got := string(sc.CSV())
	if !strings.Contains(got, `ops,"HYPERLINK(1)",a@x,count,up,5,2026-W48,6,true`) {
		t.Fatalf("csv: %s", got)
	}
}

// SB-6601: a metric's passage holds the computed value and its period.
func TestMetricPassage(t *testing.T) {
	v := 280.0
	p := metricPassage(MetricRow{Title: "Shipments", Unit: "count", Target: 500, Latest: &v, Points: []MetricPoint{{Period: "2026-W49", Value: 280}}}, ports.Chunk{ID: "c1", Cite: "docs:s@1"})
	if p.ID != "metric_c1" || p.Cite != "docs:s@1" || !strings.Contains(p.Text, "280 count for 2026-W49") || !strings.Contains(p.Text, "computed by code") {
		t.Fatalf("passage: %+v", p)
	}
	if q := metricPassage(MetricRow{Title: "x"}, ports.Chunk{}); !strings.Contains(q.Text, "no value yet") {
		t.Fatalf("no value: %s", q.Text)
	}
}

// SB-6607: a transcript proposes an issue solved only when a sentence says so.
func TestSolvedIn(t *testing.T) {
	issue := "The dock scanner jams every morning"
	if !SolvedIn(issue, "Kim: we fixed the dock scanner, it no longer jams in the morning.") {
		t.Fatal("a fixed issue isn't proposed")
	}
	if SolvedIn(issue, "Sam: the dock scanner jams every morning.") {
		t.Fatal("restating an issue proposes it solved")
	}
	if SolvedIn("Fix it", "We fixed it.") {
		t.Fatal("an issue of one word is matched")
	}
}

// SB-6606: an agenda's sections in order, each bounded, what isn't open counted.
func TestAgendaBuilder(t *testing.T) {
	var b agendaBuilder
	for i := 0; i < MaxAgendaLines+2; i++ {
		b.line(AgendaIssues, "1.   an   issue", "")
	}
	b.line(AgendaOffTarget, "- costs", "costs")
	b.counted(AgendaOffTarget, 2, "metric")
	b.counted(AgendaHeadlines, 0, "headline")
	b.source("docs:a")
	b.source("docs:a")
	got := b.text()
	if !strings.HasPrefix(got, "## Metrics off target\n- costs [costs]\n- and 2 metrics you can't open") || !strings.Contains(got, "- and 2 more") || strings.Contains(got, AgendaHeadlines) || len(b.sources) != 1 {
		t.Fatalf("agenda: %q", got)
	}
	if strings.Count(got, "1. an issue") != MaxAgendaLines {
		t.Fatalf("lines: %q", got)
	}
}

// Business records: their type, lists and bodies.
func TestRecordHelpers(t *testing.T) {
	if recordType(ports.Chunk{Text: "---\ntype: Role\n---\n"}) != RecordRole || recordType(ports.Chunk{Start: 5, Text: "---\ntype: role\n---\n"}) != "" {
		t.Fatal("record type")
	}
	if got := listOf(`[a@x, "b@x" , ]`); len(got) != 2 || got[1] != "b@x" {
		t.Fatalf("list: %v", got)
	}
	if got := bodyOf("---\ntype: role\n---\nThe body"); got != "The body" {
		t.Fatalf("body: %q", got)
	}
	if got := bodyOf("No front matter"); got != "No front matter" {
		t.Fatalf("body: %q", got)
	}
	if got := uniq([]string{"a", "b", "a"}); len(got) != 2 {
		t.Fatalf("uniq: %v", got)
	}
}
