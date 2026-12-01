package ask

import (
	"strings"
	"testing"
	"time"
)

// SB-8301 to SB-8303: the parts of a team's day that are pure.

func TestWorkingHoursSkipEveningsAndWeekends(t *testing.T) {
	fri := time.Date(2026, 12, 4, 15, 0, 0, 0, time.UTC) // a Friday, 15:00
	for _, c := range []struct {
		from time.Time
		n    int
		want time.Time
	}{
		{fri, 1, time.Date(2026, 12, 4, 16, 0, 0, 0, time.UTC)},
		{fri, 2, time.Date(2026, 12, 4, 17, 0, 0, 0, time.UTC)},
		{fri, 3, time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)},                                           // Monday 10:00
		{fri, 10, time.Date(2026, 12, 7, 17, 0, 0, 0, time.UTC)},                                          // two on Friday, eight on Monday
		{fri, 11, time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)},                                          // and one on Tuesday
		{time.Date(2026, 12, 5, 11, 0, 0, 0, time.UTC), 1, time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)}, // Saturday
		{time.Date(2026, 12, 7, 6, 0, 0, 0, time.UTC), 8, time.Date(2026, 12, 7, 17, 0, 0, 0, time.UTC)},  // before the day starts
	} {
		if got := AddWorkingHours(c.from, c.n, time.UTC); !got.Equal(c.want) {
			t.Errorf("%s + %dh: %s, want %s", c.from.Format("Mon 15:04"), c.n, got.Format("Mon 2 15:04"), c.want.Format("Mon 2 15:04"))
		}
	}
}

func TestAResponsibilityPromisesWithinHours(t *testing.T) {
	r := ParseResponsibility("Pay invoices [triggers: request:invoices] [within: 8h]")
	if r.Within != 8 || r.Text != "Pay invoices" || !r.Takes(FromRequest, "Invoices") {
		t.Fatalf("%+v", r)
	}
	for _, bad := range []string{"[within: soon]", "[within: 0h]", "[within: 999h]", "[within]"} {
		if r := ParseResponsibility("Pay " + bad); r.Within != 0 {
			t.Errorf("%s promised %d", bad, r.Within)
		}
	}
}

func TestQuantilesByNearestRank(t *testing.T) {
	xs := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	if quantile(xs, 0.5) != 5 || quantile(xs, 0.9) != 9 || quantile(nil, 0.5) != 0 || quantile([]float64{4}, 0.9) != 4 {
		t.Fatal(quantile(xs, 0.5), quantile(xs, 0.9))
	}
}

func TestAStandUpSaysNoneForAnEmptyPart(t *testing.T) {
	u := Standup{Space: "fin", Day: "2026-12-02", Done: []string{"ap-clerk (job-accounts-payable): Pay INV-9 [wk_1]"}}
	got := u.Text()
	for _, want := range []string{"# Stand-up for fin, 2026-12-02", "## Done\n\n- ap-clerk (job-accounts-payable): Pay INV-9 [wk_1]", "## Waiting on a person\n\nNone."} {
		if !strings.Contains(got, want) {
			t.Errorf("%q not in %q", want, got)
		}
	}
	if !lastWorkingMorning(time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)).Equal(time.Date(2026, 12, 4, StandupHour, 0, 0, 0, time.UTC)) {
		t.Error("Monday's last working morning is Friday's")
	}
}
