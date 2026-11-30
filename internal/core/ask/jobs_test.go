package ask

import (
	"strings"
	"testing"
	"time"
)

// SB-7501 to SB-7507: the job catalogue, job descriptions, the levels, hiring and workload.

func TestJobCatalogIsThreeForEveryTemplate(t *testing.T) {
	per := map[string]int{}
	for _, j := range JobCatalog {
		per[j.Template]++
		if !IsJob(j.Name) || !IsStaff(j.Name) || IsHead(j.Name) || j.Does == "" || j.Person == "" {
			t.Fatalf("job %+v", j)
		}
	}
	for _, tmpl := range HeadTemplates {
		if per[tmpl] != 3 {
			t.Fatalf("%s has %d jobs", tmpl, per[tmpl])
		}
	}
	if len(JobNames()) != 37 || !IsJob(AgentJob) || IsJob("head-finance") || IsJob("job-nowhere") {
		t.Fatalf("job names: %v", JobNames())
	}
}

func TestResponsibilitiesReadTheirMarks(t *testing.T) {
	text := "---\ntype: role\n---\n# Clerk\n\n- Match invoices [procedure: AP-Match] [triggers: request:invoices, mail, bogus]\n- Pay suppliers [person]\n- Keep [odd] tidy\n"
	rs := Responsibilities(text)
	if len(rs) != 3 || rs[0].Text != "Match invoices" || rs[0].Procedure != "ap-match" || strings.Join(rs[0].Triggers, ",") != "request:invoices,mail" {
		t.Fatalf("%+v", rs)
	}
	if !rs[1].Person || rs[2].Text != "Keep [odd] tidy" {
		t.Fatalf("%+v", rs)
	}
	if !rs[0].Takes("request", "Invoices") || rs[0].Takes("request", "suppliers") || !rs[0].Takes("mail", "") {
		t.Fatal("takes")
	}
	b := JobBrief("ap-clerk", rs)
	if !strings.Contains(b, "- Pay suppliers (always a person: draft only)") || strings.Contains(b, "[procedure") {
		t.Fatal(b)
	}
	var many []Responsibility
	for i := 0; i < 200; i++ {
		many = append(many, Responsibility{Text: strings.Repeat("x", 40)})
	}
	if len(JobBrief("r", many)) > MaxJobBrief+60 {
		t.Fatal("the brief isn't bounded")
	}
}

func TestLevelsGoThreeDeepAndJobsNeverPassOn(t *testing.T) {
	cases := []struct {
		from, to string
		ok       bool
	}{
		{AgentChief, "head-finance", true},
		{"head-finance", "job-accounts-payable", true},
		{"head-finance", AgentJob, true},
		{AgentChief, "job-accounts-payable", false},
		{"job-accounts-payable", "job-close-accountant", false},
		{"job-accounts-payable", "head-finance", false},
		{"head-finance", "head-legal", false},
		{"ask", "head-finance", false},
	}
	for _, c := range cases {
		if MayRoute(c.from, c.to) != c.ok {
			t.Fatalf("%s to %s: want %v", c.from, c.to, c.ok)
		}
	}
	if MayHandFrom("job-accounts-payable", []string{"fin"}, "legal") || !MayHandFrom("head-finance", []string{"fin"}, "legal") {
		t.Fatal("hand from")
	}
}

func TestHireChecksAndProbation(t *testing.T) {
	now := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	h := Hire{State: HireHired, Probation: now.AddDate(0, 0, ProbationDays).Format("2006-01-02"), Checks: []HireCheck{{Name: CheckRehearsal, OK: true}, {Name: CheckOwner, OK: true}}}
	if !h.Passed() || !h.OnProbation(now) || h.OnProbation(now.AddDate(0, 0, ProbationDays+1)) {
		t.Fatalf("%+v", h)
	}
	h.Checks[1].OK = false
	if h.Passed() || (Hire{}).Passed() {
		t.Fatal("a failing or empty checklist passed")
	}
	if (Hire{State: HireProposed, Probation: "2099-01-01"}).OnProbation(now) {
		t.Fatal("a proposed hire is on probation")
	}
}

func TestWorkloadCountsQueuesAndHands(t *testing.T) {
	now := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	x := Stewards{MaxWorking: func(string) int { return 2 }}
	items := []WorkItem{
		{ID: "a", Space: "fin", Head: "job-accounts-payable", State: WorkQueued, At: now.AddDate(0, 0, -3)},
		{ID: "b", Space: "fin", Head: "job-accounts-payable", State: WorkQueued, At: now},
		{ID: "c", Space: "fin", Head: "job-accounts-payable", State: WorkWaiting, At: now},
		{ID: "d", Space: "fin", Head: "job-accounts-payable", State: WorkWaiting, Result: &WorkResult{Text: "done"}, At: now},
		{ID: "e", Space: "fin", Head: "head-finance", State: WorkWaiting, Routed: "c", At: now},
		{ID: "f", Space: "fin", Head: "head-finance", State: WorkDone, At: now},
	}
	ls := x.Workload(items, now, nil)
	if len(ls) != 2 {
		t.Fatalf("%+v", ls)
	}
	ap := ls[1]
	if ap.Agent != "job-accounts-payable" || ap.Max != 2 || ap.Queued != 2 || ap.InHand != 1 || ap.Waiting != 1 || ap.OldestDays < 1 {
		t.Fatalf("%+v", ap)
	}
	if ls[0].InHand != 0 || ls[0].Waiting != 1 {
		t.Fatalf("the routed head item: %+v", ls[0])
	}
	if !x.overdueQueue(items[0], now) || x.overdueQueue(items[1], now) || x.overdueQueue(items[2], now) {
		t.Fatal("overdue")
	}
	if (Stewards{}).maxWorking("fin") != DefaultMaxWorking {
		t.Fatal("default")
	}
}
