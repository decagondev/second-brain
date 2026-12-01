package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/errs"
)

// One orchestrator, every department (sb-ask(3), The orchestrator; sb-admin(3), The control
// room; SB-7301 to SB-7307): the operator's plans, talk, morning brief and control room; a
// head's item handed across; and a head's rehearsal.
func (h Legwork) registerOrchestrator(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/orchestrator", h.talk)
	mux.HandleFunc("POST /v1/orchestrator/plans", h.planWork)
	mux.HandleFunc("GET /v1/orchestrator/plans", h.plans)
	mux.HandleFunc("GET /v1/orchestrator/plans/{id}", h.report)
	mux.HandleFunc("PUT /v1/orchestrator/plans/{id}", h.editPlan)
	mux.HandleFunc("POST /v1/orchestrator/plans/{id}/run", h.runPlan)
	mux.HandleFunc("POST /v1/orchestrator/plans/{id}/stop", h.stopPlan)
	mux.HandleFunc("GET /v1/orchestrator/brief", h.brief)
	mux.HandleFunc("GET /v1/admin/work", h.controlRoom)
	mux.HandleFunc("GET /v1/admin/staffing", h.companyStaffing) // SB-8104
	mux.HandleFunc("GET /v1/admin/flow", h.flow)                // SB-8303
	mux.HandleFunc("POST /v1/me/work/{id}/hand", h.hand)
	mux.HandleFunc("POST /v1/spaces/{name}/heads/rehearse", h.rehearse)
	mux.HandleFunc("GET /v1/spaces/{name}/heads/rehearsals", h.rehearsals)
	h.registerStanding(mux) // SB-7701, SB-7702
}

func (h Legwork) orchFail(w http.ResponseWriter, err error) {
	if errors.Is(err, ask.ErrNotOperator) {
		h.k().out().fail(w, "", errs.New(errs.EPERM, "Only operators and the executive team use the orchestrator."))
		return
	}
	h.fail(w, err)
}

func (h Legwork) talk(w http.ResponseWriter, r *http.Request) {
	h.withText(w, r, func(ctx context.Context, s tenancy.Scope, text string) (any, error) {
		return h.Service.Talk(ctx, s, text)
	})
}

func (h Legwork) planWork(w http.ResponseWriter, r *http.Request) {
	h.withText(w, r, func(ctx context.Context, s tenancy.Scope, text string) (any, error) {
		return h.Service.PlanWork(ctx, s, text)
	})
}

// withText reads { "text" } (or { "instruction" }) as the caller and answers f's result.
func (h Legwork) withText(w http.ResponseWriter, r *http.Request, f func(ctx context.Context, s tenancy.Scope, text string) (any, error)) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body struct{ Text, Instruction string }
	if !decode(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with text."))
		return
	}
	if body.Text == "" {
		body.Text = body.Instruction
	}
	out, err := f(r.Context(), s, body.Text)
	if err != nil {
		h.orchFail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Legwork) plans(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	ps, err := h.Service.Plans(r.Context(), s)
	if err != nil {
		h.orchFail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"plans": ps})
}

func (h Legwork) report(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.Report(r.Context(), s, r.PathValue("id"))
	if err != nil {
		h.orchFail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Legwork) editPlan(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body struct {
		Items []ask.WorkPlanItem `json:"items"`
	}
	if !decode(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with the plan's items."))
		return
	}
	p, err := h.Service.EditPlan(r.Context(), s, r.PathValue("id"), body.Items)
	if err != nil {
		h.orchFail(w, err)
		return
	}
	h.k().out().ok(w, "", p)
}

func (h Legwork) runPlan(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.RunPlan(r.Context(), s, r.PathValue("id"))
	if err != nil {
		h.orchFail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Legwork) stopPlan(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.StopPlan(r.Context(), s, r.PathValue("id"))
	if err != nil {
		h.orchFail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Legwork) brief(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	since := time.Now().Add(-24 * time.Hour)
	if v := r.URL.Query().Get("since"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			h.k().out().fail(w, "", errs.New(errs.EINVAL, "since is an RFC 3339 time."))
			return
		}
		since = t
	}
	out, err := h.Service.MorningBrief(r.Context(), s, since)
	if err != nil {
		h.orchFail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

// flow is where work waits, for operators (SB-8303).
func (h Legwork) flow(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.Flow(r.Context(), s)
	if err != nil {
		if errors.Is(err, ask.ErrNotOperator) {
			h.k().out().fail(w, "", errs.New(errs.EPERM, "You need the operator role for this."))
			return
		}
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

// companyStaffing is where an agent would help next across the company, for operators (SB-8104).
func (h Legwork) companyStaffing(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.CompanyStaffing(r.Context(), s)
	if err != nil {
		if errors.Is(err, ask.ErrNotOperator) {
			h.k().out().fail(w, "", errs.New(errs.EPERM, "You need the operator role for this."))
			return
		}
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Legwork) controlRoom(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.ControlRoom(r.Context(), s, h.Paused)
	if err != nil {
		if errors.Is(err, ask.ErrNotOperator) {
			h.k().out().fail(w, "", errs.New(errs.EPERM, "You need the operator role for this."))
			return
		}
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Legwork) hand(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body struct{ To string }
	if !decode(r, &body) || body.To == "" {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with to, the space whose head takes it."))
		return
	}
	it, err := h.Service.Stewards.HandWork(r.Context(), s, r.PathValue("id"), body.To)
	if err != nil {
		if errors.Is(err, ask.ErrNotFound) {
			h.k().out().fail(w, "", errs.New(errs.EPERM, "That work item doesn't wait on you."))
			return
		}
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"id": it.ID, "space": it.Space, "state": it.State, "from": it.From, "parent": it.Parent, "chain": it.Chain})
}

func (h Legwork) rehearse(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body struct{ Role string }
	if r.ContentLength > 0 && !decode(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body, if any, must be JSON with role."))
		return
	}
	out, err := h.Service.Stewards.Rehearse(r.Context(), s, r.PathValue("name"), body.Role)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Legwork) rehearsals(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.Stewards.Rehearsals(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"rehearsals": out})
}
