package ask

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/policy"
	"example.com/second-brain/internal/core/tenancy"
)

// Stop and undo everything an agent did (sb-agents(7), Stop this agent; SB-7704, LAW-41).
// Stop this agent, for an operator, the agent's owner or a person it stands in for (their own
// seats only), pauses it in every space it works in, stops every act of it waiting in a hold
// or for a tap, and lists its acts of the window with their receipts. Undo all then undoes
// every act its tool can undo, each through the tool bus as the act's own person with its own
// receipt, and lists the acts it can't, with whom to tell. Every level of the agent drops to 0
// and a review note listing the acts goes to whoever stopped it.

// DefaultStopDays is the window Stop this agent looks back over.
const DefaultStopDays = 7

// StopPlan is what stopping an agent does to each of its acts in the window, by id.
type StopPlan struct {
	Stop   []string `json:"stop"`   // waiting in a hold or for a tap: they never run
	Undo   []string `json:"undo"`   // ran, and their tool can still undo them
	Cannot []string `json:"cannot"` // ran, and can't be undone
}

// PlanStop is the stop plan for agent over acts since, at now, for the acts mine takes (all of
// them for an operator or the owner; a person's own for a person it stands in for). Pure, so
// the law tests it directly (LAW-41).
func PlanStop(acts []AgentAct, agent string, mine func(AgentAct) bool, since, now time.Time) StopPlan {
	out := StopPlan{Stop: []string{}, Undo: []string{}, Cannot: []string{}}
	for _, a := range acts {
		if a.Head != agent || mine != nil && !mine(a) {
			continue
		}
		switch {
		case a.State == ActHeld || a.State == ActProposed:
			out.Stop = append(out.Stop, a.ID)
		case a.State == ActRan && !a.RanAt.Before(since) || a.State == ActRan && a.RanAt.IsZero() && !a.At.Before(since):
			t, _ := ToolOf(a.Tool)
			if t.Undo && !a.UndoUntil.IsZero() && !now.After(a.UndoUntil) && a.Receipt != "" {
				out.Undo = append(out.Undo, a.ID)
			} else {
				out.Cannot = append(out.Cannot, a.ID)
			}
		}
	}
	sort.Strings(out.Stop)
	sort.Strings(out.Undo)
	sort.Strings(out.Cannot)
	return out
}

// StopReport is what Stop this agent, or Undo all, did.
type StopReport struct {
	Agent   string       `json:"agent"`
	Since   string       `json:"since"`
	Paused  []string     `json:"paused"` // the spaces it was paused in
	Stopped []string     `json:"stopped"`
	Undone  []string     `json:"undone"`
	Cannot  []StopCannot `json:"cannot"`
	Acts    []RecordAct  `json:"acts"` // its acts of the window, with receipts
	Note    string       `json:"note,omitempty"`
	// Review is the incident-review draft Stop this agent opened (SB-7805): the id of the
	// draft in Space's steward queue, which only the person who stopped it sees until they
	// publish it.
	Review      string `json:"review,omitempty"`
	ReviewSpace string `json:"review_space,omitempty"`
}

// StopCannot is an act that can't be undone, and whom to tell.
type StopCannot struct {
	ID   string `json:"id"`
	Tool string `json:"tool"`
	Tell string `json:"tell"` // the person it stood in for
	Why  string `json:"why,omitempty"`
}

// ErrNotStopper is someone who may not stop this agent.
var ErrNotStopper = fmt.Errorf("%w: only an operator, the agent's owner or a person it stands in for stops it", ErrNotMember)

// stopper says who s is to agent: everything (an operator or its owner), their own seats (a
// person it stands in for), or nothing.
func (x Stewards) stopper(ctx context.Context, s tenancy.Scope, agent string) (all bool, mine bool, err error) {
	if x.Policy.Authorise(ctx, s, "admin", policy.Entity{Type: "Cell", ID: x.Agent.Tenant, Tenant: x.Agent.Tenant}, nil).Decision == policy.Allow {
		return true, false, nil
	}
	emails := []string{}
	for e := range x.emailSet(ctx, s.User()) {
		emails = append(emails, e)
	}
	if contains(AgentsOwnedBy(emails, s.Groups()), agent) {
		return true, false, nil
	}
	if x.Work == nil {
		return false, false, nil
	}
	cs, err := x.Work.StandIns(ctx, x.Agent.Tenant)
	if err != nil {
		return false, false, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	for _, c := range cs {
		if c.User != s.User() {
			continue
		}
		m, _, found, err := x.roleMeta(ctx, c.Space, c.Role)
		if err != nil {
			return false, false, err
		}
		if found && m.Agent == agent {
			return false, true, nil
		}
	}
	return false, false, nil
}

// StopAgent is Stop this agent: paused in every space (or, for a person it stands in for, in
// theirs), its waiting acts stopped, and its acts of the last days listed (LAW-41).
func (x Stewards) StopAgent(ctx context.Context, s tenancy.Scope, agent, reason string, days int) (StopReport, error) {
	all, mine, err := x.stopper(ctx, s, agent)
	if err != nil {
		return StopReport{}, err
	}
	if !all && !mine {
		return StopReport{}, ErrNotStopper
	}
	if x.Work == nil {
		return StopReport{}, fmt.Errorf("%w: this cell keeps no acts", ErrUnavailable)
	}
	if days <= 0 || days > UndoDays*4 {
		days = DefaultStopDays
	}
	reason = strings.Join(strings.Fields(reason), " ")
	if reason == "" {
		reason = "stopped"
	}
	now := x.Now().UTC()
	since := now.AddDate(0, 0, -days)
	acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return StopReport{}, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	own := func(a AgentAct) bool { return all || a.User == s.User() }
	plan := PlanStop(acts, agent, own, since, now)
	out := StopReport{Agent: agent, Since: since.Format(time.RFC3339), Paused: []string{}, Stopped: []string{}, Undone: []string{}, Cannot: []StopCannot{}, Acts: []RecordAct{}}
	// 1. Pause it where it works, so nothing new starts.
	spaces := map[string]bool{}
	for _, a := range acts {
		if a.Head == agent && own(a) {
			spaces[a.Space] = true
		}
	}
	if all {
		names, err := x.spaceNames(ctx)
		if err != nil {
			return StopReport{}, err
		}
		for _, n := range names {
			spaces[n] = true
		}
	}
	for n := range spaces {
		out.Paused = append(out.Paused, n)
	}
	sort.Strings(out.Paused)
	if x.PauseAgent != nil && len(out.Paused) > 0 {
		if err := x.PauseAgent(ctx, s, agent, out.Paused, reason); err != nil {
			return StopReport{}, err
		}
	}
	// 2. Stop every act waiting in a hold or for a tap.
	by := map[string]AgentAct{}
	for _, a := range acts {
		by[a.ID] = a
	}
	for _, id := range plan.Stop {
		a := by[id]
		a.State = ActStopped
		if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "tool_call", Subject: a.ID, State: "DidNotRun", PayloadSHA256: a.PayloadSHA256,
			Reason: "the agent was stopped: " + reason, Space: auditSpace(SpaceKey(a.Space))}); err != nil {
			return StopReport{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
		}
		if err := x.Work.PutAct(ctx, a); err != nil {
			return StopReport{}, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
		}
		out.Stopped = append(out.Stopped, a.ID)
	}
	// 3. Its acts of the window, with their receipts; every level to 0.
	for _, a := range acts {
		if a.Head == agent && own(a) && !a.At.Before(since) {
			out.Acts = append(out.Acts, RecordAct{ID: a.ID, At: a.At.UTC().Format(time.RFC3339), Space: a.Space, Tool: a.Tool, State: by[a.ID].State, Grant: a.Grant, Receipt: a.Receipt})
		}
	}
	for _, id := range plan.Stop {
		for i := range out.Acts {
			if out.Acts[i].ID == id {
				out.Acts[i].State = ActStopped
			}
		}
	}
	if err := x.dropAgent(ctx, agent, own, "the agent was stopped"); err != nil {
		return StopReport{}, err
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "kill", Subject: "agent:" + agent, State: "agent_stopped",
		Reason: fmt.Sprintf("%s: %d stopped, %d to undo, %d can't be undone", reason, len(plan.Stop), len(plan.Undo), len(plan.Cannot))}); err != nil {
		return StopReport{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	out.Note = fmt.Sprintf("%d acts stopped; %d can be undone with Undo all; %d can't be undone.", len(plan.Stop), len(plan.Undo), len(plan.Cannot))
	if err := x.stopReview(ctx, s, agent, reason, plan, by, &out); err != nil { // SB-7805
		return StopReport{}, err
	}
	return out, nil
}

// stopReview opens an incident-review draft for a stopped agent (SB-7805), put together by
// code from its act records: in the space where most of its acts in the window were (else the
// first it was paused in), asked by whoever stopped it, so only they see it until they publish
// it; a note in their own queue points to it.
func (x Stewards) stopReview(ctx context.Context, s tenancy.Scope, agent, reason string, plan StopPlan, by map[string]AgentAct, out *StopReport) error {
	count := map[string]int{}
	space := ""
	for _, a := range out.Acts {
		count[a.Space]++
		if space == "" || count[a.Space] > count[space] || count[a.Space] == count[space] && a.Space < space {
			space = a.Space
		}
	}
	if space == "" && len(out.Paused) > 0 {
		space = out.Paused[0]
	}
	if space == "" {
		return nil // it never acted and works nowhere: nothing to review
	}
	now := x.Now().UTC()
	var b strings.Builder
	fmt.Fprintf(&b, "# Incident review: %s was stopped\n\n", agent)
	fmt.Fprintf(&b, "Stopped %s by %s: %s. Put together by code from the agent's act records since %s; edit it before you publish it.\n\n", now.Format(time.RFC3339), s.User(), reason, out.Since)
	b.WriteString("## What it did\n\n")
	if len(out.Acts) == 0 {
		b.WriteString("No acts in the window.\n")
	}
	for _, a := range out.Acts {
		fmt.Fprintf(&b, "- %s %s in %s (%s): %s", a.At, a.Tool, a.Space, a.ID, a.State)
		if a.Receipt != "" {
			b.WriteString(", receipt " + a.Receipt)
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "\n## What stopping it did\n\n- %d acts waiting in a hold or for a tap were stopped and never run.\n- Every level it had dropped to 0.\n", len(plan.Stop))
	fmt.Fprintf(&b, "- %d acts can be undone with Undo all.\n", len(plan.Undo))
	if len(plan.Cannot) > 0 {
		b.WriteString("\n## What can't be undone\n\n")
		for _, id := range plan.Cannot {
			a := by[id]
			fmt.Fprintf(&b, "- %s (%s): tell %s.\n", id, a.Tool, a.Email)
		}
	}
	b.WriteString("\n## Why it happened\n\nTo be written by the reviewer.\n\n## What changes\n\nTo be written by the reviewer.\n")
	title := "Review: " + agent + " was stopped"
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: title, Space: SpaceKey(space), At: now,
		Thread: &SavedThread{Text: b.String(), Agent: AgentReview, Kind: DraftReview}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: sq.ID, State: "drafted",
		PayloadSHA256: hashOf(sq.Thread.Text), Reason: "an incident review of the stopped agent " + agent, Space: auditSpace(sq.Space)}); err != nil {
		return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
		return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	out.Review, out.ReviewSpace = sq.ID, space
	note := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: PersonKey(s.User()), At: now,
		Question: cut(agent+" was stopped: "+out.Note+" An incident review is drafted for you in "+space+"'s queue ("+sq.ID+").", MaxQuestion)}
	if err := x.Store.PutStewardQuestion(ctx, note); err != nil {
		return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	return nil
}

// UndoAll undoes every act of the agent in the window that its tool can undo, each through the
// tool bus as the act's own person, and lists the rest with whom to tell (LAW-41). A review
// note listing them goes to whoever asked.
func (x Stewards) UndoAll(ctx context.Context, s tenancy.Scope, agent string, days int) (StopReport, error) {
	all, mine, err := x.stopper(ctx, s, agent)
	if err != nil {
		return StopReport{}, err
	}
	if !all && !mine {
		return StopReport{}, ErrNotStopper
	}
	if x.Work == nil || x.Rescope == nil {
		return StopReport{}, fmt.Errorf("%w: this cell keeps no acts", ErrUnavailable)
	}
	if days <= 0 || days > UndoDays*4 {
		days = DefaultStopDays
	}
	now := x.Now().UTC()
	since := now.AddDate(0, 0, -days)
	acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return StopReport{}, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	own := func(a AgentAct) bool { return all || a.User == s.User() }
	plan := PlanStop(acts, agent, own, since, now)
	out := StopReport{Agent: agent, Since: since.Format(time.RFC3339), Paused: []string{}, Stopped: []string{}, Undone: []string{}, Cannot: []StopCannot{}, Acts: []RecordAct{}}
	by := map[string]AgentAct{}
	for _, a := range acts {
		by[a.ID] = a
	}
	for _, id := range plan.Undo {
		a := by[id]
		pctx, ps, err := x.Rescope(ctx, a.User, SpaceKey(a.Space), false)
		if err != nil {
			out.Cannot = append(out.Cannot, StopCannot{ID: id, Tool: a.Tool, Tell: a.Email, Why: "its person isn't active"})
			continue
		}
		u, err := x.UndoAct(pctx, ps, id)
		if err != nil {
			if errors.Is(err, ErrUnavailable) || errors.Is(err, ErrKilled) || errors.Is(err, ErrInvalid) {
				out.Cannot = append(out.Cannot, StopCannot{ID: id, Tool: a.Tool, Tell: a.Email, Why: firstLine(err.Error())})
				continue
			}
			return StopReport{}, err
		}
		out.Undone = append(out.Undone, id)
		out.Acts = append(out.Acts, RecordAct{ID: u.ID, At: u.At.UTC().Format(time.RFC3339), Space: u.Space, Tool: u.Tool, State: u.State, Grant: u.Grant, Receipt: u.UndoReceipt})
	}
	for _, id := range plan.Cannot {
		a := by[id]
		out.Cannot = append(out.Cannot, StopCannot{ID: id, Tool: a.Tool, Tell: a.Email, Why: "its tool can't undo it, or its 7 days have passed"})
	}
	if err := x.dropAgent(ctx, agent, own, "every act of the agent was undone"); err != nil {
		return StopReport{}, err
	}
	var b strings.Builder
	b.WriteString("Review " + agent + ": " + strconv.Itoa(len(out.Undone)) + " acts undone, " + strconv.Itoa(len(out.Cannot)) + " can't be undone.")
	for _, c := range out.Cannot {
		b.WriteString(" " + c.ID + " (" + c.Tool + "): tell " + c.Tell + ".")
	}
	out.Note = b.String()
	q := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: PersonKey(s.User()), At: now, Question: cut(out.Note, MaxQuestion)}
	if err := x.Store.PutStewardQuestion(ctx, q); err != nil {
		return StopReport{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "kill", Subject: "agent:" + agent, State: "agent_undone",
		Reason: fmt.Sprintf("%d undone, %d can't be undone", len(out.Undone), len(out.Cannot))}); err != nil {
		return StopReport{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return out, nil
}

// dropAgent drops every level of agent the stopper's acts touched (all of them for an operator
// or the owner) to 0.
func (x Stewards) dropAgent(ctx context.Context, agent string, own func(AgentAct) bool, why string) error {
	as, err := x.Work.Autonomies(ctx, x.Agent.Tenant)
	if err != nil {
		return fmt.Errorf("%w: autonomy: %v", ErrUnavailable, err)
	}
	for _, a := range as {
		if a.Head != agent || a.Level == 0 {
			continue
		}
		if !own(AgentAct{User: a.By}) && !own(AgentAct{}) {
			continue
		}
		if err := x.dropLevel(ctx, a.Space, a.Head, a.Action, why); err != nil {
			return err
		}
	}
	return nil
}
