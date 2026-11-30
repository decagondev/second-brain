package toolbus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"example.com/second-brain/internal/core/approvals"
	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/kill"
	"example.com/second-brain/internal/core/policy"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// An agent's act, approved by its own person (sb-agents(7), The tool bus; sb-approvals(7),
// Agents' acts; SB-7401, SB-7403, SB-7405). A head's act with a write tool takes the bus's
// path like every call: kill check, authorise as its person, audit row ahead with the
// approval id and the payload hash, approval check (its person's tap on exactly that payload,
// LAW-15, or a grant they signed that still covers it, LAW-39), kill re-check, the hold and
// its Stop, act, receipt. Its undo is its person's and takes the bus too. Nothing else calls a
// write tool's Act or Undo (tools/check/toolbus.py).

// The kinds of an own person's approval.
const (
	ByTap   = "tap"
	ByGrant = "grant"
)

// OwnTool is one agent write tool of the release's registry: its connector kind (for kill
// switches), whether it can undo, and its adapter.
type OwnTool struct {
	Name      string
	Connector string
	Undo      bool
	Adapter   ports.ActTool
}

// OwnApproval is an act's approval by its own person: their tap (By, with the Hash they
// echoed) or a grant they signed.
type OwnApproval struct {
	Kind  string
	By    string
	Hash  string
	Grant string
}

// ID is the approval as its audit rows name it: tap:USER or grant:gr_….
func (o OwnApproval) ID() string {
	if o.Kind == ByGrant {
		return "grant:" + o.Grant
	}
	return "tap:" + o.By
}

// OwnAct is a head's act as the bus runs it.
type OwnAct struct {
	ID         string // the act's id, its idempotency key
	Agent      string // the head
	Tool       string
	Space      string // by name
	AuditSpace string // the space its audit rows carry, "" for company
	Target     string
	// Place is the space its target lives in, placed by code from the target's own record
	// (SB-7601); a cell with information barriers authorises the act against that space.
	// "" places it by Target, as any call.
	Place         string
	Payload       json.RawMessage
	PayloadSHA256 string // approvals.Hash("agent:"+Tool, Target, Payload)
	User, Email   string // the person it stands in for
	// Delegate is who its person named to tap for them while they are away (SB-8004), set
	// only while they are; a tap by them is as good as their person's.
	Delegate  string
	Approval  OwnApproval
	HoldUntil time.Time
	// At is the moment it runs, the business tick's for a held act; zero is the bus's clock.
	At time.Time
	// Stopped says, just before the tool acts, whether its person stopped it in its hold
	// (SB-7403); an error is never "not stopped". nil is an act with no hold to stop.
	Stopped func(ctx context.Context) (bool, error)
}

// OwnResult is what became of an act: Ran with the tool's receipt, or DidNotRun and why.
type OwnResult struct {
	State   approvals.State
	Receipt string
	Reason  string
}

// Grants says whether the grant id still covers act a as it is about to run (LAW-39): signed
// by a's person, active, for its head and action, its space, within its limits today. nil
// error is yes.
type Grants func(ctx context.Context, id string, a OwnAct) error

// ErrHeld is an act whose hold hasn't ended: nothing was audited and nothing ran.
var ErrHeld = fmt.Errorf("%w: the act's hold hasn't ended", ErrNoApproval)

// own is the registry's tool for a, after the checks every own act starts with.
func (b *Bus) own(s tenancy.Scope, user, name string) (OwnTool, error) {
	if err := s.Check(); err != nil || s.Tenant() != b.Tenant {
		return OwnTool{}, fmt.Errorf("%w: no valid scope for this cell", ErrPerm)
	}
	if user == "" || s.User() != user {
		return OwnTool{}, fmt.Errorf("%w: an agent's act runs only as its own person (LAW-37)", ErrPerm)
	}
	t, ok := b.Own[name]
	if !ok || t.Adapter == nil {
		return OwnTool{}, fmt.Errorf("%w: tool %q is not in the release's registry", ErrPerm, name)
	}
	return t, nil
}

// RunOwn runs a head's act as its person s, approved by them.
func (b *Bus) RunOwn(ctx context.Context, s tenancy.Scope, a OwnAct) (OwnResult, error) {
	tool, err := b.own(s, a.User, a.Tool)
	if err != nil {
		return OwnResult{}, err
	}
	at := a.At
	if at.IsZero() {
		at = b.Now()
	}
	if at.Before(a.HoldUntil) {
		return OwnResult{}, ErrHeld
	}
	op := kill.Op{Agent: a.Agent, Connector: tool.Connector, Consequential: true, Space: a.Space}
	// 1. Kill check.
	if err := b.Kill.Check(op); err != nil {
		return OwnResult{}, err
	}
	// 2. Authorise as its person, with the target's barrier facts in a cell with barriers.
	target := a.Target
	if a.Place != "" { // SB-7601: an agent's target is placed by its space
		target = PlacedPrefix + a.Place
	}
	bctx, err := b.targetContext(ctx, s, target, nil)
	if err != nil {
		return OwnResult{}, err
	}
	decision := b.Policy.Authorise(ctx, s, "call_tool", policy.Entity{Type: "Tool", ID: tool.Name, Tenant: b.Tenant,
		// consequential is the approvals' sense: no workflow approvers; its person approves it.
		Attrs: map[string]any{"name": tool.Name, "connector": tool.Connector, "consequential": false}}, bctx)
	if decision.Decision != policy.Allow {
		return OwnResult{}, fmt.Errorf("%w: %s (%s)", ErrPerm, decision.Reason, decision.Decision)
	}
	// 3. Audit row ahead, with the approval id and the payload hash (LAW-04).
	approval := a.Approval.ID()
	if _, err := b.Audit.Write(ctx, audit.Event{Actor: "agent:" + a.Agent, Space: a.AuditSpace, Kind: "tool_call", Subject: a.ID, State: string(approvals.Executing),
		Approval: approval, PayloadSHA256: a.PayloadSHA256, Reason: "act: " + tool.Name}); err != nil {
		return OwnResult{}, ErrUnaudited
	}
	end := func(state approvals.State, receipt, reason string) (OwnResult, error) {
		reason = clean(reason)
		// The outcome is audited; if that write fails the result still says what happened.
		_, _ = b.Audit.Write(ctx, audit.Event{Actor: "sys_executor", Space: a.AuditSpace, Kind: "tool_call", Subject: a.ID, State: string(state),
			Approval: approval, PayloadSHA256: a.PayloadSHA256, Receipt: receipt, Reason: reason})
		return OwnResult{State: state, Receipt: receipt, Reason: reason}, nil
	}
	// 4. Approval check: this payload, approved by its own person (LAW-15, LAW-39).
	if why := b.ownApproved(ctx, a); why != "" {
		return end(approvals.DidNotRun, "", "ENOAPPROVAL: "+why)
	}
	// Kill re-check.
	if err := b.Kill.Check(op); err != nil {
		return end(approvals.DidNotRun, "", err.Error())
	}
	// The hold's Stop, read again just before the act (SB-7403).
	if a.Stopped != nil {
		stopped, err := a.Stopped(ctx)
		switch {
		case err != nil:
			return end(approvals.DidNotRun, "", "whether it was stopped can't be read: "+err.Error())
		case stopped:
			return end(approvals.DidNotRun, "", "stopped by its person")
		}
	}
	// 5. Act, under the act's id, once; Ran only with a receipt (LAW-05).
	if b.Receipts != nil {
		prior, seen, err := b.Receipts.Get(ctx, b.Tenant, a.ID)
		switch {
		case err != nil:
			return end(approvals.DidNotRun, "", "idempotency store unavailable: "+err.Error())
		case seen:
			return end(approvals.Ran, prior, "receipt (already ran under this key)")
		}
	}
	to := b.ActTimeout
	if to == 0 {
		to = 30 * time.Second
	}
	actx, cancel := context.WithTimeout(ctx, to)
	rc, err := tool.Adapter.Act(actx, ports.ToolAct{Tool: a.Tool, Space: a.Space, Target: a.Target, Payload: a.Payload, User: a.User, Email: a.Email, Key: a.ID})
	cancel()
	switch {
	case err != nil:
		return end(approvals.DidNotRun, "", "act failed: "+err.Error())
	case rc == "":
		return end(approvals.DidNotRun, "", "ENORECEIPT: the target returned no receipt")
	}
	if b.Receipts != nil {
		_ = b.Receipts.Put(ctx, b.Tenant, a.ID, rc)
	}
	return end(approvals.Ran, rc, "receipt")
}

// ownApproved is "" when a's approval is its own person's for exactly its payload, else why.
func (b *Bus) ownApproved(ctx context.Context, a OwnAct) string {
	if h, err := approvals.Hash("agent:"+a.Tool, a.Target, a.Payload); err != nil || h != a.PayloadSHA256 {
		return "the payload no longer matches its hash"
	}
	switch a.Approval.Kind {
	case ByTap:
		switch {
		case a.Approval.By != a.User && (a.Delegate == "" || a.Approval.By != a.Delegate):
			return "a tap is its own person's, or their delegate's while they are away"
		case a.Approval.Hash != a.PayloadSHA256:
			return "the tap is for another payload (LAW-15)"
		}
		return ""
	case ByGrant:
		if b.Grants == nil || a.Approval.Grant == "" {
			return "no grant covers it"
		}
		if err := b.Grants(ctx, a.Approval.Grant, a); err != nil {
			return "the grant doesn't cover it: " + err.Error()
		}
		return ""
	}
	return "no approval"
}

// ErrUndo is an undo the tool didn't do.
var ErrUndo = errors.New("toolbus: EUNAVAIL the undo didn't run")

// UndoOwn is its person s undoing a run act a whose receipt is receipt: kill check for the
// tool's connector, audit row ahead, Undo, then the undo's receipt.
func (b *Bus) UndoOwn(ctx context.Context, s tenancy.Scope, a OwnAct, receipt string) (string, error) {
	tool, err := b.own(s, a.User, a.Tool)
	if err != nil {
		return "", err
	}
	if !tool.Undo || receipt == "" {
		return "", fmt.Errorf("%w: %s can't undo it", ErrPerm, tool.Name)
	}
	if err := b.Kill.Check(kill.Op{Connector: tool.Connector, Consequential: true, Space: a.Space}); err != nil {
		return "", err
	}
	approval := "undo:" + s.User()
	if _, err := b.Audit.Write(ctx, audit.Event{Actor: s.User(), Space: a.AuditSpace, Kind: "tool_call", Subject: a.ID, State: string(approvals.Executing),
		Approval: approval, PayloadSHA256: a.PayloadSHA256, Reason: "undo: " + tool.Name}); err != nil {
		return "", ErrUnaudited
	}
	to := b.ActTimeout
	if to == 0 {
		to = 30 * time.Second
	}
	actx, cancel := context.WithTimeout(ctx, to)
	rc, err := tool.Adapter.Undo(actx, ports.ToolAct{Tool: a.Tool, Space: a.Space, Target: a.Target, Payload: a.Payload, User: a.User, Email: a.Email, Key: a.ID + ":undo"}, receipt)
	cancel()
	if err != nil || rc == "" {
		reason := "ENORECEIPT: the undo returned no receipt"
		if err != nil {
			reason = "undo failed: " + err.Error()
		}
		_, _ = b.Audit.Write(ctx, audit.Event{Actor: "sys_executor", Space: a.AuditSpace, Kind: "tool_call", Subject: a.ID, State: string(approvals.DidNotRun),
			Approval: approval, PayloadSHA256: a.PayloadSHA256, Reason: clean(reason)})
		return "", ErrUndo
	}
	// The outcome is audited; if that write fails the receipt still says what happened.
	_, _ = b.Audit.Write(ctx, audit.Event{Actor: "sys_executor", Space: a.AuditSpace, Kind: "tool_call", Subject: a.ID, State: string(approvals.Ran),
		Approval: approval, PayloadSHA256: a.PayloadSHA256, Receipt: rc, Reason: "undone"})
	return rc, nil
}

// PlacedPrefix marks a target the caller placed by code in a space, space:NAME
// (barrier.SpaceTarget; SB-7601).
const PlacedPrefix = "space:"
