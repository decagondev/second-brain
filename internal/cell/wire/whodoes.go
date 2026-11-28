package wire

import (
	"context"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/manifest"
	"example.com/second-brain/internal/core/notify"
	"example.com/second-brain/internal/core/tenancy"
)

// Who does what (SB-6701 to SB-6707): the business tick's part for roles and procedures.
// Each role's active holders are kept under state/business by email; when they change,
// the new holders get a handover brief and the stewards an offer to move the role's open
// items; a role left with no holder is told to the stewards once. A scheduled procedure
// is offered to the stewards on the first working day of its period, and a step that
// drifted proposes an edit to the procedure's owner.

// whoDoes is one space's part of the tick for roles and procedures.
func (c *Cell) whoDoes(ctx context.Context, m manifest.Tenant, name string, now time.Time, st *businessState) ([]notify.AgentAlert, error) {
	key := ask.SpaceKey(name)
	x := c.Parts().Stewards
	var out []notify.AgentAlert
	roles, err := c.recordDocs(ctx, key, ask.RecordRole)
	if err != nil {
		return nil, err
	}
	stewards, err := c.stewardIDs(ctx, m, key)
	if err != nil {
		return nil, err
	}
	for _, ch := range roles {
		meta, ok := ask.ParseRole(ch.Text, ch.SourceID)
		if !ok {
			continue
		}
		holders, err := c.activeEmails(ctx, meta.Holders)
		if err != nil {
			return nil, err
		}
		rk := name + "/" + meta.Name
		was, seen := st.Roles[rk]
		st.Roles[rk] = holders
		if len(holders) == 0 && (!seen || len(was) > 0) && len(stewards) > 0 { // SB-6707: once, as it becomes vacant
			out = append(out, notify.AgentAlert{Kind: notify.KindBusiness, Key: "vacant-" + hashKey(rk) + "-" + now0(now), To: stewards,
				Text: "The role " + meta.Name + " in " + name + " has no holder now; its work goes to the space's stewards.", Space: name})
		}
		if !seen {
			continue // the first sight of a role is not a change of hands
		}
		added, removed := diff(holders, was), diff(was, holders)
		if len(added) == 0 {
			continue
		}
		scopeOf := func(email string) (tenancy.Scope, bool) {
			ids, err := c.activeByEmail(ctx, email)
			if err != nil || len(ids) != 1 {
				return tenancy.Scope{}, false
			}
			s, err := c.ScopeAs(ctx, ids[0], key)
			return s, err == nil
		}
		if err := x.HandOver(ctx, name, meta.Name, removed, added, scopeOf); err != nil {
			return nil, err
		}
		for _, email := range added {
			if ids, err := c.activeByEmail(ctx, email); err == nil && len(ids) == 1 {
				out = append(out, notify.AgentAlert{Kind: notify.KindBusiness, Key: "role-" + hashKey(rk+email) + "-" + now0(now), To: ids,
					Text: "You now hold the role " + meta.Name + " in " + name + ". A handover brief is waiting in your questions.", Space: name})
			}
		}
	}
	zone := workZone(m)
	procs, err := c.recordDocs(ctx, key, ask.RecordProcedure)
	if err != nil {
		return nil, err
	}
	var actions []ask.Action
	if len(procs) > 0 {
		if actions, err = c.Traces.ActionsIn(ctx, c.Config.Tenant, name); err != nil {
			return nil, err
		}
	}
	for _, ch := range procs {
		if sched := ask.ScheduleOf(ch.Text); sched != "" { // SB-6704
			if period, first := ask.PeriodStart(now, sched, zone); first {
				if _, err := x.OfferRun(ctx, name, ch.Kind+":"+ch.SourceID, titleOf(ch), period); err != nil {
					return nil, err
				}
			}
		}
		doc := ch.Kind + ":" + ch.SourceID
		if steps := ask.Drift(actions, doc); len(steps) > 0 { // SB-6706
			if _, err := x.ProposeStepEdits(ctx, ch, steps, ask.DriftNotes(actions, doc)); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func now0(t time.Time) string { return t.UTC().Format(time.DateOnly) }

// activeEmails are the emails of holders that are one active person now, sorted.
func (c *Cell) activeEmails(ctx context.Context, holders []string) ([]string, error) {
	out := []string{}
	for _, h := range holders {
		ids, err := c.activeByEmail(ctx, h)
		if err != nil {
			return nil, err
		}
		if len(ids) == 1 {
			out = append(out, strings.ToLower(h))
		}
	}
	sort.Strings(out)
	return out, nil
}

// stewardIDs are the user ids of a space's active stewards now.
func (c *Cell) stewardIDs(ctx context.Context, m manifest.Tenant, key string) ([]string, error) {
	people, err := c.stewardPeople(m)(ctx, key)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range people {
		ids, err := c.activeByEmail(ctx, p.Email)
		if err != nil {
			return nil, err
		}
		if len(ids) == 1 {
			out = append(out, ids[0])
		}
	}
	return out, nil
}

// diff is a minus b.
func diff(a, b []string) []string {
	in := map[string]bool{}
	for _, x := range b {
		in[x] = true
	}
	var out []string
	for _, x := range a {
		if !in[x] {
			out = append(out, x)
		}
	}
	return out
}

// ownerEmail is a metric's or obligation's owner as one person's email now: itself, or the
// first active holder of the role it names in space name (SB-6702).
func (c *Cell) ownerEmail(ctx context.Context, name, owner string) (string, error) {
	role := ask.RoleOf(owner)
	if role == "" {
		return owner, nil
	}
	holders, _, err := c.Parts().Stewards.RoleHolders(ctx, name, role)
	if err != nil || len(holders) == 0 {
		return "", err
	}
	return holders[0], nil
}

// vacantRoles counts the roles of every space with no active holder now (SB-6707).
func (c *Cell) vacantRoles(ctx context.Context, m manifest.Tenant) (int, error) {
	n := 0
	for _, name := range sortedSpaces(m) {
		roles, err := c.recordDocs(ctx, ask.SpaceKey(name), ask.RecordRole)
		if err != nil {
			return 0, err
		}
		for _, ch := range roles {
			meta, ok := ask.ParseRole(ch.Text, ch.SourceID)
			if !ok {
				continue
			}
			holders, err := c.activeEmails(ctx, meta.Holders)
			if err != nil {
				return 0, err
			}
			if len(holders) == 0 {
				n++
			}
		}
	}
	return n, nil
}
