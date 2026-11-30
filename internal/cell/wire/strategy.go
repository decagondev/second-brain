package wire

import (
	"context"
	"time"

	"example.com/second-brain/internal/adapters/chatapp/slackapp"
	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/manifest"
)

// Strategy you can trace (SB-6903 to SB-6907): the business tick's part for the plan. On a
// space's yearly_plan day, after 08:00, next year's plan is drafted once for its stewards,
// as the first active steward across the company, as the business review is.
func (c *Cell) strategy(ctx context.Context, m manifest.Tenant, name string, now time.Time, st *businessState) error {
	day := m.Spaces[name].YearlyPlan
	if day == "" {
		return nil
	}
	zone := workZone(m)
	local := now.In(zone)
	when, ok := ask.PlanDay(day, local.Year(), zone)
	if !ok || local.Before(when.Add(8*time.Hour)) || st.Yearly[name] >= local.Year() {
		return nil
	}
	user, err := c.firstSteward(ctx, m, ask.SpaceKey(name))
	if err != nil || user == "" {
		return err
	}
	s, err := c.ScopeAs(ctx, user, "")
	if err != nil {
		return nil //nolint:nilerr // the steward is gone by now: nothing to run as
	}
	if _, err := c.Parts().Stewards.DraftYearlyPlan(ctx, s, name, now); err != nil {
		return err
	}
	st.Yearly[name] = local.Year()
	return nil
}

// projectsIn are a space's projects, for the targets of its plan they support (SB-6904).
func (c *Cell) projectsIn(ctx context.Context, name string) ([]ask.Project, error) {
	all, err := c.Traces.Projects(ctx, c.Config.Tenant)
	var out []ask.Project
	for _, p := range all {
		if p.Space == name || p.Space == ask.SpaceKey(name) {
			out = append(out, p)
		}
	}
	return out, err
}

// agendaSkill is the instruction of a space's team-meeting skill, "" for none (SB-6902).
func agendaSkill(m manifest.Tenant) func(name string) string {
	return func(name string) string {
		if sk, ok := m.Effective(name).Skills[manifest.AgendaSkill]; ok {
			return sk.Instruction
		}
		return ""
	}
}

// withIssues gives the Teams bot's rules, when there is a bot, the stewards' service for
// /issue (SB-6902).
func withIssues(rules *slackapp.App, x ask.Stewards, chief slackapp.Chief) {
	if rules != nil {
		rules.Issues, rules.Chief, rules.Door = x, chief, x // SB-6902, SB-7303, SB-8103
	}
}
