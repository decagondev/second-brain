package ask

import (
	"strings"
	"testing"
	"time"
)

func TestParseStrategy(t *testing.T) {
	text := "---\ntype: strategy\nowner: Ana@acme.example\nreview_by: 2027-01-31\n---\n# Plan\n\n## Purpose\nGet parcels where they need to be.\n\n## Values\n- Say what we do\n- Do what we say\n\n" +
		"## Long-range target\nThe fastest carrier in the region by 2029.\n\n## This year's targets\n- Revenue: grow to 12m [metric: revenue]\n- On time: 98% of parcels\n\n## This quarter’s priorities\n1. Second dock open\n"
	m, problems, ok := ParseStrategy(text)
	if !ok || len(problems) != 0 {
		t.Fatalf("%v %v", ok, problems)
	}
	if m.Owner != "ana@acme.example" || len(m.Values) != 2 || len(m.Year) != 2 || m.Year[0].Name != "Revenue" || m.Year[0].Metric != "revenue" ||
		strings.Contains(m.Year[0].Text, "[metric") || len(m.Priorities) != 1 || m.Priorities[0].Name != "Second dock open" {
		t.Fatalf("%+v", m)
	}
	_, problems, _ = ParseStrategy("---\ntype: strategy\n---\n## Purpose\nx\n")
	if len(problems) != 5 { // owner, values, long-range, year, quarter
		t.Fatalf("problems: %v", problems)
	}
	if _, _, ok := ParseStrategy("---\ntype: goal\n---\n"); ok {
		t.Fatal("a goal is no plan")
	}
	if !supportsTarget("Revenue", "revenue") || !supportsTarget("revenue: grow to 12m", "Revenue") || supportsTarget("", "Revenue") || supportsTarget("cost", "Revenue") {
		t.Fatal("supportsTarget")
	}
}

func TestFormulaAndDriverShares(t *testing.T) {
	f, names, err := ParseFormula("revenue = customers * (price - discount) / 1")
	if err != nil || strings.Join(names, ",") != "customers,price,discount" {
		t.Fatal(err, names)
	}
	if v, ok := f.eval(map[string]float64{"customers": 10, "price": 5, "discount": 1}); !ok || v != 40 {
		t.Fatal(v, ok)
	}
	for _, bad := range []string{"", "a +", "(a", "a $ b", "1 + 2"} {
		if _, _, err := ParseFormula(bad); err == nil {
			t.Fatalf("%q parsed", bad)
		}
	}
	m := MetricMeta{Params: map[string]string{"formula": "customers * price"}}
	row := MetricRow{Points: []MetricPoint{{"2026-W40", 1000}, {"2026-W41", 720}}, meta: m}
	rows := map[string]MetricRow{
		"customers": {Cite: "docs:c@1", Points: []MetricPoint{{"2026-W40", 100}, {"2026-W41", 80}}},
		"price":     {Cite: "docs:p@1", Points: []MetricPoint{{"2026-W40", 10}, {"2026-W41", 9}}},
	}
	ds, hidden := driverShares(row, rows)
	// customers alone: 80*10-1000 = -200, of -280: 0.71; price alone: 100*9-1000 = -100: 0.36.
	if hidden != 0 || len(ds) != 2 || ds[0].Name != "customers" || ds[0].Share != 0.71 || ds[1].Share != 0.36 {
		t.Fatalf("%+v %d", ds, hidden)
	}
	delete(rows, "price")
	if ds, hidden := driverShares(row, rows); ds != nil || hidden != 1 {
		t.Fatalf("a driver the reader can't see: %+v %d", ds, hidden)
	}
}

func TestPaceAndUsualRange(t *testing.T) {
	now := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC) // 2026-Q4, week 47
	var pts []MetricPoint
	for i, v := range []float64{100, 100, 100, 100, 100, 100, 100, 100, 90, 80, 70, 60} { // W36 to W47
		pts = append(pts, MetricPoint{Period: PeriodOf(now.AddDate(0, 0, -7*(11-i)), "weekly"), Value: v})
	}
	r := MetricRow{Points: pts, Cadence: "weekly", meta: MetricMeta{Direction: "up", Target: 90}}
	r.warnings(now)
	if r.Pace == nil || !r.OffPace || len(r.Usual) != 2 || !r.OutOfRange {
		t.Fatalf("%+v", r)
	}
	ws := WarningsOf(r.meta, "ops", MetricSnapshot{Points: pts}, now)
	if len(ws) != 2 || !strings.HasPrefix(ws[0].Key, "pace-2026-Q4") || !strings.HasPrefix(ws[1].Key, "range-2026-W47") || strings.Contains(ws[0].Text, "60") {
		t.Fatalf("%+v", ws)
	}
	short := MetricRow{Points: pts[len(pts)-3:], Cadence: "weekly", meta: r.meta}
	short.warnings(now)
	if short.Pace != nil || short.OutOfRange {
		t.Fatalf("three values warn: %+v", short)
	}
	if q, ok := periodQuarter("2026-W40"); !ok || q != "2026-Q4" {
		t.Fatal(q)
	}
	if q, ok := periodQuarter("2026-03"); !ok || q != "2026-Q1" {
		t.Fatal(q)
	}
}
