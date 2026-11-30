package ask

import (
	"strings"
	"testing"
	"time"
)

// SB-7801, SB-7802, SB-7804: the heads' window on a head's record, duty proposals found
// again in the queue, and the doubled-cost notice.

func TestTheHeadsWindowIsOnEveryHeadsRecord(t *testing.T) {
	in := RecordInputs{Hires: []Hire{
		{ID: HeadGraceID, State: HireGrace, Probation: "2026-12-30"},
		{ID: "hi_1", Space: "fin", Role: "controller", Agent: "head-finance", State: HireHired, Probation: "2026-12-28"},
	}}
	var head, job AgentRecord
	recordActing(&head, in, "head-finance")
	recordActing(&job, in, "job-accounts-payable")
	if len(head.Hires) != 2 || head.Hires[0].ID != "hi_1" || head.Hires[1].State != HireGrace || head.Hires[1].Probation != "2026-12-30" {
		t.Fatalf("head: %+v", head.Hires)
	}
	if len(job.Hires) != 0 {
		t.Fatalf("a job agent has no window: %+v", job.Hires)
	}
}

func TestDutiesAreProposedOnce(t *testing.T) {
	now := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	title := DutyTitle("ap-clerk", "Keep the vendor list tidy")
	if title != "Procedure for ap-clerk: Keep the vendor list tidy" {
		t.Fatal(title)
	}
	if n := dutyName("ap-clerk", "Keep the vendor list tidy, every month!"); n != "ap-clerk-keep-the-vendor-list-tidy-every" {
		t.Fatal(n)
	}
	open := StewardQuestion{Question: title, At: now.AddDate(0, 0, -200), Thread: &SavedThread{Kind: DraftProcedure}}
	if !dutyProposed([]StewardQuestion{open}, title, now) {
		t.Fatal("an open proposal")
	}
	gone := open
	gone.Thread = &SavedThread{Kind: DraftProcedure, Discarded: true}
	if dutyProposed([]StewardQuestion{gone}, title, now) {
		t.Fatal("discarded 200 days ago")
	}
	gone.At = now.AddDate(0, 0, -30)
	if !dutyProposed([]StewardQuestion{gone}, title, now) {
		t.Fatal("discarded 30 days ago")
	}
	if dutyProposed([]StewardQuestion{{Question: title, Thread: &SavedThread{Kind: DraftBrief}}}, title, now) {
		t.Fatal("another kind")
	}
}

func TestTheDoubledCostNoticeSaysWhatChanged(t *testing.T) {
	d := StaffDouble{Month: "2026-10", Row: StaffRow{Space: "sup", Agent: "head-support", PerItemUSD: 1.2, Done: 9, Unedited: 4}, PrevPerItemUSD: 0.5, GrantsChanged: 1}
	got := d.Text()
	for _, want := range []string{"head-support in sup", "$1.20 per accepted item in 2026-10", "up from $0.50", "9 items done", "1 grants signed or withdrawn"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q not in %q", want, got)
		}
	}
}
