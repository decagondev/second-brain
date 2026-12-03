package api

import (
	"context"
	"errors"
	"net/http"

	"example.com/second-brain/internal/core/activation"
	"example.com/second-brain/internal/core/announce"
	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/connguide"
	"example.com/second-brain/internal/core/golive"
	"example.com/second-brain/internal/core/policy"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/errs"
)

// GoLive sets a company up in an afternoon (sb-onboarding(7), Set up in an afternoon;
// SB-9501 to SB-9507): the setup checklist, the go or no-go, guided connectors,
// announcements, who got going and the sample space. Everything an operator reads here is
// counts, states and fixes: never a person's id, a question or a secret.
type GoLive struct {
	Policy policy.Kernel
	Tenant string
	// Setup and Ready read the cell's own records now.
	Setup func(ctx context.Context) (golive.Checklist, error)
	Ready func(ctx context.Context) (golive.Verdict, error)
	// Guides are the setup of each source the manifest names, and Check runs a source's
	// setup check (nil: none can be checked here).
	Guides func() []connguide.Guide
	Check  func(ctx context.Context, kind string) (any, error)
	// Preview fills an announcement in for a group and says how many would get it; Send
	// sends it when confirm is that count.
	Preview func(ctx context.Context, name, group string) (Announcement, error)
	Send    func(ctx context.Context, s tenancy.Scope, name, group string, confirm int) (int, error)
	// Activation are the rows for every space; SpaceActivation one space's, its stewards
	// only (ask.ErrNotSteward), ok false for a space too small to count.
	Activation      func(ctx context.Context) ([]activation.Row, error)
	SpaceActivation func(ctx context.Context, s tenancy.Scope, space string) (activation.Row, bool, error)
	// SampleAsk asks the sample space; ErrNotSample is a caller who may not, ErrNoSample a
	// cell without it.
	SampleAsk func(ctx context.Context, s tenancy.Scope, req ask.Request) (ask.Response, error)
}

// Announcement is a filled-in announcement and how many people it would go to now.
type Announcement struct {
	announce.Message
	Group string `json:"group"`
	Count int    `json:"count"`
}

// Errors the cell's GoLive functions return.
var (
	ErrNotSample = errors.New("api: only operators and the pilot group may ask the sample space")
	ErrNoSample  = errors.New("api: no sample space is loaded")
	ErrNoCheck   = errors.New("api: this source has no setup check before its first sync")
	ErrNoGroup   = errors.New("api: no such group")
)

// Register mounts the endpoints.
func (h GoLive) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/admin/setup", h.setup)
	mux.HandleFunc("GET /v1/admin/ready", h.ready)
	mux.HandleFunc("GET /v1/admin/connectors/guide", h.guides)
	mux.HandleFunc("POST /v1/admin/connectors/{kind}/check", h.check)
	mux.HandleFunc("GET /v1/admin/announcements", h.announcements)
	mux.HandleFunc("GET /v1/admin/announcements/{name}", h.preview)
	mux.HandleFunc("POST /v1/admin/announcements/{name}/send", h.send)
	mux.HandleFunc("GET /v1/admin/activation", h.activation)
	mux.HandleFunc("GET /v1/spaces/{name}/activation", h.spaceActivation)
	mux.HandleFunc("POST /v1/sample/ask", h.sampleAsk)
}

func (h GoLive) operator(w http.ResponseWriter, r *http.Request) (tenancy.Scope, bool) {
	return requireOperator(w, r, h.Policy, h.Tenant)
}

func (h GoLive) setup(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.operator(w, r); !ok {
		return
	}
	c, err := h.Setup(r.Context())
	if err != nil {
		fail(w, errs.New(errs.EUNAVAIL, "The setup checklist can't be read right now."))
		return
	}
	writeJSON(w, c)
}

func (h GoLive) ready(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.operator(w, r); !ok {
		return
	}
	v, err := h.Ready(r.Context())
	if err != nil {
		fail(w, errs.New(errs.EUNAVAIL, "The go-live check can't be read right now."))
		return
	}
	writeJSON(w, v)
}

func (h GoLive) guides(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.operator(w, r); !ok {
		return
	}
	gs := []connguide.Guide{}
	if h.Guides != nil {
		gs = append(gs, h.Guides()...)
	}
	writeJSON(w, map[string]any{"connectors": gs})
}

func (h GoLive) check(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.operator(w, r); !ok {
		return
	}
	if h.Check == nil {
		fail(w, errs.New(errs.ENOTSUP, "No source can be checked here; the setup checklist shows each one once it syncs."))
		return
	}
	checks, err := h.Check(r.Context(), r.PathValue("kind"))
	switch {
	case errors.Is(err, ErrNoCheck):
		fail(w, errs.New(errs.ENOTSUP, "This source has no check before its first sync; the setup checklist shows it once it syncs."))
	case err != nil:
		fail(w, errs.New(errs.EUNAVAIL, "The check couldn't run right now."))
	default:
		writeJSON(w, map[string]any{"kind": r.PathValue("kind"), "checks": checks})
	}
}

func (h GoLive) announcements(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.operator(w, r); !ok {
		return
	}
	writeJSON(w, map[string]any{"announcements": announce.Names})
}

func (h GoLive) preview(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.operator(w, r); !ok {
		return
	}
	if h.Preview == nil {
		fail(w, errs.New(errs.EUNAVAIL, "Announcements aren't available in this cell."))
		return
	}
	a, err := h.Preview(r.Context(), r.PathValue("name"), r.URL.Query().Get("group"))
	if err != nil {
		fail(w, announceErr(err))
		return
	}
	writeJSON(w, a)
}

func announceErr(err error) *errs.Error {
	switch {
	case errors.Is(err, announce.ErrUnknown):
		return errs.New(errs.EINVAL, "The announcement is pilot-invite, launch or office-hours.")
	case errors.Is(err, ErrNoGroup):
		return errs.New(errs.EINVAL, "group is a group your identity provider sends, such as sb-pilot.")
	case errors.Is(err, announce.ErrCount):
		return errs.New(errs.EINVAL, "confirm must be the count the preview shows now; preview it again. Nothing was sent.")
	}
	return errs.New(errs.EUNAVAIL, "The announcement can't be sent right now; nothing was sent.")
}

// send is {"group": "sb-pilot", "confirm": 20}.
func (h GoLive) send(w http.ResponseWriter, r *http.Request) {
	s, ok := h.operator(w, r)
	if !ok {
		return
	}
	if h.Send == nil {
		fail(w, errs.New(errs.EUNAVAIL, "Announcements aren't available in this cell."))
		return
	}
	var body struct {
		Group   string `json:"group"`
		Confirm int    `json:"confirm"`
	}
	if !readJSON(r, &body) || body.Group == "" {
		fail(w, errs.New(errs.EINVAL, `The body must be JSON such as {"group": "sb-pilot", "confirm": 20}.`))
		return
	}
	n, err := h.Send(r.Context(), s, r.PathValue("name"), body.Group, body.Confirm)
	if err != nil {
		fail(w, announceErr(err))
		return
	}
	writeJSON(w, map[string]any{"name": r.PathValue("name"), "group": body.Group, "sent": n})
}

func (h GoLive) activation(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.operator(w, r); !ok {
		return
	}
	rows, err := h.Activation(r.Context())
	if err != nil {
		fail(w, errs.New(errs.EUNAVAIL, "Activation can't be counted right now."))
		return
	}
	if rows == nil {
		rows = []activation.Row{}
	}
	writeJSON(w, map[string]any{"days": int(activation.Window.Hours() / 24), "min_members": activation.MinMembers, "spaces": rows})
}

func (h GoLive) spaceActivation(w http.ResponseWriter, r *http.Request) {
	s, err := tenancy.FromContext(r.Context())
	if err != nil {
		fail(w, errs.New(errs.EAUTH, "Sign in again."))
		return
	}
	row, ok, err := h.SpaceActivation(r.Context(), s, r.PathValue("name"))
	switch {
	case errors.Is(err, ask.ErrNotSteward):
		fail(w, errs.New(errs.EPERM, "Only the space's stewards can read its activation."))
	case err != nil:
		fail(w, errs.New(errs.EUNAVAIL, "Activation can't be counted right now."))
	case !ok:
		writeJSON(w, map[string]any{"space": r.PathValue("name"), "too_small": true, "min_members": activation.MinMembers})
	default:
		writeJSON(w, row)
	}
}

func (h GoLive) sampleAsk(w http.ResponseWriter, r *http.Request) {
	s, err := tenancy.FromContext(r.Context())
	if err != nil {
		fail(w, errs.New(errs.EAUTH, "Sign in again."))
		return
	}
	var body struct {
		Question string `json:"question"`
		Language string `json:"language"`
	}
	if !readJSON(r, &body) {
		fail(w, errs.New(errs.EINVAL, "The request body must be JSON with a question."))
		return
	}
	resp, err := h.SampleAsk(r.Context(), s, ask.Request{Question: body.Question, Language: body.Language})
	var over *ask.RateError
	switch {
	case errors.Is(err, ErrNotSample):
		fail(w, errs.New(errs.EPERM, "Only operators and the pilot group can ask the sample space."))
	case errors.Is(err, ErrNoSample):
		fail(w, errs.New(errs.EUNAVAIL, "No sample space is loaded in this cell; an operator adds it with sb space add-sample."))
	case errors.As(err, &over):
		fail(w, errs.New(errs.ERATE, "You're asking faster than this cell allows. Try again shortly."))
	case err != nil:
		fail(w, mapErr(err))
	default:
		writeJSON(w, resp)
	}
}
