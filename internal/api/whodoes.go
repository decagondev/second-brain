package api

import (
	"net/http"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/errs"
)

// Who does what (sb-api(3), Under a space; SB-6701 to SB-6705): a space's roles, questions
// to a role and its holders' replies, and the stewards' move of a role's open items.
func (h Questions) registerRoles(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/spaces/{name}/roles", h.roles)
	mux.HandleFunc("POST /v1/spaces/{name}/roles/{role}/questions", h.askRole)
	mux.HandleFunc("POST /v1/spaces/{name}/roles/{role}/questions/{id}/reply", h.replyRole)
	mux.HandleFunc("GET /v1/me/roles", h.myRoles)
	mux.HandleFunc("POST /v1/spaces/{name}/handovers/{id}/move", h.moveRole)
	mux.HandleFunc("GET /v1/spaces/{name}/procedures", h.procedures)
}

func (h Questions) procedures(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	ps, hidden, err := h.Service.Procedures(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"procedures": ps, "hidden": hidden})
}

func (h Questions) roles(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	rs, err := h.Service.Roles(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", rs)
}

func (h Questions) askRole(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body struct {
		Text  string
		Cites []string
	}
	if !readJSON(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with the question's text."))
		return
	}
	q, err := h.Service.AskRole(r.Context(), s, r.PathValue("name"), r.PathValue("role"), body.Text, body.Cites)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"id": q.ID, "to": r.PathValue("name"), "role": q.Role.Name})
}

func (h Questions) replyRole(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body struct {
		Text  string
		Cites []string
	}
	if !readJSON(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with the reply's text."))
		return
	}
	q, err := h.Service.ReplyAsRole(r.Context(), s, r.PathValue("name"), r.PathValue("id"), body.Text, body.Cites)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"id": q.ID, "reply": q.Reply})
}

func (h Questions) myRoles(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	rs, err := h.Service.MyRoles(r.Context(), s)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"roles": rs})
}

func (h Questions) moveRole(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	q, err := h.Service.MoveRoleWork(r.Context(), s, r.PathValue("name"), r.PathValue("id"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"id": q.ID, "handover": q.Handover})
}

// Procedures you run (SB-6703, SB-6704): start a run (or the one a steward was offered),
// see one, and end a step with a note or as skipped.
func (h Legwork) registerRuns(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/spaces/{name}/runs", h.startRun)
	mux.HandleFunc("GET /v1/spaces/{name}/runs/{id}", h.getRun)
}

func (h Legwork) startRun(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body struct {
		Doc   string `json:"doc"`
		Offer string `json:"offer"`
		Agent bool   `json:"agent"` // SB-7202: its head does the agent steps
	}
	if !decode(r, &body) || (body.Doc == "") == (body.Offer == "") {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with a procedure's doc (KIND:ID), or the offer to start."))
		return
	}
	var v ask.RunView
	var err error
	switch {
	case body.Offer != "":
		v, err = h.Service.StartOffered(r.Context(), s, r.PathValue("name"), body.Offer)
	case body.Agent:
		v, err = h.Service.StartAgentRun(r.Context(), s, r.PathValue("name"), body.Doc)
	default:
		v, err = h.Service.StartRun(r.Context(), s, r.PathValue("name"), body.Doc)
	}
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", v)
}

func (h Legwork) getRun(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	v, err := h.Service.ProcedureRun(r.Context(), s, r.PathValue("name"), r.PathValue("id"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", v)
}
