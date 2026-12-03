// Package sampledocs is the sample space (sb-onboarding(7), The sample space; SB-9503): the
// synthetic company's documents, indexed apart from the company's own so a real cell has
// something to ask about before its first sync drains. Every cite says Sample, and nothing
// in it ever reaches a company answer (LAW-50 proposed).
package sampledocs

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

// Kind is the sample space's connector kind; Prefix starts every sample document's title.
const (
	Kind   = "sample"
	Prefix = "Sample: "
)

// Doc is one sample document.
type Doc struct {
	Path, Title, Text string
}

// Docs reads every .md file under root in fsys, by path.
func Docs(fsys fs.FS, root string) ([]Doc, error) {
	var out []Doc
	err := fs.WalkDir(fsys, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(p) != ".md" {
			return err
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(p, root+"/")
		title := strings.TrimSuffix(path.Base(rel), ".md")
		for _, line := range strings.Split(string(b), "\n") {
			if h, ok := strings.CutPrefix(line, "# "); ok {
				title = strings.TrimSpace(h)
				break
			}
		}
		out = append(out, Doc{Path: rel, Title: title, Text: string(b)})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("sampledocs: %w", err)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("sampledocs: no documents under %s", root)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// Chunks are docs' chunks for tenant, each titled Sample and labelled public.
func Chunks(docs []Doc, tenant, release string) []ports.Chunk {
	var out []ports.Chunk
	for _, d := range docs {
		text := ingest.Normalise(d.Text)
		rs := []rune(text)
		ref := ports.SourceRef{Kind: Kind, ID: d.Path}
		cite := ingest.Cite(ref, 1)
		for _, sp := range ingest.Chunks(text) {
			out = append(out, ports.Chunk{ID: ingest.ChunkID(tenant, cite, sp), Tenant: tenant, Cite: cite, Kind: Kind, SourceID: d.Path,
				Version: 1, Start: sp.Start, End: sp.End, Text: string(rs[sp.Start:sp.End]), ACLPrefilter: []string{"anyone"}, Release: release,
				Label: "public", Title: Prefix + d.Title, Location: "sample/" + d.Path, Section: ingest.Section(text, sp.Start)})
		}
	}
	return out
}

// Connector is the sample space's connector: it allows every sample document to whoever may
// ask the sample space, and nothing else.
type Connector struct{}

var _ ports.Connector = Connector{}

// APIVersion implements ports.Connector.
func (Connector) APIVersion() int { return 1 }

// Fetch implements ports.Connector: the sample is loaded whole, never fetched.
func (Connector) Fetch(context.Context, ports.SourceRef) (ports.Document, error) {
	return ports.Document{}, fmt.Errorf("sampledocs: documents are loaded whole")
}

// ACL implements ports.Connector: allow for a sample document, Unknown for anything else.
func (Connector) ACL(_ context.Context, _ ports.UserRef, refs []ports.SourceRef) ([]ports.Verdict, error) {
	out := make([]ports.Verdict, len(refs))
	for i, r := range refs {
		if r.Kind == Kind && strings.HasSuffix(r.ID, ".md") {
			out[i] = ports.VerdictAllow
		}
	}
	return out, nil
}

// Changes implements ports.Connector: none.
func (Connector) Changes(context.Context, ports.Cursor) (ports.ChangeSet, ports.Cursor, error) {
	return ports.ChangeSet{}, "", nil
}

// Act implements ports.Connector: the sample acts on nothing.
func (Connector) Act(context.Context, ports.Action, ports.IdempotencyKey) (ports.Receipt, error) {
	return ports.Receipt{}, fmt.Errorf("sampledocs: the sample space acts on nothing")
}
