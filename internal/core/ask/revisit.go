package ask

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// Decisions that come back and the people a decision affects (sb-departments(7), Decide and
// change; SB-7004, SB-7005). A decision's front matter may say when it comes back,
// revisit_by: DATE, or on what, revisit_if: METRIC > N; then its decider is asked to keep,
// change or retire it, with what was published since. A decision or policy may say who it
// informs: roles, spaces or people; each who can open it is told once a version and may
// say Got it, which the policies' read share counts too.

// RevisitIf is a revisit_if condition: a metric by name, a comparison and a number.
type RevisitIf struct {
	Metric string
	Op     string
	Value  float64
}

var revisitRe = regexp.MustCompile(`^\s*([a-z0-9_-]+)\s*(>=|<=|>|<)\s*(-?[0-9]+(?:\.[0-9]+)?)\s*%?\s*$`)

// ParseRevisitIf reads "churn > 3%"; ok false for anything else.
func ParseRevisitIf(v string) (RevisitIf, bool) {
	m := revisitRe.FindStringSubmatch(strings.ToLower(v))
	if m == nil {
		return RevisitIf{}, false
	}
	n, err := strconv.ParseFloat(m[3], 64)
	if err != nil {
		return RevisitIf{}, false
	}
	return RevisitIf{Metric: m[1], Op: m[2], Value: n}, true
}

// Holds says whether value meets the condition.
func (r RevisitIf) Holds(v float64) bool {
	switch r.Op {
	case ">":
		return v > r.Value
	case "<":
		return v < r.Value
	case ">=":
		return v >= r.Value
	case "<=":
		return v <= r.Value
	}
	return false
}

// spaceMetricValues are space name's metrics' newest kept values by name, unchecked: only
// a condition is tested on them, and nothing of them is shown.
func (x Stewards) spaceMetricValues(ctx context.Context, name string) (map[string]float64, error) {
	out := map[string]float64{}
	if x.Agent.Scores == nil {
		return out, nil
	}
	cand, err := x.candidates(ctx, []string{name}, RecordMetric)
	if err != nil {
		return nil, err
	}
	snaps, err := x.Agent.Scores.MetricSnapshots(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return nil, fmt.Errorf("%w: metrics: %v", ErrUnavailable, err)
	}
	for _, r := range cand {
		if s := snaps[r.key]; len(s.Points) > 0 {
			out[metricName(r.c.SourceID, r.c.Text)] = s.Points[len(s.Points)-1].Value
		}
	}
	return out, nil
}

// decisionDocs are space name's decision documents' first chunks, unchecked.
func (x Stewards) decisionDocs(ctx context.Context, name string) ([]ports.Chunk, error) {
	lk, ok := x.Agent.Index.(ports.DocLookup)
	if !ok {
		return nil, nil
	}
	chunks, err := lk.Docs(ctx, x.Agent.Tenant, ports.DocQuery{Space: SpaceKey(name)})
	if err != nil {
		return nil, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	var out []ports.Chunk
	for _, c := range firsts(latest(chunks)) {
		if isDecision(c) {
			out = append(out, c)
		}
	}
	return out, nil
}

// revisitReason is why decision c comes back now, "" when it doesn't, and its once-key.
func revisitReason(fm map[string]string, values map[string]float64, today string) (string, string) {
	if d := strings.TrimSpace(fm["revisit_by"]); d != "" {
		if _, ok := parseUntil(d, nil); ok && d <= today {
			return "it was to be looked at again by " + d, "by-" + d
		}
	}
	if r, ok := ParseRevisitIf(fm["revisit_if"]); ok {
		if v, ok := values[r.Metric]; ok && r.Holds(v) {
			return fmt.Sprintf("%s is %s, which meets its condition %s %s %s (computed by code)", r.Metric, formatNumber(v), r.Metric, r.Op, formatNumber(r.Value)), "if-" + fm["revisit_if"]
		}
	}
	return "", ""
}

// RevisitDecisions asks the decider of each of space name's decisions that comes back now
// to keep, change or retire it, once per version and reason (the business tick); a
// decision with no decider is listed for the stewards instead (DecisionRights).
func (x Stewards) RevisitDecisions(ctx context.Context, name string, now time.Time) (int, error) {
	docs, err := x.decisionDocs(ctx, name)
	if err != nil || len(docs) == 0 {
		return 0, err
	}
	values, err := x.spaceMetricValues(ctx, name)
	if err != nil {
		return 0, err
	}
	today := now.In(zoneOr(x.Zone)).Format("2006-01-02")
	n := 0
	for _, c := range docs {
		fm := frontMatter(c.Text)
		reason, key := revisitReason(fm, values, today)
		decider := whoOf(fm["decider"])
		if reason == "" || decider == "" {
			continue
		}
		hs, err := x.holdersOf(ctx, name, decider)
		if err != nil {
			return n, err
		}
		for _, h := range hs {
			id, ok, err := x.Owner(ctx, h)
			if err != nil {
				return n, err
			}
			if !ok {
				continue
			}
			qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, PersonKey(id))
			if err != nil {
				return n, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
			}
			once := c.Cite + "#" + key
			seen := false
			for _, q := range qs {
				seen = seen || q.Proposal != nil && q.Proposal.Part == ProposalRevisit && q.Proposal.Kind == once
			}
			if seen {
				continue
			}
			summary := "Look again at " + titleOrID(c) + ": " + reason + "."
			if x.ScopeOf != nil {
				if s, ok, err := x.ScopeOf(ctx, h); err == nil && ok {
					heads, hidden, err := x.headlines(ctx, s, name, c.Seen)
					if err != nil {
						return n, err
					}
					var ts []string
					for i, hd := range heads {
						if i == 5 {
							break
						}
						ts = append(ts, titleOrID(hd))
					}
					if len(ts) > 0 || hidden > 0 {
						summary += fmt.Sprintf(" Published in %s since: %s", name, strings.Join(ts, "; "))
						if hidden > 0 {
							summary += fmt.Sprintf(" (and %d you can't open)", hidden)
						}
						summary += "."
					}
				}
			}
			if err := x.Store.PutStewardQuestion(ctx, StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: ProposalAsker, Space: PersonKey(id), At: now.UTC(),
				Question: firstLine("Look again at " + titleOrID(c)), Proposal: &ProposalMeta{Doc: c.Kind + ":" + c.SourceID, Cite: c.Cite, Title: titleOrID(c), Space: name,
					Part: ProposalRevisit, Kind: once, Summary: summary}}); err != nil {
				return n, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
			}
			n++
		}
	}
	return n, nil
}

// decisionsDue are, for space name's stewards, its decisions past their revisit date, and
// those that say when they come back but name no decider to ask.
func (x Stewards) decisionsDue(ctx context.Context, s tenancy.Scope, name string) ([]DecisionDue, error) {
	docs, err := x.decisionDocs(ctx, name)
	if err != nil || len(docs) == 0 {
		return nil, err
	}
	cand := make([]record, 0, len(docs))
	for _, c := range docs {
		cand = append(cand, record{c: c, fm: frontMatter(c.Text), space: name, key: c.Kind + ":" + c.SourceID})
	}
	open, _, err := x.Agent.allowedRecords(ctx, s, cand)
	if err != nil {
		return nil, err
	}
	values, err := x.spaceMetricValues(ctx, name)
	if err != nil {
		return nil, err
	}
	today := x.Now().In(zoneOr(x.Zone)).Format("2006-01-02")
	var out []DecisionDue
	for _, r := range open {
		reason, _ := revisitReason(r.fm, values, today)
		comes := r.fm["revisit_by"] != "" || r.fm["revisit_if"] != ""
		switch {
		case comes && whoOf(r.fm["decider"]) == "":
			out = append(out, DecisionDue{Cite: r.c.Cite, Title: titleOrID(r.c), Reason: "it says when it comes back but names no decider"})
		case reason != "":
			out = append(out, DecisionDue{Cite: r.c.Cite, Title: titleOrID(r.c), Reason: reason})
		}
	}
	return out, nil
}

// RevisitBody is POST /v1/me/proposals/ID/revisit.
type RevisitBody struct {
	Action string `json:"action"` // keep, change or retire
}

// The revisit actions.
const (
	RevisitKeep   = "keep"
	RevisitChange = "change"
	RevisitRetire = "retire"
)

// Revisit is the decider's answer from their own queue: keep ends it; change drafts a
// proposal from the decision, in their own queue, to write and publish; retire asks the
// space's stewards, who retire documents (SB-2801), in their queue. Audited.
func (x Stewards) Revisit(ctx context.Context, s tenancy.Scope, id string, in RevisitBody) (StewardQuestion, error) {
	if err := s.Check(); err != nil || s.Tenant() != x.Agent.Tenant {
		return StewardQuestion{}, ErrNotSteward
	}
	q, found, err := x.Store.GetStewardQuestion(ctx, x.Agent.Tenant, id)
	if err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if !found || q.Space != PersonKey(s.User()) || q.Proposal == nil || q.Proposal.Part != ProposalRevisit {
		return StewardQuestion{}, ErrNotSteward
	}
	if q.Proposal.Done {
		return StewardQuestion{}, fmt.Errorf("%w: answered already", ErrInvalid)
	}
	p := q.Proposal
	now := x.Now().UTC()
	switch strings.ToLower(strings.TrimSpace(in.Action)) {
	case RevisitKeep:
	case RevisitChange:
		email := x.emailOf(ctx, s.User())
		text := "---\ntype: proposal\ndecider: " + email + "\ndecide_by: " + AddWorkingDays(now, DefaultDecideDays, x.Zone).Format("2006-01-02") +
			"\nconsulted: \n---\n# Change: " + p.Title + "\n\nWhat changes in " + p.Title + " [" + p.Title + "], and why.\n"
		if err := x.Store.PutStewardQuestion(ctx, StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Space: PersonKey(s.User()), At: now,
			Question: firstLine("Draft a proposal: change " + p.Title), Thread: &SavedThread{Text: text, Agent: "proposals", Kind: DraftProposal, Doc: p.Doc, Sources: []string{p.Doc}}}); err != nil {
			return StewardQuestion{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
	case RevisitRetire:
		if err := x.Store.PutStewardQuestion(ctx, StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Space: SpaceKey(p.Space), At: now,
			Question: firstLine("Its decider asks to retire " + p.Title), Shared: []SharedCite{{Cite: p.Cite}}}); err != nil {
			return StewardQuestion{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
	default:
		return StewardQuestion{}, fmt.Errorf("%w: action is keep, change or retire", ErrInvalid)
	}
	out, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(q *StewardQuestion) error {
		q.Proposal.Done = true
		q.Reply = &StewardReply{By: s.User(), Text: strings.ToLower(in.Action), Cites: []string{}, At: now}
		return nil
	})
	if err != nil {
		return StewardQuestion{}, err
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: id, State: "revisited", Reason: "decision: " + strings.ToLower(in.Action), Space: p.Space}); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return out, nil
}

// DraftProposal is a proposal drafted from a decision to change, in its decider's queue.
const DraftProposal = "proposal"

// informsOf are the people (emails) who informs names, resolved now: role:NAME holders in
// space name, space:NAME members, and emails as they are.
func (x Stewards) informsOf(ctx context.Context, name string, informs []string) ([]string, error) {
	var out []string
	add := func(e string) {
		e = strings.ToLower(e)
		if e != "" && !contains(out, e) {
			out = append(out, e)
		}
	}
	for _, w := range informs {
		if sp, ok := strings.CutPrefix(w, "space:"); ok {
			if x.Members == nil {
				continue
			}
			ms, err := x.Members(ctx, SpaceKey(sp))
			if err != nil {
				continue // a space the cell doesn't have has no one to tell
			}
			for _, m := range ms {
				add(m)
			}
			continue
		}
		hs, err := x.holdersOf(ctx, name, w)
		if err != nil {
			return nil, err
		}
		for _, h := range hs {
			add(h)
		}
	}
	return out, nil
}

// informsField is a document's informs:, roles, spaces (space:NAME) and emails.
func informsField(fm map[string]string) []string {
	var out []string
	for _, it := range listOf(fm["informs"]) {
		it = strings.ToLower(strings.TrimSpace(it))
		if strings.HasPrefix(it, "space:") {
			out = append(out, it)
		} else if w := whoOf(it); w != "" {
			out = append(out, w)
		}
	}
	return out
}

// InformDecisions tells, once a version, each person a decision or policy of space name
// informs who can open it now, in their own queue (the business tick); it returns the user
// ids told. Someone who can't open it isn't told, and is counted on its status.
func (x Stewards) InformDecisions(ctx context.Context, name string, now time.Time) ([]string, error) {
	lk, ok := x.Agent.Index.(ports.DocLookup)
	if !ok {
		return nil, nil
	}
	chunks, err := lk.Docs(ctx, x.Agent.Tenant, ports.DocQuery{Space: SpaceKey(name)})
	if err != nil {
		return nil, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	var told []string
	for _, c := range firsts(latest(chunks)) {
		fm := frontMatter(c.Text)
		informs := informsField(fm)
		if len(informs) == 0 {
			continue
		}
		people, err := x.informsOf(ctx, name, informs)
		if err != nil {
			return told, err
		}
		for _, e := range people {
			id, can, err := x.personCanOpen(ctx, e, c)
			if err != nil {
				return told, err
			}
			if !can {
				continue
			}
			qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, PersonKey(id))
			if err != nil {
				return told, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
			}
			seen := false
			for _, q := range qs {
				seen = seen || q.Proposal != nil && q.Proposal.Part == ProposalInformed && q.Proposal.Cite == c.Cite
			}
			if seen {
				continue
			}
			if err := x.Store.PutStewardQuestion(ctx, StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: ProposalAsker, Space: PersonKey(id), At: now.UTC(),
				Question: firstLine("For you to know: " + titleOrID(c)), Proposal: &ProposalMeta{Doc: c.Kind + ":" + c.SourceID, Cite: c.Cite, Title: titleOrID(c), Space: name,
					Part: ProposalInformed, Kind: fmt.Sprint(c.Version)}}); err != nil {
				return told, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
			}
			told = append(told, id)
		}
	}
	return told, nil
}

// GotIt is a person saying Got it to a decision or policy they were told of, from their own
// queue: recorded as a read of that version, as a policy's I've read it is (SB-4103).
func (x Stewards) GotIt(ctx context.Context, s tenancy.Scope, id string) error {
	if err := s.Check(); err != nil || s.Tenant() != x.Agent.Tenant {
		return ErrNotSteward
	}
	q, found, err := x.Store.GetStewardQuestion(ctx, x.Agent.Tenant, id)
	if err != nil {
		return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if !found || q.Space != PersonKey(s.User()) || q.Proposal == nil || q.Proposal.Part != ProposalInformed {
		return ErrNotSteward
	}
	if x.Policies == nil {
		return fmt.Errorf("%w: this cell keeps no reads", ErrUnavailable)
	}
	v, _ := strconv.Atoi(q.Proposal.Kind)
	now := x.Now().UTC()
	if err := x.Policies.PutPolicyRead(ctx, PolicyRead{Tenant: x.Agent.Tenant, Space: q.Proposal.Space, Doc: q.Proposal.Doc, User: s.User(), Email: x.emailOf(ctx, s.User()), Version: v, At: now}); err != nil {
		return fmt.Errorf("%w: reads: %v", ErrUnavailable, err)
	}
	if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(q *StewardQuestion) error { q.Proposal.Done = true; return nil }); err != nil {
		return err
	}
	_, err = x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: q.Proposal.Doc, State: "read", Reason: "got it", Space: q.Proposal.Space})
	return err
}

// InformedStatus is GET /v1/spaces/NAME/informed?doc=KIND:ID, for its decider or a steward:
// how many it informs, how many said Got it to this version, who hasn't (named for at most
// MaxInformedNamed people), and how many can't open it.
type InformedStatus struct {
	Doc          string   `json:"doc"`
	Informed     int      `json:"informed"`
	Confirmed    int      `json:"confirmed"`
	NotConfirmed []string `json:"not_confirmed,omitempty"`
	Waiting      int      `json:"waiting"`
	CantOpen     int      `json:"cant_open"`
}

// Informed is a decision's or policy's status for its decider or a steward of space name.
func (x Stewards) Informed(ctx context.Context, s tenancy.Scope, name, doc string) (InformedStatus, error) {
	c, found, err := x.current(ctx, doc)
	if err != nil {
		return InformedStatus{}, err
	}
	if !found {
		return InformedStatus{}, fmt.Errorf("%w: no document %s", ErrInvalid, doc)
	}
	fm := frontMatter(c.Text)
	if !x.isSteward(ctx, s, name) {
		hs, err := x.holdersOf(ctx, name, whoOf(fm["decider"]))
		if err != nil {
			return InformedStatus{}, err
		}
		if !anyIn(hs, x.emailSet(ctx, s.User())) {
			return InformedStatus{}, ErrNotSteward
		}
	}
	if open, err := x.Agent.openAll(ctx, s, []string{doc}); err != nil || !open {
		return InformedStatus{}, ErrNotSteward
	}
	people, err := x.informsOf(ctx, name, informsField(fm))
	if err != nil {
		return InformedStatus{}, err
	}
	out := InformedStatus{Doc: doc, Informed: len(people)}
	var reads []PolicyRead
	if x.Policies != nil {
		if reads, err = x.Policies.PolicyReads(ctx, x.Agent.Tenant, name, doc); err != nil {
			return out, fmt.Errorf("%w: reads: %v", ErrUnavailable, err)
		}
	}
	var not []string
	for _, e := range people {
		_, can, err := x.personCanOpen(ctx, e, c)
		if err != nil {
			return out, err
		}
		switch {
		case !can:
			out.CantOpen++
		case readBy(reads, e, c.Version):
			out.Confirmed++
		default:
			not = append(not, e)
		}
	}
	out.Waiting = len(not)
	if len(people) <= MaxInformedNamed {
		out.NotConfirmed = not
	}
	return out, nil
}
