package onboard

import (
	"errors"
	"testing"
	"time"
)

func TestGuideIsDoneByDoing(t *testing.T) {
	var s State
	if g := GuideOf(s, false, false); !g.Show || g.Next != StepAsk || len(g.Done) != 0 {
		t.Fatalf("new: %+v", g)
	}
	if g := GuideOf(s, true, false); g.Next != StepCheck {
		t.Fatalf("asked: %+v", g)
	}
	s, _ = s.Mark(StepCheck)
	s, _ = s.Mark(StepCheck)
	if len(s.Done) != 1 {
		t.Fatalf("marked twice: %v", s.Done)
	}
	if g := GuideOf(s, true, true); g.Show || g.Next != "" || len(g.Done) != 3 {
		t.Fatalf("all done: %+v", g)
	}
	if _, err := s.Mark("next"); !errors.Is(err, ErrMark) {
		t.Fatalf("a mark that isn't one: %v", err)
	}
	s, _ = s.Mark(MarkNotifications)
	s = s.Skip(time.Unix(0, 0))
	if g := GuideOf(s, false, false); g.Show {
		t.Fatalf("skipped still shows: %+v", g)
	}
	s = s.Restart()
	if g := GuideOf(s, false, false); !g.Show || g.Next != StepAsk || !s.Has(MarkNotifications) {
		t.Fatalf("restarted: %+v %v", g, s.Done)
	}
}

func TestChecklistByRole(t *testing.T) {
	c := ChecklistOf(Facts{Asked: true}, false)
	if c.Role != "member" || len(c.Items) != 4 || c.Done != 1 || c.Complete() {
		t.Fatalf("member: %+v", c)
	}
	c = ChecklistOf(Facts{ChatApp: true, MCP: true, Steward: true, Replied: true}, true)
	if c.Role != "steward" || len(c.Items) != 10 || c.Done != 1 || !c.Hidden {
		t.Fatalf("steward with chat and MCP: %+v", c)
	}
	all := ChecklistOf(Facts{Asked: true, OpenedSource: true, Saved: true, ChoseNotifications: true}, false)
	if !all.Complete() {
		t.Fatalf("complete: %+v", all)
	}
}

func TestWhatsNew(t *testing.T) {
	entries, lines, err := ParseWhatsNew(WhatsNewFile)
	if err != nil || len(entries) == 0 || len(lines) == 0 {
		t.Fatalf("the release's notes: %v %v %v", entries, lines, err)
	}
	src := "## B\n- member | - | b1 | sb-ask.3.md\n- admin | - | b2 | sb-admin.3.md\n- member | beta | b3 | sb-ask.3.md\n## A\n- member | - | a1 | sb-ask.3.md\n"
	entries, lines, err = ParseWhatsNew(src)
	if err != nil {
		t.Fatal(err)
	}
	n := WhatsNewFor(entries, lines, "", nil, nil)
	if n.Latest != "B" || len(n.Lines) != 1 || n.Lines[0].Text != "b1" {
		t.Fatalf("never seen: %+v", n)
	}
	n = WhatsNewFor(entries, lines, "A", map[string]bool{"admin": true}, func(f string) bool { return f == "beta" })
	if len(n.Lines) != 3 {
		t.Fatalf("an admin in the beta who saw A: %+v", n)
	}
	if n = WhatsNewFor(entries, lines, "B", nil, nil); len(n.Lines) != 0 {
		t.Fatalf("seen the newest: %+v", n)
	}
	for _, bad := range []string{"- member | - | x | sb\n", "## A\n- someone | - | x | sb-a\n", "## A\n- member | x\n", "## A\n- member | - |  | sb\n"} {
		if _, _, err := ParseWhatsNew(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if n := WhatsNewFor(nil, nil, "", nil, nil); n.Latest != "" || len(n.Lines) != 0 {
		t.Fatalf("no notes: %+v", n)
	}
}
