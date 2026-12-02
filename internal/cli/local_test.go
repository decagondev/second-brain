package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"example.com/second-brain/internal/adapters/model/ollama/ollamatest"
)

func fakeProbes(f *ollamatest.Fake, fail map[string]bool) localProbes {
	return localProbes{
		run: func(name string, args ...string) (string, error) {
			switch {
			case name == "psql" && fail["postgres"] && strings.Contains(strings.Join(args, " "), "select 1"):
				return "connection refused", errors.New("exit 2")
			case name == "psql" && strings.Contains(strings.Join(args, " "), "vector"):
				if fail["pgvector"] {
					return "0\n", nil
				}
				return "1\n", nil
			case name == "psql":
				return "1\n", nil
			case name == "go":
				if fail["go"] {
					return "go version go1.22.4 linux/amd64", nil
				}
				return "go version go1.24.3 linux/amd64", nil
			case name == "node":
				return "v22.11.0", nil
			}
			return "", errors.New("not found")
		},
		readFile: func(p string) ([]byte, error) {
			if fail["wsl"] {
				return []byte("Linux version 6.6.87.2-microsoft-standard-WSL2"), nil
			}
			return []byte("Linux version 6.8.0-generic"), nil
		},
		listen: func(addr string) error {
			if fail["port"] && strings.HasSuffix(addr, ":8080") {
				return errors.New("address already in use")
			}
			return nil
		},
		http:      f.Client(),
		freeBytes: func(string) (int64, error) { return 50 << 30, nil },
	}
}

// SB-9202: a healthy machine passes every check; each failure names its fix and a section
// of the local runbook.
func TestDoctor(t *testing.T) {
	f := ollamatest.New("ok")
	defer f.Close()
	o := DoctorOptions{Ollama: f.URL, DSN: "postgres:///sb_local?host=/var/run/postgresql", Provider: "ollama", Model: "glm-5.2:cloud", Embed: "nomic-embed-text", Port: 8080}
	for _, x := range Doctor(context.Background(), o, fakeProbes(f, nil)) {
		if !x.OK {
			t.Errorf("healthy machine: %+v", x)
		}
	}
	for name, tc := range map[string]struct {
		fail   map[string]bool
		o      func(DoctorOptions) DoctorOptions
		anchor string
	}{
		"model not pulled": {nil, func(o DoctorOptions) DoctorOptions { o.Model = "qwen3:4b"; return o }, "pull-the-models"},
		"cloud offline":    {nil, func(o DoctorOptions) DoctorOptions { o.Offline = true; return o }, "offline"},
		"ollama from wsl":  {map[string]bool{"wsl": true}, func(o DoctorOptions) DoctorOptions { o.Ollama = "http://127.0.0.1:1"; return o }, "ollama-from-wsl"},
		"no ollama":        {nil, func(o DoctorOptions) DoctorOptions { o.Ollama = "http://127.0.0.1:1"; return o }, "install-ollama"},
		"no pgvector":      {map[string]bool{"pgvector": true}, nil, "install-pgvector"},
		"no postgres":      {map[string]bool{"postgres": true}, nil, "install-postgres"},
		"port taken":       {map[string]bool{"port": true}, nil, "ports-in-use"},
		"old go":           {map[string]bool{"go": true}, nil, "install-go"},
		"hosted no key":    {nil, func(o DoctorOptions) DoctorOptions { o.Provider, o.Embed = "xai", ""; return o }, "switch-provider"},
	} {
		oo := o
		if tc.o != nil {
			oo = tc.o(o)
		}
		if name == "hosted no key" {
			t.Setenv("XAI_API_KEY", "")
		}
		var anchors []string
		for _, x := range Doctor(context.Background(), oo, fakeProbes(f, tc.fail)) {
			if !x.OK {
				anchors = append(anchors, x.Anchor)
				if x.Fix == "" {
					t.Errorf("%s: %s failed with no fix", name, x.Check)
				}
			}
		}
		if !strings.Contains(strings.Join(anchors, " "), tc.anchor) {
			t.Errorf("%s: anchors %v, want %s", name, anchors, tc.anchor)
		}
	}
}

// SB-9202: every fix the doctor can name is a section of the local runbook.
func TestEveryLocalFixIsInTheRunbook(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", Runbook))
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^#{2,3} (.+)$`).FindAllStringSubmatch(string(b), -1) {
		slug := strings.Trim(regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(m[1]), "-"), "-")
		have[slug] = true
	}
	for _, a := range DoctorFixes {
		if !have[a] {
			t.Errorf("the doctor points at %s#%s, which isn't there", Runbook, a)
		}
	}
	src, _ := os.ReadFile("local.go")
	for _, m := range regexp.MustCompile(`, "([a-z-]+)"\)`).FindAllStringSubmatch(string(src), -1) {
		found := false
		for _, a := range DoctorFixes {
			found = found || a == m[1]
		}
		if !found && strings.Contains(m[1], "-") {
			t.Errorf("the doctor names %q, missing from DoctorFixes", m[1])
		}
	}
}
