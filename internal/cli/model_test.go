package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"example.com/second-brain/internal/adapters/model/ollama/ollamatest"
	"example.com/second-brain/internal/core/modelgate"
	"example.com/second-brain/internal/version"
)

// SB-9107: sb model check finds what's wrong with each route's model, and sb model gate
// writes the record the cell reads before the model may answer (LAW-49 proposed).
func TestModelCheckAndGate(t *testing.T) {
	f := ollamatest.New(`{"ok":true}`)
	defer f.Close()
	dir := t.TempDir()
	state := filepath.Join(dir, "state")
	cfg := filepath.Join(dir, "cell.json")
	write := func(model string) {
		body := strings.Replace(strings.ReplaceAll(goodConfig, "VAULT", dir), `"model": { "provider": "extractive" },`, `"model": `+model+`,`, 1)
		body = strings.Replace(body, `"state": "/var/lib/sb/state"`, `"state": "`+state+`"`, 1)
		if err := os.WriteFile(cfg, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{ "provider": "ollama", "base": "` + f.URL + `/v1", "id": "glm-5.2:cloud", "price": { "stated": true },
	  "fallback": { "provider": "ollama", "base": "` + f.URL + `/v1", "id": "qwen3:4b", "price": { "stated": true } } }`)

	code, out, errOut := run("--json", "model", "check", "--config", cfg)
	var got struct{ Models []map[string]any }
	if err := json.Unmarshal([]byte(out), &got); err != nil || len(got.Models) != 2 {
		t.Fatalf("check: %d %q %q", code, out, errOut)
	}
	main, fb := got.Models[0], got.Models[1]
	if code == 0 || main["key"] != "none needed" || main["present"] != "yes" || main["json"] != "yes" || main["answers"] != true ||
		!strings.Contains(main["where"].(string), "Ollama's servers") || !strings.Contains(main["gate"].(string), "not gated") {
		t.Fatalf("main: %d %v", code, main)
	}
	if fb["route"] != "fallback" || fb["present"] != "no: ollama pull qwen3:4b" {
		t.Fatalf("fallback: %v", fb)
	}

	// The gate: the harness passes, the record names this release.
	var ran []string
	orig := gateRunner
	t.Cleanup(func() { gateRunner = orig })
	gateRunner = func(root string, env []string, args ...string) (string, error) {
		ran = append(ran, strings.Join(args, " ")+" | "+strings.Join(env, " "))
		if args[0] == "run" {
			return "suite                     case          result\npermission                perm-001      pass\ncitation                  cite-001      pass\n", nil
		}
		return "", nil
	}
	code, out, errOut = run("model", "gate", "--config", cfg, "--route", "main")
	if code != 0 || !strings.Contains(out, "passed the gate") {
		t.Fatalf("gate: %d %q %q", code, out, errOut)
	}
	if len(ran) != 2 || !strings.Contains(ran[0], "--model provider=ollama@"+f.URL+"/v1#glm-5.2:cloud") || !strings.Contains(ran[0], "evals/suites/citation.yaml") {
		t.Fatalf("harness: %v", ran)
	}
	if !modelgate.Passed(state, "ollama", "glm-5.2:cloud", "rel_"+version.Version) {
		t.Fatal("no passing record")
	}
	r, _, _ := modelgate.Read(state, "ollama", "glm-5.2:cloud")
	if r.Cases != 2 || r.Failed != 0 {
		t.Fatalf("record %+v", r)
	}
	if code, _, _ := run("model", "check", "--config", cfg, "--route", "main"); code != 0 {
		t.Fatal("a gated, working model still fails its check")
	}
	// A failing harness writes a failing record.
	gateRunner = func(root string, env []string, args ...string) (string, error) {
		return "citation                  cite-002      FAIL  cites: none\n", &exec.ExitError{}
	}
	if code, _, _ := run("model", "gate", "--config", cfg, "--route", "main"); code == 0 {
		t.Fatal("a failed gate exited 0")
	}
	if modelgate.Passed(state, "ollama", "glm-5.2:cloud", "rel_"+version.Version) {
		t.Fatal("a failed gate left the model passing")
	}
}

func TestCountCases(t *testing.T) {
	out := `suite                     case          result
permission                perm-001      pass
space-leak                home-people-001FAIL  cites_any: x
citation                  score         0.743 (min 0.92) FAIL
`
	if c, f := countCases(out); c != 2 || f != 1 {
		t.Fatalf("%d %d", c, f)
	}
}
