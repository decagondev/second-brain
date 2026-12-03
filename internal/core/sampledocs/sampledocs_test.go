package sampledocs

import (
	"context"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"example.com/second-brain/internal/core/ports"
)

func TestTheSampleCompanyLoadsAsSample(t *testing.T) {
	docs, err := Docs(os.DirFS("../../../examples/local"), "share")
	if err != nil || len(docs) < 20 {
		t.Fatalf("%d %v", len(docs), err)
	}
	for _, d := range docs {
		if strings.HasSuffix(d.Path, ".acl") || strings.HasPrefix(d.Path, "share/") {
			t.Fatalf("%+v", d.Path)
		}
	}
	cs := Chunks(docs, "acme-logistics", "rel_x")
	if len(cs) < len(docs) {
		t.Fatalf("%d chunks", len(cs))
	}
	for _, c := range cs {
		if c.Kind != Kind || !strings.HasPrefix(c.Title, Prefix) || c.Label != "public" || !strings.HasPrefix(c.Cite, "sample:") || c.Tenant != "acme-logistics" {
			t.Fatalf("%+v", c)
		}
	}
	if _, err := Docs(fstest.MapFS{"x/a.txt": {Data: []byte("x")}}, "x"); err == nil {
		t.Fatal("an empty sample loaded")
	}
	if _, err := Docs(fstest.MapFS{}, "nowhere"); err == nil {
		t.Fatal("a missing root loaded")
	}
	d, _ := Docs(fstest.MapFS{"x/untitled.md": {Data: []byte("no heading")}}, "x")
	if d[0].Title != "untitled" {
		t.Fatal(d)
	}
}

func TestTheConnectorAllowsOnlySampleDocuments(t *testing.T) {
	c := Connector{}
	v, _ := c.ACL(context.Background(), ports.UserRef{}, []ports.SourceRef{{Kind: Kind, ID: "operations/depot-hours.md"}, {Kind: "docs", ID: "a.md"}, {Kind: Kind, ID: "x"}})
	if v[0] != ports.VerdictAllow || v[1] == ports.VerdictAllow || v[2] == ports.VerdictAllow {
		t.Fatal(v)
	}
	if c.APIVersion() != 1 {
		t.Fatal()
	}
	if _, err := c.Fetch(context.Background(), ports.SourceRef{}); err == nil {
		t.Fatal()
	}
	if _, _, err := c.Changes(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Act(context.Background(), ports.Action{}, ""); err == nil {
		t.Fatal()
	}
}
