package ask

import (
	"context"
	"fmt"
	"sort"
	"time"
)

// Workload (sb-agents(7), Job agents; SB-7507): each head and job agent of a space works at
// most max_working items at once, and the rest queue. An item is in hand while it is open
// and has made nothing yet; once its result waits to be accepted, the agent's part is done.
// When an agent's oldest queued item is past its due date or a working day old, its person
// and its owner are told once, with what they can do; nothing is reassigned by itself.

// DefaultMaxWorking is max_working when a space leaves it out.
const DefaultMaxWorking = 5

// inHand says whether an item takes one of its agent's places: open, routed nowhere, and
// with nothing made yet.
func inHand(w WorkItem) bool {
	return (w.State == WorkWorking || w.State == WorkWaiting) && w.Result == nil && w.Routed == "" && w.Outcome == ""
}

// maxWorking is space name's max_working.
func (x Stewards) maxWorking(name string) int {
	if x.MaxWorking != nil {
		if n := x.MaxWorking(name); n > 0 {
			return n
		}
	}
	return DefaultMaxWorking
}

// atCapacity leaves queued item w queued when its agent already has max_working items in
// hand in its space; true when it waits.
func (x Stewards) atCapacity(ctx context.Context, w *WorkItem) (bool, error) {
	if w.State != WorkQueued || x.Work == nil {
		return false, nil
	}
	items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, w.Space)
	if err != nil {
		return false, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	n := 0
	for _, o := range items {
		if o.ID != w.ID && o.Head == w.Head && inHand(o) {
			n++
		}
	}
	return n >= x.maxWorking(w.Space), nil
}

// AgentLoad is one agent's queue in one space (SB-7507).
type AgentLoad struct {
	Space      string  `json:"space"`
	Agent      string  `json:"agent"`
	Max        int     `json:"max_working"`
	Queued     int     `json:"queued"`
	InHand     int     `json:"in_hand"`
	Waiting    int     `json:"waiting_on_people"`
	OldestDays int     `json:"oldest_queued_days"`
	AvgWait    float64 `json:"avg_queued_days"`
}

// Workload is each agent's queue now, from the cell's items, by space and agent.
func (x Stewards) Workload(items []WorkItem, now time.Time, zone *time.Location) []AgentLoad {
	rows := map[string]*AgentLoad{}
	sum := map[string]int{}
	for _, w := range items {
		if !w.Open() || w.Head == "" {
			continue
		}
		k := w.Space + "/" + w.Head
		if rows[k] == nil {
			rows[k] = &AgentLoad{Space: w.Space, Agent: w.Head, Max: x.maxWorking(w.Space)}
		}
		r := rows[k]
		switch {
		case w.State == WorkQueued:
			r.Queued++
			age := WorkingDays(w.At, now, zone)
			sum[k] += age
			if age > r.OldestDays {
				r.OldestDays = age
			}
		case inHand(w):
			r.InHand++
		default:
			r.Waiting++
		}
	}
	out := []AgentLoad{}
	for k, r := range rows {
		if r.Queued > 0 {
			r.AvgWait = float64(sum[k]) / float64(r.Queued)
		}
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Space+out[i].Agent < out[j].Space+out[j].Agent })
	return out
}

// QueueOptions is what an overdue queue's notice offers.
const QueueOptions = "raise max_working within the agent's cap, hire the same job onto a second role, or hand the queue to a person"

// overdueQueue says whether queued item w is past its due date or a working day old.
func (x Stewards) overdueQueue(w WorkItem, now time.Time) bool {
	if w.State != WorkQueued {
		return false
	}
	if w.Due != "" && now.Format("2006-01-02") > w.Due {
		return true
	}
	return WorkingDays(w.At, now, x.Zone) >= 1
}
