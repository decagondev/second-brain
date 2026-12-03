package api

import (
	"context"
	"net/http"

	"example.com/second-brain/internal/core/status"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/errs"
)

// Status is GET /v1/status (sb-ask(3), Is it me or the system?; SB-9605): for anyone
// signed in, whether asking, search and each chat app work, and the freshness of the
// sources of their own spaces, in plain words.
type Status struct {
	Page func(ctx context.Context, s tenancy.Scope) (status.Page, error)
}

// Register adds the route.
func (h Status) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/status", h.page)
}

func (h Status) page(w http.ResponseWriter, r *http.Request) {
	s, err := tenancy.FromContext(r.Context())
	if err != nil {
		fail(w, errs.New(errs.EAUTH, "Sign in again."))
		return
	}
	p, err := h.Page(r.Context(), s)
	if err != nil {
		// Even this says only that the status can't be read: no host and no error text.
		fail(w, errs.New(errs.EUNAVAIL, "The status can't be read right now. If questions get no answer either, tell your admin."))
		return
	}
	writeJSON(w, p)
}
