package connguide

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// sections reads a Markdown file's sections by their GitHub-style anchor.
func sections(t *testing.T, path string, level string) map[string]string {
	t.Helper()
	b, err := os.ReadFile("../../../" + path)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	cur := ""
	slug := regexp.MustCompile(`[^a-z0-9]+`)
	for _, line := range strings.Split(string(b), "\n") {
		if h, ok := strings.CutPrefix(line, level+" "); ok {
			h = regexp.MustCompile(`\s*\((SB|ADR)-[^)]*\)`).ReplaceAllString(h, "")
			cur = strings.Trim(slug.ReplaceAllString(strings.ToLower(h), "-"), "-")
			continue
		}
		if cur != "" {
			out[cur] += line + "\n"
		}
	}
	return out
}

// Every guide points at a real section, and every scope it asks for is named there or in
// its runbook section: the guide can't ask for more than the documentation does.
func TestEveryGuideIsHeldToItsDocumentation(t *testing.T) {
	man := sections(t, "manual/"+Manual, "###")
	books := map[string]map[string]string{}
	vendors := map[string]bool{}
	for _, g := range All() {
		if vendors[g.Vendor] {
			t.Fatalf("%s twice", g.Vendor)
		}
		vendors[g.Vendor] = true
		_, a, _ := strings.Cut(g.Manual, "#")
		text, ok := man[a]
		if !ok {
			t.Fatalf("%s: no section %s", g.Vendor, g.Manual)
		}
		if g.Runbook != "" {
			file, sec, _ := strings.Cut(g.Runbook, "#")
			if books[file] == nil {
				books[file] = sections(t, file, "##")
			}
			if sec != "" {
				if _, ok := books[file][sec]; !ok {
					t.Fatalf("%s: no runbook section %s", g.Vendor, g.Runbook)
				}
				text += books[file][sec]
			}
		}
		for _, s := range g.Scopes {
			if !strings.Contains(text, s) {
				t.Errorf("%s asks for %q, which its documentation doesn't name", g.Vendor, s)
			}
			for _, w := range []string{"write", "admin", ":create", "full"} {
				if strings.Contains(strings.ToLower(s), w) {
					t.Errorf("%s asks for a scope that can write: %s", g.Vendor, s)
				}
			}
		}
		if g.Vault != "" && !strings.Contains(text, strings.TrimPrefix(g.Vault, "vault://tenants/TENANT/")) {
			t.Errorf("%s: its vault path %s isn't in its documentation", g.Vendor, g.Vault)
		}
		for _, f := range g.Fields {
			if !strings.Contains(text, f) {
				t.Errorf("%s: field %s isn't in its documentation", g.Vendor, f)
			}
		}
		if len(g.Steps) == 0 || g.Kind == "" {
			t.Errorf("%s has no steps or kind", g.Vendor)
		}
	}
}

func TestForAndOf(t *testing.T) {
	g, ok := For("slack", "acme-logistics")
	if !ok || g.Vault != "vault://tenants/acme-logistics/connectors/chat" {
		t.Fatalf("%+v", g)
	}
	if _, ok := For("nobody", "x"); ok {
		t.Fatal("an unknown vendor has a guide")
	}
	got := Of(map[string]string{"docs": "folder", "chat": "slack", "crm": "nobody"}, "acme-logistics")
	if len(got) != 2 || got[0].Vendor != "slack" || got[1].Vendor != "folder" {
		t.Fatalf("%+v", got)
	}
}
