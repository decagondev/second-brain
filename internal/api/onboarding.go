package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/notify"
	"example.com/second-brain/internal/core/onboard"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/errs"
)

// Onboarding teaches Second Brain inside the product (sb-ask(3), Getting started; SB-9401
// to SB-9403, SB-9406, SB-9407): a person's guide, their getting-started checklist, what's
// new for them, starter questions they can ask, and answers about Second Brain from its own
// manual. Everything here is the caller's own; nothing says anything about anyone else.
type Onboarding struct {
	Prefs notify.PrefStore
	// Facts is what the caller did, by the cell's own records, gathered as them now.
	Facts func(ctx context.Context, s tenancy.Scope, st onboard.State) (onboard.Facts, error)
	// Roles are the caller's roles beyond member: steward, admin.
	Roles func(ctx context.Context, s tenancy.Scope) map[string]bool
	// On says a rollout feature is on for a person (SB-5106); nil is every feature off.
	On func(feature, user string) bool
	// Starters are the starter questions the caller can ask, by space (SB-9403); nil none.
	Starters func(ctx context.Context, s tenancy.Scope) ([]onboard.SpaceStarters, error)
	// Help answers questions about Second Brain from its manual (SB-9406); nil is EUNAVAIL.
	Help func(ctx context.Context, s tenancy.Scope, req ask.Request) (ask.Response, error)
	// HideStarter hides or shows a template starter in a space, its stewards only; nil is
	// EUNAVAIL.
	HideStarter func(ctx context.Context, s tenancy.Scope, space, q string, hide bool) ([]string, error)
	Now         func() time.Time
}

// Register mounts the endpoints.
func (h Onboarding) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/me/onboarding", h.get)
	mux.HandleFunc("PUT /v1/me/onboarding", h.put)
	mux.HandleFunc("GET /v1/me/getting-started", h.checklist)
	mux.HandleFunc("GET /v1/whats-new", h.news)
	mux.HandleFunc("GET /v1/me/starters", h.starters)
	mux.HandleFunc("POST /v1/manual/ask", h.helpAsk)
	mux.HandleFunc("PUT /v1/spaces/{name}/starters/hidden", h.hide)
}

// hide is {"question": "…", "hide": true|false}: a steward hides a template starter in their
// space, or shows it again (SB-9403).
func (h Onboarding) hide(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	if h.HideStarter == nil {
		fail(w, errs.New(errs.EUNAVAIL, "Starters can't be changed in this cell."))
		return
	}
	var body struct {
		Question string `json:"question"`
		Hide     bool   `json:"hide"`
	}
	if !readJSON(r, &body) {
		fail(w, errs.New(errs.EINVAL, `The body must be JSON such as {"question": "…", "hide": true}.`))
		return
	}
	hidden, err := h.HideStarter(r.Context(), s, r.PathValue("name"), body.Question, body.Hide)
	switch {
	case errors.Is(err, ask.ErrNotSteward):
		fail(w, errs.New(errs.EPERM, "Only the space's stewards can hide its starters."))
	case errors.Is(err, ask.ErrInvalid):
		fail(w, errs.New(errs.EINVAL, "question is the starter to hide or show."))
	case err != nil:
		fail(w, errs.New(errs.EUNAVAIL, "The starters can't be changed right now; nothing was changed."))
	default:
		writeJSON(w, map[string]any{"hidden": hidden})
	}
}

func (h Onboarding) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

type onboardingView struct {
	Guide     onboard.Guide     `json:"guide"`
	Checklist onboard.Checklist `json:"checklist"`
	News      onboard.News      `json:"news"`
}

// view reads the caller's state and builds what they see, keeping any step the records
// show done so later reads don't look again.
func (h Onboarding) view(ctx context.Context, s tenancy.Scope) (onboardingView, error) {
	p, err := h.Prefs.NotifyPrefs(ctx, s.Tenant(), s.User())
	if err != nil {
		return onboardingView{}, err
	}
	f := onboard.Facts{}
	if h.Facts != nil {
		if f, err = h.Facts(ctx, s, p.Onboard); err != nil {
			return onboardingView{}, err
		}
	}
	st := p.Onboard
	if f.Asked && !st.Has(onboard.StepAsk) {
		st, _ = st.Mark(onboard.StepAsk)
	}
	if f.Saved && !st.Has(onboard.StepKeep) {
		st, _ = st.Mark(onboard.StepKeep)
	}
	if f.OpenedSource && !st.Has(onboard.StepCheck) {
		st, _ = st.Mark(onboard.StepCheck)
	}
	if len(st.Done) != len(p.Onboard.Done) {
		p.Onboard = st
		if err := h.Prefs.PutNotifyPrefs(ctx, s.Tenant(), s.User(), p); err != nil {
			return onboardingView{}, err
		}
	}
	roles := map[string]bool{}
	if h.Roles != nil {
		roles = h.Roles(ctx, s)
	}
	f.Steward = f.Steward || roles["steward"]
	entries, lines, _ := onboard.ParseWhatsNew(onboard.WhatsNewFile)
	on := func(feature string) bool { return h.On != nil && h.On(feature, s.User()) }
	return onboardingView{
		Guide:     onboard.GuideOf(st, f.Asked, f.Saved),
		Checklist: onboard.ChecklistOf(f, st.Hidden),
		News:      onboard.WhatsNewFor(entries, lines, st.News, roles, on),
	}, nil
}

func (h Onboarding) scope(w http.ResponseWriter, r *http.Request) (tenancy.Scope, bool) {
	s, err := tenancy.FromContext(r.Context())
	if err != nil {
		fail(w, errs.New(errs.EAUTH, "Sign in again."))
		return s, false
	}
	return s, true
}

func (h Onboarding) get(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	v, err := h.view(r.Context(), s)
	if err != nil {
		fail(w, errs.New(errs.EUNAVAIL, "Your getting-started state can't be read now. Try again shortly."))
		return
	}
	writeJSON(w, v)
}

func (h Onboarding) checklist(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	v, err := h.view(r.Context(), s)
	if err != nil {
		fail(w, errs.New(errs.EUNAVAIL, "Your getting-started list can't be read now. Try again shortly."))
		return
	}
	writeJSON(w, v.Checklist)
}

func (h Onboarding) news(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	v, err := h.view(r.Context(), s)
	if err != nil {
		fail(w, errs.New(errs.EUNAVAIL, "What's new can't be read now. Try again shortly."))
		return
	}
	writeJSON(w, v.News)
}

// put records what the caller did or chose: {"done": "check"} (a guide step or mark done by
// doing it), {"skip": true}, {"restart": true}, {"hide_checklist": true|false} and
// {"news_seen": "W93"}.
func (h Onboarding) put(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	var body struct {
		Done          string `json:"done"`
		Skip, Restart bool
		HideChecklist *bool  `json:"hide_checklist"`
		NewsSeen      string `json:"news_seen"`
	}
	if !readJSON(r, &body) {
		fail(w, errs.New(errs.EINVAL, `The body must be JSON such as {"done": "check"}.`))
		return
	}
	p, err := h.Prefs.NotifyPrefs(r.Context(), s.Tenant(), s.User())
	if err != nil {
		fail(w, errs.New(errs.EUNAVAIL, "Your getting-started state can't be saved now. Try again shortly."))
		return
	}
	st := p.Onboard
	if body.Restart {
		st = st.Restart()
	}
	if body.Done != "" {
		if st, err = st.Mark(body.Done); errors.Is(err, onboard.ErrMark) {
			fail(w, errs.New(errs.EINVAL, "done is one of ask, check, keep, notifications, review, source or ai-tool."))
			return
		}
	}
	if body.Skip {
		st = st.Skip(h.now())
	}
	if body.HideChecklist != nil {
		st.Hidden = *body.HideChecklist
	}
	if body.NewsSeen != "" {
		entries, _, _ := onboard.ParseWhatsNew(onboard.WhatsNewFile)
		known := false
		for _, e := range entries {
			known = known || e == body.NewsSeen
		}
		if !known {
			fail(w, errs.New(errs.EINVAL, "news_seen names no what's-new entry of this release."))
			return
		}
		st.News = body.NewsSeen
	}
	p.Onboard = st
	if err := h.Prefs.PutNotifyPrefs(r.Context(), s.Tenant(), s.User(), p); err != nil {
		fail(w, errs.New(errs.EUNAVAIL, "Your getting-started state can't be saved now. Try again shortly."))
		return
	}
	v, err := h.view(r.Context(), s)
	if err != nil {
		fail(w, errs.New(errs.EUNAVAIL, "Your getting-started state can't be read now. Try again shortly."))
		return
	}
	writeJSON(w, v)
}

func (h Onboarding) starters(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	out := []onboard.SpaceStarters{}
	if h.Starters != nil {
		got, err := h.Starters(r.Context(), s)
		if err != nil {
			fail(w, errs.New(errs.EUNAVAIL, "Starter questions can't be read now. Try again shortly."))
			return
		}
		if got != nil {
			out = got
		}
	}
	writeJSON(w, map[string]any{"spaces": out})
}

// helpAsk answers a question about Second Brain itself from the release's manual
// (SB-9406): the normal ask path over the help space alone.
func (h Onboarding) helpAsk(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	if h.Help == nil {
		fail(w, errs.New(errs.EUNAVAIL, "Answers about Second Brain aren't available in this cell."))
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
	resp, err := h.Help(r.Context(), s, ask.Request{Question: body.Question, Language: body.Language})
	var over *ask.RateError
	if errors.As(err, &over) {
		fail(w, errs.New(errs.ERATE, "You're asking faster than this cell allows. Try again shortly."))
		return
	}
	if err != nil {
		fail(w, mapErr(err))
		return
	}
	w.Header().Set("X-SB-Trace", resp.Trace)
	writeJSON(w, resp)
}
