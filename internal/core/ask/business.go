package ask

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/retrieve"
	"example.com/second-brain/internal/core/tenancy"
)

// Business records (sb-departments(7), Run the week, Who does what, Dates and risks;
// SB-6601 to SB-6806): a metric, role, procedure, obligation, vendor, risk or contract is a
// document whose front matter names its type, as a goal is (SB-4101). The brain reads them
// from the source like any document, checks each as the person who looks, and never keeps
// one of its own (rule 21).

// The record types a document's front matter may name.
const (
	RecordMetric     = "metric"
	RecordRole       = "role"
	RecordProcedure  = "procedure"
	RecordObligation = "obligation"
	RecordVendor     = "vendor"
	RecordRisk       = "risk"
	RecordContract   = "contract"
)

// record is one record's latest first chunk, its front matter and the space it was found
// in, by name.
type record struct {
	c     ports.Chunk
	fm    map[string]string
	space string
	key   string // KIND:ID
}

// recordType is the type a first chunk's front matter names, lower case, or "".
func recordType(c ports.Chunk) string {
	if c.Start != 0 {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(frontMatter(c.Text)["type"]))
}

// branchOf is space name and, with branch, the teams under it s is a member of now.
func (x Stewards) branchOf(ctx context.Context, s tenancy.Scope, name string, branch bool) []string {
	out := []string{name}
	if branch && x.Children != nil {
		for _, c := range x.Children(name) {
			if x.member(ctx, s, c) == nil {
				out = append(out, c)
			}
		}
	}
	return out
}

// candidates are the latest first chunks of records of type typ that spaces hold, each
// document once (the first space that holds it), by key. Nothing here is checked: a
// caller shows none of it before Allowed has passed it for the person who looks.
func (x Stewards) candidates(ctx context.Context, spaces []string, typ string) ([]record, error) {
	lk, ok := x.Agent.Index.(ports.DocLookup)
	if !ok {
		return nil, fmt.Errorf("%w: the index can't look up documents", ErrUnavailable)
	}
	var out []record
	seen := map[string]bool{}
	for _, sp := range spaces {
		chunks, err := lk.Docs(ctx, x.Agent.Tenant, ports.DocQuery{Space: SpaceKey(sp)})
		if err != nil {
			return nil, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
		}
		fs := firsts(latest(chunks))
		keys := make([]string, 0, len(fs))
		for k := range fs {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			c := fs[k]
			if seen[k] || recordType(c) != typ {
				continue
			}
			seen[k] = true
			out = append(out, record{c: c, fm: frontMatter(c.Text), space: sp, key: k})
		}
	}
	return out, nil
}

// records are the records of type typ in space name (with branch, and its teams s is a
// member of), each one s may open now through every check a search makes; hidden counts
// the rest, never naming them.
func (x Stewards) records(ctx context.Context, s tenancy.Scope, name, typ string, branch bool) ([]record, int, error) {
	if err := x.member(ctx, s, name); err != nil {
		return nil, 0, err
	}
	cand, err := x.candidates(ctx, x.branchOf(ctx, s, name, branch), typ)
	if err != nil {
		return nil, 0, err
	}
	return x.Agent.allowedRecords(ctx, s, cand)
}

// allowedRecords keeps the records s may open now.
func (a Agent) allowedRecords(ctx context.Context, s tenancy.Scope, cand []record) ([]record, int, error) {
	if len(cand) == 0 {
		return nil, 0, nil
	}
	who, err := a.who(ctx, s)
	if err != nil {
		return nil, 0, err
	}
	chunks := make([]ports.Chunk, len(cand))
	for i, r := range cand {
		chunks[i] = r.c
	}
	res, err := retrieve.Allowed(ctx, s, who, a.Auth, chunks, len(chunks))
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	ok := map[string]bool{}
	for _, c := range res.Context {
		ok[c.Kind+":"+c.SourceID] = true
	}
	var out []record
	for _, r := range cand {
		if ok[r.key] {
			out = append(out, r)
		}
	}
	return out, len(cand) - len(out), nil
}

// openAll reports whether s may open every document of keys (KIND:ID) now: one that isn't
// indexed, or that any check refuses or can't answer, is no (LAW-03).
func (a Agent) openAll(ctx context.Context, s tenancy.Scope, keys []string) (bool, error) {
	if len(keys) == 0 {
		return true, nil
	}
	lk, ok := a.Index.(ports.DocLookup)
	if !ok {
		return false, nil
	}
	refs := make([]ports.SourceRef, 0, len(keys))
	for _, k := range keys {
		kind, id, _ := strings.Cut(k, ":")
		refs = append(refs, ports.SourceRef{Kind: kind, ID: id})
	}
	chunks, err := lk.Docs(ctx, a.Tenant, ports.DocQuery{Refs: refs})
	if err != nil {
		return false, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	fs := firsts(latest(chunks))
	if len(fs) < len(uniq(keys)) {
		return false, nil
	}
	cand := make([]ports.Chunk, 0, len(fs))
	for _, c := range fs {
		cand = append(cand, c)
	}
	sort.Slice(cand, func(i, j int) bool { return cand[i].ID < cand[j].ID })
	who, err := a.who(ctx, s)
	if err != nil {
		return false, err
	}
	res, err := retrieve.Allowed(ctx, s, who, a.Auth, cand, len(cand))
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return len(res.Context) == len(cand), nil
}

func uniq(xs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

// wholeDoc is one record's whole text as s may open it now, front matter and all; ok is
// false when any chunk of it is closed to them or missing.
func (a Agent) wholeDoc(ctx context.Context, s tenancy.Scope, c ports.Chunk) (string, bool, error) {
	chunks, err := a.sheetChunks(ctx, s, c.Cite)
	if err != nil || len(chunks) == 0 {
		return "", false, err
	}
	text, whole := wholeText(chunks)
	return text, whole, nil
}

// listOf is a front matter value read as a comma separated list, each item trimmed.
func listOf(v string) []string {
	var out []string
	for _, x := range strings.Split(strings.Trim(v, "[]"), ",") {
		if x = strings.Trim(strings.TrimSpace(x), `"'`); x != "" {
			out = append(out, x)
		}
	}
	return out
}

// bodyOf is a document's text after its front matter.
func bodyOf(text string) string {
	if i := strings.Index(text, "\n---\n"); i >= 0 && strings.Contains(text[:i+1], "---\n") {
		return text[i+5:]
	}
	return text
}
