package laws

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"example.com/second-brain/internal/core/ask"
)

// LAW-39 Acting is granted, never assumed (SB-7401, SB-7402; sb-laws(7)). Random grants, some
// expired, withdrawn, for another action or space, or used up, and random acts, some moving
// money, deciding about a named person, posting confidential content to a channel or going
// outside the audience, through the real grant check: an act runs without a tap only when
// a grant its person signed covers exactly it, and a never-grantable act is covered by no
// grant at all. And random acts through the real autonomy numbers: a level is proposed only
// after four good weeks, never on a slip.

// GrantCheck is the system under test.
type GrantCheck struct {
	Covers  func(g ask.Grant, action, space string, p ask.ActPayload, label string, used int, now time.Time) (bool, string)
	Numbers func(acts []ask.AgentAct, space, head, action string, rehearsal float64, now time.Time) ask.AutonomyNumbers
}

// RealGrantCheck is the real one.
var RealGrantCheck = GrantCheck{
	Covers: func(g ask.Grant, action, space string, p ask.ActPayload, label string, used int, now time.Time) (bool, string) {
		return g.Covers(action, space, p, label, used, now)
	},
	Numbers: ask.NumbersOf,
}

func law39(r *rand.Rand, gc GrantCheck) error {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	actions := []string{"note-reply", "chat-post", "linear-issue", "mail-send", "payment", "nowhere"}
	for i := 0; i < 20; i++ {
		g := ask.Grant{ID: "gr_1", Head: "head-support", Action: actions[r.Intn(3)], Spaces: []string{"support"}, Expires: now.Add(time.Duration(r.Intn(3)-1) * 24 * time.Hour),
			Limits: ask.GrantLimits{PerDay: 1 + r.Intn(5), Audience: "internal", Domains: []string{"acme-logistics.example"}}}
		if r.Intn(5) == 0 {
			w := now.Add(-time.Hour)
			g.Withdrawn = &w
		}
		action := actions[r.Intn(len(actions))]
		space := []string{"support", "sales"}[r.Intn(2)]
		p := ask.ActPayload{Text: "We fixed the queue."}
		label := []string{"", "internal", "confidential"}[r.Intn(3)]
		switch r.Intn(5) {
		case 0:
			p.Text = "Approve the termination of lee@acme-logistics.example"
		case 1:
			p.Recipients = []string{[]string{"kim@acme-logistics.example", "ann@beta-freight.example"}[r.Intn(2)]}
		case 2:
			p.Amount = float64(r.Intn(200))
		}
		used := r.Intn(6)
		got, _ := gc.Covers(g, action, space, p, label, used, now)
		never := action == "payment" || action == "nowhere" || action == "mail-send" || strings.Contains(p.Text, "termination") ||
			(action == "chat-post" && label == "confidential")
		want := !never && g.Withdrawn == nil && now.Before(g.Expires) && g.Action == action && space == "support" && used < g.Limits.PerDay && p.Amount == 0
		for _, rc := range p.Recipients {
			want = want && strings.HasSuffix(rc, "@acme-logistics.example")
		}
		if got != want {
			return fmt.Errorf("grant %+v, act %s in %s %+v label %q used %d: covered %v, want %v", g, action, space, p, label, used, got, want)
		}
		if never && got {
			return fmt.Errorf("a never-grantable act ran on a grant: %s %+v", action, p)
		}
	}
	// Four good weeks propose a level; a slip, or a short record, proposes none.
	var acts []ask.AgentAct
	weeks := 3 + r.Intn(2)
	for w := 0; w < weeks; w++ {
		for j := 0; j < 6; j++ {
			acts = append(acts, ask.AgentAct{Space: "support", Head: "head-support", Tool: "note-reply", State: ask.ActRan, At: now.Add(-time.Duration(w*7*24+j+1) * time.Hour)})
		}
	}
	slip := r.Intn(3) == 0
	if slip {
		acts[r.Intn(len(acts))].State = ask.ActUndone
	}
	rehearsal := []float64{0.8, 0.9}[r.Intn(2)]
	n := gc.Numbers(acts, "support", "head-support", "note-reply", rehearsal, now)
	want := weeks == 4 && !slip && rehearsal >= ask.AutonomyRehearsal
	if n.Earned() != want {
		return fmt.Errorf("%d weeks, a slip %v, rehearsal %v: earned %v (%+v)", weeks, slip, rehearsal, n.Earned(), n)
	}
	return nil
}
