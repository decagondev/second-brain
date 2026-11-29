package toolbus

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"example.com/second-brain/internal/core/approvals"
	"example.com/second-brain/internal/core/ports"
)

// writeTool is an agent write tool that records what the bus asked of it.
type writeTool struct {
	t       *trace
	receipt string
	err     error
	keys    []string
}

func (w *writeTool) Act(_ context.Context, a ports.ToolAct) (string, error) {
	w.t.add("act")
	w.keys = append(w.keys, a.Key)
	return w.receipt, w.err
}

func (w *writeTool) Undo(_ context.Context, a ports.ToolAct, receipt string) (string, error) {
	w.t.add("undo")
	return "undo-" + receipt, w.err
}

func ownFixture(t *testing.T) (*fixture, *writeTool, OwnAct) {
	t.Helper()
	f := newFixture()
	w := &writeTool{t: f.tr, receipt: "linear-1"}
	f.bus.Own = map[string]OwnTool{"linear-issue": {Name: "linear-issue", Connector: "tickets", Undo: true, Adapter: w}}
	payload := json.RawMessage(`{"text":"The queue is fixed."}`)
	h, err := approvals.Hash("agent:linear-issue", "SUP", payload)
	if err != nil {
		t.Fatal(err)
	}
	a := OwnAct{ID: "aa_1", Agent: "head-support", Tool: "linear-issue", Space: "support", AuditSpace: "spc_support", Target: "SUP",
		Payload: payload, PayloadSHA256: h, User: "usr_kim", Email: "kim@acme.example",
		Approval: OwnApproval{Kind: ByTap, By: "usr_kim", Hash: h}}
	return f, w, a
}

// SB-7405: a tap by its own person on exactly the payload runs it, in the bus's order, with the
// tap named on the audit row ahead and the act's id as its idempotency key.
func TestAnOwnTapRunsInTheBusOrder(t *testing.T) {
	f, w, a := ownFixture(t)
	r, err := f.bus.RunOwn(context.Background(), sc(t, "usr_kim"), a)
	if err != nil || r.State != approvals.Ran || r.Receipt != "linear-1" {
		t.Fatalf("%+v %v", r, err)
	}
	if got := strings.Join(f.tr.evs, " "); got != "audit:Executing act audit:Ran" {
		t.Fatalf("order %q", got)
	}
	if f.aud.rows[0].Approval != "tap:usr_kim" || f.aud.rows[0].PayloadSHA256 != a.PayloadSHA256 || f.aud.rows[1].Receipt != "linear-1" || w.keys[0] != "aa_1" {
		t.Fatalf("rows %+v keys %v", f.aud.rows, w.keys)
	}
}

// LAW-15, LAW-37, LAW-39: anything but its own person's approval of this payload never acts.
func TestOnlyItsOwnPersonsApprovalOfThisPayloadActs(t *testing.T) {
	ctx := context.Background()
	for name, c := range map[string]struct {
		as   string
		edit func(*OwnAct)
		err  error // refused before any audit row
	}{
		"another's tap":       {as: "usr_kim", edit: func(a *OwnAct) { a.Approval.By = "usr_lee" }},
		"a tap on another":    {as: "usr_kim", edit: func(a *OwnAct) { a.Approval.Hash = strings.Repeat("0", 64) }},
		"an edited payload":   {as: "usr_kim", edit: func(a *OwnAct) { a.Payload = json.RawMessage(`{"text":"Something else."}`) }},
		"no approval":         {as: "usr_kim", edit: func(a *OwnAct) { a.Approval = OwnApproval{} }},
		"a grant, none known": {as: "usr_kim", edit: func(a *OwnAct) { a.Approval = OwnApproval{Kind: ByGrant, Grant: "gr_1"} }},
		"as someone else":     {as: "usr_lee", edit: func(a *OwnAct) {}, err: ErrPerm},
		"not in the registry": {as: "usr_kim", edit: func(a *OwnAct) { a.Tool = "wire-money" }, err: ErrPerm},
	} {
		f, w, a := ownFixture(t)
		c.edit(&a)
		r, err := f.bus.RunOwn(ctx, sc(t, c.as), a)
		switch {
		case c.err != nil && (!errors.Is(err, c.err) || len(f.aud.rows) != 0):
			t.Fatalf("%s: %+v %v, rows %d", name, r, err, len(f.aud.rows))
		case c.err == nil && (err != nil || r.State != approvals.DidNotRun || !strings.Contains(r.Reason, "ENOAPPROVAL")):
			t.Fatalf("%s: %+v %v", name, r, err)
		case c.err == nil && strings.Join(f.tr.evs, " ") != "audit:Executing audit:DidNotRun":
			t.Fatalf("%s: order %v", name, f.tr.evs)
		}
		if len(w.keys) != 0 {
			t.Fatalf("%s: the tool acted", name)
		}
	}
}

// LAW-39: a grant approves an act only while the grant check says it still covers it.
func TestAGrantApprovesOnlyWhatItCovers(t *testing.T) {
	ctx := context.Background()
	f, w, a := ownFixture(t)
	a.Approval = OwnApproval{Kind: ByGrant, Grant: "gr_1"}
	covers := true
	f.bus.Grants = func(_ context.Context, id string, o OwnAct) error {
		if id != "gr_1" || o.ID != a.ID || !covers {
			return errors.New("withdrawn")
		}
		return nil
	}
	if r, err := f.bus.RunOwn(ctx, sc(t, "usr_kim"), a); err != nil || r.State != approvals.Ran || f.aud.rows[0].Approval != "grant:gr_1" {
		t.Fatalf("%+v %v", r, err)
	}
	covers = false
	a.ID = "aa_2"
	if r, err := f.bus.RunOwn(ctx, sc(t, "usr_kim"), a); err != nil || r.State != approvals.DidNotRun || len(w.keys) != 1 {
		t.Fatalf("a withdrawn grant: %+v %v", r, err)
	}
}

// SB-7403, LAW-10: before its hold ends nothing is audited or run; a Stop read just before the
// act, or a kill at either check, stops it.
func TestTheHoldItsStopAndTheKillSwitch(t *testing.T) {
	ctx := context.Background()
	f, w, a := ownFixture(t)
	a.HoldUntil = f.bus.Now().Add(15 * time.Minute)
	if _, err := f.bus.RunOwn(ctx, sc(t, "usr_kim"), a); !errors.Is(err, ErrHeld) || len(f.aud.rows) != 0 {
		t.Fatalf("in its hold: %v, rows %d", err, len(f.aud.rows))
	}
	a.At = a.HoldUntil
	a.Stopped = func(context.Context) (bool, error) { return true, nil }
	if r, err := f.bus.RunOwn(ctx, sc(t, "usr_kim"), a); err != nil || r.State != approvals.DidNotRun || r.Reason != "stopped by its person" {
		t.Fatalf("stopped: %+v %v", r, err)
	}
	a.Stopped = func(context.Context) (bool, error) { return false, errors.New("store down") }
	if r, _ := f.bus.RunOwn(ctx, sc(t, "usr_kim"), a); r.State != approvals.DidNotRun {
		t.Fatalf("a Stop that can't be read ran: %+v", r)
	}
	a.Stopped = nil
	f.kill.killed = true
	if _, err := f.bus.RunOwn(ctx, sc(t, "usr_kim"), a); !errors.Is(err, ErrKilled) {
		t.Fatalf("killed: %v", err)
	}
	if len(w.keys) != 0 {
		t.Fatal("the tool acted")
	}
}

// LAW-04, LAW-05: no audit row, nothing runs; no receipt, DidNotRun; the same act runs once.
func TestAuditFirstReceiptOrNothingAndOnce(t *testing.T) {
	ctx := context.Background()
	f, w, a := ownFixture(t)
	f.aud.fail = true
	if _, err := f.bus.RunOwn(ctx, sc(t, "usr_kim"), a); !errors.Is(err, ErrUnaudited) || len(w.keys) != 0 {
		t.Fatalf("unaudited: %v", err)
	}
	f.aud.fail, w.receipt = false, ""
	if r, _ := f.bus.RunOwn(ctx, sc(t, "usr_kim"), a); r.State != approvals.DidNotRun || !strings.Contains(r.Reason, "ENORECEIPT") {
		t.Fatalf("no receipt: %+v", r)
	}
	f, w, a = ownFixture(t)
	f.bus.Receipts = receipts{}
	for i := 0; i < 2; i++ {
		if r, err := f.bus.RunOwn(ctx, sc(t, "usr_kim"), a); err != nil || r.State != approvals.Ran || r.Receipt != "linear-1" {
			t.Fatalf("run %d: %+v %v", i, r, err)
		}
	}
	if len(w.keys) != 1 {
		t.Fatalf("acted %d times", len(w.keys))
	}
}

// SB-7403: an undo is its own person's, audited ahead, through the bus.
func TestAnUndoRunsThroughTheBus(t *testing.T) {
	ctx := context.Background()
	f, _, a := ownFixture(t)
	if _, err := f.bus.UndoOwn(ctx, sc(t, "usr_lee"), a, "linear-1"); !errors.Is(err, ErrPerm) {
		t.Fatalf("someone else's undo: %v", err)
	}
	rc, err := f.bus.UndoOwn(ctx, sc(t, "usr_kim"), a, "linear-1")
	if err != nil || rc != "undo-linear-1" || strings.Join(f.tr.evs, " ") != "audit:Executing undo audit:Ran" || f.aud.rows[0].Approval != "undo:usr_kim" {
		t.Fatalf("%q %v %v", rc, err, f.tr.evs)
	}
}
