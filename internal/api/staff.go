package api

import (
	"context"
	"errors"
	"net/http"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/errs"
)

// An agent for every job (sb-ask(3), Your agents; sb-departments(7), Roles and the
// accountability chart; SB-7502, SB-7504, SB-7505): a role's coverage, hiring a job agent
// through a decision, and a manager covering a vacant seat.
func (h Questions) registerStaff(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/spaces/{name}/roles/{role}/coverage", h.coverage)
	mux.HandleFunc("POST /v1/spaces/{name}/roles/{role}/hire", h.proposeHire)
	mux.HandleFunc("GET /v1/spaces/{name}/hires", h.hires)
	mux.HandleFunc("POST /v1/spaces/{name}/hires/{id}/decide", h.decideHire)
	mux.HandleFunc("POST /v1/me/grants/{id}/cosign", h.cosign)         // SB-7602
	mux.HandleFunc("POST /v1/agents/stop/{agent}", h.stopAgent(false)) // SB-7704
	mux.HandleFunc("POST /v1/agents/undo-all/{agent}", h.stopAgent(true))
	mux.HandleFunc("GET /v1/spaces/{name}/roles/{role}/induction", h.induction) // SB-7901
	mux.HandleFunc("POST /v1/spaces/{name}/hires/{id}/induction", h.hireStep("induction"))
	mux.HandleFunc("PUT /v1/spaces/{name}/hires/{id}/knowledge", h.hireStep("knowledge")) // SB-7902
	mux.HandleFunc("POST /v1/spaces/{name}/hires/{id}/knowledge/run", h.hireStep("run"))
	mux.HandleFunc("POST /v1/requests", h.frontDoor)                        // SB-7905
	mux.HandleFunc("POST /v1/me/work/{id}/consult", h.consultWork)          // SB-7906
	mux.HandleFunc("PUT /v1/me/agents/{space}/{role}/delegate", h.delegate) // SB-8004
	mux.HandleFunc("GET /v1/me/acts/delegated", h.delegated)
	mux.HandleFunc("GET /v1/spaces/{name}/roles/{role}/briefing", h.briefing) // SB-8005
	mux.HandleFunc("GET /v1/spaces/{name}/relied", h.spaceRead("relied"))     // SB-8003
	mux.HandleFunc("GET /v1/spaces/{name}/staffing", h.spaceRead("staffing")) // SB-8007
	mux.HandleFunc("GET /v1/spaces/{name}/missing", h.spaceRead("missing"))   // SB-8205
	mux.HandleFunc("GET /v1/spaces/{name}/promises", h.spaceRead("promises")) // SB-8302
	mux.HandleFunc("POST /v1/spaces/{name}/hires/batch", h.proposeBatch)      // SB-8305
	mux.HandleFunc("POST /v1/spaces/{name}/hires/batch/{id}/decide", h.decideBatch)
	mux.HandleFunc("GET /v1/spaces/{name}/hires/template", h.spaceRead("template")) // SB-8405
	mux.HandleFunc("GET /v1/spaces/{name}/commitments", h.spaceRead("commitments")) // SB-8501, SB-8502
	mux.HandleFunc("POST /v1/spaces/{name}/commitments/{id}", h.decideCommitment)
	mux.HandleFunc("GET /v1/spaces/{name}/drills", h.spaceRead("drills")) // SB-8601 to SB-8606
	mux.HandleFunc("POST /v1/spaces/{name}/drills", h.keepDrill)
	mux.HandleFunc("POST /v1/spaces/{name}/drills/{drill}/run", h.runDrill)
	mux.HandleFunc("GET /v1/spaces/{name}/cover", h.spaceRead("cover"))             // SB-8603
	mux.HandleFunc("POST /v1/spaces/{name}/replay", h.replay)                       // SB-8604
	mux.HandleFunc("GET /v1/spaces/{name}/demand", h.spaceRead("demand"))           // SB-8605
	mux.HandleFunc("GET /v1/accounts/{id...}", h.account)                           // SB-8503
	mux.HandleFunc("GET /v1/me/agents/{space}/{role}/delegates", h.delegateChoices) // SB-8407
	mux.HandleFunc("POST /v1/spaces/{name}/roles/{role}/handover", h.askHandover)
	mux.HandleFunc("POST /v1/me/handover/{id}", h.answerHandover)
	mux.HandleFunc("GET /v1/spaces/{name}/roles/{role}/readiness", h.readiness) // SB-8207
	mux.HandleFunc("GET /v1/me/capture", h.myCaptures)                          // SB-8206
	mux.HandleFunc("POST /v1/me/capture/{id}", h.answerCapture)
	mux.HandleFunc("PUT /v1/me/agents/{space}/{role}/cover", h.cover)
	mux.HandleFunc("DELETE /v1/me/agents/{space}/{role}/cover", h.cover)
}

func (h Questions) coverage(w http.ResponseWriter, r *http.Request) {
	h.roleRead(w, r, func(ctx context.Context, s tenancy.Scope, name, role string) (any, error) {
		return h.Service.Coverage(ctx, s, name, role)
	})
}

// roleRead serves one read of a role a member can open (SB-7502, SB-7901).
func (h Questions) roleRead(w http.ResponseWriter, r *http.Request, read func(ctx context.Context, s tenancy.Scope, name, role string) (any, error)) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := read(r.Context(), s, r.PathValue("name"), r.PathValue("role"))
	if err != nil {
		if errors.Is(err, ask.ErrNotFound) {
			h.k().out().fail(w, "", errs.New(errs.EPERM, "No role by that name that you can open."))
			return
		}
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Questions) proposeHire(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body ask.HireRequest
	if !decode(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with agent."))
		return
	}
	out, err := h.Service.ProposeHire(r.Context(), s, r.PathValue("name"), r.PathValue("role"), body.Agent)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Questions) hires(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.HiresOf(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"hires": out})
}

func (h Questions) decideHire(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body ask.HireDecision
	if !decode(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with yes."))
		return
	}
	out, err := h.Service.DecideHire(r.Context(), s, r.PathValue("name"), r.PathValue("id"), body.Yes)
	if err != nil {
		if errors.Is(err, ask.ErrNotFound) {
			h.k().out().fail(w, "", errs.New(errs.EPERM, "No hiring by that id in this space."))
			return
		}
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

// cover is PUT (cover the seat) and DELETE (end the cover).
func (h Questions) cover(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	space, role := r.PathValue("space"), r.PathValue("role")
	out := map[string]any{"space": space, "role": role, "covering": r.Method == http.MethodPut}
	var err error
	if r.Method == http.MethodPut {
		var c ask.StandIn
		c, err = h.Service.CoverSeat(r.Context(), s, space, role)
		out["until"] = c.Until
	} else if err = h.Service.Uncover(r.Context(), s, space, role); errors.Is(err, ask.ErrNotFound) {
		h.k().out().fail(w, "", errs.New(errs.EPERM, "You don't cover that seat."))
		return
	}
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

// cosign is a grant's decider signing it too (SB-7602).
func (h Questions) cosign(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	g, err := h.Service.CosignGrant(r.Context(), s, r.PathValue("id"))
	if err != nil {
		if errors.Is(err, ask.ErrNotFound) {
			h.k().out().fail(w, "", errs.New(errs.EPERM, "No grant by that id."))
			return
		}
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", g)
}

// stopAgent is Stop this agent, or Undo all (SB-7704, LAW-41).
func (h Questions) stopAgent(undo bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, ok := h.k().scope(w, r)
		if !ok {
			return
		}
		var body struct {
			Reason string `json:"reason"`
			Days   int    `json:"days"`
		}
		if r.ContentLength > 0 && !decode(r, &body) {
			h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body, if any, must be JSON with reason and days."))
			return
		}
		var out ask.StopReport
		var err error
		if undo {
			out, err = h.Service.UndoAll(r.Context(), s, r.PathValue("agent"), body.Days)
		} else {
			out, err = h.Service.StopAgent(r.Context(), s, r.PathValue("agent"), body.Reason, body.Days)
		}
		if err != nil {
			h.fail(w, err)
			return
		}
		h.k().out().ok(w, "", out)
	}
}

// induction is a role's induction pack, as its reader may see it (SB-7901).
func (h Questions) induction(w http.ResponseWriter, r *http.Request) {
	h.roleRead(w, r, func(ctx context.Context, s tenancy.Scope, name, role string) (any, error) {
		return h.Service.Induction(ctx, s, name, role)
	})
}

// hireStep is a hiring's induction confirmed, its questions edited, or its check run
// (SB-7901, SB-7902).
func (h Questions) hireStep(step string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, ok := h.k().scope(w, r)
		if !ok {
			return
		}
		name, id := r.PathValue("name"), r.PathValue("id")
		var out ask.Hire
		var err error
		switch step {
		case "induction":
			out, err = h.Service.ConfirmInduction(r.Context(), s, name, id)
		case "knowledge":
			var body ask.KnowledgeEdit
			if !decode(r, &body) {
				h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with questions."))
				return
			}
			out, err = h.Service.EditKnowledge(r.Context(), s, name, id, body.Questions)
		default:
			out, err = h.Service.RunKnowledge(r.Context(), s, name, id)
		}
		if err != nil {
			if errors.Is(err, ask.ErrNotFound) {
				h.k().out().fail(w, "", errs.New(errs.EPERM, "No hiring by that id in this space."))
				return
			}
			h.fail(w, err)
			return
		}
		h.k().out().ok(w, "", out)
	}
}

// frontDoor sends a request to the role whose responsibilities take it (SB-7905).
func (h Questions) frontDoor(w http.ResponseWriter, r *http.Request) {
	serveJSON(h, w, r, "The body must be JSON with text.", h.fail, func(ctx context.Context, s tenancy.Scope, body ask.DoorRequest) (ask.DoorResponse, error) {
		return h.Service.FrontDoor(ctx, s, body)
	})
}

// consultWork is an item's job agent asking another department, as the item's person (SB-7906).
func (h Questions) consultWork(w http.ResponseWriter, r *http.Request) {
	serveJSON(h, w, r, "The body must be JSON with space and question.", h.workFail, func(ctx context.Context, s tenancy.Scope, body ask.ConsultRequest) (ask.ItemConsult, error) {
		return h.Service.ConsultFor(ctx, s, r.PathValue("id"), body)
	})
}

// serveJSON reads a JSON body T as the caller, calls call and answers its R.
func serveJSON[T, R any](h Questions, w http.ResponseWriter, r *http.Request, bad string, fail func(http.ResponseWriter, error), call func(context.Context, tenancy.Scope, T) (R, error)) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body T
	if !decode(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "%s", bad))
		return
	}
	out, err := call(r.Context(), s, body)
	if err != nil {
		fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

// delegate is a role's holder naming who taps for their agent while they are away (SB-8004).
func (h Questions) delegate(w http.ResponseWriter, r *http.Request) {
	serveJSON(h, w, r, "The body must be JSON with email.", h.fail, func(ctx context.Context, s tenancy.Scope, body ask.DelegateRequest) (ask.StandIn, error) {
		return h.Service.SetDelegate(ctx, s, r.PathValue("space"), r.PathValue("role"), body.Email)
	})
}

// keepDrill is a steward keeping a drafted drill, or writing one (SB-8602).
func (h Questions) keepDrill(w http.ResponseWriter, r *http.Request) {
	serveJSON(h, w, r, "The body must be JSON with name, title and events, or the name of a drafted drill.", h.fail, func(ctx context.Context, s tenancy.Scope, body ask.DrillScenario) (ask.DrillScenario, error) {
		return h.Service.ConfirmDrill(ctx, s, r.PathValue("name"), body)
	})
}

// runDrill runs a drill, sealed (SB-8601, LAW-46).
func (h Questions) runDrill(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.RunDrill(r.Context(), s, r.PathValue("name"), r.PathValue("drill"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

// replay is a change replayed over the last 30 days (SB-8604).
func (h Questions) replay(w http.ResponseWriter, r *http.Request) {
	serveJSON(h, w, r, "The body must be JSON with kind and role.", h.fail, func(ctx context.Context, s tenancy.Scope, body ask.ReplayChange) (ask.ReplayResult, error) {
		return h.Service.Replay(ctx, s, r.PathValue("name"), body)
	})
}

// decideCommitment confirms, declines or marks kept a commitment to a customer (SB-8501).
func (h Questions) decideCommitment(w http.ResponseWriter, r *http.Request) {
	serveJSON(h, w, r, "The body must be JSON with confirm, or kept.", h.fail, func(ctx context.Context, s tenancy.Scope, body ask.CommitmentDecision) (ask.CommitmentView, error) {
		return h.Service.DecideCommitment(ctx, s, r.PathValue("name"), r.PathValue("id"), body)
	})
}

// account is one customer account at a glance, in the space ?space= names (SB-8503).
func (h Questions) account(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	space := r.URL.Query().Get("space")
	if space == "" {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "Name the account's space: ?space=NAME."))
		return
	}
	out, err := h.Service.AccountOf(r.Context(), s, space, r.PathValue("id"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

// delegateChoices are who the caller may name as their role's delegate (SB-8407).
func (h Questions) delegateChoices(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.DelegateChoicesOf(r.Context(), s, r.PathValue("space"), r.PathValue("role"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

// askHandover is a role's new holder asking its last holder for a handover brief (SB-8407).
func (h Questions) askHandover(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.AskForHandover(r.Context(), s, r.PathValue("name"), r.PathValue("role"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

// answerHandover is the last holder agreeing to, or declining, a handover ask (SB-8407).
func (h Questions) answerHandover(w http.ResponseWriter, r *http.Request) {
	serveJSON(h, w, r, "The body must be JSON with yes.", h.fail, func(ctx context.Context, s tenancy.Scope, body ask.HandoverAnswer) (ask.HandoverAnswered, error) {
		return h.Service.AnswerHandover(ctx, s, r.PathValue("id"), body)
	})
}

// delegated are the acts waiting for the caller's tap as a delegate (SB-8004).
func (h Questions) delegated(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.DelegatedActs(r.Context(), s)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"acts": out})
}

// proposeBatch is a steward proposing several roles' agents at once (SB-8305).
func (h Questions) proposeBatch(w http.ResponseWriter, r *http.Request) {
	serveJSON(h, w, r, "The body must be JSON with hires.", h.fail, func(ctx context.Context, s tenancy.Scope, body ask.BatchRequest) (ask.BatchResponse, error) {
		return h.Service.ProposeBatch(ctx, s, r.PathValue("name"), body)
	})
}

// decideBatch is the space's decider deciding a batch once (SB-8305).
func (h Questions) decideBatch(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.DecideBatch(r.Context(), s, r.PathValue("name"), r.PathValue("id"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

// readiness is how ready a role is, for a member (SB-8207).
func (h Questions) readiness(w http.ResponseWriter, r *http.Request) {
	h.roleRead(w, r, func(ctx context.Context, s tenancy.Scope, name, role string) (any, error) {
		return h.Service.RoleReadiness(ctx, s, name, role)
	})
}

// myCaptures are the caller's open questions from roles they left (SB-8206).
func (h Questions) myCaptures(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.MyCaptures(r.Context(), s)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"captures": out})
}

// answerCapture confirms the caller's answers, or declines (SB-8206).
func (h Questions) answerCapture(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	var body ask.CaptureRequest
	if !decode(r, &body) {
		h.k().out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with answers or decline."))
		return
	}
	view, drafted, err := h.Service.AnswerCapture(r.Context(), s, r.PathValue("id"), body)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]any{"capture": view, "drafted": drafted})
}

// briefing is a holder's first week in a role (SB-8005).
func (h Questions) briefing(w http.ResponseWriter, r *http.Request) {
	h.roleRead(w, r, func(ctx context.Context, s tenancy.Scope, name, role string) (any, error) {
		return h.Service.RoleBriefing(ctx, s, name, role)
	})
}

// spaceRead is a steward's read of what the staff relies on or where an agent would help.
func (h Questions) spaceRead(what string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, ok := h.k().scope(w, r)
		if !ok {
			return
		}
		var out any
		var err error
		switch what {
		case "relied":
			out, err = h.Service.Relied(r.Context(), s, r.PathValue("name"))
		case "missing":
			out, err = h.Service.Missing(r.Context(), s, r.PathValue("name"))
		case "promises":
			out, err = h.Service.PromisesOf(r.Context(), s, r.PathValue("name"))
		case "drills":
			out, err = h.Service.Drills(r.Context(), s, r.PathValue("name"))
		case "cover":
			out, err = h.Service.CoverOf(r.Context(), s, r.PathValue("name"))
		case "demand":
			out, err = h.Service.Demand(r.Context(), s, r.PathValue("name"))
		case "commitments":
			out, err = h.Service.CommitmentsOf(r.Context(), s, r.PathValue("name"))
		case "template":
			out, err = h.Service.TemplateBatchOf(r.Context(), s, r.PathValue("name"))
		default:
			out, err = h.Service.Staffing(r.Context(), s, r.PathValue("name"))
		}
		if err != nil {
			h.fail(w, err)
			return
		}
		h.k().out().ok(w, "", out)
	}
}
