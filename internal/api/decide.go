package api

import (
	"encoding/json"
	"net/http"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/errs"
)

// Decide and change (sb-api(3), Under a space; SB-7001 to SB-7007): a space's chart of who
// decides what, its proposals, the decider's and the consulted people's parts in them from
// their own queues, decisions to look at again or to know, a problem brief for an issue,
// and the team health check.
func (h Questions) registerDecide(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/spaces/{name}/decision-rights", h.decisionRights)
	mux.HandleFunc("GET /v1/spaces/{name}/open-proposals", h.openProposals)
	mux.HandleFunc("GET /v1/spaces/{name}/informed", h.informed)
	mux.HandleFunc("POST /v1/spaces/{name}/issues/{id}/brief", h.brief)
	mux.HandleFunc("GET /v1/spaces/{name}/health-check", h.healthCheck)
	mux.HandleFunc("POST /v1/spaces/{name}/health-check", h.answerHealth)
	mux.HandleFunc("POST /v1/me/proposals/{id}/input", h.proposalOp("input"))
	mux.HandleFunc("POST /v1/me/proposals/{id}/answer", h.proposalOp("answer"))
	mux.HandleFunc("POST /v1/me/proposals/{id}/decide", h.proposalOp("decide"))
	mux.HandleFunc("POST /v1/me/proposals/{id}/revisit", h.proposalOp("revisit"))
	mux.HandleFunc("POST /v1/me/proposals/{id}/got-it", h.proposalOp("got-it"))
}

func (h Questions) decisionRights(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.DecisionRights(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Questions) openProposals(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.OpenProposals(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Questions) informed(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.Informed(r.Context(), s, r.PathValue("name"), r.URL.Query().Get("doc"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Questions) brief(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	q, err := h.Service.BriefIssue(r.Context(), s, r.PathValue("name"), r.PathValue("id"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"id": q.ID, "text": q.Thread.Text})
}

func (h Questions) healthCheck(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.HealthOf(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Questions) answerHealth(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body ask.HealthAnswer
	if !readJSON(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, `The body must be JSON such as {"ratings": ["green", "amber", …]}.`))
		return
	}
	if err := h.Service.AnswerHealth(r.Context(), s, r.PathValue("name"), body); err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"answered": true})
}

// proposalOp is POST /v1/me/proposals/ID/{input|answer|decide|revisit|got-it}, each on an
// item of the caller's own queue.
func (h Questions) proposalOp(op string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { h.proposalDo(w, r, op) }
}

func (h Questions) proposalDo(w http.ResponseWriter, r *http.Request, op string) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	var raw json.RawMessage
	if r.ContentLength != 0 && !readJSON(r, &raw) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON."))
		return
	}
	decode := func(v any) bool {
		if len(raw) == 0 {
			return true
		}
		if json.Unmarshal(raw, v) != nil {
			h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON."))
			return false
		}
		return true
	}
	var out any
	var err error
	switch op {
	case "input":
		var b ask.InputBody
		if !decode(&b) {
			return
		}
		out, err = h.Service.GiveInput(r.Context(), s, id, b)
	case "answer":
		var b ask.AnswerBody
		if !decode(&b) {
			return
		}
		out, err = h.Service.AnswerObjections(r.Context(), s, id, b)
	case "decide":
		var b ask.DecideBody
		if !decode(&b) {
			return
		}
		out, err = h.Service.DecideProposal(r.Context(), s, id, b)
	case "revisit":
		var b ask.RevisitBody
		if !decode(&b) {
			return
		}
		var q ask.StewardQuestion
		q, err = h.Service.Revisit(r.Context(), s, id, b)
		out = map[string]any{"id": q.ID, "reply": q.Reply}
	case "got-it":
		err = h.Service.GotIt(r.Context(), s, id)
		out = map[string]any{"id": id, "read": true}
	default:
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "No such action; use input, answer, decide, revisit or got-it."))
		return
	}
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}
