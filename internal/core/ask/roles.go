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
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// Roles (sb-departments(7), Who does what; SB-6701 to SB-6707): a document with type: role
// names a seat in a space (payroll-owner), who holds it now, the role it reports to and,
// in its body, what it is responsible for. Work can be sent to a role, not a name: a
// question to a role, a metric's or a procedure step's owner, resolved to the role's
// active holders when it is needed, so it follows the role when its holders change. A role
// with no active holder is vacant, and its work goes to the space's stewards.

var (
	roleNameRe  = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)
	agentNameRe = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)
)

// RoleMeta is what a role's front matter says.
type RoleMeta struct {
	Name, ReportsTo string
	Holders         []string // emails, lower case
	// Agent is the head the role names (SB-7203), and AnswerWithin its answer_within in
	// working days, 0 for the default (SB-7205).
	Agent        string
	AnswerWithin int
}

// ParseRole reads a role's front matter: its name (name:, else the document's file name),
// holders (a comma separated list of emails) and reports_to; ok false for a document that
// isn't a role or whose name isn't 1 to 40 lower case letters, digits and dashes.
func ParseRole(text, sourceID string) (RoleMeta, bool) {
	fm := frontMatter(text)
	if !strings.EqualFold(fm["type"], RecordRole) {
		return RoleMeta{}, false
	}
	name := strings.ToLower(strings.TrimSpace(fm["name"]))
	if name == "" {
		base := sourceID[strings.LastIndex(sourceID, "/")+1:]
		name = strings.ToLower(strings.TrimSuffix(base, ".md"))
	}
	if !roleNameRe.MatchString(name) {
		return RoleMeta{}, false
	}
	r := RoleMeta{Name: name, ReportsTo: strings.ToLower(strings.TrimSpace(fm["reports_to"])), Agent: strings.ToLower(strings.TrimSpace(fm["agent"]))}
	if n, err := strconv.Atoi(strings.TrimSpace(fm["answer_within"])); err == nil && n > 0 && n <= 30 {
		r.AnswerWithin = n
	}
	if !agentNameRe.MatchString(r.Agent) {
		r.Agent = ""
	}
	for _, h := range listOf(fm["holders"]) {
		r.Holders = append(r.Holders, strings.ToLower(h))
	}
	return r, true
}

// RoleView is one role on the chart, as a member sees it.
type RoleView struct {
	Cite      string `json:"cite"`
	Name      string `json:"name"`
	Title     string `json:"title"`
	URL       string `json:"url,omitempty"`
	Space     string `json:"space"`
	ReportsTo string `json:"reports_to,omitempty"`
	// Holders are its holders who are active people now; Unknown counts the ones the
	// directory doesn't know, never named (LAW-12). Vacant is no active holder.
	Holders []string `json:"holders"`
	Unknown int      `json:"unknown,omitempty"`
	Vacant  bool     `json:"vacant,omitempty"`
	// Responsibilities are the body's list items, when the member can open it whole.
	Responsibilities []string `json:"responsibilities,omitempty"`
	// Under are the roles that report to it, nested.
	Under []RoleView `json:"under,omitempty"`
	// Agent is the role's agent, marked as AI (SB-7506).
	Agent *RoleAgent `json:"agent,omitempty"`
}

// RolesResponse is GET /v1/spaces/NAME/roles.
type RolesResponse struct {
	Space  string     `json:"space"`
	Roles  []RoleView `json:"roles"`
	Hidden int        `json:"hidden"`
	Vacant int        `json:"vacant"`
}

var listItemRe = regexp.MustCompile(`(?m)^\s*(?:[-*•]|\d+[.)])\s+(.+)$`)

// Roles are space name's roles and its teams' the person is a member of, as an
// accountability chart: each under the role it reports to (SB-6701).
func (x Stewards) Roles(ctx context.Context, s tenancy.Scope, name string) (RolesResponse, error) {
	recs, hidden, err := x.records(ctx, s, name, RecordRole, true)
	if err != nil {
		return RolesResponse{}, err
	}
	out := RolesResponse{Space: name, Roles: []RoleView{}, Hidden: hidden}
	var flat []RoleView
	steward := map[string]bool{}
	for _, r := range recs {
		if _, seen := steward[r.space]; !seen {
			_, _, notSteward := x.steward(ctx, s, r.space)
			steward[r.space] = notSteward == nil
		}
	}
	for _, r := range recs {
		m, ok := ParseRole(r.c.Text, r.c.SourceID)
		if !ok {
			out.Hidden++
			continue
		}
		res := x.Agent.result(ctx, nil, r.c)
		v := RoleView{Cite: r.c.Cite, Name: m.Name, Title: res.Title, URL: res.URL, Space: r.space, ReportsTo: m.ReportsTo, Holders: []string{}}
		if v.Title == "" {
			v.Title = m.Name
		}
		active, unknown, err := x.activeHolders(ctx, m.Holders)
		if err != nil {
			return out, err
		}
		v.Holders, v.Unknown, v.Vacant = active, unknown, len(active) == 0
		if v.Vacant {
			out.Vacant++
		}
		if text, whole, err := x.Agent.wholeDoc(ctx, s, r.c); err != nil {
			return out, err
		} else if whole {
			for i, rr := range Responsibilities(text) { // SB-7502: without their marks
				if i == 20 {
					break
				}
				v.Responsibilities = append(v.Responsibilities, rr.Text)
			}
		}
		if v.Agent, err = x.roleAgent(ctx, r.space, m, steward[r.space]); err != nil {
			return out, err
		}
		flat = append(flat, v)
	}
	out.Roles = nestRoles(flat)
	return out, nil
}

// activeHolders are the holders who are one active person now, and how many aren't.
func (x Stewards) activeHolders(ctx context.Context, holders []string) ([]string, int, error) {
	active := []string{}
	unknown := 0
	for _, h := range holders {
		if x.Owner == nil {
			unknown++
			continue
		}
		_, ok, err := x.Owner(ctx, h)
		if err != nil {
			return nil, 0, fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
		}
		if ok {
			active = append(active, h)
		} else {
			unknown++
		}
	}
	return active, unknown, nil
}

// nestRoles puts each role under the visible role it reports to, at most 4 deep.
func nestRoles(flat []RoleView) []RoleView {
	sort.SliceStable(flat, func(i, j int) bool { return flat[i].Name < flat[j].Name })
	by := map[string]int{}
	for i, r := range flat {
		if _, ok := by[r.Name]; !ok {
			by[r.Name] = i
		}
	}
	children := map[string][]int{}
	var tops []int
	for i, r := range flat {
		if p, ok := by[r.ReportsTo]; ok && r.ReportsTo != r.Name && flat[p].ReportsTo != r.Name {
			children[r.ReportsTo] = append(children[r.ReportsTo], i)
		} else {
			tops = append(tops, i)
		}
	}
	var build func(i, depth int) RoleView
	build = func(i, depth int) RoleView {
		v := flat[i]
		if depth < 4 {
			for _, c := range children[v.Name] {
				v.Under = append(v.Under, build(c, depth+1))
			}
		}
		return v
	}
	out := []RoleView{}
	for _, i := range tops {
		out = append(out, build(i, 0))
	}
	return out
}

// RoleHolders are role's active holders in space name now, by email, and whether the space
// has such a role at all; nothing here is shown, only routed (SB-6702).
func (x Stewards) RoleHolders(ctx context.Context, name, role string) ([]string, bool, error) {
	cand, err := x.candidates(ctx, []string{name}, RecordRole)
	if err != nil {
		return nil, false, err
	}
	for _, r := range cand {
		m, ok := ParseRole(r.c.Text, r.c.SourceID)
		if !ok || m.Name != role {
			continue
		}
		active, _, err := x.activeHolders(ctx, m.Holders)
		return active, true, err
	}
	return nil, false, nil
}

// RoleOf is the role an owner field names: "role:NAME", or "" for a person.
func RoleOf(owner string) string {
	if r, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(owner)), "role:"); ok && roleNameRe.MatchString(r) {
		return r
	}
	return ""
}

// RoleRef marks a steward question as sent to a role of its space (SB-6702).
type RoleRef struct {
	Name string `json:"name"`
}

// AskRole sends a member's question to role in space name: it waits in the space's queue,
// where its stewards see it, and its holders see it in their own list for as long as they
// hold the role. A role the member can't open can't be asked.
func (x Stewards) AskRole(ctx context.Context, s tenancy.Scope, name, role, text string, cites []string) (StewardQuestion, error) {
	q, err := question(s, x.Agent.Tenant, text)
	if err != nil {
		return StewardQuestion{}, err
	}
	roles, err := x.Roles(ctx, s, name)
	if err != nil {
		return StewardQuestion{}, err
	}
	if !hasRole(roles.Roles, name, role) {
		return StewardQuestion{}, fmt.Errorf("%w: space %s has no role %q you can open", ErrInvalid, name, role)
	}
	shared, err := x.shared(ctx, s, cites)
	if err != nil {
		return StewardQuestion{}, err
	}
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: q, Space: SpaceKey(name), At: x.Now().UTC(),
		Role: &RoleRef{Name: role}, Shared: shared}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: sq.ID, State: "asked",
		PayloadSHA256: hashOf(q), Reason: "question to role " + role, Space: name}); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	return sq, nil
}

func hasRole(rs []RoleView, space, role string) bool {
	for _, r := range rs {
		if (r.Name == role && r.Space == space) || hasRole(r.Under, space, role) {
			return true
		}
	}
	return false
}

// MyRole is a role the person holds, with the open questions sent to it.
type MyRole struct {
	Space     string        `json:"space"`
	Name      string        `json:"name"`
	Questions []StewardItem `json:"questions"`
	// Duties are the procedures drafted for its undocumented duties that its holder may
	// edit and publish themselves (SB-8107).
	Duties []DutyDraft `json:"duties"`
}

// DutyDraft is a duty's procedure draft as its holder sees it.
type DutyDraft struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

// MyRoles are the roles the person holds now in the spaces they are a member of, with the
// questions sent to each that are still open (SB-6702).
func (x Stewards) MyRoles(ctx context.Context, s tenancy.Scope) ([]MyRole, error) {
	if err := s.Check(); err != nil || s.Tenant() != x.Agent.Tenant {
		return nil, ErrNotMember
	}
	spaces, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	me := x.emailSet(ctx, s.User())
	out := []MyRole{}
	for _, name := range spaces {
		if x.member(ctx, s, name) != nil {
			continue
		}
		cand, err := x.candidates(ctx, []string{name}, RecordRole)
		if err != nil {
			return nil, err
		}
		var qs []StewardQuestion
		for _, r := range cand {
			m, ok := ParseRole(r.c.Text, r.c.SourceID)
			if !ok || !anyIn(m.Holders, me) {
				continue
			}
			if qs == nil {
				if qs, err = x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name)); err != nil {
					return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
				}
			}
			mr := MyRole{Space: name, Name: m.Name, Questions: []StewardItem{}, Duties: []DutyDraft{}}
			for _, q := range qs {
				if q.Role != nil && q.Role.Name == m.Name && q.Reply == nil {
					mr.Questions = append(mr.Questions, StewardItem{ID: q.ID, Question: q.Question, At: q.At, State: "open", Role: q.Role})
				}
				if strings.HasPrefix(q.Question, "Procedure for "+m.Name+": ") && x.dutyHolderOf(ctx, s, q) && (q.Reply == nil || q.Reply.Note == "") {
					text := q.Thread.Text
					if q.Reply != nil {
						text = q.Reply.Text
					}
					mr.Duties = append(mr.Duties, DutyDraft{ID: q.ID, Title: q.Question, Text: text})
				}
			}
			out = append(out, mr)
		}
	}
	return out, nil
}

func anyIn(xs []string, set map[string]bool) bool {
	for _, x := range xs {
		if set[x] {
			return true
		}
	}
	return false
}

// ReplyAsRole is a holder of the role a question was sent to replying to it, with cites
// they can open now; audited. Only someone who holds the role now may.
func (x Stewards) ReplyAsRole(ctx context.Context, s tenancy.Scope, name, id, text string, cites []string) (StewardQuestion, error) {
	if err := x.member(ctx, s, name); err != nil {
		return StewardQuestion{}, err
	}
	q, err := x.question(ctx, name, id)
	if err != nil {
		return StewardQuestion{}, err
	}
	if q.Role == nil {
		return StewardQuestion{}, ErrNotSteward
	}
	holders, _, err := x.RoleHolders(ctx, name, q.Role.Name)
	if err != nil {
		return StewardQuestion{}, err
	}
	if !anyIn(holders, x.emailSet(ctx, s.User())) {
		return StewardQuestion{}, ErrNotSteward
	}
	text = strings.TrimSpace(text)
	if text == "" || len([]rune(text)) > MaxReply || len(cites) > MaxReplyCites {
		return StewardQuestion{}, fmt.Errorf("%w: a reply of 1 to %d characters and at most %d cites", ErrInvalid, MaxReply, MaxReplyCites)
	}
	open, _, err := x.Agent.CheckCites(ctx, s, cites)
	if err != nil {
		return StewardQuestion{}, err
	}
	kept := []string{}
	for _, c := range open {
		kept = append(kept, c.Cite)
	}
	now := x.Now().UTC()
	out, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(q *StewardQuestion) error {
		if q.Reply != nil {
			return fmt.Errorf("%w: it has a reply already", ErrInvalid)
		}
		q.Reply = &StewardReply{By: s.User(), Text: text, Cites: kept, At: now}
		return nil
	})
	if err != nil {
		return StewardQuestion{}, err
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: id, State: "answered",
		PayloadSHA256: hashOf(text), Reason: "reply as role " + q.Role.Name, Space: name}); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return out, nil
}

// RoleHandover marks a steward offer to move a role's open work to its new holders (SB-6705).
type RoleHandover struct {
	Role string    `json:"role"`
	From []string  `json:"from"` // the holders who left the role, by email
	To   []string  `json:"to"`
	At   time.Time `json:"at"`
	// Moved is when a steward moved the open items, and how many.
	Moved      *time.Time `json:"moved,omitempty"`
	MovedCount int        `json:"moved_count,omitempty"`
}

// MoveRoleWork is a steward of space name moving the open action items (procedure steps)
// of the handover id from the role's old holders to its first new holder; audited.
func (x Stewards) MoveRoleWork(ctx context.Context, s tenancy.Scope, name, id string) (StewardQuestion, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return StewardQuestion{}, err
	}
	q, err := x.question(ctx, name, id)
	if err != nil {
		return StewardQuestion{}, err
	}
	if q.Handover == nil || q.Handover.Moved != nil || len(q.Handover.To) == 0 || x.Actions == nil || x.Owner == nil {
		return StewardQuestion{}, fmt.Errorf("%w: nothing to move", ErrInvalid)
	}
	to := q.Handover.To[0]
	toID, ok, err := x.Owner(ctx, to)
	if err != nil || !ok {
		return StewardQuestion{}, fmt.Errorf("%w: the new holder isn't one active person", ErrInvalid)
	}
	as, err := x.Actions.ActionsIn(ctx, x.Agent.Tenant, name)
	if err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: actions: %v", ErrUnavailable, err)
	}
	from := map[string]bool{}
	for _, f := range q.Handover.From {
		from[f] = true
	}
	n := 0
	for _, a := range as {
		if a.DoneAt != nil || a.Role != q.Handover.Role || !from[strings.ToLower(a.Email)] {
			continue
		}
		a.Owner, a.Email, a.User = to, to, toID
		if err := x.Actions.PutAction(ctx, a); err != nil {
			return StewardQuestion{}, fmt.Errorf("%w: actions: %v", ErrUnavailable, err)
		}
		n++
	}
	now := x.Now().UTC()
	out, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(q *StewardQuestion) error {
		q.Handover.Moved, q.Handover.MovedCount = &now, n
		q.Reply = &StewardReply{By: s.User(), Text: fmt.Sprintf("Moved %d open items to %s.", n, to), Cites: []string{}, At: now}
		return nil
	})
	if err != nil {
		return StewardQuestion{}, err
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: id, State: "moved",
		Reason: fmt.Sprintf("role %s: %d open items to its new holder", q.Handover.Role, n), Space: name}); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return out, nil
}

// roleChunk is a role's latest first chunk in space name, by role name.
func (x Stewards) roleChunk(ctx context.Context, name, role string) (ports.Chunk, bool, error) {
	cand, err := x.candidates(ctx, []string{name}, RecordRole)
	if err != nil {
		return ports.Chunk{}, false, err
	}
	for _, r := range cand {
		if m, ok := ParseRole(r.c.Text, r.c.SourceID); ok && m.Name == role {
			return r.c, true, nil
		}
	}
	return ports.Chunk{}, false, nil
}
