package laws

import (
	"fmt"
	"math/rand"
	"time"

	"example.com/second-brain/internal/core/ask"
)

// LAW-41 Everything an agent did can be stopped and undone together (SB-7704; sb-laws(7)).
// Random acts of random agents and people, in every state, with tools that can and can't undo,
// some outside the window or past their undo time, through the real stop plan: every act of
// the stopped agent that waits in a hold or for a tap is stopped, every one that ran and can
// still be undone is undone, every other one that ran in the window is listed as one to tell
// someone about, nothing of another agent or (for a person it stands in for) another person
// is touched, and no act is in two lists.

// Stopper is the system under test.
type Stopper struct {
	Plan func(acts []ask.AgentAct, agent string, mine func(ask.AgentAct) bool, since, now time.Time) ask.StopPlan
}

// RealStopper is the real one.
var RealStopper = Stopper{Plan: ask.PlanStop}

func law41(r *rand.Rand, st Stopper) error {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	since := now.AddDate(0, 0, -ask.DefaultStopDays)
	agents := []string{"head-support", "job-triage"}
	people := []string{"usr_kim", "usr_sam"}
	tools := []string{"chat-post", "support-note", "mail-send", "linear-issue"} // undo, none, none, undo
	states := []string{ask.ActProposed, ask.ActHeld, ask.ActRan, ask.ActRan, ask.ActStopped, ask.ActUndone, ask.ActDidNotRun}
	var acts []ask.AgentAct
	for i := 0; i < 1+r.Intn(20); i++ {
		a := ask.AgentAct{ID: fmt.Sprintf("aa_%02d", i), Head: agents[r.Intn(2)], User: people[r.Intn(2)], Tool: tools[r.Intn(len(tools))],
			State: states[r.Intn(len(states))], At: now.Add(-time.Duration(r.Intn(12*24)) * time.Hour), Receipt: "rc"}
		a.RanAt = a.At
		if t, _ := ask.ToolOf(a.Tool); t.Undo && r.Intn(5) != 0 {
			a.UndoUntil = a.RanAt.AddDate(0, 0, ask.UndoDays)
		}
		acts = append(acts, a)
	}
	agent := agents[r.Intn(2)]
	everyone := r.Intn(2) == 0
	mine := func(a ask.AgentAct) bool { return everyone || a.User == "usr_kim" }
	p := st.Plan(acts, agent, mine, since, now)
	in := map[string]string{}
	for list, ids := range map[string][]string{"stop": p.Stop, "undo": p.Undo, "cannot": p.Cannot} {
		for _, id := range ids {
			if in[id] != "" {
				return fmt.Errorf("%s is in %s and %s", id, in[id], list)
			}
			in[id] = list
		}
	}
	for _, a := range acts {
		got := in[a.ID]
		ours := a.Head == agent && mine(a)
		t, _ := ask.ToolOf(a.Tool)
		want := ""
		switch {
		case !ours:
		case a.State == ask.ActHeld || a.State == ask.ActProposed:
			want = "stop"
		case a.State == ask.ActRan && !a.RanAt.Before(since):
			want = "cannot"
			if t.Undo && !a.UndoUntil.IsZero() && !now.After(a.UndoUntil) {
				want = "undo"
			}
		}
		if got != want {
			return fmt.Errorf("%s (%s of %s by %s, %s, ran %s): %q, want %q", a.ID, a.State, a.Head, a.User, a.Tool, a.RanAt.Format("01-02"), got, want)
		}
	}
	return nil
}
