package ask

import (
	"strings"
	"testing"
	"time"
)

// SB-9004: what W83 to W85 narrowed, finished.

// A drill kept as a document is read; one with an event it can't read is not.
func TestDrillDocuments(t *testing.T) {
	sc, ok := ParseDrill("---\ntype: drill\nname: month-end-crunch\n---\n# Month end with the clerk away\n\n- away accounts-payable day 0 days 7\n- rush accounts-payable day 3 days 4 factor 3\n- down ticket day 1 days 2\n", "/Fin/drills/x.md")
	if !ok || sc.Name != "month-end-crunch" || len(sc.Events) != 3 || sc.Events[1].Factor != 3 || sc.Events[2].Source != "ticket" || sc.Title != "Month end with the clerk away" {
		t.Fatalf("%+v %v", sc, ok)
	}
	if _, ok := ParseDrill("---\ntype: drill\n---\n# X\n\n- explode everything day 0\n", "/x.md"); ok {
		t.Fatal("an event it can't read was taken")
	}
	if _, ok := ParseDrill("---\ntype: drill\n---\n# X\n\n- away a day 99\n", "/x.md"); ok {
		t.Fatal("a day past the drill's window was taken")
	}
}

// A known date in a forecast week lifts it, and says why.
func TestDemandWithKnownDates(t *testing.T) {
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	roles := []DrillRole{{Name: "ap", Holders: 1, PerDay: 1}}
	var cases []DrillCase
	for i := 0; i < 13*5; i++ {
		cases = append(cases, DrillCase{Role: "ap", At: now.AddDate(0, 0, -91+i)})
	}
	plain := ForecastDemand(roles, cases, now)
	lifted := ForecastDemand(roles, cases, now, KnownDate{Role: "ap", Day: now.AddDate(0, 0, 8), Why: "project Atlas ends 2026-12-10"})
	if lifted[0].Forecast[1] <= plain[0].Forecast[1] || len(lifted[0].Known) != 1 || !strings.Contains(lifted[0].Known[0], "Atlas") {
		t.Fatalf("plain %+v lifted %+v", plain[0], lifted[0])
	}
	if lifted[0].Forecast[0] != plain[0].Forecast[0] {
		t.Fatal("a week with no known date moved")
	}
}

// Tickets opened twice as often in the last 90 days as the 90 before warn before a renewal.
func TestTicketVolumeDoubled(t *testing.T) {
	now := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	if d, ok := openedOn("Status: Open\nOpened: 2026-11-30\n\nBroken."); !ok || d.Format(time.DateOnly) != "2026-11-30" {
		t.Fatalf("%v %v", d, ok)
	}
	w := accountWarnings(AccountView{OpenedRecent: 8, OpenedBefore: 4}, now)
	if len(w) != 1 || !strings.Contains(w[0], "tickets doubled") {
		t.Fatalf("%v", w)
	}
	if w := accountWarnings(AccountView{OpenedRecent: 3, OpenedBefore: 1}, now); len(w) != 0 {
		t.Fatalf("too few tickets to warn: %v", w)
	}
}
