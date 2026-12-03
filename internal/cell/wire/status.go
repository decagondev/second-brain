package wire

import (
	"context"
	"net/http"
	"slices"
	"sort"
	"time"

	"example.com/second-brain/internal/api"
	"example.com/second-brain/internal/core/health"
	"example.com/second-brain/internal/core/status"
	"example.com/second-brain/internal/core/tenancy"
)

// StatusFor is the status page for s (sb-ask(3), Is it me or the system?; SB-9605): asking
// from the hourly probe and the model's state, search, each chat app the cell has, and the
// freshness of each source of s's own spaces, never another's.
func (c *Cell) StatusFor(ctx context.Context, s tenancy.Scope, now time.Time) (status.Page, error) {
	m := c.Manifest()
	f := status.Facts{Now: now, Off: slices.Contains(c.Kill.Killed(), "tenant"), Notice: c.noticeLine(ctx)}
	if p := c.probeHealth(now); p != nil && !p.Unknown {
		f.ProbeAt, f.ProbeOK, f.ProbeFailures = p.At, p.OK, p.Failures
	}
	if ms := c.ModelState(); ms != nil {
		f.Fallback, f.Busy = ms.Switched, ms.Down
	}
	if c.Parts().Connectors["chat"] != nil {
		f.Chat = append(f.Chat, "slack")
	}
	if c.Config.Mattermost.Base != "" {
		f.Chat = append(f.Chat, "mattermost")
	}
	if c.Config.Teams.AppID != "" {
		f.Chat = append(f.Chat, "teams")
	}
	mine, err := c.spacesOf(ctx, s)
	if err != nil {
		return status.Page{}, err
	}
	kinds := map[string]bool{}
	for _, name := range mine {
		for k := range m.Spaces[name].Scope {
			if c.Parts().Connectors[k] != nil {
				kinds[k] = true
			}
		}
	}
	list := make([]string, 0, len(kinds))
	for k := range kinds {
		list = append(list, k)
	}
	sort.Strings(list)
	r, err := health.Build(ctx, c.Runs, c.Syncs, list, now)
	if err != nil {
		return status.Page{}, err
	}
	for _, h := range r.Connectors {
		f.Sources = append(f.Sources, status.Source{Kind: h.Kind, LastSuccess: h.LastSuccess, Failing: h.Failure != "", FirstSync: h.FirstSync != nil})
	}
	return status.Of(f), nil
}

// statusRoutes registers GET /v1/status for anyone signed in.
func (c *Cell) statusRoutes(mux *http.ServeMux) {
	api.Status{Page: func(ctx context.Context, s tenancy.Scope) (status.Page, error) {
		return c.StatusFor(ctx, s, time.Now())
	}}.Register(mux)
}
