package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/errs"
)

// The model settings screen's endpoints (sb-admin(3), Models; SB-9301, SB-9303, SB-9304,
// SB-9306). Admins only. No key is ever read from or written to the web: a change is a
// proposal naming the configuration line and the commands an operator runs.

// Models is what the cell says about its models: each route's model, gate, place, data note,
// health and spend.
type Models struct {
	View    func(ctx context.Context) (any, error)
	Check   func(ctx context.Context, route string) (any, error)
	Propose func(ctx context.Context, by string, p ModelProposal) (any, error)
	Spend   func() (month string, spend map[string]float64)
}

// ModelProposal is a proposed model for one route.
type ModelProposal struct {
	Route    string `json:"route"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

var proposalWord = regexp.MustCompile(`^[A-Za-z0-9._:/@+-]{1,120}$`)

func (h Admin) models(w http.ResponseWriter, r *http.Request, _ tenancy.Scope) {
	if h.Models.View == nil {
		h.fail(w, errs.New(errs.EUNAVAIL, "This cell can't list its models."))
		return
	}
	v, err := h.Models.View(r.Context())
	if err != nil {
		h.fail(w, errs.New(errs.EUNAVAIL, "The models can't be read right now."))
		return
	}
	h.ok(w, v)
}

func (h Admin) modelCheck(w http.ResponseWriter, r *http.Request, _ tenancy.Scope) {
	var req struct {
		Route string `json:"route"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<12)).Decode(&req); err != nil || !proposalWord.MatchString(req.Route) {
		h.fail(w, errs.New(errs.EINVAL, `Name the route to check: {"route": "main"}.`))
		return
	}
	if h.Models.Check == nil {
		h.fail(w, errs.New(errs.EUNAVAIL, "This cell can't check its models."))
		return
	}
	v, err := h.Models.Check(r.Context(), req.Route)
	if err != nil {
		h.fail(w, errs.New(errs.EINVAL, "%s", err.Error()))
		return
	}
	h.ok(w, v)
}

func (h Admin) modelPropose(w http.ResponseWriter, r *http.Request, s tenancy.Scope) {
	var p ModelProposal
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<12)).Decode(&p); err != nil ||
		!proposalWord.MatchString(p.Route) || !proposalWord.MatchString(p.Provider) || !proposalWord.MatchString(p.Model) {
		h.fail(w, errs.New(errs.EINVAL, `A proposal names a route, a provider and a model: {"route": "small", "provider": "ollama", "model": "llama3.1:8b"}. Never a key.`))
		return
	}
	if h.Models.Propose == nil {
		h.fail(w, errs.New(errs.EUNAVAIL, "This cell can't take model proposals."))
		return
	}
	if _, err := h.Audit.Write(r.Context(), audit.Event{Actor: s.User(), Kind: "config", Subject: "model:" + p.Route, State: "proposed", Reason: "proposed " + p.Provider + " " + p.Model}); err != nil {
		h.fail(w, errs.New(errs.EUNAVAIL, "The proposal couldn't be audited, so it wasn't made."))
		return
	}
	v, err := h.Models.Propose(r.Context(), s.User(), p)
	if err != nil {
		h.fail(w, errs.New(errs.EINVAL, "%s", err.Error()))
		return
	}
	h.ok(w, v)
}

func (h Admin) providerCosts(w http.ResponseWriter, _ *http.Request, _ tenancy.Scope) {
	if h.Models.Spend == nil {
		h.fail(w, errs.New(errs.EUNAVAIL, "This cell doesn't count spend by provider."))
		return
	}
	month, spend := h.Models.Spend()
	if spend == nil {
		spend = map[string]float64{}
	}
	h.ok(w, map[string]any{"month": month, "providers": spend})
}
