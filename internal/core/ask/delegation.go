package ask

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// Heads hand work across, the operator's morning and the control room (sb-agents(7), The
// orchestrator; SB-7304 to SB-7306, LAW-38): a head's item may be handed to another
// department's head once, carrying only the cites the receiving head's person can open; a
// second handoff of a chain, or one back into it, goes to the people who hold both roles.
// Every item is on the control room with its state, cost and who it waits on, and the
// operator's morning brief is put together by code.

// MaxHandoffs is how many handoffs a chain may hold: one (LAW-38).
const MaxHandoffs = 1

// MayHand says whether an item whose chain of spaces is chain may be handed to space to by
// code: the chain has had no handoff yet and to isn't in it (LAW-38).
func MayHand(chain []string, to string) bool {
	return len(chain) > 0 && len(chain) <= MaxHandoffs && !contains(chain, to)
}

// HandWork is the person an item waits on handing it to the head of space to: a new item
// from: handoff, linked to it, with the objective and only the cites to's person can open
// now (SB-4502's rule). The item is handed. A second handoff of its chain, or one back into
// it, asks the holders of both heads' roles instead.
func (x Stewards) HandWork(ctx context.Context, s tenancy.Scope, id, to string) (WorkItem, error) {
	w, err := x.myItem(ctx, s, id)
	if err != nil {
		return WorkItem{}, err
	}
	if to == w.Space {
		return WorkItem{}, fmt.Errorf("%w: hand it to another department's head", ErrInvalid)
	}
	if !IsHead(w.Head) { // LAW-38: a job agent never hands work on; its person decides
		return WorkItem{}, fmt.Errorf("%w: a job agent never hands work on: take it over or ask the head", ErrInvalid)
	}
	h, why, err := x.HeadOf(ctx, to, "")
	if err != nil {
		return WorkItem{}, err
	}
	if why != "" {
		return WorkItem{}, fmt.Errorf("%w: %s has no head working: %s", ErrInvalid, to, why)
	}
	chain := w.Chain
	if len(chain) == 0 {
		chain = []string{w.Space}
	}
	if !MayHandFrom(w.Head, chain, to) { // LAW-38: one handoff between heads, no loops
		return w, x.askBoth(ctx, w, h)
	}
	objective := w.Objective
	if objective == "" {
		objective = w.Title
	}
	var shared []string
	if w.Result != nil && x.Rescope != nil {
		_, hs, err := x.Rescope(ctx, h.User, SpaceKey(to), false)
		if err == nil {
			for _, c := range w.Result.Cites {
				if ok, err := x.Agent.openAll(ctx, hs, []string{docKey(c)}); err != nil {
					return WorkItem{}, err
				} else if ok {
					shared = append(shared, c)
				}
			}
		}
	}
	n := x.newWork(h, FromHandoff, w.ID, objective)
	n.Objective, n.Parent, n.Plan, n.Due, n.Shared = objective, w.ID, w.Plan, w.Due, shared
	n.Chain = append(append([]string{}, chain...), to)
	if err := x.putWork(ctx, &n); err != nil {
		return WorkItem{}, err
	}
	w.State, w.Question, w.WaitsOn, w.Chain = WorkHanded, nil, nil, n.Chain
	if err := x.putWork(ctx, &w); err != nil {
		return WorkItem{}, err
	}
	return n, x.workOn(ctx, &n)
}

// askBoth puts the handoff the code refused to the holders of both heads' roles, in their
// own queues: the people decide who does it.
func (x Stewards) askBoth(ctx context.Context, w WorkItem, to Head) error {
	from, why, err := x.HeadOf(ctx, w.Space, w.Role)
	if err != nil {
		return err
	}
	var users []string
	if why == "" {
		users = append(users, from.User)
	}
	users = append(users, to.User)
	for _, u := range uniq(users) {
		q := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: PersonKey(u), At: x.Now().UTC(),
			Question: firstLine("A head wants to hand " + w.ID + " from " + w.Space + " to " + to.Space + " again; agree between you who does it.")}
		if err := x.Store.PutStewardQuestion(ctx, q); err != nil {
			return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
	}
	_, err = x.Audit.Write(ctx, audit.Event{Actor: "agent:" + w.Head, Kind: "access", Subject: w.ID, State: "handoff_refused",
		Reason: "a second handoff goes to the people", Space: auditSpace(SpaceKey(w.Space))})
	if err != nil {
		return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return nil
}

// BriefLine is one line of the operator's morning brief.
type BriefLine struct {
	ID       string        `json:"id"`
	Space    string        `json:"space"`
	Head     string        `json:"head"`
	Title    string        `json:"title,omitempty"`
	Age      int           `json:"age_days,omitempty"`
	Question *HeadQuestion `json:"question,omitempty"`
	Result   *WorkResult   `json:"result,omitempty"`
	Mine     bool          `json:"mine,omitempty"` // it waits on the reader: one-tap answers
	Due      string        `json:"due,omitempty"`
}

// Brief is the operator's morning: what the heads finished, what waits on a person, what a
// rule blocked, the spend and what is past due, put together by code (SB-7305).
type Brief struct {
	Since   string      `json:"since"`
	Done    []BriefLine `json:"done"`
	Waiting []BriefLine `json:"waiting"`
	Blocked []BriefLine `json:"blocked"`
	PastDue []BriefLine `json:"past_due"`
	Spend   BriefSpend  `json:"spend"`
	Hidden  int         `json:"hidden"`
	// Team is the staff as a team (SB-8403): counts by department and role, never a person.
	Team *BriefTeam `json:"team,omitempty"`
	// Cash is each ledger's lowest week ahead (SB-8804), only for an operator who can open
	// that whole ledger (LAW-35).
	Cash []BriefCash `json:"cash,omitempty"`
}

// BriefCash is one space's cash ahead on the operator's morning.
type BriefCash struct {
	Space  string  `json:"space"`
	Lowest float64 `json:"lowest"`
	Week   string  `json:"week"`
	Below  bool    `json:"below_floor,omitempty"`
}

// BriefSpend is this month's spend by heads against orchestrator_usd and each head's cap.
type BriefSpend struct {
	USD             float64            `json:"usd"`
	OrchestratorUSD float64            `json:"orchestrator_usd"`
	Heads           map[string]float64 `json:"heads"`
}

// MorningBrief is s's brief since since, every line checked as them now (LAW-26): a line
// whose source they can't open is counted in hidden. No model is called.
func (l Legwork) MorningBrief(ctx context.Context, s tenancy.Scope, since time.Time) (Brief, error) {
	x := l.Stewards
	if !l.MayOrchestrate(ctx, s) {
		return Brief{}, ErrNotOperator
	}
	out := Brief{Since: since.UTC().Format(time.RFC3339), Done: []BriefLine{}, Waiting: []BriefLine{}, Blocked: []BriefLine{}, PastDue: []BriefLine{},
		Spend: BriefSpend{OrchestratorUSD: l.ceiling(), Heads: map[string]float64{}}}
	items, err := x.Work.WorkIn(ctx, l.Agent.Tenant, "")
	if err != nil {
		return Brief{}, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	now := l.now()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	mine := x.emailSet(ctx, s.User())
	plans, err := x.Work.PlansOf(ctx, l.Agent.Tenant, s.User())
	if err != nil {
		return Brief{}, fmt.Errorf("%w: plans: %v", ErrUnavailable, err)
	}
	own := map[string]bool{}
	for _, p := range plans {
		own[p.ID] = true
	}
	for _, w := range items {
		if !w.At.Before(month) {
			out.Spend.USD += w.CostUSD
			out.Spend.Heads[w.Head] += w.CostUSD
		}
		visible := own[w.Plan]
		if !visible {
			if visible, err = x.sourceOpen(ctx, s, w, false); err != nil {
				return Brief{}, err
			}
		}
		relevant := (w.State == WorkDone && !w.Updated.Before(since)) || w.Open()
		if !relevant {
			continue
		}
		if !visible {
			out.Hidden++
			continue
		}
		bl := BriefLine{ID: w.ID, Space: w.Space, Head: w.Head, Title: w.Title, Due: w.Due, Mine: anyIn(w.WaitsOn, mine)}
		switch {
		case w.State == WorkDone:
			if accepted(w) && w.Result != nil {
				if ok, err := l.Agent.openAll(ctx, s, docKeys(w.Result.Cites)); err != nil {
					return Brief{}, err
				} else if ok {
					bl.Result = w.Result
				}
			}
			out.Done = append(out.Done, bl)
		case w.Blocked != "":
			bl.Question = w.Question
			out.Blocked = append(out.Blocked, bl)
		case w.State == WorkWaiting:
			if w.Question != nil {
				bl.Question, bl.Age = w.Question, WorkingDays(w.Question.At, now, l.Zone)
			} else {
				bl.Age = WorkingDays(w.Updated, now, l.Zone)
			}
			out.Waiting = append(out.Waiting, bl)
		}
		if w.Open() && w.Due != "" && w.Due < now.Format("2006-01-02") {
			out.PastDue = append(out.PastDue, bl)
		}
	}
	team, err := l.team(ctx, s, now, items)
	if err != nil {
		return Brief{}, err
	}
	out.Team = team
	if spaces, err := x.ledgerSpaces(ctx); err == nil { // SB-8804
		for _, name := range spaces {
			if v, err := x.CashOf(ctx, s, name); err == nil {
				out.Cash = append(out.Cash, BriefCash{Space: name, Lowest: v.Lowest, Week: v.LowAt, Below: v.Below})
			}
		}
	}
	return out, nil
}

// BriefText is a brief's notification: counts only, never a title (it may go to chat).
func BriefText(b Brief) string {
	return fmt.Sprintf("Your morning: %d done, %d waiting on a person, %d blocked by a rule, %d past due.", len(b.Done), len(b.Waiting), len(b.Blocked), len(b.PastDue))
}

// ControlRoom is GET /v1/admin/work (SB-7306).
type ControlRoom struct {
	Month   string         `json:"month"`
	Heads   []HeadRow      `json:"heads"`
	Items   []ControlItem  `json:"items"`
	Waiting []ControlItem  `json:"waiting"`
	Rules   map[string]int `json:"rules_blocked"`
	Saved   MinutesSaved   `json:"minutes_saved"`
	Hidden  int            `json:"hidden"`
	// Workload is each head's and job agent's queue now (SB-7507).
	Workload []AgentLoad `json:"workload"`
}

// HeadRow is one head's work this month.
type HeadRow struct {
	Space  string         `json:"space"`
	Head   string         `json:"head"`
	States map[string]int `json:"states"`
	USD    float64        `json:"usd"`
	Paused bool           `json:"paused,omitempty"`
	// HeldStale counts its acts waiting for a tap because a source they relied on is stale
	// (SB-7904, SB-8105).
	HeldStale int `json:"held_stale,omitempty"`
}

// ControlItem is one item on the control room: its title only where the reader can open its
// source (LAW-35).
type ControlItem struct {
	ID      string   `json:"id"`
	Space   string   `json:"space"`
	Head    string   `json:"head"`
	From    string   `json:"from"`
	State   string   `json:"state"`
	Title   string   `json:"title,omitempty"`
	WaitsOn []string `json:"waits_on,omitempty"`
	Age     int      `json:"age_days"`
	USD     float64  `json:"usd"`
	Chain   []string `json:"chain,omitempty"`
}

// MinutesSaved is items done and accepted without an edit times their procedure's minutes:.
type MinutesSaved struct {
	Minutes int    `json:"minutes"`
	Items   int    `json:"items"`
	Method  string `json:"method"`
}

// MinutesMethod is how minutes saved are worked out.
const MinutesMethod = "items done this month and accepted without an edit, each counted at its procedure's minutes: estimate; items of a procedure with no estimate aren't counted"

// ControlRoom is every work item by department and state for an operator (s), this month:
// costs, waiting questions with their ages, rules blocked, chains and minutes saved. A head's
// person is named only to operators, who are the only ones who see this.
func (l Legwork) ControlRoom(ctx context.Context, s tenancy.Scope, paused func(agent, space string) bool) (ControlRoom, error) {
	x := l.Stewards
	if !l.isOperator(ctx, s) {
		return ControlRoom{}, ErrNotOperator
	}
	now := l.now()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	out := ControlRoom{Month: month.Format("2006-01"), Heads: []HeadRow{}, Items: []ControlItem{}, Waiting: []ControlItem{}, Rules: map[string]int{},
		Saved: MinutesSaved{Method: MinutesMethod}}
	items, err := x.Work.WorkIn(ctx, l.Agent.Tenant, "")
	if err != nil {
		return ControlRoom{}, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	rows := map[string]*HeadRow{}
	minutes := map[string]int{}
	for _, w := range items {
		if w.At.Before(month) && !w.Open() {
			continue
		}
		key := w.Space + "/" + w.Head
		if rows[key] == nil {
			rows[key] = &HeadRow{Space: w.Space, Head: w.Head, States: map[string]int{}, Paused: paused != nil && paused(w.Head, w.Space)}
		}
		rows[key].States[w.State]++
		rows[key].USD += w.CostUSD
		ci := ControlItem{ID: w.ID, Space: w.Space, Head: w.Head, From: w.From, State: w.State, WaitsOn: w.WaitsOn, Age: WorkingDays(w.At, now, l.Zone), USD: w.CostUSD, Chain: w.Chain}
		if ok, err := x.sourceOpen(ctx, s, w, false); err != nil {
			return ControlRoom{}, err
		} else if ok {
			ci.Title = w.Title
		} else {
			out.Hidden++
		}
		out.Items = append(out.Items, ci)
		if w.Open() && w.Question != nil {
			ci.Age = WorkingDays(w.Question.At, now, l.Zone)
			out.Waiting = append(out.Waiting, ci)
		}
		if w.Blocked != "" {
			out.Rules[w.Blocked]++
		}
		if w.Outcome == OutcomeAccepted && w.Procedure != "" {
			m, ok := minutes[w.Procedure]
			if !ok {
				m = x.procedureMinutes(ctx, w.Space, w.Procedure)
				minutes[w.Procedure] = m
			}
			if m > 0 {
				out.Saved.Minutes += m
				out.Saved.Items++
			}
		}
	}
	if acts, err := x.Work.ActsIn(ctx, l.Agent.Tenant, ""); err != nil { // SB-8105: acts held by stale sources
		return ControlRoom{}, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	} else {
		for _, a := range acts {
			if a.State != ActProposed || !staleIn(a.ReliedOn) {
				continue
			}
			key := a.Space + "/" + a.Head
			if rows[key] == nil {
				rows[key] = &HeadRow{Space: a.Space, Head: a.Head, States: map[string]int{}, Paused: paused != nil && paused(a.Head, a.Space)}
			}
			rows[key].HeldStale++
		}
	}
	for _, r := range rows {
		out.Heads = append(out.Heads, *r)
	}
	sort.Slice(out.Heads, func(i, j int) bool {
		return out.Heads[i].Space+out.Heads[i].Head < out.Heads[j].Space+out.Heads[j].Head
	})
	sort.Slice(out.Waiting, func(i, j int) bool { return out.Waiting[i].Age > out.Waiting[j].Age })
	out.Workload = x.Workload(items, now, l.Zone)
	return out, nil
}

// procedureMinutes is a procedure's minutes: estimate, 0 for none.
func (x Stewards) procedureMinutes(ctx context.Context, space, doc string) int {
	cand, err := x.candidates(ctx, []string{space}, RecordProcedure)
	if err != nil {
		return 0
	}
	for _, r := range cand {
		if r.key == doc {
			if n, err := strconv.Atoi(strings.TrimSpace(r.fm["minutes"])); err == nil && n > 0 && n <= 10000 {
				return n
			}
		}
	}
	return 0
}
