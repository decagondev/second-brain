package api

import (
	"errors"
	"net/http"
	"strings"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/errs"
)

// Agents that follow the book (sb-ask(3), Your agents; sb-departments(7); SB-7201 to
// SB-7207): a space's rules and Work board for its members, and a role holder's heads and
// the work waiting on them.
func (h Questions) registerBook(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/spaces/{name}/rules", h.rules)
	mux.HandleFunc("GET /v1/spaces/{name}/work", h.board)
	mux.HandleFunc("GET /v1/me/agents", h.myAgents)
	mux.HandleFunc("PUT /v1/me/agents/{space}/{role}", h.letWork)
	mux.HandleFunc("DELETE /v1/me/agents/{space}/{role}", h.withdraw)
	mux.HandleFunc("GET /v1/me/work", h.myWork)
	mux.HandleFunc("POST /v1/me/work/{id}/answer", h.answerWork)
	mux.HandleFunc("POST /v1/me/work/{id}/accept", h.acceptWork)
	mux.HandleFunc("POST /v1/me/work/{id}/discard", h.discardWork)
}

// ruleMsg is a rule block's message: the rule's sentence and what broke it, never the output.
func ruleMsg(err error) string {
	msg := err.Error()
	if i := strings.Index(msg, ask.ErrRuleBlocked.Error()+": "); i >= 0 {
		return "A company rule stopped this: " + msg[i+len(ask.ErrRuleBlocked.Error())+2:]
	}
	return "A company rule stopped this."
}

func (h Questions) rules(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.Rules(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Questions) board(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.Board(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Questions) myAgents(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.MyAgents(r.Context(), s)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"roles": out})
}

func (h Questions) letWork(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	si, err := h.Service.LetWork(r.Context(), s, r.PathValue("space"), r.PathValue("role"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"space": si.Space, "role": si.Role, "working": true})
}

func (h Questions) withdraw(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	if err := h.Service.Withdraw(r.Context(), s, r.PathValue("space"), r.PathValue("role")); err != nil {
		if errors.Is(err, ask.ErrNotFound) {
			h.k().out().fail(w, "", errs.New(errs.EPERM, "You haven't let that head work as you."))
			return
		}
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"space": r.PathValue("space"), "role": r.PathValue("role"), "working": false})
}

func (h Questions) myWork(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.MyWork(r.Context(), s)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"items": out})
}

func (h Questions) workFail(w http.ResponseWriter, err error) {
	if errors.Is(err, ask.ErrNotFound) {
		h.k().out().fail(w, "", errs.New(errs.EPERM, "That work item doesn't wait on you."))
		return
	}
	h.fail(w, err)
}

func (h Questions) answerWork(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body struct{ Text string }
	if !readJSON(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with text, your answer."))
		return
	}
	it, err := h.Service.AnswerWork(r.Context(), s, r.PathValue("id"), body.Text)
	if err != nil {
		h.workFail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"id": it.ID, "state": it.State, "outcome": it.Outcome})
}

func (h Questions) acceptWork(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body struct {
		Edited bool
		Text   string // SB-7406: the result as the person edited it
	}
	if r.ContentLength > 0 && !readJSON(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body, if any, must be JSON with edited or text."))
		return
	}
	it, err := h.Service.AcceptEdited(r.Context(), s, r.PathValue("id"), body.Edited, body.Text)
	if err != nil {
		h.workFail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"id": it.ID, "state": it.State, "outcome": it.Outcome})
}

func (h Questions) discardWork(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	it, err := h.Service.DiscardWork(r.Context(), s, r.PathValue("id"))
	if err != nil {
		h.workFail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"id": it.ID, "state": it.State, "outcome": it.Outcome})
}
