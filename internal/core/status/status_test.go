package status

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)

func at(d time.Duration) *time.Time { t := now.Add(-d); return &t }

func TestAHealthyCellSaysWorking(t *testing.T) {
	p := Of(Facts{Now: now, ProbeAt: now.Add(-20 * time.Minute), ProbeOK: true, Chat: []string{"slack"},
		Sources: []Source{{Kind: "docs", LastSuccess: at(3 * time.Minute)}}, Notice: "Upgrade at 18:00"})
	if p.Asking.State != Working || p.Search.State != Working || len(p.Chat) != 1 || p.Chat[0].Name != "Slack" || p.Chat[0].State != Working {
		t.Fatalf("%+v", p)
	}
	if p.Sources[0].Name != "Documents" || p.Sources[0].Words != "Up to date." || p.Notice == "" {
		t.Fatalf("%+v", p.Sources)
	}
}

func TestEachStateInPlainWords(t *testing.T) {
	cases := []struct {
		f    Facts
		want string
	}{
		{Facts{Now: now, Off: true, ProbeAt: now}, Down},
		{Facts{Now: now}, Unknown},
		{Facts{Now: now, ProbeAt: now.Add(-4 * time.Hour), ProbeOK: true}, Unknown},
		{Facts{Now: now, ProbeAt: now, ProbeFailures: 2}, Down},
		{Facts{Now: now, ProbeAt: now, ProbeFailures: 1}, Working},
		{Facts{Now: now, ProbeAt: now, ProbeOK: true, Busy: true}, Slow},
		{Facts{Now: now, ProbeAt: now, ProbeOK: true, Fallback: true}, Slow},
	}
	for i, c := range cases {
		if got := Of(c.f).Asking; got.State != c.want || got.Words == "" {
			t.Errorf("%d: %+v, want %s", i, got, c.want)
		}
	}
	if Of(Facts{Now: now, Off: true, Chat: []string{"teams"}}).Chat[0].State != Down {
		t.Error("chat answers while switched off")
	}
	srcs := Of(Facts{Now: now, Sources: []Source{
		{Kind: "tickets", LastSuccess: at(30 * time.Minute)}, {Kind: "crm", LastSuccess: at(5 * time.Hour)},
		{Kind: "docs", LastSuccess: at(3 * 24 * time.Hour)}, {Kind: "jira", Failing: true}, {Kind: "box", FirstSync: true},
		{Kind: "zzz"}}}).Sources
	want := []string{"Box:" + Slow, "CRM:" + Slow, "Documents:" + Down, "Jira:" + Down, "Tickets:" + Slow, "zzz:" + Unknown}
	for i, l := range srcs {
		if l.Name+":"+l.State != want[i] || l.Words == "" {
			t.Errorf("%d: %+v, want %s", i, l, want[i])
		}
	}
}

func TestThePageSaysNothingTechnical(t *testing.T) {
	b, _ := json.Marshal(Of(Facts{Now: now, ProbeAt: now, ProbeFailures: 3, Chat: []string{"mattermost", "irc"}, Sources: []Source{{Kind: "docs", Failing: true}}}))
	for _, bad := range []string{"http", "rel_", "error", "auth", "401", "timeout"} {
		if strings.Contains(strings.ToLower(string(b)), bad) {
			t.Errorf("the page says %q: %s", bad, b)
		}
	}
	if strings.Contains(string(b), "irc") {
		t.Error("an unknown chat app is shown")
	}
}
