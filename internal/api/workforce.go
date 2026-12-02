package api

import (
	"context"
	"net/http"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/tenancy"
)

// One workforce (sb-api(3), One workforce; SB-8901 to SB-8906).
func (h Questions) registerWorkforce(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/spaces/{name}/people-changes/{id}", h.decideChange)
	mux.HandleFunc("GET /v1/spaces/{name}/knowledge-risk", h.workforceRead("risk"))
	mux.HandleFunc("GET /v1/spaces/{name}/workforce", h.workforceRead("plan"))
	mux.HandleFunc("GET /v1/spaces/{name}/roles/{role}/learn", h.roleHandler(func(ctx context.Context, s tenancy.Scope, name, role string) (any, error) {
		return h.Service.LearnRole(ctx, s, name, role)
	}))
	mux.HandleFunc("POST /v1/spaces/{name}/roles/{role}/learn/check", h.checkLearn)
	mux.HandleFunc("POST /v1/spaces/{name}/roles/{role}/learn/finished", h.roleHandler(func(ctx context.Context, s tenancy.Scope, name, role string) (any, error) {
		n, err := h.Service.FinishedLearning(ctx, s, name, role)
		return map[string]int{"told": n}, err
	}))
	mux.HandleFunc("POST /v1/spaces/{name}/roles/{role}/hiring-kit", h.roleHandler(func(ctx context.Context, s tenancy.Scope, name, role string) (any, error) {
		return h.Service.DraftHiringKit(ctx, s, name, role)
	}))
}

func (h Questions) workforceRead(what string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, ok := h.k().scope(w, r)
		if !ok {
			return
		}
		var out any
		var err error
		if what == "risk" {
			out, err = h.Service.RestsOnOne(r.Context(), s, r.PathValue("name"))
		} else {
			out, err = h.Service.Workforce(r.Context(), s, r.PathValue("name"))
		}
		if err != nil {
			h.fail(w, err)
			return
		}
		h.k().out().ok(w, "", out)
	}
}

func (h Questions) decideChange(w http.ResponseWriter, r *http.Request) {
	serveJSON(h, w, r, "The body must be JSON with confirm.", h.fail, func(ctx context.Context, s tenancy.Scope, body ask.ChangeDecision) (ask.PeopleChange, error) {
		return h.Service.DecideChange(ctx, s, r.PathValue("name"), r.PathValue("id"), body)
	})
}

func (h Questions) checkLearn(w http.ResponseWriter, r *http.Request) {
	serveJSON(h, w, r, "The body must be JSON with question and answer.", h.fail, func(ctx context.Context, s tenancy.Scope, body ask.LearnCheck) (ask.LearnMark, error) {
		return h.Service.CheckLearn(ctx, s, r.PathValue("name"), r.PathValue("role"), body)
	})
}

// roleHandler is roleRead as a handler.
func (h Questions) roleHandler(read func(ctx context.Context, s tenancy.Scope, name, role string) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { h.roleRead(w, r, read) }
}
