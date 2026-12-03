package preflight

import (
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)

func good() Facts {
	return Facts{To: "r42", Now: now, Box: true, LastBackup: now.Add(-3 * time.Hour), LastDrill: now.Add(-6 * 24 * time.Hour), DrillOK: true,
		Runway: true, Growing: true, RunwayDays: 90, Gates: []Gate{{Route: "main", Provider: "ollama", Model: "m", Passed: true}}}
}

func failed(r Result) []string {
	var out []string
	for _, c := range r.Failed() {
		out = append(out, c.Name)
	}
	return out
}

func TestAFitCellPasses(t *testing.T) {
	r := Run(good())
	if !r.OK || len(r.Checks) != 6 {
		t.Fatalf("%+v", r)
	}
	for _, c := range r.Checks {
		if c.Fix != "" {
			t.Errorf("a passing check carries a fix: %+v", c)
		}
	}
}

func TestEachReasonRefusesWithAFix(t *testing.T) {
	cases := map[string]func(*Facts){
		"config":    func(f *Facts) { f.ConfigErr = errors.New("unknown field modl") },
		"backup":    func(f *Facts) { f.LastBackup = now.Add(-25 * time.Hour) },
		"drill":     func(f *Facts) { f.DrillOK = false },
		"disk":      func(f *Facts) { f.RunwayDays = 9 },
		"in flight": func(f *Facts) { f.Pending = 2 },
		"gates":     func(f *Facts) { f.Gates = append(f.Gates, Gate{Route: "small", Provider: "ollama", Model: "s"}) },
	}
	for name, change := range cases {
		f := good()
		change(&f)
		r := Run(f)
		if r.OK || strings.Join(failed(r), ",") != name {
			t.Errorf("%s: failed %v", name, failed(r))
		}
		for _, c := range r.Failed() {
			if c.Fix == "" || c.Detail == "" {
				t.Errorf("%s: no reason or fix: %+v", name, c)
			}
		}
	}
}

func TestMissingAndOldOnesFail(t *testing.T) {
	f := good()
	f.LastBackup, f.LastDrill = time.Time{}, time.Time{}
	if got := failed(Run(f)); strings.Join(got, ",") != "backup,drill" {
		t.Fatal(got)
	}
	f = good()
	f.LastDrill = now.Add(-17 * 24 * time.Hour)
	if got := failed(Run(f)); strings.Join(got, ",") != "drill" {
		t.Fatal(got)
	}
}

func TestUnknownRunwayAndFlatDiskPass(t *testing.T) {
	f := good()
	f.Runway = false
	if !Run(f).OK {
		t.Fatal("too few samples refuses")
	}
	f = good()
	f.Growing, f.RunwayDays = false, 1
	if !Run(f).OK {
		t.Fatal("a flat disk refuses")
	}
}

func TestACellWithNoBoxIsNotAskedForItsBackups(t *testing.T) {
	r := Run(Facts{To: "r42", Now: now})
	if !r.OK || len(r.Checks) != 3 {
		t.Fatalf("%+v", r)
	}
}

func TestEveryFixPointsSomewhereReal(t *testing.T) {
	b, err := os.ReadFile("../../../docs/runbooks/selfhost.md")
	if err != nil {
		t.Fatal(err)
	}
	slug := regexp.MustCompile(`[^a-z0-9]+`)
	have := map[string]bool{}
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "#") {
			have[strings.Trim(slug.ReplaceAllString(strings.ToLower(strings.TrimLeft(l, "# ")), "-"), "-")] = true
		}
	}
	f := good()
	f.ConfigErr, f.LastBackup, f.DrillOK, f.RunwayDays, f.Pending = errors.New("x"), time.Time{}, false, 1, 1
	f.Gates[0].Passed = false
	re := regexp.MustCompile(`selfhost\.md#([a-z0-9-]+)`)
	for _, c := range Run(f).Failed() {
		for _, m := range re.FindAllStringSubmatch(c.Fix, -1) {
			if !have[m[1]] {
				t.Errorf("%s points at #%s, which docs/runbooks/selfhost.md doesn't have", c.Name, m[1])
			}
		}
	}
}
