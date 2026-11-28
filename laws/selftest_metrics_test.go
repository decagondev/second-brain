package laws

import (
	"context"
	"math/rand"
	"testing"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// SB-6603: a scorecard that checks the metric but not what its value was counted from is
// caught.
func TestSelfAValueCountedFromClosedDocumentsIsCaught(t *testing.T) {
	failsSomewhere(t, "a value counted from documents the viewer can't open", func(r *rand.Rand) error {
		return law35(r, func(a ask.Agent) func(context.Context, tenancy.Scope, []ports.Chunk, map[string]ask.MetricSnapshot) ([]ask.MetricRow, int, error) {
			return func(ctx context.Context, s tenancy.Scope, ms []ports.Chunk, snaps map[string]ask.MetricSnapshot) ([]ask.MetricRow, int, error) {
				bare := map[string]ask.MetricSnapshot{}
				for k, v := range snaps {
					v.Refs = nil
					bare[k] = v
				}
				return a.VisibleMetrics(ctx, s, ms, bare)
			}
		})
	})
}
