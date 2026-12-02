package ask

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// People come and go (sb-agents(7), The company learns; SB-8004, SB-8005).
//
// A role's holder may name a delegate for their agent's taps. While the holder's calendar
// shows them out of office, the agent's acts waiting for a tap are the delegate's to tap, as
// the holder's, and grants stay as signed; with no delegate the agent acts within no grant
// until they are back. A tap a delegate gives is on the act and on the agent's record.
//
// When a holder lets a role's agent work as them, a briefing for their first week is drafted
// by code from what the brain holds about the role, as they may see it: its open items, its
// procedures and coverage, its precedents and decisions, the people it works with, the grants
// someone else signed for it (which they sign again, as a grant covers only its signer), and
// the agent's own acts for the role.

// DelegateRequest is PUT /v1/me/agents/SPACE/ROLE/delegate.
type DelegateRequest struct {
	Email string `json:"email"` // "" ends it
}

// SetDelegate is a role's holder, whose agent works as them, naming a delegate (SB-8004).
// The delegate must be an active person and a member of the space.
func (x Stewards) SetDelegate(ctx context.Context, s tenancy.Scope, name, role, email string) (StandIn, error) {
	if x.Work == nil {
		return StandIn{}, fmt.Errorf("%w: this cell keeps no stand-ins", ErrUnavailable)
	}
	cs, err := x.Work.StandIns(ctx, x.Agent.Tenant)
	if err != nil {
		return StandIn{}, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	var si *StandIn
	for i := range cs {
		if cs[i].ID == name+"/"+role && cs[i].User == s.User() && !cs[i].Cover {
			si = &cs[i]
		}
	}
	if si == nil {
		return StandIn{}, fmt.Errorf("%w: let the agent work as you first", ErrNotMember)
	}
	email = strings.ToLower(strings.TrimSpace(email))
	si.Delegate, si.DelegateUser = "", ""
	if email != "" {
		if x.Owner == nil || x.Rescope == nil {
			return StandIn{}, fmt.Errorf("%w: this cell can't check a delegate", ErrUnavailable)
		}
		id, ok, err := x.Owner(ctx, email)
		if err != nil {
			return StandIn{}, fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
		}
		if !ok || id == s.User() {
			return StandIn{}, fmt.Errorf("%w: a delegate is another active person", ErrInvalid)
		}
		if _, _, err := x.Rescope(ctx, id, SpaceKey(name), false); err != nil {
			return StandIn{}, fmt.Errorf("%w: the delegate isn't a member of %s", ErrInvalid, name)
		}
		si.Delegate, si.DelegateUser = email, id
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: "role:" + si.ID, State: "delegate",
		Reason: "delegate " + map[bool]string{true: "named", false: "ended"}[email != ""], Space: auditSpace(SpaceKey(name))}); err != nil {
		return StandIn{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return *si, x.Work.PutStandIn(ctx, *si)
}

// away says whether email's calendar shows them out of office now; false when the cell reads
// no calendar or it can't say.
func (x Stewards) away(ctx context.Context, email string) bool {
	if email == "" {
		return false
	}
	if x.PeopleSeen != nil && x.awayByHR(ctx, email, x.Now().UTC().Format(time.DateOnly)) { // SB-8902
		return true
	}
	if x.Away == nil {
		return false
	}
	ok, err := x.Away(ctx, email, x.Now().UTC())
	return err == nil && ok
}

// delegateFor is the delegate who taps for act a's person now: named by them for its role,
// with them away; "" for none.
func (x Stewards) delegateFor(ctx context.Context, a AgentAct) (string, error) {
	if x.Work == nil || !x.away(ctx, a.Email) {
		return "", nil
	}
	cs, err := x.Work.StandIns(ctx, x.Agent.Tenant)
	if err != nil {
		return "", fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	for _, c := range cs {
		if c.ID == a.Space+"/"+a.Role && c.User == a.User && c.DelegateUser != "" {
			return c.DelegateUser, nil
		}
	}
	return "", nil
}

// DelegatedActs are the acts waiting for a tap whose person is away and named s (SB-8004).
func (x Stewards) DelegatedActs(ctx context.Context, s tenancy.Scope) ([]AgentAct, error) {
	out := []AgentAct{}
	if x.Work == nil {
		return out, nil
	}
	acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return nil, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	for _, a := range acts {
		if a.State != ActProposed || a.User == s.User() {
			continue
		}
		d, err := x.delegateFor(ctx, a)
		if err != nil {
			return nil, err
		}
		if d == s.User() {
			if a.ReliedOn, a.ReliedHidden, err = x.readerRelied(ctx, s, a.ReliedOn); err != nil {
				return nil, err
			}
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out, nil
}

// Briefing is GET /v1/spaces/NAME/roles/ROLE/briefing: a holder's first week in a role.
type Briefing struct {
	Space    string     `json:"space"`
	Role     string     `json:"role"`
	Agent    string     `json:"agent,omitempty"`
	Open     []string   `json:"open_items"`
	Coverage []string   `json:"coverage"`
	Pack     []PackLine `json:"documents"`
	Hidden   int        `json:"hidden"`
	People   []string   `json:"people"`
	Regrant  []string   `json:"grants_to_sign_again"`
	Acts     int        `json:"agent_acts"`
	// LastHolders are who held the role before, and Handover the documents they own that
	// the new holder can open now, newest first (SB-8105); HandoverHidden counts the rest.
	LastHolders    []string   `json:"last_holders"`
	Handover       []PackLine `json:"handover"`
	HandoverHidden int        `json:"handover_hidden"`
	Text           string     `json:"text"`
}

// RoleBriefing is role's briefing for s, one of its active holders (SB-8005).
func (x Stewards) RoleBriefing(ctx context.Context, s tenancy.Scope, name, role string) (Briefing, error) {
	m, _, found, err := x.roleMeta(ctx, name, role)
	if err != nil {
		return Briefing{}, err
	}
	if !found {
		return Briefing{}, ErrNotFound
	}
	if !x.isHolder(ctx, s, m) {
		return Briefing{}, fmt.Errorf("%w: a briefing is its holder's", ErrNotMember)
	}
	pack, err := x.Induction(ctx, s, name, role)
	if err != nil {
		return Briefing{}, err
	}
	b := Briefing{Space: name, Role: role, Agent: m.Agent, Open: []string{}, Coverage: []string{}, Pack: []PackLine{}, People: []string{}, Regrant: []string{}, Hidden: pack.Hidden,
		LastHolders: []string{}, Handover: []PackLine{}}
	if err := x.lastHandover(ctx, s, name, role, &b); err != nil { // SB-8105
		return Briefing{}, err
	}
	for _, l := range pack.Lines {
		switch l.Kind {
		case PackPerson:
			b.People = append(b.People, l.Title)
		case PackResponsibility, PackTerm:
		default:
			b.Pack = append(b.Pack, l)
		}
	}
	lines, err := x.coverage(ctx, name, m)
	if err != nil {
		return Briefing{}, err
	}
	for _, l := range lines {
		b.Coverage = append(b.Coverage, l.Text+": "+l.Covered)
	}
	if x.Work != nil {
		items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, name)
		if err != nil {
			return Briefing{}, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
		}
		for _, w := range items {
			if w.Role == role && w.Open() {
				b.Open = append(b.Open, w.ID+": "+w.Title)
			}
		}
		gs, err := x.Work.Grants(ctx, x.Agent.Tenant)
		if err != nil {
			return Briefing{}, fmt.Errorf("%w: grants: %v", ErrUnavailable, err)
		}
		now := x.Now().UTC()
		for _, g := range gs {
			if g.Space == name && g.Role == role && g.SignedBy != s.User() && g.Withdrawn == nil && g.Expires.After(now) {
				b.Regrant = append(b.Regrant, g.Action)
			}
		}
		acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
		if err != nil {
			return Briefing{}, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
		}
		for _, a := range acts {
			if a.Space == name && a.Role == role {
				b.Acts++
			}
		}
	}
	sort.Strings(b.Open)
	b.Regrant = uniq(b.Regrant)
	b.Text = briefingText(b)
	return b, nil
}

// briefingText is a briefing as a note's text.
func briefingText(b Briefing) string {
	var t strings.Builder
	fmt.Fprintf(&t, "# Your first week as %s in %s\n\nPut together by code from what the brain holds about the role, as you may see it.\n\n", b.Role, b.Space)
	list := func(head string, xs []string) {
		if len(xs) == 0 {
			return
		}
		t.WriteString("## " + head + "\n\n")
		for _, x := range xs {
			t.WriteString("- " + x + "\n")
		}
		t.WriteString("\n")
	}
	list("Open items", b.Open)
	list("What the role does, and who does it", b.Coverage)
	docs := make([]string, 0, len(b.Pack))
	for _, l := range b.Pack {
		docs = append(docs, l.Kind+": "+l.Title)
	}
	list("Documents to read", docs)
	list("People", b.People)
	if len(b.LastHolders) > 0 { // SB-8105
		hand := make([]string, 0, len(b.Handover))
		for _, l := range b.Handover {
			hand = append(hand, l.Title)
		}
		list("From "+strings.Join(b.LastHolders, ", ")+", who held the role before you: documents they own", hand)
		if b.HandoverHidden > 0 {
			fmt.Fprintf(&t, "%d more of their documents are ones you can't open.\n\n", b.HandoverHidden)
		}
		t.WriteString("If they are still here, they can write you a handover brief from the Handover tab.\n\n")
	}
	list("Grants to sign again (a grant covers only its signer)", b.Regrant)
	if b.Agent != "" {
		fmt.Fprintf(&t, "%s has acted %d times for this role; its record has each act.\n", b.Agent, b.Acts)
	}
	return t.String()
}

// draftBriefing puts a holder's briefing in their own queue when they let the role's agent
// work as them for the first time (SB-8005).
func (x Stewards) draftBriefing(ctx context.Context, s tenancy.Scope, name, role string) error {
	queue, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, PersonKey(s.User()))
	if err != nil {
		return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	title := firstLine("Your first week as " + role + " in " + name)
	for _, q := range queue {
		if q.Question == title {
			return nil
		}
	}
	b, err := x.RoleBriefing(ctx, s, name, role)
	if err != nil {
		return err
	}
	q := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: PersonKey(s.User()), At: x.Now().UTC(), Question: title,
		Thread: &SavedThread{Text: b.Text, Kind: DraftBriefing}}
	if err := x.Store.PutStewardQuestion(ctx, q); err != nil {
		return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	return nil
}

// DraftBriefing is a holder's first-week briefing, in their own queue (SB-8005).
const DraftBriefing = "briefing"

// AwayFrom says whether a calendar's events show their owner out of office at now (SB-8004).
func AwayFrom(evs []ports.CalendarEvent, now time.Time) bool {
	for _, e := range evs {
		if e.OutOfOffice && !e.Start.After(now) && (e.End.IsZero() || e.End.After(now)) {
			return true
		}
	}
	return false
}
