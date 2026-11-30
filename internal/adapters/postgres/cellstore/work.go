package cellstore

import (
	"context"

	"example.com/second-brain/internal/core/ask"
)

var _ ask.WorkStore = Traces{}

// PutWork implements ask.WorkStore (SB-7204): by its space and when it was made.
func (t Traces) PutWork(ctx context.Context, w ask.WorkItem) error {
	return put(ctx, t.Pool, w.Tenant, "work", w.ID, meta{at: w.At, space: w.Space}, w, false)
}

// GetWork implements ask.WorkStore.
func (t Traces) GetWork(ctx context.Context, tenant, id string) (ask.WorkItem, bool, error) {
	return get[ask.WorkItem](ctx, t.Pool, tenant, "work", id, false)
}

// WorkIn implements ask.WorkStore: oldest first; "" is every space's.
func (t Traces) WorkIn(ctx context.Context, tenant, space string) ([]ask.WorkItem, error) {
	if space == "" {
		return list[ask.WorkItem](ctx, t.Pool, tenant, "work", "", "at, id")
	}
	return list[ask.WorkItem](ctx, t.Pool, tenant, "work", "space = $3", "at, id", space)
}

// PutStandIn implements ask.WorkStore (SB-7203).
func (t Traces) PutStandIn(ctx context.Context, s ask.StandIn) error {
	return put(ctx, t.Pool, s.Tenant, "standin", s.ID, meta{at: s.At, user: s.User, space: s.Space}, s, false)
}

// DeleteStandIn implements ask.WorkStore.
func (t Traces) DeleteStandIn(ctx context.Context, tenant, id string) error {
	return del(ctx, t.Pool, tenant, "standin", id)
}

// StandIns implements ask.WorkStore.
func (t Traces) StandIns(ctx context.Context, tenant string) ([]ask.StandIn, error) {
	return list[ask.StandIn](ctx, t.Pool, tenant, "standin", "", "id")
}

// PutPlan implements ask.WorkStore (SB-7301): by its operator.
func (t Traces) PutPlan(ctx context.Context, p ask.WorkPlan) error {
	return put(ctx, t.Pool, p.Tenant, "plan", p.ID, meta{at: p.At, user: p.Owner}, p, false)
}

// GetPlan implements ask.WorkStore.
func (t Traces) GetPlan(ctx context.Context, tenant, id string) (ask.WorkPlan, bool, error) {
	return get[ask.WorkPlan](ctx, t.Pool, tenant, "plan", id, false)
}

// PlansOf implements ask.WorkStore.
func (t Traces) PlansOf(ctx context.Context, tenant, owner string) ([]ask.WorkPlan, error) {
	return list[ask.WorkPlan](ctx, t.Pool, tenant, "plan", "usr = $3", "at, id", owner)
}

// PutRehearsal implements ask.WorkStore (SB-7307): by its space.
func (t Traces) PutRehearsal(ctx context.Context, r ask.Rehearsal) error {
	return put(ctx, t.Pool, r.Tenant, "rehearsal", r.ID, meta{at: r.At, user: r.By, space: r.Space}, r, false)
}

// Rehearsals implements ask.WorkStore; "" is every space's.
func (t Traces) Rehearsals(ctx context.Context, tenant, space string) ([]ask.Rehearsal, error) {
	if space == "" {
		return list[ask.Rehearsal](ctx, t.Pool, tenant, "rehearsal", "", "at, id")
	}
	return list[ask.Rehearsal](ctx, t.Pool, tenant, "rehearsal", "space = $3", "at, id", space)
}

// PutGrant implements ask.WorkStore (SB-7401): by its signer and space.
func (t Traces) PutGrant(ctx context.Context, g ask.Grant) error {
	return put(ctx, t.Pool, g.Tenant, "grant", g.ID, meta{at: g.At, user: g.SignedBy, space: g.Space}, g, false)
}

// GetGrant implements ask.WorkStore.
func (t Traces) GetGrant(ctx context.Context, tenant, id string) (ask.Grant, bool, error) {
	return get[ask.Grant](ctx, t.Pool, tenant, "grant", id, false)
}

// Grants implements ask.WorkStore.
func (t Traces) Grants(ctx context.Context, tenant string) ([]ask.Grant, error) {
	return list[ask.Grant](ctx, t.Pool, tenant, "grant", "", "at, id")
}

// PutAct implements ask.WorkStore (SB-7401): by its person and space.
func (t Traces) PutAct(ctx context.Context, a ask.AgentAct) error {
	return put(ctx, t.Pool, a.Tenant, "act", a.ID, meta{at: a.At, user: a.User, space: a.Space}, a, false)
}

// GetAct implements ask.WorkStore.
func (t Traces) GetAct(ctx context.Context, tenant, id string) (ask.AgentAct, bool, error) {
	return get[ask.AgentAct](ctx, t.Pool, tenant, "act", id, false)
}

// ActsIn implements ask.WorkStore; "" is every space's.
func (t Traces) ActsIn(ctx context.Context, tenant, space string) ([]ask.AgentAct, error) {
	if space == "" {
		return list[ask.AgentAct](ctx, t.Pool, tenant, "act", "", "at, id")
	}
	return list[ask.AgentAct](ctx, t.Pool, tenant, "act", "space = $3", "at, id", space)
}

// PutAutonomy implements ask.WorkStore (SB-7402).
func (t Traces) PutAutonomy(ctx context.Context, a ask.Autonomy) error {
	return put(ctx, t.Pool, a.Tenant, "autonomy", a.ID, meta{at: a.At, space: a.Space}, a, false)
}

// Autonomies implements ask.WorkStore.
func (t Traces) Autonomies(ctx context.Context, tenant string) ([]ask.Autonomy, error) {
	return list[ask.Autonomy](ctx, t.Pool, tenant, "autonomy", "", "id")
}

// PutCorrection implements ask.WorkStore (SB-7406).
func (t Traces) PutCorrection(ctx context.Context, c ask.CorrectionTally) error {
	return put(ctx, t.Pool, c.Tenant, "correction", c.ID, meta{space: c.Space}, c, false)
}

// Corrections implements ask.WorkStore.
func (t Traces) Corrections(ctx context.Context, tenant string) ([]ask.CorrectionTally, error) {
	return list[ask.CorrectionTally](ctx, t.Pool, tenant, "correction", "", "id")
}

// PutHire implements ask.WorkStore (SB-7504): by who proposed it and its space.
func (t Traces) PutHire(ctx context.Context, h ask.Hire) error {
	return put(ctx, t.Pool, h.Tenant, "hire", h.ID, meta{at: h.At, user: h.By, space: h.Space}, h, false)
}

// Hires implements ask.WorkStore.
func (t Traces) Hires(ctx context.Context, tenant string) ([]ask.Hire, error) {
	return list[ask.Hire](ctx, t.Pool, tenant, "hire", "", "at, id")
}

// Plans implements ask.WorkStore: every plan (SB-7701).
func (t Traces) Plans(ctx context.Context, tenant string) ([]ask.WorkPlan, error) {
	return list[ask.WorkPlan](ctx, t.Pool, tenant, "plan", "", "at, id")
}
