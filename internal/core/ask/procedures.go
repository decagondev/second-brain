package ask

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// Procedures you run (sb-departments(7), Who does what; SB-6703 to SB-6706): a document with
// type: procedure and a numbered list of steps can be started. A run makes one action item
// a step (the action items of SB-4203), pinned to the version it started from, each for the
// holders of the role the step names (or the person who started it, or the space's stewards
// when the role is vacant). A step marked (after: N) can't be done before step N. Nothing
// here writes to the procedure itself: a step people keep skipping or annotating proposes
// an edit to its owner.

// ProcedureStep is one numbered step of a procedure.
type ProcedureStep struct {
	N     int    `json:"n"`
	Text  string `json:"text"`
	Role  string `json:"role,omitempty"`
	After int    `json:"after,omitempty"`
	// SB-7202: [agent], [human], [approve:ROLE], [check: CHECK] and [sources: KIND:ID, …].
	Agent   bool     `json:"agent,omitempty"`
	Human   bool     `json:"human,omitempty"`
	Approve string   `json:"approve,omitempty"`
	Check   string   `json:"check,omitempty"`
	Sources []string `json:"sources,omitempty"`
	// Elsewhere is SPACE/ROLE for a step done by another department's role agent,
	// [agent role:SPACE/ROLE] (SB-7703).
	Elsewhere string `json:"elsewhere,omitempty"`
}

// Procedure limits.
const (
	MaxProcedureSteps = 30
	MaxStepNote       = 500
)

var (
	stepLineRe  = regexp.MustCompile(`(?m)^\s*(\d{1,2})[.)]\s+(.+?)\s*$`)
	stepRoleRe  = regexp.MustCompile(`\[role:([a-z][a-z0-9-]{0,39})\]`)
	stepAfterRe = regexp.MustCompile(`\(after:?\s*(\d{1,2})\)`)
	// SB-7202's markers.
	stepAgentRe   = regexp.MustCompile(`(?i)\[agent\]`)
	stepHumanRe   = regexp.MustCompile(`(?i)\[human\]`)
	stepApproveRe = regexp.MustCompile(`\[approve:([a-z][a-z0-9-]{0,39})\]`)
	stepCheckRe   = regexp.MustCompile(`\[check:\s*((?:[^\[\]]|\[[^\[\]]*\])+)\]`) // a list in it: never_words: [a, b]
	stepSourcesRe = regexp.MustCompile(`\[sources:\s*([^\]]{1,400})\]`)
	// SB-7703: a step another department's role does, [agent role:SPACE/ROLE].
	stepElsewhereRe = regexp.MustCompile(`\[agent role:([a-z][a-z0-9-]{1,39})/([a-z][a-z0-9-]{0,39})\]`)
)

// ParseProcedure reads a procedure's numbered steps from its whole text: each "N. text",
// with an optional [role:NAME] and (after: M); ok false for a document that isn't a
// procedure, or has no steps.
func ParseProcedure(text string) ([]ProcedureStep, bool) {
	if !strings.EqualFold(frontMatter(text)["type"], RecordProcedure) {
		return nil, false
	}
	var out []ProcedureStep
	for _, m := range stepLineRe.FindAllStringSubmatch(bodyOf(text), -1) {
		n, _ := strconv.Atoi(m[1])
		st := ProcedureStep{N: n, Text: m[2]}
		if r := stepRoleRe.FindStringSubmatch(st.Text); r != nil {
			st.Role = r[1]
		}
		if a := stepAfterRe.FindStringSubmatch(st.Text); a != nil {
			st.After, _ = strconv.Atoi(a[1])
			if st.After >= n {
				st.After = 0
			}
		}
		st.Agent, st.Human = stepAgentRe.MatchString(st.Text), stepHumanRe.MatchString(st.Text)
		if e := stepElsewhereRe.FindStringSubmatch(st.Text); e != nil { // SB-7703
			st.Elsewhere, st.Agent = e[1]+"/"+e[2], true
		}
		st.Agent = st.Agent && !st.Human // a person's step is never the agent's
		if a := stepApproveRe.FindStringSubmatch(st.Text); a != nil {
			st.Approve, st.Agent = a[1], false
			if st.Role == "" {
				st.Role = a[1]
			}
		}
		if c := stepCheckRe.FindStringSubmatch(st.Text); c != nil {
			st.Check = strings.TrimSpace(c[1])
		}
		if c := stepSourcesRe.FindStringSubmatch(st.Text); c != nil {
			for _, src := range listOf(c[1]) {
				if !strings.Contains(src, ":") {
					src = "docs:" + strings.TrimPrefix(src, "/")
				}
				st.Sources = append(st.Sources, src)
			}
		}
		for _, re := range []*regexp.Regexp{stepElsewhereRe, stepRoleRe, stepAfterRe, stepAgentRe, stepHumanRe, stepApproveRe, stepCheckRe, stepSourcesRe} {
			st.Text = re.ReplaceAllString(st.Text, "")
		}
		st.Text = strings.Join(strings.Fields(st.Text), " ")
		out = append(out, st)
		if len(out) == MaxProcedureSteps {
			break
		}
	}
	return out, len(out) > 0
}

// ScheduleOf is a procedure's schedule: weekly, monthly or quarterly, "" for none (SB-6704).
func ScheduleOf(text string) string {
	switch s := strings.ToLower(strings.TrimSpace(frontMatter(text)["schedule"])); s {
	case "weekly", "monthly", "quarterly":
		return s
	}
	return ""
}

// RunView is one run of a procedure, for someone who may see it.
type RunView struct {
	ID    string    `json:"id"`
	Space string    `json:"space"`
	Doc   string    `json:"doc"`
	Cite  string    `json:"cite"`
	Title string    `json:"title"`
	By    string    `json:"by"`
	At    time.Time `json:"at"`
	Steps []RunStep `json:"steps"`
	Done  bool      `json:"done"`
}

// RunStep is a run's step and who has it.
type RunStep struct {
	ProcedureStep
	// Output is an agent step's output, shown only to someone who can open every cite.
	Output  string     `json:"output,omitempty"`
	Cites   []string   `json:"cites,omitempty"`
	Action  string     `json:"action"`
	Owner   string     `json:"owner"`
	DoneAt  *time.Time `json:"done_at,omitempty"`
	Note    string     `json:"note,omitempty"`
	Skipped bool       `json:"skipped,omitempty"`
}

// StartRun starts a run of procedure doc (KIND:ID) in space name as s, who must be a member
// able to open the whole procedure now. Each step goes to its role's holders (the first of
// them), else to s; a step of a vacant role goes to the space's first steward (SB-6707).
func (l Legwork) StartRun(ctx context.Context, s tenancy.Scope, name, doc string) (RunView, error) {
	return l.startRun(ctx, s, name, doc, nil)
}

// startRun starts a run; with a head, an agent run: its agent steps go to the head's person,
// and a procedure with an agent step must pass its gate first (SB-7202, SB-7207).
func (l Legwork) startRun(ctx context.Context, s tenancy.Scope, name, doc string, head *Head) (RunView, error) {
	x := l.Stewards
	if err := x.member(ctx, s, name); err != nil {
		return RunView{}, err
	}
	if l.Actions == nil || x.Owner == nil {
		return RunView{}, fmt.Errorf("%w: this cell can't run procedures", ErrUnavailable)
	}
	cand, err := x.candidates(ctx, []string{name}, RecordProcedure)
	if err != nil {
		return RunView{}, err
	}
	var rec *record
	for _, r := range cand {
		if r.key == doc {
			r := r
			rec = &r
		}
	}
	if rec == nil {
		return RunView{}, fmt.Errorf("%w: space %s holds no procedure %s", ErrInvalid, name, doc)
	}
	text, whole, err := l.Agent.wholeDoc(ctx, s, rec.c)
	if err != nil {
		return RunView{}, err
	}
	if !whole {
		return RunView{}, fmt.Errorf("%w: you can't open the whole of %s", ErrInvalid, doc)
	}
	steps, ok := ParseProcedure(text)
	if !ok {
		return RunView{}, fmt.Errorf("%w: %s has no numbered steps", ErrInvalid, doc)
	}
	if head != nil {
		agentSteps := 0
		for _, st := range steps {
			if st.Agent {
				agentSteps++
			}
		}
		if agentSteps == 0 {
			return RunView{}, fmt.Errorf("%w: %s has no [agent] step", ErrInvalid, doc)
		}
		if x.ProcedureGate == nil {
			return RunView{}, fmt.Errorf("%w: this cell can't gate procedures", ErrInvalid) // unknown refuses
		}
		if err := x.ProcedureGate(ctx, doc, rec.c.Version); err != nil {
			return RunView{}, err
		}
	}
	starter := ""
	if es := x.emailSet(ctx, s.User()); len(es) > 0 {
		for e := range es {
			if starter == "" || e < starter {
				starter = e
			}
		}
	}
	stewards := []string{}
	if x.StewardPeople != nil {
		ps, err := x.StewardPeople(ctx, SpaceKey(name))
		if err != nil {
			return RunView{}, fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
		}
		for _, p := range ps {
			stewards = append(stewards, p.Email)
		}
	}
	run := l.NewID("run_")
	now := l.now()
	for _, st := range steps {
		owner := starter
		agent := head != nil && st.Agent
		switch {
		case agent && st.Elsewhere != "": // SB-7703: its role's agent there, else its holder
			var err error
			if owner, agent, err = x.elsewhereOwner(ctx, st.Elsewhere, starter); err != nil {
				return RunView{}, err
			}
		case agent:
			owner = head.Email
		case st.Role != "":
			holders, _, err := x.RoleHolders(ctx, name, st.Role)
			if err != nil {
				return RunView{}, err
			}
			switch {
			case len(holders) > 0:
				owner = holders[0]
			case len(stewards) > 0:
				owner = stewards[0] // a vacant role's step (SB-6707)
			}
		}
		user, _, err := x.Owner(ctx, owner)
		if err != nil {
			return RunView{}, fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
		}
		a := Action{ID: l.NewID("act_"), Tenant: l.Agent.Tenant, Space: name, Doc: doc, Text: firstLine(st.Text), Owner: owner, User: user, Email: owner,
			By: s.User(), At: now, Run: run, Step: st.N, After: st.After, Role: st.Role, Version: rec.c.Version,
			Human: st.Human, Approve: st.Approve, Check: st.Check, Sources: st.Sources, Agent: agent, Elsewhere: st.Elsewhere}
		if err := l.Actions.PutAction(ctx, a); err != nil {
			return RunView{}, fmt.Errorf("%w: actions: %v", ErrUnavailable, err)
		}
	}
	if err := l.audit(ctx, s.User(), Research{ID: run, Kind: "procedure", Space: SpaceKey(name)}, "procedure_started", hashOf(doc)); err != nil {
		return RunView{}, err
	}
	return l.ProcedureRun(ctx, s, name, run)
}

// ProcedureRun is one run of space name, for a member who can open its procedure now.
func (l Legwork) ProcedureRun(ctx context.Context, s tenancy.Scope, name, id string) (RunView, error) {
	x := l.Stewards
	if err := x.member(ctx, s, name); err != nil {
		return RunView{}, err
	}
	steps, err := l.runSteps(ctx, name, id)
	if err != nil {
		return RunView{}, err
	}
	if len(steps) == 0 {
		return RunView{}, ErrNotFound
	}
	doc := steps[0].Doc
	cite := doc + "@" + strconv.Itoa(steps[0].Version)
	open, _, err := l.Agent.CheckCites(ctx, s, []string{cite})
	if err != nil {
		return RunView{}, err
	}
	if len(open) == 0 {
		return RunView{}, ErrNotFound // a run of a procedure they can't open is no run of theirs
	}
	v := RunView{ID: id, Space: name, Doc: doc, Cite: cite, Title: open[0].Title, By: steps[0].By, At: steps[0].At, Steps: []RunStep{}, Done: true}
	for _, a := range steps {
		st := RunStep{ProcedureStep: ProcedureStep{N: a.Step, Text: a.Text, Role: a.Role, After: a.After, Agent: a.Agent, Human: a.Human, Approve: a.Approve,
			Check: a.Check, Sources: a.Sources}, Action: a.ID, Owner: a.Owner, DoneAt: a.DoneAt, Note: a.Note, Skipped: a.Skipped}
		if a.Output != "" {
			if ok, err := l.Agent.openAll(ctx, s, docKeys(a.Cites)); err != nil {
				return RunView{}, err
			} else if ok {
				st.Output, st.Cites = a.Output, a.Cites
			}
		}
		v.Steps = append(v.Steps, st)
		v.Done = v.Done && a.DoneAt != nil
	}
	return v, nil
}

// runSteps are a run's action items, in step order.
func (l Legwork) runSteps(ctx context.Context, name, id string) ([]Action, error) {
	if l.Actions == nil {
		return nil, nil
	}
	as, err := l.Actions.ActionsIn(ctx, l.Agent.Tenant, name)
	if err != nil {
		return nil, fmt.Errorf("%w: actions: %v", ErrUnavailable, err)
	}
	var out []Action
	for _, a := range as {
		if a.Run == id && id != "" {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Step < out[j].Step })
	return out, nil
}

// StepEnd is how a step's owner ends it: done, or skipped, with an optional note.
type StepEnd struct {
	Note    string `json:"note,omitempty"`
	Skipped bool   `json:"skipped,omitempty"`
}

// DoneWith marks an action item done with a note, or a procedure step skipped; a step can't
// end before the step it comes after.
func (l Legwork) DoneWith(ctx context.Context, s tenancy.Scope, id string, d StepEnd) (ActionView, error) {
	if len([]rune(d.Note)) > MaxStepNote {
		return ActionView{}, fmt.Errorf("%w: a note of at most %d characters", ErrInvalid, MaxStepNote)
	}
	if l.Actions == nil {
		return ActionView{}, ErrNotFound
	}
	a, found, err := l.Actions.GetAction(ctx, l.Agent.Tenant, id)
	if err != nil {
		return ActionView{}, fmt.Errorf("%w: actions: %v", ErrUnavailable, err)
	}
	if !found || a.User == "" || a.User != s.User() {
		return ActionView{}, ErrNotFound
	}
	if a.Run != "" && a.After > 0 {
		steps, err := l.runSteps(ctx, a.Space, a.Run)
		if err != nil {
			return ActionView{}, err
		}
		for _, o := range steps {
			if o.Step == a.After && o.DoneAt == nil {
				return ActionView{}, fmt.Errorf("%w: step %d comes after step %d, which isn't done yet", ErrInvalid, a.Step, a.After)
			}
		}
	}
	if (d.Note != "" || d.Skipped) && a.DoneAt == nil {
		a.Note, a.Skipped = strings.TrimSpace(d.Note), d.Skipped && a.Run != ""
		if err := l.Actions.PutAction(ctx, a); err != nil {
			return ActionView{}, fmt.Errorf("%w: actions: %v", ErrUnavailable, err)
		}
	}
	v, err := l.Done(ctx, s, id)
	if err != nil {
		return v, err
	}
	if a.Run != "" { // SB-7202: an agent run goes on past a person's step
		x := l.Stewards
		x.Actions = l.Actions
		if err := x.StepEnded(ctx, a); err != nil {
			return v, err
		}
	}
	return v, nil
}

// DriftEvery is how many of a procedure's last runs a step must be skipped or annotated in
// before its owner gets a suggested edit, and DriftRuns how many runs are looked at.
const (
	DriftEvery = 3
	DriftRuns  = 5
)

// Drift are a procedure's steps (by number) that were skipped or carried a note in at least
// DriftEvery of its last DriftRuns finished runs, from its action items (SB-6706).
func Drift(as []Action, doc string) []int {
	runs := map[string][]Action{}
	at := map[string]time.Time{}
	for _, a := range as {
		if a.Run == "" || a.Doc != doc {
			continue
		}
		runs[a.Run] = append(runs[a.Run], a)
		if t := at[a.Run]; t.IsZero() || a.At.Before(t) {
			at[a.Run] = a.At
		}
	}
	var ids []string
	for id, steps := range runs {
		done := true
		for _, s := range steps {
			done = done && s.DoneAt != nil
		}
		if done {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return at[ids[i]].After(at[ids[j]]) })
	if len(ids) > DriftRuns {
		ids = ids[:DriftRuns]
	}
	count := map[int]int{}
	for _, id := range ids {
		for _, s := range runs[id] {
			if s.Skipped || s.Note != "" {
				count[s.Step]++
			}
		}
	}
	var out []int
	for n, c := range count {
		if c >= DriftEvery {
			out = append(out, n)
		}
	}
	sort.Ints(out)
	return out
}

// RunOffer marks a steward offer to start a scheduled procedure's run (SB-6704).
type RunOffer struct {
	Doc    string `json:"doc"`
	Period string `json:"period"`
	Run    string `json:"run,omitempty"` // the run a steward started from it
}

// OfferRun puts an offer to start procedure doc's run for period in space name's queue,
// once for that period; started tells whether one was put.
func (x Stewards) OfferRun(ctx context.Context, name, doc, title, period string) (bool, error) {
	if _, _, ok := x.Facts(SpaceKey(name)); !ok {
		return false, nil
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return false, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	for _, q := range qs {
		if q.Offer != nil && q.Offer.Doc == doc && q.Offer.Period == period {
			return false, nil
		}
	}
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: IssueAsker, Question: firstLine("Start " + title + " for " + period),
		Space: SpaceKey(name), At: x.Now().UTC(), Offer: &RunOffer{Doc: doc, Period: period}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: IssueAsker, Kind: "access", Subject: sq.ID, State: "offered",
		Reason: "scheduled procedure offered", Space: name}); err != nil {
		return false, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return true, x.Store.PutStewardQuestion(ctx, sq)
}

// StartOffered is a steward starting the run an offer in space name's queue proposed.
func (l Legwork) StartOffered(ctx context.Context, s tenancy.Scope, name, id string) (RunView, error) {
	x := l.Stewards
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return RunView{}, err
	}
	q, err := x.question(ctx, name, id)
	if err != nil {
		return RunView{}, err
	}
	if q.Offer == nil || q.Offer.Run != "" {
		return RunView{}, fmt.Errorf("%w: no run to start here", ErrInvalid)
	}
	v, err := l.StartRun(ctx, s, name, q.Offer.Doc)
	if err != nil {
		return RunView{}, err
	}
	now := l.now()
	if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(q *StewardQuestion) error {
		q.Offer.Run = v.ID
		q.Reply = &StewardReply{By: s.User(), Text: "Started run " + v.ID + ".", Cites: []string{}, At: now}
		return nil
	}); err != nil {
		return RunView{}, err
	}
	return v, nil
}

// PeriodStart says whether now (in zone) is the first working day of schedule's period,
// and names the period: the ISO week, the month or the quarter.
func PeriodStart(now time.Time, schedule string, zone *time.Location) (string, bool) {
	if zone == nil {
		zone = time.UTC
	}
	t := now.In(zone)
	if t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
		return "", false
	}
	first := func(y int, m time.Month) time.Time {
		d := time.Date(y, m, 1, 0, 0, 0, 0, zone)
		for d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			d = d.AddDate(0, 0, 1)
		}
		return d
	}
	switch schedule {
	case "weekly":
		y, w := t.ISOWeek()
		return fmt.Sprintf("%d-W%02d", y, w), t.Weekday() == time.Monday
	case "monthly":
		f := first(t.Year(), t.Month())
		return t.Format("2006-01"), t.Day() == f.Day()
	case "quarterly":
		qm := time.Month((int(t.Month())-1)/3*3 + 1)
		f := first(t.Year(), qm)
		return fmt.Sprintf("%d-Q%d", t.Year(), (int(t.Month())-1)/3+1), t.Month() == qm && t.Day() == f.Day()
	}
	return "", false
}

// ProcedureView is a procedure a member may start.
type ProcedureView struct {
	Doc      string `json:"doc"`
	Cite     string `json:"cite"`
	Title    string `json:"title"`
	Space    string `json:"space"`
	Schedule string `json:"schedule,omitempty"`
	Steps    int    `json:"steps"`
}

// Procedures are space name's procedures the person can open whole now, and how many they
// can't (SB-6703).
func (x Stewards) Procedures(ctx context.Context, s tenancy.Scope, name string) ([]ProcedureView, int, error) {
	recs, hidden, err := x.records(ctx, s, name, RecordProcedure, false)
	if err != nil {
		return nil, 0, err
	}
	out := []ProcedureView{}
	for _, r := range recs {
		text, whole, err := x.Agent.wholeDoc(ctx, s, r.c)
		if err != nil {
			return nil, 0, err
		}
		steps, ok := ParseProcedure(text)
		if !whole || !ok {
			hidden++
			continue
		}
		out = append(out, ProcedureView{Doc: r.key, Cite: r.c.Cite, Title: titleOrID(r.c), Space: r.space, Schedule: ScheduleOf(text), Steps: len(steps)})
	}
	return out, hidden, nil
}

// elsewhereOwner is who a step done in another department has (SB-7703): its role's agent's
// person when that agent works now, else the role's first holder there as a person's step,
// else whoever started the run.
func (x Stewards) elsewhereOwner(ctx context.Context, elsewhere, starter string) (string, bool, error) {
	sp, role, _ := strings.Cut(elsewhere, "/")
	h, why, err := x.HeadOf(ctx, sp, role)
	if err != nil {
		return "", false, err
	}
	if why == "" {
		return h.Email, true, nil
	}
	holders, _, err := x.RoleHolders(ctx, sp, role)
	if err != nil {
		return "", false, err
	}
	if len(holders) > 0 {
		return holders[0], false, nil
	}
	return starter, false, nil
}

// elsewhereScope is how step a, done in another department, is asked: as that role's agent's
// person in its space. waitOn is the person it waits on instead when that agent doesn't work
// now; the route is not a handoff (LAW-38).
func (x Stewards) elsewhereScope(ctx context.Context, a Action) (context.Context, tenancy.Scope, string, string, string, error) {
	sp, role, _ := strings.Cut(a.Elsewhere, "/")
	h, why, err := x.HeadOf(ctx, sp, role)
	if err != nil {
		return ctx, tenancy.Scope{}, "", "", "", err
	}
	if why != "" {
		return ctx, tenancy.Scope{}, "", "", a.Email, nil
	}
	hctx, s, ok := x.headScope(ctx, h)
	if !ok {
		return ctx, tenancy.Scope{}, "", "", a.Email, nil
	}
	return hctx, s, sp, h.Agent, "", nil
}
