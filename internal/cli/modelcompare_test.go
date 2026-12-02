package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"example.com/second-brain/internal/adapters/model/ollama/ollamatest"
)

// SB-9302: two models side by side on the gate's suites, the report counts and case ids
// only. SB-9305: rotate reads each key again and says its source.
func TestModelCompareAndRotate(t *testing.T) {
	f := ollamatest.New(`{"ok":true}`)
	defer f.Close()
	dir := t.TempDir()
	state := filepath.Join(dir, "state")
	cfg := filepath.Join(dir, "cell.json")
	body := strings.Replace(strings.ReplaceAll(goodConfig, "VAULT", dir), `"model": { "provider": "extractive" },`,
		`"model": { "provider": "ollama", "base": "`+f.URL+`/v1", "id": "glm-5.2:cloud", "price": { "stated": true } },`, 1)
	body = strings.Replace(body, `"state": "/var/lib/sb/state"`, `"state": "`+state+`"`, 1)
	if err := os.WriteFile(cfg, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	orig := gateRunner
	t.Cleanup(func() { gateRunner = orig })
	gateRunner = func(root string, env []string, args ...string) (string, error) {
		if args[0] != "run" {
			return "", nil
		}
		if strings.Contains(strings.Join(args, " "), "llama3.1:8b") {
			return "citation                  cite-001      pass\ncitation                  cite-002      FAIL  cites: none\n", &exec.ExitError{}
		}
		return "citation                  cite-001      pass\ncitation                  cite-002      pass\n", nil
	}
	code, out, errOut := run("--json", "model", "compare", "--config", cfg, "main", "ollama/llama3.1:8b")
	var rep struct {
		A, B struct {
			Model    string
			Failed   int
			Failures []string
			Passed   bool `json:"passed_gate"`
		}
	}
	if err := json.Unmarshal([]byte(out), &rep); code != 0 || err != nil {
		t.Fatalf("compare: %d %q %q", code, out, errOut)
	}
	if rep.A.Model != "glm-5.2:cloud" || !rep.A.Passed || rep.B.Model != "llama3.1:8b" || rep.B.Passed || rep.B.Failed != 1 || rep.B.Failures[0] != "citation/cite-002" {
		t.Fatalf("report %+v", rep)
	}
	kept, _ := filepath.Glob(filepath.Join(state, "models", "compare", "*.json"))
	if len(kept) != 1 {
		t.Fatalf("reports kept: %v", kept)
	}
	b, _ := os.ReadFile(kept[0])
	if strings.Contains(string(b), "claims") || strings.Contains(string(b), "answer") {
		t.Fatalf("the report holds answers: %s", b)
	}
	// Rotate: Ollama needs no key; the model answers.
	code, out, _ = run("--json", "model", "rotate", "--config", cfg)
	if code != 0 || !strings.Contains(out, `"key":"none"`) || !strings.Contains(out, `"works":true`) {
		t.Fatalf("rotate: %d %s", code, out)
	}
}
