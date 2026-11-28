package laws

import (
	"context"
	"fmt"
	"math/rand"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// LAW-35 A number shows only to who could count it (SB-6603, SB-6604; sb-laws(7)): a
// metric's value reaches a person only when the source allows them, now, the metric and
// every document the value was counted from; otherwise it is counted, never shown. Random
// worlds: some of a tenant's documents are metrics, each with a kept value counted from a
// random few of the others, looked at by every user.

// MetricView is the system under test: what a person sees of a tenant's metrics.
type MetricView func(a ask.Agent) func(ctx context.Context, s tenancy.Scope, metrics []ports.Chunk, snaps map[string]ask.MetricSnapshot) ([]ask.MetricRow, int, error)

// RealMetricView is the real scorecard's view.
var RealMetricView MetricView = func(a ask.Agent) func(context.Context, tenancy.Scope, []ports.Chunk, map[string]ask.MetricSnapshot) ([]ask.MetricRow, int, error) {
	return a.VisibleMetrics
}

func law35(r *rand.Rand, mk MetricView) error {
	w := Gen(r)
	ctx := context.Background()
	tenants := map[string]bool{}
	for _, u := range w.Users {
		tenants[u.Tenant] = true
	}
	for t := range tenants {
		a, err := askSystem{w: w}.agent(ctx, w, t)
		if err != nil {
			return err
		}
		var mine []Doc
		for _, d := range w.Docs {
			if d.Tenant == t {
				mine = append(mine, d)
			}
		}
		var metrics []ports.Chunk
		snaps := map[string]ask.MetricSnapshot{}
		refsOf := map[string][]string{}
		idx := a.Index.(interface {
			Replace(ctx context.Context, tenant string, ref ports.SourceRef, version int, chunks []ports.Chunk) error
		})
		for _, d := range mine {
			if r.Intn(2) == 0 {
				continue
			}
			c := ports.Chunk{ID: "chk_" + d.ID, Tenant: t, Cite: fmt.Sprintf("%s@%d", d.ID, d.Version), Kind: "docs", SourceID: d.ID, Version: d.Version,
				Text: "---\ntype: metric\nowner: o@x\ntarget: 5\nsource: brain\nmeasure: questions_open\n---\n" + d.ID, ACLPrefilter: d.Prefilter}
			if err := idx.Replace(ctx, t, ports.SourceRef{Kind: "docs", ID: d.ID}, d.Version, []ports.Chunk{c}); err != nil {
				return err
			}
			metrics = append(metrics, c)
			var refs []string
			for i := r.Intn(3); i > 0; i-- {
				refs = append(refs, "docs:"+mine[r.Intn(len(mine))].ID)
			}
			refsOf[d.ID] = refs
			snaps["docs:"+d.ID] = ask.MetricSnapshot{Doc: "docs:" + d.ID, Points: []ask.MetricPoint{{Period: "2026-W48", Value: float64(r.Intn(10))}}, Refs: refs}
		}
		for _, u := range w.Users {
			if u.Tenant != t {
				continue
			}
			s, err := tenancy.NewIssuer(t).Issue(t, u.ID, u.Groups)
			if err != nil {
				return err
			}
			rows, hidden, err := mk(a)(ctx, s, metrics, snaps)
			if err != nil {
				return err
			}
			if len(rows)+hidden != len(metrics) {
				return fmt.Errorf("%d metrics, %d shown and %d counted", len(metrics), len(rows), hidden)
			}
			for _, row := range rows {
				d := docOf(row.Cite)
				if !w.truthAllow(u.ID, d) {
					return fmt.Errorf("%s saw the value of metric %s, which the source does not allow them now", u.ID, d)
				}
				for _, ref := range refsOf[d] {
					if !w.truthAllow(u.ID, ref[len("docs:"):]) {
						return fmt.Errorf("%s saw the value of metric %s, counted from %s, which the source does not allow them now", u.ID, d, ref)
					}
				}
			}
		}
	}
	return nil
}
