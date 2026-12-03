package ask

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/tenancy"
)

// The plan on one page (sb-departments(7), The plan on one page; SB-6903, SB-6904): a
// document with type: strategy is a space's plan: why it exists, what it values, where it
// means to be in a few years, this year's targets and this quarter's priorities. Goals,
// metrics and projects name the target or priority they support:, so the plan shows what
// serves each part of it, and the work that serves nothing. The plan stays in the source;
// the brain reads it like any document and never writes one (rule 21).

// RecordStrategy is a plan's record type.
const RecordStrategy = "strategy"

// The plan's sections, by their headings.
const (
	PlanPurpose    = "Purpose"
	PlanValues     = "Values"
	PlanLongRange  = "Long-range target"
	PlanYear       = "This year's targets"
	PlanPriorities = "This quarter's priorities"
)

// PlanSections are the plan's sections in order.
var PlanSections = []string{PlanPurpose, PlanValues, PlanLongRange, PlanYear, PlanPriorities}

// MaxPlanItems is the most targets or priorities a plan lists, and MaxPlanLine the longest
// line of one.
const (
	MaxPlanItems = 12
	MaxPlanLine  = 200
)

// PlanTarget is one of a plan's targets or priorities: its name, the line it is written as,
// and the metric it names, if any.
type PlanTarget struct {
	Name   string `json:"name"`
	Text   string `json:"text"`
	Metric string `json:"metric,omitempty"`
}

// StrategyMeta is what a plan says.
type StrategyMeta struct {
	Owner, ReviewBy string
	Purpose         string
	Values          []string
	LongRange       string
	Year            []PlanTarget
	Priorities      []PlanTarget
}

var (
	planHeadRe   = regexp.MustCompile(`(?m)^#{1,3}\s+(.+?)\s*$`)
	planMetricRe = regexp.MustCompile(`\[metric:\s*([^\]]+)\]`)
)

// ParseStrategy reads a plan: ok false for a document that isn't one; problems say what is
// missing, for its owner. Its sections are the body's headings named as PlanSections, in
// any order and case; a target or priority is one list item, named by the text before its
// first colon (or the whole item), with [metric: NAME] naming the metric it is measured by.
func ParseStrategy(text string) (StrategyMeta, []string, bool) {
	fm := frontMatter(text)
	if !strings.EqualFold(fm["type"], RecordStrategy) {
		return StrategyMeta{}, nil, false
	}
	m := StrategyMeta{Owner: strings.ToLower(fm["owner"]), ReviewBy: fm["review_by"]}
	var problems []string
	if m.Owner == "" {
		problems = append(problems, "owner is missing")
	}
	secs := planSections(bodyOf(text))
	m.Purpose = cut(strings.Join(strings.Fields(secs[PlanPurpose]), " "), 2*MaxPlanLine)
	for _, it := range listItems(secs[PlanValues]) {
		m.Values = append(m.Values, cut(it, MaxPlanLine))
	}
	m.LongRange = cut(strings.Join(strings.Fields(secs[PlanLongRange]), " "), 2*MaxPlanLine)
	m.Year = planTargets(secs[PlanYear])
	m.Priorities = planTargets(secs[PlanPriorities])
	for _, s := range PlanSections {
		if strings.TrimSpace(secs[s]) == "" {
			problems = append(problems, "section "+s+" is missing")
		}
	}
	return m, problems, true
}

// planSections are a plan body's sections by their names in PlanSections.
func planSections(body string) map[string]string {
	out := map[string]string{}
	idx := planHeadRe.FindAllStringSubmatchIndex(body, -1)
	for i, loc := range idx {
		head := strings.TrimSpace(body[loc[2]:loc[3]])
		end := len(body)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		for _, s := range PlanSections {
			if norm(s) == norm(strings.ReplaceAll(head, "’", "'")) {
				out[s] = strings.TrimSpace(body[loc[1]:end])
			}
		}
	}
	return out
}

func listItems(sec string) []string {
	var out []string
	for _, mm := range listItemRe.FindAllStringSubmatch(sec, MaxPlanItems) {
		if it := strings.TrimSpace(mm[1]); it != "" {
			out = append(out, it)
		}
	}
	return out
}

func planTargets(sec string) []PlanTarget {
	var out []PlanTarget
	for _, it := range listItems(sec) {
		t := PlanTarget{}
		if mm := planMetricRe.FindStringSubmatch(it); mm != nil {
			t.Metric = strings.TrimSpace(mm[1])
			it = strings.TrimSpace(planMetricRe.ReplaceAllString(it, ""))
		}
		t.Text = cut(it, MaxPlanLine)
		name, _, _ := strings.Cut(it, ":")
		t.Name = cut(strings.TrimSpace(name), 80)
		out = append(out, t)
	}
	return out
}

// Supporter is a goal, metric or project that names the target it supports.
type Supporter struct {
	Kind   string `json:"kind"` // goal, metric or project
	Cite   string `json:"cite,omitempty"`
	Title  string `json:"title"`
	Space  string `json:"space"`
	Status string `json:"status,omitempty"`
	key    string
}

// PlanItem is one target or priority with what supports it.
type PlanItem struct {
	PlanTarget
	Section  string      `json:"section"` // year or quarter
	Under    []Supporter `json:"under"`
	Nothing  bool        `json:"nothing,omitempty"` // nothing the reader can see supports it
	MetricOK *bool       `json:"metric_on_target,omitempty"`
	// Warning is an early warning on its metric: off pace for the quarter or outside its
	// usual range (SB-6906), which gets a plan drafted like an off-target one (SB-7803).
	Warning bool `json:"early_warning,omitempty"`
}

// PlanView is one plan as its reader sees it.
type PlanView struct {
	Cite      string     `json:"cite"`
	Title     string     `json:"title"`
	URL       string     `json:"url,omitempty"`
	Space     string     `json:"space"`
	Owner     string     `json:"owner"`
	ReviewBy  string     `json:"review_by,omitempty"`
	Purpose   string     `json:"purpose"`
	Values    []string   `json:"values"`
	LongRange string     `json:"long_range"`
	Items     []PlanItem `json:"items"`
	Problems  []string   `json:"problems,omitempty"` // for its owner only
	key       string
	meta      StrategyMeta
}

// PlanResponse is GET /v1/spaces/NAME/plan: the space's plan, the plans above it the
// reader can open, and, for its stewards, what supports nothing.
type PlanResponse struct {
	Space string     `json:"space"`
	Plan  *PlanView  `json:"plan,omitempty"`
	Above []PlanView `json:"above"`
	// Hidden counts the goals, metrics and projects naming a target that the reader can't
	// open: counted, never shown (LAW-35).
	Hidden int `json:"hidden"`
	// Unlinked are, for the space's stewards, the goals that support nothing in the plan
	// or a plan above it; Older the plans an earlier version left in the space, for the
	// owner to retire.
	Unlinked []Supporter `json:"unlinked,omitempty"`
	Older    []string    `json:"older,omitempty"`
}

// strategies are a space's plans s may open, newest first (by when the brain first saw
// them).
func (x Stewards) strategies(ctx context.Context, s tenancy.Scope, name string) ([]record, error) {
	cand, err := x.candidates(ctx, []string{name}, RecordStrategy)
	if err != nil {
		return nil, err
	}
	open, _, err := x.Agent.allowedRecords(ctx, s, cand)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(open, func(i, j int) bool {
		if !open[i].c.Seen.Equal(open[j].c.Seen) {
			return open[i].c.Seen.After(open[j].c.Seen)
		}
		return open[i].key < open[j].key
	})
	return open, nil
}

// planOf is a record's plan view, its items not yet filled.
func (x Stewards) planOf(ctx context.Context, r record) PlanView {
	m, problems, _ := ParseStrategy(r.c.Text)
	res := x.Agent.result(ctx, nil, r.c)
	v := PlanView{Cite: r.c.Cite, Title: res.Title, URL: res.URL, Space: r.space, Owner: m.Owner, ReviewBy: m.ReviewBy, Purpose: m.Purpose,
		Values: m.Values, LongRange: m.LongRange, Items: []PlanItem{}, Problems: problems, key: r.key, meta: m}
	if v.Values == nil {
		v.Values = []string{}
	}
	if v.Title == "" {
		v.Title = r.c.SourceID
	}
	for _, t := range m.Year {
		v.Items = append(v.Items, PlanItem{PlanTarget: t, Section: "year", Under: []Supporter{}})
	}
	for _, t := range m.Priorities {
		v.Items = append(v.Items, PlanItem{PlanTarget: t, Section: "quarter", Under: []Supporter{}})
	}
	return v
}

// Plan is space name's plan for one of its members, with each target's goals, metrics and
// projects, and the plans of the spaces above it they can open (SB-6903, SB-6904).
func (x Stewards) Plan(ctx context.Context, s tenancy.Scope, name string) (PlanResponse, error) {
	if err := x.member(ctx, s, name); err != nil {
		return PlanResponse{}, err
	}
	out := PlanResponse{Space: name, Above: []PlanView{}}
	plans, err := x.strategies(ctx, s, name)
	if err != nil {
		return out, err
	}
	mine := x.emailSet(ctx, s.User())
	var views []*PlanView
	if len(plans) > 0 {
		v := x.planOf(ctx, plans[0])
		out.Plan = &v
		views = append(views, out.Plan)
		for _, older := range plans[1:] {
			if mine[v.Owner] || x.isSteward(ctx, s, name) {
				out.Older = append(out.Older, older.c.Cite)
			}
		}
		if !mine[v.Owner] {
			out.Plan.Problems = nil
		}
	}
	// The plans above: the department's, then the company's, each the newest the reader
	// can open.
	if x.Parent != nil {
		seen := map[string]bool{name: true}
		for p := x.Parent(name); p != "" && !seen[p]; p = x.Parent(p) {
			seen[p] = true
			ps, err := x.strategies(ctx, s, p)
			if err != nil {
				return out, err
			}
			if len(ps) > 0 {
				v := x.planOf(ctx, ps[0])
				v.Problems = nil
				out.Above = append(out.Above, v)
			}
		}
		for i := range out.Above {
			views = append(views, &out.Above[i])
		}
	}
	// What supports each target: goals, metrics (and their values) and projects of the
	// space and its teams the reader can open.
	sups, hidden, err := x.supporters(ctx, s, name)
	if err != nil {
		return out, err
	}
	out.Hidden = hidden
	sc, err := x.Scorecard(ctx, s, name)
	if err != nil {
		return out, err
	}
	linked := map[string]bool{}
	for _, v := range views {
		for i := range v.Items {
			it := &v.Items[i]
			for _, sp := range sups {
				if supportsTarget(sp.target, it.Name) {
					it.Under = append(it.Under, sp.Supporter)
					linked[sp.key] = true
				}
			}
			if it.Metric != "" {
				for _, r := range sc.Metrics {
					if norm(r.Title) != norm(it.Metric) && !strings.HasSuffix(norm(r.key), norm(it.Metric)) {
						continue
					}
					if r.Green != nil {
						g := *r.Green
						it.MetricOK = &g
					}
					it.Warning = it.Warning || (r.Pace != nil && r.OffPace) || (r.OutOfRange && len(r.Usual) == 2)
				}
			}
			it.Nothing = len(it.Under) == 0
		}
	}
	if x.isSteward(ctx, s, name) {
		for _, sp := range sups {
			if sp.Kind == RecordGoal && !linked[sp.key] {
				out.Unlinked = append(out.Unlinked, sp.Supporter)
			}
		}
	}
	return out, nil
}

// RecordGoal is a goal's record type.
const RecordGoal = "goal"

type supporter struct {
	Supporter
	target string
}

// supportsTarget says whether a supports: value names a target: its name, or the start of
// its text, case and space blind.
func supportsTarget(value, target string) bool {
	v, t := norm(value), norm(target)
	return v != "" && t != "" && (v == t || strings.HasPrefix(v, t) || strings.HasPrefix(t, v) && len(v) >= 4)
}

// supporters are the goals, metrics and projects of space name and its teams s may open,
// each with the target it names (goals with none too, to list them), and how many naming a
// target s can't open.
func (x Stewards) supporters(ctx context.Context, s tenancy.Scope, name string) ([]supporter, int, error) {
	var out []supporter
	hidden := 0
	for _, typ := range []string{RecordGoal, RecordMetric} {
		recs, h, err := x.records(ctx, s, name, typ, true)
		if err != nil {
			return nil, 0, err
		}
		hidden += h
		for _, r := range recs {
			target := strings.TrimSpace(r.fm["supports"])
			if target == "" && typ != RecordGoal {
				continue
			}
			res := x.Agent.result(ctx, nil, r.c)
			title := res.Title
			if title == "" {
				title = r.c.SourceID
			}
			out = append(out, supporter{Supporter: Supporter{Kind: typ, Cite: r.c.Cite, Title: title, Space: r.space, Status: strings.ToLower(r.fm["status"]), key: r.key}, target: target})
		}
	}
	if x.ProjectsIn != nil {
		ps, err := x.ProjectsIn(ctx, name)
		if err != nil {
			return nil, 0, err
		}
		for _, p := range ps {
			if p.Supports == "" || p.State != ProjectOpen {
				continue
			}
			if p.Lead != s.User() && !x.isSteward(ctx, s, name) {
				hidden++
				continue
			}
			out = append(out, supporter{Supporter: Supporter{Kind: "project", Title: p.Name, Space: strings.TrimPrefix(p.Space, "spc_"), Status: p.State, key: "project:" + p.ID}, target: p.Supports})
		}
	}
	return out, hidden, nil
}

// isSteward says whether s is a steward of space name now.
func (x Stewards) isSteward(ctx context.Context, s tenancy.Scope, name string) bool {
	_, _, err := x.steward(ctx, s, name)
	return err == nil
}

// PlanDay is the day a yearly_plan MM-DD falls on in year, in zone; ok false for a bad one.
func PlanDay(mmdd string, year int, zone *time.Location) (time.Time, bool) {
	t, err := time.ParseInLocation("2006-01-02", fmt.Sprintf("%04d-%s", year, strings.TrimSpace(mmdd)), zoneOr(zone))
	return t, err == nil
}

// IsSteward says whether s is a steward of space name now (SB-9402).
func (x Stewards) IsSteward(ctx context.Context, s tenancy.Scope, name string) bool {
	return x.isSteward(ctx, s, name)
}
