package laws

import (
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"time"

	"example.com/second-brain/internal/core/ask"
)

// LAW-46 A drill never leaves its sandbox (SB-8601, SB-8604; sb-laws(7)). Random copies of
// a space's work and roles, with random events, through the real drill and the real
// replay: neither changes what it was given, both give the same answer twice, every piece
// of work is accounted for (done, stuck or held), and a drill with no events is its own
// "without". A drill's only write, its record, is checked in the cell test.

// Driller is the system under test.
type Driller struct {
	Simulate func(ask.DrillInput) ask.DrillResult
	Replay   func(ask.DrillInput, ask.ReplayChange) (ask.ReplayResult, error)
}

// RealDriller is the real one.
var RealDriller = Driller{Simulate: ask.SimulateDrill, Replay: ask.ReplayOn}

var law46Kinds = []string{ask.EventAway, ask.EventPaused, ask.EventRush, ask.EventStale, ask.EventDown, ask.EventEscalate}

func law46Input(r *rand.Rand) ask.DrillInput {
	from := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	in := ask.DrillInput{From: from, Days: 30}
	names := []string{"ap-clerk", "controller", "helpdesk"}
	for i, n := range names {
		dr := ask.DrillRole{Name: n, Holders: r.Intn(3), Delegate: r.Intn(2) == 0, Agent: r.Intn(2) == 0, PerDay: float64(1 + r.Intn(3)), AgentPerDay: float64(r.Intn(5))}
		if i > 0 {
			dr.ReportsTo = names[0]
		}
		in.Roles = append(in.Roles, dr)
	}
	froms := []string{ask.FromRequest, ask.FromTicket, ask.FromStep}
	for i := r.Intn(60); i > 0; i-- {
		c := ask.DrillCase{Role: names[r.Intn(3)], At: from.Add(time.Duration(r.Intn(30*24)) * time.Hour), From: froms[r.Intn(3)]}
		if r.Intn(2) == 0 {
			c.Promise = time.Duration(8+r.Intn(40)) * time.Hour
		}
		in.Cases = append(in.Cases, c)
	}
	for i := r.Intn(4); i > 0; i-- {
		in.Events = append(in.Events, ask.DrillEvent{Kind: law46Kinds[r.Intn(len(law46Kinds))], Role: names[r.Intn(3)], Source: froms[r.Intn(3)],
			Day: r.Intn(30), Days: r.Intn(10), Factor: 1 + r.Intn(3), Count: r.Intn(5)})
	}
	return in
}

func copyInput(in ask.DrillInput) ask.DrillInput {
	out := in
	out.Roles, out.Cases, out.Events = slices.Clone(in.Roles), slices.Clone(in.Cases), slices.Clone(in.Events)
	return out
}

func law46(r *rand.Rand, d Driller) error {
	in := law46Input(r)
	keep := copyInput(in)
	res := d.Simulate(in)
	if !reflect.DeepEqual(in, keep) {
		return fmt.Errorf("the drill changed what it was given")
	}
	if again := d.Simulate(copyInput(keep)); !reflect.DeepEqual(res, again) {
		return fmt.Errorf("the same drill twice gave different reports")
	}
	for _, rr := range res.Roles {
		if rr.Done+rr.Stuck+rr.Held != rr.Cases {
			return fmt.Errorf("%s: %d cases but %d done, %d stuck, %d held", rr.Role, rr.Cases, rr.Done, rr.Stuck, rr.Held)
		}
	}
	quiet := copyInput(keep)
	quiet.Events = nil
	for _, rr := range d.Simulate(quiet).Roles {
		if rr.Stuck != rr.WithoutStuck || rr.Missed != rr.WithoutMissed {
			return fmt.Errorf("%s: a drill with no events differs from its own without", rr.Role)
		}
	}
	ch := ask.ReplayChange{Kind: ask.ChangeHire, Role: keep.Roles[r.Intn(len(keep.Roles))].Name}
	before := copyInput(keep)
	if _, err := d.Replay(before, ch); err != nil {
		return err
	}
	if !reflect.DeepEqual(before, keep) {
		return fmt.Errorf("the replay changed what it was given")
	}
	return nil
}
