package memory

import (
	"context"
	"sort"

	"example.com/second-brain/internal/core/ask"
)

var _ ask.WorkStore = (*Store)(nil)

func copyWork(w ask.WorkItem) ask.WorkItem {
	w.WaitsOn = append([]string(nil), w.WaitsOn...)
	w.Chain = append([]string(nil), w.Chain...)
	w.Shared = append([]string(nil), w.Shared...)
	if w.Question != nil {
		q := *w.Question
		w.Question = &q
	}
	if w.Result != nil {
		r := *w.Result
		r.Cites = append([]string(nil), r.Cites...)
		w.Result = &r
	}
	return w
}

// PutWork implements ask.WorkStore (SB-7204).
func (s *Store) PutWork(_ context.Context, w ask.WorkItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.work == nil {
		s.work = map[string]ask.WorkItem{}
	}
	s.work[w.Tenant+"/"+w.ID] = copyWork(w)
	return nil
}

// GetWork implements ask.WorkStore.
func (s *Store) GetWork(_ context.Context, tenant, id string) (ask.WorkItem, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w, ok := s.work[tenant+"/"+id]
	return copyWork(w), ok, nil
}

// WorkIn implements ask.WorkStore: oldest first.
func (s *Store) WorkIn(_ context.Context, tenant, space string) ([]ask.WorkItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []ask.WorkItem{}
	for _, w := range s.work {
		if w.Tenant == tenant && (space == "" || w.Space == space) {
			out = append(out, copyWork(w))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].At.Before(out[j].At) || out[i].At.Equal(out[j].At) && out[i].ID < out[j].ID
	})
	return out, nil
}

// PutStandIn implements ask.WorkStore (SB-7203).
func (s *Store) PutStandIn(_ context.Context, si ask.StandIn) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.standins == nil {
		s.standins = map[string]ask.StandIn{}
	}
	s.standins[si.Tenant+"/"+si.ID] = si
	return nil
}

// DeleteStandIn implements ask.WorkStore.
func (s *Store) DeleteStandIn(_ context.Context, tenant, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.standins, tenant+"/"+id)
	return nil
}

// StandIns implements ask.WorkStore.
func (s *Store) StandIns(_ context.Context, tenant string) ([]ask.StandIn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []ask.StandIn{}
	for _, si := range s.standins {
		if si.Tenant == tenant {
			out = append(out, si)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// PutPlan implements ask.WorkStore (SB-7301).
func (s *Store) PutPlan(_ context.Context, p ask.WorkPlan) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.plans == nil {
		s.plans = map[string]ask.WorkPlan{}
	}
	p.Items = append([]ask.WorkPlanItem(nil), p.Items...)
	if p.Standing != nil {
		st := *p.Standing
		p.Standing = &st
	}
	s.plans[p.Tenant+"/"+p.ID] = p
	return nil
}

// GetPlan implements ask.WorkStore.
func (s *Store) GetPlan(_ context.Context, tenant, id string) (ask.WorkPlan, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.plans[tenant+"/"+id]
	p.Items = append([]ask.WorkPlanItem(nil), p.Items...)
	return p, ok, nil
}

// PlansOf implements ask.WorkStore.
func (s *Store) PlansOf(_ context.Context, tenant, owner string) ([]ask.WorkPlan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []ask.WorkPlan{}
	for _, p := range s.plans {
		if p.Tenant == tenant && p.Owner == owner {
			p.Items = append([]ask.WorkPlanItem(nil), p.Items...)
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out, nil
}

// PutRehearsal implements ask.WorkStore (SB-7307).
func (s *Store) PutRehearsal(_ context.Context, r ask.Rehearsal) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rehearsals == nil {
		s.rehearsals = map[string]ask.Rehearsal{}
	}
	r.Items = append([]ask.RehearsalCase(nil), r.Items...)
	s.rehearsals[r.Tenant+"/"+r.ID] = r
	return nil
}

// Rehearsals implements ask.WorkStore.
func (s *Store) Rehearsals(_ context.Context, tenant, space string) ([]ask.Rehearsal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []ask.Rehearsal{}
	for _, r := range s.rehearsals {
		if r.Tenant == tenant && (space == "" || r.Space == space) {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out, nil
}

// PutGrant implements ask.WorkStore (SB-7401).
func (s *Store) PutGrant(_ context.Context, g ask.Grant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.grants == nil {
		s.grants = map[string]ask.Grant{}
	}
	s.grants[g.Tenant+"/"+g.ID] = g
	return nil
}

// GetGrant implements ask.WorkStore.
func (s *Store) GetGrant(_ context.Context, tenant, id string) (ask.Grant, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.grants[tenant+"/"+id]
	return g, ok, nil
}

// Grants implements ask.WorkStore.
func (s *Store) Grants(_ context.Context, tenant string) ([]ask.Grant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []ask.Grant{}
	for _, g := range s.grants {
		if g.Tenant == tenant {
			out = append(out, g)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].At.Before(out[j].At) || out[i].At.Equal(out[j].At) && out[i].ID < out[j].ID
	})
	return out, nil
}

// PutAct implements ask.WorkStore (SB-7401).
func (s *Store) PutAct(_ context.Context, a ask.AgentAct) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.acts == nil {
		s.acts = map[string]ask.AgentAct{}
	}
	s.acts[a.Tenant+"/"+a.ID] = a
	return nil
}

// GetAct implements ask.WorkStore.
func (s *Store) GetAct(_ context.Context, tenant, id string) (ask.AgentAct, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.acts[tenant+"/"+id]
	return a, ok, nil
}

// ActsIn implements ask.WorkStore; "" is every space's.
func (s *Store) ActsIn(_ context.Context, tenant, space string) ([]ask.AgentAct, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []ask.AgentAct{}
	for _, a := range s.acts {
		if a.Tenant == tenant && (space == "" || a.Space == space) {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].At.Before(out[j].At) || out[i].At.Equal(out[j].At) && out[i].ID < out[j].ID
	})
	return out, nil
}

// PutAutonomy implements ask.WorkStore (SB-7402).
func (s *Store) PutAutonomy(_ context.Context, a ask.Autonomy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.autonomy == nil {
		s.autonomy = map[string]ask.Autonomy{}
	}
	s.autonomy[a.Tenant+"/"+a.ID] = a
	return nil
}

// Autonomies implements ask.WorkStore.
func (s *Store) Autonomies(_ context.Context, tenant string) ([]ask.Autonomy, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []ask.Autonomy{}
	for _, a := range s.autonomy {
		if a.Tenant == tenant {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// PutCorrection implements ask.WorkStore (SB-7406).
func (s *Store) PutCorrection(_ context.Context, c ask.CorrectionTally) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.corrections == nil {
		s.corrections = map[string]ask.CorrectionTally{}
	}
	c.Evidence = append([]string(nil), c.Evidence...)
	s.corrections[c.Tenant+"/"+c.ID] = c
	return nil
}

// Corrections implements ask.WorkStore.
func (s *Store) Corrections(_ context.Context, tenant string) ([]ask.CorrectionTally, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []ask.CorrectionTally{}
	for _, c := range s.corrections {
		if c.Tenant == tenant {
			c.Evidence = append([]string(nil), c.Evidence...)
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// PutHire implements ask.WorkStore (SB-7504).
func (s *Store) PutHire(_ context.Context, h ask.Hire) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hires == nil {
		s.hires = map[string]ask.Hire{}
	}
	h.Checks = append([]ask.HireCheck(nil), h.Checks...)
	s.hires[h.Tenant+"/"+h.ID] = h
	return nil
}

// Hires implements ask.WorkStore: oldest first.
func (s *Store) Hires(_ context.Context, tenant string) ([]ask.Hire, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []ask.Hire{}
	for _, h := range s.hires {
		if h.Tenant == tenant {
			h.Checks = append([]ask.HireCheck(nil), h.Checks...)
			out = append(out, h)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].At.Before(out[j].At) || out[i].At.Equal(out[j].At) && out[i].ID < out[j].ID
	})
	return out, nil
}

// Plans implements ask.WorkStore: every plan, oldest first (SB-7701).
func (s *Store) Plans(_ context.Context, tenant string) ([]ask.WorkPlan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []ask.WorkPlan{}
	for _, p := range s.plans {
		if p.Tenant == tenant {
			p.Items = append([]ask.WorkPlanItem(nil), p.Items...)
			if p.Standing != nil {
				st := *p.Standing
				p.Standing = &st
			}
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].At.Before(out[j].At) || out[i].At.Equal(out[j].At) && out[i].ID < out[j].ID
	})
	return out, nil
}
