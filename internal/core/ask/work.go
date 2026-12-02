package ask

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// Heads and their work (sb-departments(7), Agents that follow the book; SB-7203 to SB-7206):
// a role may name a head agent, which works only as the role's one active holder who let it
// (LAW-37), checked at every step. Each piece of its work is a work item: a request, an
// email, a ticket, a service request or an agent run of a procedure. The head follows a
// precedent when one fits, does the procedure's agent steps, and asks its person one
// question when it should, going on from its checkpoint with their answer. Nothing it makes
// leaves before the rules have checked it (LAW-40) and its person has accepted it.

// The states of a work item.
const (
	WorkQueued  = "queued"
	WorkWorking = "working"
	WorkWaiting = "waiting"
	WorkDone    = "done"
	WorkFailed  = "failed"
	WorkHanded  = "handed"
)

// Where a work item came from.
const (
	FromRequest      = "request"
	FromMail         = "mail"
	FromTicket       = "ticket"
	FromService      = "service"
	FromStep         = "step"
	FromOrchestrator = "orchestrator"
	FromHandoff      = "handoff"
	FromCommitment   = "commitment" // SB-9004: a promise to a customer its role's agent works on
)

// How a work item ended.
const (
	OutcomeAccepted   = "accepted"
	OutcomeEdited     = "edited"
	OutcomeDiscarded  = "discarded"
	OutcomeHandedBack = "handed_back"
)

// Limits of a head's work.
const (
	// MaxWorkQuestions is the most questions an item asks; the next hands it back.
	MaxWorkQuestions = 3
	// MaxWorkAnswer is the longest answer to a head's question.
	MaxWorkAnswer = 1000
	// DefaultAnswerWithin is a role's answer_within, in working days.
	DefaultAnswerWithin = 1
)

// AgentProcedureStep is the agent that does one [agent] step of a procedure (SB-7202).
const AgentProcedureStep = "procedure-step"

// DraftPrecedent is a precedent drafted from an accepted work item (SB-7206).
const DraftPrecedent = "precedent"

// RecordPrecedent is a precedent's record type.
const RecordPrecedent = "precedent"

// WorkItem is one piece of a head's work. Title is shown only to someone who can open its
// source; every change is audited with ids only.
type WorkItem struct {
	ID       string `json:"id"`
	Tenant   string `json:"tenant"`
	Space    string `json:"space"` // by name
	Head     string `json:"head"`  // the agent
	Role     string `json:"role"`
	From     string `json:"from"`
	Source   string `json:"source"` // a document (KIND:ID), or a request's question (qs_…)
	Title    string `json:"title"`
	Category string `json:"category,omitempty"`
	// Procedure is the procedure it runs (KIND:ID) at Version, and Run its run.
	Procedure string `json:"procedure,omitempty"`
	Version   int    `json:"version,omitempty"`
	Run       string `json:"run,omitempty"`
	// Precedent is the precedent (KIND:ID@VERSION) it followed (SB-7206).
	Precedent string `json:"precedent,omitempty"`
	State     string `json:"state"`
	// WaitsOn are the people it waits on, by email.
	WaitsOn []string `json:"waits_on,omitempty"`
	Due     string   `json:"due,omitempty"`
	CostUSD float64  `json:"cost_usd"`
	// Tiers counts the model calls its runs made by tier (small, main, deep) (SB-8106).
	Tiers   map[string]int `json:"tiers,omitempty"`
	Outcome string         `json:"outcome,omitempty"`
	// PromisedBy is when a request's role promised to answer it, and Nudged and Climbed
	// whether its people and its role's manager were told (SB-8302).
	PromisedBy *time.Time `json:"promised_by,omitempty"`
	Nudged     bool       `json:"nudged,omitempty"`
	Climbed    bool       `json:"climbed,omitempty"`
	Parent     string     `json:"parent,omitempty"`
	// Question is the one question it waits on, Asked how many it asked, and Answer its
	// person's latest answer until the work that needed it has used it (SB-7205).
	Question *HeadQuestion `json:"question,omitempty"`
	Asked    int           `json:"asked,omitempty"`
	Answer   string        `json:"answer,omitempty"`
	// NearOK is its person's go-ahead for an output near a rule's limit.
	NearOK bool `json:"near_ok,omitempty"`
	// Consults are its job agent's questions to other departments (SB-7906), and Answered
	// the questions its person answered (SB-7907).
	Consults []ItemConsult      `json:"consults,omitempty"`
	Answered []AnsweredQuestion `json:"answered,omitempty"`
	// Result is what it made, waiting to be accepted; Blocked the rule that last blocked it.
	Result  *WorkResult `json:"result,omitempty"`
	Blocked string      `json:"blocked,omitempty"`
	// Stopped is why its head stopped, when it did (LAW-37); its item then waits on the
	// space's stewards.
	Stopped string    `json:"stopped,omitempty"`
	Failed  string    `json:"failed,omitempty"` // why its work failed
	At      time.Time `json:"at"`
	Updated time.Time `json:"updated"`
	// Plan, Objective, Shared and Chain are the orchestrator's (SB-7301, SB-7304).
	Plan      string   `json:"plan,omitempty"`
	Objective string   `json:"objective,omitempty"`
	Chain     []string `json:"chain,omitempty"`
	Shared    []string `json:"shared,omitempty"`
	// Routed is the job agent's item a head routed this one to, and Via, on that item, the
	// head that routed it (SB-7503); its accepted result comes back to the head's item.
	Routed string `json:"routed,omitempty"`
	Via    string `json:"via,omitempty"`
	// QueueTold is its agent's person and owner told its queue is behind (SB-7507).
	QueueTold bool `json:"queue_told,omitempty"`
}

// HeadQuestion is a head's one question to its person.
type HeadQuestion struct {
	Text    string    `json:"text"`
	Why     string    `json:"why"`
	Step    int       `json:"step,omitempty"`
	At      time.Time `json:"at"`
	Climbed int       `json:"climbed,omitempty"` // 1: the reports_to role's holders; 2: the stewards
	Told    bool      `json:"told,omitempty"`
}

// WorkResult is what a head made: its text and its cites.
type WorkResult struct {
	Text  string   `json:"text"`
	Cites []string `json:"cites"`
	Label string   `json:"label,omitempty"`
}

// StandIn is a role holder's "Let the agent work as me", for one role of one space.
type StandIn struct {
	ID     string    `json:"id"` // SPACE/ROLE
	Tenant string    `json:"tenant"`
	Space  string    `json:"space"`
	Role   string    `json:"role"`
	User   string    `json:"user"`
	Email  string    `json:"email"`
	At     time.Time `json:"at"`
	// Cover is a manager covering a vacant seat until Until (SB-7505).
	Cover bool      `json:"cover,omitempty"`
	Until time.Time `json:"until,omitempty"`
	// Delegate is who taps for its person while they are out of office (SB-8004).
	Delegate     string `json:"delegate,omitempty"`
	DelegateUser string `json:"delegate_user,omitempty"`
}

// StandInAsk asks a role's holder to let its head work as them.
type StandInAsk struct {
	Space string `json:"space"`
	Role  string `json:"role"`
	Agent string `json:"agent"`
}

// WorkStore keeps work items and stand-ins.
type WorkStore interface {
	PutWork(ctx context.Context, w WorkItem) error
	GetWork(ctx context.Context, tenant, id string) (WorkItem, bool, error)
	// WorkIn lists a space's items; "" lists every space's.
	WorkIn(ctx context.Context, tenant, space string) ([]WorkItem, error)
	PutStandIn(ctx context.Context, s StandIn) error
	DeleteStandIn(ctx context.Context, tenant, id string) error
	StandIns(ctx context.Context, tenant string) ([]StandIn, error)
	// Plans are the orchestrator's (SB-7301) and rehearsals a head's (SB-7307).
	PutPlan(ctx context.Context, p WorkPlan) error
	GetPlan(ctx context.Context, tenant, id string) (WorkPlan, bool, error)
	PlansOf(ctx context.Context, tenant, owner string) ([]WorkPlan, error)
	// Plans are every plan of the cell (SB-7701, SB-7702).
	Plans(ctx context.Context, tenant string) ([]WorkPlan, error)
	PutRehearsal(ctx context.Context, r Rehearsal) error
	Rehearsals(ctx context.Context, tenant, space string) ([]Rehearsal, error)
	// Grants, acts, levels and corrections are the act path's (SB-7401 to SB-7406).
	PutGrant(ctx context.Context, g Grant) error
	GetGrant(ctx context.Context, tenant, id string) (Grant, bool, error)
	Grants(ctx context.Context, tenant string) ([]Grant, error)
	PutAct(ctx context.Context, a AgentAct) error
	GetAct(ctx context.Context, tenant, id string) (AgentAct, bool, error)
	ActsIn(ctx context.Context, tenant, space string) ([]AgentAct, error)
	// Hires are the hirings of job agents (SB-7504).
	PutHire(ctx context.Context, h Hire) error
	Hires(ctx context.Context, tenant string) ([]Hire, error)
	PutAutonomy(ctx context.Context, a Autonomy) error
	Autonomies(ctx context.Context, tenant string) ([]Autonomy, error)
	PutCorrection(ctx context.Context, c CorrectionTally) error
	Corrections(ctx context.Context, tenant string) ([]CorrectionTally, error)
}

// Open says whether an item is still being worked or waited on.
func (w WorkItem) Open() bool {
	return w.State == WorkQueued || w.State == WorkWorking || w.State == WorkWaiting
}

type headKey struct{}

// WithHeadRun marks ctx as a head's work, so its outputs are checked as a head's.
func WithHeadRun(ctx context.Context) context.Context { return context.WithValue(ctx, headKey{}, true) }

func headRun(ctx context.Context) bool { v, _ := ctx.Value(headKey{}).(bool); return v }

// StandInFor is who a head works as (LAW-37): the role's one active holder, who agreed for
// that role, with the user id they agreed as. Any other case, none.
func StandInFor(space string, m RoleMeta, active []string, consents []StandIn, userOf func(email string) (string, bool)) (StandIn, bool) {
	if m.Agent == "" || len(active) != 1 {
		return StandIn{}, false
	}
	user, ok := userOf(active[0])
	if !ok {
		return StandIn{}, false
	}
	for _, c := range consents {
		if !c.Cover && c.Space == space && c.Role == m.Name && c.Email == active[0] && c.User == user {
			return c, true
		}
	}
	return StandIn{}, false
}

// Head is a role's head as it works now: its agent, and the person it works as.
type Head struct {
	Space, Role, Agent string
	Email, User        string
	ReportsTo          string
	AnswerWithin       int
	// Covering is a vacant seat's agent working as the manager who covers it (SB-7505): one
	// tap per act, no grants.
	Covering bool
}

// WhyHeadPaused is a head paused in its space (kill scope agent:NAME@SPACE): its items wait,
// queued, and go on when it is resumed.
const WhyHeadPaused = "the head is paused in this space"

// waitPaused leaves an item queued while its head is paused.
func (x Stewards) waitPaused(ctx context.Context, w *WorkItem) error {
	w.State = WorkQueued
	return x.putWork(ctx, w)
}

// headRoles are space name's roles that name a head.
func (x Stewards) headRoles(ctx context.Context, name string) ([]RoleMeta, error) {
	cand, err := x.candidates(ctx, []string{name}, RecordRole)
	if err != nil {
		return nil, err
	}
	var out []RoleMeta
	for _, r := range cand {
		if m, ok := ParseRole(r.c.Text, r.c.SourceID); ok && m.Agent != "" {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// HeadOf is the head or job agent of role in space name (the first role that names a head,
// for ""), and why it can't work when it can't: LAW-37 at every step.
func (x Stewards) HeadOf(ctx context.Context, name, role string) (Head, string, error) {
	roles, err := x.headRoles(ctx, name)
	if err != nil {
		return Head{}, "", err
	}
	var m *RoleMeta
	for i := range roles {
		if role == "" && IsHead(roles[i].Agent) || role != "" && roles[i].Name == role {
			m = &roles[i]
			break
		}
	}
	if m == nil {
		return Head{}, "no role here names a head", nil
	}
	return x.headOf(ctx, name, *m, true)
}

// headOf is role m's agent as it works now: only an agent the release has, a job agent only
// once a named person hired it (SB-7504, when hired is true), as the role's one active
// holder who let it, or, for a vacant seat, the manager who covers it (SB-7505).
func (x Stewards) headOf(ctx context.Context, name string, m RoleMeta, hired bool) (Head, string, error) {
	active, _, err := x.activeHolders(ctx, m.Holders)
	if err != nil {
		return Head{}, "", err
	}
	h := Head{Space: name, Role: m.Name, Agent: m.Agent, ReportsTo: m.ReportsTo, AnswerWithin: m.AnswerWithin}
	if !IsStaff(m.Agent) {
		return h, "the role names " + m.Agent + ", which this release doesn't have", nil
	}
	if x.Agent.AgentPaused != nil && x.Agent.AgentPaused(m.Agent, name) { // SB-7306: Pause on the control room
		return h, WhyHeadPaused, nil
	}
	if x.Work == nil || x.Owner == nil {
		return h, "this cell keeps no stand-ins", nil
	}
	if hired && IsStaff(m.Agent) {
		hi, err := x.hiredFor(ctx, name, m.Name, m.Agent)
		if err != nil {
			return Head{}, "", err
		}
		if hi == nil && IsJob(m.Agent) {
			return h, WhyNotHired, nil
		}
		if hi == nil { // a head: unhired, it works until the window ends (SB-7801)
			over, err := x.headGraceOver(ctx)
			if err != nil {
				return Head{}, "", err
			}
			if over {
				return h, WhyNotHired, nil
			}
		}
	}
	cs, err := x.Work.StandIns(ctx, x.Agent.Tenant)
	if err != nil {
		return Head{}, "", fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	if len(active) == 0 { // a vacant seat: its manager may cover it (SB-7505)
		c, ok, err := x.coverFor(ctx, name, m, cs)
		if err != nil {
			return Head{}, "", err
		}
		if ok {
			h.Email, h.User, h.Covering = c.Email, c.User, true
			return h, "", nil
		}
	}
	if len(active) != 1 {
		return h, "the role " + m.Name + " has no single active holder", nil
	}
	var lookErr error
	si, ok := StandInFor(name, m, active, cs, func(email string) (string, bool) {
		id, ok, err := x.Owner(ctx, email)
		if err != nil {
			lookErr = err
		}
		return id, ok
	})
	if lookErr != nil {
		return Head{}, "", fmt.Errorf("%w: directory: %v", ErrUnavailable, lookErr)
	}
	if !ok {
		return h, "its holder hasn't let it work as them", nil
	}
	h.Email, h.User = si.Email, si.User
	return h, "", nil
}

// WhyNotHired is a job agent no one has hired for its role yet (SB-7504).
const WhyNotHired = "no one has hired its agent for this role yet"

// headScope is the head's person as a scope in its space now; ok false when they aren't
// active, which stops the head.
func (x Stewards) headScope(ctx context.Context, h Head) (context.Context, tenancy.Scope, bool) {
	if x.Rescope == nil {
		return ctx, tenancy.Scope{}, false
	}
	c, s, err := x.Rescope(ctx, h.User, SpaceKey(h.Space), false)
	if err != nil {
		return ctx, tenancy.Scope{}, false
	}
	return WithHeadRun(c), s, true
}

// putWork keeps an item and audits its state, with ids only.
func (x Stewards) putWork(ctx context.Context, w *WorkItem) error {
	if x.Work == nil {
		return fmt.Errorf("%w: this cell keeps no work items", ErrUnavailable)
	}
	w.Updated = x.Now().UTC()
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: "agent:" + w.Head, Kind: "access", Subject: w.ID, State: "work_" + w.State,
		Reason: "from " + w.From, Space: auditSpace(SpaceKey(w.Space))}); err != nil {
		return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if err := x.Work.PutWork(ctx, *w); err != nil {
		return fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	return nil
}

// newWork is a new item for head h.
func (x Stewards) newWork(h Head, from, source, title string) WorkItem {
	now := x.Now().UTC()
	return WorkItem{ID: x.NewID("wk_"), Tenant: x.Agent.Tenant, Space: h.Space, Head: h.Agent, Role: h.Role, From: from, Source: source,
		Title: firstLine(title), State: WorkQueued, At: now, Updated: now}
}

// askPerson stops w at a checkpoint with one question to its person; a fourth question
// hands it back to them (SB-7205).
func (x Stewards) askPerson(w *WorkItem, h Head, text, why string, step int) {
	w.Asked++
	w.State, w.WaitsOn = WorkWaiting, []string{h.Email}
	if w.Asked > MaxWorkQuestions {
		w.Outcome, w.Question = OutcomeHandedBack, nil
		return
	}
	w.Question = &HeadQuestion{Text: firstLine(text), Why: why, Step: step, At: x.Now().UTC()}
}

// stopHead moves an item whose head can't work any more to the space's stewards.
func (x Stewards) stopHead(ctx context.Context, w *WorkItem, why string) error {
	w.Stopped, w.State = why, WorkWaiting
	w.Question = &HeadQuestion{Text: "The head stopped (" + why + "): take this over or discard it.", Why: "head_stopped", At: x.Now().UTC()}
	w.WaitsOn = x.stewardEmails(ctx, w.Space)
	return x.putWork(ctx, w)
}

// stewardEmails are space name's active stewards, by email.
func (x Stewards) stewardEmails(ctx context.Context, name string) []string {
	if x.StewardPeople == nil {
		return nil
	}
	ps, err := x.StewardPeople(ctx, SpaceKey(name))
	if err != nil {
		return nil
	}
	var out []string
	for _, p := range ps {
		out = append(out, strings.ToLower(p.Email))
	}
	return out
}

// TakeRequest is a request to space name taken by its head, when one works there: a work
// item from the request, worked at once (SB-7204). No head, no item.
func (x Stewards) TakeRequest(ctx context.Context, q StewardQuestion) (*WorkItem, error) {
	if x.Work == nil || q.Request == nil || !strings.HasPrefix(q.Space, "spc_") {
		return nil, nil
	}
	name := strings.TrimPrefix(q.Space, "spc_")
	role := ""
	if q.Role != nil {
		role = q.Role.Name
	}
	h, why, err := x.HeadOf(ctx, name, role)
	if err != nil || why != "" {
		return nil, err
	}
	w := x.newWork(h, FromRequest, q.ID, q.Question)
	w.Category, w.Due, w.PromisedBy = q.Request.Category, q.Request.Due.Format("2006-01-02"), q.Request.PromisedBy
	if err := x.putWork(ctx, &w); err != nil {
		return nil, err
	}
	return &w, x.workOn(ctx, &w)
}

// TakeDraft records a trigger's draft its head made as a work item waiting on its person
// to accept (SB-7204): a new email, a service request or a ticket.
func (x Stewards) TakeDraft(ctx context.Context, h Head, from string, q StewardQuestion) (WorkItem, error) {
	w := x.newWork(h, from, q.ID, q.Question)
	w.State, w.WaitsOn = WorkWaiting, []string{h.Email}
	if q.Thread != nil {
		w.Result = &WorkResult{Text: q.Thread.Text, Cites: q.Thread.Sources}
	}
	return w, x.putWork(ctx, &w)
}

// workOn does a non-run item's work as its head's person: follow a precedent, else ask;
// then draft, cited and checked, and wait for its person to accept.
func (x Stewards) workOn(ctx context.Context, w *WorkItem) error {
	if !w.Open() || w.Outcome != "" {
		return nil
	}
	if w.Run != "" {
		return x.advanceRun(ctx, w)
	}
	h, why, err := x.HeadOf(ctx, w.Space, w.Role)
	if err != nil {
		return err
	}
	if why == WhyHeadPaused {
		return x.waitPaused(ctx, w)
	}
	if why != "" {
		return x.stopHead(ctx, w, why)
	}
	hctx, s, ok := x.headScope(ctx, h)
	if !ok {
		return x.stopHead(ctx, w, "its person isn't active")
	}
	if done, err := x.staffFirst(ctx, w, h); err != nil || done { // SB-7503, SB-7507
		return err
	}
	var docs []string
	if w.Precedent == "" && w.Answer == "" && w.Procedure == "" { // SB-7302: triage by code, a procedure first
		proc, err := x.procedureFor(hctx, s, w.Space, w.From, w.Category)
		if err != nil {
			return err
		}
		if proc != "" {
			l := Legwork{Stewards: x, Actions: x.Actions, Agent: x.Agent, NewID: x.NewID, Now: x.Now}
			v, err := l.startRun(hctx, s, w.Space, proc, &h)
			switch {
			case err == nil:
				w.Procedure, w.Run, w.Version = proc, v.ID, versionOf(v.Cite)
				return x.advanceRun(ctx, w)
			case !errors.Is(err, ErrInvalid): // a procedure that hasn't passed its gate is passed over (SB-7207)
				return x.failWork(ctx, w, err)
			}
		}
		p, err := x.precedentFor(hctx, s, w.Space, w.From, w.Category, w.Title)
		if err != nil {
			return err
		}
		if p != nil {
			w.Precedent = p.Cite
		}
	}
	if w.Precedent != "" {
		docs = append(docs, docKey(w.Precedent))
	}
	if w.Precedent == "" && w.Answer == "" && w.Objective == "" { // an orchestrator's objective is an instruction already
		x.askPerson(w, h, "No procedure or precedent fits this "+w.From+". How should I handle it?", "nothing_fits", 0)
		return x.putWork(ctx, w)
	}
	q := w.Title
	if w.Objective != "" {
		q = w.Objective
	}
	if w.Answer != "" {
		q += "\n\nMy person said: " + w.Answer // the person's own words, never a document (LAW-09)
	}
	if q, err = x.withJobBrief(ctx, h, q); err != nil {
		return err
	}
	resp, err := x.Agent.Ask(hctx, s, Request{Agent: agentOf(h.Agent), Question: q, Documents: docs})
	if err != nil {
		return x.failWork(ctx, w, err)
	}
	x.addCost(ctx, w, resp.Trace)
	text, cites := DraftText(resp.Answer), citesOf(resp)
	w.Answer = ""
	if len(cites) == 0 {
		x.askPerson(w, h, "I found nothing I could cite for this. What should I use?", "no_cite", 0)
		return x.putWork(ctx, w)
	}
	near, err := x.Guard(hctx, w.Space, Output{Agent: h.Agent, Head: true, Text: text, Label: resp.Label})
	if errors.Is(err, ErrRuleBlocked) {
		w.Blocked = blockedBy(err)
		x.askPerson(w, h, "A rule blocked my draft: "+strings.TrimPrefix(err.Error(), ErrRuleBlocked.Error()+": ")+". How should I go on?", "rule_blocked", 0)
		return x.putWork(ctx, w)
	}
	if err != nil {
		return err
	}
	if len(near) > 0 && !w.NearOK {
		x.askPerson(w, h, "My draft is near the limit of "+near[0].Rule.Title+". Shall I go on with it?", "near_limit", 0)
		return x.putWork(ctx, w)
	}
	if bound, why, err := x.bindingDecisions(ctx, w.Space, AgentAct{Target: w.Title, Cites: cites}, ActPayload{Text: text}); err == nil && len(bound) > 0 {
		cites = uniq(append(cites, bound...)) // SB-8105: a draft touching a binding decision cites it
		text += "\n- " + strings.TrimSuffix(why, ": a person taps it") + "."
	}
	w.Result = &WorkResult{Text: text, Cites: cites, Label: resp.Label}
	w.State, w.WaitsOn, w.Question = WorkWaiting, []string{h.Email}, nil
	return x.putWork(ctx, w)
}

// failWork records an item whose work failed: a model or source that can't be reached
// waits for the next tick; anything else fails it.
func (x Stewards) failWork(ctx context.Context, w *WorkItem, err error) error {
	if errors.Is(err, ErrUnavailable) || errors.Is(err, ErrPending) || errors.Is(err, ErrBudget) || errors.Is(err, ErrKilled) || errors.Is(err, ErrRate) {
		w.State = WorkQueued
		return x.putWork(ctx, w)
	}
	w.State, w.Failed = WorkFailed, firstLine(err.Error()) // the agent's own validation text, never content
	return x.putWork(ctx, w)
}

// addCost adds an answer's model spend to an item.
func (x Stewards) addCost(ctx context.Context, w *WorkItem, trace string) {
	if trace == "" {
		return
	}
	if t, ok, err := x.Agent.Store.GetTrace(ctx, x.Agent.Tenant, trace); err == nil && ok {
		w.CostUSD += t.CostUSD
		tier := t.Tier
		if tier == "" {
			tier = TierMain // a cell with one model answers on its main tier
		}
		if w.Tiers == nil {
			w.Tiers = map[string]int{}
		}
		w.Tiers[tier]++ // SB-8106
	}
}

// StartAgentRun starts an agent run of procedure doc in space name, for s, a member who can
// open all of it: its head must work, and the procedure must pass its gate (SB-7202,
// SB-7207). Its agent steps are done at once, in order, up to the first person's step.
func (l Legwork) StartAgentRun(ctx context.Context, s tenancy.Scope, name, doc string) (RunView, error) {
	x := l.Stewards
	h, why, err := x.HeadOf(ctx, name, "")
	if err != nil {
		return RunView{}, err
	}
	if why != "" {
		return RunView{}, fmt.Errorf("%w: the head can't run this: %s", ErrInvalid, why)
	}
	v, err := l.startRun(ctx, s, name, doc, &h)
	if err != nil {
		return RunView{}, err
	}
	w := x.newWork(h, FromStep, doc, v.Title)
	w.Procedure, w.Run, w.Version, w.State = doc, v.ID, versionOf(v.Cite), WorkWorking
	if err := x.putWork(ctx, &w); err != nil {
		return RunView{}, err
	}
	if err := x.advanceRun(ctx, &w); err != nil {
		return RunView{}, err
	}
	return l.ProcedureRun(ctx, s, name, v.ID)
}

// advanceRun does a run's agent steps in order, as its head's person, from its checkpoint:
// each is asked with procedure-step, must cite, passes its check and the rules, and is kept
// and done; at a person's step, or a question, the run waits. No step done runs again.
func (x Stewards) advanceRun(ctx context.Context, w *WorkItem) error {
	if !w.Open() || w.Outcome != "" || x.Actions == nil {
		return nil
	}
	h, why, err := x.HeadOf(ctx, w.Space, w.Role)
	if err != nil {
		return err
	}
	if why == WhyHeadPaused {
		return x.waitPaused(ctx, w)
	}
	if why != "" {
		return x.stopHead(ctx, w, why) // LAW-37: checked at every step
	}
	hctx, s, ok := x.headScope(ctx, h)
	if !ok {
		return x.stopHead(ctx, w, "its person isn't active")
	}
	steps, err := (Legwork{Stewards: x, Actions: x.Actions, Agent: x.Agent}).runSteps(ctx, w.Space, w.Run)
	if err != nil {
		return err
	}
	done := map[int]bool{}
	for _, a := range steps {
		done[a.Step] = a.DoneAt != nil
	}
	for i := range steps {
		a := steps[i]
		if a.DoneAt != nil {
			continue
		}
		if !a.Agent {
			w.State, w.WaitsOn, w.Question = WorkWaiting, []string{a.Email}, nil
			return x.putWork(ctx, w)
		}
		if a.After > 0 && !done[a.After] {
			w.State, w.WaitsOn = WorkWaiting, nil
			return x.putWork(ctx, w)
		}
		q := "Step " + strconv.Itoa(a.Step) + " of " + w.Title + ": " + a.Text
		if w.Answer != "" && w.Question == nil {
			q += "\n\nMy person said: " + w.Answer // their own words (LAW-09)
		}
		sctx, ss, sspace, sagent := hctx, s, w.Space, h.Agent
		if a.Elsewhere != "" { // SB-7703: done as that role's agent's person, in its space
			var waitOn string
			if sctx, ss, sspace, sagent, waitOn, err = x.elsewhereScope(ctx, a); err != nil {
				return err
			}
			if waitOn != "" {
				w.State, w.WaitsOn, w.Question = WorkWaiting, []string{waitOn}, nil
				return x.putWork(ctx, w)
			}
		}
		resp, err := x.Agent.Ask(sctx, ss, Request{Agent: AgentProcedureStep, Question: q, Documents: a.Sources})
		if err != nil {
			return x.failWork(ctx, w, err)
		}
		x.addCost(ctx, w, resp.Trace)
		text, cites := DraftText(resp.Answer), citesOf(resp)
		if len(cites) == 0 {
			x.askPerson(w, h, "Step "+strconv.Itoa(a.Step)+" found nothing to cite. What should it use?", "no_cite", a.Step)
			return x.putWork(ctx, w)
		}
		if a.Check != "" {
			kind, val, _ := strings.Cut(a.Check, ":")
			c, err := ParseCheck(kind, val)
			broken, _, why := true, false, "its check can't be run: "
			if err == nil {
				broken, _, why = CheckRule(c, Output{Agent: AgentProcedureStep, Head: true, Text: text, Label: resp.Label})
			} else {
				why += err.Error()
			}
			if broken && !w.NearOK {
				x.askPerson(w, h, "Step "+strconv.Itoa(a.Step)+" failed its check ("+why+"). How should I go on?", "check_failed", a.Step)
				return x.putWork(ctx, w)
			}
		}
		near, err := x.Guard(sctx, sspace, Output{Agent: sagent, Head: true, Text: text, Label: resp.Label})
		if errors.Is(err, ErrRuleBlocked) {
			w.Blocked = blockedBy(err)
			x.askPerson(w, h, "A rule blocked step "+strconv.Itoa(a.Step)+". How should I go on?", "rule_blocked", a.Step)
			return x.putWork(ctx, w)
		}
		if err != nil {
			return err
		}
		if len(near) > 0 && !w.NearOK {
			x.askPerson(w, h, "Step "+strconv.Itoa(a.Step)+" is near the limit of "+near[0].Rule.Title+". Shall I go on?", "near_limit", a.Step)
			return x.putWork(ctx, w)
		}
		now := x.Now().UTC()
		a.Output, a.Cites, a.DoneAt = text, cites, &now
		if err := x.Actions.PutAction(ctx, a); err != nil {
			return fmt.Errorf("%w: actions: %v", ErrUnavailable, err)
		}
		done[a.Step], steps[i] = true, a // BUG-0035: the result had only the steps of earlier passes
		w.Answer, w.NearOK, w.Question = "", false, nil
	}
	var b strings.Builder
	var all []string
	for _, a := range steps {
		if a.Agent && a.Output != "" {
			if a.Elsewhere != "" { // SB-7703: shown only where the run's person can open every cite
				if ok, err := x.Agent.openAll(hctx, s, docKeys(a.Cites)); err != nil {
					return err
				} else if !ok {
					sp, _, _ := strings.Cut(a.Elsewhere, "/")
					b.WriteString("Step " + strconv.Itoa(a.Step) + ": done in " + sp + "; " + strconv.Itoa(len(a.Cites)) + " sources you can't open.\n")
					continue
				}
			}
			b.WriteString("Step " + strconv.Itoa(a.Step) + ":\n" + a.Output + "\n")
			all = append(all, a.Cites...)
		}
	}
	w.Result = &WorkResult{Text: strings.TrimSpace(b.String()), Cites: uniq(all)}
	w.State, w.WaitsOn, w.Question = WorkWaiting, []string{h.Email}, nil
	return x.putWork(ctx, w)
}

// StepEnded goes on with an agent run once a person's step of it ended.
func (x Stewards) StepEnded(ctx context.Context, a Action) error {
	if x.Work == nil || a.Run == "" {
		return nil
	}
	items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, a.Space)
	if err != nil {
		return fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	for _, w := range items {
		if w.Run == a.Run && w.Open() {
			w := w
			return x.advanceRun(ctx, &w)
		}
	}
	return nil
}

// myItem is item id when it waits on s.
func (x Stewards) myItem(ctx context.Context, s tenancy.Scope, id string) (WorkItem, error) {
	if x.Work == nil {
		return WorkItem{}, ErrNotFound
	}
	w, found, err := x.Work.GetWork(ctx, x.Agent.Tenant, id)
	if err != nil {
		return WorkItem{}, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	if !found || !w.Open() || !anyIn(w.WaitsOn, x.emailSet(ctx, s.User())) {
		return WorkItem{}, ErrNotFound
	}
	return w, nil
}

// AnswerWork is the person an item waits on answering its head's question: the work goes on
// from its checkpoint with the answer as their own words (SB-7205).
func (x Stewards) AnswerWork(ctx context.Context, s tenancy.Scope, id, text string) (WorkItem, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > MaxWorkAnswer {
		return WorkItem{}, fmt.Errorf("%w: an answer of 1 to %d characters", ErrInvalid, MaxWorkAnswer)
	}
	w, err := x.myItem(ctx, s, id)
	if err != nil {
		return WorkItem{}, err
	}
	if w.Question == nil || w.Outcome != "" {
		return WorkItem{}, fmt.Errorf("%w: it asked nothing", ErrInvalid)
	}
	if w.Question.Why == "head_stopped" {
		return WorkItem{}, fmt.Errorf("%w: its head stopped; accept or discard it", ErrInvalid)
	}
	w.NearOK = w.Question.Why == "near_limit" || w.Question.Why == "check_failed"
	if err := x.learn(ctx, s, &w, w.Question.Text, text); err != nil { // SB-7907
		return WorkItem{}, err
	}
	w.Answer, w.Question, w.State = text, nil, WorkWorking
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: w.ID, State: "work_answered", Reason: "answered the head's question",
		PayloadSHA256: hashOf(text), Space: auditSpace(SpaceKey(w.Space))}); err != nil {
		return WorkItem{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if err := x.workOn(ctx, &w); err != nil {
		return WorkItem{}, err
	}
	if w.Outcome == OutcomeHandedBack { // SB-7406: a hand-back asks the stewards for a procedure or precedent
		q := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: SpaceKey(w.Space), At: x.Now().UTC(),
			Question:   firstLine("The " + w.Head + " head handed back " + w.ID + " after three questions: a procedure or a precedent for it would help."),
			Correction: &CorrectionMeta{Kind: "step", Evidence: []string{w.ID}}}
		if err := x.Store.PutStewardQuestion(ctx, q); err != nil {
			return WorkItem{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
	}
	return w, nil
}

// AcceptWork is the person an item waits on accepting what it made, as it is or after they
// edited it: a request is answered with it, as them, and the head drafts a precedent for the
// space's stewards to publish (SB-7206).
func (x Stewards) AcceptWork(ctx context.Context, s tenancy.Scope, id string, edited bool) (WorkItem, error) {
	return x.AcceptEdited(ctx, s, id, edited, "")
}

// AcceptEdited is AcceptWork with the person's edited text, when they edited it: the result
// becomes theirs, and what they took out is counted toward a proposed rule (SB-7406).
func (x Stewards) AcceptEdited(ctx context.Context, s tenancy.Scope, id string, edited bool, text string) (WorkItem, error) {
	w, err := x.myItem(ctx, s, id)
	if err != nil {
		return WorkItem{}, err
	}
	if w.Result == nil || (w.Question != nil && w.Question.Why != "head_stopped") {
		return WorkItem{}, fmt.Errorf("%w: nothing to accept yet", ErrInvalid)
	}
	w.State, w.Outcome, w.Question, w.WaitsOn = WorkDone, OutcomeAccepted, nil, nil
	if edited || strings.TrimSpace(text) != "" {
		w.Outcome = OutcomeEdited
	}
	if t := strings.TrimSpace(text); t != "" && t != w.Result.Text {
		if utf8.RuneCountInString(t) > MaxReply {
			return WorkItem{}, fmt.Errorf("%w: an edited result is at most %d characters", ErrInvalid, MaxReply)
		}
		if err := x.Edited(ctx, w.Space, w.ID, w.Result.Text, t); err != nil {
			return WorkItem{}, err
		}
		r := *w.Result
		r.Text = t
		w.Result = &r
	}
	if w.From == FromRequest && strings.HasPrefix(w.Source, "qs_") {
		now := x.Now().UTC()
		if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, w.Source, func(q *StewardQuestion) error {
			if q.Reply == nil {
				q.Reply = &StewardReply{By: s.User(), Text: w.Result.Text, Cites: w.Result.Cites, At: now}
			}
			return nil
		}); err != nil {
			return WorkItem{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
	}
	if err := x.putWork(ctx, &w); err != nil {
		return WorkItem{}, err
	}
	if err := x.routedBack(ctx, w); err != nil { // SB-7503
		return WorkItem{}, err
	}
	if err := x.draftPrecedent(ctx, s, w); err != nil {
		return WorkItem{}, err
	}
	if err := x.procedureCases(ctx, s, w); err != nil { // SB-7207
		return WorkItem{}, err
	}
	return w, nil
}

// DiscardWork ends an item waiting on s with nothing kept.
func (x Stewards) DiscardWork(ctx context.Context, s tenancy.Scope, id string) (WorkItem, error) {
	w, err := x.myItem(ctx, s, id)
	if err != nil {
		return WorkItem{}, err
	}
	w.State, w.Outcome, w.Question, w.WaitsOn = WorkDone, OutcomeDiscarded, nil, nil
	return w, x.putWork(ctx, &w)
}

// draftPrecedent puts an accepted item's precedent in its space's stewards' queue, marked
// as its head's (LAW-28): what was asked, what was done, the sources it cited with their
// versions and the outcome. Nothing is a precedent until a steward publishes it.
func (x Stewards) draftPrecedent(ctx context.Context, s tenancy.Scope, w WorkItem) error {
	if w.Result == nil || len(w.Result.Cites) == 0 {
		return nil
	}
	front := []string{"type: precedent", "from: " + w.From}
	if w.Category != "" {
		front = append(front, "category: "+w.Category)
	}
	if w.Procedure != "" {
		front = append(front, "procedure: "+w.Procedure)
	}
	front = append(front, "sources: "+strings.Join(w.Result.Cites, ", ")) // published as the note's front matter
	done := w.Result.Text
	head, tail := "Asked: "+w.Title+"\n\nDone:\n", "\n\nOutcome: "+w.Outcome
	if room := MaxReply - utf8.RuneCountInString(head+tail); utf8.RuneCountInString(done) > room { // a reply's limit
		done = string([]rune(done)[:max(room-1, 0)]) + "…"
	}
	text := head + done + tail
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: firstLine("Precedent: " + w.Title), Space: SpaceKey(w.Space),
		At: x.Now().UTC(), Thread: &SavedThread{Text: text, Agent: w.Head, Kind: DraftPrecedent, Release: x.Agent.Release, Asked: w.Title, Sources: w.Result.Cites, Front: front}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: sq.ID, State: "drafted",
		PayloadSHA256: hashOf(text), Reason: "agent " + w.Head + " drafted a precedent", Space: auditSpace(SpaceKey(w.Space))}); err != nil {
		return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return x.Store.PutStewardQuestion(ctx, sq)
}

// PrecedentRef is a precedent a new item follows.
type PrecedentRef struct {
	Cite  string
	Title string
}

// precedentFor is the precedent of space name an item of from, category and title follows,
// as s opens it: the same from (and category, when both have one), a title sharing at least
// a third of its words, and no source with a newer version (stale, never followed).
func (x Stewards) precedentFor(ctx context.Context, s tenancy.Scope, name, from, category, title string) (*PrecedentRef, error) {
	recs, _, err := x.records(ctx, s, name, RecordPrecedent, false)
	if err != nil {
		return nil, err
	}
	var best *PrecedentRef
	bestScore := 0.0
	for _, r := range recs {
		if !strings.EqualFold(r.fm["from"], from) {
			continue
		}
		if c := r.fm["category"]; c != "" && category != "" && !strings.EqualFold(c, category) {
			continue
		}
		stale, err := x.Agent.staleSources(ctx, listOf(r.fm["sources"]))
		if err != nil {
			return nil, err
		}
		if stale {
			continue
		}
		head := afterFront(r.c.Text) // its title and what was asked
		if len(head) > 400 {
			head = head[:400]
		}
		if sc := wordShare(title, titleOrID(r.c)+" "+head); sc >= 1.0/3 && sc > bestScore {
			bestScore, best = sc, &PrecedentRef{Cite: r.c.Cite, Title: titleOrID(r.c)}
		}
	}
	return best, nil
}

// staleSources says whether any cite (KIND:ID@VERSION) has a newer version in the index, or
// is gone from it.
func (a Agent) staleSources(ctx context.Context, cites []string) (bool, error) {
	lk, ok := a.Index.(ports.DocLookup)
	if !ok || len(cites) == 0 {
		return len(cites) > 0, nil
	}
	refs := make([]ports.SourceRef, 0, len(cites))
	want := map[string]int{}
	for _, c := range cites {
		k := docKey(c)
		kind, id, _ := strings.Cut(k, ":")
		refs = append(refs, ports.SourceRef{Kind: kind, ID: id})
		want[k] = versionOf(c)
	}
	chunks, err := lk.Docs(ctx, a.Tenant, ports.DocQuery{Refs: refs})
	if err != nil {
		return false, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	have := map[string]int{}
	for _, c := range chunks {
		if k := c.Kind + ":" + c.SourceID; c.Version > have[k] {
			have[k] = c.Version
		}
	}
	for k, v := range want {
		if have[k] == 0 || have[k] > v {
			return true, nil
		}
	}
	return false, nil
}

// wordShare is the share of the words (of 3 letters or more) of a that b has too.
func wordShare(a, b string) float64 {
	words := func(s string) map[string]bool {
		out := map[string]bool{}
		for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return (r < 'a' || r > 'z') && (r < '0' || r > '9') }) {
			if len(w) >= 3 {
				out[w] = true
			}
		}
		return out
	}
	wa, wb := words(a), words(b)
	if len(wa) == 0 {
		return 0
	}
	n := 0
	for w := range wa {
		if wb[w] {
			n++
		}
	}
	return float64(n) / float64(len(wa))
}

// WorkView is one item as someone may see it.
type WorkView struct {
	ID        string        `json:"id"`
	Space     string        `json:"space"`
	Head      string        `json:"head"`
	From      string        `json:"from"`
	Title     string        `json:"title,omitempty"`
	State     string        `json:"state"`
	WaitsOn   []string      `json:"waits_on,omitempty"`
	Waiting   bool          `json:"waiting,omitempty"`
	Due       string        `json:"due,omitempty"`
	CostUSD   float64       `json:"cost_usd"`
	Outcome   string        `json:"outcome,omitempty"`
	Procedure string        `json:"procedure,omitempty"`
	Run       string        `json:"run,omitempty"`
	Precedent string        `json:"precedent,omitempty"`
	Parent    string        `json:"parent,omitempty"`
	Question  *HeadQuestion `json:"question,omitempty"`
	Result    *WorkResult   `json:"result,omitempty"`
	At        time.Time     `json:"at"`
	// Routed and Via link a head's item and its job agent's (SB-7503).
	Routed string `json:"routed,omitempty"`
	Via    string `json:"via,omitempty"`
}

// WorkBoard is GET /v1/spaces/NAME/work.
type WorkBoard struct {
	Space   string     `json:"space"`
	Queued  []WorkView `json:"queued"`
	Working []WorkView `json:"working"`
	Waiting []WorkView `json:"waiting"`
	Done    []WorkView `json:"done"`
	Hidden  int        `json:"hidden"`
}

// sourceOpen says whether s can open an item's source: a request they sent, or answer as a
// steward, or a document through every check a search makes.
func (x Stewards) sourceOpen(ctx context.Context, s tenancy.Scope, w WorkItem, steward bool) (bool, error) {
	if strings.HasPrefix(w.Source, "qs_") {
		if steward {
			return true, nil
		}
		q, found, err := x.Store.GetStewardQuestion(ctx, x.Agent.Tenant, w.Source)
		if err != nil {
			return false, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		return found && q.Asker == s.User(), nil
	}
	if w.Source == "" {
		return false, nil
	}
	return x.Agent.openAll(ctx, s, []string{docKey(w.Source)})
}

// view is w as s sees it: names of people only for the stewards and those people.
func (x Stewards) view(w WorkItem, steward bool, mine map[string]bool) WorkView {
	v := WorkView{ID: w.ID, Space: w.Space, Head: w.Head, From: w.From, Title: w.Title, State: w.State, Due: w.Due, CostUSD: w.CostUSD,
		Outcome: w.Outcome, Procedure: w.Procedure, Run: w.Run, Precedent: w.Precedent, Parent: w.Parent, At: w.At, Routed: w.Routed, Via: w.Via}
	if steward || anyIn(w.WaitsOn, mine) {
		v.WaitsOn = w.WaitsOn
		v.Question = w.Question
	}
	v.Waiting = len(w.WaitsOn) > 0
	return v
}

// Board is space name's Work board for a member: each item titled only when they can open
// its source, the rest counted (LAW-35); done is this week's.
func (x Stewards) Board(ctx context.Context, s tenancy.Scope, name string) (WorkBoard, error) {
	if err := x.member(ctx, s, name); err != nil {
		return WorkBoard{}, err
	}
	out := WorkBoard{Space: name, Queued: []WorkView{}, Working: []WorkView{}, Waiting: []WorkView{}, Done: []WorkView{}}
	if x.Work == nil {
		return out, nil
	}
	items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, name)
	if err != nil {
		return WorkBoard{}, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	_, _, notSteward := x.steward(ctx, s, name)
	mine := x.emailSet(ctx, s.User())
	week := x.Now().UTC().AddDate(0, 0, -7)
	for _, w := range items {
		if !w.Open() && w.Updated.Before(week) {
			continue
		}
		ok, err := x.sourceOpen(ctx, s, w, notSteward == nil)
		if err != nil {
			return WorkBoard{}, err
		}
		if !ok {
			out.Hidden++
			continue
		}
		v := x.view(w, notSteward == nil, mine)
		switch w.State {
		case WorkQueued:
			out.Queued = append(out.Queued, v)
		case WorkWorking:
			out.Working = append(out.Working, v)
		case WorkWaiting:
			out.Waiting = append(out.Waiting, v)
		default:
			out.Done = append(out.Done, v)
		}
	}
	return out, nil
}

// MyWork are the open items waiting on s, each with its question or its result.
func (x Stewards) MyWork(ctx context.Context, s tenancy.Scope) ([]WorkView, error) {
	out := []WorkView{}
	if x.Work == nil {
		return out, nil
	}
	items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return nil, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	mine := x.emailSet(ctx, s.User())
	for _, w := range items {
		if !w.Open() || !anyIn(w.WaitsOn, mine) {
			continue
		}
		v := x.view(w, false, mine)
		if w.Result != nil {
			if ok, err := x.Agent.openAll(ctx, s, docKeys(w.Result.Cites)); err != nil {
				return nil, err
			} else if ok {
				v.Result = w.Result // only what they can open (LAW-26)
			}
		}
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out, nil
}

func docKeys(cites []string) []string {
	out := make([]string, 0, len(cites))
	for _, c := range cites {
		out = append(out, docKey(c))
	}
	return uniq(out)
}

// MyAgent is a role the person holds whose head may work as them.
type MyAgent struct {
	Space   string `json:"space"`
	Role    string `json:"role"`
	Agent   string `json:"agent"`
	Working bool   `json:"working"`
	Single  bool   `json:"single"`
	// Delegate is who taps for them while they are away (SB-8004), shown so they can change
	// it from the web (SB-8101).
	Delegate string `json:"delegate,omitempty"`
}

// MyAgents are the roles s holds now that name a head (SB-7203).
func (x Stewards) MyAgents(ctx context.Context, s tenancy.Scope) ([]MyAgent, error) {
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	mine := x.emailSet(ctx, s.User())
	out := []MyAgent{}
	for _, name := range names {
		if x.member(ctx, s, name) != nil {
			continue
		}
		roles, err := x.headRoles(ctx, name)
		if err != nil {
			return nil, err
		}
		for _, m := range roles {
			if !anyIn(m.Holders, mine) {
				continue
			}
			active, _, err := x.activeHolders(ctx, m.Holders)
			if err != nil {
				return nil, err
			}
			h, why, err := x.HeadOf(ctx, name, m.Name)
			if err != nil {
				return nil, err
			}
			my := MyAgent{Space: name, Role: m.Name, Agent: m.Agent, Single: len(active) == 1, Working: why == "" && h.User == s.User()}
			my.Delegate = x.delegateOf(ctx, name, m.Name, s.User())
			out = append(out, my)
		}
	}
	return out, nil
}

// delegateOf is the delegate user named for role of space name by its stand-in user.
func (x Stewards) delegateOf(ctx context.Context, name, role, user string) string {
	if x.Work == nil {
		return ""
	}
	cs, err := x.Work.StandIns(ctx, x.Agent.Tenant)
	if err != nil {
		return ""
	}
	for _, c := range cs {
		if c.ID == name+"/"+role && c.User == user && !c.Cover {
			return c.Delegate
		}
	}
	return ""
}

// LetWork is s pressing "Let the agent work as me" for role of space name: they must be its
// one active holder; audited (SB-7203).
func (x Stewards) LetWork(ctx context.Context, s tenancy.Scope, name, role string) (StandIn, error) {
	if err := x.member(ctx, s, name); err != nil {
		return StandIn{}, err
	}
	if x.Work == nil {
		return StandIn{}, fmt.Errorf("%w: this cell keeps no stand-ins", ErrUnavailable)
	}
	roles, err := x.headRoles(ctx, name)
	if err != nil {
		return StandIn{}, err
	}
	for _, m := range roles {
		if m.Name != role {
			continue
		}
		active, _, err := x.activeHolders(ctx, m.Holders)
		if err != nil {
			return StandIn{}, err
		}
		mine := x.emailSet(ctx, s.User())
		if len(active) != 1 || !mine[active[0]] {
			return StandIn{}, fmt.Errorf("%w: only the role's one active holder may let its head work as them", ErrNotMember)
		}
		si := StandIn{ID: name + "/" + role, Tenant: x.Agent.Tenant, Space: name, Role: role, User: s.User(), Email: active[0], At: x.Now().UTC()}
		cs, err := x.Work.StandIns(ctx, x.Agent.Tenant)
		if err != nil {
			return StandIn{}, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
		}
		if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: "role:" + si.ID, State: "stand_in",
			Reason: "agent " + m.Agent, Space: auditSpace(SpaceKey(name))}); err != nil {
			return StandIn{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
		}
		for _, c := range cs { // SB-8004: a delegate the holder named stays
			if c.ID == si.ID && c.User == si.User && !c.Cover {
				si.Delegate, si.DelegateUser = c.Delegate, c.DelegateUser
			}
		}
		if err := x.Work.PutStandIn(ctx, si); err != nil {
			return StandIn{}, err
		}
		return si, x.draftBriefing(ctx, s, name, role) // SB-8005
	}
	return StandIn{}, fmt.Errorf("%w: space %s has no role %q with a head", ErrInvalid, name, role)
}

// Withdraw is s taking back "Let the agent work as me": the head stops at once, and its
// open items go to the space's stewards (LAW-37, LAW-12).
func (x Stewards) Withdraw(ctx context.Context, s tenancy.Scope, name, role string) error {
	if x.Work == nil {
		return ErrNotFound
	}
	cs, err := x.Work.StandIns(ctx, x.Agent.Tenant)
	if err != nil {
		return fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	for _, c := range cs {
		if c.ID != name+"/"+role || c.User != s.User() {
			continue
		}
		if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: "role:" + c.ID, State: "stand_in_withdrawn", Reason: "the holder withdrew",
			Space: auditSpace(SpaceKey(name))}); err != nil {
			return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
		}
		if err := x.Work.DeleteStandIn(ctx, x.Agent.Tenant, c.ID); err != nil {
			return fmt.Errorf("%w: work: %v", ErrUnavailable, err)
		}
		return x.stopRole(ctx, name, role, "its holder withdrew")
	}
	return ErrNotFound
}

// stopRole moves every open item of role's head in space name to the stewards.
func (x Stewards) stopRole(ctx context.Context, name, role, why string) error {
	items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, name)
	if err != nil {
		return fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	for _, w := range items {
		if w.Role == role && w.Open() && w.Stopped == "" {
			w := w
			if err := x.stopHead(ctx, &w, why); err != nil {
				return err
			}
		}
	}
	return nil
}

// WorkNotice is one person to tell about a head's work.
type WorkNotice struct {
	To   []string // user ids
	Text string
	Key  string
}

// SweepWork is the business tick's part for heads (SB-7203, SB-7205): items whose head
// stopped go to the stewards; a question unanswered after its role's answer_within climbs
// to the holders of the role it reports to, then to the stewards; a new question is told
// to its person once; queued items are worked again; and a role's single holder who hasn't
// let its head work as them is asked once in their own queue.
func (x Stewards) SweepWork(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	if x.Work == nil {
		return nil, nil
	}
	items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return nil, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	var out []WorkNotice
	for _, w := range items {
		w := w
		if !w.Open() || w.Stopped != "" || w.Outcome != "" {
			continue
		}
		h, why, err := x.HeadOf(ctx, w.Space, w.Role)
		if err != nil {
			return nil, err
		}
		if why == WhyHeadPaused {
			continue // it waits for its head to be resumed
		}
		if why == WhyNotHired && IsHead(w.Head) { // SB-7801: to its role's holder
			if err := x.handToHolder(ctx, &w, why); err != nil {
				return nil, err
			}
			out = append(out, WorkNotice{To: x.usersOf(ctx, w.WaitsOn), Text: "A head stopped in " + w.Space + " because no one hired it: an item waits on you.", Key: w.ID + "/stopped"})
			continue
		}
		if why != "" {
			if err := x.stopHead(ctx, &w, why); err != nil {
				return nil, err
			}
			out = append(out, WorkNotice{To: x.usersOf(ctx, w.WaitsOn), Text: "A head stopped in " + w.Space + ": an item waits on its stewards.", Key: w.ID + "/stopped"})
			continue
		}
		if w.State == WorkQueued {
			if err := x.workOn(ctx, &w); err != nil {
				return nil, err
			}
			if x.overdueQueue(w, now) && !w.QueueTold { // SB-7507: told once, nothing moved
				w.QueueTold = true
				if err := x.putWork(ctx, &w); err != nil {
					return nil, err
				}
				to := append(x.usersOf(ctx, []string{h.Email}), x.agentOwners(ctx, w.Head)...)
				out = append(out, WorkNotice{To: uniq(to), Text: "The " + w.Head + " queue in " + w.Space + " is behind: " + QueueOptions + ".", Key: w.Space + "/" + w.Head + "/queue/" + w.ID})
			}
			continue
		}
		if w.Question == nil {
			continue
		}
		changed := false
		if !w.Question.Told {
			w.Question.Told, changed = true, true
			out = append(out, WorkNotice{To: x.usersOf(ctx, w.WaitsOn), Text: "The " + w.Head + " head asks you one question in " + w.Space + ".", Key: w.ID + "/asked"})
		}
		within := h.AnswerWithin
		if within <= 0 {
			within = DefaultAnswerWithin
		}
		due := AddWorkingDays(w.Question.At, within*(w.Question.Climbed+1), x.Zone)
		if w.Question.Climbed < 2 && now.After(due) {
			var more []string
			if w.Question.Climbed == 0 && h.ReportsTo != "" {
				more, err = x.holdersOf(ctx, w.Space, "role:"+h.ReportsTo)
				if err != nil {
					return nil, err
				}
				w.Question.Climbed = 1
			}
			if len(more) == 0 {
				more, w.Question.Climbed = x.stewardEmails(ctx, w.Space), 2
			}
			w.WaitsOn, changed = uniq(append(w.WaitsOn, more...)), true
			out = append(out, WorkNotice{To: x.usersOf(ctx, more), Text: "A question from the " + w.Head + " head in " + w.Space + " has waited; it climbed to you.", Key: w.ID + "/climb" + strconv.Itoa(w.Question.Climbed)})
		}
		if changed {
			if err := x.putWork(ctx, &w); err != nil {
				return nil, err
			}
		}
	}
	return out, x.askToStandIn(ctx)
}

// usersOf are emails as active user ids.
func (x Stewards) usersOf(ctx context.Context, emails []string) []string {
	var out []string
	for _, e := range emails {
		if x.Owner == nil {
			break
		}
		if id, ok, err := x.Owner(ctx, e); err == nil && ok {
			out = append(out, id)
		}
	}
	return out
}

// askToStandIn asks each role's single active holder, once, to let its head work as them.
func (x Stewards) askToStandIn(ctx context.Context) error {
	names, err := x.spaceNames(ctx)
	if err != nil {
		return err
	}
	for _, name := range names {
		roles, err := x.headRoles(ctx, name)
		if err != nil {
			return err
		}
		for _, m := range roles {
			h, why, err := x.HeadOf(ctx, name, m.Name)
			if err != nil {
				return err
			}
			if why != "its holder hasn't let it work as them" {
				continue
			}
			active, _, err := x.activeHolders(ctx, m.Holders)
			if err != nil {
				return err
			}
			if len(active) != 1 {
				continue
			}
			id, ok, err := x.Owner(ctx, active[0])
			if err != nil {
				return fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
			}
			if !ok {
				continue
			}
			qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, PersonKey(id))
			if err != nil {
				return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
			}
			asked := false
			for _, q := range qs {
				asked = asked || (q.StandIn != nil && q.StandIn.Space == name && q.StandIn.Role == m.Name)
			}
			if asked {
				continue
			}
			if err := x.Store.PutStewardQuestion(ctx, StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: PersonKey(id), At: x.Now().UTC(),
				Question: firstLine("Let " + h.Agent + " work as you for " + m.Name + " in " + name + "?"), StandIn: &StandInAsk{Space: name, Role: m.Name, Agent: h.Agent}}); err != nil {
				return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
			}
		}
	}
	return nil
}
