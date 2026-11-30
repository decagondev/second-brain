package api

import (
	"errors"
	"net/http"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/errs"
)

// An agent for every job (sb-ask(3), Your agents; sb-departments(7), Roles and the
// accountability chart; SB-7502, SB-7504, SB-7505): a role's coverage, hiring a job agent
// through a decision, and a manager covering a vacant seat.
func (h Questions) registerStaff(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/spaces/{name}/roles/{role}/coverage", h.coverage)
	mux.HandleFunc("POST /v1/spaces/{name}/roles/{role}/hire", h.proposeHire)
	mux.HandleFunc("GET /v1/spaces/{name}/hires", h.hires)
	mux.HandleFunc("POST /v1/spaces/{name}/hires/{id}/decide", h.decideHire)
	mux.HandleFunc("POST /v1/me/grants/{id}/cosign", h.cosign)         // SB-7602
	mux.HandleFunc("POST /v1/agents/stop/{agent}", h.stopAgent(false)) // SB-7704
	mux.HandleFunc("POST /v1/agents/undo-all/{agent}", h.stopAgent(true))
	mux.HandleFunc("PUT /v1/me/agents/{space}/{role}/cover", h.cover)
	mux.HandleFunc("DELETE /v1/me/agents/{space}/{role}/cover", h.cover)
}

func (h Questions) coverage(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.Coverage(r.Context(), s, r.PathValue("name"), r.PathValue("role"))
	if err != nil {
		if errors.Is(err, ask.ErrNotFound) {
			h.k().out().fail(w, "", errs.New(errs.EPERM, "No role by that name that you can open."))
			return
		}
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Questions) proposeHire(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body ask.HireRequest
	if !decode(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with agent."))
		return
	}
	out, err := h.Service.ProposeHire(r.Context(), s, r.PathValue("name"), r.PathValue("role"), body.Agent)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Questions) hires(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.HiresOf(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"hires": out})
}

func (h Questions) decideHire(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body ask.HireDecision
	if !decode(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with yes."))
		return
	}
	out, err := h.Service.DecideHire(r.Context(), s, r.PathValue("name"), r.PathValue("id"), body.Yes)
	if err != nil {
		if errors.Is(err, ask.ErrNotFound) {
			h.k().out().fail(w, "", errs.New(errs.EPERM, "No hiring by that id in this space."))
			return
		}
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

// cover is PUT (cover the seat) and DELETE (end the cover).
func (h Questions) cover(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	space, role := r.PathValue("space"), r.PathValue("role")
	out := map[string]any{"space": space, "role": role, "covering": r.Method == http.MethodPut}
	var err error
	if r.Method == http.MethodPut {
		var c ask.StandIn
		c, err = h.Service.CoverSeat(r.Context(), s, space, role)
		out["until"] = c.Until
	} else if err = h.Service.Uncover(r.Context(), s, space, role); errors.Is(err, ask.ErrNotFound) {
		h.k().out().fail(w, "", errs.New(errs.EPERM, "You don't cover that seat."))
		return
	}
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

// cosign is a grant's decider signing it too (SB-7602).
func (h Questions) cosign(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	g, err := h.Service.CosignGrant(r.Context(), s, r.PathValue("id"))
	if err != nil {
		if errors.Is(err, ask.ErrNotFound) {
			h.k().out().fail(w, "", errs.New(errs.EPERM, "No grant by that id."))
			return
		}
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", g)
}

// stopAgent is Stop this agent, or Undo all (SB-7704, LAW-41).
func (h Questions) stopAgent(undo bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, ok := h.k().scope(w, r)
		if !ok {
			return
		}
		var body struct {
			Reason string `json:"reason"`
			Days   int    `json:"days"`
		}
		if r.ContentLength > 0 && !decode(r, &body) {
			h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body, if any, must be JSON with reason and days."))
			return
		}
		var out ask.StopReport
		var err error
		if undo {
			out, err = h.Service.UndoAll(r.Context(), s, r.PathValue("agent"), body.Days)
		} else {
			out, err = h.Service.StopAgent(r.Context(), s, r.PathValue("agent"), body.Reason, body.Days)
		}
		if err != nil {
			h.fail(w, err)
			return
		}
		h.k().out().ok(w, "", out)
	}
}
