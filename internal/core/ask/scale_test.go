package ask

import (
	"fmt"
	"os"
	"testing"
	"time"

	"example.com/second-brain/internal/core/ports"
)

// Fast at a company's size (SB-9006): the business tick's code-only parts at the scale
// fixture's size, 50 spaces' worth: 600 roles, 90 days of work, 20,000 cleared passages and
// 5,000 bills. Each has a budget; TestBudgetsAtScale (make bench, its own CI job) fails when
// one is passed, and the benchmarks show where the time goes.

const (
	scaleRoles    = 600
	scaleCases    = 90 * 400 // 90 days of 400 items a day across the company
	scaleChunks   = 20000
	scaleBills    = 5000
	scaleVendors  = 400
	scaleBudgetMS = 2000 // each part, on one CI core
)

func scaleInput() ([]DrillRole, []DrillCase, time.Time) {
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	roles := make([]DrillRole, scaleRoles)
	for i := range roles {
		roles[i] = DrillRole{Name: fmt.Sprintf("role-%d", i), Holders: 1 + i%3, PerDay: 3, Agent: i%2 == 0, AgentPerDay: 8}
	}
	cases := make([]DrillCase, scaleCases)
	for i := range cases {
		cases[i] = DrillCase{Role: roles[i%scaleRoles].Name, At: now.AddDate(0, 0, -90).Add(time.Duration(i) * 90 * 24 * time.Hour / scaleCases), From: FromRequest}
	}
	return roles, cases, now
}

func scaleChunksOf() []ports.Chunk {
	out := make([]ports.Chunk, scaleChunks)
	for i := range out {
		out[i] = ports.Chunk{Kind: "docs", SourceID: fmt.Sprintf("/notes/help/n%d.md", i/4), Cite: fmt.Sprintf("docs:/notes/help/n%d.md@%d#%d", i/4, 1, i),
			Title: fmt.Sprintf("How to export report %d", i), Text: fmt.Sprintf("To export report %d to CSV, open Reports, choose %d and press Export.", i, i)}
	}
	return out
}

func scaleBillsOf() ([]LedgerTxn, map[string]VendorMeta) {
	bills := make([]LedgerTxn, scaleBills)
	for i := range bills {
		bills[i] = LedgerTxn{Cite: fmt.Sprintf("accounting:bills/%d@1", i), Party: fmt.Sprintf("Vendor %d", i%scaleVendors), Amount: float64(100 + i%37),
			Open: float64(100 + i%37), Dated: time.Date(2026, 11, 1+i%28, 0, 0, 0, 0, time.UTC).Format(time.DateOnly), Due: "2026-12-20"}
	}
	reg := map[string]VendorMeta{}
	for i := 0; i < scaleVendors; i += 2 {
		reg[fmt.Sprintf("vendor %d", i)] = VendorMeta{AnnualCost: 12000, HasCost: true}
	}
	return bills, reg
}

// TestBudgetsAtScale runs each part once at the fixture's size against its budget. It is
// skipped in make check's quick run unless SB_BENCH is set (make bench sets it).
func TestBudgetsAtScale(t *testing.T) {
	if os.Getenv("SB_BENCH") == "" {
		t.Skip("make bench runs the budgets (SB_BENCH=1)")
	}
	roles, cases, now := scaleInput()
	chunks := scaleChunksOf()
	bills, reg := scaleBillsOf()
	for name, part := range map[string]func(){
		"demand ahead":    func() { ForecastDemand(roles, cases, now) },
		"help ranking":    func() { rankHelp(chunks, []string{"how do I export report 977 to CSV"}, "", HelpPassages) },
		"bills checked":   func() { CheckBills(bills, reg, nil) },
		"cash ahead":      func() { ForecastCash(Ledger{Cash: 1e6, Bills: bills}, reg, []float64{120, 80}, now, 0) },
		"change detected": func() { DetectChanges(peopleAt(3000, ""), peopleAt(3000, "x"), now) },
	} {
		start := time.Now() // wall clock ok: a budget is wall time
		part()
		if ms := time.Since(start).Milliseconds(); ms > scaleBudgetMS {
			t.Errorf("%s took %d ms at the fixture's size; its budget is %d ms", name, ms, scaleBudgetMS)
		}
	}
}

func peopleAt(n int, suffix string) map[string]PersonFacts {
	out := map[string]PersonFacts{}
	for i := 0; i < n; i++ {
		e := fmt.Sprintf("p%d@acme.example", i)
		out[e] = PersonFacts{Email: e, Title: "Clerk" + suffix, Department: "Finance", Start: "2020-01-01"}
	}
	return out
}

func BenchmarkForecastDemandAtScale(b *testing.B) {
	roles, cases, now := scaleInput()
	for i := 0; i < b.N; i++ {
		ForecastDemand(roles, cases, now)
	}
}

func BenchmarkRankHelpAtScale(b *testing.B) {
	chunks := scaleChunksOf()
	for i := 0; i < b.N; i++ {
		rankHelp(chunks, []string{"how do I export report 977 to CSV"}, "", HelpPassages)
	}
}

func BenchmarkCheckBillsAtScale(b *testing.B) {
	bills, reg := scaleBillsOf()
	for i := 0; i < b.N; i++ {
		CheckBills(bills, reg, nil)
	}
}
