package ask

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/approvals"
	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ingest"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/core/toolbus"
)

// Agents that act (sb-agents(7), Agents that act; SB-7401 to SB-7405, LAW-39): a head acts
// with a write tool of the release's registry, as its person. Without a grant every act waits
// for its person's tap on that payload (LAW-15); with a grant its person signed for that head,
// that action and its limits, an act waits a hold its person can stop, then runs. Every act
// passes the code checks and the checker first, then runs, and is undone, only through the
// tool bus, approved by its own person (toolbus.Bus.RunOwn): audited before it runs (LAW-04),
// done only with a receipt (LAW-05), and undone for 7 days where its tool can. Moving
// money, deciding about a named person, legal commitments and confidential posts to a
// channel are never grantable.

// AgentTool is one write tool of the registry.
type AgentTool struct {
	Name      string `json:"name"`
	Connector string `json:"connector"`
	Undo      bool   `json:"undo"`
	MaxLevel  int    `json:"max_level"` // 1: always one tap; 2: may act within a grant
	Content   bool   `json:"content"`   // its payload's text is checked and must cite
	Channel   bool   `json:"channel"`   // it posts to a channel (LAW-32)
	// Customer is a tool whose result a customer sees: always one tap (SB-7604).
	Customer bool `json:"customer,omitempty"`
	// Declared is a tool of a company's own MCP server, and Schema its arguments' declared
	// JSON schema (SB-7607, LAW-42).
	Declared bool            `json:"declared,omitempty"`
	Schema   json.RawMessage `json:"schema,omitempty"`
	// Effects are what a declared tool says it does (SB-8807): money is never there (LAW-48).
	Effects []string `json:"effects,omitempty"`
}

// AgentTools are the write tools the release declares (SB-7405).
var AgentTools = map[string]AgentTool{
	"note-reply":    {Name: "note-reply", Connector: "notes", Undo: true, MaxLevel: 2, Content: true},
	"step-tick":     {Name: "step-tick", Connector: "procedures", Undo: true, MaxLevel: 2},
	"step-assign":   {Name: "step-assign", Connector: "procedures", Undo: true, MaxLevel: 2},
	"linear-issue":  {Name: "linear-issue", Connector: "tickets", Undo: true, MaxLevel: 2, Content: true},
	"jira-issue":    {Name: "jira-issue", Connector: "jira", Undo: true, MaxLevel: 2, Content: true},
	"chat-post":     {Name: "chat-post", Connector: "chat", Undo: true, MaxLevel: 2, Content: true, Channel: true},
	"calendar-hold": {Name: "calendar-hold", Connector: "calendar", Undo: true, MaxLevel: 2},
	"mail-send":     {Name: "mail-send", Connector: "mail", MaxLevel: 1, Content: true},
	// Where the work is (SB-7603 to SB-7606): each a vendor adapter, a recorded fake until an
	// account proves it. A tool with no undo, a reply a customer sees and a draft pull request
	// always wait for one tap.
	"crm-note":         {Name: "crm-note", Connector: "crm", Undo: true, MaxLevel: 2, Content: true},
	"crm-task":         {Name: "crm-task", Connector: "crm", Undo: true, MaxLevel: 2},
	"crm-field":        {Name: "crm-field", Connector: "crm", Undo: true, MaxLevel: 1},
	"support-tag":      {Name: "support-tag", Connector: "support", Undo: true, MaxLevel: 2},
	"support-priority": {Name: "support-priority", Connector: "support", Undo: true, MaxLevel: 2},
	"support-assign":   {Name: "support-assign", Connector: "support", Undo: true, MaxLevel: 2},
	"support-note":     {Name: "support-note", Connector: "support", MaxLevel: 1, Content: true},
	"support-reply":    {Name: "support-reply", Connector: "support", MaxLevel: 1, Content: true, Customer: true},
	"doc-draft":        {Name: "doc-draft", Connector: "drafts", Undo: true, MaxLevel: 2, Content: true},
	"issue-comment":    {Name: "issue-comment", Connector: "code", Undo: true, MaxLevel: 2, Content: true},
	"issue-label":      {Name: "issue-label", Connector: "code", Undo: true, MaxLevel: 2},
	"draft-pr":         {Name: "draft-pr", Connector: "code", Undo: true, MaxLevel: 1, Content: true},
}

// Grant and act limits.
const (
	MaxGrantDays       = 90
	DefaultHoldMinutes = 15
	MaxHoldMinutes     = 1440
	MaxPerDay          = 500
	UndoDays           = 7
)

// The states of an act.
const (
	ActProposed  = "proposed" // waits for its person's tap
	ActHeld      = "held"     // within a grant, waiting its hold
	ActRan       = "ran"
	ActDidNotRun = "did_not_run"
	ActStopped   = "stopped"
	ActUndone    = "undone"
)

// WhyRuleBlocked is an act a rule blocked.
const WhyRuleBlocked = "a rule blocked it"

// Errors of the act path.
var (
	ErrNotInRegistry = errors.New("ask: EPERM the tool is not in the release's registry")
	ErrNeverGranted  = errors.New("ask: EINVAL that can never be granted")
)

// GrantLimits are a grant's limits.
type GrantLimits struct {
	PerDay       int      `json:"per_day"`
	AmountAtMost float64  `json:"amount_at_most,omitempty"`
	Audience     string   `json:"audience"` // internal or named-domains
	Domains      []string `json:"domains,omitempty"`
	// Customer makes it a customer grant for support-reply (SB-8705, LAW-47); its audience
	// is customers.
	Customer *CustomerLimits `json:"customer,omitempty"`
}

// Grant is a signed grant: one head, one action, its limits, at most 90 days.
type Grant struct {
	ID          string      `json:"id"`
	Tenant      string      `json:"tenant"`
	Space       string      `json:"space"`
	Role        string      `json:"role"`
	Head        string      `json:"head"`
	Action      string      `json:"action"`
	Spaces      []string    `json:"spaces"`
	Limits      GrantLimits `json:"limits"`
	HoldMinutes int         `json:"hold_minutes"`
	Expires     time.Time   `json:"expires"`
	Reason      string      `json:"reason"`
	SignedBy    string      `json:"signed_by"` // the signer's user id
	SHA256      string      `json:"sha256"`    // of the grant's canonical terms, audited when signed
	At          time.Time   `json:"at"`
	Withdrawn   *time.Time  `json:"withdrawn,omitempty"`
	// Decider is who must sign too, when a decision right of Kind covers the action
	// (role:NAME or an email; SB-7602), and CosignedBy the decider who did.
	Decider    string     `json:"decider,omitempty"`
	Kind       string     `json:"kind,omitempty"`
	CosignedBy string     `json:"cosigned_by,omitempty"`
	Cosigned   *time.Time `json:"cosigned,omitempty"`
}

// Active says whether g covers acts at now: signed by everyone it needs, not withdrawn and
// not expired.
func (g Grant) Active(now time.Time) bool {
	return g.Withdrawn == nil && now.Before(g.Expires) && (g.Decider == "" || g.CosignedBy != "")
}

// AgentAct is one act of a head: proposed, held, run, stopped or undone, and its receipt.
type AgentAct struct {
	ID     string `json:"id"`
	Tenant string `json:"tenant"`
	Space  string `json:"space"`
	Head   string `json:"head"`
	Role   string `json:"role"`
	User   string `json:"user"`  // the person it stands in for
	Email  string `json:"email"` // their email
	Tool   string `json:"tool"`
	Target string `json:"target"`
	// Place is the space its target lives in, placed by code (SB-7601).
	Place         string          `json:"place,omitempty"`
	Payload       json.RawMessage `json:"payload"`
	PayloadSHA256 string          `json:"payload_sha256"`
	Grant         string          `json:"grant,omitempty"`
	Level         int             `json:"level"`
	State         string          `json:"state"`
	Work          string          `json:"work,omitempty"`
	Step          int             `json:"step,omitempty"`
	Cites         []string        `json:"cites,omitempty"`
	Checks        []string        `json:"checks"`
	Checker       *CheckerVerdict `json:"checker,omitempty"`
	Why           string          `json:"why,omitempty"`
	HoldUntil     time.Time       `json:"hold_until,omitzero"`
	Receipt       string          `json:"receipt,omitempty"`
	UndoUntil     time.Time       `json:"undo_until,omitzero"`
	UndoReceipt   string          `json:"undo_receipt,omitempty"`
	At            time.Time       `json:"at"`
	RanAt         time.Time       `json:"ran_at,omitzero"`
	// ReliedOn is what it acted from, filled by code (LAW-43, SB-7903), and ReliedHidden how
	// many of those its reader can't open, counted as it is read.
	ReliedOn     []Relied `json:"relied_on"`
	ReliedHidden int      `json:"relied_hidden,omitempty"`
	// Bound are the decisions naming a subject it touches (SB-8006), and Delegate who
	// tapped it for its person while they were away (SB-8004).
	Bound    []string `json:"bound,omitempty"`
	Delegate string   `json:"delegate,omitempty"`
}

// ActPayload is the fields an act's payload may set that the checks read.
type ActPayload struct {
	Text       string            `json:"text,omitempty"`
	Recipients []string          `json:"recipients,omitempty"`
	Amount     float64           `json:"amount,omitempty"`
	Fields     map[string]string `json:"fields,omitempty"`
	// Arguments are a declared tool's arguments, checked against its schema (SB-7607).
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

// neverMoney and peopleDecision are payloads that can never be granted (LAW-39).
var (
	neverActions   = map[string]bool{"payment": true, "refund": true, "transfer": true, "contract-sign": true, "legal-commit": true}
	peopleDecision = regexp.MustCompile(`(?i)\b(hire|hiring|salary|pay rise|compensation|performance (review|rating)|leave request|termination|dismiss(al)?)\b`)
)

// Grantable says whether an action may be granted at all, and an act's payload be done within
// a grant (LAW-39): never money, a legal commitment, a decision about a named person, a
// one-tap-only tool, or a confidential post to a channel.
func Grantable(action string, p ActPayload, label string) (bool, string) {
	return grantableFor(action, p, label, false)
}

// grantableFor is Grantable; customer is a customer grant, the only way a customer-facing
// tool is granted at all (SB-8705, LAW-47).
func grantableFor(action string, p ActPayload, label string, customer bool) (bool, string) {
	t, ok := ToolOf(action)
	if MovesMoney(action, t.Effects) { // LAW-48
		return false, "an agent never moves money"
	}
	if ok && t.Customer && customer && !neverActions[action] {
		if peopleDecision.MatchString(p.Text) && emailInRe.MatchString(p.Text) {
			return false, "a decision about a named person is never granted"
		}
		return true, ""
	}
	switch {
	case neverActions[action]:
		return false, "moving money and legal commitments are never granted"
	case !ok:
		return false, "the tool is not in the release's registry"
	case t.MaxLevel < 2 || !t.Undo || t.Customer: // only a reversible, internal act runs without a tap
		return false, action + " always waits for one tap"
	case peopleDecision.MatchString(p.Text) && emailInRe.MatchString(p.Text):
		return false, "a decision about a named person is never granted"
	case t.Channel && ingest.PersonOnly(label):
		return false, "confidential content never goes to a channel (LAW-32)"
	}
	return true, ""
}

// Covers says whether g covers an act of action in space with payload, done today usedToday
// times already, at now (LAW-39).
func (g Grant) Covers(action, space string, p ActPayload, label string, usedToday int, now time.Time) (bool, string) {
	customer := g.Limits.Customer != nil
	if ok, why := grantableFor(action, p, label, customer); !ok {
		return false, why
	}
	if t, _ := ToolOf(action); t.Customer != customer {
		return false, "only a customer grant covers a reply to a customer"
	}
	switch {
	case g.Decider != "" && g.CosignedBy == "":
		return false, "the grant waits for its decider's signature"
	case !g.Active(now):
		return false, "the grant has expired or was withdrawn"
	case g.Action != action:
		return false, "the grant is for " + g.Action
	case !contains(g.Spaces, space):
		return false, "the grant doesn't cover " + space
	case usedToday >= g.Limits.PerDay:
		return false, fmt.Sprintf("the grant's %d a day are used", g.Limits.PerDay)
	case g.Limits.AmountAtMost > 0 && p.Amount > g.Limits.AmountAtMost, g.Limits.AmountAtMost == 0 && p.Amount > 0:
		return false, "the amount is over the grant's"
	}
	if customer { // SB-8705: the ticket's own customer, its topic and the grant's hours
		switch {
		case !customerTopic(g, p):
			return false, "the grant doesn't cover that topic"
		case !g.Limits.Customer.inHours(now.Hour()):
			return false, "outside the grant's hours"
		}
		return true, ""
	}
	for _, r := range p.Recipients {
		at := strings.LastIndex(r, "@")
		if at < 0 {
			return false, "a recipient isn't an email"
		}
		if !contains(g.Limits.Domains, strings.ToLower(r[at+1:])) { // internal: the company's own domains, as signed
			return false, "a recipient is outside the grant's audience"
		}
	}
	return true, ""
}

// GrantRequest is what a holder signs.
type GrantRequest struct {
	Space       string      `json:"space"`
	Role        string      `json:"role"`
	Action      string      `json:"action"`
	Spaces      []string    `json:"spaces"`
	Limits      GrantLimits `json:"limits"`
	HoldMinutes *int        `json:"hold_minutes"`
	Days        int         `json:"days"`
	Reason      string      `json:"reason"`
}

// SignGrant is a role's holder signing a grant for its head (SB-7401): one action of the
// registry, its limits, at most 90 days; audited with its terms' hash.
func (x Stewards) SignGrant(ctx context.Context, s tenancy.Scope, req GrantRequest) (Grant, error) {
	if x.Work == nil {
		return Grant{}, fmt.Errorf("%w: this cell keeps no grants", ErrUnavailable)
	}
	h, why, err := x.HeadOf(ctx, req.Space, req.Role)
	if err != nil {
		return Grant{}, err
	}
	if why != "" || h.User != s.User() {
		return Grant{}, fmt.Errorf("%w: only the role's holder whose head works as them signs its grants", ErrNotMember)
	}
	if h.Covering { // SB-7505: a covered seat acts one tap at a time
		return Grant{}, fmt.Errorf("%w: a covered seat's agent acts only after its manager's tap", ErrNeverGranted)
	}
	if ok, why := grantableFor(req.Action, ActPayload{}, "", req.Limits.Customer != nil); !ok {
		return Grant{}, fmt.Errorf("%w: %s", ErrNeverGranted, why)
	}
	if c := req.Limits.Customer; c != nil { // SB-8705
		switch {
		case req.Action != ToolCustomerReply:
			return Grant{}, fmt.Errorf("%w: a customer grant is for %s only", ErrInvalid, ToolCustomerReply)
		case req.Limits.Audience != "customers":
			return Grant{}, fmt.Errorf("%w: a customer grant's audience is customers", ErrInvalid)
		case c.FromHour < 0 || c.FromHour > 23 || c.ToHour < 0 || c.ToHour > 23 || c.ProbationDays < 0 || c.ProbationDays > 90 || c.SampleEvery < 0 || c.SampleEvery > 100:
			return Grant{}, fmt.Errorf("%w: hours are 0 to 23, probation_days 0 to 90, sample_every 0 to 100", ErrInvalid)
		case c.ProbationDays > 0 && c.ProbationDays < DefaultProbationDays:
			return Grant{}, fmt.Errorf("%w: probation is at least %d days", ErrInvalid, DefaultProbationDays)
		}
		req.Limits.Domains = nil
	}
	switch {
	case req.Days < 1 || req.Days > MaxGrantDays:
		return Grant{}, fmt.Errorf("%w: a grant lasts 1 to %d days", ErrInvalid, MaxGrantDays)
	case req.Limits.PerDay < 1 || req.Limits.PerDay > MaxPerDay:
		return Grant{}, fmt.Errorf("%w: per_day is 1 to %d", ErrInvalid, MaxPerDay)
	case req.Limits.Audience != "internal" && req.Limits.Audience != "named-domains" && (req.Limits.Customer == nil || req.Limits.Audience != "customers"):
		return Grant{}, fmt.Errorf("%w: audience is internal or named-domains", ErrInvalid)
	case strings.TrimSpace(req.Reason) == "":
		return Grant{}, fmt.Errorf("%w: a grant says why", ErrInvalid)
	}
	hold := DefaultHoldMinutes
	if req.HoldMinutes != nil {
		hold = *req.HoldMinutes
	}
	if hold < 0 || hold > MaxHoldMinutes {
		return Grant{}, fmt.Errorf("%w: hold_minutes is 0 to %d", ErrInvalid, MaxHoldMinutes)
	}
	spaces := req.Spaces
	if len(spaces) == 0 {
		spaces = []string{req.Space}
	}
	for _, sp := range spaces {
		if x.member(ctx, s, sp) != nil {
			return Grant{}, fmt.Errorf("%w: you aren't a member of %s", ErrNotMember, sp)
		}
	}
	now := x.Now().UTC()
	g := Grant{ID: x.NewID("gr_"), Tenant: x.Agent.Tenant, Space: req.Space, Role: h.Role, Head: h.Agent, Action: req.Action, Spaces: spaces,
		Limits: req.Limits, HoldMinutes: hold, Expires: now.AddDate(0, 0, req.Days), Reason: firstLine(req.Reason), SignedBy: s.User(), At: now}
	if err := x.needsDecider(ctx, s, &g); err != nil { // SB-7602
		return Grant{}, err
	}
	terms, _ := json.Marshal(struct {
		Head, Action string
		Spaces       []string
		Limits       GrantLimits
		Hold         int
		Expires      time.Time
	}{g.Head, g.Action, g.Spaces, g.Limits, g.HoldMinutes, g.Expires})
	g.SHA256 = hashOf(string(terms))
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "approval", Subject: g.ID, State: "grant_signed", PayloadSHA256: g.SHA256,
		Reason: "grant " + g.Action + " to " + g.Head, Space: auditSpace(SpaceKey(req.Space))}); err != nil {
		return Grant{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return g, x.Work.PutGrant(ctx, g)
}

// WithdrawGrant is its signer withdrawing a grant: its next act doesn't run.
func (x Stewards) WithdrawGrant(ctx context.Context, s tenancy.Scope, id string) (Grant, error) {
	g, found, err := x.Work.GetGrant(ctx, x.Agent.Tenant, id)
	if err != nil {
		return Grant{}, fmt.Errorf("%w: grants: %v", ErrUnavailable, err)
	}
	if !found || g.SignedBy != s.User() {
		return Grant{}, ErrNotFound
	}
	if g.Withdrawn == nil {
		now := x.Now().UTC()
		g.Withdrawn = &now
		if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "approval", Subject: g.ID, State: "grant_withdrawn", PayloadSHA256: g.SHA256,
			Reason: "grant withdrawn", Space: auditSpace(SpaceKey(g.Space))}); err != nil {
			return Grant{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
		}
		if err := x.Work.PutGrant(ctx, g); err != nil {
			return Grant{}, fmt.Errorf("%w: grants: %v", ErrUnavailable, err)
		}
	}
	return g, nil
}

// GrantsOf are space name's grants, for a member.
func (x Stewards) GrantsOf(ctx context.Context, s tenancy.Scope, name string) ([]Grant, error) {
	if err := x.member(ctx, s, name); err != nil {
		return nil, err
	}
	gs, err := x.Work.Grants(ctx, x.Agent.Tenant)
	if err != nil {
		return nil, fmt.Errorf("%w: grants: %v", ErrUnavailable, err)
	}
	out := []Grant{}
	for _, g := range gs {
		if g.Space == name {
			out = append(out, g)
		}
	}
	return out, nil
}

// ProposeAct is a head proposing an act of tool on target for work item w: the code checks
// and the checker first; then within an active grant at level 2 it is held, and otherwise it
// waits for its person's tap on this payload. A failed code check refuses it.
func (x Stewards) ProposeAct(ctx context.Context, w WorkItem, tool, target string, payload json.RawMessage, cites []string, criteria string) (AgentAct, error) {
	t, ok := ToolOf(tool)
	if !ok {
		return AgentAct{}, ErrNotInRegistry
	}
	if MovesMoney(tool, t.Effects) { // LAW-48: never proposed, whatever the registry says
		return AgentAct{}, ErrMoney
	}
	h, why, err := x.HeadOf(ctx, w.Space, w.Role)
	if err != nil {
		return AgentAct{}, err
	}
	if why != "" {
		return AgentAct{}, fmt.Errorf("%w: the head can't act: %s", ErrInvalid, why)
	}
	if x.Agent.AgentKilled != nil && x.Agent.AgentKilled(h.Agent) {
		return AgentAct{}, ErrKilled
	}
	if t.Customer && x.customersKilled() { // SB-8706
		return AgentAct{}, ErrKilled
	}
	var p ActPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return AgentAct{}, fmt.Errorf("%w: the payload is JSON", ErrInvalid)
	}
	canon, err := approvals.Canonical(payload)
	if err != nil {
		return AgentAct{}, fmt.Errorf("%w: the payload is JSON", ErrInvalid)
	}
	sum, err := approvals.Hash("agent:"+tool, target, canon)
	if err != nil {
		return AgentAct{}, err
	}
	now := x.Now().UTC()
	a := AgentAct{ID: x.NewID("aa_"), Tenant: x.Agent.Tenant, Space: w.Space, Head: h.Agent, Role: h.Role, User: h.User, Email: h.Email, Tool: tool, Target: target,
		Payload: canon, PayloadSHA256: sum, Work: w.ID, Step: 0, Cites: cites, Checks: []string{}, At: now, State: ActProposed}
	if a.Place, err = x.placeAct(ctx, tool, target, w.Space); err != nil { // SB-7601
		return AgentAct{}, err
	}
	label := x.Agent.citesLabel(ctx, cites)
	// SB-7404: the code checks first. A failed one refuses the act; a rule's block drops the
	// head's level for this action to 0 at once (SB-7402).
	if err := x.codeChecks(ctx, &a, t, p, label); err != nil {
		if errors.Is(err, ErrRuleBlocked) {
			a.State, a.Why = ActDidNotRun, WhyRuleBlocked
			if perr := x.putAct(ctx, &a, "act_blocked"); perr != nil {
				return a, perr
			}
			if derr := x.dropLevel(ctx, a.Space, a.Head, tool, "a rule blocked an act"); derr != nil {
				return a, derr
			}
		}
		return a, err
	}
	if a.ReliedOn, err = x.reliedOn(ctx, w, cites); err != nil { // SB-7903, SB-7904
		return AgentAct{}, err
	}
	bound, boundWhy, err := x.bindingDecisions(ctx, w.Space, a, p) // SB-8006
	if err != nil {
		return AgentAct{}, err
	}
	a.Bound = bound
	a.Checker = x.check(ctx, p, criteria)
	// SB-7401, SB-7402: within a grant and at level 2, held; otherwise one tap.
	level, err := x.LevelOf(ctx, a.Space, a.Head, tool)
	if err != nil {
		return AgentAct{}, err
	}
	if h.Covering && level > 1 { // SB-7505: a covered seat waits for its manager's tap
		level = 1
	}
	awayAlone := false
	if level > 1 && x.away(ctx, h.Email) { // SB-8004: away with no delegate, nothing within a grant
		if d, err := x.delegateFor(ctx, a); err != nil {
			return AgentAct{}, err
		} else if d == "" {
			level, awayAlone = 1, true
		}
	}
	a.Level = level
	if err := x.underGrant(ctx, &a, t, p, label, awayAlone, now); err != nil {
		return AgentAct{}, err
	}
	if len(a.Bound) > 0 { // SB-8006: a decision covers what it touches, so a person taps it
		a.Grant, a.State, a.HoldUntil, a.Why = "", ActProposed, time.Time{}, boundWhy
	}
	if err := x.putAct(ctx, &a, "act_"+a.State); err != nil {
		return AgentAct{}, err
	}
	if a.State == ActHeld && a.HoldUntil.Equal(now) { // a hold of 0 minutes runs now
		return x.runAct(ctx, a, byGrant(a), nil, now)
	}
	return a, nil
}

// underGrant holds act a within the grant that covers it, or says why it waits for one tap
// (LAW-39, LAW-43); a reply a customer reads goes only as CustomerReplyGoes says (SB-8705,
// LAW-47), and never at all when a cite isn't cleared for customers.
func (x Stewards) underGrant(ctx context.Context, a *AgentAct, t AgentTool, p ActPayload, label string, awayAlone bool, now time.Time) error {
	g, why, err := x.grantFor(ctx, *a, p, label)
	if err != nil {
		return err
	}
	switch {
	case t.Customer:
		f, err := x.customerFacts(ctx, *a, p, g)
		if err != nil {
			return err
		}
		if !f.Cited || !f.AllCleared {
			return fmt.Errorf("%w: a reply to a customer cites only knowledge cleared for customers (LAW-45)", ErrInvalid)
		}
		goes, cwhy := CustomerReplyGoes(f)
		switch {
		case goes:
			a.Grant, a.State, a.HoldUntil = g.ID, ActHeld, now.Add(time.Duration(g.HoldMinutes)*time.Minute)
		case g == nil:
			a.Why = why
		default:
			a.Why = cwhy
		}
	case UnderGrant(a.Level, g != nil, a.Checker.Pass, a.ReliedOn):
		a.Grant, a.State, a.HoldUntil = g.ID, ActHeld, now.Add(time.Duration(g.HoldMinutes)*time.Minute)
	default:
		a.Why = why
		if !a.Checker.Pass {
			a.Why = "the checker said: " + a.Checker.Reason
		}
		if ok, rwhy := ReliedOK(a.ReliedOn); !ok && g != nil && a.Checker.Pass {
			a.Why = rwhy
		}
		if awayAlone && g != nil {
			a.Why = "its person is away and named no delegate"
		}
	}
	return nil
}

// codeChecks are SB-7404's code checks: the rules, every claim cited, the label and the
// recipients. Each passed is named on the act; the first that fails refuses it (LAW-40).
func (x Stewards) codeChecks(ctx context.Context, a *AgentAct, t AgentTool, p ActPayload, label string) error {
	if t.Content && len(a.Cites) == 0 {
		return fmt.Errorf("%w: an act's text cites nothing (LAW-14)", ErrInvalid)
	}
	if t.Content {
		a.Checks = append(a.Checks, "cited")
	}
	if t.Channel && ingest.PersonOnly(label) {
		return fmt.Errorf("%w: confidential content never goes to a channel (LAW-32)", ErrInvalid)
	}
	a.Checks = append(a.Checks, "label")
	if err := x.toolChecks(a, p); err != nil { // SB-7603 to SB-7606
		return err
	}
	fields := p.Fields
	if fields == nil {
		fields = map[string]string{}
	}
	if _, err := x.Guard(ctx, a.Space, Output{Agent: a.Head, Head: true, Text: p.Text, Recipients: p.Recipients, Label: label, Fields: fields}); err != nil {
		return err
	}
	a.Checks = append(a.Checks, "rules", "recipients")
	return nil
}

// grantFor is the active grant that covers a, or why none does.
func (x Stewards) grantFor(ctx context.Context, a AgentAct, p ActPayload, label string) (*Grant, string, error) {
	gs, err := x.Work.Grants(ctx, x.Agent.Tenant)
	if err != nil {
		return nil, "", fmt.Errorf("%w: grants: %v", ErrUnavailable, err)
	}
	acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return nil, "", fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	now := x.Now().UTC()
	day := now.Truncate(24 * time.Hour)
	why := "no grant covers it"
	for _, g := range gs {
		if g.Head != a.Head || g.Role != a.Role || g.SignedBy != a.User {
			continue
		}
		used := 0
		for _, o := range acts {
			if o.Grant == g.ID && !o.At.Before(day) && o.State != ActStopped {
				used++
			}
		}
		ok, w := g.Covers(a.Tool, a.Space, p, label, used, now)
		if ok {
			g := g
			return &g, "", nil
		}
		why = w
	}
	return nil, why, nil
}

// putAct keeps an act and audits its state, ids and hashes only.
func (x Stewards) putAct(ctx context.Context, a *AgentAct, state string) error {
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: "agent:" + a.Head, Kind: "access", Subject: a.ID, State: state, PayloadSHA256: a.PayloadSHA256,
		Reason: "tool " + a.Tool, Space: auditSpace(SpaceKey(a.Space))}); err != nil {
		return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return x.Work.PutAct(ctx, *a)
}

// myAct is act id when it is one its person may tap, stop or undo: s is that person.
func (x Stewards) myAct(ctx context.Context, s tenancy.Scope, id string) (AgentAct, error) {
	if x.Work == nil {
		return AgentAct{}, ErrNotFound
	}
	a, found, err := x.Work.GetAct(ctx, x.Agent.Tenant, id)
	if err != nil {
		return AgentAct{}, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	if !found {
		return AgentAct{}, ErrNotFound
	}
	if a.User != s.User() {
		if d, err := x.delegateFor(ctx, a); err != nil {
			return AgentAct{}, err
		} else if d == "" || d != s.User() || a.State != ActProposed { // SB-8004: only a tap, only while away
			return AgentAct{}, ErrNotFound
		}
		a.Delegate = s.User()
	}
	return a, nil
}

// TapAct is its person's one tap on a proposed act: an approval of exactly this payload
// (LAW-15); it runs now.
func (x Stewards) TapAct(ctx context.Context, s tenancy.Scope, id, hash string) (AgentAct, error) {
	a, err := x.myAct(ctx, s, id)
	if err != nil {
		return AgentAct{}, err
	}
	if a.State != ActProposed {
		return AgentAct{}, fmt.Errorf("%w: it isn't waiting for a tap", ErrInvalid)
	}
	if hash != a.PayloadSHA256 {
		return AgentAct{}, fmt.Errorf("%w: the approval is for another payload (LAW-15)", ErrInvalid)
	}
	if a.Delegate != "" { // SB-8004: run as its person, tapped by their delegate
		if err := x.Work.PutAct(ctx, a); err != nil {
			return AgentAct{}, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
		}
		return x.runAct(ctx, a, toolbus.OwnApproval{Kind: toolbus.ByTap, By: s.User(), Hash: hash}, nil, time.Time{})
	}
	return x.runAct(ctx, a, toolbus.OwnApproval{Kind: toolbus.ByTap, By: s.User(), Hash: hash}, &s, time.Time{})
}

// StopAct is its person stopping an act in its hold (SB-7403): it never runs.
func (x Stewards) StopAct(ctx context.Context, s tenancy.Scope, id string) (AgentAct, error) {
	a, err := x.myAct(ctx, s, id)
	if err != nil {
		return AgentAct{}, err
	}
	if a.State != ActHeld && a.State != ActProposed {
		return AgentAct{}, fmt.Errorf("%w: it has run or ended", ErrInvalid)
	}
	a.State = ActStopped
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "tool_call", Subject: a.ID, State: string(approvals.DidNotRun), PayloadSHA256: a.PayloadSHA256,
		Reason: "stopped by its person", Space: auditSpace(SpaceKey(a.Space))}); err != nil {
		return AgentAct{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if err := x.Work.PutAct(ctx, a); err != nil {
		return AgentAct{}, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	return a, x.correction(ctx, a, CorrectionStop) // SB-7406
}

// ActBus is the tool bus as agents' acts use it (sb-agents(7), The tool bus; SB-7401,
// SB-7403, SB-7405): the only way an act or an undo reaches its tool.
type ActBus interface {
	RunOwn(ctx context.Context, s tenancy.Scope, a toolbus.OwnAct) (toolbus.OwnResult, error)
	UndoOwn(ctx context.Context, s tenancy.Scope, a toolbus.OwnAct, receipt string) (string, error)
}

// ownAct is act a as the tool bus runs it, approved by ap. Its Stop is read from the act's
// record just before the tool acts.
func (x Stewards) ownAct(a AgentAct, ap toolbus.OwnApproval) toolbus.OwnAct {
	return toolbus.OwnAct{ID: a.ID, Agent: a.Head, Tool: a.Tool, Space: a.Space, AuditSpace: auditSpace(SpaceKey(a.Space)), Target: a.Target, Place: a.Place,
		Payload: a.Payload, PayloadSHA256: a.PayloadSHA256, User: a.User, Email: a.Email, Approval: ap, HoldUntil: a.HoldUntil, Delegate: a.Delegate,
		Stopped: func(ctx context.Context) (bool, error) {
			cur, found, err := x.Work.GetAct(ctx, x.Agent.Tenant, a.ID)
			if err != nil {
				return false, err
			}
			return !found || cur.State == ActStopped, nil
		}}
}

// byGrant is a held act's approval: the grant it was held under.
func byGrant(a AgentAct) toolbus.OwnApproval {
	return toolbus.OwnApproval{Kind: toolbus.ByGrant, Grant: a.Grant}
}

// runAct brings act a to the tool bus, approved by ap, as its person: s, or for a held act
// the one active person with its email now. The head must still work as them (LAW-37); the
// bus does the rest in its order (kill check, authorise, audit row ahead, approval check,
// kill re-check, the hold's Stop, act, receipt), and the act is Ran only with a receipt. at
// is the business tick's time for a held act, zero for a tap.
func (x Stewards) runAct(ctx context.Context, a AgentAct, ap toolbus.OwnApproval, s *tenancy.Scope, at time.Time) (AgentAct, error) {
	// fail ends an act the bus never saw: audited here, as the bus audits what it ends.
	fail := func(reason string) (AgentAct, error) {
		a.State, a.Why = ActDidNotRun, clip(reason)
		_, _ = x.Audit.Write(ctx, audit.Event{Actor: "sys_executor", Kind: "tool_call", Subject: a.ID, State: string(approvals.DidNotRun), PayloadSHA256: a.PayloadSHA256,
			Reason: clip(reason), Space: auditSpace(SpaceKey(a.Space))})
		return a, x.Work.PutAct(ctx, a)
	}
	h, why, err := x.HeadOf(ctx, a.Space, a.Role)
	if err != nil {
		return AgentAct{}, err
	}
	if why != "" || h.User != a.User {
		return fail("the head no longer works as its person")
	}
	if s == nil {
		if x.ScopeOf == nil {
			return fail("this cell can't act as a person")
		}
		ps, ok, err := x.ScopeOf(ctx, a.Email)
		if err != nil {
			return AgentAct{}, fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
		}
		if !ok || ps.User() != a.User {
			return fail("the head no longer works as its person")
		}
		s = &ps
	}
	if x.Acts == nil {
		return fail("ENOTSUP: this cell's tool bus runs no acts")
	}
	own := x.ownAct(a, ap)
	own.At = at
	res, err := x.Acts.RunOwn(ctx, *s, own)
	switch {
	case errors.Is(err, toolbus.ErrHeld):
		return a, nil // its hold hasn't ended: it stays held
	case errors.Is(err, toolbus.ErrKilled):
		return fail("a kill switch is on: " + err.Error())
	case errors.Is(err, toolbus.ErrPerm):
		return fail(err.Error())
	case err != nil:
		return AgentAct{}, fmt.Errorf("%w: %v", ErrUnavailable, err) // nothing ran; it stays as it was
	}
	if res.State != approvals.Ran {
		if cur, found, gerr := x.Work.GetAct(ctx, x.Agent.Tenant, a.ID); gerr == nil && found && cur.State == ActStopped {
			return cur, nil // its person stopped it: it stays stopped
		}
		a.State, a.Why = ActDidNotRun, clip(res.Reason)
		return a, x.Work.PutAct(ctx, a)
	}
	now := x.Now().UTC()
	a.State, a.Receipt, a.RanAt = ActRan, res.Receipt, now
	if ap.Kind == toolbus.ByTap {
		a.Why = ap.ID()
	}
	if t, _ := ToolOf(a.Tool); t.Undo {
		a.UndoUntil = now.AddDate(0, 0, UndoDays)
	}
	if err := x.Work.PutAct(ctx, a); err != nil {
		return a, err
	}
	return a, x.sampleReply(ctx, a) // SB-8705
}

// GrantHolds is the tool bus's grant check (toolbus.Grants; LAW-39), as act o is about to run:
// o is the act held under grant id, the grant is signed by o's person for its head, and it
// still covers o, its space, payload and label within its limits today.
func (x Stewards) GrantHolds(ctx context.Context, id string, o toolbus.OwnAct) error {
	if x.Work == nil {
		return fmt.Errorf("%w: this cell keeps no grants", ErrUnavailable)
	}
	a, found, err := x.Work.GetAct(ctx, x.Agent.Tenant, o.ID)
	if err != nil {
		return fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	if !found || a.Grant != id || a.Tool != o.Tool || a.Target != o.Target || a.Space != o.Space || a.User != o.User || a.PayloadSHA256 != o.PayloadSHA256 {
		return errors.New("it isn't the act held under that grant")
	}
	g, found, err := x.Work.GetGrant(ctx, x.Agent.Tenant, id)
	if err != nil {
		return fmt.Errorf("%w: grants: %v", ErrUnavailable, err)
	}
	if !found || g.SignedBy != a.User || g.Head != a.Head || g.Role != a.Role {
		return errors.New("no grant of its person's for this head")
	}
	var p ActPayload
	if err := json.Unmarshal(o.Payload, &p); err != nil {
		return errors.New("the payload isn't JSON")
	}
	acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	now := x.Now().UTC()
	day := now.Truncate(24 * time.Hour)
	used := 0
	for _, other := range acts {
		if other.ID != a.ID && other.Grant == id && !other.At.Before(day) && other.State != ActStopped {
			used++
		}
	}
	if ok, why := g.Covers(o.Tool, o.Space, p, x.Agent.citesLabel(ctx, a.Cites), used, now); !ok {
		return errors.New(why)
	}
	return nil
}

func clip(s string) string {
	if len(s) > 200 {
		return s[:200]
	}
	return s
}

// UndoAct is its person undoing a run act within 7 days where its tool can (SB-7403); the
// head's autonomy for that action drops to 0 at once (SB-7402) and an eval case is proposed
// (SB-7406).
func (x Stewards) UndoAct(ctx context.Context, s tenancy.Scope, id string) (AgentAct, error) {
	a, err := x.myAct(ctx, s, id)
	if err != nil {
		return AgentAct{}, err
	}
	now := x.Now().UTC()
	if a.State != ActRan || a.UndoUntil.IsZero() || now.After(a.UndoUntil) {
		return AgentAct{}, fmt.Errorf("%w: only an act that ran in the last %d days, with a tool that can undo, is undone", ErrInvalid, UndoDays)
	}
	if x.Acts == nil {
		return AgentAct{}, fmt.Errorf("%w: this cell's tool bus runs no acts", ErrUnavailable)
	}
	rc, err := x.Acts.UndoOwn(ctx, s, x.ownAct(a, toolbus.OwnApproval{}), a.Receipt) // the bus audits it ahead and after
	switch {
	case errors.Is(err, toolbus.ErrKilled):
		return AgentAct{}, fmt.Errorf("%w: %v", ErrKilled, err)
	case err != nil:
		return AgentAct{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	a.State, a.UndoReceipt = ActUndone, rc
	if err := x.Work.PutAct(ctx, a); err != nil {
		return AgentAct{}, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	if err := x.dropLevel(ctx, a.Space, a.Head, a.Tool, "an act was undone"); err != nil {
		return AgentAct{}, err
	}
	return a, x.correction(ctx, a, CorrectionUndo)
}

// SweepActs runs the held acts whose hold has passed (SB-7403).
func (x Stewards) SweepActs(ctx context.Context, now time.Time) error {
	if x.Work == nil {
		return nil
	}
	acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	for _, a := range acts {
		if a.State == ActHeld && !now.Before(a.HoldUntil) {
			if _, err := x.runAct(ctx, a, byGrant(a), nil, now); err != nil {
				return err
			}
		}
	}
	return nil
}

// MyActs are the acts of the heads that stand in for s, newest first.
func (x Stewards) MyActs(ctx context.Context, s tenancy.Scope) ([]AgentAct, error) {
	out := []AgentAct{}
	if x.Work == nil {
		return out, nil
	}
	acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return nil, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	for _, a := range acts {
		if a.User == s.User() {
			if a.ReliedOn, a.ReliedHidden, err = x.readerRelied(ctx, s, a.ReliedOn); err != nil { // LAW-26
				return nil, err
			}
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out, nil
}

// ProposeFor is the person an item waits on asking its head to propose an act for it, with
// the item's result as the text and cites: the act path's entry from the web app.
func (x Stewards) ProposeFor(ctx context.Context, s tenancy.Scope, id, tool, target string, extra ActPayload) (AgentAct, error) {
	w, err := x.myItem(ctx, s, id)
	if err != nil {
		return AgentAct{}, err
	}
	if w.Result == nil {
		return AgentAct{}, fmt.Errorf("%w: the item has no result to act on", ErrInvalid)
	}
	p := extra
	if p.Text == "" {
		p.Text = w.Result.Text
	}
	b, _ := json.Marshal(p)
	criteria := ""
	if w.Run != "" && x.Actions != nil {
		steps, err := (Legwork{Stewards: x, Actions: x.Actions, Agent: x.Agent}).runSteps(ctx, w.Space, w.Run)
		if err != nil {
			return AgentAct{}, err
		}
		for _, st := range steps {
			if st.Check != "" {
				criteria = st.Check
			}
		}
	}
	return x.ProposeAct(ctx, w, tool, target, b, w.Result.Cites, criteria)
}

// needsDecider names the decider a grant needs too, when a decision right of its space covers
// its action (SB-7602); a holder who is that decider signs for both.
func (x Stewards) needsDecider(ctx context.Context, s tenancy.Scope, g *Grant) error {
	rows, _, err := x.rightsOf(ctx, s, g.Space)
	if err != nil {
		return err
	}
	for _, r := range rows {
		if !contains(r.Actions, g.Action) || r.Decides == "" {
			continue
		}
		g.Decider, g.Kind = r.Decides, r.Kind
		if ok, err := x.isWho(ctx, s, g.Space, r.Decides); err != nil {
			return err
		} else if ok {
			at := g.At
			g.CosignedBy, g.Cosigned = s.User(), &at
		}
		return nil
	}
	return nil
}

// isWho says whether s is one of who's active people in space name.
func (x Stewards) isWho(ctx context.Context, s tenancy.Scope, name, who string) (bool, error) {
	hs, err := x.holdersOf(ctx, name, who)
	if err != nil {
		return false, err
	}
	mine := x.emailSet(ctx, s.User())
	for _, e := range hs {
		if mine[strings.ToLower(e)] {
			return true, nil
		}
	}
	return false, nil
}

// CosignGrant is a grant's decider signing it too (SB-7602): only then does it cover acts.
func (x Stewards) CosignGrant(ctx context.Context, s tenancy.Scope, id string) (Grant, error) {
	if x.Work == nil {
		return Grant{}, fmt.Errorf("%w: this cell keeps no grants", ErrUnavailable)
	}
	g, found, err := x.Work.GetGrant(ctx, x.Agent.Tenant, id)
	if err != nil {
		return Grant{}, fmt.Errorf("%w: grants: %v", ErrUnavailable, err)
	}
	if !found {
		return Grant{}, ErrNotFound
	}
	if g.Decider == "" || g.CosignedBy != "" || g.Withdrawn != nil {
		return g, fmt.Errorf("%w: the grant needs no other signature", ErrInvalid)
	}
	if ok, err := x.isWho(ctx, s, g.Space, g.Decider); err != nil {
		return Grant{}, err
	} else if !ok {
		return Grant{}, fmt.Errorf("%w: only who decides %s signs this grant too", ErrNotMember, g.Kind)
	}
	now := x.Now().UTC()
	g.CosignedBy, g.Cosigned = s.User(), &now
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "approval", Subject: "grant:" + g.ID, State: "grant_cosigned",
		Reason: "the decider of " + g.Kind + " signed", Space: auditSpace(SpaceKey(g.Space))}); err != nil {
		return Grant{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return g, x.Work.PutGrant(ctx, g)
}
