package gateway

import (
	"context"
	"errors"

	"example.com/second-brain/internal/core/budget"
	"example.com/second-brain/internal/core/ports"
)

// ErrNotGated is a call to a model that hasn't passed this cell's gate (LAW-49 proposed):
// it is unavailable, so the call falls back to a gated model or the ask shows passages.
var ErrNotGated = errors.New("gateway: the model hasn't passed this cell's gate")

// Gated is a model that answers only while Ok says it passed its gate for the release the
// cell runs (sb-models(7), The gate; SB-9107). Ok is asked at every call, so a gate run
// while the cell runs counts from the next call.
type Gated struct {
	Model ports.Model
	Ok    func() bool
}

// Complete implements ports.Model.
func (g Gated) Complete(ctx context.Context, req ports.ModelRequest) (ports.ModelResponse, error) {
	if g.Ok == nil || !g.Ok() {
		return ports.ModelResponse{}, errors.Join(ErrUnavailable, ErrNotGated)
	}
	return g.Model.Complete(ctx, req)
}

// Inner is the model Gated wraps.
func (g Gated) Inner() ports.Model { return g.Model }

// gatewayOf is the Gateway inside m, through a Gated wrapper.
func gatewayOf(m ports.Model) (Gateway, bool) {
	if g, ok := m.(Gated); ok {
		m = g.Model
	}
	g, ok := m.(Gateway)
	return g, ok
}

// whyFailed is a short reason a call moved to a fallback (SB-9106), for the trace.
func whyFailed(err error) string {
	switch {
	case errors.Is(err, ErrNotGated):
		return "not gated"
	case errors.Is(err, ErrBusy):
		return "busy"
	case errors.Is(err, ports.ErrRateLimited):
		return "rate limited"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	default:
		return "unavailable"
	}
}

// noteFailover records on ctx's tally that a call moved on, and why.
func noteFailover(ctx context.Context, err error) { budget.TallyOf(ctx).FailOver(whyFailed(err)) }
