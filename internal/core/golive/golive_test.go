package golive

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)

func at(d time.Duration) *time.Time { t := now.Add(d); return &t }

func ready() Facts {
	return Facts{Now: now, Gated: true,
		Connectors: []Connector{{Kind: "docs", Configured: true, LastGood: at(-time.Hour)}, {Kind: "chat", Configured: true, LastGood: at(-2 * time.Hour)}},
		PilotGroup: "sb-pilot", PilotMembers: 20, Asked: 140, Feedback: 40, Up: 32,
		Verified: &Verified{At: now.Add(-time.Hour), Passed: true}, Box: true, LastDrill: at(-48 * time.Hour), DrillOK: true}
}

func TestAnEmptyCellStartsWithTheModel(t *testing.T) {
	c := Setup(Facts{Now: now})
	if c.Done != 0 || c.Next != "model" || c.Live {
		t.Fatalf("%+v", c)
	}
	for _, s := range c.Steps {
		if s.State == Done || s.Fix == "" || s.Evidence == "" {
			t.Fatalf("an empty cell's step %+v should be todo with evidence and a fix", s)
		}
	}
	if v := Ready(Facts{Now: now}); v.Go || len(v.Blockers) != 4 {
		t.Fatalf("an empty managed cell has four blockers (the drill is the platform's): %+v", v)
	}
}

func TestAReadyCellGoesAndEndsTheChecklistWhenLive(t *testing.T) {
	f := ready()
	if v := Ready(f); !v.Go || len(v.Blockers) != 0 || len(v.Checks) != 6 {
		t.Fatalf("%+v", v)
	}
	c := Setup(f)
	if c.Next != "live" || c.Done != len(c.Steps)-1 {
		t.Fatalf("%+v", c)
	}
	f.Live = at(0)
	if c := Setup(f); !c.Live || c.Next != "" || c.Done != len(c.Steps) {
		t.Fatalf("%+v", c)
	}
}

func TestEachBlockerSaysWhyAndHowToFixIt(t *testing.T) {
	cases := map[string]func(f *Facts){
		"verify": func(f *Facts) { f.Verified = &Verified{At: now, Failed: []string{"LAW-01"}} },
		"model":  func(f *Facts) { f.Ungated = []string{"small"} },
		"gate1":  func(f *Facts) { f.Up = 20 },
		"fresh":  func(f *Facts) { f.Connectors[1].LastGood = at(-30 * time.Hour) },
		"drill":  func(f *Facts) { f.DrillOK = false },
		"sample": func(f *Facts) { f.Sample = true },
	}
	for id, br := range cases {
		f := ready()
		f.Connectors = append([]Connector(nil), f.Connectors...)
		br(&f)
		v := Ready(f)
		if v.Go || len(v.Blockers) != 1 || v.Blockers[0].ID != id || v.Blockers[0].Fix == "" {
			t.Fatalf("%s: %+v", id, v)
		}
	}
	f := ready()
	f.LastDrill = nil
	if v := Ready(f); v.Go {
		t.Fatal("a box with no drill went")
	}
	f.LastDrill = at(-10 * 24 * time.Hour)
	f.DrillOK = true
	if v := Ready(f); v.Go {
		t.Fatal("a box whose drill is ten days old went")
	}
	f = ready()
	f.Box = false
	f.LastDrill = nil
	if v := Ready(f); !v.Go {
		t.Fatalf("a managed cell needs no drill of its own: %+v", v)
	}
	if v := Ready(ready()).Add(Check{ID: "findings", Evidence: "PT-0099 open"}); v.Go || len(v.Blockers) != 1 {
		t.Fatalf("an outside check blocks too: %+v", v)
	}
	f = ready()
	f.Gated = false
	if v := Ready(f); v.Go {
		t.Fatal("an ungated cell went")
	}
}

func TestConnectorStepsFollowTheSync(t *testing.T) {
	f := Facts{Now: now, Connectors: []Connector{
		{Kind: "tickets"},
		{Kind: "docs", Configured: true, FirstSync: true},
		{Kind: "chat", Configured: true, Failure: "auth", Fix: "docs/runbooks/connectors.md#auth"},
	}}
	got := map[string]Step{}
	for _, s := range Setup(f).Steps {
		got[s.ID] = s
	}
	if got["connector:tickets"].State != Todo || got["connector:docs"].State != Todo || got["connector:chat"].State != Failing || got["connector:chat"].Fix != "docs/runbooks/connectors.md#auth" {
		t.Fatalf("%+v", got)
	}
	if ok, _, _ := fresh(f); ok {
		t.Fatal("a first sync isn't fresh")
	}
	if ok, _, _ := fresh(Facts{}); ok {
		t.Fatal("no connectors isn't fresh")
	}
	f.PilotGroup = "sb-pilot"
	if s := Setup(f).Steps; s[len(s)-5].Evidence != "0 people in sb-pilot" {
		t.Fatalf("%+v", s[len(s)-5])
	}
}

// Every fix points at a section that exists in the manual or the runbooks.
func TestEveryFixPointsSomewhereReal(t *testing.T) {
	slug := regexp.MustCompile(`[^a-z0-9]+`)
	sections := func(path string) map[string]bool {
		b, err := os.ReadFile("../../../" + path)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]bool{}
		for _, line := range strings.Split(string(b), "\n") {
			if !strings.HasPrefix(line, "#") {
				continue
			}
			h := strings.TrimLeft(line, "# ")
			if i := strings.Index(h, "{#"); i >= 0 {
				out[strings.TrimSuffix(h[i+2:], "}")] = true
				h = h[:i]
			}
			h = regexp.MustCompile(`\s*\(SB-[^)]*\)`).ReplaceAllString(h, "")
			out[strings.Trim(slug.ReplaceAllString(strings.ToLower(h), "-"), "-")] = true
		}
		return out
	}
	var fixes []string
	for _, f := range []Facts{{Now: now}, {Now: now, Gated: true, Ungated: []string{"x"}, Verified: &Verified{}, Feedback: 1, Box: true, Sample: true}} {
		for _, s := range Setup(f).Steps {
			fixes = append(fixes, s.Fix)
		}
		for _, c := range Ready(f).Checks {
			fixes = append(fixes, c.Fix)
		}
	}
	for _, fix := range fixes {
		if fix == "" {
			continue
		}
		file, a, _ := strings.Cut(fix, "#")
		if !strings.HasPrefix(file, "docs/") {
			file = "manual/" + file
		}
		if !sections(file)[a] {
			t.Errorf("%s points at no section", fix)
		}
	}
}
