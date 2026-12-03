package ask

import (
	"testing"
	"time"
)

// BUG-0042: a promise over a weekend nudged by wall time, after its working hours had
// mostly run, or before. The nudge counts working hours.
func TestNudgeCountsWorkingHoursOverAWeekend(t *testing.T) {
	at := time.Date(2026, 12, 3, 15, 0, 0, 0, time.UTC) // a Thursday afternoon
	by := AddWorkingHours(at, 16, time.UTC)
	got := nudgeAt(at, by, time.UTC)
	want := AddWorkingHours(at, 12, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("nudge at %s, want %s (12 of 16 working hours)", got, want)
	}
	if got.Weekday() == time.Saturday || got.Weekday() == time.Sunday {
		t.Fatalf("nudge fell on a weekend: %s", got)
	}
	if n := nudgeAt(at, at.Add(30*time.Minute), time.UTC); !n.Equal(at.Add(22*time.Minute + 30*time.Second)) {
		t.Fatalf("a promise under an hour nudges at three quarters of its wall time, got %s", n)
	}
}
