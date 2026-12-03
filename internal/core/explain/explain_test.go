package explain

import (
	"strings"
	"testing"
)

const page = "## FIELDS\n\n| Key | Type | Required | What |\n|---|---|---|---|\n| `model.region` | string | no | Where calls may go |\n| `mcp` | bool | no | Serves MCP |\n| `help.title`, `help.spaces` | string, list | no | The help page |\n| not a key | x |\n\n## EXAMPLES\n\n```json\n  \"mcp\": true,\n```\n"

func TestRowsFindAndExamples(t *testing.T) {
	rows := Rows("sb-cell.5.md", []byte(page))
	if len(rows) != 4 || rows[3].Key != "help.spaces" || rows[0].Key != "model.region" || rows[0].Cells[2] != "Where calls may go" {
		t.Fatalf("%+v", rows)
	}
	if r, ok := Find(rows, "mcp"); !ok || r.Example != `"mcp": true,` {
		t.Fatalf("%+v", r)
	}
	if r, ok := Find(rows, "region"); !ok || r.Key != "model.region" {
		t.Fatalf("a leaf finds its row: %+v", r)
	}
	if _, ok := Find(rows, "nothing"); ok {
		t.Fatal("found nothing")
	}
}

func TestDidYouMean(t *testing.T) {
	keys := []string{"model", "manifest", "mcp", "base_url", "retention_days"}
	for word, want := range map[string]string{"modl": "model", "baseurl": "base_url", "retention-days": "retention_days", "zzzzzz": "", "model": "", "mpc": "mcp"} {
		if got := DidYouMean(word, keys); got != want {
			t.Errorf("%s: %q, want %q", word, got, want)
		}
	}
}

func TestPosition(t *testing.T) {
	src := []byte("{\n  \"a\": 1,\n  \"modl\": 2\n}")
	off := int64(strings.Index(string(src), `"modl"`))
	if l, c := Position(src, off); l != 3 || c != 3 {
		t.Fatalf("%d:%d", l, c)
	}
	if l, c := Position(src, -1); l != 1 || c != 1 {
		t.Fatalf("%d:%d", l, c)
	}
	if l, _ := Position(src, 999); l != 4 {
		t.Fatal(l)
	}
}
