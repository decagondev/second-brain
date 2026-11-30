package ask

import (
	"context"
	"fmt"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// Ask another department's agent, and what the agents learn (sb-agents(7), Agents that know
// the company; SB-7906, SB-7907).
//
// A job agent's item may ask one other department's head a read-only question, as the
// item's own person in that space (LAW-27): the answer is cited and checked like any answer,
// and joins the item. It is never an act, a handoff or a delegation (LAW-38), the head asked
// can't ask on, and an item asks at most MaxItemConsults times. A space may turn this off
// for its own agents (sb-space(5) consult: false).
//
// When a person answers an agent's question and an item of the same space asked the same in
// the last LearnDays, a note with their answer is drafted for the space's stewards to
// publish, so the next agent and person find it in the brain. No agent publishes anything.

// Limits of consults and learning.
const (
	MaxItemConsults = 2
	LearnDays       = 30
	learnShare      = 0.5 // of the question's words another one has
)

// ItemConsult is one question an item asked another department.
type ItemConsult struct {
	Space    string    `json:"space"`
	Agent    string    `json:"agent"`
	Question string    `json:"question"`
	Answer   string    `json:"answer"`
	Cites    []string  `json:"cites"`
	Trace    string    `json:"trace,omitempty"`
	At       time.Time `json:"at"`
}

// ConsultRequest is POST /v1/me/work/ID/consult.
type ConsultRequest struct {
	Space    string `json:"space"`
	Question string `json:"question"`
}

// ConsultFor is the person an item waits on having its job agent ask space's head one
// question (SB-7906), as them.
func (x Stewards) ConsultFor(ctx context.Context, s tenancy.Scope, id string, req ConsultRequest) (ItemConsult, error) {
	w, err := x.myItem(ctx, s, id)
	if err != nil {
		return ItemConsult{}, err
	}
	q := strings.TrimSpace(req.Question)
	if q == "" {
		return ItemConsult{}, fmt.Errorf("%w: a consult asks a question", ErrInvalid)
	}
	switch {
	case !IsJob(w.Head):
		return ItemConsult{}, fmt.Errorf("%w: only a job agent's item asks another department", ErrInvalid)
	case req.Space == w.Space:
		return ItemConsult{}, fmt.Errorf("%w: ask another department", ErrInvalid)
	case x.Consult != nil && !x.Consult(w.Space):
		return ItemConsult{}, fmt.Errorf("%w: %s's agents don't ask other departments", ErrInvalid, w.Space)
	case len(w.Consults) >= MaxItemConsults:
		return ItemConsult{}, fmt.Errorf("%w: an item asks at most %d times", ErrInvalid, MaxItemConsults)
	}
	h, why, err := x.HeadOf(ctx, req.Space, "")
	if err != nil {
		return ItemConsult{}, err
	}
	if why != "" {
		return ItemConsult{}, fmt.Errorf("%w: %s's head doesn't work now: %s", ErrInvalid, req.Space, why)
	}
	if x.Rescope == nil {
		return ItemConsult{}, fmt.Errorf("%w: this cell can't ask as a person", ErrUnavailable)
	}
	cctx, cs, err := x.Rescope(ctx, s.User(), SpaceKey(req.Space), false) // the item's person, there (LAW-27)
	if err != nil {
		return ItemConsult{}, fmt.Errorf("%w: you aren't a member of %s", ErrNotMember, req.Space)
	}
	resp, err := x.Agent.Ask(cctx, cs, Request{Agent: agentOf(h.Agent), Question: q})
	if err != nil {
		return ItemConsult{}, err
	}
	c := ItemConsult{Space: req.Space, Agent: h.Agent, Question: firstLine(q), Answer: DraftText(resp.Answer), Cites: citesOf(resp), Trace: resp.Trace, At: x.Now().UTC()}
	if c.Cites == nil {
		c.Cites = []string{}
	}
	w.Consults = append(w.Consults, c)
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: w.ID, State: "work_consulted",
		Reason: "asked " + h.Agent + " in " + req.Space, PayloadSHA256: hashOf(q), Space: auditSpace(SpaceKey(w.Space))}); err != nil {
		return ItemConsult{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return c, x.putWork(ctx, &w)
}

// AnsweredQuestion is a question an agent asked its person, and their answer (SB-7907).
type AnsweredQuestion struct {
	Question string    `json:"question"`
	Answer   string    `json:"answer"`
	At       time.Time `json:"at"`
}

// DraftLearned is the kind of a note drafted from answers people gave agents.
const DraftLearned = "learned"

// learn keeps an answer on its item and, when another item of the space was asked the same
// in the last LearnDays, drafts a note with the answer for its stewards, once a question.
func (x Stewards) learn(ctx context.Context, s tenancy.Scope, w *WorkItem, question, answer string) error {
	now := x.Now().UTC()
	asked := w.Title + ": " + question
	w.Answered = append(w.Answered, AnsweredQuestion{Question: asked, Answer: answer, At: now})
	items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, w.Space)
	if err != nil {
		return fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	var before *WorkItem
	for i := range items {
		if items[i].ID == w.ID || items[i].Space != w.Space {
			continue
		}
		for _, a := range items[i].Answered {
			if now.Sub(a.At) < LearnDays*24*time.Hour && wordShare(asked, a.Question) >= learnShare && wordShare(a.Question, asked) >= learnShare {
				before = &items[i]
			}
		}
	}
	if before == nil {
		return nil
	}
	title := firstLine("What people told the agents: " + w.Title)
	queue, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(w.Space))
	if err != nil {
		return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	for _, q := range queue {
		if q.Thread != nil && q.Thread.Kind == DraftLearned && q.Question == title {
			return nil
		}
	}
	text := "Asked: " + w.Title + "\n\n" + answer + "\n\nAnswered by a person for " + w.ID + " and asked before in " + before.ID + "."
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: title, Space: SpaceKey(w.Space), At: now,
		Thread: &SavedThread{Text: text, Agent: w.Head, Kind: DraftLearned, Release: x.Agent.Release, Asked: w.Title}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: sq.ID, State: "drafted",
		PayloadSHA256: hashOf(text), Reason: "a note from answers people gave agents", Space: auditSpace(sq.Space)}); err != nil {
		return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
		return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	return nil
}
