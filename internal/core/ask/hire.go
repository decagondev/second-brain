package ask

import (
	"context"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// Hiring and seats (sb-agents(7), Job agents; SB-7502, SB-7504, SB-7505): putting a job
// agent on a role is a hiring, which the holder of the space's agents decision right decides
// (by default its stewards) once code has checked a rehearsal, the procedures it would run,
// its person's consent and an owner; it then starts on probation at level 0. A vacant seat's
// agent may keep working as the manager who agrees to cover it, one tap per act. Each role's
// job description shows, by code, which of its responsibilities the agent does, which it
// drafts and which a person does.

// The states of a hiring.
const (
	HireProposed = "proposed"
	HireHired    = "hired"
	HireDeclined = "declined"
	HireRetired  = "retired"
)

// Limits of hiring and cover.
const (
	// MinHireRate is the least rehearsal agreement a hiring needs.
	MinHireRate = 0.8
	// ProbationDays is how long a hired agent stays at level 0.
	ProbationDays = 28
	// MaxCoverDays is the longest one cover lasts.
	MaxCoverDays = 30
	// RightAgents is the decision right that decides a hiring.
	RightAgents = "agents"
)

// Hire is one hiring of an agent onto a role: proposed by a steward, decided by a named
// person, with the checks code made on it.
type Hire struct {
	ID        string      `json:"id"`
	Tenant    string      `json:"tenant"`
	Space     string      `json:"space"`
	Role      string      `json:"role"`
	Agent     string      `json:"agent"`
	State     string      `json:"state"`
	By        string      `json:"by"` // who proposed it
	At        time.Time   `json:"at"`
	Checks    []HireCheck `json:"checks"`
	DecidedBy string      `json:"decided_by,omitempty"`
	Decided   *time.Time  `json:"decided,omitempty"`
	// Probation is the last day of its probation, YYYY-MM-DD.
	Probation string `json:"probation,omitempty"`
	Retired   string `json:"retired,omitempty"` // why
	// Induction is its role's pack its holder confirmed, and Knowledge its knowledge check
	// (SB-7901, SB-7902); Retested is the probation end it was checked again at.
	Induction *Induction `json:"induction,omitempty"`
	Knowledge *Knowledge `json:"knowledge,omitempty"`
	Retested  string     `json:"retested,omitempty"`
	// Case is its business case (SB-8304), and Batch the batch it was proposed in (SB-8305).
	Case  *BusinessCase `json:"case,omitempty"`
	Batch string        `json:"batch,omitempty"`
	// Replay is what the hire would have changed over the last 30 days (SB-8604), which a
	// batch needs before it is decided.
	Replay *ReplaySummary `json:"replay,omitempty"`
}

// HireCheck is one check of a hiring's checklist, run by code.
type HireCheck struct {
	Name string `json:"name"`
	OK   bool   `json:"ok"`
	Why  string `json:"why,omitempty"`
}

// The checks of a hiring.
const (
	CheckRehearsal  = "rehearsal"
	CheckProcedures = "procedures"
	CheckConsent    = "consent"
	CheckOwner      = "owner"
)

// Passed says whether every check passed.
func (h Hire) Passed() bool {
	for _, c := range h.Checks {
		if !c.OK {
			return false
		}
	}
	return len(h.Checks) > 0
}

// OnProbation says whether a hired agent is still on probation at now.
func (h Hire) OnProbation(now time.Time) bool {
	return h.State == HireHired && h.Probation != "" && now.UTC().Format("2006-01-02") <= h.Probation
}

// hires are the cell's hirings; none when it keeps no work.
func (x Stewards) hires(ctx context.Context) ([]Hire, error) {
	if x.Work == nil {
		return nil, nil
	}
	hs, err := x.Work.Hires(ctx, x.Agent.Tenant)
	if err != nil {
		return nil, fmt.Errorf("%w: hires: %v", ErrUnavailable, err)
	}
	return hs, nil
}

// hiredFor is agent's current hiring onto role in space name, nil when it isn't hired there.
func (x Stewards) hiredFor(ctx context.Context, name, role, agent string) (*Hire, error) {
	hs, err := x.hires(ctx)
	if err != nil {
		return nil, err
	}
	var out *Hire
	for i := range hs {
		h := hs[i]
		if h.Space == name && h.Role == role && h.Agent == agent && h.State == HireHired {
			out = &h
		}
	}
	return out, nil
}

// onProbation says whether agent is on probation in space name now (SB-7504).
func (x Stewards) onProbation(ctx context.Context, name, agent string) (bool, error) {
	hs, err := x.hires(ctx)
	if err != nil {
		return false, err
	}
	for _, h := range hs {
		if h.Space == name && h.Agent == agent && h.OnProbation(x.Now()) {
			return true, nil
		}
	}
	return false, nil
}

// roleMeta is space name's role named role, as the cell reads it, with its document.
func (x Stewards) roleMeta(ctx context.Context, name, role string) (RoleMeta, string, bool, error) {
	cand, err := x.candidates(ctx, []string{name}, RecordRole)
	if err != nil {
		return RoleMeta{}, "", false, err
	}
	for _, r := range cand {
		if m, ok := ParseRole(r.c.Text, r.c.SourceID); ok && m.Name == role {
			return m, r.c.Text, true, nil
		}
	}
	return RoleMeta{}, "", false, nil
}

// HireRequest is POST /v1/spaces/NAME/roles/ROLE/hire.
type HireRequest struct {
	Agent string `json:"agent"`
}

// ProposeHire is a steward of space name proposing agent for role (SB-7504): the checklist
// is run now and again when it is decided.
func (x Stewards) ProposeHire(ctx context.Context, s tenancy.Scope, name, role, agent string) (Hire, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return Hire{}, err
	}
	if x.Work == nil {
		return Hire{}, fmt.Errorf("%w: this cell keeps no hirings", ErrUnavailable)
	}
	if !IsStaff(agent) {
		return Hire{}, fmt.Errorf("%w: %q isn't a head or job agent of this release", ErrInvalid, agent)
	}
	m, _, found, err := x.roleMeta(ctx, name, role)
	if err != nil {
		return Hire{}, err
	}
	if !found {
		return Hire{}, fmt.Errorf("%w: %s has no role %q", ErrInvalid, name, role)
	}
	if m.Agent != agent {
		return Hire{}, fmt.Errorf("%w: the role names %q; name %s in its agent: line first", ErrInvalid, m.Agent, agent)
	}
	h := Hire{ID: x.NewID("hi_"), Tenant: x.Agent.Tenant, Space: name, Role: role, Agent: agent, State: HireProposed, By: s.User(), At: x.Now().UTC()}
	h.Checks, err = x.hireChecks(ctx, m, name)
	if err != nil {
		return Hire{}, err
	}
	h.Checks = append(h.Checks, knowledgeChecks(h)...)             // SB-7901, SB-7902
	if h.Case, err = x.businessCase(ctx, name, role); err != nil { // SB-8304
		return Hire{}, err
	}
	if err := x.auditHire(ctx, s.User(), h, "hire_proposed"); err != nil {
		return Hire{}, err
	}
	return h, x.Work.PutHire(ctx, h)
}

// hireChecks runs a hiring's checklist by code: the latest rehearsal of the agent in the
// space agrees at least MinHireRate, every procedure its role names passes its gate, its
// person agreed (or a manager covers the seat) and its definition names an owner.
func (x Stewards) hireChecks(ctx context.Context, m RoleMeta, name string) ([]HireCheck, error) {
	var out []HireCheck
	rs, err := x.Work.Rehearsals(ctx, x.Agent.Tenant, name)
	if err != nil {
		return nil, fmt.Errorf("%w: rehearsals: %v", ErrUnavailable, err)
	}
	var last *Rehearsal
	for i := range rs {
		if rs[i].Head == m.Agent && rs[i].Role == m.Name && (last == nil || rs[i].At.After(last.At)) {
			last = &rs[i]
		}
	}
	switch {
	case last == nil:
		out = append(out, HireCheck{Name: CheckRehearsal, Why: "no rehearsal of this agent in this role yet"})
	case last.Cases == 0:
		out = append(out, HireCheck{Name: CheckRehearsal, Why: "its rehearsal had no requests to replay"})
	case last.Rate < MinHireRate:
		out = append(out, HireCheck{Name: CheckRehearsal, Why: fmt.Sprintf("its rehearsal agreed %.0f%%, under %.0f%%", last.Rate*100, MinHireRate*100)})
	default:
		out = append(out, HireCheck{Name: CheckRehearsal, OK: true, Why: fmt.Sprintf("%.0f%% of %d", last.Rate*100, last.Cases)})
	}
	cov, err := x.coverage(ctx, name, m)
	if err != nil {
		return nil, err
	}
	held := []string{}
	for _, c := range cov {
		if c.Procedure != "" && c.Covered != CoverAgent {
			held = append(held, c.Procedure)
		}
	}
	if len(held) > 0 {
		out = append(out, HireCheck{Name: CheckProcedures, Why: "not passed or not found: " + strings.Join(held, ", ")})
	} else {
		out = append(out, HireCheck{Name: CheckProcedures, OK: true})
	}
	h, why, err := x.headOf(ctx, name, m, false)
	if err != nil {
		return nil, err
	}
	if why != "" {
		out = append(out, HireCheck{Name: CheckConsent, Why: why})
	} else {
		out = append(out, HireCheck{Name: CheckConsent, OK: true, Why: map[bool]string{true: "covered by its manager", false: "its person agreed"}[h.Covering]})
	}
	if AgentOwner(m.Agent) == "" {
		out = append(out, HireCheck{Name: CheckOwner, Why: "its definition names no owner"})
	} else {
		out = append(out, HireCheck{Name: CheckOwner, OK: true})
	}
	return out, nil
}

// HireDecision is POST /v1/spaces/NAME/hires/ID/decide.
type HireDecision struct {
	Yes bool `json:"yes"`
}

// DecideHire is the holder of the space's agents decision right (by default a steward)
// deciding a hiring: yes only when every check passes, run again now (SB-7504). A yes starts
// the agent on ProbationDays of level 0.
func (x Stewards) DecideHire(ctx context.Context, s tenancy.Scope, name, id string, yes bool) (Hire, error) {
	if x.Work == nil {
		return Hire{}, fmt.Errorf("%w: this cell keeps no hirings", ErrUnavailable)
	}
	hs, err := x.hires(ctx)
	if err != nil {
		return Hire{}, err
	}
	var h *Hire
	for i := range hs {
		if hs[i].ID == id && hs[i].Space == name {
			h = &hs[i]
		}
	}
	if h == nil {
		return Hire{}, ErrNotFound
	}
	if h.State != HireProposed {
		return *h, fmt.Errorf("%w: it was decided already", ErrInvalid)
	}
	if ok, err := x.decidesAgents(ctx, s, name); err != nil {
		return Hire{}, err
	} else if !ok {
		return Hire{}, fmt.Errorf("%w: only who decides %s in %s decides a hiring", ErrNotMember, RightAgents, name)
	}
	m, _, found, err := x.roleMeta(ctx, name, h.Role)
	if err != nil {
		return Hire{}, err
	}
	if !found || m.Agent != h.Agent {
		return Hire{}, fmt.Errorf("%w: the role no longer names %s", ErrInvalid, h.Agent)
	}
	if h.Checks, err = x.hireChecks(ctx, m, name); err != nil {
		return Hire{}, err
	}
	h.Checks = append(h.Checks, knowledgeChecks(*h)...) // SB-7901, SB-7902
	now := x.Now().UTC()
	if yes && !h.Passed() {
		if err := x.Work.PutHire(ctx, *h); err != nil {
			return Hire{}, fmt.Errorf("%w: hires: %v", ErrUnavailable, err)
		}
		return *h, fmt.Errorf("%w: its checklist hasn't passed", ErrInvalid)
	}
	h.DecidedBy, h.Decided = s.User(), &now
	h.State = HireDeclined
	if yes {
		h.State, h.Probation = HireHired, now.AddDate(0, 0, ProbationDays).Format("2006-01-02")
		for _, prev := range hs { // a role has one hired agent: the one before retires
			if prev.ID != h.ID && prev.Space == name && prev.Role == h.Role && prev.State == HireHired {
				prev.State, prev.Retired = HireRetired, "replaced by "+h.ID
				if err := x.Work.PutHire(ctx, prev); err != nil {
					return Hire{}, fmt.Errorf("%w: hires: %v", ErrUnavailable, err)
				}
			}
		}
	}
	if err := x.auditHire(ctx, s.User(), *h, "hire_"+h.State); err != nil {
		return Hire{}, err
	}
	return *h, x.Work.PutHire(ctx, *h)
}

// decidesAgents says whether s decides hirings in space name: the holder of the agents row
// of its decision rights when it has one, else one of its stewards.
func (x Stewards) decidesAgents(ctx context.Context, s tenancy.Scope, name string) (bool, error) {
	rows, _, err := x.rightsOf(ctx, s, name)
	if err != nil {
		return false, err
	}
	for _, r := range rows {
		if r.Kind != RightAgents {
			continue
		}
		hs, err := x.holdersOf(ctx, name, r.Decides)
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
	_, _, err = x.steward(ctx, s, name)
	if errors.Is(err, ErrNotSteward) {
		return false, nil
	}
	return err == nil, err
}

// HiresOf are space name's hirings, for one of its members.
func (x Stewards) HiresOf(ctx context.Context, s tenancy.Scope, name string) ([]Hire, error) {
	if err := x.member(ctx, s, name); err != nil {
		return nil, err
	}
	hs, err := x.hires(ctx)
	if err != nil {
		return nil, err
	}
	out := []Hire{}
	for _, h := range hs {
		if h.Space == name {
			out = append(out, h)
		}
	}
	return out, nil
}

func (x Stewards) auditHire(ctx context.Context, actor string, h Hire, state string) error {
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: actor, Kind: "approval", Subject: h.ID, State: state,
		Reason: h.Agent + " for " + h.Role, Space: auditSpace(SpaceKey(h.Space))}); err != nil {
		return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return nil
}

// Cover is a manager's "Cover this seat": while role is vacant, its agent works as them for at
// most MaxCoverDays, one tap per act (SB-7505). It is kept as a stand-in marked Cover.
func coverID(name, role string) string { return name + "/" + role + "/cover" }

// CoverSeat is the holder of role's reports_to role covering its vacant seat.
func (x Stewards) CoverSeat(ctx context.Context, s tenancy.Scope, name, role string) (StandIn, error) {
	if x.Work == nil {
		return StandIn{}, fmt.Errorf("%w: this cell keeps no stand-ins", ErrUnavailable)
	}
	m, _, found, err := x.roleMeta(ctx, name, role)
	if err != nil {
		return StandIn{}, err
	}
	if !found || m.Agent == "" {
		return StandIn{}, fmt.Errorf("%w: %s has no role %q with an agent", ErrInvalid, name, role)
	}
	active, _, err := x.activeHolders(ctx, m.Holders)
	if err != nil {
		return StandIn{}, err
	}
	if len(active) > 0 {
		return StandIn{}, fmt.Errorf("%w: the seat isn't vacant", ErrInvalid)
	}
	email, err := x.managerOf(ctx, s, name, m)
	if err != nil {
		return StandIn{}, err
	}
	now := x.Now().UTC()
	c := StandIn{ID: coverID(name, role), Tenant: x.Agent.Tenant, Space: name, Role: role, User: s.User(), Email: email, At: now, Cover: true, Until: now.AddDate(0, 0, MaxCoverDays)}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: name + "/" + role, State: "cover",
		Reason: "covers the vacant seat's agent " + m.Agent + " until " + c.Until.Format("2006-01-02"), Space: auditSpace(SpaceKey(name))}); err != nil {
		return StandIn{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if err := x.Work.PutStandIn(ctx, c); err != nil {
		return StandIn{}, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	return c, nil
}

// Uncover is the covering manager ending their cover.
func (x Stewards) Uncover(ctx context.Context, s tenancy.Scope, name, role string) error {
	if x.Work == nil {
		return fmt.Errorf("%w: this cell keeps no stand-ins", ErrUnavailable)
	}
	cs, err := x.Work.StandIns(ctx, x.Agent.Tenant)
	if err != nil {
		return fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	for _, c := range cs {
		if c.ID == coverID(name, role) && c.User == s.User() {
			if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: name + "/" + role, State: "cover_withdrawn",
				Reason: "the manager ended the cover", Space: auditSpace(SpaceKey(name))}); err != nil {
				return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
			}
			return x.Work.DeleteStandIn(ctx, x.Agent.Tenant, c.ID)
		}
	}
	return ErrNotFound
}

// managerOf is s's email when s holds role m's reports_to role, alone (in space name or the
// nearest space above it that has the role); otherwise not.
func (x Stewards) managerOf(ctx context.Context, s tenancy.Scope, name string, m RoleMeta) (string, error) {
	if m.ReportsTo == "" {
		return "", fmt.Errorf("%w: the role reports to no one, so no one can cover it", ErrInvalid)
	}
	hs, err := x.holdersOf(ctx, name, "role:"+m.ReportsTo)
	if err != nil {
		return "", err
	}
	active, _, err := x.activeHolders(ctx, hs)
	if err != nil {
		return "", err
	}
	mine := x.emailSet(ctx, s.User())
	if len(active) != 1 || !mine[strings.ToLower(active[0])] {
		return "", fmt.Errorf("%w: only the one holder of %s covers this seat", ErrNotMember, m.ReportsTo)
	}
	return strings.ToLower(active[0]), nil
}

// coverFor is the manager who covers vacant role m of space name now: their stand-in, when
// they still hold its reports_to role alone and the cover hasn't ended.
func (x Stewards) coverFor(ctx context.Context, name string, m RoleMeta, cs []StandIn) (StandIn, bool, error) {
	now := x.Now()
	for _, c := range cs {
		if !c.Cover || c.ID != coverID(name, m.Name) || !now.Before(c.Until) || m.ReportsTo == "" {
			continue
		}
		hs, err := x.holdersOf(ctx, name, "role:"+m.ReportsTo)
		if err != nil {
			return StandIn{}, false, err
		}
		active, _, err := x.activeHolders(ctx, hs)
		if err != nil {
			return StandIn{}, false, err
		}
		if len(active) != 1 || !strings.EqualFold(active[0], c.Email) || x.Owner == nil {
			return StandIn{}, false, nil
		}
		user, ok, err := x.Owner(ctx, c.Email)
		if err != nil {
			return StandIn{}, false, fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
		}
		if !ok || user != c.User {
			return StandIn{}, false, nil
		}
		return c, true, nil
	}
	return StandIn{}, false, nil
}

// The coverage of a responsibility (SB-7502).
const (
	CoverAgent  = "agent"  // a procedure with agent steps that passed its gate
	CoverDraft  = "draft"  // the agent drafts it and a person does it
	CoverPerson = "person" // only a person does it, or nothing says how
)

// CoverageLine is one responsibility and who does it.
type CoverageLine struct {
	Responsibility
	Covered string `json:"covered"`
	// Gap is a responsibility nothing written down covers.
	Gap bool   `json:"gap,omitempty"`
	Why string `json:"why,omitempty"`
}

// CoverageResponse is GET /v1/spaces/NAME/roles/ROLE/coverage.
type CoverageResponse struct {
	Space       string         `json:"space"`
	Role        string         `json:"role"`
	Agent       string         `json:"agent,omitempty"`
	Lines       []CoverageLine `json:"lines"`
	AgentCount  int            `json:"agent_count"`
	DraftCount  int            `json:"draft_count"`
	PersonCount int            `json:"person_count"`
}

// Coverage is role's job description in space name with who does each line, computed by
// code, for a member who can open the role (SB-7502).
func (x Stewards) Coverage(ctx context.Context, s tenancy.Scope, name, role string) (CoverageResponse, error) {
	if err := x.member(ctx, s, name); err != nil {
		return CoverageResponse{}, err
	}
	recs, _, err := x.records(ctx, s, name, RecordRole, false)
	if err != nil {
		return CoverageResponse{}, err
	}
	for _, r := range recs {
		m, ok := ParseRole(r.c.Text, r.c.SourceID)
		if !ok || m.Name != role {
			continue
		}
		lines, err := x.coverage(ctx, name, m)
		if err != nil {
			return CoverageResponse{}, err
		}
		out := CoverageResponse{Space: name, Role: role, Agent: m.Agent, Lines: lines}
		for _, l := range lines {
			switch l.Covered {
			case CoverAgent:
				out.AgentCount++
			case CoverDraft:
				out.DraftCount++
			default:
				out.PersonCount++
			}
		}
		return out, nil
	}
	return CoverageResponse{}, ErrNotFound
}

// coverage is role m's responsibilities with who does each, from its document as the cell
// reads it and the procedures of space name.
func (x Stewards) coverage(ctx context.Context, name string, m RoleMeta) ([]CoverageLine, error) {
	_, text, found, err := x.roleMeta(ctx, name, m.Name)
	if err != nil || !found {
		return nil, err
	}
	procs, err := x.candidates(ctx, []string{name}, RecordProcedure)
	if err != nil {
		return nil, err
	}
	out := []CoverageLine{}
	for _, r := range Responsibilities(text) {
		l := CoverageLine{Responsibility: r, Covered: CoverPerson}
		switch {
		case r.Person:
			l.Why = "always a person"
		case r.Procedure != "":
			l.Covered, l.Why = CoverDraft, "its procedure isn't found"
		procs:
			for _, p := range procs {
				if procName(p.c.SourceID, frontMatter(p.c.Text)) != r.Procedure {
					continue
				}
				steps, _ := ParseProcedure(p.c.Text)
				agentSteps := 0
				for _, st := range steps {
					if st.Agent {
						agentSteps++
					}
				}
				switch {
				case agentSteps == 0:
					l.Why = "its procedure has no agent step"
				case x.ProcedureGate == nil:
					l.Why = "this cell can't gate procedures"
				default:
					if err := x.ProcedureGate(ctx, p.key, p.c.Version); err != nil {
						l.Why = "its procedure hasn't passed its gate"
					} else {
						l.Covered, l.Why = CoverAgent, ""
					}
				}
				break procs
			}
		case len(r.Triggers) > 0 && m.Agent != "":
			l.Covered, l.Why = CoverDraft, "the agent drafts it, a person does it"
		default:
			l.Gap, l.Why = true, "nothing says how it is done"
		}
		out = append(out, l)
	}
	return out, nil
}

// procName is a procedure's name: name: in its front matter, else its file's name.
func procName(sourceID string, fm map[string]string) string {
	if n := strings.ToLower(strings.TrimSpace(fm["name"])); n != "" {
		return n
	}
	return strings.ToLower(strings.TrimSuffix(path.Base(sourceID), path.Ext(sourceID)))
}

// jobRoles are space name's roles whose agent is a job agent, with their documents, sorted.
func (x Stewards) jobRoles(ctx context.Context, name string) ([]RoleMeta, []string, error) {
	cand, err := x.candidates(ctx, []string{name}, RecordRole)
	if err != nil {
		return nil, nil, err
	}
	var out []RoleMeta
	var texts []string
	for _, r := range cand {
		if m, ok := ParseRole(r.c.Text, r.c.SourceID); ok && IsJob(m.Agent) {
			out = append(out, m)
			texts = append(texts, r.c.Text)
		}
	}
	idx := make([]int, len(out))
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(i, j int) bool { return out[idx[i]].Name < out[idx[j]].Name })
	ro, rt := make([]RoleMeta, len(out)), make([]string, len(out))
	for i, k := range idx {
		ro[i], rt[i] = out[k], texts[k]
	}
	return ro, rt, nil
}
