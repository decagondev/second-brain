package gateway

import (
	"errors"
	"sort"
	"sync"
	"time"
)

// Providers' health and spend (sb-models(7), Watching providers; SB-9304): every gateway of
// a cell shares one Stats, which counts each provider's calls, errors and rate limits, keeps
// its last 200 call times for p50 and p95, when it last answered, and what it cost this
// month against its cap. A provider past its cap is unavailable until the month ends, so
// the next fallback answers, and the operator is told once.

type outcome int

const (
	outcomeRateLimited outcome = iota
)

const samples = 200

type providerStat struct {
	calls, errors, rateLimited int
	times                      []time.Duration
	next                       int
	lastSuccess                time.Time
}

// Stats is the cell's per-provider health and spend. Its methods are safe on nil.
type Stats struct {
	// Caps is each provider's monthly cap in dollars (sb-cell(5), model.providers); none is
	// no cap.
	Caps map[string]float64
	Now  func() time.Time
	// Load and Save keep the month's spend across restarts (state/models/spend-MONTH.json);
	// nil keeps it in memory.
	Load func(month string) (map[string]float64, error)
	Save func(month string, spend map[string]float64) error
	// OnCap is told once a month when a provider reaches its cap.
	OnCap func(provider, month string, spent, cap float64)

	mu    sync.Mutex
	p     map[string]*providerStat
	month string
	spent map[string]float64
	told  map[string]bool
}

func (s *Stats) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// roll moves to the current month, loading its spend; s.mu is held.
func (s *Stats) roll() {
	m := s.now().UTC().Format("2006-01")
	if m == s.month && s.spent != nil {
		return
	}
	s.month, s.spent, s.told = m, map[string]float64{}, map[string]bool{}
	if s.Load != nil {
		if got, err := s.Load(m); err == nil && got != nil {
			s.spent = got
		}
	}
}

func (s *Stats) stat(provider string) *providerStat {
	if s.p == nil {
		s.p = map[string]*providerStat{}
	}
	p := s.p[provider]
	if p == nil {
		p = &providerStat{}
		s.p[provider] = p
	}
	return p
}

// record counts one call to provider that took d and ended in err.
func (s *Stats) record(provider string, d time.Duration, err error) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.stat(provider)
	p.calls++
	if err != nil {
		if !errors.Is(err, ErrNotGated) && !errors.Is(err, ErrRegion) {
			p.errors++
		}
		return
	}
	p.lastSuccess = s.now().UTC()
	if len(p.times) < samples {
		p.times = append(p.times, d)
	} else {
		p.times[p.next%samples] = d
	}
	p.next++
}

// note counts a rate limit inside a call.
func (s *Stats) note(provider string, o outcome) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if o == outcomeRateLimited {
		s.stat(provider).rateLimited++
	}
}

// spend adds usd to provider's month, and tells OnCap once when it reaches its cap.
func (s *Stats) spend(provider string, usd float64) {
	if s == nil || usd <= 0 {
		return
	}
	s.mu.Lock()
	s.roll()
	s.spent[provider] += usd
	spent, month := s.spent[provider], s.month
	cp := map[string]float64{}
	for k, v := range s.spent {
		cp[k] = v
	}
	cap, hasCap := s.Caps[provider]
	tell := hasCap && cap > 0 && spent >= cap && !s.told[provider]
	if tell {
		s.told[provider] = true
	}
	s.mu.Unlock()
	if s.Save != nil {
		_ = s.Save(month, cp)
	}
	if tell && s.OnCap != nil {
		s.OnCap(provider, month, spent, cap)
	}
}

// capped says provider has reached its cap this month.
func (s *Stats) capped(provider string) bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cap, ok := s.Caps[provider]
	if !ok || cap <= 0 {
		return false
	}
	s.roll()
	return s.spent[provider] >= cap
}

// ProviderHealth is one provider on the health report (SB-9304).
type ProviderHealth struct {
	Provider    string    `json:"provider"`
	Calls       int       `json:"calls"`
	Errors      int       `json:"errors"`
	RateLimited int       `json:"rate_limited"`
	P50Ms       int64     `json:"p50_ms"`
	P95Ms       int64     `json:"p95_ms"`
	LastSuccess time.Time `json:"last_success,omitzero"`
	SpentUSD    float64   `json:"spent_usd"`
	CapUSD      float64   `json:"cap_usd,omitempty"`
	Capped      bool      `json:"capped,omitempty"`
}

// Health is every provider called or capped, by name.
func (s *Stats) Health() []ProviderHealth {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.roll()
	names := map[string]bool{}
	for n := range s.p {
		names[n] = true
	}
	for n := range s.Caps {
		names[n] = true
	}
	for n := range s.spent {
		names[n] = true
	}
	var out []ProviderHealth
	for n := range names {
		h := ProviderHealth{Provider: n, SpentUSD: round(s.spent[n]), CapUSD: s.Caps[n]}
		h.Capped = h.CapUSD > 0 && s.spent[n] >= h.CapUSD
		if p := s.p[n]; p != nil {
			h.Calls, h.Errors, h.RateLimited, h.LastSuccess = p.calls, p.errors, p.rateLimited, p.lastSuccess
			h.P50Ms, h.P95Ms = pct(p.times, 50), pct(p.times, 95)
		}
		out = append(out, h)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Provider < out[j].Provider })
	return out
}

// Spend is the month and what each provider cost in it.
func (s *Stats) Spend() (string, map[string]float64) {
	if s == nil {
		return "", nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.roll()
	out := map[string]float64{}
	for k, v := range s.spent {
		out[k] = round(v)
	}
	return s.month, out
}

func pct(ts []time.Duration, p int) int64 {
	if len(ts) == 0 {
		return 0
	}
	c := append([]time.Duration(nil), ts...)
	sort.Slice(c, func(i, j int) bool { return c[i] < c[j] })
	i := (len(c)*p + 99) / 100
	if i < 1 {
		i = 1
	}
	return c[i-1].Milliseconds()
}

func round(v float64) float64 { return float64(int64(v*10000+0.5)) / 10000 }
