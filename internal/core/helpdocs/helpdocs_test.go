package helpdocs

import (
	"context"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"example.com/second-brain/internal/core/ports"
)

func TestTheManualIsTheHelpSpace(t *testing.T) {
	pages, err := Pages(os.DirFS("../../../manual"))
	if err != nil || len(pages) < 30 {
		t.Fatalf("pages: %d %v", len(pages), err)
	}
	member := Chunks(pages, Member, "t1", "rel_1")
	admin := Chunks(pages, Admin, "t1", "rel_1")
	if len(member) == 0 || len(admin) <= len(member) {
		t.Fatalf("member %d, admin %d chunks", len(member), len(admin))
	}
	for _, c := range member {
		if AudienceOf(c.SourceID) != Member || c.Kind != Kind || !strings.HasPrefix(c.Cite, "help:sb") || c.Tenant != "t1" {
			t.Fatalf("a member chunk: %+v", c)
		}
	}
	for page := range MemberPages {
		found := false
		for _, p := range pages {
			found = found || p.Name == page
		}
		if !found {
			t.Errorf("%s is a member page the manual doesn't have", page)
		}
	}
}

func TestPagesAndFrontMatter(t *testing.T) {
	fsys := fstest.MapFS{"sb-x.1.md": {Data: []byte("---\ntitle: \"sb-x(1)\"\n---\n\n# sb-x\n\n## NAME\n\nx\n")}, "README.md": {Data: []byte("readme")},
		"sb-y.7.md": {Data: []byte("# no front matter\n")}}
	pages, err := Pages(fsys)
	if err != nil || len(pages) != 2 || pages[0].Title != "sb-x(1)" || pages[1].Title != "sb-y.7" || strings.Contains(pages[0].Text, "title:") {
		t.Fatalf("%+v %v", pages, err)
	}
	if _, err := Pages(fstest.MapFS{"README.md": {Data: []byte("x")}}); err == nil {
		t.Fatal("no pages")
	}
}

func TestConnectorAllowsHelpPagesOnly(t *testing.T) {
	c := Connector{}
	vs, err := c.ACL(context.Background(), ports.UserRef{}, []ports.SourceRef{{Kind: Kind, ID: "sb-ask.3"}, {Kind: "docs", ID: "sb-ask.3"}, {Kind: Kind, ID: "x"}})
	if err != nil || vs[0] != ports.VerdictAllow || vs[1] != ports.VerdictUnknown || vs[2] != ports.VerdictUnknown {
		t.Fatalf("%v %v", vs, err)
	}
	if c.APIVersion() != 1 {
		t.Fatal("api version")
	}
	if _, err := c.Fetch(context.Background(), ports.SourceRef{}); err == nil {
		t.Fatal("fetch")
	}
	if _, err := c.Act(context.Background(), ports.Action{}, ""); err == nil {
		t.Fatal("act")
	}
	if _, _, err := c.Changes(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
}
