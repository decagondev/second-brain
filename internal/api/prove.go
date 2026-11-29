package api

import (
	"net/http"
	"time"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/errs"
)

// Prove it runs (sb-api(3), Under a space; SB-7101 to SB-7106): a space's controls and how
// much of its operating system ran, for its members; questions to the records, answered
// by code; and a starter for each part a space doesn't have yet, for its stewards.
func (h Questions) registerProve(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/spaces/{name}/controls", h.controls)
	mux.HandleFunc("GET /v1/spaces/{name}/operating", h.operating)
	mux.HandleFunc("GET /v1/spaces/{name}/setup", h.setup)
	mux.HandleFunc("POST /v1/spaces/{name}/setup/{part}", h.draftSetup)
	mux.HandleFunc("GET /v1/records", h.records)
	mux.HandleFunc("POST /v1/records/ask", h.askRecords)
}

func (h Questions) controls(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.Controls(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Questions) operating(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.Operating(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Questions) setup(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.Setup(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Questions) draftSetup(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	q, err := h.Service.DraftSetup(r.Context(), s, r.PathValue("name"), r.PathValue("part"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"id": q.ID, "text": q.Thread.Text})
}

func (h Questions) records(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	where, err := ask.ParseWhere(r.URL.Query().Get("where"))
	if err != nil {
		h.fail(w, err)
		return
	}
	out, err := h.Service.Records(r.Context(), s, ask.RecordFilter{Type: r.URL.Query().Get("type"), Where: where})
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Questions) askRecords(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body struct {
		Question string `json:"question"`
	}
	if !readJSON(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with the question."))
		return
	}
	out, err := h.Service.AskRecords(r.Context(), s, body.Question)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

// evidence is GET /v1/admin/evidence?framework=&from=YYYY-MM-DD&to=YYYY-MM-DD (SB-7103): the
// signed evidence pack, for an admin.
func (h Admin) evidence(w http.ResponseWriter, r *http.Request, _ tenancy.Scope) {
	if h.Evidence == nil {
		h.fail(w, errs.New(errs.EUNAVAIL, "Evidence packs can't be made in this cell."))
		return
	}
	from, to, ok := PackSpan(r.URL.Query().Get("from"), r.URL.Query().Get("to"), time.Now())
	if !ok {
		h.fail(w, errs.New(errs.EINVAL, "from and to are dates, YYYY-MM-DD, from before to, at most two years apart."))
		return
	}
	sp, err := h.Evidence(r.Context(), r.URL.Query().Get("framework"), from, to)
	if err != nil {
		h.fail(w, errs.New(errs.EUNAVAIL, "The evidence pack can't be made right now."))
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="evidence-`+sp.Pack.From+`-`+sp.Pack.To+`.json"`)
	h.ok(w, sp)
}

// PackSpan reads an evidence pack's from and to: the last year by default, at most two.
func PackSpan(from, to string, now time.Time) (time.Time, time.Time, bool) {
	t1 := now.UTC().AddDate(0, 0, 1).Truncate(24 * time.Hour)
	t0 := t1.AddDate(-1, 0, 0)
	var err error
	if from != "" {
		if t0, err = time.Parse("2006-01-02", from); err != nil {
			return t0, t1, false
		}
	}
	if to != "" {
		if t1, err = time.Parse("2006-01-02", to); err != nil {
			return t0, t1, false
		}
	}
	return t0, t1, t0.Before(t1) && t1.Sub(t0) <= 2*366*24*time.Hour
}
