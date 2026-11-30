package ask

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// Decide and change (sb-departments(7), Decide and change; SB-7001 to SB-7005): a document
// with type: decision-rights says who decides each kind of decision, who must agree, who
// is consulted and who is told. A document with type: proposal names its decider, who is
// consulted and the day it is decided by; the brain asks them for input, sums it up by code
// for the decider and drafts the decision for the stewards to publish. A proposal may pass
// by consent where the chart allows it. A decision can say when it comes back, and who it
// informs. The brain never decides: a named person does, or nobody objected by the date.

// The record types of deciding.
const (
	RecordDecisionRights = "decision-rights"
	RecordProposal       = "proposal"
)

// The limits of deciding.
const (
	MaxRightsRows        = 40
	MaxProposalConsulted = 20
	MaxInput             = 2000
	MaxConsentRounds     = 3
	DefaultDecideDays    = 5
	MaxInformedNamed     = 20
	ProposalAsker        = "proposals"
	DecisionWord         = "decision"
	DecideAgree          = "agree"
	DecideDecline        = "decline"
	DecideRework         = "rework"
	ProposalInputRole    = "input"
	ProposalDecideRole   = "decide"
	ProposalAnswerRole   = "answer"
	ProposalRevisit      = "revisit"
	ProposalInformed     = "informed"
)

// RightsRow is one kind of decision on a decision-rights chart.
type RightsRow struct {
	Kind      string   `json:"kind"` // its name, lower case with dashes
	Name      string   `json:"name"`
	Decides   string   `json:"decides"` // role:NAME or an email
	Agree     []string `json:"agree,omitempty"`
	Consulted []string `json:"consulted,omitempty"`
	Informed  []string `json:"informed,omitempty"`
	Consent   bool     `json:"consent,omitempty"`
	// Actions are the agents' write tools this right covers: a grant for one needs the
	// decider's signature too (SB-7602).
	Actions []string `json:"actions,omitempty"`
}

var kindRe = regexp.MustCompile(`[^a-z0-9]+`)

// kindOf is a decision's kind as a slug: "Discounts over 20%" is discounts-over-20.
func kindOf(name string) string {
	return strings.Trim(kindRe.ReplaceAllString(strings.ToLower(name), "-"), "-")
}

// whoOf is a chart's or proposal's person: an email as it is, role:NAME, or a bare role
// name as role:NAME; "" for none.
func whoOf(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	switch {
	case v == "":
		return ""
	case strings.Contains(v, "@"):
		return v
	case RoleOf(v) != "":
		return "role:" + RoleOf(v)
	case roleNameRe.MatchString(v):
		return "role:" + v
	}
	return ""
}

func whosOf(v string) []string {
	var out []string
	for _, it := range listOf(v) {
		if w := whoOf(it); w != "" && !contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

// ParseDecisionRights reads a chart: each list item of its body is one kind of decision,
// "Name | decides: ROLE | agree: ROLES | consulted: ROLES | informed: ROLES | consent: yes |
// actions: TOOLS",
// at most MaxRightsRows; ok false for a document that isn't a chart.
func ParseDecisionRights(text string) ([]RightsRow, bool) {
	if !strings.EqualFold(frontMatter(text)["type"], RecordDecisionRights) {
		return nil, false
	}
	var out []RightsRow
	for _, it := range listItems(bodyOf(text)) {
		parts := strings.Split(it, "|")
		row := RightsRow{Name: cut(strings.TrimSpace(parts[0]), 120)}
		row.Kind = kindOf(row.Name)
		if row.Kind == "" {
			continue
		}
		for _, p := range parts[1:] {
			k, v, ok := strings.Cut(p, ":")
			if !ok {
				continue
			}
			switch strings.ToLower(strings.TrimSpace(k)) {
			case "decides":
				row.Decides = whoOf(v)
			case "agree":
				row.Agree = whosOf(v)
			case "consulted":
				row.Consulted = whosOf(v)
			case "informed":
				row.Informed = whosOf(v)
			case "consent":
				row.Consent = strings.EqualFold(strings.TrimSpace(v), "yes") || strings.EqualFold(strings.TrimSpace(v), "true")
			case "actions": // SB-7602
				for _, a := range listOf(v) {
					if a = strings.ToLower(strings.TrimSpace(a)); a != "" && !contains(row.Actions, a) {
						row.Actions = append(row.Actions, a)
					}
				}
			}
		}
		out = append(out, row)
		if len(out) == MaxRightsRows {
			break
		}
	}
	return out, true
}

// RightsView is one row of the chart as a member sees it.
type RightsView struct {
	RightsRow
	Space     string   `json:"space"` // where the row is set
	Cite      string   `json:"cite"`
	Inherited bool     `json:"inherited,omitempty"`
	Holders   []string `json:"holders"` // the decider's active people now
	Vacant    bool     `json:"vacant,omitempty"`
}

// DecisionDue is a decision a steward should look at: past its revisit date, or with no
// decider.
type DecisionDue struct {
	Cite   string `json:"cite"`
	Title  string `json:"title"`
	Reason string `json:"reason"`
}

// RightsResponse is GET /v1/spaces/NAME/decision-rights.
type RightsResponse struct {
	Space  string       `json:"space"`
	Rows   []RightsView `json:"rows"`
	Hidden int          `json:"hidden"`
	// Problems are, for the stewards, rows with no decider or a vacant decider role, and
	// Due the decisions past their revisit date or with no decider (SB-7004).
	Problems []string      `json:"problems,omitempty"`
	Due      []DecisionDue `json:"due,omitempty"`
}

// rightsOf are space name's chart rows, its own then those its departments set that it
// doesn't, each from a chart s may open; nothing of a chart s can't open is shown.
func (x Stewards) rightsOf(ctx context.Context, s tenancy.Scope, name string) ([]RightsView, int, error) {
	var out []RightsView
	hidden := 0
	seen := map[string]bool{}
	spaces := []string{name}
	if x.Parent != nil {
		done := map[string]bool{name: true}
		for p := x.Parent(name); p != "" && !done[p]; p = x.Parent(p) {
			done[p] = true
			spaces = append(spaces, p)
		}
	}
	for i, sp := range spaces {
		cand, err := x.candidates(ctx, []string{sp}, RecordDecisionRights)
		if err != nil {
			return nil, 0, err
		}
		open, h, err := x.Agent.allowedRecords(ctx, s, cand)
		if err != nil {
			return nil, 0, err
		}
		if i == 0 {
			hidden += h
		}
		for _, r := range open {
			rows, _ := ParseDecisionRights(r.c.Text)
			for _, row := range rows {
				if seen[row.Kind] {
					continue
				}
				seen[row.Kind] = true
				out = append(out, RightsView{RightsRow: row, Space: sp, Cite: r.c.Cite, Inherited: i > 0, Holders: []string{}})
			}
		}
	}
	return out, hidden, nil
}

// holdersOf are who's active people now: an email that is one active person, or a role's
// active holders in space name or, when name has no such role, the nearest space above it
// that has.
func (x Stewards) holdersOf(ctx context.Context, name, who string) ([]string, error) {
	if r := RoleOf(who); r != "" {
		seen := map[string]bool{}
		for sp := name; sp != "" && !seen[sp]; {
			seen[sp] = true
			hs, found, err := x.RoleHolders(ctx, sp, r)
			if err != nil || found {
				return hs, err
			}
			if x.Parent == nil {
				break
			}
			sp = x.Parent(sp)
		}
		return nil, nil
	}
	if who == "" || x.Owner == nil {
		return nil, nil
	}
	if _, ok, err := x.Owner(ctx, who); err != nil || !ok {
		return nil, err
	}
	return []string{who}, nil
}

// DecisionRights is space name's chart for one of its members (SB-7001).
func (x Stewards) DecisionRights(ctx context.Context, s tenancy.Scope, name string) (RightsResponse, error) {
	if err := x.member(ctx, s, name); err != nil {
		return RightsResponse{}, err
	}
	rows, hidden, err := x.rightsOf(ctx, s, name)
	if err != nil {
		return RightsResponse{}, err
	}
	out := RightsResponse{Space: name, Rows: []RightsView{}, Hidden: hidden}
	steward := x.isSteward(ctx, s, name)
	for _, r := range rows {
		hs, err := x.holdersOf(ctx, r.Space, r.Decides)
		if err != nil {
			return out, err
		}
		r.Holders = append(r.Holders, hs...)
		r.Vacant = len(hs) == 0
		if steward && r.Decides == "" {
			out.Problems = append(out.Problems, r.Name+" has no decider")
		} else if steward && r.Vacant {
			out.Problems = append(out.Problems, r.Name+": the decider "+r.Decides+" has no active holder")
		}
		out.Rows = append(out.Rows, r)
	}
	sort.SliceStable(out.Rows, func(i, j int) bool { return out.Rows[i].Inherited != out.Rows[j].Inherited && !out.Rows[i].Inherited })
	if steward {
		if out.Due, err = x.decisionsDue(ctx, s, name); err != nil {
			return out, err
		}
	}
	return out, nil
}

// ProposalFM is what a proposal's front matter says.
type ProposalFM struct {
	Decider, Kind, Mode, DecideBy string
	Consulted, Informs            []string
}

// ParseProposal reads a proposal's front matter; ok false for a document that isn't one.
func ParseProposal(text string) (ProposalFM, bool) {
	fm := frontMatter(text)
	if !strings.EqualFold(fm["type"], RecordProposal) {
		return ProposalFM{}, false
	}
	p := ProposalFM{Decider: whoOf(fm["decider"]), Kind: kindOf(fm["kind"]), Mode: strings.ToLower(strings.TrimSpace(fm["mode"])), Consulted: whosOf(fm["consulted"]),
		Informs: whosOf(fm["informs"])}
	if _, ok := parseUntil(fm["decide_by"], nil); ok {
		p.DecideBy = strings.TrimSpace(fm["decide_by"])
	}
	if p.Mode != "consent" {
		p.Mode = ""
	}
	return p, true
}

// ProposalInput is one consulted person's input.
type ProposalInput struct {
	Email     string    `json:"email"`
	Comment   string    `json:"comment,omitempty"`
	None      bool      `json:"none,omitempty"`      // no comment
	Objection string    `json:"objection,omitempty"` // a reasoned objection, by consent
	Answer    string    `json:"answer,omitempty"`    // the author's answer to it
	Withdrawn bool      `json:"withdrawn,omitempty"`
	Amended   bool      `json:"amended,omitempty"` // the author amended the proposal after it
	At        time.Time `json:"at"`
}

// open is an objection that still stands.
func (i ProposalInput) open() bool { return i.Objection != "" && !i.Withdrawn && !i.Amended }

// ProposalDecision is the decider's decision.
type ProposalDecision struct {
	By       string    `json:"by"`
	Decision string    `json:"decision"` // agree, decline, rework, or passed by consent
	Reason   string    `json:"reason,omitempty"`
	At       time.Time `json:"at"`
	Draft    string    `json:"draft,omitempty"` // the decision note's draft in the stewards' queue
}

// ProposalMeta marks a proposal's item: in the space's queue the proposal itself, and in
// a person's own queue their part in it (Of, and Part: input, decide or answer).
type ProposalMeta struct {
	Doc       string            `json:"doc"`
	Cite      string            `json:"cite"`
	Title     string            `json:"title"`
	Space     string            `json:"space"` // by name
	Author    string            `json:"author,omitempty"`
	Decider   string            `json:"decider,omitempty"` // role:NAME or an email
	Kind      string            `json:"kind,omitempty"`
	Mode      string            `json:"mode,omitempty"`
	DecideBy  string            `json:"decide_by"`
	Round     int               `json:"round,omitempty"`
	Asked     []string          `json:"asked,omitempty"` // the consulted, by email
	Inputs    []ProposalInput   `json:"inputs,omitempty"`
	Informs   []string          `json:"informs,omitempty"`
	ToDecider bool              `json:"to_decider,omitempty"`
	Decision  *ProposalDecision `json:"decision,omitempty"`
	Of        string            `json:"of,omitempty"`
	Part      string            `json:"part,omitempty"`
	Done      bool              `json:"done,omitempty"`
	// Summary is what the decider is shown: who gave input, who didn't, each comment, by code.
	Summary string `json:"summary,omitempty"`
}

// proposalItem is the space's item for proposal doc, if any.
func (x Stewards) proposalItem(ctx context.Context, name, doc string) (StewardQuestion, bool, error) {
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return StewardQuestion{}, false, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	for _, q := range qs {
		if q.Proposal != nil && q.Proposal.Of == "" && q.Proposal.Doc == doc && q.Proposal.Decision == nil {
			return q, true, nil
		}
	}
	return StewardQuestion{}, false, nil
}

// OpenProposal opens proposal c (a first chunk) of space name once, for the business tick:
// the space's item, and an input item in each consulted person's own queue, each one who
// can open the proposal now; the rest are left out and counted in the summary. A proposal
// with a kind takes its decider and consulted from the chart where it leaves them out.
func (x Stewards) OpenProposal(ctx context.Context, name string, c ports.Chunk) (bool, error) {
	fm, ok := ParseProposal(c.Text)
	if !ok {
		return false, nil
	}
	doc := c.Kind + ":" + c.SourceID
	if _, found, err := x.proposalItem(ctx, name, doc); err != nil || found {
		return false, err
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return false, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	for _, q := range qs { // decided already: a new version is a new proposal only once its old one ended
		if q.Proposal != nil && q.Proposal.Of == "" && q.Proposal.Cite == c.Cite {
			return false, nil
		}
	}
	if fm.Kind != "" && (fm.Decider == "" || len(fm.Consulted) == 0 || len(fm.Informs) == 0) && x.ScopeOf != nil && c.Owner != "" {
		if ow, ok, err := x.ScopeOf(ctx, c.Owner); err == nil && ok {
			rows, _, err := x.rightsOf(ctx, ow, name)
			if err != nil {
				return false, err
			}
			for _, r := range rows {
				if r.Kind != fm.Kind {
					continue
				}
				if fm.Decider == "" {
					fm.Decider = r.Decides
				}
				if len(fm.Consulted) == 0 {
					fm.Consulted = append(append([]string{}, r.Agree...), r.Consulted...)
				}
				if len(fm.Informs) == 0 {
					fm.Informs = r.Informed
				}
				if fm.Mode == "consent" && !r.Consent {
					fm.Mode = "" // consent only where the chart allows it (SB-7003)
				}
			}
		}
	} else if fm.Mode == "consent" {
		fm.Mode = "" // with no row to allow it, a proposal is decided by its decider
	}
	now := x.Now().UTC()
	if fm.DecideBy == "" {
		fm.DecideBy = AddWorkingDays(now, DefaultDecideDays, x.Zone).Format("2006-01-02")
	}
	title := titleOrID(c)
	pm := &ProposalMeta{Doc: doc, Cite: c.Cite, Title: title, Space: name, Author: strings.ToLower(c.Owner), Decider: fm.Decider, Kind: fm.Kind, Mode: fm.Mode,
		DecideBy: fm.DecideBy, Informs: fm.Informs}
	var asked []string
	for _, w := range fm.Consulted {
		hs, err := x.holdersOf(ctx, name, w)
		if err != nil {
			return false, err
		}
		for _, h := range hs {
			if !contains(asked, h) && len(asked) < MaxProposalConsulted {
				asked = append(asked, h)
			}
		}
	}
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: ProposalAsker, Question: firstLine("Proposal: " + title), Space: SpaceKey(name), At: now, Proposal: pm}
	for _, e := range asked {
		id, ok, err := x.personCanOpen(ctx, e, c)
		if err != nil {
			return false, err
		}
		if !ok {
			continue
		}
		pm.Asked = append(pm.Asked, e)
		if err := x.Store.PutStewardQuestion(ctx, StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: ProposalAsker, Space: PersonKey(id), At: now,
			Question: firstLine("Your input on " + title + ", by " + fm.DecideBy), Proposal: &ProposalMeta{Doc: doc, Cite: c.Cite, Title: title, Space: name, DecideBy: fm.DecideBy, Mode: fm.Mode, Of: sq.ID, Part: ProposalInputRole}}); err != nil {
			return false, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: ProposalAsker, Kind: "access", Subject: sq.ID, State: "asked", PayloadSHA256: hashOf(doc),
		Reason: fmt.Sprintf("proposal opened, %d asked for input", len(pm.Asked)), Space: name}); err != nil {
		return false, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return true, x.Store.PutStewardQuestion(ctx, sq)
}

// personCanOpen is the one active user with email e, and whether they can open c now.
func (x Stewards) personCanOpen(ctx context.Context, e string, c ports.Chunk) (string, bool, error) {
	if x.Owner == nil || x.ScopeOf == nil {
		return "", false, nil
	}
	id, ok, err := x.Owner(ctx, e)
	if err != nil || !ok {
		return "", false, err
	}
	s, ok, err := x.ScopeOf(ctx, e)
	if err != nil || !ok {
		return "", false, err
	}
	can, err := x.opens(ctx, s, c)
	return id, can, err
}

// InputBody is POST /v1/me/proposals/ID/input.
type InputBody struct {
	Comment   string `json:"comment"`
	None      bool   `json:"none"`
	Objection string `json:"objection"`
	Withdraw  bool   `json:"withdraw"`
}

// myProposalItem is item id of s's own queue, with its proposal part.
func (x Stewards) myProposalItem(ctx context.Context, s tenancy.Scope, id, part string) (StewardQuestion, StewardQuestion, error) {
	if err := s.Check(); err != nil || s.Tenant() != x.Agent.Tenant {
		return StewardQuestion{}, StewardQuestion{}, ErrNotSteward
	}
	q, found, err := x.Store.GetStewardQuestion(ctx, x.Agent.Tenant, id)
	if err != nil {
		return StewardQuestion{}, StewardQuestion{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if !found || q.Space != PersonKey(s.User()) || q.Proposal == nil || q.Proposal.Part != part {
		return StewardQuestion{}, StewardQuestion{}, ErrNotSteward
	}
	p, found, err := x.Store.GetStewardQuestion(ctx, x.Agent.Tenant, q.Proposal.Of)
	if err != nil {
		return StewardQuestion{}, StewardQuestion{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if !found || p.Proposal == nil {
		return StewardQuestion{}, StewardQuestion{}, ErrNotSteward
	}
	return q, p, nil
}

// GiveInput is a consulted person's input on a proposal, from their own queue: a comment,
// no comment, or (by consent) a reasoned objection, which goes to the author to answer or
// amend; an objection can be withdrawn. Input closes once the proposal is decided.
func (x Stewards) GiveInput(ctx context.Context, s tenancy.Scope, id string, in InputBody) (ProposalMeta, error) {
	q, p, err := x.myProposalItem(ctx, s, id, ProposalInputRole)
	if err != nil {
		return ProposalMeta{}, err
	}
	if p.Proposal.Decision != nil {
		return ProposalMeta{}, fmt.Errorf("%w: the proposal is decided", ErrInvalid)
	}
	in.Comment, in.Objection = strings.TrimSpace(in.Comment), strings.TrimSpace(in.Objection)
	n := 0
	for _, b := range []bool{in.Comment != "", in.None, in.Objection != "", in.Withdraw} {
		if b {
			n++
		}
	}
	if n != 1 || utf8.RuneCountInString(in.Comment) > MaxInput || utf8.RuneCountInString(in.Objection) > MaxInput {
		return ProposalMeta{}, fmt.Errorf("%w: give one of a comment, none, an objection or withdraw, of at most %d characters", ErrInvalid, MaxInput)
	}
	if in.Objection != "" && p.Proposal.Mode != "consent" {
		return ProposalMeta{}, fmt.Errorf("%w: an objection is for a proposal decided by consent; give a comment", ErrInvalid)
	}
	email := x.emailOf(ctx, s.User())
	email = strings.ToLower(email)
	if !contains(p.Proposal.Asked, email) {
		return ProposalMeta{}, ErrNotSteward
	}
	now := x.Now().UTC()
	objected := false
	out, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, p.ID, func(p *StewardQuestion) error {
		var mine *ProposalInput
		for i := range p.Proposal.Inputs {
			if p.Proposal.Inputs[i].Email == email {
				mine = &p.Proposal.Inputs[i]
			}
		}
		if in.Withdraw {
			if mine == nil || !mine.open() {
				return fmt.Errorf("%w: you have no objection standing", ErrInvalid)
			}
			mine.Withdrawn = true
			return nil
		}
		if mine == nil {
			p.Proposal.Inputs = append(p.Proposal.Inputs, ProposalInput{Email: email})
			mine = &p.Proposal.Inputs[len(p.Proposal.Inputs)-1]
		}
		*mine = ProposalInput{Email: email, Comment: in.Comment, None: in.None, Objection: in.Objection, At: now}
		objected = in.Objection != ""
		return nil
	})
	if err != nil {
		return ProposalMeta{}, err
	}
	if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, q.ID, func(q *StewardQuestion) error { q.Proposal.Done = true; return nil }); err != nil {
		return ProposalMeta{}, err
	}
	if objected {
		if err := x.toAuthor(ctx, out); err != nil {
			return ProposalMeta{}, err
		}
	}
	state := "input"
	if objected {
		state = "objected"
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: p.ID, State: state, PayloadSHA256: hashOf(in.Comment + in.Objection),
		Reason: "input on a proposal", Space: p.Proposal.Space}); err != nil {
		return ProposalMeta{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return *out.Proposal, nil
}

// toAuthor puts an answer item in the proposal's author's own queue, once a round.
func (x Stewards) toAuthor(ctx context.Context, p StewardQuestion) error {
	if p.Proposal.Author == "" || x.Owner == nil {
		return nil
	}
	id, ok, err := x.Owner(ctx, p.Proposal.Author)
	if err != nil || !ok {
		return err
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, PersonKey(id))
	if err != nil {
		return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	for _, q := range qs {
		if q.Proposal != nil && q.Proposal.Of == p.ID && q.Proposal.Part == ProposalAnswerRole && q.Proposal.Round == p.Proposal.Round && !q.Proposal.Done {
			return nil
		}
	}
	return x.Store.PutStewardQuestion(ctx, StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: ProposalAsker, Space: PersonKey(id), At: x.Now().UTC(),
		Question: firstLine("An objection to " + p.Proposal.Title + ": answer it or amend the proposal"),
		Proposal: &ProposalMeta{Doc: p.Proposal.Doc, Cite: p.Proposal.Cite, Title: p.Proposal.Title, Space: p.Proposal.Space, DecideBy: p.Proposal.DecideBy, Mode: p.Proposal.Mode,
			Round: p.Proposal.Round, Of: p.ID, Part: ProposalAnswerRole}})
}

// AnswerBody is POST /v1/me/proposals/ID/answer: an answer to the standing objections, or
// amend to change the proposal and restart its window.
type AnswerBody struct {
	Answer string `json:"answer"`
	Amend  bool   `json:"amend"`
}

// AnswerObjections is the author's answer from their own queue (SB-7003): an answer is
// recorded on each standing objection, which stands until its objector withdraws it; an
// amend closes them all and restarts the window, at most MaxConsentRounds times, after
// which the proposal goes to its decider.
func (x Stewards) AnswerObjections(ctx context.Context, s tenancy.Scope, id string, in AnswerBody) (ProposalMeta, error) {
	q, p, err := x.myProposalItem(ctx, s, id, ProposalAnswerRole)
	if err != nil {
		return ProposalMeta{}, err
	}
	in.Answer = strings.TrimSpace(in.Answer)
	if (in.Answer == "") == !in.Amend || utf8.RuneCountInString(in.Answer) > MaxInput {
		return ProposalMeta{}, fmt.Errorf("%w: give an answer of at most %d characters, or amend", ErrInvalid, MaxInput)
	}
	now := x.Now().UTC()
	out, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, p.ID, func(p *StewardQuestion) error {
		if p.Proposal.Decision != nil {
			return fmt.Errorf("%w: the proposal is decided", ErrInvalid)
		}
		for i := range p.Proposal.Inputs {
			if !p.Proposal.Inputs[i].open() {
				continue
			}
			if in.Amend {
				p.Proposal.Inputs[i].Amended = true
			} else {
				p.Proposal.Inputs[i].Answer = in.Answer
			}
		}
		if in.Amend {
			p.Proposal.Round++
			if p.Proposal.Round >= MaxConsentRounds {
				p.Proposal.ToDecider = false // the tick sends it to the decider now
				p.Proposal.Mode = ""
				p.Proposal.DecideBy = now.In(zoneOr(x.Zone)).AddDate(0, 0, -1).Format("2006-01-02")
			} else {
				p.Proposal.DecideBy = AddWorkingDays(now, DefaultDecideDays, x.Zone).Format("2006-01-02")
			}
		}
		return nil
	})
	if err != nil {
		return ProposalMeta{}, err
	}
	if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, q.ID, func(q *StewardQuestion) error { q.Proposal.Done = true; return nil }); err != nil {
		return ProposalMeta{}, err
	}
	state := "answered"
	if in.Amend {
		state = "amended"
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: p.ID, State: state, PayloadSHA256: hashOf(in.Answer),
		Reason: "objections to a proposal " + state, Space: p.Proposal.Space}); err != nil {
		return ProposalMeta{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return *out.Proposal, nil
}

// summaryOf is a proposal's input summed up by code for its decider: who gave input and
// what, who gave none.
func summaryOf(p ProposalMeta) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s, decided by %s.", p.Title, p.DecideBy)
	given := map[string]bool{}
	for _, in := range p.Inputs {
		given[in.Email] = true
		switch {
		case in.Objection != "" && in.open():
			fmt.Fprintf(&b, "\n- %s objects: %s", in.Email, firstLine(in.Objection))
			if in.Answer != "" {
				fmt.Fprintf(&b, " (the author answered: %s)", firstLine(in.Answer))
			}
		case in.Objection != "":
			fmt.Fprintf(&b, "\n- %s objected, then the objection was closed", in.Email)
		case in.None:
			fmt.Fprintf(&b, "\n- %s: no comment", in.Email)
		default:
			fmt.Fprintf(&b, "\n- %s: %s", in.Email, firstLine(in.Comment))
		}
	}
	var silent []string
	for _, e := range p.Asked {
		if !given[e] {
			silent = append(silent, e)
		}
	}
	if len(silent) > 0 {
		fmt.Fprintf(&b, "\n- No input from %s", strings.Join(silent, ", "))
	}
	out := b.String()
	if r := []rune(out); len(r) > MaxReply {
		out = string(r[:MaxReply-1]) + "…"
	}
	return out
}

// DueProposals moves space name's proposals whose day has passed (the business tick): by
// consent with no objection standing, it passes and its decision is drafted for the
// stewards; otherwise its decider gets the summary, once, to decide.
func (x Stewards) DueProposals(ctx context.Context, name string, now time.Time) (int, error) {
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return 0, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	today := now.In(zoneOr(x.Zone)).Format("2006-01-02")
	n := 0
	for _, q := range qs {
		p := q.Proposal
		if p == nil || p.Of != "" || p.Decision != nil || p.ToDecider || p.DecideBy >= today {
			continue
		}
		standing := false
		for _, in := range p.Inputs {
			standing = standing || in.open()
		}
		if p.Mode == "consent" && !standing {
			if err := x.passByConsent(ctx, q, now); err != nil {
				return n, err
			}
			n++
			continue
		}
		hs, err := x.holdersOf(ctx, name, p.Decider)
		if err != nil {
			return n, err
		}
		summary := summaryOf(*p)
		for _, h := range hs {
			id, ok, err := x.Owner(ctx, h)
			if err != nil {
				return n, err
			}
			if !ok {
				continue
			}
			if err := x.Store.PutStewardQuestion(ctx, StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: ProposalAsker, Space: PersonKey(id), At: now.UTC(),
				Question: firstLine("Decide: " + p.Title), Proposal: &ProposalMeta{Doc: p.Doc, Cite: p.Cite, Title: p.Title, Space: name, DecideBy: p.DecideBy, Of: q.ID, Part: ProposalDecideRole,
					Summary: summary}}); err != nil {
				return n, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
			}
		}
		if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, q.ID, func(q *StewardQuestion) error { q.Proposal.ToDecider, q.Proposal.Summary = true, summary; return nil }); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// passByConsent ends a proposal nobody objected to by its day and drafts its decision.
func (x Stewards) passByConsent(ctx context.Context, q StewardQuestion, now time.Time) error {
	d := &ProposalDecision{By: ProposalAsker, Decision: "passed by consent", At: now.UTC()}
	draft, err := x.decisionDraft(ctx, q, d, ProposalAsker)
	if err != nil {
		return err
	}
	d.Draft = draft
	_, err = x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, q.ID, func(q *StewardQuestion) error { q.Proposal.Decision = d; return nil })
	return err
}

// DecideBody is POST /v1/me/proposals/ID/decide.
type DecideBody struct {
	Decision string `json:"decision"` // agree, decline or rework
	Reason   string `json:"reason"`
}

// DecideProposal is the decider's decision from their own queue: agree or decline drafts the
// decision note for the space's stewards to publish; rework sends it back to the author.
// Only someone who is the decider (or holds the decider role) now may.
func (x Stewards) DecideProposal(ctx context.Context, s tenancy.Scope, id string, in DecideBody) (ProposalMeta, error) {
	q, p, err := x.myProposalItem(ctx, s, id, ProposalDecideRole)
	if err != nil {
		return ProposalMeta{}, err
	}
	in.Decision, in.Reason = strings.ToLower(strings.TrimSpace(in.Decision)), strings.TrimSpace(in.Reason)
	if !contains([]string{DecideAgree, DecideDecline, DecideRework}, in.Decision) || utf8.RuneCountInString(in.Reason) > MaxInput {
		return ProposalMeta{}, fmt.Errorf("%w: decide agree, decline or rework, with a reason of at most %d characters", ErrInvalid, MaxInput)
	}
	if p.Proposal.Decision != nil {
		return ProposalMeta{}, fmt.Errorf("%w: the proposal is decided", ErrInvalid)
	}
	hs, err := x.holdersOf(ctx, p.Proposal.Space, p.Proposal.Decider)
	if err != nil {
		return ProposalMeta{}, err
	}
	if !anyIn(hs, x.emailSet(ctx, s.User())) {
		return ProposalMeta{}, ErrNotSteward
	}
	now := x.Now().UTC()
	d := &ProposalDecision{By: s.User(), Decision: in.Decision, Reason: in.Reason, At: now}
	if in.Decision != DecideRework {
		if d.Draft, err = x.decisionDraft(ctx, p, d, s.User()); err != nil {
			return ProposalMeta{}, err
		}
	}
	out, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, p.ID, func(p *StewardQuestion) error {
		if in.Decision == DecideRework {
			p.Proposal.ToDecider, p.Proposal.Round = false, p.Proposal.Round+1
			p.Proposal.DecideBy = AddWorkingDays(now, DefaultDecideDays, x.Zone).Format("2006-01-02")
			return nil
		}
		p.Proposal.Decision = d
		return nil
	})
	if err != nil {
		return ProposalMeta{}, err
	}
	if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, q.ID, func(q *StewardQuestion) error { q.Proposal.Done = true; return nil }); err != nil {
		return ProposalMeta{}, err
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: p.ID, State: "decided", PayloadSHA256: hashOf(in.Reason),
		Reason: "proposal: " + in.Decision, Space: p.Proposal.Space}); err != nil {
		return ProposalMeta{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return *out.Proposal, nil
}

// decisionDraft puts the decision note's draft in the space's stewards' queue, by code: the
// proposal, the decision and who made it, the input; published as type: decision with its
// decider and who it informs. It returns the draft's id.
func (x Stewards) decisionDraft(ctx context.Context, p StewardQuestion, d *ProposalDecision, asker string) (string, error) {
	pm := p.Proposal
	by := x.emailOf(ctx, d.By)
	if by == "" {
		by = d.By
	}
	verb := map[string]string{DecideAgree: "Agreed", DecideDecline: "Declined"}[d.Decision]
	if verb == "" {
		verb = fmt.Sprintf("Passed by consent: nobody of the %d asked objected by %s", len(pm.Asked), pm.DecideBy)
	} else {
		verb += " by " + by
	}
	text := "## Decision\n\n" + verb + ": " + pm.Title + " [" + pm.Title + "]."
	if d.Reason != "" {
		text += "\n\nWhy: " + firstLine(d.Reason)
	}
	text += "\n\n## Input\n\n" + strings.TrimPrefix(summaryOf(*pm), pm.Title+", decided by "+pm.DecideBy+".\n")
	front := []string{"decider: " + strings.TrimPrefix(by, ProposalAsker), "proposal: " + pm.Doc}
	if pm.Decider != "" {
		front[0] = "decider: " + pm.Decider
	}
	if len(pm.Informs) > 0 {
		front = append(front, "informs: "+strings.Join(pm.Informs, ", "))
	}
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: asker, Question: firstLine("Decision: " + pm.Title), Space: SpaceKey(pm.Space), At: x.Now().UTC(),
		Thread: &SavedThread{Text: text, Agent: "proposals", Kind: DraftDecisions, Release: x.Agent.Release, Doc: pm.Doc, Sources: []string{pm.Doc}, Front: front}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: ProposalAsker, Kind: "access", Subject: sq.ID, State: "drafted", PayloadSHA256: hashOf(text),
		Reason: "decision drafted from a proposal", Space: pm.Space}); err != nil {
		return "", fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return sq.ID, x.Store.PutStewardQuestion(ctx, sq)
}

// ProposalsResponse is GET /v1/spaces/NAME/proposals/open: the space's open and recent
// proposals for a member who can open each, the rest counted.
type ProposalsResponse struct {
	Space     string         `json:"space"`
	Proposals []ProposalMeta `json:"proposals"`
	Hidden    int            `json:"hidden"`
}

// OpenProposals are space name's proposals of the last 90 days for one of its members:
// each one they can open now, with who gave input and the decision; input text only for
// the decider, the author and the space's stewards.
func (x Stewards) OpenProposals(ctx context.Context, s tenancy.Scope, name string) (ProposalsResponse, error) {
	if err := x.member(ctx, s, name); err != nil {
		return ProposalsResponse{}, err
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return ProposalsResponse{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	out := ProposalsResponse{Space: name, Proposals: []ProposalMeta{}}
	me := x.emailSet(ctx, s.User())
	steward := x.isSteward(ctx, s, name)
	for _, q := range qs {
		if q.Proposal == nil || q.Proposal.Of != "" || x.Now().Sub(q.At) > 90*24*time.Hour {
			continue
		}
		if open, err := x.Agent.openAll(ctx, s, []string{q.Proposal.Doc}); err != nil {
			return out, err
		} else if !open {
			out.Hidden++
			continue
		}
		p := *q.Proposal
		hs, _ := x.holdersOf(ctx, name, p.Decider)
		if !steward && !me[p.Author] && !anyIn(hs, me) {
			for i := range p.Inputs {
				p.Inputs[i].Comment, p.Inputs[i].Objection, p.Inputs[i].Answer = "", "", ""
			}
			p.Summary = ""
		}
		out.Proposals = append(out.Proposals, p)
	}
	return out, nil
}
