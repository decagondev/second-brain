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

// The issues list (sb-ask(3), Issues; SB-6605): what a team needs to solve, kept as items in
// its stewards' queue like a question or a request, so claims, notices and the audit work
// the same. A member raises one; a metric red two periods running, a goal at risk and an
// overdue wait propose one, once. Stewards rank the list and mark an issue solved with
// the decision that solved it. An issue never climbs the tree: it is the team's to work.

// IssueAsker is the asker of an issue the brain proposed itself.
const IssueAsker = "sys_business"

// IssueMeta marks a steward question as an issue.
type IssueMeta struct {
	// Rank is its place on the list, 1 first; 0 is not ranked yet.
	Rank int `json:"rank,omitempty"`
	// From is what proposed it: metric:KIND:ID, goal:KIND:ID or wait:ID; "" for a person.
	From string `json:"from,omitempty"`
	// Solved is set once a steward marks it solved; Proposed is a meeting's suggestion that
	// it was, waiting for a steward (SB-6607).
	Solved   *IssueSolved `json:"solved,omitempty"`
	Proposed *IssueSolved `json:"proposed,omitempty"`
}

// IssueSolved is what solved an issue: a decision the steward can open, and when.
type IssueSolved struct {
	By       string    `json:"by,omitempty"`
	Decision string    `json:"decision,omitempty"` // a cite, or the transcript's KIND:ID when proposed
	At       time.Time `json:"at"`
}

// RaiseIssue puts a member's issue in space name's queue, with the cites they chose to
// share (each one they can open now).
func (x Stewards) RaiseIssue(ctx context.Context, s tenancy.Scope, name, text string, cites []string) (StewardQuestion, error) {
	q, err := question(s, x.Agent.Tenant, text)
	if err != nil {
		return StewardQuestion{}, err
	}
	if err := x.member(ctx, s, name); err != nil {
		return StewardQuestion{}, err
	}
	if _, _, ok := x.Facts(SpaceKey(name)); !ok {
		return StewardQuestion{}, fmt.Errorf("%w: nobody looks after issues here", ErrInvalid)
	}
	shared, err := x.shared(ctx, s, cites)
	if err != nil {
		return StewardQuestion{}, err
	}
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: q, Space: SpaceKey(name), At: x.Now().UTC(),
		Issue: &IssueMeta{}, Shared: shared}
	return sq, x.putIssue(ctx, s.User(), sq, "issue raised")
}

// ProposeIssue puts an issue the brain noticed in space name's queue, once for from: an
// open or solved issue with the same From already there proposes nothing. text names only
// what proposed it (a metric's or goal's title), never a document's words.
func (x Stewards) ProposeIssue(ctx context.Context, name, from, text string) (bool, error) {
	if _, _, ok := x.Facts(SpaceKey(name)); !ok {
		return false, nil
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return false, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	for _, q := range qs {
		if q.Issue != nil && q.Issue.From == from && (q.Issue.Solved == nil || x.Now().Sub(q.Issue.Solved.At) < 28*24*time.Hour) {
			return false, nil
		}
	}
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: IssueAsker, Question: firstLine(text), Space: SpaceKey(name),
		At: x.Now().UTC(), Issue: &IssueMeta{From: from}}
	return true, x.putIssue(ctx, IssueAsker, sq, "issue proposed")
}

func (x Stewards) putIssue(ctx context.Context, actor string, sq StewardQuestion, reason string) error {
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: actor, Kind: "access", Subject: sq.ID, State: "asked",
		PayloadSHA256: hashOf(sq.Question), Reason: reason, Space: auditSpace(sq.Space)}); err != nil {
		return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
		return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	return nil
}

// IssueView is one issue on the list, for the space's stewards.
type IssueView struct {
	ID       string       `json:"id"`
	Text     string       `json:"text"`
	At       time.Time    `json:"at"`
	Rank     int          `json:"rank,omitempty"`
	From     string       `json:"from,omitempty"`
	Raised   bool         `json:"raised"` // a person raised it; false is the brain's proposal
	Solved   *IssueSolved `json:"solved,omitempty"`
	Proposed *IssueSolved `json:"proposed,omitempty"`
	Shared   []SharedCite `json:"shared,omitempty"`
}

// IssuesResponse is GET /v1/spaces/NAME/issues: open issues ranked first, then unranked
// newest first, then the solved ones of the last 28 days.
type IssuesResponse struct {
	Space  string      `json:"space"`
	Open   []IssueView `json:"open"`
	Solved []IssueView `json:"solved"`
}

// Issues is space name's issues list, for its stewards.
func (x Stewards) Issues(ctx context.Context, s tenancy.Scope, name string) (IssuesResponse, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return IssuesResponse{}, err
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return IssuesResponse{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	out := IssuesResponse{Space: name, Open: []IssueView{}, Solved: []IssueView{}}
	now := x.Now()
	for _, q := range qs {
		if q.Issue == nil || (q.Thread != nil && q.Thread.Discarded) {
			continue
		}
		v := IssueView{ID: q.ID, Text: q.Question, At: q.At, Rank: q.Issue.Rank, From: q.Issue.From, Raised: q.Asker != IssueAsker,
			Solved: q.Issue.Solved, Proposed: q.Issue.Proposed}
		if v.Shared, _, err = x.sharedView(ctx, s, q.Shared); err != nil {
			return out, err
		}
		if q.Issue.Solved != nil {
			if now.Sub(q.Issue.Solved.At) < 28*24*time.Hour {
				out.Solved = append(out.Solved, v)
			}
			continue
		}
		out.Open = append(out.Open, v)
	}
	sortIssues(out.Open)
	sort.SliceStable(out.Solved, func(i, j int) bool { return out.Solved[i].Solved.At.After(out.Solved[j].Solved.At) })
	return out, nil
}

func sortIssues(vs []IssueView) {
	sort.SliceStable(vs, func(i, j int) bool {
		a, b := vs[i], vs[j]
		if (a.Rank > 0) != (b.Rank > 0) {
			return a.Rank > 0
		}
		if a.Rank != b.Rank {
			return a.Rank < b.Rank
		}
		return a.At.After(b.At)
	})
}

// MaxIssueRank is the highest rank a steward may give.
const MaxIssueRank = 99

// IssueChange is a steward's change to one issue: a rank, or solved with a decision.
type IssueChange struct {
	Rank     *int   `json:"rank,omitempty"`
	Decision string `json:"decision,omitempty"`
	Solved   bool   `json:"solved,omitempty"`
}

// ChangeIssue ranks an issue of space name, or marks it solved with a decision the steward
// can open now; audited.
func (x Stewards) ChangeIssue(ctx context.Context, s tenancy.Scope, name, id string, ch IssueChange) (StewardQuestion, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return StewardQuestion{}, err
	}
	if ch.Rank != nil && (*ch.Rank < 0 || *ch.Rank > MaxIssueRank) {
		return StewardQuestion{}, fmt.Errorf("%w: a rank of 0 to %d", ErrInvalid, MaxIssueRank)
	}
	if ch.Solved {
		if strings.TrimSpace(ch.Decision) == "" {
			return StewardQuestion{}, fmt.Errorf("%w: name the decision that solved it", ErrInvalid)
		}
		if !strings.Contains(ch.Decision, "@") { // KIND:ID: its latest version
			ch.Decision = x.Agent.latestCite(ctx, ch.Decision)
		}
		open, _, err := x.Agent.CheckCites(ctx, s, []string{ch.Decision})
		if err != nil {
			return StewardQuestion{}, err
		}
		if len(open) != 1 {
			return StewardQuestion{}, fmt.Errorf("%w: the decision must be a document you can open", ErrInvalid)
		}
	}
	if _, err := x.question(ctx, name, id); err != nil {
		return StewardQuestion{}, err
	}
	now := x.Now().UTC()
	q, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(q *StewardQuestion) error {
		if q.Issue == nil {
			return fmt.Errorf("%w: not an issue", ErrInvalid)
		}
		if ch.Rank != nil {
			q.Issue.Rank = *ch.Rank
		}
		if ch.Solved {
			q.Issue.Solved, q.Issue.Proposed = &IssueSolved{By: s.User(), Decision: ch.Decision, At: now}, nil
		}
		return nil
	})
	if err != nil {
		return StewardQuestion{}, err
	}
	state := "ranked"
	if ch.Solved {
		state = "solved"
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: id, State: state,
		Reason: "issue " + state, Space: name}); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return q, nil
}

// latestCite is the cite of a document's (KIND:ID) newest indexed version, or key itself
// when it isn't indexed.
func (a Agent) latestCite(ctx context.Context, key string) string {
	lk, ok := a.Index.(ports.DocLookup)
	if !ok {
		return key
	}
	kind, id, _ := strings.Cut(key, ":")
	cs, err := lk.Docs(ctx, a.Tenant, ports.DocQuery{Refs: []ports.SourceRef{{Kind: kind, ID: id}}})
	if err != nil || len(cs) == 0 {
		return key
	}
	return latest(cs)[0].Cite
}
