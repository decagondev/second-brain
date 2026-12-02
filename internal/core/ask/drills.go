package ask

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/policy"
	"example.com/second-brain/internal/core/tenancy"
)

// Drill the company (sb-agents(7), Drill the company; SB-8601 to SB-8606).
//
// A drill runs a bad week through the staff before it happens. Code copies a space's last
// DrillDays of work (its items and the requests to its roles) and its roles (holders,
// delegates, agents and who each reports to), applies the scenario's events (a holder away,
// an agent paused, a rush, a stale source, a source vendor down, a customer escalating) and
// works the copy day by day at each role's hands, as SimulateDrill. It calls no model and no
// tool, and it reads only copies: nothing is queued, sent, moved or kept but the drill's own
// record (LAW-46). The report is counts by role: what was done, stuck, held for a tap and
// past a promise, and whom it would have climbed to, beside the same 30 days without the
// events.
//
// Five drills come with every space; more are drafted from its incident reviews and the
// roles that changed hands, and a steward confirms one before it runs (SB-8602). Each
// role's cover is shown by code, with the roles where one absence stops work flagged
// (SB-8603). A change (a hire, a space moved, a grant, a procedure) is replayed the same way
// before it is decided (SB-8604), demand is forecast by arithmetic against each role's
// hands (SB-8605), and each department drills once a quarter with its findings proposed as
// issues (SB-8606).

// The drill limits.
const (
	DrillDays       = 30
	MaxDrillEvents  = 10
	MaxDrillCases   = 2000
	DefaultPerDay   = 3.0 // a person's items a day, when the history can't say
	ForecastWeeks   = 4
	HistoryWeeks    = 13
	DrillHistoryMax = 20
)

// The kinds of a drill's event.
const (
	EventAway     = "away"     // the role's holders are away; a delegate covers
	EventPaused   = "paused"   // the role's agent is paused
	EventRush     = "rush"     // the role's requests come Factor times over
	EventStale    = "stale"    // the role's sources go stale: its agent's acts wait for a tap
	EventDown     = "down"     // a source vendor is down: its items arrive when it is back
	EventEscalate = "escalate" // Count more requests to the role on Day
)

// RecordDrill is a drill kept as a document in the space (SB-9004): front matter type: drill
// and name, and one list item per event, "KIND ROLE-or-SOURCE day N [days N] [factor N]
// [count N]", such as "- away accounts-payable day 0 days 7".
const RecordDrill = "drill"

var drillEventRe = regexp.MustCompile(`^(away|paused|rush|stale|down|escalate)\s+([a-z0-9][a-z0-9-]{0,40})\s+day\s+(\d{1,2})((?:\s+(?:days|factor|count)\s+\d{1,3})*)\s*$`)
var drillOptRe = regexp.MustCompile(`(days|factor|count)\s+(\d{1,3})`)

// ParseDrill reads a drill document (pure); ok false for anything else, or one with an
// event it can't read.
func ParseDrill(text, sourceID string) (DrillScenario, bool) {
	fm := frontMatter(text)
	if !strings.EqualFold(fm["type"], RecordDrill) {
		return DrillScenario{}, false
	}
	name := strings.ToLower(strings.TrimSpace(fm["name"]))
	if name == "" {
		base := sourceID[strings.LastIndex(sourceID, "/")+1:]
		name = strings.ToLower(strings.TrimSuffix(base, ".md"))
	}
	if !roleNameRe.MatchString(name) {
		return DrillScenario{}, false
	}
	sc := DrillScenario{Name: name, Title: firstLine(strings.TrimLeft(strings.TrimSpace(bodyOf(text)), "# ")), From: "document", Events: []DrillEvent{}}
	for _, it := range listItems(bodyOf(text)) {
		m := drillEventRe.FindStringSubmatch(strings.ToLower(strings.TrimSpace(it)))
		if m == nil {
			return DrillScenario{}, false
		}
		e := DrillEvent{Kind: m[1], Day: atoi(m[3])}
		if e.Kind == EventDown {
			e.Source = m[2]
		} else {
			e.Role = m[2]
		}
		for _, o := range drillOptRe.FindAllStringSubmatch(m[4], -1) {
			switch o[1] {
			case "days":
				e.Days = atoi(o[2])
			case "factor":
				e.Factor = atoi(o[2])
			case "count":
				e.Count = atoi(o[2])
			}
		}
		if e.Day >= DrillDays {
			return DrillScenario{}, false
		}
		sc.Events = append(sc.Events, e)
	}
	if len(sc.Events) == 0 || len(sc.Events) > 20 {
		return DrillScenario{}, false
	}
	return sc, true
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		n = n*10 + int(r-'0')
	}
	return n
}

// documentDrills are space name's drill documents.
func (x Stewards) documentDrills(ctx context.Context, name string) ([]DrillScenario, error) {
	cand, err := x.candidates(ctx, []string{name}, RecordDrill)
	if err != nil {
		return nil, err
	}
	out := []DrillScenario{}
	for _, r := range cand {
		if sc, ok := ParseDrill(r.c.Text, r.c.SourceID); ok {
			sc.From = "document:" + r.c.Cite
			out = append(out, sc)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// DrillEvent is one timed event of a scenario: from Day (0 the window's first) for Days.
type DrillEvent struct {
	Kind   string `json:"kind"`
	Role   string `json:"role,omitempty"`
	Source string `json:"source,omitempty"` // for down: where items come from (request, ticket, mail…)
	Day    int    `json:"day"`
	Days   int    `json:"days,omitempty"`
	Factor int    `json:"factor,omitempty"`
	Count  int    `json:"count,omitempty"`
}

// DrillScenario is a drill: its events and where it came from.
type DrillScenario struct {
	Name   string       `json:"name"`
	Title  string       `json:"title"`
	From   string       `json:"from"` // built-in, incident:ID, handover:ID or a steward
	Events []DrillEvent `json:"events"`
}

// DrillRole is a role as the drill copies it.
type DrillRole struct {
	Name        string  `json:"name"`
	ReportsTo   string  `json:"reports_to,omitempty"`
	Holders     int     `json:"holders"`
	Delegate    bool    `json:"delegate"`
	Agent       bool    `json:"agent"`
	PerDay      float64 `json:"per_day"`       // one person's items a day
	AgentPerDay float64 `json:"agent_per_day"` // its agent's
}

// DrillCase is one copied piece of work.
type DrillCase struct {
	Role    string        `json:"role"`
	At      time.Time     `json:"at"`
	From    string        `json:"from"`
	Promise time.Duration `json:"promise,omitempty"`
}

// DrillInput is everything a drill reads: copies.
type DrillInput struct {
	From   time.Time    `json:"from"`
	Days   int          `json:"days"`
	Roles  []DrillRole  `json:"roles"`
	Cases  []DrillCase  `json:"cases"`
	Events []DrillEvent `json:"events"`
}

// DrillRoleResult is one role's drill: counts, never a person (LAW-44).
type DrillRoleResult struct {
	Role     string `json:"role"`
	Cases    int    `json:"cases"`
	Done     int    `json:"done"`
	Stuck    int    `json:"stuck"`
	Held     int    `json:"held"`
	Missed   int    `json:"promises_missed"`
	ClimbsTo string `json:"climbs_to,omitempty"` // the role it reports to, or "stewards"
	// Without is the same role over the same days without the events.
	WithoutStuck  int `json:"without_stuck"`
	WithoutMissed int `json:"without_missed"`
}

// DrillResult is a drill's report.
type DrillResult struct {
	Roles    []DrillRoleResult `json:"roles"`
	Findings []DrillFinding    `json:"findings"`
	Method   string            `json:"method"`
}

// DrillFinding is one thing a drill broke, with a proposed fix.
type DrillFinding struct {
	Role string `json:"role"`
	What string `json:"what"`
	Fix  string `json:"fix"`
}

// DrillMethod is how a drill works.
const DrillMethod = "the last 30 days' items and requests, copied and worked day by day at each role's hands (its holders at their own pace, a delegate while they are away, its agent at the space's max_working) with the scenario's events applied, beside the same days without them; no model, no tool, nothing written but this record"

func clone(in DrillInput) DrillInput {
	out := in
	out.Roles = append([]DrillRole{}, in.Roles...)
	out.Cases = append([]DrillCase{}, in.Cases...)
	out.Events = append([]DrillEvent{}, in.Events...)
	return out
}

// SimulateDrill works in, with its events, and without them. Pure: it never changes in.
func SimulateDrill(in DrillInput) DrillResult {
	with := simulate(clone(in), true)
	without := simulate(clone(in), false)
	out := DrillResult{Roles: []DrillRoleResult{}, Findings: []DrillFinding{}, Method: DrillMethod}
	for i, r := range with {
		r.WithoutStuck, r.WithoutMissed = without[i].Stuck, without[i].Missed
		out.Roles = append(out.Roles, r)
	}
	byName := map[string]DrillRole{}
	for _, r := range in.Roles {
		byName[r.Name] = r
	}
	for _, r := range out.Roles {
		worse := r.Stuck > r.WithoutStuck || r.Missed > r.WithoutMissed
		if !worse && r.Held == 0 {
			continue
		}
		dr := byName[r.Role]
		what := fmt.Sprintf("%d stuck (%d without the drill), %d promises missed (%d without), %d held for a tap", r.Stuck, r.WithoutStuck, r.Missed, r.WithoutMissed, r.Held)
		fix := "add hands to " + r.Role + ": another holder, or a higher max_working for its agent"
		switch {
		case !dr.Delegate && !dr.Agent:
			what += "; no delegate and no working agent"
			fix = "name a delegate for " + r.Role
		case !dr.Agent:
			fix = "hire an agent for " + r.Role
		case r.Held > 0 && !worse:
			fix = "keep " + r.Role + "'s sources fresh, or grant its agent what it holds for"
		}
		out.Findings = append(out.Findings, DrillFinding{Role: r.Role, What: what, Fix: fix})
	}
	return out
}

// active says whether day (from the window's start) falls in e.
func (e DrillEvent) active(day int) bool {
	days := e.Days
	if days <= 0 {
		days = 1
	}
	return day >= e.Day && day < e.Day+days
}

// drillItem is one copied piece of work in a drill, and the day it arrives.
type drillItem struct {
	role    string
	at      time.Time
	promise time.Duration
	arrive  int
}

// drillArrivals are in's cases as they arrive with the events applied: a vendor down
// holds them back, a rush copies them, an escalation adds more.
func drillArrivals(in DrillInput, day0 time.Time, known map[string]bool) []drillItem {
	dayOf := func(t time.Time) int { return int(t.Sub(day0).Hours() / 24) }
	var out []drillItem
	add := func(it drillItem) {
		if known[it.role] {
			out = append(out, it)
		}
	}
	for _, c := range in.Cases {
		it := drillItem{role: c.Role, at: c.At, promise: c.Promise, arrive: dayOf(c.At)}
		for _, e := range in.Events {
			if e.Kind == EventDown && e.active(it.arrive) && (e.Source == "" || e.Source == c.From) {
				it.arrive = e.Day + max(e.Days, 1) // it comes in when the vendor is back
			}
		}
		add(it)
		for _, e := range in.Events {
			if e.Kind == EventRush && e.Role == c.Role && e.active(dayOf(c.At)) {
				for k := 1; k < max(e.Factor, 1); k++ {
					add(it)
				}
			}
		}
	}
	for _, e := range in.Events {
		if e.Kind == EventEscalate {
			at := day0.AddDate(0, 0, e.Day).Add(10 * time.Hour)
			for k := 0; k < e.Count; k++ {
				add(drillItem{role: e.Role, at: at, arrive: e.Day})
			}
		}
	}
	return out
}

// dayHands are role r's people's and agent's hands on day d, and whether its sources are stale.
func dayHands(r DrillRole, events []DrillEvent, d int) (people, agent float64, stale bool) {
	held, working := float64(r.Holders), r.Agent
	for _, e := range events {
		if e.Role != r.Name || !e.active(d) {
			continue
		}
		switch e.Kind {
		case EventAway:
			held = 0
			if r.Delegate {
				held = 1
			}
		case EventPaused:
			working = false
		case EventStale:
			stale = true
		}
	}
	if working {
		agent = r.AgentPerDay
	}
	return held * r.PerDay, agent, stale
}

// workDay works up to the day's hands of queue q, counting into rr; the rest is returned.
func workDay(q []drillItem, people, agent float64, stale bool, carry *float64, doneAt time.Time, rr *DrillRoleResult) []drillItem {
	*carry += people + agent
	n := min(int(math.Floor(*carry)), len(q))
	*carry = min(*carry-float64(n), people+agent)
	for k := 0; k < n; k++ {
		it := q[k]
		if stale && agent > 0 && float64(k) >= people {
			rr.Held++ // its agent's act waits for a tap: done by a person later, if at all
			continue
		}
		rr.Done++
		if it.promise > 0 && doneAt.After(it.at.Add(it.promise)) {
			rr.Missed++
		}
	}
	return q[n:]
}

func simulate(in DrillInput, events bool) []DrillRoleResult {
	if !events {
		in.Events = nil
	}
	day0 := time.Date(in.From.Year(), in.From.Month(), in.From.Day(), 0, 0, 0, 0, time.UTC)
	res, known := map[string]*DrillRoleResult{}, map[string]bool{}
	for _, r := range in.Roles {
		to := r.ReportsTo
		if to == "" {
			to = "stewards"
		}
		res[r.Name], known[r.Name] = &DrillRoleResult{Role: r.Name, ClimbsTo: to}, true
	}
	arrivals := drillArrivals(in, day0, known)
	queues, carry := map[string][]drillItem{}, map[string]float64{}
	for d := 0; d < in.Days; d++ {
		for _, it := range arrivals {
			if it.arrive == d {
				queues[it.role] = append(queues[it.role], it)
			}
		}
		if wd := day0.AddDate(0, 0, d).Weekday(); wd == time.Saturday || wd == time.Sunday {
			continue
		}
		for _, r := range in.Roles {
			if len(queues[r.Name]) == 0 {
				continue
			}
			people, agent, stale := dayHands(r, in.Events, d)
			c := carry[r.Name]
			queues[r.Name] = workDay(queues[r.Name], people, agent, stale, &c, day0.AddDate(0, 0, d).Add(17*time.Hour), res[r.Name])
			carry[r.Name] = c
		}
	}
	end := day0.AddDate(0, 0, in.Days)
	for role, q := range queues {
		res[role].Stuck += len(q)
		for _, it := range q {
			if it.promise > 0 && end.After(it.at.Add(it.promise)) {
				res[role].Missed++
			}
		}
	}
	for _, it := range arrivals {
		res[it.role].Cases++
		if it.arrive >= in.Days {
			res[it.role].Stuck++ // it never came in before the window ended
		}
	}
	out := make([]DrillRoleResult, 0, len(in.Roles))
	for _, r := range in.Roles {
		out = append(out, *res[r.Name])
	}
	return out
}

// drillInput copies space name's last DrillDays of work and its roles, as of now.
func (x Stewards) drillInput(ctx context.Context, name string, now time.Time) (DrillInput, error) {
	from := now.AddDate(0, 0, -DrillDays)
	in := DrillInput{From: from, Days: DrillDays, Roles: []DrillRole{}, Cases: []DrillCase{}}
	cand, err := x.candidates(ctx, []string{name}, RecordRole)
	if err != nil {
		return in, err
	}
	delegates, agents := map[string]bool{}, map[string]bool{}
	if x.Work != nil {
		sis, err := x.Work.StandIns(ctx, x.Agent.Tenant)
		if err != nil {
			return in, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
		}
		for _, si := range sis {
			if si.Space != name {
				continue
			}
			agents[si.Role] = true
			if si.Delegate != "" {
				delegates[si.Role] = true
			}
		}
	}
	var items []WorkItem
	if x.Work != nil {
		if items, err = x.Work.WorkIn(ctx, x.Agent.Tenant, name); err != nil {
			return in, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
		}
	}
	seen := map[string]bool{}
	for _, r := range cand {
		m, ok := ParseRole(r.c.Text, r.c.SourceID)
		if !ok || seen[m.Name] {
			continue
		}
		seen[m.Name] = true
		active, _, err := x.activeHolders(ctx, m.Holders)
		if err != nil {
			return in, err
		}
		in.Roles = append(in.Roles, DrillRole{Name: m.Name, ReportsTo: m.ReportsTo, Holders: len(active), Delegate: delegates[m.Name],
			Agent: m.Agent != "" && agents[m.Name], PerDay: DefaultPerDay, AgentPerDay: float64(x.maxWorking(name))})
	}
	sort.Slice(in.Roles, func(i, j int) bool { return in.Roles[i].Name < in.Roles[j].Name })
	taken := map[string]bool{}
	for _, w := range items {
		if w.From == FromRequest {
			taken[w.Source] = true
		}
		if w.Role == "" || w.At.Before(from) || len(in.Cases) == MaxDrillCases {
			continue
		}
		c := DrillCase{Role: w.Role, At: w.At, From: w.From}
		if w.PromisedBy != nil {
			c.Promise = w.PromisedBy.Sub(w.At)
		}
		in.Cases = append(in.Cases, c)
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return in, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	for _, q := range qs {
		if q.Request == nil || q.Role == nil || taken[q.ID] || q.At.Before(from) || len(in.Cases) == MaxDrillCases {
			continue
		}
		c := DrillCase{Role: q.Role.Name, At: q.At, From: FromRequest}
		if q.Request.PromisedBy != nil {
			c.Promise = q.Request.PromisedBy.Sub(q.At)
		}
		in.Cases = append(in.Cases, c)
	}
	sort.Slice(in.Cases, func(i, j int) bool { return in.Cases[i].At.Before(in.Cases[j].At) })
	return in, nil
}

// busiest is the role with the most cases, or the first role.
func busiest(in DrillInput) string {
	n := map[string]int{}
	for _, c := range in.Cases {
		n[c.Role]++
	}
	best := ""
	for _, r := range in.Roles {
		if best == "" || n[r.Name] > n[best] {
			best = r.Name
		}
	}
	return best
}

// BuiltInDrills are the five drills every space has, on its own roles (SB-8602).
func BuiltInDrills(in DrillInput) []DrillScenario {
	if len(in.Roles) == 0 {
		return []DrillScenario{}
	}
	role := busiest(in)
	head := ""
	for _, r := range in.Roles {
		if r.ReportsTo == "" && (head == "" || r.Name < head) {
			head = r.Name
		}
	}
	source := FromRequest
	n := map[string]int{}
	for _, c := range in.Cases {
		n[c.From]++
		if n[c.From] > n[source] {
			source = c.From
		}
	}
	return []DrillScenario{
		{Name: "holder-leaves", Title: "The holder of " + role + " leaves", From: "built-in", Events: []DrillEvent{{Kind: EventAway, Role: role, Day: 0, Days: DrillDays}}},
		{Name: "month-end-rush", Title: role + "'s requests triple at month end", From: "built-in", Events: []DrillEvent{{Kind: EventRush, Role: role, Day: DrillDays - 5, Days: 5, Factor: 3}}},
		{Name: "vendor-down", Title: "Where " + source + " items come from is down for two days", From: "built-in", Events: []DrillEvent{{Kind: EventDown, Source: source, Day: 10, Days: 2}}},
		{Name: "head-away", Title: "The holder of " + head + " is away for a week", From: "built-in", Events: []DrillEvent{{Kind: EventAway, Role: head, Day: 7, Days: 7}}},
		{Name: "customer-escalates", Title: "A key customer escalates to " + role, From: "built-in", Events: []DrillEvent{{Kind: EventEscalate, Role: role, Day: 14, Count: 10}}},
	}
}

// drillFixes is what a drafted scenario proposes from what went wrong (SB-8602).
func (x Stewards) draftedDrills(ctx context.Context, name string) ([]DrillScenario, error) {
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	confirmed := map[string]bool{}
	for _, q := range qs {
		if q.Drill != nil && q.Drill.Scenario != nil {
			confirmed[q.Drill.Scenario.From] = true
		}
	}
	vendors := []string{"drive", "slack", "zendesk", "jira", "linear", "github", "gitlab", "hubspot", "sharepoint", "confluence", "mail", "teams", "mattermost", "box", "dropbox"}
	var out []DrillScenario
	for _, q := range qs {
		switch {
		case q.Thread != nil && (q.Thread.Kind == DraftReview || q.Thread.Kind == DraftIncident) && !confirmed["incident:"+q.ID]:
			text := strings.ToLower(q.Question + " " + q.Thread.Text)
			for _, v := range vendors {
				if strings.Contains(text, v) {
					out = append(out, DrillScenario{Name: "incident-" + q.ID, Title: firstLine("Like the incident: " + q.Question), From: "incident:" + q.ID,
						Events: []DrillEvent{{Kind: EventDown, Day: 10, Days: 2}}})
					break
				}
			}
		case q.Handover != nil && !confirmed["handover:"+q.ID]:
			out = append(out, DrillScenario{Name: "handover-" + q.ID, Title: "The holder of " + q.Handover.Role + " leaves again", From: "handover:" + q.ID,
				Events: []DrillEvent{{Kind: EventAway, Role: q.Handover.Role, Day: 0, Days: DrillDays}}})
		}
	}
	return out, nil
}

// DrillMeta marks a drill in a space's queue: a confirmed scenario, or a run's record.
type DrillMeta struct {
	Scenario *DrillScenario `json:"scenario,omitempty"`
	Run      *DrillRun      `json:"run,omitempty"`
}

// DrillRun is the one record a drill keeps.
type DrillRun struct {
	Scenario DrillScenario `json:"scenario"`
	By       string        `json:"by"` // who ran it, or rhythm
	At       time.Time     `json:"at"`
	Result   DrillResult   `json:"result"`
}

// mayDrill is a steward of space name or an operator.
func (x Stewards) mayDrill(ctx context.Context, s tenancy.Scope, name string) error {
	if _, _, err := x.steward(ctx, s, name); err == nil {
		return nil
	}
	if x.Policy.Authorise(ctx, s, "admin", policy.Entity{Type: "Cell", ID: x.Agent.Tenant, Tenant: x.Agent.Tenant}, nil).Decision == policy.Allow {
		return nil
	}
	return fmt.Errorf("%w: only a steward of %s or an operator drills it", ErrNotSteward, name)
}

// DrillList is GET /v1/spaces/NAME/drills.
type DrillList struct {
	Space     string          `json:"space"`
	BuiltIn   []DrillScenario `json:"built_in"`
	Documents []DrillScenario `json:"documents"` // SB-9004: type: drill documents
	Drafted   []DrillScenario `json:"drafted"`
	Confirmed []DrillScenario `json:"confirmed"`
	Runs      []DrillRunView  `json:"runs"`
}

// DrillRunView is a run on the scorecard (SB-8606).
type DrillRunView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Title    string `json:"title"`
	At       string `json:"at"`
	Stuck    int    `json:"stuck"`
	Missed   int    `json:"promises_missed"`
	Findings int    `json:"findings"`
}

// Drills is space name's drills and its runs, newest first, for a steward or operator.
func (x Stewards) Drills(ctx context.Context, s tenancy.Scope, name string) (DrillList, error) {
	if err := x.mayDrill(ctx, s, name); err != nil {
		return DrillList{}, err
	}
	in, err := x.drillInput(ctx, name, x.Now().UTC())
	if err != nil {
		return DrillList{}, err
	}
	out := DrillList{Space: name, BuiltIn: BuiltInDrills(in), Confirmed: []DrillScenario{}, Runs: []DrillRunView{}}
	if out.Documents, err = x.documentDrills(ctx, name); err != nil { // SB-9004
		return DrillList{}, err
	}
	if out.Drafted, err = x.draftedDrills(ctx, name); err != nil {
		return DrillList{}, err
	}
	if out.Drafted == nil {
		out.Drafted = []DrillScenario{}
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return DrillList{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	for _, q := range qs {
		switch {
		case q.Drill == nil:
		case q.Drill.Scenario != nil:
			out.Confirmed = append(out.Confirmed, *q.Drill.Scenario)
		case q.Drill.Run != nil && len(out.Runs) < DrillHistoryMax:
			v := DrillRunView{ID: q.ID, Name: q.Drill.Run.Scenario.Name, Title: q.Drill.Run.Scenario.Title, At: q.Drill.Run.At.Format(time.DateOnly), Findings: len(q.Drill.Run.Result.Findings)}
			for _, r := range q.Drill.Run.Result.Roles {
				v.Stuck += r.Stuck
				v.Missed += r.Missed
			}
			out.Runs = append(out.Runs, v)
		}
	}
	return out, nil
}

// ConfirmDrill is a steward keeping a drafted scenario, or writing one, so it can run.
func (x Stewards) ConfirmDrill(ctx context.Context, s tenancy.Scope, name string, sc DrillScenario) (DrillScenario, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return DrillScenario{}, err
	}
	in, err := x.drillInput(ctx, name, x.Now().UTC())
	if err != nil {
		return DrillScenario{}, err
	}
	drafted, err := x.draftedDrills(ctx, name)
	if err != nil {
		return DrillScenario{}, err
	}
	for _, d := range drafted {
		if d.Name == sc.Name && len(sc.Events) == 0 {
			sc = d
		}
	}
	if err := validScenario(sc, in); err != nil {
		return DrillScenario{}, err
	}
	if sc.From == "" {
		sc.From = s.User()
	}
	q := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Space: SpaceKey(name), At: x.Now().UTC(),
		Question: firstLine("Drill kept: " + sc.Title), Drill: &DrillMeta{Scenario: &sc},
		Reply: &StewardReply{By: s.User(), Text: "kept", Cites: []string{}, At: x.Now().UTC()}}
	if err := x.Store.PutStewardQuestion(ctx, q); err != nil {
		return DrillScenario{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	return sc, nil
}

func validScenario(sc DrillScenario, in DrillInput) error {
	if sc.Name == "" || len(sc.Name) > 60 || sc.Title == "" || len(sc.Events) == 0 || len(sc.Events) > MaxDrillEvents {
		return fmt.Errorf("%w: a drill has a name, a title and 1 to %d events", ErrInvalid, MaxDrillEvents)
	}
	roles := map[string]bool{}
	for _, r := range in.Roles {
		roles[r.Name] = true
	}
	for _, e := range sc.Events {
		switch e.Kind {
		case EventAway, EventPaused, EventRush, EventStale, EventEscalate:
			if !roles[e.Role] {
				return fmt.Errorf("%w: no role %q here", ErrInvalid, e.Role)
			}
		case EventDown:
		default:
			return fmt.Errorf("%w: no event kind %q", ErrInvalid, e.Kind)
		}
		if e.Day < 0 || e.Day >= DrillDays || e.Days < 0 || e.Days > DrillDays || e.Factor > 10 || e.Count > 100 {
			return fmt.Errorf("%w: an event's day, days, factor or count is out of range", ErrInvalid)
		}
	}
	return nil
}

// RunDrill runs drill name (built-in, drafted-and-kept, or kept) on space name, sealed
// (LAW-46): its only write is its record.
func (x Stewards) RunDrill(ctx context.Context, s tenancy.Scope, name, drill string) (DrillRun, error) {
	if err := x.mayDrill(ctx, s, name); err != nil {
		return DrillRun{}, err
	}
	return x.runDrill(ctx, s.User(), name, drill)
}

func (x Stewards) runDrill(ctx context.Context, by, name, drill string) (DrillRun, error) {
	now := x.Now().UTC()
	in, err := x.drillInput(ctx, name, now)
	if err != nil {
		return DrillRun{}, err
	}
	var sc *DrillScenario
	for _, b := range BuiltInDrills(in) {
		if b.Name == drill {
			b := b
			sc = &b
		}
	}
	if sc == nil {
		qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
		if err != nil {
			return DrillRun{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		for _, q := range qs {
			if q.Drill != nil && q.Drill.Scenario != nil && q.Drill.Scenario.Name == drill {
				c := *q.Drill.Scenario
				sc = &c
				break
			}
		}
	}
	if sc == nil { // SB-9004: a drill document in the space
		docs, err := x.documentDrills(ctx, name)
		if err != nil {
			return DrillRun{}, err
		}
		for _, d := range docs {
			if d.Name == drill {
				d := d
				sc = &d
			}
		}
	}
	if sc == nil {
		return DrillRun{}, fmt.Errorf("%w: no drill %q kept here (a drafted one is kept first)", ErrNotFound, drill)
	}
	in.Events = sc.Events
	run := DrillRun{Scenario: *sc, By: by, At: now, Result: SimulateDrill(in)}
	q := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: SpaceKey(name), At: now,
		Question: firstLine("Drill run: " + sc.Title), Drill: &DrillMeta{Run: &run},
		Reply: &StewardReply{By: RuleAsker, Text: "run", Cites: []string{}, At: now}}
	if err := x.Store.PutStewardQuestion(ctx, q); err != nil {
		return DrillRun{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: by, Kind: "access", Subject: q.ID, State: "drilled",
		Reason: "drill " + sc.Name + ", sealed", Space: auditSpace(SpaceKey(name))}); err != nil {
		return DrillRun{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return run, nil
}

// CoverLine is one role's cover, in order (SB-8603).
type CoverLine struct {
	Role      string `json:"role"`
	Holders   int    `json:"holders"`
	Delegate  bool   `json:"delegate"`
	Agent     bool   `json:"agent"`
	ReportsTo string `json:"reports_to,omitempty"`
	// Single marks a role where one absence stops work: one holder or none, no delegate and
	// no working agent.
	Single bool `json:"single"`
}

// CoverList is GET /v1/spaces/NAME/cover.
type CoverList struct {
	Space  string      `json:"space"`
	Lines  []CoverLine `json:"lines"`
	Method string      `json:"method"`
}

// CoverMethod is how cover is worked out.
const CoverMethod = "each role's active holders, the delegate one of them named, its agent working as a holder, and the role it reports to; a role is single when one absence stops it: at most one holder, no delegate and no working agent"

// CoverOf is space name's roles' cover, for a member; it counts roles, never people.
func (x Stewards) CoverOf(ctx context.Context, s tenancy.Scope, name string) (CoverList, error) {
	if err := x.member(ctx, s, name); err != nil {
		return CoverList{}, err
	}
	in, err := x.drillInput(ctx, name, x.Now().UTC())
	if err != nil {
		return CoverList{}, err
	}
	return coverOf(name, in), nil
}

func coverOf(name string, in DrillInput) CoverList {
	out := CoverList{Space: name, Lines: []CoverLine{}, Method: CoverMethod}
	for _, r := range in.Roles {
		out.Lines = append(out.Lines, CoverLine{Role: r.Name, Holders: r.Holders, Delegate: r.Delegate, Agent: r.Agent, ReportsTo: r.ReportsTo,
			Single: r.Holders <= 1 && !r.Delegate && !r.Agent})
	}
	return out
}

// ReplayChange is POST /v1/spaces/NAME/replay: a change to replay over the last 30 days.
type ReplayChange struct {
	Kind   string `json:"kind"` // hire, grant, procedure, move
	Role   string `json:"role,omitempty"`
	Parent string `json:"parent,omitempty"` // for move
}

// The changes a replay knows.
const (
	ChangeHire      = "hire"
	ChangeGrant     = "grant"
	ChangeProcedure = "procedure"
	ChangeMove      = "move"
)

// ReplayResult is what a change would have changed over the last 30 days, by role (SB-8604).
type ReplayResult struct {
	Change ReplayChange      `json:"change"`
	Before []DrillRoleResult `json:"before"`
	After  []DrillRoleResult `json:"after"`
	// Climbs are the misses that would climb somewhere else after a move.
	Climbs int    `json:"climbs_rerouted"`
	Method string `json:"method"`
}

// ReplayMethod is how a change is replayed.
const ReplayMethod = "the last 30 days' items and requests, copied and worked day by day as a drill does, once as the staff is and once as it would be after the change; no model, no tool, nothing written"

// Replay is a change to space name replayed, sealed, for a steward or operator.
func (x Stewards) Replay(ctx context.Context, s tenancy.Scope, name string, ch ReplayChange) (ReplayResult, error) {
	if err := x.mayDrill(ctx, s, name); err != nil {
		return ReplayResult{}, err
	}
	in, err := x.drillInput(ctx, name, x.Now().UTC())
	if err != nil {
		return ReplayResult{}, err
	}
	return ReplayOn(in, ch)
}

// ReplayOn replays ch over in. Pure.
func ReplayOn(in DrillInput, ch ReplayChange) (ReplayResult, error) {
	out := ReplayResult{Change: ch, Method: ReplayMethod}
	before := simulate(clone(in), false)
	after := clone(in)
	found := ch.Kind == ChangeMove
	for i := range after.Roles {
		if after.Roles[i].Name != ch.Role {
			continue
		}
		found = true
		switch ch.Kind {
		case ChangeHire:
			after.Roles[i].Agent = true
		case ChangeGrant, ChangeProcedure: // its agent's acts no longer wait for a tap: it does them
			after.Roles[i].Agent = true
		default:
			return ReplayResult{}, fmt.Errorf("%w: no change kind %q", ErrInvalid, ch.Kind)
		}
	}
	if !found {
		return ReplayResult{}, fmt.Errorf("%w: no role %q here", ErrInvalid, ch.Role)
	}
	res := simulate(after, false)
	if ch.Kind == ChangeMove { // the space's top roles climb to the new parent's stewards
		for i := range res {
			if res[i].ClimbsTo == "stewards" && (res[i].Missed > 0 || res[i].Stuck > 0) {
				out.Climbs += res[i].Missed + res[i].Stuck
				res[i].ClimbsTo = "stewards of " + ch.Parent
			}
		}
	}
	out.Before, out.After = before, res
	return out, nil
}

// DemandLine is one role's demand ahead (SB-8605): its inputs and its forecast, by week.
type DemandLine struct {
	Role         string    `json:"role"`
	WeeklyMean   float64   `json:"weekly_mean"`
	MonthEndRate float64   `json:"month_end_rate"` // month-end weeks over the rest, 1 for none
	Forecast     []float64 `json:"forecast"`       // the next ForecastWeeks
	Capacity     float64   `json:"capacity"`       // a week's hands
	Over         bool      `json:"over_capacity"`
	// Known are the known dates that lift a week (SB-9004): a project the role staffs
	// ending, an account's renewal it handles.
	Known []string `json:"known,omitempty"`
}

// KnownDate is a day that lifts a role's demand that week (SB-9004).
type KnownDate struct {
	Role string
	Day  time.Time
	Why  string
}

// DemandList is GET /v1/spaces/NAME/demand.
type DemandList struct {
	Space  string       `json:"space"`
	Lines  []DemandLine `json:"lines"`
	Method string       `json:"method"`
}

// DemandMethod is how demand is forecast.
const DemandMethod = "each role's items and requests a week over the last 13 weeks, their mean, and for a week holding a month's end that mean times the role's month-end weeks over its other weeks; capacity is five working days of its holders at 3 items a day and its agent at the space's max_working"

// Demand is space name's demand ahead, for a member.
func (x Stewards) Demand(ctx context.Context, s tenancy.Scope, name string) (DemandList, error) {
	if err := x.member(ctx, s, name); err != nil {
		return DemandList{}, err
	}
	now := x.Now().UTC()
	in, err := x.drillInput(ctx, name, now)
	if err != nil {
		return DemandList{}, err
	}
	cases, err := x.history(ctx, name, now.AddDate(0, 0, -7*HistoryWeeks))
	if err != nil {
		return DemandList{}, err
	}
	known, err := x.knownDates(ctx, name, now)
	if err != nil {
		return DemandList{}, err
	}
	return DemandList{Space: name, Lines: ForecastDemand(in.Roles, cases, now, known...), Method: DemandMethod}, nil
}

// knownDates are the days ahead that lift space name's roles (SB-9004): each open project's
// end for the roles it is staffed with, and each account's renewal for the role that
// handles renewals.
func (x Stewards) knownDates(ctx context.Context, name string, now time.Time) ([]KnownDate, error) {
	var out []KnownDate
	until := now.AddDate(0, 0, 7*ForecastWeeks)
	if x.ProjectsIn != nil {
		ps, err := x.ProjectsIn(ctx, name)
		if err != nil {
			return nil, err
		}
		for _, p := range ps {
			d, err := time.Parse(time.DateOnly, p.Ends)
			if err != nil || p.State != ProjectOpen || d.Before(now) || !d.Before(until) {
				continue
			}
			for _, r := range p.Roles {
				if sp, role, ok := strings.Cut(r, "/"); ok && sp == name {
					out = append(out, KnownDate{Role: role, Day: d, Why: "project " + p.Name + " ends " + p.Ends})
				}
			}
		}
	}
	first, texts, err := x.spaceDocs(ctx, name, time.Time{})
	if err != nil {
		return nil, err
	}
	role, found := "", false
	for k, c := range first {
		f := accountFacts(c, texts[k])
		d, err := time.Parse(time.DateOnly, f.Renewal)
		if c.Kind != "crm" || err != nil || d.Before(now) || !d.Before(until) {
			continue
		}
		if role == "" && !found {
			m, ok, err := x.owningRole(ctx, name, "renewals accounts customers renew")
			if err != nil {
				return nil, err
			}
			role, found = m.Name, ok
		}
		if found {
			out = append(out, KnownDate{Role: role, Day: d, Why: "renewal of " + f.Name + " on " + f.Renewal})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Day.Before(out[j].Day) || out[i].Day.Equal(out[j].Day) && out[i].Why < out[j].Why
	})
	return out, nil
}

// history are space name's cases since from, as a drill copies them.
func (x Stewards) history(ctx context.Context, name string, from time.Time) ([]DrillCase, error) {
	var out []DrillCase
	if x.Work != nil {
		items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, name)
		if err != nil {
			return nil, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
		}
		for _, w := range items {
			if w.Role != "" && !w.At.Before(from) {
				out = append(out, DrillCase{Role: w.Role, At: w.At, From: w.From})
			}
		}
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	for _, q := range qs {
		if q.Request != nil && q.Role != nil && !q.At.Before(from) {
			out = append(out, DrillCase{Role: q.Role.Name, At: q.At, From: FromRequest})
		}
	}
	return out, nil
}

// monthEndWeek says whether the week starting at start holds a month's last day.
func monthEndWeek(start time.Time) bool {
	return start.AddDate(0, 0, 6).Month() != start.Month()
}

// ForecastDemand forecasts each role's next ForecastWeeks from cases, a week with a known
// date for the role lifted by one more week's mean (at least one item) each. Pure.
func ForecastDemand(roles []DrillRole, cases []DrillCase, now time.Time, known ...KnownDate) []DemandLine {
	start := now.AddDate(0, 0, -7*HistoryWeeks)
	out := []DemandLine{}
	for _, r := range roles {
		weeks := make([]float64, HistoryWeeks)
		for _, c := range cases {
			if c.Role != r.Name || c.At.Before(start) || !c.At.Before(now) {
				continue
			}
			if w := int(c.At.Sub(start).Hours() / (24 * 7)); w >= 0 && w < HistoryWeeks {
				weeks[w]++
			}
		}
		sum, endSum, endN, restSum, restN := 0.0, 0.0, 0, 0.0, 0
		for i, v := range weeks {
			sum += v
			if monthEndWeek(start.AddDate(0, 0, 7*i)) {
				endSum, endN = endSum+v, endN+1
			} else {
				restSum, restN = restSum+v, restN+1
			}
		}
		l := DemandLine{Role: r.Name, WeeklyMean: round1(sum / HistoryWeeks), MonthEndRate: 1}
		if endN > 0 && restN > 0 && restSum > 0 {
			l.MonthEndRate = round1((endSum / float64(endN)) / (restSum / float64(restN)))
		}
		agent := 0.0
		if r.Agent {
			agent = r.AgentPerDay
		}
		l.Capacity = round1(5 * (float64(r.Holders)*r.PerDay + agent))
		for w := 0; w < ForecastWeeks; w++ {
			f := sum / HistoryWeeks
			if monthEndWeek(now.AddDate(0, 0, 7*w)) {
				f *= l.MonthEndRate
			}
			from, to := now.AddDate(0, 0, 7*w), now.AddDate(0, 0, 7*(w+1))
			for _, k := range known {
				if k.Role == r.Name && !k.Day.Before(from) && k.Day.Before(to) {
					f += math.Max(1, sum/HistoryWeeks)
					l.Known = append(l.Known, k.Why)
				}
			}
			l.Forecast = append(l.Forecast, round1(f))
			l.Over = l.Over || f > l.Capacity
		}
		out = append(out, l)
	}
	return out
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// DrillRhythm is the business tick's part for SB-8606: on a quarter's first working day,
// each space with stewards and roles (sb-space(5) drills not off) runs one drill, chosen by
// code: the first single role's holder away, else the built-ins in turn by quarter. Its
// head's holder (or its stewards) get the result as a draft, and each finding is proposed
// as an issue with its fix.
func (x Stewards) DrillRhythm(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	if now.Month()%3 != 1 || now.Day() > 3 || now.Weekday() == time.Saturday || now.Weekday() == time.Sunday {
		return nil, nil
	}
	quarter := fmt.Sprintf("%d-Q%d", now.Year(), (int(now.Month())-1)/3+1)
	spaces, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	var out []WorkNotice
	for _, name := range spaces {
		if x.DrillsOn != nil && !x.DrillsOn(name) {
			continue
		}
		if _, _, ok := x.Facts(SpaceKey(name)); !ok {
			continue
		}
		qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
		if err != nil {
			return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		done := false
		for _, q := range qs {
			done = done || (q.Drill != nil && q.Drill.Run != nil && q.Drill.Run.By == "rhythm:"+quarter)
		}
		if done {
			continue
		}
		in, err := x.drillInput(ctx, name, now)
		if err != nil {
			return nil, err
		}
		built := BuiltInDrills(in)
		if len(built) == 0 {
			continue
		}
		pick := built[(int(now.Month())-1)/3%len(built)].Name
		for _, c := range coverOf(name, in).Lines {
			if c.Single {
				pick = "single-" + c.Role
				sc := DrillScenario{Name: pick, Title: "The holder of " + c.Role + " is away for the last two weeks", From: "rhythm", Events: []DrillEvent{{Kind: EventAway, Role: c.Role, Day: DrillDays - 14, Days: 14}}}
				q := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: SpaceKey(name), At: now.UTC(),
					Question: firstLine("Drill kept: " + sc.Title), Drill: &DrillMeta{Scenario: &sc}, Reply: &StewardReply{By: RuleAsker, Text: "kept", Cites: []string{}, At: now.UTC()}}
				if err := x.Store.PutStewardQuestion(ctx, q); err != nil {
					return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
				}
				break
			}
		}
		run, err := x.runDrill(ctx, "rhythm:"+quarter, name, pick)
		if err != nil {
			return nil, err
		}
		for _, f := range run.Result.Findings {
			if _, err := x.ProposeIssue(ctx, name, "drill:"+quarter+":"+f.Role, firstLine(fmt.Sprintf("Drill %s: %s: %s. Proposed: %s.", quarter, f.Role, f.What, f.Fix))); err != nil {
				return nil, err
			}
		}
		to := x.usersOf(ctx, x.stewardEmails(ctx, name))
		if holders, err := x.headHolders(ctx, name); err == nil && len(holders) > 0 {
			to = x.usersOf(ctx, holders)
		}
		if len(to) > 0 {
			out = append(out, WorkNotice{To: to, Key: "drill/" + quarter + "/" + name,
				Text: fmt.Sprintf("This quarter's drill for %s, %q, ran sealed: %d findings, each on the issues list with a proposed fix.", name, run.Scenario.Title, len(run.Result.Findings))})
		}
	}
	return out, nil
}

// headHolders are the active holders of space name's head's role.
func (x Stewards) headHolders(ctx context.Context, name string) ([]string, error) {
	roles, err := x.headRoles(ctx, name)
	if err != nil {
		return nil, err
	}
	for _, m := range roles {
		if IsHead(m.Agent) {
			active, _, err := x.activeHolders(ctx, m.Holders)
			return active, err
		}
	}
	return nil, nil
}

// ReplaySummary is a replay in brief, by role: stuck and promises missed before and after.
type ReplaySummary struct {
	Role         string `json:"role"`
	BeforeStuck  int    `json:"before_stuck"`
	AfterStuck   int    `json:"after_stuck"`
	BeforeMissed int    `json:"before_missed"`
	AfterMissed  int    `json:"after_missed"`
}

// replaySummary replays ch on space name and sums it for ch's role.
func (x Stewards) replaySummary(ctx context.Context, name string, ch ReplayChange) (*ReplaySummary, error) {
	in, err := x.drillInput(ctx, name, x.Now().UTC())
	if err != nil {
		return nil, err
	}
	r, err := ReplayOn(in, ch)
	if err != nil {
		return &ReplaySummary{Role: ch.Role}, nil //nolint:nilerr // a role the copy doesn't know replays as no change
	}
	out := &ReplaySummary{Role: ch.Role}
	for i := range r.Before {
		if r.Before[i].Role == ch.Role {
			out.BeforeStuck, out.BeforeMissed = r.Before[i].Stuck, r.Before[i].Missed
			out.AfterStuck, out.AfterMissed = r.After[i].Stuck, r.After[i].Missed
		}
	}
	return out, nil
}

// ReplayMove replays space name's last 30 days as a team of parent, for a reorg's plan
// (SB-8604); the plan's route is the operators' alone.
func (x Stewards) ReplayMove(ctx context.Context, name, parent string) (ReplayResult, error) {
	in, err := x.drillInput(ctx, name, x.Now().UTC())
	if err != nil {
		return ReplayResult{}, err
	}
	return ReplayOn(in, ReplayChange{Kind: ChangeMove, Parent: parent})
}
