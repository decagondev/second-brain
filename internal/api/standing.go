package api

import (
	"net/http"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/errs"
)

// Work that starts itself (sb-ask(3), The orchestrator; SB-7701, SB-7702): a plan signed as a
// standing order, withdrawn, or a drafted plan dismissed by its owner.
func (h Legwork) registerStanding(mux *http.ServeMux) {
	mux.HandleFunc("PUT /v1/orchestrator/plans/{id}/standing", h.signStanding)
	mux.HandleFunc("DELETE /v1/orchestrator/plans/{id}/standing", h.withdrawStanding)
	mux.HandleFunc("POST /v1/orchestrator/plans/{id}/dismiss", h.dismissPlan)
	mux.HandleFunc("GET /v1/admin/staff/costs", h.staffCosts)                  // SB-7705
	mux.HandleFunc("GET /v1/spaces/{name}/roles/{role}/review", h.agentReview) // SB-7706
	mux.HandleFunc("POST /v1/spaces/{name}/roles/{role}/review", h.agentReview)
}

func (h Legwork) signStanding(w http.ResponseWriter, r *http.Request) {
	var body ask.StandingRequest
	h.planCall(w, r, &body, "The body must be JSON with every and days.", func(s tenancy.Scope, id string) (ask.WorkPlan, error) {
		return h.Service.SignStanding(r.Context(), s, id, body)
	})
}

// planCall reads body when there is one, then calls call with the plan's id as the caller.
func (h Legwork) planCall(w http.ResponseWriter, r *http.Request, body any, msg string, call func(s tenancy.Scope, id string) (ask.WorkPlan, error)) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	if body != nil && !decode(r, body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "%s", msg))
		return
	}
	out, err := call(s, r.PathValue("id"))
	if err != nil {
		h.orchFail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Legwork) withdrawStanding(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.WithdrawStanding(r.Context(), s, r.PathValue("id"))
	if err != nil {
		h.orchFail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Legwork) dismissPlan(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.DismissPlan(r.Context(), s, r.PathValue("id"))
	if err != nil {
		h.orchFail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Legwork) staffCosts(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.StaffCosts(r.Context(), s, r.URL.Query().Get("month"))
	if err != nil {
		h.orchFail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

// agentReview is GET (the review) and POST (the reviewer's choice) of a role's agent.
func (h Legwork) agentReview(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	name, role := r.PathValue("name"), r.PathValue("role")
	var out ask.MonthlyReview
	var err error
	if r.Method == http.MethodPost {
		var body ask.ReviewChoice
		if !decode(r, &body) {
			h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with choice."))
			return
		}
		out, err = h.Service.DecideReview(r.Context(), s, name, role, body)
	} else {
		out, err = h.Service.ReviewAgent(r.Context(), s, name, role, r.URL.Query().Get("month"))
	}
	if err != nil {
		h.orchFail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}
