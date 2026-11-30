package ask

import (
	"context"
	"fmt"
	"sort"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// Rehearse before you hand over (sb-agents(7), Rehearsals; SB-7307): a space's requests of the
// last 30 days that a person answered are replayed through its head as shadow runs, as the
// head's person: nothing is queued, sent or kept beyond the rehearsal's record. Code compares
// each with what the person did: whether the head would have had to ask, whether a rule
// would have blocked it, and whether it cites what the person cited. The record holds counts
// and ids only, and SB-7402 reads its agreement rate.

// RehearsalDays is how far back a rehearsal replays.
const RehearsalDays = 30

// MaxRehearsal is the most cases one rehearsal replays.
const MaxRehearsal = 50

// The verdicts of a rehearsal's case.
const (
	VerdictAgree   = "agree"
	VerdictDiffer  = "differ"
	VerdictAsk     = "ask"
	VerdictBlocked = "blocked"
)

// Rehearsal is one rehearsal's record: counts and ids, no text.
type Rehearsal struct {
	ID      string          `json:"id"`
	Tenant  string          `json:"tenant"`
	Space   string          `json:"space"`
	Head    string          `json:"head"`
	Role    string          `json:"role"`
	By      string          `json:"by"`
	At      time.Time       `json:"at"`
	From    string          `json:"from"`
	Cases   int             `json:"cases"`
	Agree   int             `json:"agree"`
	Asks    int             `json:"asks"`
	Blocked int             `json:"blocked"`
	Differ  int             `json:"differ"`
	Rate    float64         `json:"rate"` // agree over cases, 0 to 1
	Items   []RehearsalCase `json:"items"`
}

// RehearsalCase is one replayed request, by id.
type RehearsalCase struct {
	Ref     string `json:"ref"`
	Verdict string `json:"verdict"`
}

// Rehearse replays space name's last 30 days of answered requests through the head of role
// ("" for its first), for one of its stewards or the role's holder (SB-7307).
func (x Stewards) Rehearse(ctx context.Context, s tenancy.Scope, name, role string) (Rehearsal, error) {
	if err := x.member(ctx, s, name); err != nil {
		return Rehearsal{}, err
	}
	h, why, err := x.HeadOf(ctx, name, role)
	if err != nil {
		return Rehearsal{}, err
	}
	if why == WhyNotHired { // SB-7504: a job agent rehearses before anyone hires it
		if m, _, found, merr := x.roleMeta(ctx, name, role); merr != nil {
			return Rehearsal{}, merr
		} else if found {
			if h, why, err = x.headOf(ctx, name, m, false); err != nil {
				return Rehearsal{}, err
			}
		}
	}
	if why != "" {
		return Rehearsal{}, fmt.Errorf("%w: the head can't rehearse: %s", ErrInvalid, why)
	}
	if _, _, notSteward := x.steward(ctx, s, name); notSteward != nil && h.User != s.User() {
		return Rehearsal{}, ErrNotSteward
	}
	if x.Work == nil {
		return Rehearsal{}, fmt.Errorf("%w: this cell keeps no rehearsals", ErrUnavailable)
	}
	hctx, hs, ok := x.headScope(ctx, h)
	if !ok {
		return Rehearsal{}, fmt.Errorf("%w: the head's person isn't active", ErrInvalid)
	}
	hctx = withShadow(hctx, headPrompt(h.Agent)) // nothing it does is kept (SB-4704)
	now := x.Now().UTC()
	from := now.AddDate(0, 0, -RehearsalDays)
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return Rehearsal{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	sort.Slice(qs, func(i, j int) bool { return qs[i].At.After(qs[j].At) })
	rules, err := x.RulesFor(ctx, name)
	if err != nil {
		return Rehearsal{}, err
	}
	r := Rehearsal{ID: x.NewID("rh_"), Tenant: x.Agent.Tenant, Space: name, Head: h.Agent, Role: h.Role, By: s.User(), At: now, From: from.Format("2006-01-02"), Items: []RehearsalCase{}}
	for _, q := range qs {
		if q.Request == nil || q.Reply == nil || q.At.Before(from) || len(r.Items) == MaxRehearsal {
			continue
		}
		v, err := x.rehearseOne(hctx, hs, h, name, q, rules)
		if err != nil {
			return Rehearsal{}, err
		}
		r.Items = append(r.Items, RehearsalCase{Ref: q.ID, Verdict: v})
		switch v {
		case VerdictAgree:
			r.Agree++
		case VerdictAsk:
			r.Asks++
		case VerdictBlocked:
			r.Blocked++
		default:
			r.Differ++
		}
	}
	r.Cases = len(r.Items)
	if r.Cases > 0 {
		r.Rate = float64(r.Agree) / float64(r.Cases)
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: r.ID, State: "rehearsed",
		Reason: fmt.Sprintf("head %s: %d of %d agree", h.Agent, r.Agree, r.Cases), Space: auditSpace(SpaceKey(name))}); err != nil {
		return Rehearsal{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return r, x.Work.PutRehearsal(ctx, r)
}

// headPrompt is the prompt a head answers with.
func headPrompt(agent string) string {
	if d, ok := Heads[agent]; ok {
		return d.Prompt
	}
	if d, ok := Jobs[agent]; ok {
		return d.Prompt
	}
	return "answer"
}

// rehearseOne replays one answered request as the head would have drafted it: following a
// precedent when one fits, cited, checked against the rules by code (no one is told), and
// compared with the person's reply by the documents both cite.
func (x Stewards) rehearseOne(ctx context.Context, s tenancy.Scope, h Head, name string, q StewardQuestion, rules []Rule) (string, error) {
	var docs []string
	p, err := x.precedentFor(ctx, s, name, FromRequest, q.Request.Category, q.Question)
	if err != nil {
		return "", err
	}
	if p != nil {
		docs = []string{docKey(p.Cite)}
	}
	resp, err := x.Agent.Ask(ctx, s, Request{Agent: agentOf(h.Agent), Question: q.Question, Documents: docs})
	if err != nil {
		return VerdictAsk, nil //nolint:nilerr // a request the head couldn't draft is one it would have asked about
	}
	cites := citesOf(resp)
	if len(cites) == 0 {
		return VerdictAsk, nil
	}
	if Blocks(rules, Output{Agent: h.Agent, Head: true, Text: DraftText(resp.Answer), Label: resp.Label}) {
		return VerdictBlocked, nil
	}
	theirs := map[string]bool{}
	for _, c := range q.Reply.Cites {
		theirs[docKey(c)] = true
	}
	for _, c := range cites {
		if theirs[docKey(c)] {
			return VerdictAgree, nil
		}
	}
	return VerdictDiffer, nil // including a person who answered from what they knew, citing nothing
}

// Rehearsals are space name's rehearsals, newest first, for a member.
func (x Stewards) Rehearsals(ctx context.Context, s tenancy.Scope, name string) ([]Rehearsal, error) {
	if err := x.member(ctx, s, name); err != nil {
		return nil, err
	}
	if x.Work == nil {
		return []Rehearsal{}, nil
	}
	rs, err := x.Work.Rehearsals(ctx, x.Agent.Tenant, name)
	if err != nil {
		return nil, fmt.Errorf("%w: rehearsals: %v", ErrUnavailable, err)
	}
	sort.Slice(rs, func(i, j int) bool { return rs[i].At.After(rs[j].At) })
	return rs, nil
}
