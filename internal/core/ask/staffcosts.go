package ask

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// What the AI staff costs and saves, and a review for every agent (sb-agents(7), The AI
// staff's books; SB-7705, SB-7706). Each month, by department and agent and computed by code:
// the model's cost of its items, its tool calls, its items done and accepted unedited, the
// minutes saved by SB-7306's method and the cost per accepted item; an agent whose cost per
// accepted item doubled is flagged to its owner once. Each month each agent's owner and the
// people it stands in for get a review with four choices: keep, teach, lower a level, retire.

// StaffRow is one agent's month in one space.
type StaffRow struct {
	Department string  `json:"department"` // its space's template
	Space      string  `json:"space"`
	Agent      string  `json:"agent"`
	CostUSD    float64 `json:"cost_usd"`
	ToolCalls  int     `json:"tool_calls"`
	Done       int     `json:"items_done"`
	Unedited   int     `json:"accepted_unedited"`
	Minutes    int     `json:"minutes_saved"`
	PerItemUSD float64 `json:"cost_per_accepted_usd"`
	Doubled    bool    `json:"doubled,omitempty"`
	// Tiers counts its items' model calls by tier (SB-8106).
	Tiers map[string]int `json:"tiers,omitempty"`
}

// StaffCosts is GET /v1/admin/staff/costs.
type StaffCosts struct {
	Month  string     `json:"month"`
	Rows   []StaffRow `json:"rows"`
	Total  StaffRow   `json:"total"`
	Method string     `json:"method"`
}

// StaffMethod is how the staff's books are worked out.
const StaffMethod = "cost is each item's model spend; tool calls are acts that ran; minutes saved are items accepted without an edit, each at its procedure's minutes: estimate, only where it sets one; cost per accepted item is cost over items accepted, edited or not"

// staffRows are the month's rows of every agent in every space, from the cell's records.
func (x Stewards) staffRows(ctx context.Context, from, to time.Time) ([]StaffRow, error) {
	if x.Work == nil {
		return nil, nil
	}
	items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return nil, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return nil, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	rows := map[string]*StaffRow{}
	row := func(space, agent string) *StaffRow {
		k := space + "/" + agent
		if rows[k] == nil {
			rows[k] = &StaffRow{Space: space, Agent: agent}
		}
		return rows[k]
	}
	accepted := map[string]int{}
	minutes := map[string]int{}
	for _, w := range items {
		if w.Head == "" || w.At.Before(from) || !w.At.Before(to) || w.Routed != "" {
			continue // a routed head item's work is its job agent's
		}
		r := row(w.Space, w.Head)
		r.CostUSD += w.CostUSD
		for t, n := range w.Tiers {
			if r.Tiers == nil {
				r.Tiers = map[string]int{}
			}
			r.Tiers[t] += n
		}
		if w.State == WorkDone {
			r.Done++
		}
		if w.Outcome == OutcomeAccepted || w.Outcome == OutcomeEdited {
			accepted[w.Space+"/"+w.Head]++
		}
		if w.Outcome == OutcomeAccepted {
			r.Unedited++
			if w.Procedure != "" {
				k := w.Space + "/" + w.Procedure
				if _, ok := minutes[k]; !ok {
					minutes[k] = x.procedureMinutes(ctx, w.Space, w.Procedure)
				}
				r.Minutes += minutes[k]
			}
		}
	}
	for _, a := range acts {
		if a.State == ActRan || a.State == ActUndone {
			if !a.At.Before(from) && a.At.Before(to) {
				row(a.Space, a.Head).ToolCalls++
			}
		}
	}
	out := make([]StaffRow, 0, len(rows))
	for k, r := range rows {
		if n := accepted[k]; n > 0 {
			r.PerItemUSD = math.Round(r.CostUSD/float64(n)*10000) / 10000
		}
		if x.Agent.SpaceOf != nil {
			if sp, found, err := x.Agent.SpaceOf(ctx, SpaceKey(r.Space)); err == nil && found {
				r.Department = sp.Template
			}
		}
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Department+out[i].Space+out[i].Agent < out[j].Department+out[j].Space+out[j].Agent
	})
	return out, nil
}

// monthOf is the month YYYY-MM as a range, the current month for "".
func monthOf(month string, now time.Time) (time.Time, time.Time, error) {
	if month == "" {
		month = now.UTC().Format("2006-01")
	}
	from, err := time.Parse("2006-01", month)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: month is YYYY-MM", ErrInvalid)
	}
	return from, from.AddDate(0, 1, 0), nil
}

// StaffCosts is the AI staff's books for an operator, for month (SB-7705): each agent's row,
// the total, and which doubled their cost per accepted item since the month before.
func (l Legwork) StaffCosts(ctx context.Context, s tenancy.Scope, month string) (StaffCosts, error) {
	if !l.isOperator(ctx, s) {
		return StaffCosts{}, ErrNotOperator
	}
	from, to, err := monthOf(month, l.now())
	if err != nil {
		return StaffCosts{}, err
	}
	rows, err := l.Stewards.staffRows(ctx, from, to)
	if err != nil {
		return StaffCosts{}, err
	}
	prev, err := l.Stewards.staffRows(ctx, from.AddDate(0, -1, 0), from)
	if err != nil {
		return StaffCosts{}, err
	}
	DoubledRows(rows, prev)
	out := StaffCosts{Month: from.Format("2006-01"), Rows: rows, Method: StaffMethod, Total: StaffRow{Agent: "all"}}
	acc := 0.0
	for _, r := range rows {
		out.Total.CostUSD += r.CostUSD
		out.Total.ToolCalls += r.ToolCalls
		out.Total.Done += r.Done
		out.Total.Unedited += r.Unedited
		out.Total.Minutes += r.Minutes
		if r.PerItemUSD > 0 {
			acc += r.CostUSD / r.PerItemUSD
		}
	}
	if acc > 0 {
		out.Total.PerItemUSD = math.Round(out.Total.CostUSD/acc*10000) / 10000
	}
	return out, nil
}

// DoubledRows marks each row whose cost per accepted item is at least twice the same agent's
// in the same space the month before.
func DoubledRows(rows, prev []StaffRow) {
	before := map[string]float64{}
	for _, p := range prev {
		before[p.Space+"/"+p.Agent] = p.PerItemUSD
	}
	for i, r := range rows {
		if b := before[r.Space+"/"+r.Agent]; b > 0 && r.PerItemUSD >= 2*b {
			rows[i].Doubled = true
		}
	}
}

// staffLines are a space's AI staff lines for its business review (SB-7705), last month.
func (x Stewards) staffLines4Review(ctx context.Context, name string, now time.Time) ([]string, error) {
	to := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	rows, err := x.staffRows(ctx, to.AddDate(0, -1, 0), to)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, r := range rows {
		if r.Space != name {
			continue
		}
		line := fmt.Sprintf("%s: %d items done, %d accepted unedited, %d tool calls, $%.2f", r.Agent, r.Done, r.Unedited, r.ToolCalls, r.CostUSD)
		if r.Minutes > 0 {
			line += ", about " + strconv.Itoa(r.Minutes) + " minutes saved"
		}
		out = append(out, line)
	}
	return out, nil
}

// The choices of an agent's review (SB-7706).
const (
	ReviewKeep   = "keep"
	ReviewTeach  = "teach"
	ReviewLower  = "lower"
	ReviewRetire = "retire"
)

// MonthlyReview is one agent's month in one role, for its owner and the person it stands in for.
type MonthlyReview struct {
	Space      string         `json:"space"`
	Role       string         `json:"role"`
	Agent      string         `json:"agent"`
	Month      string         `json:"month"`
	Row        StaffRow       `json:"row"`
	Edited     int            `json:"edited"`
	Discarded  int            `json:"discarded"`
	HandedBack int            `json:"handed_back"`
	Blocked    int            `json:"rule_blocks"`
	Undone     int            `json:"undone"`
	Levels     map[string]int `json:"levels"`
	Coverage   map[string]int `json:"coverage,omitempty"`
	Choices    []string       `json:"choices"`
}

// ReviewAgent is the review of role's agent in space name for month, for its owner or the
// person it stands in for, put together by code (SB-7706).
func (l Legwork) ReviewAgent(ctx context.Context, s tenancy.Scope, name, role, month string) (MonthlyReview, error) {
	x := l.Stewards
	m, _, found, err := x.roleMeta(ctx, name, role)
	if err != nil {
		return MonthlyReview{}, err
	}
	if !found || m.Agent == "" {
		return MonthlyReview{}, ErrNotFound
	}
	if ok, err := l.mayReview(ctx, s, name, m); err != nil {
		return MonthlyReview{}, err
	} else if !ok {
		return MonthlyReview{}, fmt.Errorf("%w: only the agent's owner or the person it stands in for reviews it", ErrNotMember)
	}
	from, to, err := monthOf(month, l.now())
	if err != nil {
		return MonthlyReview{}, err
	}
	out := MonthlyReview{Space: name, Role: role, Agent: m.Agent, Month: from.Format("2006-01"), Levels: map[string]int{},
		Choices: []string{ReviewKeep, ReviewTeach, ReviewLower, ReviewRetire}}
	rows, err := x.staffRows(ctx, from, to)
	if err != nil {
		return MonthlyReview{}, err
	}
	for _, r := range rows {
		if r.Space == name && r.Agent == m.Agent {
			out.Row = r
		}
	}
	items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, name)
	if err != nil {
		return MonthlyReview{}, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	for _, w := range items {
		if w.Head != m.Agent || w.At.Before(from) || !w.At.Before(to) {
			continue
		}
		switch w.Outcome {
		case OutcomeEdited:
			out.Edited++
		case OutcomeDiscarded:
			out.Discarded++
		case OutcomeHandedBack:
			out.HandedBack++
		}
		if w.Blocked != "" {
			out.Blocked++
		}
	}
	acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, name)
	if err != nil {
		return MonthlyReview{}, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	for _, a := range acts {
		if a.Head == m.Agent && a.State == ActUndone && !a.At.Before(from) && a.At.Before(to) {
			out.Undone++
		}
	}
	as, err := x.Work.Autonomies(ctx, x.Agent.Tenant)
	if err != nil {
		return MonthlyReview{}, fmt.Errorf("%w: autonomy: %v", ErrUnavailable, err)
	}
	for _, a := range as {
		if a.Space == name && a.Head == m.Agent {
			out.Levels[a.Action] = a.Level
		}
	}
	if cov, err := x.coverage(ctx, name, m); err == nil && len(cov) > 0 {
		out.Coverage = map[string]int{}
		for _, c := range cov {
			out.Coverage[c.Covered]++
		}
	}
	return out, nil
}

// mayReview says whether s reviews role m's agent: its owner, or the person it stands in for.
func (l Legwork) mayReview(ctx context.Context, s tenancy.Scope, name string, m RoleMeta) (bool, error) {
	x := l.Stewards
	emails := []string{}
	for e := range x.emailSet(ctx, s.User()) {
		emails = append(emails, e)
	}
	if contains(AgentsOwnedBy(emails, s.Groups()), m.Agent) {
		return true, nil
	}
	if x.Work == nil {
		return false, nil
	}
	cs, err := x.Work.StandIns(ctx, x.Agent.Tenant) // the person it stands in for, paused or not
	if err != nil {
		return false, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	for _, c := range cs {
		if c.Space == name && c.Role == m.Name && c.User == s.User() {
			return true, nil
		}
	}
	return false, nil
}

// ReviewChoice is POST /v1/spaces/NAME/roles/ROLE/review.
type ReviewChoice struct {
	Choice string `json:"choice"`
	Action string `json:"action,omitempty"` // for lower: the action whose level drops
}

// DecideReview is the reviewer's choice (SB-7706): keep, teach (the corrections' proposals
// stand), lower one action's level to 0, or retire, which ends the agent's hiring on the role,
// moves its open items to the role's holder and is the last line of its record.
func (l Legwork) DecideReview(ctx context.Context, s tenancy.Scope, name, role string, c ReviewChoice) (MonthlyReview, error) {
	x := l.Stewards
	r, err := l.ReviewAgent(ctx, s, name, role, "")
	if err != nil {
		return MonthlyReview{}, err
	}
	switch c.Choice {
	case ReviewKeep, ReviewTeach:
	case ReviewLower:
		if _, ok := r.Levels[c.Action]; !ok {
			return r, fmt.Errorf("%w: lower takes an action the agent has a level for", ErrInvalid)
		}
		if err := x.dropLevel(ctx, name, r.Agent, c.Action, "lowered at its review"); err != nil {
			return r, err
		}
		r.Levels[c.Action] = 0
	case ReviewRetire:
		if err := l.retire(ctx, s, name, role, r.Agent); err != nil {
			return r, err
		}
	default:
		return r, fmt.Errorf("%w: choice is keep, teach, lower or retire", ErrInvalid)
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "approval", Subject: "agent:" + r.Agent, State: "review_" + c.Choice,
		Reason: "review of " + role + " in " + name, Space: auditSpace(SpaceKey(name))}); err != nil {
		return r, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return r, nil
}

// retire ends agent's hiring on role (a head stops being let work as its person), and hands
// its open items to the role's holder.
func (l Legwork) retire(ctx context.Context, s tenancy.Scope, name, role, agent string) error {
	x := l.Stewards
	hs, err := x.hires(ctx)
	if err != nil {
		return err
	}
	for _, h := range hs {
		if h.Space == name && h.Role == role && h.Agent == agent && h.State == HireHired {
			h.State, h.Retired = HireRetired, "retired at its review by "+s.User()
			if err := x.Work.PutHire(ctx, h); err != nil {
				return fmt.Errorf("%w: hires: %v", ErrUnavailable, err)
			}
		}
	}
	if IsHead(agent) { // a head has no hiring: its person's stand-in ends
		cs, err := x.Work.StandIns(ctx, x.Agent.Tenant)
		if err != nil {
			return fmt.Errorf("%w: work: %v", ErrUnavailable, err)
		}
		for _, c := range cs {
			if c.Space == name && c.Role == role {
				if err := x.Work.DeleteStandIn(ctx, x.Agent.Tenant, c.ID); err != nil {
					return fmt.Errorf("%w: work: %v", ErrUnavailable, err)
				}
			}
		}
	}
	m, _, _, err := x.roleMeta(ctx, name, role)
	if err != nil {
		return err
	}
	holders, _, err := x.activeHolders(ctx, m.Holders)
	if err != nil {
		return err
	}
	items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, name)
	if err != nil {
		return fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	for _, w := range items {
		if w.Head != agent || w.Role != role || !w.Open() {
			continue
		}
		w.Stopped, w.State = "the agent was retired", WorkWaiting
		w.Question = &HeadQuestion{Text: "The agent was retired: take this over or discard it.", Why: "head_stopped", At: x.Now().UTC()}
		w.WaitsOn = holders
		if len(w.WaitsOn) == 0 {
			w.WaitsOn = x.stewardEmails(ctx, name)
		}
		if err := x.putWork(ctx, &w); err != nil {
			return err
		}
	}
	return nil
}

// ReviewsDue are the month's review notices, on its first working day after 08:00: one to
// each owner and person an agent stands in for (SB-7706).
func (x Stewards) ReviewsDue(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	zone := x.Zone
	if zone == nil {
		zone = time.UTC
	}
	local := now.In(zone)
	if local.Day() > 3 || local.Hour() < 8 || local.Weekday() == time.Saturday || local.Weekday() == time.Sunday || x.Work == nil {
		return nil, nil
	}
	month := local.AddDate(0, -1, 0).Format("2006-01")
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	var out []WorkNotice
	for _, name := range names {
		roles, err := x.headRoles(ctx, name)
		if err != nil {
			return nil, err
		}
		for _, m := range roles {
			h, why, err := x.headOf(ctx, name, m, true)
			if err != nil {
				return nil, err
			}
			to := x.agentOwners(ctx, m.Agent)
			if why == "" {
				to = append(to, h.User)
			}
			if len(to) == 0 {
				continue
			}
			out = append(out, WorkNotice{To: uniq(to), Key: "agent-review/" + month + "/" + name + "/" + m.Name,
				Text: "The monthly review of " + m.Agent + " in " + name + " (" + m.Name + ") for " + month + " is ready: keep, teach, lower a level or retire."})
		}
	}
	return out, nil
}

// StaffDouble is one agent whose cost per accepted item doubled last month (SB-7804), for a
// notice to its owner: both months' numbers and what changed in its grants between them.
type StaffDouble struct {
	Month          string
	Row            StaffRow
	PrevPerItemUSD float64
	GrantsChanged  int // grants signed or withdrawn for it in that space during the month
	PrevTiers      map[string]int
}

// TierMix is a count of model calls by tier as shares, small, main and deep first, e.g.
// "small 60%, main 40%"; "" with none (SB-8106).
func TierMix(m map[string]int) string {
	total := 0
	for _, n := range m {
		total += n
	}
	if total == 0 {
		return ""
	}
	order := []string{TierSmall, TierMain, TierDeep}
	var rest []string
	for t := range m {
		if t != TierSmall && t != TierMain && t != TierDeep {
			rest = append(rest, t)
		}
	}
	sort.Strings(rest)
	var parts []string
	for _, t := range append(order, rest...) {
		if m[t] > 0 {
			parts = append(parts, fmt.Sprintf("%s %d%%", t, int(math.Round(float64(m[t])*100/float64(total)))))
		}
	}
	return strings.Join(parts, ", ")
}

// DoubledCosts are last month's doubled agents (SB-7804), from the same books as SB-7705.
func (x Stewards) DoubledCosts(ctx context.Context, now time.Time) ([]StaffDouble, error) {
	if x.Work == nil {
		return nil, nil
	}
	to := time.Date(now.UTC().Year(), now.UTC().Month(), 1, 0, 0, 0, 0, time.UTC)
	from := to.AddDate(0, -1, 0)
	rows, err := x.staffRows(ctx, from, to)
	if err != nil {
		return nil, err
	}
	prev, err := x.staffRows(ctx, from.AddDate(0, -1, 0), from)
	if err != nil {
		return nil, err
	}
	DoubledRows(rows, prev)
	before := map[string]float64{}
	beforeTiers := map[string]map[string]int{}
	for _, p := range prev {
		before[p.Space+"/"+p.Agent] = p.PerItemUSD
		beforeTiers[p.Space+"/"+p.Agent] = p.Tiers
	}
	gs, err := x.Work.Grants(ctx, x.Agent.Tenant)
	if err != nil {
		return nil, fmt.Errorf("%w: grants: %v", ErrUnavailable, err)
	}
	var out []StaffDouble
	for _, r := range rows {
		if !r.Doubled {
			continue
		}
		d := StaffDouble{Month: from.Format("2006-01"), Row: r, PrevPerItemUSD: before[r.Space+"/"+r.Agent], PrevTiers: beforeTiers[r.Space+"/"+r.Agent]}
		for _, g := range gs {
			if g.Head != r.Agent || g.Space != r.Space {
				continue
			}
			if !g.At.Before(from) && g.At.Before(to) || g.Withdrawn != nil && !g.Withdrawn.Before(from) && g.Withdrawn.Before(to) {
				d.GrantsChanged++
			}
		}
		out = append(out, d)
	}
	return out, nil
}

// Text is the notice to the agent's owner.
func (d StaffDouble) Text() string {
	mix := ""
	if now, before := TierMix(d.Row.Tiers), TierMix(d.PrevTiers); now != "" || before != "" { // SB-8106
		if now == "" {
			now = "none recorded"
		}
		if before == "" {
			before = "none recorded"
		}
		mix = " Model tiers: " + now + " in " + d.Month + ", " + before + " the month before."
	}
	return fmt.Sprintf("%s in %s cost $%.2f per accepted item in %s, up from $%.2f the month before (%d items done, %d accepted unedited, %d grants signed or withdrawn that month).%s Its monthly review has the detail.",
		d.Row.Agent, d.Row.Space, d.Row.PerItemUSD, d.Month, d.PrevPerItemUSD, d.Row.Done, d.Row.Unedited, d.GrantsChanged, mix)
}
