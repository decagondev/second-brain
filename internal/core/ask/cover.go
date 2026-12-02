package ask

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// Cover and handover, finished (sb-agents(7), The team on one page; SB-8407). A holder whose
// role's agent works as them picks a delegate (SB-8004) from a list rather than typing an
// email: the space's active members, other than them, who can open the role's description
// and every procedure its duties name, which is what the agent reads for the role. And a
// new holder may ask the last holder for a handover brief (SB-1707): the last holder is
// asked once, in their own queue; only if they agree is the brief written, run as them
// (brief_handover's "self"), and only its claims whose every source the new holder can open
// reach the new holder's queue, the rest counted (LAW-35). Declining sends nothing.

// MaxDelegateChoices is how many people the list shows.
const MaxDelegateChoices = 50

// DelegateChoices is GET /v1/me/agents/SPACE/ROLE/delegates.
type DelegateChoices struct {
	Space  string   `json:"space"`
	Role   string   `json:"role"`
	People []string `json:"people"` // emails
	Method string   `json:"method"`
}

// DelegateMethod is how the list is made.
const DelegateMethod = "the space's active members other than you who can open the role's description and every procedure its duties name"

// DelegateChoicesOf are who s may name as role's delegate in space name: s must hold the role
// with its agent working as them.
func (x Stewards) DelegateChoicesOf(ctx context.Context, s tenancy.Scope, name, role string) (DelegateChoices, error) {
	out := DelegateChoices{Space: name, Role: role, People: []string{}, Method: DelegateMethod}
	if x.Work == nil {
		return out, fmt.Errorf("%w: this cell keeps no stand-ins", ErrUnavailable)
	}
	cs, err := x.Work.StandIns(ctx, x.Agent.Tenant)
	if err != nil {
		return out, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	mine := false
	for _, c := range cs {
		mine = mine || (c.ID == name+"/"+role && c.User == s.User() && !c.Cover)
	}
	if !mine {
		return out, fmt.Errorf("%w: let the agent work as you first", ErrNotMember)
	}
	if x.Members == nil || x.ScopeOf == nil {
		return out, fmt.Errorf("%w: this cell can't list the space's members", ErrUnavailable)
	}
	m, _, found, err := x.roleMeta(ctx, name, role)
	if err != nil {
		return out, err
	}
	if !found {
		return out, ErrNotFound
	}
	docs, err := x.roleDocs(ctx, name, m)
	if err != nil {
		return out, err
	}
	members, err := x.Members(ctx, SpaceKey(name))
	if err != nil {
		return out, fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
	}
	self := x.emailSet(ctx, s.User())
	sort.Strings(members)
	for _, e := range members {
		e = strings.ToLower(strings.TrimSpace(e))
		if e == "" || self[e] {
			continue
		}
		sc, ok, err := x.ScopeOf(ctx, e)
		if err != nil {
			return out, fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
		}
		if !ok {
			continue
		}
		if can, err := x.Agent.openAll(ctx, sc, docs); err != nil {
			return out, err
		} else if can {
			out.People = append(out.People, e)
		}
		if len(out.People) == MaxDelegateChoices {
			break
		}
	}
	return out, nil
}

// roleDocs are role m's description and the procedures its duties name, as KIND:ID.
func (x Stewards) roleDocs(ctx context.Context, name string, m RoleMeta) ([]string, error) {
	cand, err := x.candidates(ctx, []string{name}, RecordRole)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, r := range cand {
		if rm, ok := ParseRole(r.c.Text, r.c.SourceID); ok && rm.Name == m.Name {
			out = append(out, r.c.Kind+":"+r.c.SourceID)
		}
	}
	lines, err := x.coverage(ctx, name, m)
	if err != nil {
		return nil, err
	}
	for _, c := range lines {
		if c.Procedure != "" {
			if d := x.procedureDoc(ctx, name, c.Procedure); d != "" {
				out = append(out, d)
			}
		}
	}
	return uniq(out), nil
}

// HandoverAsk marks a new holder's request for the last holder's handover brief (SB-8407).
type HandoverAsk struct {
	Space    string `json:"space"`
	Role     string `json:"role"`
	For      string `json:"for"`       // the new holder's user id
	ForEmail string `json:"for_email"` // and email
	Answered string `json:"answered,omitempty"`
}

// The answers to a handover ask.
const (
	HandoverAgreed   = "agreed"
	HandoverDeclined = "declined"
)

// DraftSuccessor is a handover brief written for a successor.
const DraftSuccessor = "successor"

// HandoverAskResponse is POST /v1/spaces/NAME/roles/ROLE/handover.
type HandoverAskResponse struct {
	ID    string `json:"id"`
	Asked string `json:"asked"` // the last holder, by email
}

// AskForHandover is a holder of role in space name asking its last holder for a handover
// brief: once per last holder, in their own queue.
func (x Stewards) AskForHandover(ctx context.Context, s tenancy.Scope, name, role string) (HandoverAskResponse, error) {
	if x.Owner == nil {
		return HandoverAskResponse{}, fmt.Errorf("%w: this cell can't look people up", ErrUnavailable)
	}
	m, _, found, err := x.roleMeta(ctx, name, role)
	if err != nil {
		return HandoverAskResponse{}, err
	}
	if !found || !x.isHolder(ctx, s, m) {
		return HandoverAskResponse{}, fmt.Errorf("%w: only a holder of the role asks for its handover", ErrNotMember)
	}
	var b Briefing
	if err := x.lastHandover(ctx, s, name, role, &b); err != nil {
		return HandoverAskResponse{}, err
	}
	mine := x.emailSet(ctx, s.User())
	myEmail := ""
	for e := range mine {
		if myEmail == "" || e < myEmail {
			myEmail = e
		}
	}
	for _, last := range b.LastHolders {
		id, ok, err := x.Owner(ctx, last)
		if err != nil {
			return HandoverAskResponse{}, fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
		}
		if !ok {
			continue // no longer here: their access has ended (LAW-12)
		}
		queue, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, PersonKey(id))
		if err != nil {
			return HandoverAskResponse{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		for _, q := range queue {
			if h := q.HandoverAsk; h != nil && h.Space == name && h.Role == role && h.For == s.User() {
				return HandoverAskResponse{}, fmt.Errorf("%w: you asked %s already", ErrInvalid, last)
			}
		}
		q := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: PersonKey(id), At: x.Now().UTC(),
			Question:    firstLine(myEmail + " now holds " + role + " in " + name + " and asks for your handover brief. Agree and it is written from your documents; they see only what they can open."),
			HandoverAsk: &HandoverAsk{Space: name, Role: role, For: s.User(), ForEmail: myEmail}}
		if err := x.Store.PutStewardQuestion(ctx, q); err != nil {
			return HandoverAskResponse{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: q.ID, State: "handover_asked",
			Reason: "handover brief for " + role, Space: auditSpace(SpaceKey(name))}); err != nil {
			return HandoverAskResponse{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
		}
		return HandoverAskResponse{ID: q.ID, Asked: last}, nil
	}
	return HandoverAskResponse{}, fmt.Errorf("%w: no last holder of %s is still here to ask", ErrNotFound, role)
}

// HandoverAnswer is POST /v1/me/handover/ID.
type HandoverAnswer struct {
	Yes bool `json:"yes"`
}

// HandoverAnswered is what answering a handover ask did.
type HandoverAnswered struct {
	Answer string `json:"answer"`
	Sent   int    `json:"claims_sent"`
	Hidden int    `json:"claims_hidden"`
}

// AnswerHandover is the last holder s agreeing to, or declining, ask id. Agreed, their
// handover brief is written as them, and the claims whose every source the new holder can
// open go to the new holder's queue.
func (x Stewards) AnswerHandover(ctx context.Context, s tenancy.Scope, id string, a HandoverAnswer) (HandoverAnswered, error) {
	q, ok, err := x.Store.GetStewardQuestion(ctx, x.Agent.Tenant, id)
	if err != nil {
		return HandoverAnswered{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if !ok || q.HandoverAsk == nil || q.Space != PersonKey(s.User()) {
		return HandoverAnswered{}, ErrNotFound
	}
	h := q.HandoverAsk
	if h.Answered != "" {
		return HandoverAnswered{}, fmt.Errorf("%w: answered already", ErrInvalid)
	}
	out := HandoverAnswered{Answer: HandoverDeclined}
	if a.Yes {
		if x.HandoverBrief == nil || x.ScopeOf == nil {
			return HandoverAnswered{}, fmt.Errorf("%w: this cell writes no handover briefs", ErrUnavailable)
		}
		brief, err := x.HandoverBrief(ctx, s, s.User())
		if err != nil {
			return HandoverAnswered{}, err
		}
		to, found, err := x.ScopeOf(ctx, h.ForEmail)
		if err != nil {
			return HandoverAnswered{}, fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
		}
		if !found {
			return HandoverAnswered{}, fmt.Errorf("%w: %s is no longer here", ErrNotFound, h.ForEmail)
		}
		var b strings.Builder
		fmt.Fprintf(&b, "# Handover for %s in %s\n\nWritten from %s's documents, with their agreement. Only what you can open is here.\n\n", h.Role, h.Space, s.User())
		var sources []string
		for _, c := range brief.Answer.Claims {
			if c.Uncited || len(c.Cites) == 0 {
				continue
			}
			var cites []string
			for _, ci := range c.Cites {
				cites = append(cites, ci.Cite)
			}
			can, err := x.Agent.openAll(ctx, to, docKeys(cites))
			if err != nil {
				return HandoverAnswered{}, err
			}
			if !can {
				out.Hidden++
				continue
			}
			out.Sent++
			sources = append(sources, docKeys(cites)...)
			fmt.Fprintf(&b, "- %s [%s]\n", c.Text, strings.Join(cites, ", "))
		}
		if out.Hidden > 0 {
			fmt.Fprintf(&b, "\n%d more claims cite documents you can't open.\n", out.Hidden)
		}
		nq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: PersonKey(h.For), At: x.Now().UTC(), Trace: brief.Trace,
			Question: firstLine("The handover for " + h.Role + " in " + h.Space),
			Thread:   &SavedThread{Kind: DraftSuccessor, Text: b.String(), Sources: uniq(sources), Dept: h.Space}}
		if err := x.Store.PutStewardQuestion(ctx, nq); err != nil {
			return HandoverAnswered{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		out.Answer = HandoverAgreed
	}
	if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, q.ID, func(u *StewardQuestion) error {
		if u.HandoverAsk == nil || u.HandoverAsk.Answered != "" {
			return fmt.Errorf("%w: answered already", ErrInvalid)
		}
		u.HandoverAsk.Answered = out.Answer
		u.Reply = &StewardReply{By: s.User(), Text: out.Answer, Cites: []string{}, At: x.Now().UTC()}
		return nil
	}); err != nil {
		return HandoverAnswered{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: q.ID, State: "handover_" + out.Answer,
		Reason: "handover brief for " + h.Role, Space: auditSpace(SpaceKey(h.Space))}); err != nil {
		return HandoverAnswered{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return out, nil
}
