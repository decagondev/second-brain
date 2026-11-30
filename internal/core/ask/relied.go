package ask

import (
	"context"
	"fmt"
	"strings"
	"time"

	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// Every act shows what it relied on (LAW-43; sb-agents(7), Agents that know the company;
// SB-7903, SB-7904): an agent's act carries, filled by code, the procedure, rule, precedent
// or decision it acted from, each with its version; its receipt shows them, checked again
// as whoever reads it. An act with none, or relying on one that is stale (past its review
// date, superseded, retired, changed or gone), never runs within a grant: it waits for its
// person's tap, and the stale source's owner is told once.

// The kinds of source an act may rely on.
var reliedKinds = map[string]bool{RecordProcedure: true, "rule": true, "precedent": true, "decision": true}

// Relied is one source an act relied on.
type Relied struct {
	Cite  string `json:"cite"` // KIND:ID@VERSION
	Kind  string `json:"kind"`
	Owner string `json:"owner,omitempty"`
	Stale string `json:"stale,omitempty"`
}

// staleIn says whether any of rs is stale.
func staleIn(rs []Relied) bool {
	for _, r := range rs {
		if r.Stale != "" {
			return true
		}
	}
	return false
}

// WhyNothingToGoOn is an act that relied on no procedure, rule, precedent or decision.
const WhyNothingToGoOn = "nothing to go on: it cites no procedure, rule, precedent or decision"

// ReliedOK says whether an act relying on rs may run within a grant (LAW-43): it relied on
// at least one source, and none of them is stale. Pure, so the law tests it directly.
func ReliedOK(rs []Relied) (bool, string) {
	if len(rs) == 0 {
		return false, WhyNothingToGoOn
	}
	for _, r := range rs {
		if r.Stale != "" {
			return false, "a source it relied on is stale: " + r.Stale
		}
	}
	return true, ""
}

// UnderGrant says whether an act runs within its grant: a grant covers it, its level is 2,
// the checker passed and what it relied on is fit (LAW-39, LAW-43).
func UnderGrant(level int, granted, checked bool, rs []Relied) bool {
	ok, _ := ReliedOK(rs)
	return granted && level >= 2 && checked && ok
}

// reliedOn is what an act for item w with cites relied on: the procedure the item runs,
// the precedent it followed, and every cited procedure, rule, precedent or decision, each
// at the version the index has now and checked for staleness in the item's space.
func (x Stewards) reliedOn(ctx context.Context, w WorkItem, cites []string) ([]Relied, error) {
	lk, ok := x.Agent.Index.(ports.DocLookup)
	if !ok {
		return nil, nil
	}
	want := []string{}
	if w.Procedure != "" {
		want = append(want, docKey(w.Procedure))
	}
	if w.Precedent != "" {
		want = append(want, docKey(w.Precedent))
	}
	cited := map[string]int{}
	for _, c := range cites {
		k := docKey(c)
		cited[k] = versionOf(c)
		want = append(want, k)
	}
	if len(want) == 0 {
		return nil, nil
	}
	refs := []ports.SourceRef{}
	seen := map[string]bool{}
	for _, k := range want {
		if seen[k] {
			continue
		}
		seen[k] = true
		kind, id, _ := strings.Cut(k, ":")
		refs = append(refs, ports.SourceRef{Kind: kind, ID: id})
	}
	chunks, err := lk.Docs(ctx, x.Agent.Tenant, ports.DocQuery{Refs: refs})
	if err != nil {
		return nil, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	fs := firsts(latest(chunks))
	supers, err := x.supersededIn(ctx, w.Space)
	if err != nil {
		return nil, err
	}
	retired := map[string]bool{}
	if x.Agent.Retired != nil {
		rs, err := x.Agent.Retired.Retirements(ctx, x.Agent.Tenant, SpaceKey(w.Space))
		if err != nil {
			return nil, fmt.Errorf("%w: retirements: %v", ErrUnavailable, err)
		}
		for _, r := range rs {
			retired[r.Doc] = true
		}
	}
	now := x.Now().UTC()
	var out []Relied
	added := map[string]bool{}
	for _, k := range want {
		if added[k] {
			continue
		}
		c, found := fs[k]
		if !found {
			continue // gone: nothing to rely on
		}
		kind := recordType(c)
		if !reliedKinds[kind] {
			continue
		}
		added[k] = true
		r := Relied{Cite: c.Cite, Kind: kind, Owner: strings.ToLower(strings.TrimSpace(frontMatter(c.Text)["owner"]))}
		switch {
		case retired[k]:
			r.Stale = titleOrID(c) + " is retired"
		case supers[k] != "":
			r.Stale = titleOrID(c) + " is superseded by " + supers[k]
		case !c.ReviewBy.IsZero() && c.ReviewBy.Before(now):
			r.Stale = titleOrID(c) + " is past its review date " + c.ReviewBy.Format(time.DateOnly)
		case cited[k] > 0 && cited[k] != c.Version:
			r.Stale = titleOrID(c) + " changed since it was cited"
		}
		out = append(out, r)
	}
	return out, nil
}

// supersededIn are space name's documents a newer one supersedes, by key, with the newer
// one's title.
func (x Stewards) supersededIn(ctx context.Context, name string) (map[string]string, error) {
	out := map[string]string{}
	for _, typ := range []string{"decision", RecordProcedure, "precedent", "rule", ""} {
		rs, err := x.candidates(ctx, []string{name}, typ)
		if err != nil {
			return nil, err
		}
		for _, r := range rs {
			for _, sup := range listOf(r.fm["supersedes"]) {
				out[docKey(strings.TrimSpace(sup))] = titleOrID(r.c)
			}
		}
	}
	return out, nil
}

// readerRelied is what an act relied on as s may see it: each cite they can open, and how
// many they can't (LAW-26, LAW-35).
func (x Stewards) readerRelied(ctx context.Context, s tenancy.Scope, rs []Relied) ([]Relied, int, error) {
	if len(rs) == 0 {
		return rs, 0, nil
	}
	cites := make([]string, 0, len(rs))
	for _, r := range rs {
		cites = append(cites, r.Cite)
	}
	open, _, err := x.Agent.CheckCites(ctx, s, cites)
	if err != nil {
		return nil, 0, err
	}
	ok := map[string]bool{}
	for _, o := range open {
		ok[o.Cite] = true
	}
	var out []Relied
	hidden := 0
	for _, r := range rs {
		if ok[r.Cite] {
			out = append(out, r)
		} else {
			hidden++
		}
	}
	return out, hidden, nil
}

// StaleNotices are the business tick's part for stale sources (SB-7904): each source an act
// of the last day relied on that was stale tells its owner once, with the agent waiting on it.
func (x Stewards) StaleNotices(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	if x.Work == nil {
		return nil, nil
	}
	acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return nil, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	var out []WorkNotice
	told := map[string]bool{}
	for _, a := range acts {
		if a.At.Before(now.Add(-24 * time.Hour)) {
			continue
		}
		for _, r := range a.ReliedOn {
			if r.Stale == "" || r.Owner == "" || told[r.Cite] {
				continue
			}
			told[r.Cite] = true
			to := x.usersOf(ctx, []string{r.Owner})
			if len(to) == 0 {
				continue
			}
			out = append(out, WorkNotice{To: to, Key: "stale-source/" + r.Cite,
				Text: a.Head + " in " + a.Space + " waits for a person's tap because " + r.Stale + ". Review it, or replace it, and it can act within its grants again."})
		}
	}
	return out, nil
}
