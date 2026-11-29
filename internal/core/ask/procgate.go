package ask

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// Each procedure passes before an agent runs it (sb-evals(7), Procedure cases; SB-7207): a
// procedure with an [agent] step needs at least MinProcedureCases cases of its own, passed
// by the evals job on its current version and the release the cell runs, before an agent
// run starts. A failure holds agent runs of that procedure only; people's runs go on, and
// no procedure case ever holds a release.

// Procedure case limits.
const (
	MinProcedureCases = 5
	MaxProcedureCases = 20 // a procedure's cases kept; the oldest made from runs go first
)

// ProcedureGateState is one procedure's last gate run, as state/evals/procedures.json keeps it.
type ProcedureGateState struct {
	Version int      `json:"version"`
	Release string   `json:"release"`
	Cases   int      `json:"cases"`
	Passed  bool     `json:"passed"`
	Failed  []string `json:"failed,omitempty"`
	Told    int      `json:"told,omitempty"` // the version its owner was told was held
}

// ProcedureCases splits cases into the ones that may hold a release and each procedure's.
func ProcedureCases(cs []EvalCase) (release []EvalCase, byProc map[string][]EvalCase) {
	byProc = map[string][]EvalCase{}
	for _, c := range cs {
		if c.Procedure != "" {
			byProc[c.Procedure] = append(byProc[c.Procedure], c)
		} else {
			release = append(release, c)
		}
	}
	return release, byProc
}

// GateOpen says whether an agent run of doc at version may start under release, from its
// cases and its last gate run, and why not.
func GateOpen(cases []EvalCase, st ProcedureGateState, found bool, version int, release string) (bool, string) {
	n := len(ActiveCases(cases))
	switch {
	case n < MinProcedureCases:
		return false, fmt.Sprintf("it has %d of the %d eval cases an agent run needs", n, MinProcedureCases)
	case !found || st.Version != version || st.Release != release:
		return false, "its cases haven't run on this version and release yet"
	case !st.Passed:
		return false, "it is held: " + strings.Join(st.Failed, ", ") + " failed"
	}
	return true, ""
}

// procedureCases makes, from an accepted agent run, one case per agent step that cited,
// run as the person who accepted it, who has just reviewed it (SB-7207).
func (x Stewards) procedureCases(ctx context.Context, s tenancy.Scope, w WorkItem) error {
	if w.Run == "" || w.Procedure == "" || x.Evals == nil || x.Actions == nil {
		return nil
	}
	steps, err := (Legwork{Stewards: x, Actions: x.Actions, Agent: x.Agent}).runSteps(ctx, w.Space, w.Run)
	if err != nil {
		return err
	}
	all, err := x.Evals.EvalCases(ctx, x.Agent.Tenant)
	if err != nil {
		return fmt.Errorf("%w: eval cases: %v", ErrUnavailable, err)
	}
	var mine []EvalCase
	for _, c := range all {
		if c.Procedure == w.Procedure {
			mine = append(mine, c)
		}
	}
	for _, a := range steps {
		if !a.Agent || len(a.Cites) == 0 {
			continue
		}
		c := EvalCase{ID: x.NewID("ev_"), Tenant: x.Agent.Tenant, Space: SpaceKey(w.Space), Question: "Step " + fmt.Sprint(a.Step) + " of " + w.Title + ": " + a.Text,
			Expect: docKey(a.Cites[0]), ExpectVersion: versionOf(a.Cites[0]), By: s.User(), At: x.Now().UTC(), Agent: AgentProcedureStep, From: w.ID,
			Procedure: w.Procedure, Step: a.Step}
		if err := x.Evals.PutEvalCase(ctx, c); err != nil {
			return fmt.Errorf("%w: eval cases: %v", ErrUnavailable, err)
		}
		mine = append(mine, c)
		if err := x.auditCase(ctx, s, c.ID, "added", w.Space); err != nil {
			return err
		}
	}
	if len(mine) > MaxProcedureCases {
		sort.Slice(mine, func(i, j int) bool { return mine[i].At.Before(mine[j].At) })
		for _, c := range mine[:len(mine)-MaxProcedureCases] {
			if err := x.Evals.DeleteEvalCase(ctx, x.Agent.Tenant, c.ID); err != nil {
				return fmt.Errorf("%w: eval cases: %v", ErrUnavailable, err)
			}
		}
	}
	return nil
}

// AddProcedureCase is a steward adding a case for step of procedure (KIND:ID), held by space
// name, expecting a document they can open now (SB-7207).
func (x Stewards) AddProcedureCase(ctx context.Context, s tenancy.Scope, name, procedure string, step int, expect string) (EvalCase, error) {
	if err := x.reviewer(ctx, s, name); err != nil {
		return EvalCase{}, err
	}
	if x.Evals == nil {
		return EvalCase{}, fmt.Errorf("%w: this cell keeps no eval cases", ErrUnavailable)
	}
	expect = docKey(strings.TrimSpace(expect))
	cand, err := x.candidates(ctx, []string{name}, RecordProcedure)
	if err != nil {
		return EvalCase{}, err
	}
	for _, r := range cand {
		if r.key != procedure {
			continue
		}
		text, whole, err := x.Agent.wholeDoc(ctx, s, r.c)
		if err != nil {
			return EvalCase{}, err
		}
		steps, _ := ParseProcedure(text)
		for _, st := range steps {
			if st.N != step || !st.Agent || !whole {
				continue
			}
			ok, err := x.Agent.openAll(ctx, s, []string{expect})
			if err != nil {
				return EvalCase{}, err
			}
			if !ok {
				return EvalCase{}, fmt.Errorf("%w: you can't open %s", ErrInvalid, expect)
			}
			c := EvalCase{ID: x.NewID("ev_"), Tenant: x.Agent.Tenant, Space: SpaceKey(name), Question: "Step " + fmt.Sprint(st.N) + " of " + titleOrID(r.c) + ": " + st.Text,
				Expect: expect, By: s.User(), At: x.Now().UTC(), Agent: AgentProcedureStep, Procedure: procedure, Step: st.N}
			if err := x.Evals.PutEvalCase(ctx, c); err != nil {
				return EvalCase{}, fmt.Errorf("%w: eval cases: %v", ErrUnavailable, err)
			}
			return c, x.auditCase(ctx, s, c.ID, "added", name)
		}
		return EvalCase{}, fmt.Errorf("%w: step %d of %s isn't an [agent] step you can open", ErrInvalid, step, procedure)
	}
	return EvalCase{}, fmt.Errorf("%w: space %s holds no procedure %s", ErrInvalid, name, procedure)
}

// ProcedureOwner is who answers for procedure doc, among spaces: its owner front matter
// (a role's active holders, or an email), as user ids, and the space that holds it; no one
// for a procedure without an owner, whose stewards the caller tells.
func (x Stewards) ProcedureOwner(ctx context.Context, doc string, spaces []string) ([]string, string, error) {
	cand, err := x.candidates(ctx, spaces, RecordProcedure)
	if err != nil {
		return nil, "", err
	}
	for _, r := range cand {
		if r.key != doc {
			continue
		}
		users, err := x.ownerUsers(ctx, r.space, whoOf(r.fm["owner"]))
		return users, r.space, err
	}
	return nil, "", nil
}

// CurrentVersion is a document's (KIND:ID) latest version in the index; found false when it
// isn't there.
func (a Agent) CurrentVersion(ctx context.Context, doc string) (int, bool, error) {
	lk, ok := a.Index.(ports.DocLookup)
	if !ok {
		return 0, false, fmt.Errorf("%w: the index can't look up documents", ErrUnavailable)
	}
	kind, id, _ := strings.Cut(doc, ":")
	chunks, err := lk.Docs(ctx, a.Tenant, ports.DocQuery{Refs: []ports.SourceRef{{Kind: kind, ID: id}}})
	if err != nil {
		return 0, false, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	v := 0
	for _, c := range chunks {
		if c.Version > v {
			v = c.Version
		}
	}
	return v, v > 0, nil
}
