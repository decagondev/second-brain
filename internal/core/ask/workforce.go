package ask

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// One workforce (sb-agents(7), One workforce; SB-8901 to SB-8906).
//
// The HR system (read-only) is read each day for its employees' title, department, manager,
// hire date and end date, and who is away in the next 30 days (dates only). Changes become
// proposals a steward confirms (SB-8901); time off moves cover and promises like a calendar's
// out of office (SB-8902). Code finds the duties whose knowledge rests on one person
// (SB-8903), puts every seat, person or agent, in one plan (SB-8904), gives a new holder a
// path to learn the role whose progress stays in their own browser (SB-8905) and drafts a
// hiring kit from the role with no candidate data (SB-8906). Pay, reasons, the kind of leave
// and personal fields are never read, and no number ranks a person (LAW-44).

// HRISKind is the HR system's connector kind.
const HRISKind = "hris"

// The kinds of a people change.
const (
	ChangeJoiner = "joiner"
	ChangeMover  = "mover"
	ChangeLeaver = "leaver"
)

// Workforce limits.
const (
	JoinerDays    = 30 // a hire date this many days back or later is a joiner
	CoverAheadDay = 7  // a role nobody covers is flagged this many days ahead
)

// PersonFacts are what the HR system says of one employee: nothing else is kept.
type PersonFacts struct {
	Email      string `json:"email"`
	Title      string `json:"title,omitempty"`
	Department string `json:"department,omitempty"`
	Manager    string `json:"manager,omitempty"`
	Start      string `json:"start,omitempty"`
	End        string `json:"end,omitempty"`
}

// ParsePerson reads an employee record's text: its declared fields, one "name: value" line each.
func ParsePerson(text string) (PersonFacts, bool) {
	f := fieldsOf(text)
	e := strings.ToLower(strings.TrimSpace(f["workEmail"]))
	if e == "" {
		return PersonFacts{}, false
	}
	return PersonFacts{Email: e, Title: f["jobTitle"], Department: f["department"], Manager: f["supervisor"],
		Start: f["hireDate"], End: f["terminationDate"]}, true
}

// PeopleSeen keeps the HR facts last seen, so a change is proposed once (SB-8901).
type PeopleSeen interface {
	Seen(ctx context.Context) (map[string]PersonFacts, error)
	SetSeen(ctx context.Context, m map[string]PersonFacts) error
}

// RoleAt is one role in one space.
type RoleAt struct {
	Space string `json:"space"`
	Role  string `json:"role"`
}

// PeopleChange is a change in the HR system proposed to a space's stewards (SB-8901).
type PeopleChange struct {
	Email     string     `json:"email"`
	Kind      string     `json:"kind"`
	From      string     `json:"from,omitempty"`
	To        string     `json:"to,omitempty"`
	Date      string     `json:"date,omitempty"`
	Roles     []RoleAt   `json:"roles"`
	Proposals []string   `json:"proposals"`
	State     string     `json:"state,omitempty"` // "", confirmed or declined
	By        string     `json:"by,omitempty"`
	Ended     *time.Time `json:"ended,omitempty"` // a leaver's delegations and grants ended
}

// DetectChanges are the changes between what was seen and what the HR system says now
// (pure): a joiner hired in the last JoinerDays or later, a mover whose title, department or
// manager changed, a leaver whose end date appeared.
func DetectChanges(prev, now map[string]PersonFacts, today time.Time) []PeopleChange {
	var out []PeopleChange
	for _, e := range keysOf(now) {
		n := now[e]
		p, seen := prev[e]
		switch {
		case !seen:
			if d, err := time.Parse(time.DateOnly, n.Start); err == nil && !d.Before(today.AddDate(0, 0, -JoinerDays)) {
				out = append(out, PeopleChange{Email: e, Kind: ChangeJoiner, To: strings.TrimSpace(n.Title + ", " + n.Department), Date: n.Start})
			}
		case p.End == "" && n.End != "":
			out = append(out, PeopleChange{Email: e, Kind: ChangeLeaver, Date: n.End})
		case p.Title != n.Title || p.Department != n.Department || p.Manager != n.Manager:
			out = append(out, PeopleChange{Email: e, Kind: ChangeMover, From: strings.TrimSpace(p.Title + ", " + p.Department), To: strings.TrimSpace(n.Title + ", " + n.Department),
				Date: today.Format(time.DateOnly)})
		}
	}
	return out
}

// hrisDocs are the HR system's documents, first chunk and text by key, from every space.
func (x Stewards) hrisDocs(ctx context.Context) (map[string]ports.Chunk, map[string]string, error) {
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, nil, err
	}
	first, texts := map[string]ports.Chunk{}, map[string]string{}
	for _, n := range names {
		f, t, err := x.spaceDocs(ctx, n, time.Time{})
		if err != nil {
			return nil, nil, err
		}
		for k, c := range f {
			if c.Kind == HRISKind {
				first[k], texts[k] = c, t[k]
			}
		}
	}
	return first, texts, nil
}

// rolesHeldBy are the roles email holds, in every space.
func (x Stewards) rolesHeldBy(ctx context.Context, email string) ([]RoleAt, error) {
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	var out []RoleAt
	for _, n := range names {
		cand, err := x.candidates(ctx, []string{n}, RecordRole)
		if err != nil {
			return nil, err
		}
		for _, r := range cand {
			if m, ok := ParseRole(r.c.Text, r.c.SourceID); ok && contains(m.Holders, email) {
				out = append(out, RoleAt{Space: n, Role: m.Name})
			}
		}
	}
	return out, nil
}

// bestRole is the role in any space whose text shares the most words with title.
func (x Stewards) bestRole(ctx context.Context, title string) (RoleAt, bool, error) {
	names, err := x.spaceNames(ctx)
	if err != nil {
		return RoleAt{}, false, err
	}
	var best RoleAt
	score := 0.0
	for _, n := range names {
		cand, err := x.candidates(ctx, []string{n}, RecordRole)
		if err != nil {
			return RoleAt{}, false, err
		}
		for _, r := range cand {
			m, ok := ParseRole(r.c.Text, r.c.SourceID)
			if !ok {
				continue
			}
			if sc := wordShare(title, m.Name+" "+r.c.Text); sc > score {
				best, score = RoleAt{Space: n, Role: m.Name}, sc
			}
		}
	}
	return best, score > 0, nil
}

// PeopleChanges is the business tick's part for SB-8901: each change the HR system shows
// is proposed to the stewards of the spaces it touches, once. The first read only records
// what it sees.
func (x Stewards) PeopleChanges(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	if x.PeopleSeen == nil {
		return nil, nil
	}
	first, texts, err := x.hrisDocs(ctx)
	if err != nil {
		return nil, err
	}
	cur := map[string]PersonFacts{}
	for k, c := range first {
		if strings.HasPrefix(strings.TrimPrefix(c.SourceID, "/"), "employees/") {
			if p, ok := ParsePerson(texts[k]); ok {
				cur[p.Email] = p
			}
		}
	}
	if len(cur) == 0 {
		return nil, nil
	}
	prev, err := x.PeopleSeen.Seen(ctx)
	if err != nil {
		return nil, err
	}
	var out []WorkNotice
	if len(prev) > 0 {
		for _, ch := range DetectChanges(prev, cur, now.UTC()) {
			ns, err := x.proposeChange(ctx, ch, cur[ch.Email], now)
			if err != nil {
				return nil, err
			}
			out = append(out, ns...)
		}
	}
	if err := x.PeopleSeen.SetSeen(ctx, cur); err != nil {
		return nil, err
	}
	ended, err := x.endLeavers(ctx, now)
	if err != nil {
		return nil, err
	}
	return append(out, ended...), nil
}

// proposeChange puts change ch in the queue of each space it touches, with what to do.
func (x Stewards) proposeChange(ctx context.Context, ch PeopleChange, p PersonFacts, now time.Time) ([]WorkNotice, error) {
	held, err := x.rolesHeldBy(ctx, ch.Email)
	if err != nil {
		return nil, err
	}
	ch.Roles = append([]RoleAt{}, held...)
	switch ch.Kind {
	case ChangeJoiner:
		if r, ok, err := x.bestRole(ctx, p.Title); err != nil {
			return nil, err
		} else if ok {
			ch.Roles = append(ch.Roles, r)
			ch.Proposals = append(ch.Proposals, fmt.Sprintf("add %s to the holders of %s in %s; their first week's briefing follows", ch.Email, r.Role, r.Space))
		}
	case ChangeMover:
		for _, r := range held {
			ch.Proposals = append(ch.Proposals, fmt.Sprintf("name the next holder of %s in %s, and ask %s for a handover brief", r.Role, r.Space, ch.Email))
		}
		if r, ok, err := x.bestRole(ctx, p.Title); err != nil {
			return nil, err
		} else if ok && !containsRole(held, r) {
			ch.Roles = append(ch.Roles, r)
			ch.Proposals = append(ch.Proposals, fmt.Sprintf("add %s to the holders of %s in %s", ch.Email, r.Role, r.Space))
		}
	case ChangeLeaver:
		for _, r := range held {
			ch.Proposals = append(ch.Proposals, fmt.Sprintf("capture what only %s knows of %s in %s before %s", ch.Email, r.Role, r.Space, ch.Date))
		}
		ch.Proposals = append(ch.Proposals, "end their delegations and grants on "+ch.Date)
	}
	spaces := map[string]bool{}
	for _, r := range ch.Roles {
		spaces[r.Space] = true
	}
	var out []WorkNotice
	for _, name := range keysOf(spaces) {
		c := ch
		sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: "hris", Space: SpaceKey(name), At: now.UTC(),
			Question: firstLine("HR change: " + ch.Email + " is a " + ch.Kind), PeopleChange: &c}
		if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
			return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		to, err := x.stewardUsers(ctx, name)
		if err != nil {
			return nil, err
		}
		out = append(out, WorkNotice{To: to, Key: "people/" + name + "/" + sq.ID, Text: "An HR change in " + name + " has proposals to confirm."})
	}
	return out, nil
}

func containsRole(rs []RoleAt, r RoleAt) bool {
	for _, x := range rs {
		if x == r {
			return true
		}
	}
	return false
}

// ChangeDecision is POST /v1/spaces/NAME/people-changes/ID.
type ChangeDecision struct {
	Confirm bool `json:"confirm"`
}

// DecideChange is a steward confirming or declining a people change (SB-8901). Confirming a
// leaver's change asks them for what only they know of each role they hold, now, and ends
// their delegations and grants on their last day; a holder change is made in the role's own
// document, which the cell only reads.
func (x Stewards) DecideChange(ctx context.Context, s tenancy.Scope, name, id string, d ChangeDecision) (PeopleChange, error) {
	if !x.isSteward(ctx, s, name) {
		return PeopleChange{}, fmt.Errorf("%w: only the space's stewards decide it", ErrNotSteward)
	}
	q, ok, err := x.Store.GetStewardQuestion(ctx, x.Agent.Tenant, id)
	if err != nil {
		return PeopleChange{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if !ok || q.PeopleChange == nil || q.Space != SpaceKey(name) {
		return PeopleChange{}, ErrNotFound
	}
	if q.PeopleChange.State != "" {
		return PeopleChange{}, fmt.Errorf("%w: it was %s already", ErrInvalid, q.PeopleChange.State)
	}
	state := map[bool]string{true: "confirmed", false: "declined"}[d.Confirm]
	now := x.Now().UTC()
	u, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(u *StewardQuestion) error {
		u.PeopleChange.State, u.PeopleChange.By = state, s.User()
		u.Reply = &StewardReply{By: s.User(), Text: state, Cites: []string{}, At: now}
		return nil
	})
	if err != nil {
		return PeopleChange{}, err
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: id, State: "people_" + state,
		Reason: "HR change " + u.PeopleChange.Kind, Space: auditSpace(SpaceKey(name))}); err != nil {
		return PeopleChange{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if d.Confirm && u.PeopleChange.Kind == ChangeLeaver && x.ScopeOf != nil {
		if ls, ok, err := x.ScopeOf(ctx, u.PeopleChange.Email); err == nil && ok {
			for _, r := range u.PeopleChange.Roles {
				if r.Space == name {
					if err := x.draftCapture(ctx, ls, r.Space, r.Role, u.PeopleChange.Email); err != nil {
						return PeopleChange{}, err
					}
				}
			}
		}
	}
	return *u.PeopleChange, nil
}

// endLeavers ends the delegations and grants of confirmed leavers whose last day has come
// (SB-8901, LAW-12): grants they signed are withdrawn and their delegations cleared.
func (x Stewards) endLeavers(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	if x.Work == nil {
		return nil, nil
	}
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	today := now.UTC().Format(time.DateOnly)
	var out []WorkNotice
	for _, name := range names {
		qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
		if err != nil {
			return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		for _, q := range qs {
			pc := q.PeopleChange
			if pc == nil || pc.Kind != ChangeLeaver || pc.State != "confirmed" || pc.Ended != nil || pc.Date == "" || pc.Date > today {
				continue
			}
			n, err := x.endFor(ctx, pc.Email, now)
			if err != nil {
				return nil, err
			}
			t := now.UTC()
			if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, q.ID, func(u *StewardQuestion) error {
				u.PeopleChange.Ended = &t
				return nil
			}); err != nil {
				return nil, err
			}
			to, err := x.stewardUsers(ctx, name)
			if err != nil {
				return nil, err
			}
			out = append(out, WorkNotice{To: to, Key: "people-ended/" + q.ID, Text: fmt.Sprintf("A leaver's last day came: %d grants and delegations ended.", n)})
		}
	}
	return out, nil
}

// endFor withdraws the grants email's user signed and clears delegations naming them.
func (x Stewards) endFor(ctx context.Context, email string, now time.Time) (int, error) {
	ids := []string{}
	if x.Owner != nil {
		if id, ok, err := x.Owner(ctx, email); err == nil && ok {
			ids = append(ids, id)
		}
	}
	gs, err := x.Work.Grants(ctx, x.Agent.Tenant)
	if err != nil {
		return 0, fmt.Errorf("%w: grants: %v", ErrUnavailable, err)
	}
	n := 0
	t := now.UTC()
	for _, g := range gs {
		if g.Withdrawn == nil && (contains(ids, g.SignedBy) || contains(ids, g.CosignedBy)) {
			g.Withdrawn = &t
			if err := x.Work.PutGrant(ctx, g); err != nil {
				return n, err
			}
			n++
		}
	}
	sis, err := x.Work.StandIns(ctx, x.Agent.Tenant)
	if err != nil {
		return n, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	for _, si := range sis {
		if strings.EqualFold(si.Delegate, email) || contains(ids, si.DelegateUser) {
			si.DelegateUser, si.Delegate = "", ""
			if err := x.Work.PutStandIn(ctx, si); err != nil {
				return n, err
			}
			n++
		}
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: "hris", Kind: "approval", Subject: "leaver", State: "ended",
		Reason: fmt.Sprintf("%d grants and delegations ended on a last day", n)}); err != nil {
		return n, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return n, nil
}

var timeOffRe = regexp.MustCompile(`(?m)^Away: (\S+) from (\d{4}-\d{2}-\d{2}) to (\d{4}-\d{2}-\d{2})$`)

// AwaySpan is one stretch of time off.
type AwaySpan struct{ Start, End string }

// TimeOffOf reads the HR system's who-is-away text, by email (pure).
func TimeOffOf(text string) map[string][]AwaySpan {
	out := map[string][]AwaySpan{}
	for _, m := range timeOffRe.FindAllStringSubmatch(text, -1) {
		out[strings.ToLower(m[1])] = append(out[strings.ToLower(m[1])], AwaySpan{Start: m[2], End: m[3]})
	}
	return out
}

// timeOff is who the HR system says is away, by email.
func (x Stewards) timeOff(ctx context.Context) map[string][]AwaySpan {
	first, texts, err := x.hrisDocs(ctx)
	if err != nil {
		return nil
	}
	for k, c := range first {
		if strings.TrimPrefix(c.SourceID, "/") == "timeoff" {
			return TimeOffOf(texts[k])
		}
	}
	return nil
}

// awayByHR says whether the HR system has email away on day (YYYY-MM-DD) (SB-8902).
func (x Stewards) awayByHR(ctx context.Context, email, day string) bool {
	for _, sp := range x.timeOff(ctx)[strings.ToLower(email)] {
		if sp.Start <= day && day <= sp.End {
			return true
		}
	}
	return false
}

// CoverAhead is the business tick's part for SB-8902: a role whose only active holder is
// away in the next CoverAheadDay days, with no delegate and no working agent, is told to the
// holders of the role it reports to (else its stewards), once per stretch.
func (x Stewards) CoverAhead(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	off := x.timeOff(ctx)
	if len(off) == 0 || x.Work == nil {
		return nil, nil
	}
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	sis, err := x.Work.StandIns(ctx, x.Agent.Tenant)
	if err != nil {
		return nil, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	today, ahead := now.UTC().Format(time.DateOnly), now.UTC().AddDate(0, 0, CoverAheadDay).Format(time.DateOnly)
	var out []WorkNotice
	for _, name := range names {
		cand, err := x.candidates(ctx, []string{name}, RecordRole)
		if err != nil {
			return nil, err
		}
		for _, r := range cand {
			m, ok := ParseRole(r.c.Text, r.c.SourceID)
			if !ok || m.Agent != "" {
				continue
			}
			active, _, err := x.activeHolders(ctx, m.Holders)
			if err != nil || len(active) != 1 {
				continue //nolint:nilerr // a directory that can't say flags nothing
			}
			delegate := false
			for _, si := range sis {
				delegate = delegate || (si.Space == name && si.Role == m.Name && si.DelegateUser != "")
			}
			if delegate {
				continue
			}
			for _, sp := range off[active[0]] {
				if sp.Start <= today || sp.Start > ahead {
					continue
				}
				to := []string{}
				if m.ReportsTo != "" {
					if hs, _, err := x.RoleHolders(ctx, name, m.ReportsTo); err == nil {
						to = x.usersOf(ctx, hs)
					}
				}
				if len(to) == 0 {
					if to, err = x.stewardUsers(ctx, name); err != nil {
						return nil, err
					}
				}
				out = append(out, WorkNotice{To: to, Key: "cover-ahead/" + name + "/" + m.Name + "/" + sp.Start,
					Text: fmt.Sprintf("%s in %s has nobody to cover from %s to %s: name a delegate.", m.Name, name, sp.Start, sp.End)})
			}
		}
	}
	return out, nil
}

// DutyRisk is one duty and whether its knowledge rests on the role's holders alone (SB-8903).
type DutyRisk struct {
	Duty  string `json:"duty"`
	Doc   string `json:"doc,omitempty"` // the document that best covers it, as its cite
	Rests bool   `json:"rests"`         // nothing written, or written and edited only by the holders
}

// RoleRisk is one role's duties and how many rest on its holders.
type RoleRisk struct {
	Role   string     `json:"role"`
	Duties int        `json:"duties"`
	Rests  int        `json:"rests"`
	Items  []DutyRisk `json:"items,omitempty"` // only for a holder of the role or a steward
	Flag   bool       `json:"flag"`            // half or more rest on the holders
	Advice []string   `json:"advice,omitempty"`
}

// KnowledgeRisk is GET /v1/spaces/NAME/knowledge-risk.
type KnowledgeRisk struct {
	Space  string     `json:"space"`
	Roles  []RoleRisk `json:"roles"`
	Method string     `json:"method"`
}

// RiskMethod says how knowledge resting on one person is found.
const RiskMethod = "Found by code: for each duty of each role, the document in the space whose words share the most with the duty. A duty rests on the role's holders when no document covers it, or the one that does is owned, asked for and edited only by them. A role is flagged when half or more of its duties rest. Counted by role; no person is ranked."

// RestsOnOne is space name's roles whose knowledge rests on their holders (SB-8903); a
// member sees counts, a role's holder and the stewards see its duties.
func (x Stewards) RestsOnOne(ctx context.Context, s tenancy.Scope, name string) (KnowledgeRisk, error) {
	if err := x.member(ctx, s, name); err != nil {
		return KnowledgeRisk{}, err
	}
	steward := x.isSteward(ctx, s, name)
	first, texts, err := x.spaceDocs(ctx, name, time.Time{})
	if err != nil {
		return KnowledgeRisk{}, err
	}
	cand, err := x.candidates(ctx, []string{name}, RecordRole)
	if err != nil {
		return KnowledgeRisk{}, err
	}
	me := strings.ToLower(x.emailOf(ctx, s.User()))
	v := KnowledgeRisk{Space: name, Roles: []RoleRisk{}, Method: RiskMethod}
	for _, r := range cand {
		m, ok := ParseRole(r.c.Text, r.c.SourceID)
		if !ok || len(m.Holders) == 0 {
			continue
		}
		rr := RoleRisk{Role: m.Name}
		var items []DutyRisk
		for _, d := range Responsibilities(r.c.Text) {
			best, score := "", 0.0
			for k, c := range first {
				if k == r.key || recordType(c) == RecordRole {
					continue
				}
				if sc := wordShare(d.Text, c.Title+" "+texts[k]); sc > score {
					best, score = k, sc
				}
			}
			dr := DutyRisk{Duty: d.Text, Rests: true}
			if best != "" && score >= 0.2 {
				c := first[best]
				dr.Doc = c.Cite
				others := false
				for _, who := range []string{c.Owner, c.AskedBy, c.EditedBy} {
					if who != "" && !contains(m.Holders, strings.ToLower(who)) {
						others = true
					}
				}
				dr.Rests = !others
			}
			items = append(items, dr)
			rr.Duties++
			if dr.Rests {
				rr.Rests++
			}
		}
		rr.Flag = rr.Duties > 0 && rr.Rests*2 >= rr.Duties
		if rr.Flag {
			rr.Advice = []string{"capture what the holder knows (POST /v1/me/capture)", "run the holder-leaves drill (POST /v1/spaces/" + name + "/drills/holder-leaves/run)"}
		}
		if steward || (me != "" && contains(m.Holders, me)) {
			rr.Items = items
		}
		v.Roles = append(v.Roles, rr)
	}
	sort.Slice(v.Roles, func(i, j int) bool { return v.Roles[i].Role < v.Roles[j].Role })
	return v, nil
}

// Seat is one role in the workforce plan (SB-8904): counts only.
type Seat struct {
	Role       string    `json:"role"`
	People     int       `json:"people"`
	Agent      string    `json:"agent,omitempty"`
	Empty      bool      `json:"empty"`
	Forecast   []float64 `json:"forecast,omitempty"`
	Capacity   float64   `json:"capacity,omitempty"`
	Over       bool      `json:"over_capacity,omitempty"`
	AgentHires int       `json:"agent_hires_proposed,omitempty"`
	Requested  int       `json:"people_requested,omitempty"`
	AgentUSD   float64   `json:"agent_usd_month,omitempty"`
}

// WorkforcePlan is GET /v1/spaces/NAME/workforce.
type WorkforcePlan struct {
	Space      string   `json:"space"`
	Seats      []Seat   `json:"seats"`
	People     int      `json:"people"`
	Agents     int      `json:"agents"`
	Empty      int      `json:"empty"`
	AgentUSD   float64  `json:"agent_usd_month"`
	PayrollUSD *float64 `json:"company_payroll_month,omitempty"` // only for a reader of the ledger
	Cites      []string `json:"cites"`
	Method     string   `json:"method"`
}

// WorkforceMethod says how the plan is counted.
const WorkforceMethod = "Counted by code: each role's active holders, the agent it names or hired, and empty seats; its demand ahead against its hands (SB-8605); agent hires proposed and people requested in documents with type: requisition; the hired agents' forecast monthly cost; and, for a reader of the ledger, the company's monthly payroll as the average of its last three months' payroll lines, never by person."

// RecordRequisition is a document asking for people for a role: front matter role and seats.
const RecordRequisition = "requisition"

// Workforce is space name's workforce plan for a member (SB-8904).
func (x Stewards) Workforce(ctx context.Context, s tenancy.Scope, name string) (WorkforcePlan, error) {
	if err := x.member(ctx, s, name); err != nil {
		return WorkforcePlan{}, err
	}
	p := WorkforcePlan{Space: name, Seats: []Seat{}, Cites: []string{}, Method: WorkforceMethod}
	cand, err := x.candidates(ctx, []string{name}, RecordRole)
	if err != nil {
		return WorkforcePlan{}, err
	}
	seats := map[string]*Seat{}
	for _, r := range cand {
		m, ok := ParseRole(r.c.Text, r.c.SourceID)
		if !ok {
			continue
		}
		active, _, err := x.activeHolders(ctx, m.Holders)
		if err != nil {
			return WorkforcePlan{}, err
		}
		seats[m.Name] = &Seat{Role: m.Name, People: len(active), Agent: m.Agent, Empty: len(active) == 0}
		p.Cites = append(p.Cites, r.c.Cite)
	}
	if d, err := x.Demand(ctx, s, name); err == nil {
		for _, l := range d.Lines {
			if st := seats[l.Role]; st != nil {
				st.Forecast, st.Capacity, st.Over = l.Forecast, l.Capacity, l.Over
			}
		}
	}
	if x.Work != nil {
		hs, err := x.Work.Hires(ctx, x.Agent.Tenant)
		if err != nil {
			return WorkforcePlan{}, fmt.Errorf("%w: hires: %v", ErrUnavailable, err)
		}
		for _, h := range hs {
			st := seats[h.Role]
			if h.Space != name || st == nil {
				continue
			}
			switch {
			case h.State == HireHired && h.Retired == "":
				if st.Agent == "" {
					st.Agent = h.Agent
				}
				if h.Case != nil {
					st.AgentUSD += h.Case.CostUSD
				}
			case h.State == HireProposed:
				st.AgentHires++
			}
		}
	}
	reqs, err := x.candidates(ctx, []string{name}, RecordRequisition)
	if err != nil {
		return WorkforcePlan{}, err
	}
	for _, r := range reqs {
		role := strings.ToLower(strings.TrimSpace(r.fm["role"]))
		n, ok := cellNumber(r.fm["seats"])
		if !ok || n < 1 {
			n = 1
		}
		if st := seats[role]; st != nil {
			st.Requested += int(n)
			p.Cites = append(p.Cites, r.c.Cite)
		}
	}
	for _, k := range keysOf(seats) {
		st := seats[k]
		st.AgentUSD = math.Round(st.AgentUSD*100) / 100
		p.Seats = append(p.Seats, *st)
		p.People += st.People
		if st.Agent != "" {
			p.Agents++
		}
		if st.Empty {
			p.Empty++
		}
		p.AgentUSD += st.AgentUSD
	}
	p.AgentUSD = math.Round(p.AgentUSD*100) / 100
	if l, err := x.ledgerSpend(ctx, s, name); err == nil {
		months := keysOf(l.PL)
		sort.Sort(sort.Reverse(sort.StringSlice(months)))
		cur := x.Now().UTC().Format("2006-01")
		total, n := 0.0, 0
		for _, m := range months {
			if m >= cur || n == PayrollMonths {
				continue
			}
			for line, a := range l.PL[m] {
				if payrollRe.MatchString(line) {
					total += a.Amount
				}
			}
			n++
		}
		if n > 0 {
			avg := math.Round(total/float64(n)*100) / 100
			p.PayrollUSD = &avg
		}
	}
	return p, nil
}

// LearnPath is a role's path for a person who holds it (SB-8905): its pack in order, and
// self-checks drafted from it. Their progress stays in their own browser.
type LearnPath struct {
	Space     string              `json:"space"`
	Role      string              `json:"role"`
	Parts     []PackLine          `json:"parts"`
	Hidden    int                 `json:"hidden"`
	Questions []KnowledgeQuestion `json:"questions"`
}

// LearnRole is role's path in space name for one of its holders or a steward (SB-8905).
func (x Stewards) LearnRole(ctx context.Context, s tenancy.Scope, name, role string) (LearnPath, error) {
	m, _, found, err := x.roleMeta(ctx, name, role)
	if err != nil {
		return LearnPath{}, err
	}
	me := strings.ToLower(x.emailOf(ctx, s.User()))
	if !found || (!contains(m.Holders, me) && !x.isSteward(ctx, s, name)) {
		return LearnPath{}, fmt.Errorf("%w: only the role's holders and the space's stewards see its path", ErrNotMember)
	}
	pack, err := x.Induction(ctx, s, name, role)
	if err != nil {
		return LearnPath{}, err
	}
	out := LearnPath{Space: name, Role: role, Parts: []PackLine{}, Hidden: pack.Hidden, Questions: []KnowledgeQuestion{}}
	order := []string{PackResponsibility, PackProcedure, PackDecision, PackRule, PackPrecedent, PackTerm, PackPerson}
	for _, k := range order {
		for _, l := range pack.Lines {
			if l.Kind == k {
				out.Parts = append(out.Parts, l)
			}
		}
	}
	out.Questions = append(out.Questions, x.draftKnowledgeQuestions(ctx, name, pack)...)
	return out, nil
}

// LearnCheck is POST /v1/me/learn/SPACE/ROLE/check: one answer to a self-check, marked by
// code against the passage it was drawn from; nothing is kept.
type LearnCheck struct {
	Question int    `json:"question"`
	Answer   string `json:"answer"`
}

// LearnMark is a self-check's mark.
type LearnMark struct {
	Right   bool   `json:"right"`
	Passage string `json:"passage"` // the cite to read again
}

// CheckLearn marks one self-check answer (SB-8905): right when it shares enough of the
// passage's words. Nothing is stored; the learner's browser keeps their progress.
func (x Stewards) CheckLearn(ctx context.Context, s tenancy.Scope, name, role string, c LearnCheck) (LearnMark, error) {
	path, err := x.LearnRole(ctx, s, name, role)
	if err != nil {
		return LearnMark{}, err
	}
	if c.Question < 0 || c.Question >= len(path.Questions) || len(path.Questions[c.Question].Expect) == 0 {
		return LearnMark{}, fmt.Errorf("%w: no such question", ErrInvalid)
	}
	key := path.Questions[c.Question].Expect[0]
	first, texts, err := x.spaceDocs(ctx, name, time.Time{})
	if err != nil {
		return LearnMark{}, err
	}
	ch, ok := first[key]
	if !ok {
		return LearnMark{}, ErrNotFound
	}
	if open, err := x.Agent.openAll(ctx, s, []string{key}); err != nil || !open {
		return LearnMark{}, ErrNotFound
	}
	return LearnMark{Right: wordShare(c.Answer, texts[key]) >= 0.15 && len(strings.Fields(c.Answer)) >= 3, Passage: ch.Cite}, nil
}

// FinishedLearning is a learner choosing to tell the role's managers they finished; only
// then does anyone else hear of it (SB-8905).
func (x Stewards) FinishedLearning(ctx context.Context, s tenancy.Scope, name, role string) (int, error) {
	if _, err := x.LearnRole(ctx, s, name, role); err != nil {
		return 0, err
	}
	m, _, _, err := x.roleMeta(ctx, name, role)
	if err != nil {
		return 0, err
	}
	var to []string
	if m.ReportsTo != "" {
		if hs, _, err := x.RoleHolders(ctx, name, m.ReportsTo); err == nil {
			to = x.usersOf(ctx, hs)
		}
	}
	if len(to) == 0 {
		if to, err = x.stewardUsers(ctx, name); err != nil {
			return 0, err
		}
	}
	now := x.Now().UTC()
	who := x.emailOf(ctx, s.User())
	for _, u := range to {
		sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: u, Space: PersonKey(u), At: now,
			Question: firstLine(who + " finished learning " + role + " in " + name + ", and chose to tell you.")}
		if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
			return 0, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
	}
	return len(to), nil
}

// HiringKit is a drafted kit for hiring a person to a role (SB-8906): no candidate data.
type HiringKit struct {
	Space       string        `json:"space"`
	Role        string        `json:"role"`
	Description string        `json:"description"`
	Duties      []string      `json:"duties"`
	Questions   []KitQuestion `json:"questions"`
	Sample      *KitSample    `json:"work_sample,omitempty"`
	Method      string        `json:"method"`
}

// KitQuestion is one interview question and the duty it tests.
type KitQuestion struct {
	Duty     string `json:"duty"`
	Question string `json:"question"`
}

// KitSample is a work sample drawn from a real procedure, with personal data left out.
type KitSample struct {
	From string `json:"from"` // the procedure's cite
	Text string `json:"text"`
}

// KitMethod says how the kit is drafted.
const KitMethod = "Drafted by code from the role's own document: its description and duties, two questions for each duty, and a work sample from the first procedure of the role that is neither confidential nor restricted and holds no personal data, with emails and numbers masked. No candidate is read, stored or scored."

var (
	kitMaskEmail = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	kitMaskNum   = regexp.MustCompile(`\b\d[\d ,.-]{5,}\d\b`)
)

// DraftHiringKit drafts role's hiring kit in space name, for a steward or a holder of the
// role it reports to (SB-8906).
func (x Stewards) DraftHiringKit(ctx context.Context, s tenancy.Scope, name, role string) (HiringKit, error) {
	m, text, found, err := x.roleMeta(ctx, name, role)
	if err != nil {
		return HiringKit{}, err
	}
	if !found {
		return HiringKit{}, ErrNotFound
	}
	may := x.isSteward(ctx, s, name)
	if !may && m.ReportsTo != "" {
		if hs, _, err := x.RoleHolders(ctx, name, m.ReportsTo); err == nil {
			may = contains(hs, strings.ToLower(x.emailOf(ctx, s.User())))
		}
	}
	if !may {
		return HiringKit{}, fmt.Errorf("%w: a steward or the manager of the role drafts its hiring kit", ErrNotSteward)
	}
	k := HiringKit{Space: name, Role: role, Duties: []string{}, Questions: []KitQuestion{}, Method: KitMethod}
	body := strings.TrimSpace(bodyOf(text))
	if i := strings.Index(body, "\n- "); i >= 0 {
		body = strings.TrimSpace(body[:i])
	}
	k.Description = firstLine(strings.TrimLeft(body, "# "))
	for _, d := range Responsibilities(text) {
		k.Duties = append(k.Duties, d.Text)
		low := strings.ToLower(strings.TrimRight(d.Text, "."))
		k.Questions = append(k.Questions,
			KitQuestion{Duty: d.Text, Question: "Tell us about a time you had to " + low + ". What did you do, and what happened?"},
			KitQuestion{Duty: d.Text, Question: "Walk us through how you would " + low + " in your first month here."})
	}
	pack, err := x.Induction(ctx, s, name, role)
	if err != nil {
		return HiringKit{}, err
	}
	first, texts, err := x.spaceDocs(ctx, name, time.Time{})
	if err != nil {
		return HiringKit{}, err
	}
	for _, l := range pack.Lines {
		if l.Kind != PackProcedure || l.Cite == "" {
			continue
		}
		c, ok := first[docKey(l.Cite)]
		if !ok || c.Label == "confidential" || c.Label == "restricted" || contains(c.Flags, "personal_data") {
			continue // LAW-32: never a confidential procedure in a kit
		}
		t := kitMaskNum.ReplaceAllString(kitMaskEmail.ReplaceAllString(bodyOf(texts[docKey(l.Cite)]), "[email]"), "[number]")
		if rs := []rune(t); len(rs) > 600 {
			t = string(rs[:600]) + "…"
		}
		k.Sample = &KitSample{From: c.Cite, Text: strings.TrimSpace(t)}
		break
	}
	return k, nil
}
