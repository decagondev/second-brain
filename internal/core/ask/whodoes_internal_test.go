package ask

import (
	"strings"
	"testing"
	"time"
)

// SB-6701: a role's front matter, its name from the file when it names none.
func TestParseRole(t *testing.T) {
	r, ok := ParseRole("---\ntype: role\nholders: Sam@acme.example, ann@acme.example\nreports_to: Ops-Lead\n---\n# Payroll owner", "Ops/roles/payroll-owner.md")
	if !ok || r.Name != "payroll-owner" || r.ReportsTo != "ops-lead" || len(r.Holders) != 2 || r.Holders[0] != "sam@acme.example" {
		t.Fatalf("role: %+v %v", r, ok)
	}
	if r, ok := ParseRole("---\ntype: role\nname: finance-lead\n---\n", "x/y.md"); !ok || r.Name != "finance-lead" {
		t.Fatalf("named: %+v", r)
	}
	for _, bad := range []string{"---\ntype: role\nname: Not A Name\n---\n", "---\ntype: goal\n---\n"} {
		if _, ok := ParseRole(bad, "a.md"); ok {
			t.Errorf("%q is a role", bad)
		}
	}
	if RoleOf("role:payroll-owner") != "payroll-owner" || RoleOf("sam@acme.example") != "" || RoleOf("role:Bad Name") != "" {
		t.Fatal("RoleOf")
	}
}

// SB-6701: the chart nests each role under the one it reports to, and a loop stays flat.
func TestNestRoles(t *testing.T) {
	got := nestRoles([]RoleView{{Name: "pay", ReportsTo: "lead"}, {Name: "lead"}, {Name: "a", ReportsTo: "b"}, {Name: "b", ReportsTo: "a"}, {Name: "orphan", ReportsTo: "nobody"}})
	names := []string{}
	for _, r := range got {
		names = append(names, r.Name)
	}
	if strings.Join(names, ",") != "a,b,lead,orphan" || len(got[2].Under) != 1 || got[2].Under[0].Name != "pay" {
		t.Fatalf("chart: %+v", got)
	}
	if !hasRole(got, "", "pay") || hasRole(got, "", "nobody") {
		t.Fatal("hasRole")
	}
}

// SB-6703: a procedure's steps, with roles and order.
func TestParseProcedure(t *testing.T) {
	steps, ok := ParseProcedure("---\ntype: procedure\nschedule: Monthly\n---\n# Close\n\n1. Export [role:payroll-owner]\n2) Check (after: 1)\n3. Send (after: 7)\nNot a step\n")
	if !ok || len(steps) != 3 || steps[0].Role != "payroll-owner" || steps[0].Text != "Export" || steps[1].After != 1 || steps[2].After != 0 {
		t.Fatalf("steps: %+v %v", steps, ok)
	}
	if ScheduleOf("---\ntype: procedure\nschedule: Monthly\n---\n") != "monthly" || ScheduleOf("---\nschedule: hourly\n---\n") != "" {
		t.Fatal("schedule")
	}
	if _, ok := ParseProcedure("---\ntype: procedure\n---\nno steps"); ok {
		t.Fatal("a procedure with no steps")
	}
}

// SB-6704: the first working day of a week, month and quarter.
func TestPeriodStart(t *testing.T) {
	for _, c := range []struct {
		at, sched, period string
		first             bool
	}{
		{"2026-12-01", "monthly", "2026-12", true},
		{"2026-12-02", "monthly", "2026-12", false},
		{"2026-11-02", "monthly", "2026-11", true}, // the 1st is a Sunday
		{"2026-11-01", "monthly", "", false},
		{"2026-10-01", "quarterly", "2026-Q4", true},
		{"2026-11-02", "quarterly", "2026-Q4", false},
		{"2026-11-30", "weekly", "2026-W49", true},
		{"2026-12-01", "weekly", "2026-W49", false},
		{"2026-12-01", "hourly", "", false},
	} {
		d, _ := time.Parse(time.DateOnly, c.at)
		p, first := PeriodStart(d.Add(9*time.Hour), c.sched, nil)
		if p != c.period || first != c.first {
			t.Errorf("%s %s: %q %v, want %q %v", c.at, c.sched, p, first, c.period, c.first)
		}
	}
}

// SB-6706: a step skipped or annotated in three of the last five finished runs drifted.
func TestDrift(t *testing.T) {
	done := time.Now()
	var as []Action
	for i := 0; i < 6; i++ {
		run := string(rune('a' + i))
		at := done.Add(time.Duration(i) * time.Hour)
		as = append(as, Action{Run: run, Doc: "docs:close", Step: 1, At: at, DoneAt: &done},
			Action{Run: run, Doc: "docs:close", Step: 2, At: at, DoneAt: &done, Skipped: i >= 3, Note: map[bool]string{true: "n" + run}[i == 5]})
	}
	as = append(as, Action{Run: "open", Doc: "docs:close", Step: 2, At: done.Add(9 * time.Hour), Skipped: true})
	if got := Drift(as, "docs:close"); len(got) != 1 || got[0] != 2 {
		t.Fatalf("drift: %v", got)
	}
	if got := Drift(as[:8], "docs:close"); len(got) != 0 {
		t.Fatalf("one skip drifted: %v", got)
	}
	if ns := DriftNotes(as, "docs:close"); len(ns[2]) != 1 || ns[2][0] != "nf" {
		t.Fatalf("notes: %v", ns)
	}
}
