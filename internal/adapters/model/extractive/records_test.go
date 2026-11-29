package extractive

import "testing"

func TestRecordsFilterFromTheWords(t *testing.T) {
	msg := "Type risk: impact, likelihood, owner\nType vendor: annual_cost, owner, renewal\nToday is 2026-11-29.\n<<question>>\nWhich vendors renew before March and cost over $10k?\n<</question>>"
	got := recordsFilter(msg)
	want := `{"type":"vendor","where":[{"field":"annual_cost","op":">","value":"10000"},{"field":"renewal","op":"<","value":"2027-03-01"}]}`
	if got != want {
		t.Fatalf("got %s", got)
	}
	if got := recordsFilter("Type risk: impact\n<<question>>\nWhat is lunch?\n<</question>>"); got != `{"type": "", "where": []}` {
		t.Fatal(got)
	}
}
