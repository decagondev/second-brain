package api

import (
	"net/http"

	"example.com/second-brain/internal/errs"
)

// Dates, risks and reports (sb-api(3), Under a space; SB-6801 to SB-6806): a contract
// owner's confirmation of its dates, a space's calendar, vendors and risks for its
// members, and the update for everyone a steward drafts from a published review.
func (h Questions) registerDates(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/me/dates/{id}/confirm", h.confirmDates)
	mux.HandleFunc("GET /v1/spaces/{name}/calendar", h.calendar)
	mux.HandleFunc("POST /v1/spaces/{name}/calendar/done", h.calendarDone)
	mux.HandleFunc("GET /v1/spaces/{name}/vendors", h.vendors)
	mux.HandleFunc("GET /v1/spaces/{name}/risks", h.risks)
	mux.HandleFunc("POST /v1/spaces/{name}/questions/{id}/update", h.companyUpdate)
}

func (h Questions) confirmDates(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body struct {
		Dates     map[string]string `json:"dates"`
		AutoRenew *bool             `json:"auto_renew"`
	}
	if !readJSON(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON, with any dates to correct."))
		return
	}
	q, err := h.Service.ConfirmDates(r.Context(), s, r.PathValue("id"), body.Dates, body.AutoRenew)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"id": q.ID, "dates": q.Dates})
}

func (h Questions) calendar(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	c, err := h.Service.CalendarOf(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	if !asFile(w, r, "ics", "text/calendar", "calendar-"+c.Space, c.ICS) {
		h.k().out().ok(w, "", c)
	}
}

func (h Questions) calendarDone(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body struct{ Doc string }
	if !readJSON(r, &body) || body.Doc == "" {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with the obligation's doc (KIND:ID)."))
		return
	}
	due, err := h.Service.DoneObligation(r.Context(), s, r.PathValue("name"), body.Doc)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"doc": body.Doc, "done": due.Format("2006-01-02")})
}

func (h Questions) vendors(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	v, err := h.Service.VendorsOf(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", v)
}

func (h Questions) risks(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	v, err := h.Service.Risks(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", v)
}

func (h Questions) companyUpdate(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	q, left, err := h.Service.DraftUpdate(r.Context(), s, r.PathValue("name"), r.PathValue("id"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"id": q.ID, "text": q.Thread.Text, "left_out": left})
}
