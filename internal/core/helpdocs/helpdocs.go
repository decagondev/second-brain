// Package helpdocs is the built-in help space (sb-ask(3), Ask Second Brain about itself;
// SB-9406): the release's own manual, cut into sections and chunks the normal ask path
// retrieves, composes from and checks. It holds no tenant data. Its chunks are kind "help"
// and live in an index of their own, so a company answer can never cite one and a help
// answer can never cite a company document (LAW-50 proposed).
package helpdocs

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"example.com/second-brain/internal/core/ingest"
	"example.com/second-brain/internal/core/ports"
)

// Kind is the help space's connector kind, and Space its name.
const (
	Kind  = "help"
	Space = "help"
)

// Audience of a page: member pages are for everyone; admin pages only for those with the
// operator role.
const (
	Member = "member"
	Admin  = "admin"
)

// MemberPages are the pages written for people who ask and steward; every other page is
// for operators.
var MemberPages = map[string]bool{
	"sb-ask.3": true, "sb-citations.7": true, "sb-spaces.7": true, "sb-space.5": true, "sb-space.1": true,
	"sb-departments.7": true, "sb-agents.7": true, "sb-actions.3": true, "sb-approvals.7": true,
	"sb-permissions.7": true, "sb-errors.7": true, "sb-tour.7": true,
}

// AudienceOf is a page's audience, by name without .md.
func AudienceOf(page string) string {
	if MemberPages[page] {
		return Member
	}
	return Admin
}

// Page is one manual page.
type Page struct {
	Name, Title, Text string
}

// Pages reads every man page in fsys (README and the template left out), sorted.
func Pages(fsys fs.FS) ([]Page, error) {
	names, err := fs.Glob(fsys, "sb*.md")
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	var out []Page
	for _, n := range names {
		b, err := fs.ReadFile(fsys, n)
		if err != nil {
			return nil, err
		}
		name := strings.TrimSuffix(path.Base(n), ".md")
		title, text := frontMatter(string(b))
		if title == "" {
			title = name
		}
		out = append(out, Page{Name: name, Title: title, Text: text})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("helpdocs: no manual pages")
	}
	return out, nil
}

func frontMatter(s string) (title, body string) {
	if !strings.HasPrefix(s, "---\n") {
		return "", s
	}
	end := strings.Index(s[4:], "\n---")
	if end < 0 {
		return "", s
	}
	for _, l := range strings.Split(s[4:4+end], "\n") {
		if v, ok := strings.CutPrefix(l, "title:"); ok {
			title = strings.Trim(strings.TrimSpace(v), `"`)
		}
	}
	return title, strings.TrimLeft(s[4+end+4:], "\n")
}

// Chunks cuts the pages for audience into chunks for tenant at release: every page for
// admin, member pages only for member. Each chunk's prefilter is "anyone", and its source
// is the page, so the help connector's verdict decides it like any other.
func Chunks(pages []Page, audience, tenant, release string) []ports.Chunk {
	var out []ports.Chunk
	for _, p := range pages {
		if audience == Member && AudienceOf(p.Name) != Member {
			continue
		}
		text := ingest.Normalise(p.Text)
		rs := []rune(text)
		ref := ports.SourceRef{Kind: Kind, ID: p.Name}
		cite := ingest.Cite(ref, 1)
		for _, sp := range ingest.Chunks(text) {
			t := string(rs[sp.Start:sp.End])
			out = append(out, ports.Chunk{ID: ingest.ChunkID(tenant, cite, sp), Tenant: tenant, Cite: cite, Kind: Kind, SourceID: p.Name,
				Version: 1, Start: sp.Start, End: sp.End, Text: t, ACLPrefilter: []string{"anyone"}, Release: release,
				Label: "public", Title: p.Title, Location: "manual/" + p.Name + ".md", Section: ingest.Section(text, sp.Start)})
		}
	}
	return out
}

// Connector is the help space's source: every page is readable by everyone who can reach
// the index it is in. It fetches nothing and acts on nothing.
type Connector struct{}

var _ ports.Connector = Connector{}

// APIVersion implements ports.Connector.
func (Connector) APIVersion() int { return 1 }

// Fetch implements ports.Connector: the help space is loaded at start, never fetched.
func (Connector) Fetch(context.Context, ports.SourceRef) (ports.Document, error) {
	return ports.Document{}, fmt.Errorf("helpdocs: pages are loaded at start")
}

// ACL implements ports.Connector: allow for every help page, Unknown for anything else.
func (Connector) ACL(_ context.Context, _ ports.UserRef, refs []ports.SourceRef) ([]ports.Verdict, error) {
	out := make([]ports.Verdict, len(refs))
	for i, r := range refs {
		if r.Kind == Kind && strings.HasPrefix(r.ID, "sb") {
			out[i] = ports.VerdictAllow
		}
	}
	return out, nil
}

// Changes implements ports.Connector: none.
func (Connector) Changes(context.Context, ports.Cursor) (ports.ChangeSet, ports.Cursor, error) {
	return ports.ChangeSet{}, "", nil
}

// Act implements ports.Connector: the help space does nothing.
func (Connector) Act(context.Context, ports.Action, ports.IdempotencyKey) (ports.Receipt, error) {
	return ports.Receipt{}, fmt.Errorf("helpdocs: the help space acts on nothing")
}
