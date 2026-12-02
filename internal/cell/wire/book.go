package wire

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/adapters/agenttools/recorded"
	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/manifest"
	"example.com/second-brain/internal/core/notify"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/toolbus"
)

// Agents that follow the book (SB-7201 to SB-7207): the procedure gate the evals job
// writes and an agent run reads, the business tick's sweep of heads' work, and a trigger's
// draft taken by its space's head.

// ProceduresPath is where the evals job keeps each procedure's gate (SB-7207).
func ProceduresPath(state string) string { return filepath.Join(state, "evals", "procedures.json") }

// readProcedures reads the procedures' gates; none is an empty map, and one that can't be
// read is an error, never an open gate.
func readProcedures(state string) (map[string]ask.ProcedureGateState, error) {
	out := map[string]ask.ProcedureGateState{}
	b, err := os.ReadFile(ProceduresPath(state))
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("wire: the procedure gates %s can't be read", ProceduresPath(state))
	}
	return out, nil
}

// procedureGate is whether an agent run of doc at version may start now (SB-7207).
func (c *Cell) procedureGate(ctx context.Context, doc string, version int) error {
	gates, err := readProcedures(c.Config.State)
	if err != nil {
		return fmt.Errorf("%w: %v", ask.ErrUnavailable, err)
	}
	cases, err := c.Traces.EvalCases(ctx, c.Config.Tenant)
	if err != nil {
		return fmt.Errorf("%w: eval cases: %v", ask.ErrUnavailable, err)
	}
	_, by := ask.ProcedureCases(ask.ActiveCases(cases))
	st, found := gates[doc]
	if ok, why := ask.GateOpen(by[doc], st, found, version, c.Release); !ok {
		return fmt.Errorf("%w: %s can't start an agent run: %s", ask.ErrInvalid, doc, why)
	}
	return nil
}

// runProcedureCases runs each procedure's cases on its current version and this release,
// once each, and writes the gates; a procedure case never holds a release (SB-7207).
func (c *Cell) runProcedureCases(ctx context.Context, by map[string][]ask.EvalCase, probe func(context.Context, ask.EvalCase) (bool, error)) error {
	gates, err := readProcedures(c.Config.State)
	if err != nil {
		return err
	}
	docs := make([]string, 0, len(by))
	for d := range by {
		docs = append(docs, d)
	}
	sort.Strings(docs)
	changed := false
	for _, doc := range docs {
		version, found, err := c.Parts().Agent.CurrentVersion(ctx, doc)
		if err != nil {
			return err
		}
		if !found {
			continue
		}
		old, had := gates[doc]
		if had && old.Version == version && old.Release == c.Release && old.Cases == len(by[doc]) {
			continue
		}
		st := ask.ProcedureGateState{Version: version, Release: c.Release, Cases: len(by[doc]), Passed: true, Told: old.Told}
		for _, ec := range by[doc] {
			ok, err := probe(ctx, ec)
			if errors.Is(err, ask.ErrSkipCase) {
				ok, err = false, nil // a case that can't run can't pass
			}
			if err != nil {
				return err
			}
			if !ok {
				st.Passed, st.Failed = false, append(st.Failed, ec.ID)
			}
		}
		gates[doc], changed = st, true
	}
	if !changed {
		return nil
	}
	return writeJSONFile(ProceduresPath(c.Config.State), gates)
}

// book is the business tick's part for heads: their sweep (SB-7203, SB-7205) and the owners
// of procedures whose agent runs are held, told once a version (SB-7207).
func (c *Cell) book(ctx context.Context, now time.Time) ([]notify.AgentAlert, error) {
	x := c.Parts().Stewards
	heads, err := x.HireHeads(ctx, now) // SB-7801: the window for unhired heads
	if err != nil {
		return nil, err
	}
	ns, err := x.SweepWork(ctx, now)
	if err != nil {
		return nil, err
	}
	ns = append(heads, ns...)
	if err := x.SweepActs(ctx, now); err != nil { // SB-7403: holds that have passed
		return nil, err
	}
	if err := x.ProposeLevels(ctx, now); err != nil { // SB-7402: Mondays
		return nil, err
	}
	l := c.Parts().Legwork
	standing, err := l.RunStanding(ctx, now) // SB-7701
	if err != nil {
		return nil, err
	}
	drafted, err := l.DraftFromPlan(ctx, now) // SB-7702: Mondays
	if err != nil {
		return nil, err
	}
	reviews, err := x.ReviewsDue(ctx, now) // SB-7706: the month's agent reviews
	if err != nil {
		return nil, err
	}
	duties, err := x.ProposeDuties(ctx, now) // SB-7802: Mondays
	if err != nil {
		return nil, err
	}
	probations, err := x.EndProbations(ctx, now) // SB-7902
	if err != nil {
		return nil, err
	}
	stale, err := x.StaleNotices(ctx, now) // SB-7904
	if err != nil {
		return nil, err
	}
	changes, err := x.ProcedureChanges(ctx, now) // SB-8001: the month's first days
	if err != nil {
		return nil, err
	}
	missing, err := x.MissingNotices(ctx, now) // SB-8205: the month's first days
	if err != nil {
		return nil, err
	}
	standups, err := x.Standups(ctx, now) // SB-8301: working mornings
	if err != nil {
		return nil, err
	}
	promises, err := x.Promises(ctx, now) // SB-8302
	if err != nil {
		return nil, err
	}
	found, err := x.FindCommitments(ctx, now) // SB-8501
	if err != nil {
		return nil, err
	}
	kept, err := x.Commitments(ctx, now) // SB-8502
	if err != nil {
		return nil, err
	}
	renewals, err := x.Renewals(ctx, now) // SB-8504
	if err != nil {
		return nil, err
	}
	gaps, err := x.CustomerGaps(ctx, now) // SB-8507: the month's first day
	if err != nil {
		return nil, err
	}
	drills, err := x.DrillRhythm(ctx, now) // SB-8606: a quarter's first working days
	if err != nil {
		return nil, err
	}
	promises = append(append(append(append(append(promises, found...), kept...), renewals...), gaps...), drills...)
	reviews = append(append(append(append(append(append(append(reviews, duties...), probations...), stale...), changes...), missing...), standups...), promises...)
	ns = append(append(append(ns, standing...), drafted...), reviews...)
	var out []notify.AgentAlert
	for _, n := range ns {
		if len(n.To) > 0 {
			out = append(out, notify.AgentAlert{Kind: notify.KindBusiness, Key: n.Key, To: n.To, Text: n.Text})
		}
	}
	doubled, err := x.DoubledCosts(ctx, now) // SB-7804: told to the owner once a month
	if err != nil {
		return nil, err
	}
	for _, d := range doubled {
		to, err := c.ownerUsers(ctx, d.Row.Agent)
		if err == nil && len(to) > 0 { // an owner group the directory doesn't have tells no one
			out = append(out, notify.AgentAlert{Key: "cost-doubled/" + d.Month + "/" + d.Row.Space + "/" + d.Row.Agent, To: to,
				Text: d.Text(), Agent: d.Row.Agent, Space: d.Row.Space})
		}
	}
	lessons, err := x.JobLessons(ctx, now) // SB-8002: told to the job's owners once a month
	if err != nil {
		return nil, err
	}
	for _, l := range lessons {
		if to, err := c.ownerUsers(ctx, l.Job); err == nil && len(to) > 0 {
			out = append(out, notify.AgentAlert{Key: "job-lesson/" + l.Month + "/" + l.Job + "/" + l.Kind, To: to, Text: l.Text(), Agent: l.Job})
		}
	}
	morning, err := c.mornings(ctx, now) // SB-7305
	if err != nil {
		return nil, err
	}
	out = append(out, morning...)
	gates, err := readProcedures(c.Config.State)
	if err != nil {
		return nil, err
	}
	m := c.Manifest()
	told := false
	for doc, st := range gates {
		if st.Passed || st.Told == st.Version {
			continue
		}
		to, space, err := x.ProcedureOwner(ctx, doc, sortedSpaces(m))
		if err != nil {
			return nil, err
		}
		if len(to) == 0 {
			to = c.groupUsers(ctx, m.Spaces[space].Stewards)
		}
		out = append(out, notify.AgentAlert{Kind: notify.KindBusiness, Key: "procedure-held/" + doc + "/" + fmt.Sprint(st.Version), To: to,
			Text: "A procedure in " + space + " is held for agent runs: its eval cases failed. People can still run it.", Space: space})
		st.Told, told = st.Version, true
		gates[doc] = st
		if err := x.DropHead(ctx, space, "", "a procedure failed its gate"); err != nil { // SB-7402
			return nil, err
		}
	}
	if told {
		if err := writeJSONFile(ProceduresPath(c.Config.State), gates); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// triggerFrom is where a trigger's draft kind comes from as a work item.
func triggerFrom(kind string) string {
	switch kind {
	case ask.DraftMail:
		return ask.FromMail
	case ask.DraftServiceRequest:
		return ask.FromService
	case ask.DraftWork:
		return ask.FromTicket
	}
	return ""
}

// headFor is the head working in the space of key now, if any.
func (c *Cell) headFor(ctx context.Context, key string) (ask.Head, bool, error) {
	h, why, err := c.Parts().Stewards.HeadOf(ctx, strings.TrimPrefix(key, "spc_"), "")
	return h, err == nil && why == "", err
}

// RunTrigger drafts a trigger's work in the space of key, as runDraft does: with a head
// working there, as its person, kept as a work item for them to accept (SB-7204).
func (c *Cell) RunTrigger(ctx context.Context, key, kind, title string, req ask.Request) (string, error) {
	return c.runDraft(ctx, key, kind, title, req, false, "")
}

// mornings are the operators' morning briefs (SB-7305): each working day after 08:00 in the
// digest time zone, once a day, to each operator and member of a restricted executive space
// with anything in theirs. The notice is counts only; the brief is behind its link.
func (c *Cell) mornings(ctx context.Context, now time.Time) ([]notify.AgentAlert, error) {
	m := c.Manifest()
	zone, _ := manifest.DigestZone(m.Digest)
	if zone == nil {
		zone = time.UTC
	}
	local := now.In(zone)
	if local.Weekday() == time.Saturday || local.Weekday() == time.Sunday || local.Hour() < 8 {
		return nil, nil
	}
	who := []string{"group:sb-operators"}
	for _, name := range sortedSpaces(m) {
		if sp := m.Spaces[name]; sp.Template == "executive" && sp.Label == "restricted" {
			who = append(who, sp.Members...)
		}
	}
	l := c.Parts().Legwork
	var out []notify.AgentAlert
	for _, u := range c.groupUsers(ctx, who) {
		s, err := c.ScopeAs(ctx, u, "company")
		if err != nil || !l.MayOrchestrate(ctx, s) {
			continue //nolint:nilerr // not active now, or not one of the orchestrator's people
		}
		b, err := l.MorningBrief(ctx, s, now.Add(-24*time.Hour))
		if err != nil {
			return nil, err
		}
		if len(b.Done)+len(b.Waiting)+len(b.Blocked)+len(b.PastDue) == 0 {
			continue
		}
		out = append(out, notify.AgentAlert{Kind: notify.KindOperator, Key: "morning/" + u + "/" + local.Format("2006-01-02"), To: []string{u}, Text: ask.BriefText(b)})
	}
	return out, nil
}

// VendorTools are the write tools whose vendors are adapters (SB-7405): until an account proves
// a real one, each is its recorded fake.
var VendorTools = []string{"linear-issue", "jira-issue", "chat-post", "calendar-hold", "mail-send",
	"crm-note", "crm-task", "crm-field", "support-tag", "support-priority", "support-assign", "support-note", "support-reply", // SB-7603, SB-7604
	"doc-draft", "issue-comment", "issue-label", "draft-pr"} // SB-7605, SB-7606

// agentTools are the write tools' adapters: the cell's own, and a recorded fake for each
// vendor's, kept for the cell's life so its undo finds its acts.
func (c *Cell) agentTools(x ask.Stewards) map[string]ports.ActTool {
	c.toolsOnce.Do(func() {
		c.recorded = map[string]*recorded.Tool{}
		for _, n := range VendorTools {
			c.recorded[n] = &recorded.Tool{Name: n}
		}
	})
	out := x.InternalTools()
	for n, t := range c.recorded {
		out[n] = t
	}
	for n, t := range c.mcpTools { // SB-7607
		out[n] = t
	}
	return out
}

// ownTools are the release's write tools as the tool bus runs them, each with its adapter
// (SB-7405); a tool with no adapter isn't there, so the bus refuses it.
func ownTools(adapters map[string]ports.ActTool) map[string]toolbus.OwnTool {
	out := map[string]toolbus.OwnTool{}
	for name, t := range ask.AgentTools {
		if a, ok := adapters[name]; ok {
			out[name] = toolbus.OwnTool{Name: name, Connector: t.Connector, Undo: t.Undo, Adapter: a}
		}
	}
	for _, name := range ask.DeclaredNames() { // SB-7607: declared and proved, else not there
		t, _ := ask.ToolOf(name)
		if a, ok := adapters[name]; ok {
			out[name] = toolbus.OwnTool{Name: name, Connector: t.Connector, Undo: t.Undo, Adapter: a}
		}
	}
	return out
}

// RecordedTool is a vendor tool's recorded fake, for tests.
func (c *Cell) RecordedTool(name string) *recorded.Tool { return c.recorded[name] }

// standupOf says whether a space's head gets a daily stand-up (sb-space(5) standup,
// SB-8301): yes unless it says false.
func standupOf(m manifest.Tenant) func(name string) bool {
	return func(name string) bool {
		c := m.Spaces[name].Standup
		return c == nil || *c
	}
}

// consultOf says whether a space's job agents may ask other departments (sb-space(5)
// consult, SB-7906): yes unless it says false.
func consultOf(m manifest.Tenant) func(name string) bool {
	return func(name string) bool {
		c := m.Spaces[name].Consult
		return c == nil || *c
	}
}

// away says whether email's calendar shows them out of office at at (SB-8004): no calendar
// says no.
func (c *Cell) away(ctx context.Context, email string, at time.Time) (bool, error) {
	cal := c.Parts().Legwork.Calendar
	if cal == nil {
		return false, nil
	}
	evs, err := cal.Events(ctx, c.Config.Tenant, email, at.AddDate(0, 0, -30), at.Add(time.Minute))
	if err != nil {
		return false, err
	}
	return ask.AwayFrom(evs, at), nil
}

// drillsOf says whether a space drills each quarter (sb-space(5) drills, SB-8606).
func drillsOf(m manifest.Tenant) func(name string) bool {
	return func(name string) bool {
		d := m.Spaces[name].Drills
		return d == nil || *d
	}
}
