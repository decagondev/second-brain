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
	mux.HandleFunc("GET /v1/spaces/{name}/plan", h.plan) // SB-6903, SB-6904
}

// plan is GET /v1/spaces/NAME/plan: the space's plan on one page and what supports it.
func (h Questions) plan(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	p, err := h.Service.Plan(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", p)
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
	if !asFile(w, r, "csv", "text/csv", "scorecard-"+sc.Space, sc.CSV) {
		h.k().out().ok(w, "", sc)
	}
}

// asFile serves body as a download when ?format= is format, and says whether it did.
func asFile(w http.ResponseWriter, r *http.Request, format, ctype, name string, body func() []byte) bool {
	if r.URL.Query().Get("format") != format {
		return false
	}
	w.Header().Set("Content-Type", ctype+"; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`.`+format+`"`)
	_, _ = w.Write(body())
	return true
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
