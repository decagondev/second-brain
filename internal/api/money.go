package api

import (
	"context"
	"errors"
	"net/http"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/errs"
)

// Run the money (sb-api(3), Run the money; SB-8802 to SB-8807): the close, variances, cash
// ahead and a department's spend for a reader of the whole ledger; spend requests for any
// member and their decider. Nothing here moves money (LAW-48).
func (h Questions) registerMoney(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/spaces/{name}/close", h.moneyRead("close"))
	mux.HandleFunc("POST /v1/spaces/{name}/close/{month}/steps/{step}", h.markClose)
	mux.HandleFunc("GET /v1/spaces/{name}/variances", h.moneyRead("variances"))
	mux.HandleFunc("GET /v1/spaces/{name}/cash", h.moneyRead("cash"))
	mux.HandleFunc("GET /v1/spaces/{name}/spend", h.moneyRead("spend"))
	mux.HandleFunc("POST /v1/spaces/{name}/spend", h.askToSpend)
	mux.HandleFunc("POST /v1/spaces/{name}/spend/{id}", h.decideSpend)
}

func (h Questions) moneyFail(w http.ResponseWriter, err error) {
	if errors.Is(err, ask.ErrNotFound) {
		h.k().out().fail(w, "", errs.New(errs.EPERM, "Only a member who can open the whole ledger sees this."))
		return
	}
	h.fail(w, err)
}

func (h Questions) moneyRead(what string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, ok := h.k().scope(w, r)
		if !ok {
			return
		}
		name, month := r.PathValue("name"), r.URL.Query().Get("month")
		var out any
		var err error
		switch what {
		case "close":
			out, err = h.Service.CloseOf(r.Context(), s, name, month)
		case "variances":
			out, err = h.Service.VariancesOf(r.Context(), s, name, month)
		case "cash":
			out, err = h.Service.CashOf(r.Context(), s, name)
		default:
			out, err = h.Service.SpendOf(r.Context(), s, name)
		}
		if err != nil {
			h.moneyFail(w, err)
			return
		}
		h.k().out().ok(w, "", out)
	}
}

func (h Questions) markClose(w http.ResponseWriter, r *http.Request) {
	serveJSON(h, w, r, "The body must be JSON with evidence.", h.moneyFail, func(ctx context.Context, s tenancy.Scope, body ask.CloseMark) (ask.CloseView, error) {
		return h.Service.MarkCloseStep(ctx, s, r.PathValue("name"), r.PathValue("month"), r.PathValue("step"), body)
	})
}

func (h Questions) askToSpend(w http.ResponseWriter, r *http.Request) {
	serveJSON(h, w, r, "The body must be JSON with what and amount.", h.fail, func(ctx context.Context, s tenancy.Scope, body ask.SpendRequest) (ask.StewardQuestion, error) {
		return h.Service.AskToSpend(ctx, s, r.PathValue("name"), body)
	})
}

func (h Questions) decideSpend(w http.ResponseWriter, r *http.Request) {
	serveJSON(h, w, r, "The body must be JSON with agree.", h.fail, func(ctx context.Context, s tenancy.Scope, body ask.SpendDecision) (ask.SpendAsk, error) {
		return h.Service.DecideSpend(ctx, s, r.PathValue("name"), r.PathValue("id"), body)
	})
}
