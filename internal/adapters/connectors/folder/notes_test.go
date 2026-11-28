package folder

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/second-brain/internal/core/ports"
)

func notePay(text string) []byte {
	return []byte(`{"markdown":"` + text + `","readers":["ann@acme.example"],"owner":"sam@acme.example","label":"internal"}`)
}

// SB-1705: act writes only a note and its ACL file under notes/, never over another note,
// and only with notes enabled.
func TestNotes(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "policy.md"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Open(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	a := ports.Action{Target: "notes/support/qs_1.md", Payload: notePay("# Refunds")}
	if _, err := c.Act(ctx, a, "k"); err == nil || !strings.Contains(err.Error(), "ENOTSUP") {
		t.Fatalf("act without notes: %v", err)
	}
	if err := c.EnableNotes(dir); err != nil {
		t.Fatal(err)
	}
	rc, err := c.Act(ctx, a, "k")
	if err != nil || !strings.HasPrefix(rc.TargetID, "notes/support/qs_1.md@sha256:") {
		t.Fatalf("%+v %v", rc, err)
	}
	acl, _ := os.ReadFile(filepath.Join(dir, "notes", "support", "qs_1.md.acl"))
	if string(acl) != "owner sam@acme.example\nread ann@acme.example\nlabel internal\n" {
		t.Fatalf("acl %q", acl)
	}
	if again, err := c.Act(ctx, a, "k"); err != nil || again != rc {
		t.Fatalf("the same note again: %+v %v", again, err)
	}
	if _, err := c.Act(ctx, ports.Action{Target: a.Target, Payload: notePay("# Other")}, "k2"); err == nil {
		t.Fatal("a note was overwritten")
	}
	for _, bad := range []string{"policy.md", "notes/support/qs_1.txt", "notes/../policy.md", "notes/support/x/qs_1.md", "notes/Support/qs_1.md", "/etc/qs_1.md"} {
		if _, err := c.Act(ctx, ports.Action{Target: bad, Payload: notePay("# x")}, "k3"); err == nil {
			t.Errorf("act wrote %q", bad)
		}
	}
	for _, p := range [][]byte{[]byte(`{"markdown":"x","readers":["not an email"],"owner":"sam@acme.example"}`),
		[]byte(`{"markdown":"x","readers":[],"owner":"sam@acme.example"}`), []byte(`{"markdown":"x","extra":1}`)} {
		if _, err := c.Act(ctx, ports.Action{Target: "notes/support/qs_9.md", Payload: p}, "k4"); err == nil {
			t.Errorf("payload %s was written", p)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "policy.md")); string(b) != "keep" {
		t.Fatal("the rest of the share changed")
	}
	// The note is a document like any other, readable by its readers only.
	vs, err := c.ACL(ctx, ports.UserRef{Email: "ann@acme.example"}, []ports.SourceRef{{Kind: "docs", ID: "notes/support/qs_1.md"}})
	if err != nil || vs[0] != ports.VerdictAllow {
		t.Fatalf("ann on her note: %v %v", vs, err)
	}
	vs, _ = c.ACL(ctx, ports.UserRef{Email: "bob@acme.example"}, []ports.SourceRef{{Kind: "docs", ID: "notes/support/qs_1.md"}})
	if vs[0] != ports.VerdictDeny {
		t.Fatalf("bob on ann's note: %v", vs)
	}
}

// SB-2004: the same note republished to fewer readers narrows its ACL file; never wider,
// never another owner or label.
func TestNoteNarrows(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	c, err := Open(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if err := c.EnableNotes(dir); err != nil {
		t.Fatal(err)
	}
	pay := func(md, owner string, readers ...string) []byte {
		return []byte(`{"markdown":"` + md + `","readers":["` + strings.Join(readers, `","`) + `"],"owner":"` + owner + `","label":"internal"}`)
	}
	target := "notes/support/qs_2.md"
	if _, err := c.Act(ctx, ports.Action{Target: target, Payload: pay("# R", "sam@acme.example", "ann@acme.example", "bob@acme.example")}, "k1"); err != nil {
		t.Fatal(err)
	}
	for name, p := range map[string][]byte{
		"wider":         pay("# R", "sam@acme.example", "ann@acme.example", "bob@acme.example", "eve@acme.example"),
		"swapped":       pay("# R", "sam@acme.example", "eve@acme.example"),
		"another owner": pay("# R", "ann@acme.example", "bob@acme.example"),
		"other text":    pay("# S", "sam@acme.example", "ann@acme.example"),
	} {
		if _, err := c.Act(ctx, ports.Action{Target: target, Payload: p}, ports.IdempotencyKey("k-"+name)); err == nil {
			t.Errorf("%s was written", name)
		}
	}
	rc, err := c.Act(ctx, ports.Action{Target: target, Payload: pay("# R", "sam@acme.example", "ann@acme.example")}, "k2")
	if err != nil || !strings.HasPrefix(rc.TargetID, target+"@sha256:") {
		t.Fatalf("narrowed: %+v %v", rc, err)
	}
	acl, _ := os.ReadFile(filepath.Join(dir, "notes", "support", "qs_2.md.acl"))
	if string(acl) != "owner sam@acme.example\nread ann@acme.example\nlabel internal\n" {
		t.Fatalf("acl %q", acl)
	}
	vs, _ := c.ACL(ctx, ports.UserRef{Email: "bob@acme.example"}, []ports.SourceRef{{Kind: "docs", ID: target}})
	if vs[0] != ports.VerdictDeny {
		t.Fatalf("bob after narrowing: %v", vs)
	}
}

// SB-3403: a note republished with only a new review_by date is rewritten; a different
// text is still never written over it, and its ACL file is untouched.
func TestNoteRedates(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	c, err := Open(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if err := c.EnableNotes(dir); err != nil {
		t.Fatal(err)
	}
	at := "notes/support/qs_2.md"
	if _, err := c.Act(ctx, ports.Action{Target: at, Payload: notePay(`---\nreview_by: 2027-01-01\n---\n# Refunds`)}, "k"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Act(ctx, ports.Action{Target: at, Payload: notePay(`---\nreview_by: 2027-06-01\n---\n# Refunds`)}, "k2"); err != nil {
		t.Fatalf("republish with a new date: %v", err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "notes", "support", "qs_2.md"))
	if string(b) != "---\nreview_by: 2027-06-01\n---\n# Refunds" {
		t.Fatalf("note %q", b)
	}
	if _, err := c.Act(ctx, ports.Action{Target: at, Payload: notePay(`---\nreview_by: 2027-07-01\n---\n# Other`)}, "k3"); err == nil {
		t.Fatal("a different note was written over it")
	}
	if acl, _ := os.ReadFile(filepath.Join(dir, "notes", "support", "qs_2.md.acl")); string(acl) != "owner sam@acme.example\nread ann@acme.example\nlabel internal\n" {
		t.Fatalf("acl %q", acl)
	}
}

// BUG-0033: every folder a note may go in, and nothing outside its space's.
func TestNotePaths(t *testing.T) {
	for p, ok := range map[string]bool{
		"notes/ops/qs_1.md": true, "notes/ops/updates/qs_1.md": true, "notes/ops/goals/qs_1.md": true, "notes/ops/meetings/qs_1.md": true,
		"notes/ops/reviews/qs_1.md": true, "notes/ops/risks/qs_1.md": true, "notes/company/qs_1.md": true,
		"notes/ops/other/qs_1.md": false, "notes/ops/goals/x/qs_1.md": false, "notes/../qs_1.md": false, "notes/ops/qs_1.txt": false,
	} {
		if notePath.MatchString(p) != ok {
			t.Errorf("%s: %v", p, !ok)
		}
	}
}
