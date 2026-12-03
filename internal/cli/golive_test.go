package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/second-brain/internal/core/golive"
)

func TestTenantInitWritesATemplateThatChecks(t *testing.T) {
	if code, out, _ := run("tenant", "templates"); code != 0 || !strings.Contains(out, "regulated") || !strings.Contains(out, "small") {
		t.Fatalf("%d %s", code, out)
	}
	if code, out, _ := run("--json", "tenant", "templates"); code != 0 || !strings.Contains(out, `"services"`) {
		t.Fatalf("%d %s", code, out)
	}
	dir := t.TempDir()
	for _, tpl := range []string{"small", "services", "regulated"} {
		f := filepath.Join(dir, tpl+".yaml")
		if code, out, errOut := run("tenant", "init", f, "--template", tpl); code != 0 {
			t.Fatalf("%s: %d %s %s", tpl, code, out, errOut)
		}
		if code, out, _ := run("tenant", "check", f); code != 0 || !strings.Contains(out, "ok") {
			t.Fatalf("%s: %d %s", tpl, code, out)
		}
		if code, _, _ := run("tenant", "init", f, "--template", tpl); code == 0 {
			t.Fatalf("%s: init overwrote a file", tpl)
		}
	}
	if code, _, _ := run("tenant", "init", filepath.Join(dir, "x.yaml"), "--template", "huge"); code != 2 {
		t.Fatal("an unknown template")
	}
	if code, _, _ := run("tenant", "init", "--template", "small"); code != 2 {
		t.Fatal("no file")
	}
	if code, _, _ := run("tenant", "templates", "extra"); code != 2 {
		t.Fatal("templates takes nothing")
	}
}

func TestOpenFindings(t *testing.T) {
	f := filepath.Join(t.TempDir(), "findings.yaml")
	_ = os.WriteFile(f, []byte("findings:\n  - id: PT-1\n    severity: high\n    status: open\n  - id: PT-2\n    severity: medium\n    status: open\n  - id: PT-3\n    severity: critical\n    status: fixed\n"), 0o600)
	got, err := openFindings(f)
	if err != nil || len(got) != 1 || got[0] != "PT-1" {
		t.Fatal(got, err)
	}
	if _, err := openFindings(filepath.Join(t.TempDir(), "none")); err == nil {
		t.Fatal("a missing register read")
	}
}

// fakeCell answers the setup endpoints as a cell would.
func fakeCell(t *testing.T, ready golive.Verdict, setup golive.Checklist, posts *[]string) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer cp-token" {
			w.WriteHeader(401)
			return
		}
		*posts = append(*posts, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/v1/cell/ready":
			_ = json.NewEncoder(w).Encode(ready)
		case "/v1/cell/setup":
			_ = json.NewEncoder(w).Encode(setup)
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	t.Cleanup(srv.Close)
	t.Setenv("SB_TOKEN", "cp-token")
	return srv.URL
}

func TestSetupReadyAndLive(t *testing.T) {
	var posts []string
	noGo := golive.Verdict{Checks: []golive.Check{{ID: "verify", Evidence: "not run", Fix: "sb-onboarding.7.md#days-1-14-pilot"}}}
	noGo.Blockers = noGo.Checks
	left := golive.Checklist{Steps: []golive.Step{{ID: "model", State: golive.Done, Evidence: "gated"}, {ID: "live", State: golive.Todo, Evidence: "not live", Fix: "x"}}, Done: 1, Next: "live"}
	url := fakeCell(t, noGo, left, &posts)
	dir := t.TempDir()
	t.Chdir(dir)
	if code, out, _ := run("tenant", "setup", "--cell", url); code != 1 || !strings.Contains(out, "next: live") || !strings.Contains(out, "fix: x") {
		t.Fatalf("%d %s", code, out)
	}
	if code, out, _ := run("--json", "tenant", "setup", "--cell", url); code != 1 || !strings.Contains(out, `"next"`) {
		t.Fatalf("%d %s", code, out)
	}
	if code, out, _ := run("tenant", "ready", "--cell", url); code != 1 || !strings.Contains(out, "no-go, 1 blockers") {
		t.Fatalf("%d %s", code, out)
	}
	if code, _, errOut := run("tenant", "live", "--cell", url, "--reason", "now"); code != 1 || !strings.Contains(errOut, "ENOTREADY") {
		t.Fatalf("live on a no-go: %d %s", code, errOut)
	}
	for _, p := range posts {
		if strings.HasPrefix(p, "POST") {
			t.Fatalf("a no-go posted: %v", posts)
		}
	}

	posts = nil
	goV := golive.Verdict{Go: true, Checks: []golive.Check{{ID: "verify", OK: true, Evidence: "passed"}}, Blockers: []golive.Check{}}
	done := golive.Checklist{Steps: []golive.Step{{ID: "live", State: golive.Done}}, Done: 1, Live: true}
	url = fakeCell(t, goV, done, &posts)
	if code, out, _ := run("tenant", "setup", "--cell", url); code != 0 || !strings.Contains(out, "setup: done") {
		t.Fatalf("%d %s", code, out)
	}
	if code, out, _ := run("--json", "tenant", "ready", "--cell", url); code != 0 || !strings.Contains(out, `"go":true`) {
		t.Fatalf("%d %s", code, out)
	}
	_ = os.MkdirAll("security", 0o700)
	_ = os.WriteFile("security/findings.yaml", []byte("findings:\n  - id: PT-9\n    severity: critical\n    status: open\n"), 0o600)
	if code, out, _ := run("tenant", "ready", "--cell", url); code != 1 || !strings.Contains(out, "PT-9") {
		t.Fatalf("an open critical finding: %d %s", code, out)
	}
	ok := filepath.Join(dir, "ok.yaml")
	_ = os.WriteFile(ok, []byte("findings: []\n"), 0o600)
	if code, _, errOut := run("tenant", "live", "--cell", url, "--findings", ok); code != 2 || !strings.Contains(errOut, "--reason") {
		t.Fatalf("live without a reason: %d %s", code, errOut)
	}
	if code, out, _ := run("tenant", "live", "--cell", url, "--findings", ok, "--reason", "Gate 1 passed"); code != 0 || !strings.Contains(out, "live:") {
		t.Fatalf("%d %s", code, out)
	}
	if code, _, _ := run("--json", "tenant", "live", "--cell", url, "--findings", ok, "--reason", "again"); code != 0 {
		t.Fatal("json live")
	}
	if code, _, _ := run("tenant", "ready", "--cell", url, "--findings", filepath.Join(dir, "none")); code != 2 {
		t.Fatal("an unreadable register")
	}
	if code, out, _ := run("space", "add-sample", "--cell", url); code != 0 || !strings.Contains(out, "loaded") {
		t.Fatalf("%d %s", code, out)
	}
	if code, out, _ := run("--json", "space", "remove-sample", "--cell", url); code != 0 || !strings.Contains(out, "false") {
		t.Fatalf("%d %s", code, out)
	}
	want := []string{"POST /v1/cell/go-live", "POST /v1/cell/sample", "DELETE /v1/cell/sample"}
	for _, w := range want {
		if !strings.Contains(strings.Join(posts, ","), w) {
			t.Fatalf("%s not called: %v", w, posts)
		}
	}
	if code, _, _ := run("tenant", "setup", "--bogus"); code != 2 {
		t.Fatal("a bad flag")
	}
	if code, _, _ := run("space", "add-sample"); code == 0 {
		t.Fatal("no cell")
	}
}

func TestConfigExplain(t *testing.T) {
	for key, want := range map[string]string{"model.region": "sb-cell(5)", "retention_days": "sb-tenant(5)", "mcp": "MCP"} {
		if code, out, _ := run("config", "explain", key); code != 0 || !strings.Contains(out, want) {
			t.Fatalf("%s: %d %s", key, code, out)
		}
	}
	if code, out, _ := run("--json", "config", "explain", "pilot_group"); code != 0 || !strings.Contains(out, `"rows"`) {
		t.Fatalf("%d %s", code, out)
	}
	if code, _, errOut := run("config", "explain", "retension_days"); code != 2 || !strings.Contains(errOut, "did you mean retention_days") {
		t.Fatalf("%d %s", code, errOut)
	}
	if code, _, _ := run("config", "explain", "zzqqxxyy"); code != 2 {
		t.Fatal("an unknown key")
	}
	if code, _, _ := run("config", "explain"); code != 2 {
		t.Fatal("no key")
	}
}
