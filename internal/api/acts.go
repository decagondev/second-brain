package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/errs"
)

// Agents that act (sb-ask(3), Your agents; SB-7401 to SB-7406): a holder's grants and levels
// for their head, its acts with Do, Stop and Undo, and a work item's act proposed.
func (h Questions) registerActs(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/me/agents/{space}/{role}/grants", h.signGrant)
	mux.HandleFunc("PUT /v1/me/agents/{space}/{role}/level", h.setLevel)
	mux.HandleFunc("DELETE /v1/me/grants/{id}", h.withdrawGrant)
	mux.HandleFunc("GET /v1/spaces/{name}/grants", h.grants)
	mux.HandleFunc("GET /v1/me/acts", h.myActs)
	mux.HandleFunc("POST /v1/me/work/{id}/act", h.proposeAct)
	mux.HandleFunc("POST /v1/me/acts/{id}/do", h.tapAct)
	mux.HandleFunc("POST /v1/me/acts/{id}/stop", h.stopAct)
	mux.HandleFunc("POST /v1/me/acts/{id}/undo", h.undoAct)
}

func (h Questions) actFail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ask.ErrNotFound):
		h.k().out().fail(w, "", errs.New(errs.EPERM, "That isn't yours."))
	case errors.Is(err, ask.ErrNotInRegistry):
		h.k().out().fail(w, "", errs.New(errs.EPERM, "That tool is not in the release's registry."))
	case errors.Is(err, ask.ErrNeverGranted):
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "%s", safeText(err)))
	default:
		h.fail(w, err)
	}
}

// safeText is an error's own validation text, without its sentinel.
func safeText(err error) string {
	msg := err.Error()
	for _, p := range []string{"ask: EINVAL that can never be granted: ", "ask: EINVAL: "} {
		if len(msg) > len(p) && msg[:len(p)] == p {
			return msg[len(p):]
		}
	}
	return "Malformed request."
}

func (h Questions) signGrant(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var req ask.GrantRequest
	if !readJSON(r, &req) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with action, limits, days and reason."))
		return
	}
	req.Space, req.Role = r.PathValue("space"), r.PathValue("role")
	g, err := h.Service.SignGrant(r.Context(), s, req)
	if err != nil {
		h.actFail(w, err)
		return
	}
	h.k().out().ok(w, "", g)
}

func (h Questions) setLevel(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body struct {
		Action string `json:"action"`
		Level  int    `json:"level"`
	}
	if !readJSON(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with action and level."))
		return
	}
	a, err := h.Service.SetLevel(r.Context(), s, r.PathValue("space"), r.PathValue("role"), body.Action, body.Level)
	if err != nil {
		h.actFail(w, err)
		return
	}
	h.k().out().ok(w, "", a)
}

func (h Questions) withdrawGrant(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	g, err := h.Service.WithdrawGrant(r.Context(), s, r.PathValue("id"))
	if err != nil {
		h.actFail(w, err)
		return
	}
	h.k().out().ok(w, "", g)
}

func (h Questions) grants(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	gs, err := h.Service.GrantsOf(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"grants": gs})
}

func (h Questions) myActs(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	as, err := h.Service.MyActs(r.Context(), s)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"acts": as})
}

func (h Questions) proposeAct(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body struct {
		Tool   string          `json:"tool"`
		Target string          `json:"target"`
		Fields json.RawMessage `json:"payload"`
	}
	if !readJSON(r, &body) || body.Tool == "" {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with tool, target and payload."))
		return
	}
	var p ask.ActPayload
	if len(body.Fields) > 0 && json.Unmarshal(body.Fields, &p) != nil {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The payload is text, recipients, amount and fields."))
		return
	}
	a, err := h.Service.ProposeFor(r.Context(), s, r.PathValue("id"), body.Tool, body.Target, p)
	if err != nil {
		h.actFail(w, err)
		return
	}
	h.k().out().ok(w, "", a)
}

func (h Questions) tapAct(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body struct {
		Hash string `json:"payload_sha256"`
	}
	if !readJSON(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with payload_sha256, the payload you approve."))
		return
	}
	a, err := h.Service.TapAct(r.Context(), s, r.PathValue("id"), body.Hash)
	if err != nil {
		h.actFail(w, err)
		return
	}
	h.k().out().ok(w, "", a)
}

func (h Questions) stopAct(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	a, err := h.Service.StopAct(r.Context(), s, r.PathValue("id"))
	if err != nil {
		h.actFail(w, err)
		return
	}
	h.k().out().ok(w, "", a)
}

func (h Questions) undoAct(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	a, err := h.Service.UndoAct(r.Context(), s, r.PathValue("id"))
	if err != nil {
		h.actFail(w, err)
		return
	}
	h.k().out().ok(w, "", a)
}
