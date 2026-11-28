package api

import (
	"net/http"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/errs"
)

// Run the week (sb-api(3), Under a space; SB-6603, SB-6605): a space's scorecard for its
// members, and its issues list, which members add to and stewards rank and solve.
func (h Questions) registerBusiness(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/spaces/{name}/scorecard", h.scorecard)
	mux.HandleFunc("GET /v1/spaces/{name}/issues", h.issues)
	mux.HandleFunc("POST /v1/spaces/{name}/issues", h.raiseIssue)
	mux.HandleFunc("PUT /v1/spaces/{name}/issues/{id}", h.changeIssue)
}

// scorecard is GET /v1/spaces/NAME/scorecard[?format=csv].
func (h Questions) scorecard(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	sc, err := h.Service.Scorecard(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	if r.URL.Query().Get("format") == "csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="scorecard-`+sc.Space+`.csv"`)
		_, _ = w.Write(sc.CSV())
		return
	}
	h.k().out().ok(w, "", sc)
}

func (h Questions) issues(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	is, err := h.Service.Issues(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", is)
}

func (h Questions) raiseIssue(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body struct {
		Text  string
		Cites []string
	}
	if !readJSON(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with the issue's text."))
		return
	}
	q, err := h.Service.RaiseIssue(r.Context(), s, r.PathValue("name"), body.Text, body.Cites)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"id": q.ID, "to": r.PathValue("name")})
}

func (h Questions) changeIssue(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body ask.IssueChange
	if !readJSON(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with a rank, or solved and a decision."))
		return
	}
	q, err := h.Service.ChangeIssue(r.Context(), s, r.PathValue("name"), r.PathValue("id"), body)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"id": q.ID, "issue": q.Issue})
}
