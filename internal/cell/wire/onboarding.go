package wire

import (
	"context"
	"fmt"
	"strings"
	"time"

	"example.com/second-brain/internal/adapters/index/memory"
	"example.com/second-brain/internal/api"
	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/helpdocs"
	"example.com/second-brain/internal/core/manifest"
	"example.com/second-brain/internal/core/notify"
	"example.com/second-brain/internal/core/onboard"
	"example.com/second-brain/internal/core/policy"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/retrieve"
	"example.com/second-brain/internal/core/spaces"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/manual"
)

// Learning Second Brain inside the product (W93; sb-ask(3), Getting started).

// helpStore keeps every help answer's trace under the help space (LAW-50 proposed), so no
// report, usage count or agent's value counts it as an ask about the company.
type helpStore struct{ ask.Store }

func (h helpStore) PutTrace(ctx context.Context, t ask.Trace) error {
	t.Space = ask.HelpSpace
	return h.Store.PutTrace(ctx, t)
}

// helpAgents are the help space's ask agents (SB-9406): one over the member pages, one
// over every page for operators. Each has its own index and its own connector, so neither
// can retrieve a company document, and no company agent can retrieve a help page.
func (c *Cell) helpAgents(base ask.Agent) (member, admin ask.Agent, err error) {
	pages, err := helpdocs.Pages(manual.Pages)
	if err != nil {
		return member, admin, err
	}
	tenant := c.Config.Tenant
	mk := func(audience string) (ask.Agent, error) {
		idx := memory.New().Bind(tenant)
		chunks := helpdocs.Chunks(pages, audience, tenant, c.Release)
		bySource := map[string][]ports.Chunk{}
		for _, ch := range chunks {
			bySource[ch.SourceID] = append(bySource[ch.SourceID], ch)
		}
		for id, cs := range bySource {
			if err := idx.Replace(context.Background(), tenant, ports.SourceRef{Kind: helpdocs.Kind, ID: id}, 1, cs); err != nil {
				return ask.Agent{}, err
			}
		}
		return ask.Agent{Tenant: tenant, Release: c.Release, Index: idx, Model: base.Model, Store: helpStore{base.Store},
			Auth:   retrieve.Authoriser{Connectors: map[string]ports.Connector{helpdocs.Kind: helpdocs.Connector{}}, Policy: c.Policy},
			Killed: base.Killed, NewID: base.NewID, Now: base.Now, Metrics: base.Metrics, Rate: base.Rate, AsksPerMinute: base.AsksPerMinute,
			PersonOver: base.PersonOver, Routes: base.Routes, Places: base.Places}, nil
	}
	if member, err = mk(helpdocs.Member); err != nil {
		return member, admin, err
	}
	admin, err = mk(helpdocs.Admin)
	return member, admin, err
}

// isOperator says s holds the operator role in this cell.
func (c *Cell) isOperator(ctx context.Context, s tenancy.Scope) bool {
	t := c.Config.Tenant
	return c.Policy.Authorise(ctx, s, "admin", policy.Entity{Type: "Cell", ID: t, Tenant: t}, nil).Decision == policy.Allow
}

// spacesOf are the spaces s is a member of now, by name.
func (c *Cell) spacesOf(ctx context.Context, s tenancy.Scope) ([]string, error) {
	all, err := c.Spaces.Spaces(ctx, c.Config.Tenant)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, sp := range all {
		if spaces.Member(sp, s.Groups()) && !ask.Apart(sp.Name) {
			out = append(out, sp.Name)
		}
	}
	return out, nil
}

// onboarding wires the guide, checklist, what's new, starters and the help space.
func (c *Cell) onboarding(m manifest.Tenant, agent ask.Agent, stewards ask.Stewards, prefs notify.PrefStore) api.Onboarding {
	member, admin, err := c.helpAgents(agent)
	helpOK := err == nil
	stewardOf := func(ctx context.Context, s tenancy.Scope) []string {
		var out []string
		for name := range m.Spaces {
			if !ask.Apart(name) && stewards.IsSteward(ctx, s, name) {
				out = append(out, name)
			}
		}
		return out
	}
	facts := func(ctx context.Context, s tenancy.Scope, st onboard.State) (onboard.Facts, error) {
		f := onboard.Facts{Asked: st.Has(onboard.StepAsk), OpenedSource: st.Has(onboard.StepCheck) || st.Has(onboard.MarkSource),
			Saved: st.Has(onboard.StepKeep), ChoseNotifications: st.Has(onboard.MarkNotifications),
			ChatApp: m.Connectors["chat"] != "" || c.Config.Mattermost.Base != "", MCP: c.Config.MCP,
			ConnectedAITool: st.Has(onboard.MarkAITool), OpenedReview: st.Has(onboard.MarkReview)}
		if !f.Saved {
			saved, err := c.Traces.SavedOf(ctx, c.Config.Tenant, s.User())
			if err != nil {
				return f, err
			}
			f.Saved = len(saved) > 0
		}
		if !f.Asked || (f.ChatApp && !f.AskedInChat) || (f.MCP && !f.ConnectedAITool) {
			now := time.Now()
			ts, err := c.Traces.Between(ctx, c.Config.Tenant, now.Add(-90*24*time.Hour), now)
			if err != nil {
				return f, err
			}
			for _, t := range ts {
				if t.User != s.User() || !ask.Counted(t) {
					continue
				}
				f.Asked = true
				f.AskedInChat = f.AskedInChat || t.Client == "chat"
				f.ConnectedAITool = f.ConnectedAITool || t.Client == "mcp"
			}
		}
		for _, name := range stewardOf(ctx, s) {
			f.Steward = true
			sp := m.Spaces[name]
			f.SetStartHere = f.SetStartHere || len(sp.StartHere) > 0
			if got, ok, err := c.Traces.Suggested(ctx, c.Config.Tenant, ask.SpaceKey(name)); err == nil && ok && len(got.Questions) >= 3 {
				f.Suggested = true
			}
			if !f.Replied {
				qs, err := c.Traces.StewardQueue(ctx, c.Config.Tenant, ask.SpaceKey(name))
				if err == nil {
					for _, q := range qs {
						f.Replied = f.Replied || (q.Reply != nil && q.Reply.By == s.User())
					}
				}
			}
		}
		return f, nil
	}
	h := api.Onboarding{Prefs: prefs, Facts: facts, Now: time.Now,
		Roles: func(ctx context.Context, s tenancy.Scope) map[string]bool {
			return map[string]bool{"steward": len(stewardOf(ctx, s)) > 0, "admin": c.isOperator(ctx, s)}
		},
		On: func(feature, user string) bool { return c.featureOn(context.Background(), user, feature) },
		Starters: func(ctx context.Context, s tenancy.Scope) ([]onboard.SpaceStarters, error) {
			names, err := c.spacesOf(ctx, s)
			if err != nil {
				return nil, err
			}
			var out []onboard.SpaceStarters
			for _, name := range names {
				tpl := manifest.Templates[m.Spaces[name].Template].Starters
				got, err := stewards.Gallery(ctx, s, name, tpl)
				if err != nil {
					return nil, fmt.Errorf("starters for %s: %w", name, err)
				}
				row := onboard.SpaceStarters{Space: name, Starters: []onboard.Starter{}}
				for _, x := range got {
					row.Starters = append(row.Starters, onboard.Starter{Question: x.Question, From: x.From})
				}
				out = append(out, row)
			}
			return out, nil
		},
		HideStarter: stewards.HideStarter,
	}
	if helpOK {
		h.Help = func(ctx context.Context, s tenancy.Scope, req ask.Request) (ask.Response, error) {
			if c.isOperator(ctx, s) {
				return admin.Ask(ctx, s, req)
			}
			return member.Ask(ctx, s, req)
		}
	} else if c.Log != nil {
		c.Log.Warn("help_space_unavailable", "error", strings.SplitN(err.Error(), ":", 2)[0])
	}
	return h
}
