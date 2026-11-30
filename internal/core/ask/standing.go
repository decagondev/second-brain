package ask

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// Work that starts itself (sb-agents(7), Standing orders and plans from the plan; SB-7701,
// SB-7702). An operator may sign one of their orchestrator plans as a standing order: its
// items, heads and ceiling, on a schedule, for at most 90 days. Each scheduled run is a copy
// of the plan that starts without Run, as its signer, only when every item's head still works
// as it did and nothing else differs; otherwise it doesn't start and its signer is told. Acts
// in it still need their own grants or taps (LAW-39). And each Monday, a key result on the
// plan on one page that is off target, with no plan for it in the last four weeks, gets a
// drafted plan for the plan's owner to run, edit or dismiss; nothing runs by itself.

// Standing order limits.
const (
	MaxStandingDays = 90
	// PlanQuietDays is how long a target with a drafted plan isn't drafted for again.
	PlanQuietDays = 28
)

// StandingOrder is a plan signed as a standing order.
type StandingOrder struct {
	Every     string     `json:"every"` // daily, weekly:DAY or monthly:N (1 to 28)
	Until     time.Time  `json:"until"`
	Signed    time.Time  `json:"signed"`
	Last      string     `json:"last,omitempty"` // the last day it ran or was skipped, YYYY-MM-DD
	Skipped   string     `json:"skipped,omitempty"`
	Withdrawn *time.Time `json:"withdrawn,omitempty"`
}

var everyRe = regexp.MustCompile(`^(daily|weekly:(monday|tuesday|wednesday|thursday|friday|saturday|sunday)|monthly:([1-9]|1[0-9]|2[0-8]))$`)

// ValidEvery says whether a standing order's schedule is one the code knows.
func ValidEvery(every string) bool { return everyRe.MatchString(every) }

// Due says whether a standing order runs on day (local time): active, not yet run that day,
// and on its schedule.
func (st StandingOrder) Due(day time.Time) bool {
	d := day.Format("2006-01-02")
	if st.Withdrawn != nil || !day.Before(st.Until) || st.Last == d {
		return false
	}
	kind, arg, _ := strings.Cut(st.Every, ":")
	switch kind {
	case "daily":
		return true
	case "weekly":
		return strings.EqualFold(day.Weekday().String(), arg)
	case "monthly":
		n, _ := strconv.Atoi(arg)
		return day.Day() == n
	}
	return false
}

// StandingRequest is PUT /v1/orchestrator/plans/ID/standing.
type StandingRequest struct {
	Every string `json:"every"`
	Days  int    `json:"days"`
}

// SignStanding is the plan's owner signing it as a standing order (SB-7701).
func (l Legwork) SignStanding(ctx context.Context, s tenancy.Scope, id string, req StandingRequest) (WorkPlan, error) {
	p, err := l.ownPlan(ctx, s, id)
	if err != nil {
		return WorkPlan{}, err
	}
	switch {
	case !ValidEvery(req.Every):
		return WorkPlan{}, fmt.Errorf("%w: every is daily, weekly:DAY or monthly:1 to 28", ErrInvalid)
	case req.Days < 1 || req.Days > MaxStandingDays:
		return WorkPlan{}, fmt.Errorf("%w: a standing order lasts 1 to %d days", ErrInvalid, MaxStandingDays)
	case p.From != "":
		return WorkPlan{}, fmt.Errorf("%w: sign the standing order itself, not one of its runs", ErrInvalid)
	}
	now := l.now()
	p.Standing = &StandingOrder{Every: req.Every, Until: now.AddDate(0, 0, req.Days), Signed: now}
	if _, err := l.Stewards.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "approval", Subject: p.ID, State: "standing_signed",
		PayloadSHA256: hashOf(p.Instruction), Reason: req.Every + " until " + p.Standing.Until.Format("2006-01-02")}); err != nil {
		return WorkPlan{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return p, l.Stewards.Work.PutPlan(ctx, p)
}

// WithdrawStanding ends a standing order: its next run doesn't start.
func (l Legwork) WithdrawStanding(ctx context.Context, s tenancy.Scope, id string) (WorkPlan, error) {
	p, err := l.ownPlan(ctx, s, id)
	if err != nil {
		return WorkPlan{}, err
	}
	if p.Standing == nil || p.Standing.Withdrawn != nil {
		return p, ErrNotFound
	}
	now := l.now()
	p.Standing.Withdrawn = &now
	if _, err := l.Stewards.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "approval", Subject: p.ID, State: "standing_withdrawn",
		Reason: "withdrawn by its signer"}); err != nil {
		return WorkPlan{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return p, l.Stewards.Work.PutPlan(ctx, p)
}

// differs is why a standing order's run can't start as signed, "" when it can: an item's
// head no longer works, or works as another agent, or the ceiling it was signed with is
// above the tenant's now.
func (l Legwork) differs(ctx context.Context, p WorkPlan) (string, error) {
	for _, it := range p.Items {
		h, why, err := l.Stewards.HeadOf(ctx, it.Space, "")
		if err != nil {
			return "", err
		}
		if why != "" {
			return "the head of " + it.Space + " doesn't work now: " + why, nil
		}
		if h.Agent != it.Head {
			return it.Space + "'s head is another agent now", nil
		}
	}
	if p.CeilingUSD > l.ceiling() {
		return "its ceiling is above orchestrator_usd now", nil
	}
	return "", nil
}

// RunStanding is the business tick's part for standing orders (SB-7701): each due order runs
// a copy of its plan as its signer, or, when something differs, doesn't and tells them.
func (l Legwork) RunStanding(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	x := l.Stewards
	if x.Work == nil || x.Rescope == nil {
		return nil, nil
	}
	plans, err := x.Work.Plans(ctx, l.Agent.Tenant)
	if err != nil {
		return nil, fmt.Errorf("%w: plans: %v", ErrUnavailable, err)
	}
	zone := l.Zone
	if zone == nil {
		zone = time.UTC
	}
	day := now.In(zone)
	var out []WorkNotice
	for _, p := range plans {
		if p.Standing == nil || !p.Standing.Due(day) {
			continue
		}
		p.Standing.Last = day.Format("2006-01-02")
		why, err := l.differs(ctx, p)
		if err != nil {
			return nil, err
		}
		rctx, rs, rerr := x.Rescope(ctx, p.Owner, "company", false)
		if why == "" && (rerr != nil || !l.MayOrchestrate(rctx, rs)) {
			why = "its signer can't use the orchestrator now"
		}
		if why != "" {
			p.Standing.Skipped = p.Standing.Last
			if err := x.Work.PutPlan(ctx, p); err != nil {
				return nil, fmt.Errorf("%w: plans: %v", ErrUnavailable, err)
			}
			out = append(out, WorkNotice{To: []string{p.Owner}, Text: "A standing order didn't run today: " + why + ". Look at it, or withdraw it.", Key: "standing/" + p.ID + "/" + p.Standing.Last})
			continue
		}
		if err := x.Work.PutPlan(ctx, p); err != nil {
			return nil, fmt.Errorf("%w: plans: %v", ErrUnavailable, err)
		}
		run := WorkPlan{ID: l.NewID("op_"), Tenant: p.Tenant, Owner: p.Owner, Instruction: p.Instruction, State: PlanPlanned, CeilingUSD: p.CeilingUSD,
			At: now.UTC(), From: p.ID, Items: append([]WorkPlanItem(nil), p.Items...)}
		for i := range run.Items {
			run.Items[i].Work = ""
		}
		if err := x.Work.PutPlan(ctx, run); err != nil {
			return nil, fmt.Errorf("%w: plans: %v", ErrUnavailable, err)
		}
		if _, err := l.RunPlan(rctx, rs, run.ID); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// DraftFromPlan is the Monday part for the plan on one page (SB-7702): each target whose
// metric is off target, with no plan drafted for it in PlanQuietDays, gets a plan drafted for
// the plan's owner, from the target's name and the heads that work now alone.
func (l Legwork) DraftFromPlan(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	x := l.Stewards
	zone := l.Zone
	if zone == nil {
		zone = time.UTC
	}
	if now.In(zone).Weekday() != time.Monday || x.Work == nil || x.Rescope == nil || x.Owner == nil {
		return nil, nil
	}
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	plans, err := x.Work.Plans(ctx, l.Agent.Tenant)
	if err != nil {
		return nil, fmt.Errorf("%w: plans: %v", ErrUnavailable, err)
	}
	recent := map[string]bool{}
	for _, p := range plans {
		if p.Serves != "" && now.Sub(p.At) < PlanQuietDays*24*time.Hour {
			recent[p.Serves] = true
		}
	}
	var out []WorkNotice
	for _, name := range names {
		cand, err := x.candidates(ctx, []string{name}, RecordStrategy)
		if err != nil {
			return nil, err
		}
		for _, r := range cand {
			owner := strings.ToLower(strings.TrimSpace(frontMatter(r.c.Text)["owner"]))
			user, ok, err := x.Owner(ctx, owner)
			if err != nil || !ok {
				continue
			}
			octx, os, err := x.Rescope(ctx, user, SpaceKey(name), false)
			if err != nil {
				continue
			}
			view, err := x.Plan(octx, os, name)
			if err != nil || view.Plan == nil {
				continue
			}
			for _, it := range view.Plan.Items {
				key := name + "/" + it.Name
				off := it.MetricOK != nil && !*it.MetricOK
				if !off && !it.Warning || recent[key] { // SB-7803: early warnings too
					continue
				}
				p, err := l.draftFor(octx, os, user, key, it.Name, name, now)
				if err != nil {
					return nil, err
				}
				if p == nil {
					continue
				}
				recent[key] = true
				what := "is off target"
				if !off {
					what = "has an early warning"
				}
				out = append(out, WorkNotice{To: []string{user}, Text: "\"" + it.Name + "\" " + what + " in " + name + ": a plan is drafted for you to run, edit or dismiss.", Key: "plan-draft/" + p.ID})
			}
		}
	}
	return out, nil
}

// draftFor drafts a plan serving target key for its owner, nil when no head works.
func (l Legwork) draftFor(ctx context.Context, s tenancy.Scope, owner, key, target, space string, now time.Time) (*WorkPlan, error) {
	heads, err := l.Stewards.workingHeads(ctx)
	if err != nil || len(heads) == 0 {
		return nil, err
	}
	instruction := cut("Get the target \""+target+"\" of "+space+" back on track.", MaxOrchInstruction) // its name only, never the plan's text (LAW-09)
	items, err := l.planItems(ctx, s, instruction, heads)
	if err != nil {
		return nil, err
	}
	p := WorkPlan{ID: l.NewID("op_"), Tenant: l.Agent.Tenant, Owner: owner, Instruction: instruction, Items: items, State: PlanPlanned,
		CeilingUSD: l.ceiling(), At: now.UTC(), Serves: key}
	for i := range p.Items {
		p.Items[i].Bounds.USD = p.CeilingUSD / float64(len(p.Items))
	}
	if err := l.auditPlan(ctx, "sys_plan", p, hashOf(instruction)); err != nil {
		return nil, err
	}
	return &p, l.Stewards.Work.PutPlan(ctx, p)
}

// DismissPlan is its owner dismissing a drafted plan: it doesn't run, and its target isn't
// drafted for again for PlanQuietDays.
func (l Legwork) DismissPlan(ctx context.Context, s tenancy.Scope, id string) (WorkPlan, error) {
	p, err := l.ownPlan(ctx, s, id)
	if err != nil {
		return WorkPlan{}, err
	}
	if p.State != PlanPlanned {
		return p, fmt.Errorf("%w: only a plan that hasn't run is dismissed", ErrInvalid)
	}
	p.State = PlanStopped
	return p, l.Stewards.Work.PutPlan(ctx, p)
}
