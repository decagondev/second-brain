package ask

import (
	"context"
	"fmt"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// The yearly plan (sb-departments(7), The yearly plan; SB-6907): on the day a space's
// yearly_plan names, its stewards get next year's plan drafted by code from the year's own
// records: this year's targets and how their metrics moved, the business reviews, the open
// risks, the year's decisions and the lessons projects published, then the current plan on
// one page as a starting point. No model writes it and nothing replaces the plan: the
// stewards edit the draft and publish it as the new type: strategy note (LAW-29).

// DraftYearlyPlan is the yearly plan's draft kind, and AgentYearlyPlan what marks it.
const (
	DraftYearlyPlan = "yearly-plan"
	AgentYearlyPlan = "yearly-plan"
)

// The yearly plan's sections, in order.
const (
	YearTargets   = "This year's targets"
	YearReviews   = "Business reviews"
	YearRisks     = "Open risks"
	YearDecisions = "Decisions this year"
	YearLessons   = "Lessons"
	YearProposed  = "Next year's plan, to edit"
)

var yearOrder = []string{YearTargets, YearReviews, YearRisks, YearDecisions, YearLessons, YearProposed}

// DraftYearlyPlan drafts space name's plan for the year after now's as s (one of its
// stewards), and puts it in the space's queue.
func (x Stewards) DraftYearlyPlan(ctx context.Context, s tenancy.Scope, name string, now time.Time) (StewardQuestion, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return StewardQuestion{}, err
	}
	var b reviewBuilder
	plan, err := x.Plan(ctx, s, name)
	if err != nil {
		return StewardQuestion{}, err
	}
	sc, err := x.Scorecard(ctx, s, name)
	if err != nil {
		return StewardQuestion{}, err
	}
	if plan.Plan != nil {
		for _, it := range plan.Plan.Items {
			if it.Section != "year" {
				continue
			}
			line, srcs := it.Text, []string{plan.Plan.key}
			for _, r := range sc.Metrics {
				if it.Metric == "" || (norm(r.Title) != norm(it.Metric) && !strings.HasSuffix(norm(r.key), norm(it.Metric))) || len(r.Points) == 0 {
					continue
				}
				first, last := r.Points[0], r.Points[len(r.Points)-1]
				line += fmt.Sprintf(". %s went from %s in %s to %s in %s, against a target of %s (computed by code)", r.Title, formatNumber(first.Value), first.Period,
					formatNumber(last.Value), last.Period, formatNumber(r.Target))
				refs, err := x.metricRefs(ctx, r)
				if err != nil {
					return StewardQuestion{}, err
				}
				srcs = append(srcs, append(refs, r.key)...)
			}
			line += fmt.Sprintf(". %d goals, metrics or projects support it", len(it.Under))
			b.add(YearTargets, line+" ["+plan.Plan.Title+"]", srcs...)
		}
	}
	// The business reviews drafted for the space this year.
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	reviews := 0
	for _, q := range qs {
		if q.Thread != nil && q.Thread.Kind == DraftBusinessReview && q.At.Year() == now.Year() {
			reviews++
		}
	}
	if reviews > 0 {
		b.add(YearReviews, fmt.Sprintf("%d monthly business reviews were drafted this year; the published ones are under notes/%s/reviews/.", reviews, name))
	}
	rs, err := x.Risks(ctx, s, name)
	if err != nil {
		return StewardQuestion{}, err
	}
	for i, r := range rs.Risks {
		if i == 5 {
			break
		}
		b.add(YearRisks, fmt.Sprintf("%s: score %d of 25 [%s]", r.Title, r.Score, r.Title), r.key)
	}
	heads, _, err := x.headlines(ctx, s, name, time.Date(now.Year(), 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		return StewardQuestion{}, err
	}
	for _, h := range heads {
		if isDecision(h) {
			b.add(YearDecisions, h.Title+" ["+h.Title+"]", h.Kind+":"+h.SourceID)
		}
	}
	if x.ProjectsIn != nil {
		ps, err := x.ProjectsIn(ctx, name)
		if err != nil {
			return StewardQuestion{}, err
		}
		for _, p := range ps {
			if p.Closed == nil || p.Closed.Year() != now.Year() {
				continue
			}
			for _, l := range p.Lessons {
				doc := docOf(l.Cite)
				if open, err := x.Agent.openAll(ctx, s, []string{doc}); err != nil {
					return StewardQuestion{}, err
				} else if open {
					b.add(YearLessons, fmt.Sprintf("%s (project %s)", firstLine(l.Text), p.Name), doc)
				}
			}
		}
	}
	// The current plan, as the draft's starting point: its sections, to edit.
	if plan.Plan != nil {
		p := plan.Plan
		b.add(YearProposed, "Purpose: "+p.Purpose, p.key)
		if len(p.Values) > 0 {
			b.add(YearProposed, "Values: "+strings.Join(p.Values, "; "), p.key)
		}
		b.add(YearProposed, "Long-range target: "+p.LongRange, p.key)
		b.add(YearProposed, fmt.Sprintf("Targets for %d: to set, from the lines above", now.Year()+1))
	} else {
		b.add(YearProposed, "This space has no plan on one page yet: write one with type: strategy and its five sections.")
	}
	var all []string
	for _, l := range b.lines {
		all = append(all, l.Sources...)
	}
	label, err := x.Agent.labelOf(ctx, uniq(all))
	if err != nil {
		return StewardQuestion{}, err
	}
	text := linesText(b.lines, yearOrder, label)
	title := fmt.Sprintf("Yearly plan: %s, %d", name, now.Year()+1)
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: title, Space: SpaceKey(name), At: x.Now().UTC(),
		Thread: &SavedThread{Text: text, Agent: AgentYearlyPlan, Kind: DraftYearlyPlan, Release: x.Agent.Release, Asked: title, Sources: uniq(all), Lines: b.lines}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: sq.ID, State: "drafted",
		PayloadSHA256: hashOf(text), Reason: "yearly plan drafted", Space: name}); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return sq, x.Store.PutStewardQuestion(ctx, sq)
}
