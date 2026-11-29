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
