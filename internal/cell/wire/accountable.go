package wire

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/kill"
	"example.com/second-brain/internal/core/manifest"
	"example.com/second-brain/internal/core/notify"
	"example.com/second-brain/internal/core/prompts"
	"example.com/second-brain/internal/core/reviews"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/errs"
)

// Every agent accountable (sb-agents(7), Value, Pause here, Spend caps; SB-4701 to SB-4703):
// value counted from the queues, traces and feedback; a pause is a kill switch scoped to a
// space; a cap is the month's traces against the manifest's monthly_usd.

// ownerUsers are the active users who answer for agent now: its owner's email, or its owner
// group's active members.
func (c *Cell) ownerUsers(ctx context.Context, agent string) ([]string, error) {
	owner := strings.TrimSpace(ask.AgentOwner(agent))
	name, isGroup := strings.CutPrefix(owner, "group:")
	if owner == "" || c.Directory == nil {
		return nil, nil
	}
	if !isGroup {
		ids, err := c.activeByEmail(ctx, owner)
		if err != nil || len(ids) != 1 {
			return nil, err // unknown, or two people: no one (LAW-12)
		}
		return ids, nil
	}
	ids, err := c.Directory.Members(ctx, c.Config.Tenant, name)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, id := range ids {
		if u, found, err := c.Directory.User(ctx, c.Config.Tenant, id); err == nil && found && u.Active {
			out = append(out, id)
		}
	}
	return out, nil
}

// monthStart is the first instant of now's month, UTC.
func monthStart(now time.Time) time.Time {
	n := now.UTC()
	return time.Date(n.Year(), n.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// monthSpend is each agent's spend this month, with the manifest's caps.
func (c *Cell) monthSpend(ctx context.Context, m manifest.Tenant, now time.Time, only []string) ([]ask.AgentSpend, error) {
	traces, err := c.Report.Traces(ctx, c.Config.Tenant, monthStart(now), now)
	if err != nil {
		return nil, err
	}
	return ask.MonthSpend(traces, now.UTC().Format("2006-01"), m.AgentCaps, only), nil
}

// agentCapped says agent is at its monthly cap; spend that can't be read is an error, which
// pauses its runs (SB-4703).
func (c *Cell) agentCapped(ctx context.Context, agent string) (bool, error) {
	m := c.Manifest()
	if _, ok := m.AgentCaps[agent]; !ok {
		return false, nil
	}
	sp, err := c.monthSpend(ctx, m, time.Now(), []string{agent})
	if err != nil {
		return true, err
	}
	return len(sp) == 1 && sp[0].Capped, nil
}

// agentValue is the agents' value over 12 weeks, for only those agents, or all when nil.
func (c *Cell) agentValue(ctx context.Context, only []string) (ask.ValueReport, error) {
	now := time.Now()
	from := now.Add(-ask.ValueWeeks * 7 * 24 * time.Hour)
	qs, err := c.Traces.StewardQuestionsBetween(ctx, c.Config.Tenant, from, now)
	if err != nil {
		return ask.ValueReport{}, err
	}
	traces, err := c.Report.Traces(ctx, c.Config.Tenant, from, now)
	if err != nil {
		return ask.ValueReport{}, err
	}
	fb, err := c.Traces.FeedbackBetween(ctx, c.Config.Tenant, from, now)
	if err != nil {
		return ask.ValueReport{}, err
	}
	rows := ask.AgentValue(qs, traces, fb, from, only)
	for i := range rows {
		rows[i].Paused = c.Kill.Paused(rows[i].Agent, rows[i].Space)
	}
	spend, err := c.monthSpend(ctx, c.Manifest(), now, only)
	if err != nil {
		return ask.ValueReport{}, err
	}
	goals := ask.GoalViews(goalDefs(c.Manifest()), qs, traces, fb, now, ask.GoalWeeks, only)
	return ask.ValueReport{Weeks: ask.ValueWeeks, From: from.UTC().Format("2006-01-02"), Rows: rows, Spend: spend, Goals: goals}, nil
}

// goalDefs are the manifest's agent goals as the ask core reads them (SB-5004).
func goalDefs(m manifest.Tenant) map[string]ask.GoalDef {
	out := map[string]ask.GoalDef{}
	for a, g := range m.AgentGoals {
		d := ask.GoalDef{Job: g.Job}
		for _, t := range g.Targets {
			d.Targets = append(d.Targets, ask.TargetDef{Metric: t.Metric, AtLeast: t.AtLeast, AtMost: t.AtMost})
		}
		out[a] = d
	}
	return out
}

// ownerValue is the value of the agents s owns.
func (c *Cell) ownerValue(ctx context.Context, s tenancy.Scope) (ask.ValueReport, error) {
	owned, err := c.Parts().Agent.OwnedAgents(ctx, s)
	if err != nil {
		return ask.ValueReport{}, err
	}
	if owned == nil {
		owned = []string{}
	}
	return c.agentValue(ctx, owned)
}

// agentAlerts are what to tell agents' owners now: a doubled discard rate last week, and
// 80% and 100% of a monthly cap (SB-4701, SB-4703).
func (c *Cell) agentAlerts(ctx context.Context, now time.Time) ([]notify.AgentAlert, error) {
	m := c.Manifest()
	zone, _ := manifest.DigestZone(m.Digest)
	var out []notify.AgentAlert
	qs, err := c.Traces.StewardQuestionsBetween(ctx, c.Config.Tenant, now.AddDate(0, 0, -21), now)
	if err != nil {
		return nil, err
	}
	for _, d := range ask.DoubledDiscards(qs, now, zone) {
		to, err := c.ownerUsers(ctx, d.Agent)
		if err != nil {
			return nil, err
		}
		out = append(out, notify.AgentAlert{Key: "discards-" + d.Agent + "-" + d.Week, To: to,
			Text: fmt.Sprintf("Twice as many drafts by %s were discarded last week: %d of %d", d.Agent, d.Discarded, d.Drafts)})
	}
	if goals := goalDefs(m); len(goals) > 0 { // SB-5004: a target missed two weeks running
		from := ask.WeekStart(now).AddDate(0, 0, -7*ask.GoalWeeks)
		traces, err := c.Report.Traces(ctx, c.Config.Tenant, from, now)
		if err != nil {
			return nil, err
		}
		fb, err := c.Traces.FeedbackBetween(ctx, c.Config.Tenant, from, now)
		if err != nil {
			return nil, err
		}
		gq, err := c.Traces.StewardQuestionsBetween(ctx, c.Config.Tenant, from, now)
		if err != nil {
			return nil, err
		}
		for _, ms := range ask.MissedTwice(ask.GoalViews(goals, gq, traces, fb, now, ask.GoalWeeks, nil)) {
			to, err := c.ownerUsers(ctx, ms.Agent)
			if err != nil {
				return nil, err
			}
			out = append(out, notify.AgentAlert{Key: "goal-" + ms.Agent + "-" + ms.Metric + "-" + ms.Since, To: to,
				Text: fmt.Sprintf("%s missed its %s target two weeks running", ms.Agent, strings.ReplaceAll(ms.Metric, "_", " "))})
		}
	}
	learn, err := c.learnAlerts(ctx, now) // SB-5005, SB-5006
	if err != nil {
		return nil, err
	}
	out = append(out, learn...)
	reach, err := c.reachAlerts(ctx) // SB-5406
	if err != nil {
		return nil, err
	}
	out = append(out, reach...)
	if len(m.AgentCaps) == 0 {
		return out, nil
	}
	spend, err := c.monthSpend(ctx, m, now, nil)
	if err != nil {
		return nil, err
	}
	for _, s := range spend {
		if s.MonthlyUSD == nil || *s.MonthlyUSD <= 0 || s.SpentUSD < 0.8**s.MonthlyUSD {
			continue
		}
		to, err := c.ownerUsers(ctx, s.Agent)
		if err != nil {
			return nil, err
		}
		if s.Capped {
			out = append(out, notify.AgentAlert{Key: "cap100-" + s.Agent + "-" + s.Month, To: to,
				Text: s.Agent + " has spent its monthly budget: its drafts and routines pause until next month"})
			continue
		}
		out = append(out, notify.AgentAlert{Key: "cap80-" + s.Agent + "-" + s.Month, To: to,
			Text: fmt.Sprintf("%s has used %d%% of its monthly budget", s.Agent, int(100*s.SpentUSD / *s.MonthlyUSD))})
	}
	return out, nil
}

// pauseAgent pauses (on) or resumes agent in space name for s, a steward there or its
// owner: the kill switch agent:AGENT@NAME, audited with the reason, and the owner told.
func (c *Cell) pauseAgent(ctx context.Context, s tenancy.Scope, name, agent, reason string, on bool) error {
	via, err := c.Parts().Stewards.PauseVia(ctx, s, name, agent)
	if err != nil {
		return err
	}
	reason = strings.Join(strings.Fields(reason), " ")
	if !on && reason == "" {
		reason = "resumed"
	}
	if reason == "" || len([]rune(reason)) > ask.MaxPauseReason {
		return fmt.Errorf("%w: a reason is 1 to %d characters", ask.ErrInvalid, ask.MaxPauseReason)
	}
	if via != "" && !c.featureOn(ctx, s.User(), "branch-moderators") { // SB-5106: a pilot feature
		return ask.ErrNotSteward
	}
	if via != "" {
		reason += " (branch moderator of " + via + ")" // SB-5105: audited with the branch
	}
	ctl := kill.Control{Store: c.Kill.Store, Audit: c.Audit, Now: time.Now}
	change := ctl.Unkill
	if on {
		change = ctl.Kill
	}
	if err := change(ctx, c.Config.Tenant, kill.PauseScope(agent, name), reason, s.User()); err != nil {
		return fmt.Errorf("%w: %v", ask.ErrUnavailable, err)
	}
	if err := c.Kill.Refresh(ctx); err != nil {
		return fmt.Errorf("%w: %v", ask.ErrUnavailable, err)
	}
	if !on {
		return nil
	}
	to, err := c.ownerUsers(ctx, agent)
	if err != nil {
		return nil //nolint:nilerr // paused; the owner can't be found to tell
	}
	for _, id := range to {
		_ = c.tell(ctx, id, notify.KindAgent, agent+" was paused in "+name+": "+reason) // best effort: the pause stands
	}
	return nil
}

// agentFacts are what an agent review reads (SB-4705): the department agents, their tools,
// and each agent's and trigger's last use in each space over the review window.
func (c *Cell) agentFacts(ctx context.Context, now time.Time) (reviews.AgentFacts, error) {
	from := now.Add(-reviews.UseWindow)
	qs, err := c.Traces.StewardQuestionsBetween(ctx, c.Config.Tenant, from, now)
	if err != nil {
		return reviews.AgentFacts{}, err
	}
	traces, err := c.Report.Traces(ctx, c.Config.Tenant, from, now)
	if err != nil {
		return reviews.AgentFacts{}, err
	}
	last := ask.LastUses(qs, traces)
	return reviews.AgentFacts{
		Department: func(a string) bool { _, ok := ask.Departments[a]; return ok },
		Tools: func(a string) []string {
			d, _ := ask.AgentDefOf(a)
			return d.Tools
		},
		LastUse: func(space, item string) (time.Time, bool) {
			at, ok := last[space+"\x00"+item]
			return at, ok
		},
	}, nil
}

// RunAgentReviews opens the quarter's agent reviews that don't exist yet, each audited
// (SB-4705).
func (c *Cell) RunAgentReviews(ctx context.Context, now time.Time) ([]reviews.Review, error) {
	if c.Reviews == nil {
		return nil, nil
	}
	f, err := c.agentFacts(ctx, now)
	if err != nil {
		return nil, fmt.Errorf("wire: agent reviews: %w", err)
	}
	opened, err := reviews.RunAgents(ctx, c.Manifest(), now, f, c.Reviews, c.NewID)
	if err != nil {
		return nil, err
	}
	for _, r := range opened {
		unused := 0
		for _, it := range r.Items {
			if it.Unused {
				unused++
			}
		}
		if _, err := c.Audit.Write(ctx, audit.Event{Actor: "sys_jobs", Kind: "access", Subject: r.ID, State: "opened",
			Reason: fmt.Sprintf("agent review %s: %d items, %d unused", r.Quarter, len(r.Items), unused), Space: "spc_" + r.Space}); err != nil {
			return nil, fmt.Errorf("wire: agent review %s can't be audited: %w", r.ID, err)
		}
	}
	return opened, nil
}

// AgentRecord is agent's signed record (SB-4707), counted from everything the cell keeps:
// traces, queues, feedback, the audit log's kill rows and the agent reviews.
func (c *Cell) AgentRecord(ctx context.Context, name string) (ask.SignedRecord, error) {
	def, ok := ask.AgentDefOf(name)
	if !ok {
		return ask.SignedRecord{}, fmt.Errorf("%w: no agent %q in the bundle", ask.ErrInvalid, name)
	}
	now := time.Now()
	from := time.Unix(0, 0)
	tenant := c.Config.Tenant
	in := ask.RecordInputs{Tenant: tenant, Release: c.Release, Now: now, Def: def, OwnerInactive: !c.ownerActive(ctx, def.Owner), Caps: c.Manifest().AgentCaps}
	if g, ok := goalDefs(c.Manifest())[name]; ok {
		in.Goal = &g
	}
	var err error
	if in.Traces, err = c.Report.Traces(ctx, tenant, from, now); err != nil {
		return ask.SignedRecord{}, fmt.Errorf("%w: traces: %v", ask.ErrUnavailable, err)
	}
	if in.Questions, err = c.Traces.StewardQuestionsBetween(ctx, tenant, from, now); err != nil {
		return ask.SignedRecord{}, fmt.Errorf("%w: questions: %v", ask.ErrUnavailable, err)
	}
	if in.Feedback, err = c.Traces.FeedbackBetween(ctx, tenant, from, now); err != nil {
		return ask.SignedRecord{}, fmt.Errorf("%w: feedback: %v", ask.ErrUnavailable, err)
	}
	if in.Audit, err = c.Audit.Store.Range(ctx, 1, 1<<30); err != nil {
		return ask.SignedRecord{}, fmt.Errorf("%w: audit: %v", ask.ErrUnavailable, err)
	}
	if err := c.recordActing(ctx, &in); err != nil { // SB-7602
		return ask.SignedRecord{}, err
	}
	if c.Reviews != nil {
		if in.Reviews, err = c.Reviews.List(ctx); err != nil {
			return ask.SignedRecord{}, fmt.Errorf("%w: reviews: %v", ask.ErrUnavailable, err)
		}
	}
	if in.EvalHeld, err = c.evalHeld(); err != nil {
		return ask.SignedRecord{}, fmt.Errorf("%w: eval hold: %v", ask.ErrUnavailable, err)
	}
	if p, err := prompts.Get(def.Prompt); err == nil {
		sum := sha256.Sum256([]byte(p.Text))
		in.PromptSHA256 = hex.EncodeToString(sum[:])
	}
	reach, err := c.AgentReach(ctx, name) // SB-5406
	if err != nil {
		return ask.SignedRecord{}, fmt.Errorf("%w: reach: %v", ask.ErrUnavailable, err)
	}
	in.Reach = &reach
	sg, err := c.AnchorSigner(ctx)
	if err != nil {
		return ask.SignedRecord{}, fmt.Errorf("%w: %v", ask.ErrUnavailable, err)
	}
	return ask.SignRecord(ask.BuildRecord(in), sg, now)
}

// agentRecordCP is GET /v1/cell/agents/NAME/record for sb agents record (SB-4707).
func (c *Cell) agentRecordCP(w http.ResponseWriter, r *http.Request) {
	if !c.guardControlPlane(w, r) {
		return
	}
	sr, err := c.AgentRecord(r.Context(), r.PathValue("name"))
	switch {
	case errors.Is(err, ask.ErrInvalid):
		refuseJSON(w, errs.EINVAL, "No agent of that name in the bundle.")
		return
	case err != nil:
		refuseJSON(w, errs.EUNAVAIL, "The agent's record can't be made right now.")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(sr)
}

// recordActing reads the act path's records for an agent's record (SB-7602).
func (c *Cell) recordActing(ctx context.Context, in *ask.RecordInputs) error {
	tenant := c.Config.Tenant
	var err error
	if in.Grants, err = c.Traces.Grants(ctx, tenant); err != nil {
		return fmt.Errorf("%w: grants: %v", ask.ErrUnavailable, err)
	}
	if in.Hires, err = c.Traces.Hires(ctx, tenant); err != nil {
		return fmt.Errorf("%w: hires: %v", ask.ErrUnavailable, err)
	}
	if in.Autonomy, err = c.Traces.Autonomies(ctx, tenant); err != nil {
		return fmt.Errorf("%w: levels: %v", ask.ErrUnavailable, err)
	}
	if in.StandIns, err = c.Traces.StandIns(ctx, tenant); err != nil {
		return fmt.Errorf("%w: stand-ins: %v", ask.ErrUnavailable, err)
	}
	if in.Acts, err = c.Traces.ActsIn(ctx, tenant, ""); err != nil {
		return fmt.Errorf("%w: acts: %v", ask.ErrUnavailable, err)
	}
	return nil
}

// pauseEverywhere pauses agent in every space named, as s, with reason (SB-7704: Stop this
// agent), and tells its owners once.
func (c *Cell) pauseEverywhere(ctx context.Context, s tenancy.Scope, agent string, spaces []string, reason string) error {
	ctl := kill.Control{Store: c.Kill.Store, Audit: c.Audit, Now: time.Now}
	for _, name := range spaces {
		if err := ctl.Kill(ctx, c.Config.Tenant, kill.PauseScope(agent, name), cutReason(reason), s.User()); err != nil {
			return fmt.Errorf("%w: %v", ask.ErrUnavailable, err)
		}
	}
	if err := c.Kill.Refresh(ctx); err != nil {
		return fmt.Errorf("%w: %v", ask.ErrUnavailable, err)
	}
	if to, err := c.ownerUsers(ctx, agent); err == nil {
		for _, id := range to {
			_ = c.tell(ctx, id, notify.KindAgent, agent+" was stopped everywhere: "+cutReason(reason)) // best effort: the stop stands
		}
	}
	return nil
}

// cutReason is a pause's reason within ask.MaxPauseReason.
func cutReason(r string) string {
	if rs := []rune(r); len(rs) > ask.MaxPauseReason {
		return string(rs[:ask.MaxPauseReason])
	}
	return r
}
