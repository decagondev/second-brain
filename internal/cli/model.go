package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/core/modelgate"
	"example.com/second-brain/internal/errs"
	"example.com/second-brain/internal/version"
)

// modelArgs reads --config FILE and --route NAME, and the flags each command takes.
func (e *env) modelArgs(cmd string, args []string, flags map[string]*bool) (wire.Config, []wire.Route, int, bool) {
	args = e.localArgs(args)
	var file, route string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--config" && i+1 < len(args):
			file = args[i+1]
			i++
		case a == "--route" && i+1 < len(args):
			route = args[i+1]
			i++
		case flags[a] != nil:
			*flags[a] = true
		default:
			return wire.Config{}, nil, e.fail(cmd, errs.New(errs.EUSAGE, "usage: %s --config FILE [--route NAME]", cmd)), false
		}
	}
	if file == "" {
		return wire.Config{}, nil, e.fail(cmd, errs.New(errs.EUSAGE, "usage: %s --config FILE [--route NAME]", cmd)), false
	}
	cfg, err := wire.Load(file)
	if err != nil {
		return wire.Config{}, nil, e.fail(cmd, errs.New(errs.EINVAL, "%s: %v", file, err)), false
	}
	routes := wire.Routes(cfg)
	if route != "" {
		var only []wire.Route
		var names []string
		for _, r := range routes {
			names = append(names, r.Name)
			if r.Name == route {
				only = append(only, r)
			}
		}
		if len(only) == 0 {
			return wire.Config{}, nil, e.fail(cmd, errs.New(errs.EINVAL, "no route %q; the configuration has %s", route, strings.Join(names, ", "))), false
		}
		routes = only
	}
	return cfg, routes, 0, true
}

// modelCheck is sb model check --config FILE [--route NAME] (sb(1), sb-models(7);
// SB-9107): each route's model checked against its provider, by a short answer and a JSON
// one, with its key, presence, context, thinking, speed, price, region and gate. It prints
// no key and no answer. Exit 0 when every route passes every check.
func (e *env) modelCheck(args []string) int {
	const cmd = "sb model check"
	_, routes, code, ok := e.modelArgs(cmd, args, nil)
	if !ok {
		return code
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	client := &http.Client{Timeout: 2 * time.Minute}
	var out []wire.ModelCheck
	bad := 0
	for _, r := range routes {
		c := wire.CheckModel(ctx, r, client, "rel_"+version.Version)
		if !c.OK() {
			bad++
		}
		out = append(out, c)
	}
	if e.g.JSON {
		e.json(map[string]any{"models": out})
	} else {
		for _, c := range out {
			fmt.Fprintf(e.out, "%s: %s %s\n", c.Route, c.Provider, c.Model)
			for _, kv := range [][2]string{{"runs on", c.Where}, {"region", c.Region}, {"key", c.Key}, {"present", c.Present},
				{"answers", yesNo(c.Answers)}, {"json", c.JSON}, {"thinking", c.Thinking}, {"context", nonZero(c.Context)},
				{"speed", speed(c.TokensPerSec)}, {"price", c.Price}, {"gate", c.Gate}} {
				if kv[1] != "" {
					fmt.Fprintf(e.out, "  %-9s %s\n", kv[0], kv[1])
				}
			}
			for _, p := range c.Problems {
				fmt.Fprintf(e.out, "  problem   %s\n", p)
			}
		}
	}
	if bad > 0 {
		fmt.Fprintf(e.err, "%s: %d of %d models have a problem [EINVAL]\n", cmd, bad, len(out))
		return errs.Exit(errs.New(errs.EINVAL, "model check"))
	}
	return 0
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func nonZero(n int) string {
	if n == 0 {
		return ""
	}
	return fmt.Sprintf("%d tokens", n)
}

func speed(t float64) string {
	if t == 0 {
		return ""
	}
	return fmt.Sprintf("%.1f tokens a second", t)
}

// gateRunner runs the eval harness; tests replace it.
var gateRunner = func(root string, env []string, args ...string) (string, error) {
	c := exec.Command(pythonBin(), append([]string{"-m", "evals"}, args...)...)
	c.Dir, c.Env = root, append(append(os.Environ(), "PYTHONPATH="+root), env...)
	b, err := c.CombinedOutput()
	return string(b), err
}

func pythonBin() string {
	if p := os.Getenv("SB_PYTHON"); p != "" {
		return p
	}
	return "python3"
}

// modelGate is sb model gate --config FILE [--route NAME] [--all] (sb(1), sb-models(7);
// SB-9107, LAW-49 proposed): the eval gate suites run on each route's model through the
// local eval cell, and a record of the result written under the cell's state, which the
// cell reads before the model may answer. --all adds every agent and template suite. The key
// goes to the harness's environment only. Exit 0 when every model passed.
func (e *env) modelGate(args []string) int {
	const cmd = "sb model gate"
	all := false
	cfg, routes, code, ok := e.modelArgs(cmd, args, map[string]*bool{"--all": &all})
	if !ok {
		return code
	}
	root, found := findRepo()
	if !found {
		return e.fail(cmd, errs.New(errs.EUNAVAIL, "the eval harness wasn't found; run from inside the repository (sb-models(7), The gate)"))
	}
	suites := make([]string, 0, len(modelgate.CoreSuites))
	for _, s := range modelgate.CoreSuites {
		suites = append(suites, filepath.Join("evals", "suites", s+".yaml"))
	}
	if all {
		for _, g := range []string{"agent-*.yaml", "template-*.yaml"} {
			m, _ := filepath.Glob(filepath.Join(root, "evals", "suites", g))
			sort.Strings(m)
			for _, f := range m {
				rel, _ := filepath.Rel(root, f)
				suites = append(suites, rel)
			}
		}
	}
	release := "rel_" + version.Version
	failed := 0
	type result struct {
		Route, Provider, Model string
		Passed                 bool
		Cases, Failed          int
	}
	var results []result
	for _, r := range routes {
		spec, key, err := wire.GateSpec(context.Background(), r)
		if err != nil {
			return e.fail(cmd, errs.New(errs.EINVAL, "%v", err))
		}
		dir, err := os.MkdirTemp("", "sb-gate-")
		if err != nil {
			return e.fail(cmd, errs.New(errs.EUNAVAIL, "%v", err))
		}
		var env []string
		if key != "" {
			env = append(env, "SB_GATE_MODEL_KEY="+key)
		}
		fmt.Fprintf(e.err, "%s: gating %s (%s %s) on %d suites; this asks the model every case three times\n", cmd, r.Name, r.Cfg.Model.Provider, r.Cfg.Model.ID, len(suites))
		runArgs := append([]string{"run"}, suites...)
		runArgs = append(runArgs, "--model", spec, "--results", dir, "--release", "rel_gate")
		out, runErr := gateRunner(root, env, runArgs...)
		cases, bad := countCases(out)
		passed := runErr == nil
		if passed {
			if gout, gerr := gateRunner(root, nil, "gate", filepath.Join(dir, "rel_gate")); gerr != nil {
				passed = false
				out += gout
			}
		}
		_ = os.RemoveAll(dir)
		var x *exec.ExitError
		if runErr != nil && !errors.As(runErr, &x) {
			return e.fail(cmd, errs.New(errs.EUNAVAIL, "%s isn't available: %v", pythonBin(), runErr))
		}
		names := append([]string(nil), modelgate.CoreSuites...)
		if all {
			names = append(names, "agents", "templates")
		}
		rec := modelgate.Record{Provider: r.Cfg.Model.Provider, Model: r.Cfg.Model.ID, Release: release, Passed: passed,
			At: time.Now().UTC(), Suites: names, Cases: cases, Failed: bad}
		if r.Cfg.Model.Provider != "extractive" {
			if err := modelgate.Write(cfg.State, rec); err != nil {
				return e.fail(cmd, errs.New(errs.EINVAL, "can't write the gate record: %v", err))
			}
		}
		if !passed {
			failed++
			if !e.g.JSON {
				fmt.Fprint(e.out, failedLines(out))
			}
		}
		results = append(results, result{r.Name, rec.Provider, rec.Model, passed, cases, bad})
	}
	if e.g.JSON {
		e.json(map[string]any{"release": release, "models": results})
	} else {
		for _, r := range results {
			verdict := "passed"
			if !r.Passed {
				verdict = "FAILED"
			}
			fmt.Fprintf(e.out, "%s: %s %s %s the gate for %s (%d cases, %d failed)\n", r.Route, r.Provider, r.Model, verdict, release, r.Cases, r.Failed)
		}
	}
	if failed > 0 {
		fmt.Fprintf(e.err, "%s: %d model(s) failed the gate and won't answer (LAW-49) [EEVAL]\n", cmd, failed)
		return errs.Exit(errs.New(errs.EEVAL, "model gate"))
	}
	return 0
}

// countCases counts the harness's case lines, and the failures among them.
func countCases(out string) (cases, failed int) {
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 || f[0] == "suite" || f[1] == "score" {
			continue
		}
		// A case id as long as its column runs into the result: home-people-001FAIL.
		result := f[1]
		if len(f) > 2 && (f[2] == "pass" || f[2] == "FAIL") {
			result = f[2]
		}
		switch {
		case result == "pass" || strings.HasSuffix(result, "pass"):
			cases++
		case result == "FAIL" || strings.HasSuffix(result, "FAIL"):
			cases++
			failed++
		}
	}
	return cases, failed
}

// failedLines are the harness's failing lines, case ids and checks only.
func failedLines(out string) string {
	var b strings.Builder
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "FAIL") {
			b.WriteString("  " + l + "\n")
		}
	}
	return b.String()
}
