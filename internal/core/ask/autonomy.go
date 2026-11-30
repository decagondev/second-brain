package ask

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/prompts"
	"example.com/second-brain/internal/core/tenancy"
)

// Autonomy you earn, a second pair of eyes and corrections that teach (sb-agents(7), Agents
// that act; SB-7402, SB-7404, SB-7406): each head has a level per action, 0 by default; code
// proposes the next one from four good weeks and a rehearsal, a person grants it, and a slip
// drops it to 0 at once. A small-tier checker reads only an act's output and its step's
// criteria and can only add a "no". When a person corrects a head, code proposes the fitting
// change to the right owner, once, and nothing changes until they accept.

// Earned autonomy's thresholds.
const (
	AutonomyWeeks     = 4
	AutonomyMinActs   = 20
	AutonomyAccepted  = 0.9
	AutonomyRehearsal = 0.85
	MaxLevel          = 2
)

// Autonomy is one head's level for one action in one space.
type Autonomy struct {
	ID       string    `json:"id"` // SPACE/HEAD/ACTION
	Tenant   string    `json:"tenant"`
	Space    string    `json:"space"`
	Head     string    `json:"head"`
	Action   string    `json:"action"`
	Level    int       `json:"level"`
	By       string    `json:"by,omitempty"`
	At       time.Time `json:"at"`
	Dropped  string    `json:"dropped,omitempty"`  // why it last dropped to 0
	Proposed string    `json:"proposed,omitempty"` // the week a proposal was last made, YYYY-Www
}

func autonomyID(space, head, action string) string { return space + "/" + head + "/" + action }

// LevelOf is a head's level for action in space: 0 when none was granted.
func (x Stewards) LevelOf(ctx context.Context, space, head, action string) (int, error) {
	if x.Work == nil {
		return 0, nil
	}
	if IsJob(head) { // SB-7504: on probation, draft only
		if p, err := x.onProbation(ctx, space, head); err != nil || p {
			return 0, err
		}
	}
	as, err := x.Work.Autonomies(ctx, x.Agent.Tenant)
	if err != nil {
		return 0, fmt.Errorf("%w: autonomy: %v", ErrUnavailable, err)
	}
	for _, a := range as {
		if a.ID == autonomyID(space, head, action) {
			return a.Level, nil
		}
	}
	return 0, nil
}

// SetLevel is the head's person moving its level for action up by one (SB-7402): nothing
// moves up by itself, a tool that always waits for a tap never reaches 2, and a level is
// never skipped.
func (x Stewards) SetLevel(ctx context.Context, s tenancy.Scope, space, role, action string, level int) (Autonomy, error) {
	h, why, err := x.HeadOf(ctx, space, role)
	if err != nil {
		return Autonomy{}, err
	}
	if why != "" || h.User != s.User() {
		return Autonomy{}, fmt.Errorf("%w: only the role's holder whose head works as them sets its level", ErrNotMember)
	}
	t, ok := AgentTools[action]
	if !ok {
		return Autonomy{}, ErrNotInRegistry
	}
	cur, err := x.LevelOf(ctx, space, h.Agent, action)
	if err != nil {
		return Autonomy{}, err
	}
	switch {
	case level < 0 || level > MaxLevel:
		return Autonomy{}, fmt.Errorf("%w: a level is 0, 1 or 2", ErrInvalid)
	case level > t.MaxLevel:
		return Autonomy{}, fmt.Errorf("%w: %s always waits for one tap", ErrInvalid, action)
	case level > cur+1:
		return Autonomy{}, fmt.Errorf("%w: a level moves up one at a time", ErrInvalid)
	}
	a := Autonomy{ID: autonomyID(space, h.Agent, action), Tenant: x.Agent.Tenant, Space: space, Head: h.Agent, Action: action, Level: level, By: s.User(), At: x.Now().UTC()}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "approval", Subject: "autonomy:" + a.ID, State: fmt.Sprintf("level_%d", level),
		Reason: "level set by the head's person", Space: auditSpace(SpaceKey(space))}); err != nil {
		return Autonomy{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return a, x.Work.PutAutonomy(ctx, a)
}

// dropLevel drops a head's level for action to 0 at once, telling its person (SB-7402).
func (x Stewards) dropLevel(ctx context.Context, space, head, action, why string) error {
	cur, err := x.LevelOf(ctx, space, head, action)
	if err != nil || cur == 0 {
		return err
	}
	a := Autonomy{ID: autonomyID(space, head, action), Tenant: x.Agent.Tenant, Space: space, Head: head, Action: action, Level: 0, At: x.Now().UTC(), Dropped: why}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: "agent:" + head, Kind: "approval", Subject: "autonomy:" + a.ID, State: "level_0",
		Reason: "dropped: " + why, Space: auditSpace(SpaceKey(space))}); err != nil {
		return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return x.Work.PutAutonomy(ctx, a)
}

// AutonomyNumbers are what a proposal shows: the last four weeks of one head's acts of one
// action, and its latest rehearsal.
type AutonomyNumbers struct {
	Acts      int     `json:"acts"`
	Accepted  float64 `json:"accepted"` // ran and not undone, over acts
	Blocked   int     `json:"blocked"`
	Undone    int     `json:"undone"`
	Weeks     int     `json:"weeks"` // weeks of the four with an act
	Rehearsal float64 `json:"rehearsal"`
}

// Earned says whether the numbers earn the next level (SB-7402).
func (n AutonomyNumbers) Earned() bool {
	return n.Acts >= AutonomyMinActs && n.Accepted >= AutonomyAccepted && n.Blocked == 0 && n.Undone == 0 && n.Weeks == AutonomyWeeks && n.Rehearsal >= AutonomyRehearsal
}

// NumbersOf counts one head's acts of action in space over the four weeks before now.
func NumbersOf(acts []AgentAct, space, head, action string, rehearsal float64, now time.Time) AutonomyNumbers {
	n := AutonomyNumbers{Rehearsal: rehearsal}
	from := now.AddDate(0, 0, -7*AutonomyWeeks)
	weeks := map[int]bool{}
	ok := 0
	for _, a := range acts {
		if a.Space != space || a.Head != head || a.Tool != action || a.At.Before(from) || a.At.After(now) {
			continue
		}
		n.Acts++
		weeks[int(now.Sub(a.At)/(7*24*time.Hour))] = true
		switch a.State {
		case ActRan:
			ok++
		case ActUndone:
			n.Undone++
		case ActDidNotRun:
			if a.Why == WhyRuleBlocked {
				n.Blocked++
			}
		}
	}
	n.Weeks = len(weeks)
	if n.Acts > 0 {
		n.Accepted = float64(ok) / float64(n.Acts)
	}
	return n
}

// ProposeLevels is Monday's proposal (SB-7402): for each head and action whose four weeks earn
// it, one question to the head's person with the numbers, once a week. Nothing moves up.
func (x Stewards) ProposeLevels(ctx context.Context, now time.Time) error {
	if x.Work == nil || now.In(x.zone()).Weekday() != time.Monday {
		return nil
	}
	if err := x.dropDoubled(ctx, now); err != nil { // a slip drops first
		return err
	}
	acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	type key struct{ space, head, action, role string }
	seen := map[key]bool{}
	for _, a := range acts {
		seen[key{a.Space, a.Head, a.Tool, a.Role}] = true
	}
	y, wk := now.ISOWeek()
	week := fmt.Sprintf("%d-W%02d", y, wk)
	for k := range seen {
		h, why, err := x.HeadOf(ctx, k.space, k.role)
		if err != nil {
			return err
		}
		if why != "" || h.Agent != k.head {
			continue
		}
		rs, err := x.Work.Rehearsals(ctx, x.Agent.Tenant, k.space)
		if err != nil {
			return fmt.Errorf("%w: rehearsals: %v", ErrUnavailable, err)
		}
		rate := 0.0
		sort.Slice(rs, func(i, j int) bool { return rs[i].At.After(rs[j].At) })
		for _, r := range rs {
			if r.Head == k.head {
				rate = r.Rate
				break
			}
		}
		n := NumbersOf(acts, k.space, k.head, k.action, rate, now)
		cur, err := x.LevelOf(ctx, k.space, k.head, k.action)
		if err != nil {
			return err
		}
		if !n.Earned() || cur >= AgentTools[k.action].MaxLevel {
			continue
		}
		as, err := x.Work.Autonomies(ctx, x.Agent.Tenant)
		if err != nil {
			return fmt.Errorf("%w: autonomy: %v", ErrUnavailable, err)
		}
		rec := Autonomy{ID: autonomyID(k.space, k.head, k.action), Tenant: x.Agent.Tenant, Space: k.space, Head: k.head, Action: k.action, Level: cur, At: now}
		for _, a := range as {
			if a.ID == rec.ID {
				rec = a
			}
		}
		if rec.Proposed == week {
			continue
		}
		b, _ := json.Marshal(n)
		q := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: PersonKey(h.User), At: now,
			Question: firstLine(fmt.Sprintf("%s has earned level %d for %s in %s: %s", k.head, cur+1, k.action, k.space, b))}
		if err := x.Store.PutStewardQuestion(ctx, q); err != nil {
			return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		rec.Proposed = week
		if err := x.Work.PutAutonomy(ctx, rec); err != nil {
			return fmt.Errorf("%w: autonomy: %v", ErrUnavailable, err)
		}
	}
	return nil
}

func (x Stewards) zone() *time.Location {
	if x.Zone == nil {
		return time.UTC
	}
	return x.Zone
}

// CheckerVerdict is the checker's pass or fail, with its reason (SB-7404).
type CheckerVerdict struct {
	Pass   bool   `json:"pass"`
	Reason string `json:"reason"`
}

// AgentChecker is the small-tier checker.
const AgentChecker = "checker"

// check is the checker's verdict on an act: it reads only the act's output and the step's
// criteria. No criteria, nothing to check. An answer that can't be read is a fail: the act
// goes to its person, never through (LAW-03).
func (x Stewards) check(ctx context.Context, p ActPayload, criteria string) *CheckerVerdict {
	if strings.TrimSpace(criteria) == "" {
		return &CheckerVerdict{Pass: true, Reason: "no criteria to check"}
	}
	v, err := CheckOutput(WithTier(ctx, TierSmall), x.Agent.Model, p.Text, criteria)
	if err != nil {
		return &CheckerVerdict{Reason: "the checker couldn't answer"}
	}
	return &v
}

// CheckOutput is the checker's verdict on output against criteria (the evals harness runs it too).
func CheckOutput(ctx context.Context, m ports.Model, output, criteria string) (CheckerVerdict, error) {
	pr, err := prompts.Get(AgentChecker)
	if err != nil {
		return CheckerVerdict{}, err
	}
	out, err := m.Complete(ctx, ports.ModelRequest{System: pr.Text, JSON: true,
		Messages: []ports.Message{{Role: "user", Content: "Criteria: " + criteria + "\n\nOutput:\n" + output}}})
	if err != nil {
		return CheckerVerdict{}, err
	}
	var v CheckerVerdict
	if json.Unmarshal([]byte(strings.TrimSpace(out.Text)), &v) != nil { // unreadable is a fail (LAW-03)
		v = CheckerVerdict{Reason: "the checker's answer couldn't be read"}
	}
	v.Reason = cut(v.Reason, 300)
	return v, nil
}

// The kinds of correction (SB-7406).
const (
	CorrectionEdit = "edit"
	CorrectionUndo = "undo"
	CorrectionStop = "stop"
)

// RepeatsForRule is how many times the same correction proposes a rule.
const RepeatsForRule = 3

// CorrectionTally counts one space's removed word across corrections, by work item id.
type CorrectionTally struct {
	ID       string   `json:"id"` // SPACE/WORD
	Tenant   string   `json:"tenant"`
	Space    string   `json:"space"`
	Word     string   `json:"word"`
	Evidence []string `json:"evidence"`
	Proposed bool     `json:"proposed,omitempty"`
}

// CorrectionMeta marks a proposal that a correction made.
type CorrectionMeta struct {
	Kind     string   `json:"kind"` // rule, eval, step, precedent
	Evidence []string `json:"evidence"`
	Rule     string   `json:"rule,omitempty"` // a proposed rule's front matter
}

// correction proposes the fitting change once to the right owner when a person undoes or
// stops an act: an eval case to the head's owner for an undo, a step edit to the procedure's
// owner for a stop of a step's act.
func (x Stewards) correction(ctx context.Context, a AgentAct, kind string) error {
	var to []string
	meta := &CorrectionMeta{Evidence: []string{a.ID}}
	var text string
	switch kind {
	case CorrectionUndo:
		meta.Kind, text = "eval", "Add an eval case: "+a.Head+"'s "+a.Tool+" act "+a.ID+" was undone"
		to = append(x.agentOwners(ctx, a.Head), a.User)
	case CorrectionStop:
		if a.Step == 0 {
			return nil
		}
		meta.Kind, text = "step", fmt.Sprintf("Look at step %d: its act %s was stopped", a.Step, a.ID)
		to = []string{a.User}
	default:
		return nil
	}
	for _, u := range to {
		if err := x.Store.PutStewardQuestion(ctx, StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: PersonKey(u),
			At: x.Now().UTC(), Question: firstLine(text), Correction: meta}); err != nil {
			return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
	}
	return nil
}

// agentOwners are the active users of an agent's owner group or email.
func (x Stewards) agentOwners(ctx context.Context, agent string) []string {
	if owner := AgentOwner(agent); strings.Contains(owner, "@") {
		return x.usersOf(ctx, []string{owner})
	}
	return nil // an owner group is told through the registry's owner notices (SB-4402)
}

var editWordRe = regexp.MustCompile(`[A-Za-z][A-Za-z'-]{3,}`)

// Edited records a person's edit of a head's result in space name (SB-7406): each word of
// four letters or more the edit took out is counted, and the third time the same word is
// taken out the space's stewards get a proposed never_words rule, once.
func (x Stewards) Edited(ctx context.Context, name, item, before, after string) error {
	if x.Work == nil {
		return nil
	}
	kept := map[string]bool{}
	for _, w := range editWordRe.FindAllString(strings.ToLower(after), -1) {
		kept[w] = true
	}
	removed := map[string]bool{}
	for _, w := range editWordRe.FindAllString(strings.ToLower(before), -1) {
		if !kept[w] {
			removed[w] = true
		}
	}
	ts, err := x.Work.Corrections(ctx, x.Agent.Tenant)
	if err != nil {
		return fmt.Errorf("%w: corrections: %v", ErrUnavailable, err)
	}
	by := map[string]CorrectionTally{}
	for _, t := range ts {
		by[t.ID] = t
	}
	words := make([]string, 0, len(removed))
	for w := range removed {
		words = append(words, w)
	}
	sort.Strings(words)
	for _, w := range words {
		id := name + "/" + w
		t := by[id]
		if t.ID == "" {
			t = CorrectionTally{ID: id, Tenant: x.Agent.Tenant, Space: name, Word: w}
		}
		if contains(t.Evidence, item) {
			continue
		}
		t.Evidence = append(t.Evidence, item)
		if len(t.Evidence) >= RepeatsForRule && !t.Proposed {
			t.Proposed = true
			owner := "role:OWNER"
			if es := x.stewardEmails(ctx, name); len(es) > 0 {
				owner = es[0]
			}
			rule := "---\ntype: rule\nowner: " + owner + "\napplies_to: heads\nnever_words: [" + w + "]\n---\n# Never say " + w + "\n\nPeople took \"" + w + "\" out of a head's work three times.\n"
			if err := x.Store.PutStewardQuestion(ctx, StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: SpaceKey(name),
				At: x.Now().UTC(), Question: firstLine("Propose a rule: never_words: [" + w + "]"), Correction: &CorrectionMeta{Kind: "rule", Evidence: t.Evidence, Rule: rule}}); err != nil {
				return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
			}
		}
		if err := x.Work.PutCorrection(ctx, t); err != nil {
			return fmt.Errorf("%w: corrections: %v", ErrUnavailable, err)
		}
	}
	return nil
}

// DropHead drops every level of head in space to 0 at once (SB-7402): its discard rate
// doubled, or a procedure of its space failed its gate.
func (x Stewards) DropHead(ctx context.Context, space, head, why string) error {
	if x.Work == nil {
		return nil
	}
	as, err := x.Work.Autonomies(ctx, x.Agent.Tenant)
	if err != nil {
		return fmt.Errorf("%w: autonomy: %v", ErrUnavailable, err)
	}
	for _, a := range as {
		if a.Space == space && (head == "" || a.Head == head) && a.Level > 0 {
			if err := x.dropLevel(ctx, a.Space, a.Head, a.Action, why); err != nil {
				return err
			}
		}
	}
	return nil
}

// dropDoubled drops the levels of each head whose discard share doubled last week, in each
// space it works in (SB-4701's measure).
func (x Stewards) dropDoubled(ctx context.Context, now time.Time) error {
	names, err := x.spaceNames(ctx)
	if err != nil {
		return err
	}
	for _, name := range names {
		qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
		if err != nil {
			return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		for _, d := range DoubledDiscards(qs, now, x.zone()) {
			if IsHead(d.Agent) {
				if err := x.DropHead(ctx, name, d.Agent, "its discard rate doubled"); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
