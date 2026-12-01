package ask

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// Agents that know the company (sb-agents(7), Agents that know the company; SB-7901,
// SB-7902): before an agent starts on a role it gets an induction pack, built by code from
// the brain and confirmed by the role's holder, and passes a knowledge check drawn from it,
// before it is hired and again before its probation ends.

// The kinds of an induction pack's lines.
const (
	PackResponsibility = "responsibility"
	PackProcedure      = "procedure"
	PackRule           = "rule"
	PackPrecedent      = "precedent"
	PackDecision       = "decision"
	PackTerm           = "term"
	PackPerson         = "person"
)

// Limits of the induction pack and the knowledge check.
const (
	MaxPackLines        = 40 // each kind of document is cut at its newest few
	MaxKnowledge        = 10 // questions in a knowledge check
	MinKnowledgeShare   = 0.8
	ProbationExtendDays = 14
)

// PackLine is one line of an induction pack: a cite of a document the agent works from,
// marked stale when it is past its review date or superseded.
type PackLine struct {
	Kind  string `json:"kind"`
	Title string `json:"title"`
	Cite  string `json:"cite,omitempty"`
	Stale string `json:"stale,omitempty"`
}

// InductionPack is GET /v1/spaces/NAME/roles/ROLE/induction: the role's pack as its reader
// may see it; documents they can't open are counted, never shown (LAW-35).
type InductionPack struct {
	Space   string     `json:"space"`
	Role    string     `json:"role"`
	Agent   string     `json:"agent,omitempty"`
	Lines   []PackLine `json:"lines"`
	Hidden  int        `json:"hidden"`
	Blocked []string   `json:"blocked"` // why it can't be confirmed now
}

// Cites are the pack's cites, in order.
func (p InductionPack) Cites() []string {
	var out []string
	for _, l := range p.Lines {
		if l.Cite != "" {
			out = append(out, l.Cite)
		}
	}
	return out
}

// Induction is role's induction pack in space name, for a member, built as they may see it.
func (x Stewards) Induction(ctx context.Context, s tenancy.Scope, name, role string) (InductionPack, error) {
	if err := x.member(ctx, s, name); err != nil {
		return InductionPack{}, err
	}
	m, _, found, err := x.roleMeta(ctx, name, role)
	if err != nil {
		return InductionPack{}, err
	}
	if !found {
		return InductionPack{}, ErrNotFound
	}
	all, err := x.inductionPack(ctx, name, m)
	if err != nil {
		return InductionPack{}, err
	}
	open, _, err := x.Agent.CheckCites(ctx, s, all.Cites())
	if err != nil {
		return InductionPack{}, err
	}
	ok := map[string]bool{}
	for _, r := range open {
		ok[r.Cite] = true
	}
	out := all
	out.Lines = []PackLine{}
	for _, l := range all.Lines {
		if l.Cite != "" && !ok[l.Cite] {
			out.Hidden++
			continue
		}
		out.Lines = append(out.Lines, l)
	}
	return out, nil
}

// inductionPack is role m's whole pack, by code from the index: its responsibilities, the
// procedures they name (one not found blocks it, and so does one past its review date), the
// rules that apply to its agent, the space's newest precedents and decisions, its glossary
// and the people it asks.
func (x Stewards) inductionPack(ctx context.Context, name string, m RoleMeta) (InductionPack, error) {
	out := InductionPack{Space: name, Role: m.Name, Agent: m.Agent, Lines: []PackLine{}, Blocked: []string{}}
	_, text, _, err := x.roleMeta(ctx, name, m.Name)
	if err != nil {
		return out, err
	}
	var all []record
	for _, typ := range []string{RecordProcedure, "rule", "precedent", "decision", ""} {
		rs, err := x.candidates(ctx, []string{name}, typ)
		if err != nil {
			return out, err
		}
		all = append(all, rs...)
	}
	now := x.Now().UTC()
	stale := func(r record) string {
		if !r.c.ReviewBy.IsZero() && r.c.ReviewBy.Before(now) {
			return "past its review date " + r.c.ReviewBy.Format(time.DateOnly)
		}
		for _, o := range all {
			if strings.Contains(strings.ToLower(o.fm["supersedes"]), strings.ToLower(r.key)) {
				return "superseded by " + titleOrID(o.c)
			}
		}
		return ""
	}
	procs := map[string]record{}
	for _, r := range all {
		if recordType(r.c) == RecordProcedure {
			procs[procName(r.c.SourceID, r.fm)] = r
		}
	}
	for _, resp := range Responsibilities(text) {
		out.Lines = append(out.Lines, PackLine{Kind: PackResponsibility, Title: resp.Text})
		if resp.Procedure == "" {
			continue
		}
		r, ok := procs[resp.Procedure]
		if !ok {
			out.Blocked = append(out.Blocked, "the procedure "+resp.Procedure+" isn't found")
			continue
		}
		l := PackLine{Kind: PackProcedure, Title: titleOrID(r.c), Cite: r.c.Cite, Stale: stale(r)}
		if l.Stale != "" {
			out.Blocked = append(out.Blocked, "the procedure "+resp.Procedure+" is "+l.Stale)
		}
		out.Lines = append(out.Lines, l)
	}
	byKind := map[string][]record{}
	for _, r := range all {
		switch t := recordType(r.c); t {
		case "rule":
			applies := listOf(r.fm["applies_to"])
			for _, a := range applies {
				if a == m.Agent || a == "heads" && IsStaff(m.Agent) || a == "agents" {
					byKind[PackRule] = append(byKind[PackRule], r)
					break
				}
			}
			if len(applies) == 0 {
				byKind[PackRule] = append(byKind[PackRule], r)
			}
		case "precedent", "decision":
			byKind[t] = append(byKind[t], r)
		}
	}
	for _, k := range []string{PackRule, PackPrecedent, PackDecision} {
		rs := byKind[k]
		sort.Slice(rs, func(i, j int) bool {
			return rs[i].c.Version > rs[j].c.Version || rs[i].c.Version == rs[j].c.Version && rs[i].key < rs[j].key
		})
		if len(rs) > 5 {
			rs = rs[:5]
		}
		for _, r := range rs {
			out.Lines = append(out.Lines, PackLine{Kind: k, Title: titleOrID(r.c), Cite: r.c.Cite, Stale: stale(r)})
		}
	}
	if x.Agent.Glossary != nil {
		g := x.Agent.Glossary(name)
		terms := make([]string, 0, len(g))
		for t := range g {
			terms = append(terms, t)
		}
		sort.Strings(terms)
		for _, t := range terms {
			out.Lines = append(out.Lines, PackLine{Kind: PackTerm, Title: t + ": " + g[t]})
		}
	}
	for _, h := range m.Holders {
		out.Lines = append(out.Lines, PackLine{Kind: PackPerson, Title: h + " (holds the role)"})
	}
	for _, e := range x.stewardEmails(ctx, name) {
		out.Lines = append(out.Lines, PackLine{Kind: PackPerson, Title: e + " (steward)"})
	}
	if len(out.Lines) > MaxPackLines {
		out.Lines = out.Lines[:MaxPackLines]
	}
	return out, nil
}

// Induction is a hiring's confirmed pack: who confirmed it, when, and its cites then.
type Induction struct {
	By    string    `json:"by"`
	At    time.Time `json:"at"`
	Cites []string  `json:"cites"`
}

// KnowledgeQuestion is one question of a knowledge check, with the documents a right
// answer cites (KIND:ID), at least one of them.
type KnowledgeQuestion struct {
	Question string   `json:"question"`
	Expect   []string `json:"expect"`
	// By says who drafted it: the small tier (model) or code, when no model could (SB-8102).
	By string `json:"by,omitempty"`
}

// Knowledge is a hiring's knowledge check: its questions and its last result.
type Knowledge struct {
	Questions []KnowledgeQuestion `json:"questions"`
	Passed    int                 `json:"passed"`
	Of        int                 `json:"of"`
	At        *time.Time          `json:"at,omitempty"`
	Failed    []string            `json:"failed,omitempty"` // the questions answered wrong
}

// OK says whether the last check passed: at least MinKnowledgeShare of its questions.
func (k *Knowledge) OK() bool {
	return k != nil && k.At != nil && k.Of > 0 && float64(k.Passed) >= MinKnowledgeShare*float64(k.Of)-1e-9
}

// The checks a hiring adds for knowledge (SB-7901, SB-7902).
const (
	CheckInduction = "induction"
	CheckKnowledge = "knowledge"
)

// knowledgeChecks are a hiring's induction and knowledge checks.
func knowledgeChecks(h Hire) []HireCheck {
	out := []HireCheck{{Name: CheckInduction, OK: h.Induction != nil, Why: "its holder confirms the induction pack"}}
	if h.Induction != nil {
		out[0].Why = "confirmed by " + h.Induction.By
	}
	k := HireCheck{Name: CheckKnowledge, Why: "the knowledge check hasn't run"}
	if h.Knowledge != nil && h.Knowledge.At != nil {
		k.OK, k.Why = h.Knowledge.OK(), fmt.Sprintf("%d of %d answered with a right source", h.Knowledge.Passed, h.Knowledge.Of)
	}
	return append(out, k)
}

// draftKnowledge drafts a pack's questions by code: one a procedure, precedent, decision or
// rule, newest first, at most MaxKnowledge; its holder edits them.
func draftKnowledge(p InductionPack) []KnowledgeQuestion {
	out := []KnowledgeQuestion{}
	for _, kind := range []string{PackProcedure, PackPrecedent, PackDecision, PackRule} {
		for _, l := range p.Lines {
			if l.Kind != kind || l.Cite == "" || len(out) >= MaxKnowledge {
				continue
			}
			q := "What does \"" + l.Title + "\" say?"
			if kind == PackProcedure {
				q = "What are the steps of \"" + l.Title + "\"?"
			}
			out = append(out, KnowledgeQuestion{Question: q, Expect: []string{docKey(l.Cite)}})
		}
	}
	return out
}

// hireOf is hiring id of space name.
func (x Stewards) hireOf(ctx context.Context, name, id string) (Hire, error) {
	hs, err := x.hires(ctx)
	if err != nil {
		return Hire{}, err
	}
	for _, h := range hs {
		if h.ID == id && h.Space == name {
			return h, nil
		}
	}
	return Hire{}, ErrNotFound
}

// isHolder says whether s is an active holder of role m.
func (x Stewards) isHolder(ctx context.Context, s tenancy.Scope, m RoleMeta) bool {
	es := x.emailSet(ctx, s.User())
	for _, h := range m.Holders {
		if es[strings.ToLower(h)] {
			return true
		}
	}
	return false
}

// ConfirmInduction is the role's holder confirming a proposed hiring's induction pack
// (SB-7901); a pack with a missing or stale procedure can't be confirmed. It drafts the
// knowledge check's questions from it too.
func (x Stewards) ConfirmInduction(ctx context.Context, s tenancy.Scope, name, id string) (Hire, error) {
	h, m, err := x.holderHire(ctx, s, name, id)
	if err != nil {
		return Hire{}, err
	}
	p, err := x.inductionPack(ctx, name, m)
	if err != nil {
		return Hire{}, err
	}
	if len(p.Blocked) > 0 {
		return h, fmt.Errorf("%w: the pack can't be confirmed: %s", ErrInvalid, strings.Join(p.Blocked, "; "))
	}
	h.Induction = &Induction{By: s.User(), At: x.Now().UTC(), Cites: p.Cites()}
	if h.Knowledge == nil || len(h.Knowledge.Questions) == 0 {
		h.Knowledge = &Knowledge{Questions: x.draftKnowledgeQuestions(ctx, name, p)}
	}
	if err := x.auditHire(ctx, s.User(), h, "induction_confirmed"); err != nil {
		return Hire{}, err
	}
	return h, x.Work.PutHire(ctx, h)
}

// holderHire is a proposed hiring whose role s holds.
func (x Stewards) holderHire(ctx context.Context, s tenancy.Scope, name, id string) (Hire, RoleMeta, error) {
	if x.Work == nil {
		return Hire{}, RoleMeta{}, fmt.Errorf("%w: this cell keeps no hirings", ErrUnavailable)
	}
	h, err := x.hireOf(ctx, name, id)
	if err != nil {
		return Hire{}, RoleMeta{}, err
	}
	m, _, found, err := x.roleMeta(ctx, name, h.Role)
	if err != nil {
		return Hire{}, RoleMeta{}, err
	}
	if !found || !x.isHolder(ctx, s, m) {
		return Hire{}, RoleMeta{}, fmt.Errorf("%w: only the role's holder does this", ErrNotMember)
	}
	return h, m, nil
}

// KnowledgeEdit is PUT /v1/spaces/NAME/hires/ID/knowledge.
type KnowledgeEdit struct {
	Questions []KnowledgeQuestion `json:"questions"`
}

// EditKnowledge is the role's holder replacing a hiring's questions (SB-7902): 1 to
// MaxKnowledge, each naming at least one document a right answer cites.
func (x Stewards) EditKnowledge(ctx context.Context, s tenancy.Scope, name, id string, qs []KnowledgeQuestion) (Hire, error) {
	h, _, err := x.holderHire(ctx, s, name, id)
	if err != nil {
		return Hire{}, err
	}
	if len(qs) == 0 || len(qs) > MaxKnowledge {
		return Hire{}, fmt.Errorf("%w: 1 to %d questions", ErrInvalid, MaxKnowledge)
	}
	for i, q := range qs {
		qs[i].Question = firstLine(q.Question)
		if qs[i].Question == "" || len(q.Expect) == 0 {
			return Hire{}, fmt.Errorf("%w: each question has its text and at least one document a right answer cites", ErrInvalid)
		}
		for j, e := range q.Expect {
			qs[i].Expect[j] = docKey(strings.TrimSpace(e))
		}
	}
	h.Knowledge = &Knowledge{Questions: qs}
	return h, x.Work.PutHire(ctx, h)
}

// RunKnowledge runs a hiring's knowledge check now (SB-7902), for its role's holder or a
// steward: each question asked by the agent as its person, counted right when an answer
// cites one of the documents it expects.
func (x Stewards) RunKnowledge(ctx context.Context, s tenancy.Scope, name, id string) (Hire, error) {
	h, err := x.hireOf(ctx, name, id)
	if err != nil {
		return Hire{}, err
	}
	m, _, found, err := x.roleMeta(ctx, name, h.Role)
	if err != nil {
		return Hire{}, err
	}
	if !found {
		return Hire{}, ErrNotFound
	}
	if !x.isHolder(ctx, s, m) {
		if _, _, err := x.steward(ctx, s, name); err != nil {
			return Hire{}, err
		}
	}
	if h.Knowledge == nil || len(h.Knowledge.Questions) == 0 {
		return h, fmt.Errorf("%w: confirm the induction pack first; it drafts the questions", ErrInvalid)
	}
	if err := x.runKnowledge(ctx, name, m, h.Knowledge); err != nil {
		return Hire{}, err
	}
	if err := x.auditHire(ctx, s.User(), h, "knowledge_checked"); err != nil {
		return Hire{}, err
	}
	return h, x.Work.PutHire(ctx, h)
}

// runKnowledge asks k's questions as role m's agent's person (hired or not) and fills its
// result.
func (x Stewards) runKnowledge(ctx context.Context, name string, m RoleMeta, k *Knowledge) error {
	head, why, err := x.headOf(ctx, name, m, false)
	if err != nil {
		return err
	}
	if why != "" {
		return fmt.Errorf("%w: the agent can't work as its person: %s", ErrInvalid, why)
	}
	hctx, hs, ok := x.headScope(ctx, head)
	if !ok {
		return fmt.Errorf("%w: its person isn't active", ErrInvalid)
	}
	k.Passed, k.Of, k.Failed = 0, len(k.Questions), nil
	for _, q := range k.Questions {
		resp, err := x.Agent.Ask(hctx, hs, Request{Agent: agentOf(m.Agent), Question: q.Question})
		right := false
		if err == nil {
			for _, c := range citesOf(resp) {
				for _, e := range q.Expect {
					right = right || docKey(c) == e
				}
			}
		}
		if right {
			k.Passed++
		} else {
			k.Failed = append(k.Failed, q.Question)
		}
	}
	now := x.Now().UTC()
	k.At = &now
	return nil
}

// EndProbations is the business tick's part for probation (SB-7902): a hiring whose
// probation has ended is checked once more, its knowledge check on the pack as it stands now
// and its accepted-unedited share against the space's agents' median; one that fails runs
// ProbationExtendDays more and its owner is told.
func (x Stewards) EndProbations(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	hs, err := x.hires(ctx)
	if err != nil || len(hs) == 0 {
		return nil, err
	}
	today := now.UTC().Format(time.DateOnly)
	var out []WorkNotice
	for _, h := range hs {
		if h.State != HireHired || h.Probation == "" || h.Probation >= today || h.Retested == h.Probation {
			continue
		}
		m, _, found, err := x.roleMeta(ctx, h.Space, h.Role)
		if err != nil {
			return nil, err
		}
		if !found {
			continue
		}
		h.Retested = h.Probation
		why := ""
		if h.Knowledge != nil && len(h.Knowledge.Questions) > 0 {
			p, err := x.inductionPack(ctx, h.Space, m)
			if err != nil {
				return nil, err
			}
			k := &Knowledge{Questions: x.draftKnowledgeQuestions(ctx, h.Space, p)}
			if len(k.Questions) == 0 {
				k.Questions = h.Knowledge.Questions
			}
			if err := x.runKnowledge(ctx, h.Space, m, k); err != nil {
				why = "its knowledge check couldn't run: " + err.Error()
			} else if !k.OK() {
				why = fmt.Sprintf("it answered %d of %d of its knowledge check right", k.Passed, k.Of)
			}
			h.Knowledge.Passed, h.Knowledge.Of, h.Knowledge.At, h.Knowledge.Failed = k.Passed, k.Of, k.At, k.Failed
		}
		if why == "" {
			if below, err := x.belowMedian(ctx, h, now); err != nil {
				return nil, err
			} else if below {
				why = "its share of items accepted without an edit is under its space's agents' median"
			}
		}
		if short, err := x.caseAtProbationEnd(ctx, &h, now); err != nil { // SB-8304
			return nil, err
		} else if short && h.DecidedBy != "" {
			out = append(out, WorkNotice{To: []string{h.DecidedBy}, Key: "case/" + h.ID,
				Text: fmt.Sprintf("%s on %s in %s saved %d minutes since you hired it, under half the %d its business case forecast a month (cost $%.2f against $%.2f forecast). Its monthly review has the detail.",
					h.Agent, h.Role, h.Space, *h.Case.ActualMins, h.Case.Minutes, *h.Case.ActualUSD, h.Case.CostUSD)})
		}
		state := "probation_ended"
		if why != "" {
			end, _ := time.Parse(time.DateOnly, h.Probation)
			h.Probation, h.Retested, state = end.AddDate(0, 0, ProbationExtendDays).Format(time.DateOnly), "", "probation_extended"
			if to := x.agentOwners(ctx, h.Agent); len(to) > 0 {
				out = append(out, WorkNotice{To: to, Key: "probation/" + h.ID + "/" + h.Probation,
					Text: h.Agent + " on " + h.Role + " in " + h.Space + " stays on probation until " + h.Probation + ": " + why + "."})
			}
		}
		if _, err := x.Audit.Write(ctx, audit.Event{Actor: "system", Kind: "approval", Subject: h.ID, State: state, Reason: h.Agent + " for " + h.Role, Space: auditSpace(SpaceKey(h.Space))}); err != nil {
			return nil, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
		}
		if err := x.Work.PutHire(ctx, h); err != nil {
			return nil, fmt.Errorf("%w: hires: %v", ErrUnavailable, err)
		}
	}
	return out, nil
}

// belowMedian says whether h's agent accepted fewer of its items unedited during its
// probation than the median agent of its space; with no other agent to compare, it isn't.
func (x Stewards) belowMedian(ctx context.Context, h Hire, now time.Time) (bool, error) {
	from := now.AddDate(0, 0, -ProbationDays)
	if h.Decided != nil {
		from = *h.Decided
	}
	rows, err := x.staffRows(ctx, from, now)
	if err != nil {
		return false, err
	}
	var rates []float64
	mine, has := 0.0, false
	for _, r := range rows {
		if r.Space != h.Space || r.Done == 0 {
			continue
		}
		rate := float64(r.Unedited) / float64(r.Done)
		rates = append(rates, rate)
		if r.Agent == h.Agent {
			mine, has = rate, true
		}
	}
	if !has || len(rates) < 2 {
		return false, nil
	}
	sort.Float64s(rates)
	med := rates[len(rates)/2]
	if len(rates)%2 == 0 {
		med = (rates[len(rates)/2-1] + rates[len(rates)/2]) / 2
	}
	return mine < med, nil
}
