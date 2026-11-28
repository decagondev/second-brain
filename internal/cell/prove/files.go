package prove

import (
	"context"

	"example.com/second-brain/internal/adapters/connectors/zendesk"
	"example.com/second-brain/internal/core/proof"
)

// Box, Dropbox, GitLab, Zendesk and public sites (SB-6501 to SB-6506; ADR-0025): sb prove
// lists each source's items, reads them with their permissions and asks the live check for
// a person; for Zendesk, each support view a space names lists its tickets.

func init() {
	for t, v := range map[string]string{"SB-6501": "box", "SB-6502": "dropbox", "SB-6503": "gitlab", "SB-6504": "zendesk", "SB-6506": "sites"} {
		vendor := v
		Runners[t] = Runner{t, vendor + "-api", func(ctx context.Context, e Env, h proof.Hasher) []proof.Criterion {
			c, ok := e.Sources[vendor]
			if !ok || c == nil {
				return []proof.Criterion{{Name: "the named spaces or projects list their items", Counts: map[string]int{"missing_input": 1}}}
			}
			return listAndCheck(ctx, c, e.Person, h)
		}}
	}
	Runners["SB-6505"] = Runner{"SB-6505", "zendesk-api", supportViews}
}

func supportViews(ctx context.Context, e Env, h proof.Hasher) []proof.Criterion {
	return []proof.Criterion{timed("each support view a space names lists its tickets", func(c *proof.Criterion) {
		zd, ok := e.Sources["zendesk"].(*zendesk.Connector)
		if !ok || len(e.SupportViews) == 0 {
			missing(c)
			return
		}
		var seen []string
		for _, v := range e.SupportViews {
			ts, err := zd.View(ctx, v)
			if err != nil {
				c.Counts["errors"]++
				continue
			}
			c.Counts["views"]++
			c.Counts["tickets"] += len(ts)
			seen = append(seen, v)
		}
		c.Seen = h.IDs(seen)
		c.Pass = c.Counts["errors"] == 0
	})}
}
