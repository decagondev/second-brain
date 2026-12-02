package gateway

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/second-brain/internal/core/budget"
	"example.com/second-brain/internal/core/ports"
)

type fixedModel struct {
	err   error
	calls int
}

func (m *fixedModel) Complete(context.Context, ports.ModelRequest) (ports.ModelResponse, error) {
	m.calls++
	if m.err != nil {
		return ports.ModelResponse{}, m.err
	}
	return ports.ModelResponse{Text: "ok", Usage: ports.Usage{Input: 1_000_000, Output: 0}}, nil
}

type statScrub struct{}

func (statScrub) Scrub(s string) string { return s }

// SB-9304: each provider's calls, errors, rate limits and times are counted; its spend adds
// up across restarts; at its cap its calls are unavailable and the operator is told once.
func TestProviderStatsAndCaps(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	saved := map[string]map[string]float64{}
	told := 0
	st := &Stats{Caps: map[string]float64{"xai": 5}, Now: func() time.Time { return now },
		Load:  func(m string) (map[string]float64, error) { return saved[m], nil },
		Save:  func(m string, s map[string]float64) error { saved[m] = s; return nil },
		OnCap: func(p, m string, spent, cap float64) { told++ }}
	m := &fixedModel{}
	g := Gateway{Tenant: "acme-logistics", Provider: "xai", ModelID: "grok-4", Model: m, Secrets: statScrub{}, Stats: st,
		Budget: &budget.Guard{Tenant: "acme-logistics", MonthlyUSD: 1000, Price: budget.Price{InputPerM: 3, OutputPerM: 15}, Meter: nopMeter{}, Now: func() time.Time { return now }}}
	for i := 0; i < 2; i++ {
		if _, err := g.Complete(context.Background(), ports.ModelRequest{}); err != nil {
			t.Fatal(err)
		}
	}
	h := st.Health()
	if len(h) != 1 || h[0].Calls != 2 || h[0].SpentUSD != 6 || !h[0].Capped || told != 1 {
		t.Fatalf("health %+v told %d", h, told)
	}
	if _, err := g.Complete(context.Background(), ports.ModelRequest{}); !errors.Is(err, ErrUnavailable) || m.calls != 2 {
		t.Fatalf("past the cap: %v, %d calls", err, m.calls)
	}
	if saved["2026-12"]["xai"] != 6 {
		t.Fatalf("saved %v", saved)
	}
	// A new Stats (a restart) reads the month's spend back; a new month starts at 0.
	st2 := &Stats{Caps: st.Caps, Now: st.Now, Load: st.Load}
	if !st2.capped("xai") {
		t.Fatal("the spend didn't survive a restart")
	}
	now = now.AddDate(0, 1, 0)
	if st2.capped("xai") {
		t.Fatal("a new month is still capped")
	}
	// Errors and rate limits count.
	m.err = ports.ErrRateLimited
	g.Retries, g.Sleep = 1, func(context.Context, time.Duration) error { return nil }
	_, _ = g.Complete(context.Background(), ports.ModelRequest{})
	if h := st.Health(); h[0].Errors != 1 || h[0].RateLimited != 2 {
		t.Fatalf("errors %+v", h)
	}
}

// SB-9305: a rate limit that says how long is waited for that long.
func TestRetryAfterIsWaited(t *testing.T) {
	m := &fixedModel{err: ports.RateLimitError{After: 2 * time.Second}}
	var waited []time.Duration
	g := Gateway{Provider: "xai", ModelID: "g", Model: m, Secrets: statScrub{}, Retries: 1,
		Sleep: func(_ context.Context, d time.Duration) error { waited = append(waited, d); m.err = nil; return nil }}
	if _, err := g.Complete(context.Background(), ports.ModelRequest{}); err != nil {
		t.Fatal(err)
	}
	if len(waited) != 1 || waited[0] != 2*time.Second {
		t.Fatalf("waited %v", waited)
	}
}

type nopMeter struct{}

func (nopMeter) Spent(context.Context, string, string) (float64, error) { return 0, nil }

func (nopMeter) Add(context.Context, string, string, float64) error { return nil }
