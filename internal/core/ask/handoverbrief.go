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

// The briefing carries the handover (sb-agents(7), The company learns; SB-8105): a new
// holder's briefing names who held the role before them, from the role's last change of
// hands, and lists the documents those holders own that the new holder can open now, the
// rest counted (LAW-35). It is put together by code; a handover brief written by a model is
// the last holder's to ask for, from the Handover tab, while they are still here.

// lastHandover fills b's last holders and their documents, as s may see them.
func (x Stewards) lastHandover(ctx context.Context, s tenancy.Scope, name, role string, b *Briefing) error {
	queue, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	var last *RoleHandover
	for i := range queue {
		h := queue[i].Handover
		if h != nil && h.Role == role && (last == nil || h.At.After(last.At)) {
			last = h
		}
	}
	if last == nil || len(last.From) == 0 {
		return nil
	}
	mine := x.emailSet(ctx, s.User())
	for _, e := range last.From {
		if !mine[strings.ToLower(e)] {
			b.LastHolders = append(b.LastHolders, strings.ToLower(e))
		}
	}
	if len(b.LastHolders) == 0 {
		return nil
	}
	docs, hidden, err := x.Agent.ownedOpenable(ctx, s, b.LastHolders, HandoverDocs)
	if err != nil {
		return err
	}
	for _, c := range docs {
		b.Handover = append(b.Handover, PackLine{Kind: "handover", Title: titleOrID(c), Cite: c.Cite})
	}
	b.HandoverHidden = hidden
	return nil
}

// ownedOpenable are the newest documents owners own that s can open now, at most max, and how
// many of theirs s can't.
func (a Agent) ownedOpenable(ctx context.Context, s tenancy.Scope, owners []string, max int) ([]ports.Chunk, int, error) {
	lk, ok := a.Index.(ports.DocLookup)
	if !ok {
		return nil, 0, nil
	}
	chunks, err := lk.Docs(ctx, a.Tenant, ports.DocQuery{Owners: owners})
	if err != nil {
		return nil, 0, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	first := firsts(latest(chunks))
	cand := make([]ports.Chunk, 0, len(first))
	for _, c := range first {
		cand = append(cand, c)
	}
	sort.Slice(cand, func(i, j int) bool { return cand[i].ID < cand[j].ID })
	who, err := a.who(ctx, s)
	if err != nil {
		return nil, 0, err
	}
	res, err := retrieve.Allowed(ctx, s, who, a.Auth, cand, len(cand))
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	ok2 := res.Context
	hidden := len(first) - len(ok2)
	sort.SliceStable(ok2, func(i, j int) bool { return ok2[i].Seen.After(ok2[j].Seen) })
	if len(ok2) > max {
		ok2 = ok2[:max]
	}
	return ok2, hidden, nil
}
