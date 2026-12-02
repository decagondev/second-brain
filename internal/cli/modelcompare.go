package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/core/modelgate"
	"example.com/second-brain/internal/errs"
)

// Side is one model's result in a comparison: counts and case ids, never answer text.
type Side struct {
	Route    string         `json:"route"`
	Provider string         `json:"provider"`
	Model    string         `json:"model"`
	Cases    int            `json:"cases"`
	Failed   int            `json:"failed"`
	Seconds  float64        `json:"seconds"`
	Suites   map[string]int `json:"failed_by_suite"`
	Failures []string       `json:"failures"`
	Passed   bool           `json:"passed_gate"`
}

// modelCompare is sb model compare --config FILE A B (sb(1), sb-models(7); SB-9302): the
// gate suites on two models side by side, A and B each a route of the configuration (main,
// small, deep, fallback…) or PROVIDER/MODEL on the main model's settings. It keeps a report
// under state/models/compare/ with counts and case ids only, never an answer.
func (e *env) modelCompare(args []string) int {
	const cmd = "sb model compare"
	args = e.localArgs(args)
	var file string
	var picks []string
	all := false
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--config" && i+1 < len(args):
			file = args[i+1]
			i++
		case args[i] == "--all":
			all = true
		case !strings.HasPrefix(args[i], "-"):
			picks = append(picks, args[i])
		default:
			return e.fail(cmd, errs.New(errs.EUSAGE, "usage: %s --config FILE A B [--all]", cmd))
		}
	}
	if file == "" || len(picks) != 2 {
		return e.fail(cmd, errs.New(errs.EUSAGE, "usage: %s --config FILE A B [--all]  (each a route, or PROVIDER/MODEL)", cmd))
	}
	cfg, err := wire.Load(file)
	if err != nil {
		return e.fail(cmd, errs.New(errs.EINVAL, "%s: %v", file, err))
	}
	root, found := findRepo()
	if !found {
		return e.fail(cmd, errs.New(errs.EUNAVAIL, "the eval harness wasn't found; run from inside the repository"))
	}
	var sides []Side
	for _, p := range picks {
		r, ok := wire.Pick(cfg, p)
		if !ok {
			return e.fail(cmd, errs.New(errs.EINVAL, "%q isn't a route of the configuration or PROVIDER/MODEL", p))
		}
		spec, key, err := wire.GateSpec(context.Background(), r)
		if err != nil {
			return e.fail(cmd, errs.New(errs.EINVAL, "%v", err))
		}
		suites := gateSuites(root, all)
		dir, err := os.MkdirTemp("", "sb-compare-")
		if err != nil {
			return e.fail(cmd, errs.New(errs.EUNAVAIL, "%v", err))
		}
		var env []string
		if key != "" {
			env = append(env, "SB_GATE_MODEL_KEY="+key)
		}
		fmt.Fprintf(e.err, "%s: running %d suites on %s %s\n", cmd, len(suites), r.Cfg.Model.Provider, r.Cfg.Model.ID)
		start := time.Now()
		out, runErr := gateRunner(root, env, append(append([]string{"run"}, suites...), "--model", spec, "--results", dir, "--release", "rel_compare")...)
		took := time.Since(start)
		passed := runErr == nil
		if passed {
			if _, gerr := gateRunner(root, nil, "gate", filepath.Join(dir, "rel_compare")); gerr != nil {
				passed = false
			}
		}
		_ = os.RemoveAll(dir)
		cases, bad := countCases(out)
		s := Side{Route: r.Name, Provider: r.Cfg.Model.Provider, Model: r.Cfg.Model.ID, Cases: cases, Failed: bad,
			Seconds: float64(int(took.Seconds()*10)) / 10, Suites: map[string]int{}, Failures: []string{}, Passed: passed}
		for _, l := range strings.Split(out, "\n") {
			f := strings.Fields(l)
			if len(f) >= 2 && f[1] != "score" && strings.Contains(l, "FAIL") {
				id := strings.TrimSuffix(f[1], "FAIL")
				s.Suites[f[0]]++
				s.Failures = append(s.Failures, f[0]+"/"+id)
			}
		}
		sort.Strings(s.Failures)
		sides = append(sides, s)
	}
	report := map[string]any{"at": time.Now().UTC(), "suites": suiteNames(all), "a": sides[0], "b": sides[1]}
	name := fmt.Sprintf("%s-%s-vs-%s.json", time.Now().UTC().Format("20060102-150405"), safeName(picks[0]), safeName(picks[1]))
	path := filepath.Join(cfg.State, "models", "compare", name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err == nil {
		b, _ := json.MarshalIndent(report, "", "  ")
		_ = os.WriteFile(path, append(b, '\n'), 0o600)
	}
	if e.g.JSON {
		return e.json(report)
	}
	fmt.Fprintf(e.out, "%-14s %-36s %-36s\n", "", sides[0].Provider+" "+sides[0].Model, sides[1].Provider+" "+sides[1].Model)
	row := func(label string, a, b any) { fmt.Fprintf(e.out, "%-14s %-36v %-36v\n", label, a, b) }
	row("cases", sides[0].Cases, sides[1].Cases)
	row("failed", sides[0].Failed, sides[1].Failed)
	row("gate", verdict(sides[0].Passed), verdict(sides[1].Passed))
	row("seconds", sides[0].Seconds, sides[1].Seconds)
	for _, s := range sides {
		for _, f := range s.Failures {
			fmt.Fprintf(e.out, "  %s %s failed %s\n", s.Provider, s.Model, f)
		}
	}
	fmt.Fprintf(e.out, "report: %s\n", path)
	return 0
}

func verdict(ok bool) string {
	if ok {
		return "passes"
	}
	return "fails"
}

func safeName(s string) string { return strings.NewReplacer("/", "_", ":", "_").Replace(s) }

func suiteNames(all bool) []string {
	out := append([]string(nil), modelgate.CoreSuites...)
	if all {
		out = append(out, "agents", "templates")
	}
	return out
}

// gateSuites are the suite files the gate runs: the core suites, and with all every agent
// and template suite.
func gateSuites(root string, all bool) []string {
	var out []string
	for _, s := range modelgate.CoreSuites {
		out = append(out, filepath.Join("evals", "suites", s+".yaml"))
	}
	if all {
		for _, g := range []string{"agent-*.yaml", "template-*.yaml"} {
			m, _ := filepath.Glob(filepath.Join(root, "evals", "suites", g))
			sort.Strings(m)
			for _, f := range m {
				rel, _ := filepath.Rel(root, f)
				out = append(out, rel)
			}
		}
	}
	return out
}

// modelRotate is sb model rotate --config FILE --route NAME (sb(1); SB-9305): the route's
// key read again now and checked with one call, with its source and age, never the key. A
// key from a file or the vault is read at every call, so a new one is used from the next
// call with no restart; one from the environment needs the cell's processes restarted.
func (e *env) modelRotate(args []string) int {
	const cmd = "sb model rotate"
	_, routes, code, ok := e.modelArgs(cmd, args, nil)
	if !ok {
		return code
	}
	bad := 0
	var out []map[string]any
	for _, r := range routes {
		source, days := wire.KeyOf(r.Cfg)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		c := wire.CheckModel(ctx, r, probes.http, "")
		cancel()
		works := c.Answers && !strings.HasPrefix(c.Key, "missing")
		if !works {
			bad++
		}
		live := !strings.HasPrefix(source, "environment")
		out = append(out, map[string]any{"route": r.Name, "key": source, "age_days": days, "works": works, "live": live})
		if !e.g.JSON {
			note := "used from the next call"
			if !live {
				note = "restart the cell's processes to use a new one"
			}
			fmt.Fprintf(e.out, "%s: key from %s, %d days old, %s; %s\n", r.Name, source, days, map[bool]string{true: "works", false: "doesn't work"}[works], note)
		}
	}
	if e.g.JSON {
		e.json(map[string]any{"keys": out})
	}
	if bad > 0 {
		return errs.Exit(errs.New(errs.EINVAL, "rotate"))
	}
	return 0
}
