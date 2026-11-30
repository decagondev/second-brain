package ask

import (
	"testing"
	"time"
)

// SB-7701, SB-7703, SB-7705: standing order schedules, steps done in another department,
// and the doubling flag.

func TestStandingOrdersRunOnTheirSchedule(t *testing.T) {
	mon := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC) // a Monday
	st := StandingOrder{Every: "weekly:monday", Until: mon.AddDate(0, 0, 30)}
	if !st.Due(mon) || st.Due(mon.AddDate(0, 0, 1)) {
		t.Fatal("weekly")
	}
	st.Last = "2026-11-30"
	if st.Due(mon) {
		t.Fatal("twice a day")
	}
	if !(StandingOrder{Every: "monthly:1", Until: mon.AddDate(0, 1, 0)}).Due(time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)) {
		t.Fatal("monthly")
	}
	if (StandingOrder{Every: "daily", Until: mon}).Due(mon) {
		t.Fatal("after its end")
	}
	now := mon
	if (StandingOrder{Every: "daily", Until: mon.AddDate(0, 0, 9), Withdrawn: &now}).Due(mon) {
		t.Fatal("withdrawn")
	}
	for _, e := range []string{"daily", "weekly:friday", "monthly:28"} {
		if !ValidEvery(e) {
			t.Error(e)
		}
	}
	for _, e := range []string{"hourly", "weekly:fri", "monthly:31", "monthly:0", ""} {
		if ValidEvery(e) {
			t.Error(e)
		}
	}
}

func TestAStepCanBeDoneInAnotherDepartment(t *testing.T) {
	text := "---\ntype: procedure\n---\n# Hire to start\n\n1. Send the offer letter [agent role:people/onboarding]\n2. Order a laptop [agent role:it/helpdesk] (after: 1)\n3. Set up payroll [agent]\n"
	steps, ok := ParseProcedure(text)
	if !ok || len(steps) != 3 {
		t.Fatalf("%+v", steps)
	}
	if steps[0].Elsewhere != "people/onboarding" || !steps[0].Agent || steps[0].Text != "Send the offer letter" {
		t.Fatalf("%+v", steps[0])
	}
	if steps[1].Elsewhere != "it/helpdesk" || steps[1].After != 1 || steps[2].Elsewhere != "" || !steps[2].Agent {
		t.Fatalf("%+v", steps[1:])
	}
}

func TestDoubledCostIsFlagged(t *testing.T) {
	rows := []StaffRow{{Space: "sup", Agent: "a", PerItemUSD: 0.4}, {Space: "sup", Agent: "b", PerItemUSD: 0.3}, {Space: "fin", Agent: "a", PerItemUSD: 1}}
	DoubledRows(rows, []StaffRow{{Space: "sup", Agent: "a", PerItemUSD: 0.2}, {Space: "sup", Agent: "b", PerItemUSD: 0.2}})
	if !rows[0].Doubled || rows[1].Doubled || rows[2].Doubled {
		t.Fatalf("%+v", rows)
	}
}
