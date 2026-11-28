package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/errs"
)

// Test questions (sb-api(3), Test questions; SB-6306): a space's stewards list its drafted
// and kept test questions, and keep or discard each pending one.
func (h Questions) registerRecall(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/spaces/{name}/test-questions", h.testQuestions)
	mux.HandleFunc("POST /v1/spaces/{name}/test-questions/{id}", h.decideTestQuestion)
}

func (h Questions) testQuestions(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	cs, err := h.Service.TestQuestions(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string][]ask.EvalCase{"items": cs})
}

func (h Questions) decideTestQuestion(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var req struct {
		Keep *bool `json:"keep"`
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, MaxBody+1))
	if err != nil || len(b) > MaxBody || json.Unmarshal(b, &req) != nil || req.Keep == nil {
		h.fail(w, errs.New(errs.EINVAL, `The body must be {"keep": true} or {"keep": false}.`))
		return
	}
	c, err := h.Service.DecideTestQuestion(r.Context(), s, r.PathValue("name"), r.PathValue("id"), *req.Keep)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"id": c.ID, "kept": *req.Keep})
}

// Compare before you turn it on (sb-admin(3), Retrieval comparisons; SB-6307): an operator
// runs one space's kept test questions without and with a retrieval setting; the result is
// kept, and a steward's proposal that turns the setting on must carry a recent one.
func (h Admin) registerRecall(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/admin/retrieval/compare", h.guard(h.compare))
	mux.HandleFunc("GET /v1/admin/retrieval/compare", h.guard(h.compared))
}

func (h Admin) compare(w http.ResponseWriter, r *http.Request, s tenancy.Scope) {
	if h.Compare == nil {
		h.fail(w, errs.New(errs.EUNAVAIL, "This cell can't compare retrieval settings."))
		return
	}
	var req struct {
		Space string `json:"space"`
		With  string `json:"with"`
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, MaxBody+1))
	if err != nil || len(b) > MaxBody || json.Unmarshal(b, &req) != nil || strings.TrimSpace(req.Space) == "" || req.With == "" {
		h.fail(w, errs.New(errs.EINVAL, `The body must be {"space": "NAME", "with": "rerank"} (or "exact").`))
		return
	}
	cmp, err := h.Compare(r.Context(), s, req.Space, req.With)
	if err != nil {
		h.fail(w, mapErr(err))
		return
	}
	h.ok(w, cmp)
}

func (h Admin) compared(w http.ResponseWriter, r *http.Request, _ tenancy.Scope) {
	if h.Compared == nil {
		h.fail(w, errs.New(errs.EUNAVAIL, "This cell keeps no retrieval comparisons."))
		return
	}
	q := r.URL.Query()
	cmp, found := h.Compared(q.Get("space"), q.Get("with"))
	if !found {
		h.fail(w, errs.New(errs.EINVAL, "No comparison of %q in space %q.", q.Get("with"), q.Get("space")))
		return
	}
	h.ok(w, cmp)
}
