package laws

import (
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"strings"

	"example.com/second-brain/internal/core/ask"
)

// LAW-44 The staff's numbers count roles and agents, never a person (SB-8205, SB-8207;
// sb-laws(7)). Two checks. First, random events of what agents had nothing to go on, each
// from the work of a random person, through the real count: lines are one per role and
// duty, their totals add up to the events, and no line changes when the same events come
// from other people. Second, the staff's views (what was missing, readiness, the staffing
// lists) carry no field that names or keys a person.

// MissingCounter is the system under test.
type MissingCounter struct {
	Lines func(space string, evs []ask.MissingEvent) []ask.MissingLine
	// Views are the staff's views, walked for fields that name a person.
	Views []any
}

// RealMissingCounter is the real one.
var RealMissingCounter = MissingCounter{Lines: ask.MissingLines,
	Views: []any{ask.MissingList{}, ask.Readiness{}, ask.StaffingList{}, ask.CompanyStaffing{}}}

// law44PersonFields are JSON names that would name or key a person.
var law44PersonFields = map[string]bool{"user": true, "users": true, "email": true, "emails": true, "person": true, "people": true,
	"holder": true, "holders": true, "by": true, "asker": true, "who": true, "stands_in": true, "waits_on": true}

var law44Kinds = []string{ask.MissingHeld, ask.MissingStale, ask.MissingAsked}

func law44(r *rand.Rand, d MissingCounter) error {
	roles, duties := []string{"ap-clerk", "payments", "helpdesk"}, []string{"Pay invoices", "Fix laptops", ask.OtherWork}
	type ev struct {
		ask.MissingEvent
		person string
	}
	n := r.Intn(12)
	var evs []ev
	want := map[string]int{}
	for i := 0; i < n; i++ {
		e := ev{MissingEvent: ask.MissingEvent{Role: roles[r.Intn(len(roles))], Duty: duties[r.Intn(len(duties))], Kind: law44Kinds[r.Intn(len(law44Kinds))],
			Question: fmt.Sprintf("Question %d?", r.Intn(4))}, person: fmt.Sprintf("p%d@acme.example", r.Intn(5))}
		evs = append(evs, e)
		want[e.Role+"/"+e.Duty]++
	}
	plain := func(shuffle bool) []ask.MissingEvent {
		out := make([]ask.MissingEvent, len(evs))
		for i, e := range evs {
			out[i] = e.MissingEvent
		}
		if shuffle { // the same events, from other people, in another order
			r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
		}
		return out
	}
	lines := d.Lines("fin", plain(false))
	if len(lines) != len(want) {
		return fmt.Errorf("%d events on %d role and duty pairs gave %d lines", n, len(want), len(lines))
	}
	for _, l := range lines {
		if l.Total != want[l.Role+"/"+l.Duty] || l.Held+l.Stale+l.Asked != l.Total {
			return fmt.Errorf("%s/%s: %+v, want total %d", l.Role, l.Duty, l, want[l.Role+"/"+l.Duty])
		}
	}
	again := d.Lines("fin", plain(true))
	if key(lines) != key(again) {
		return fmt.Errorf("the same events from other people counted differently: %s vs %s", key(lines), key(again))
	}
	for _, v := range d.Views {
		if f := personField(reflect.TypeOf(v), map[reflect.Type]bool{}); f != "" {
			return fmt.Errorf("%T names a person in %q", v, f)
		}
	}
	return nil
}

// key is lines as a sorted string of their counts.
func key(ls []ask.MissingLine) string {
	var out []string
	for _, l := range ls {
		out = append(out, fmt.Sprintf("%s/%s:%d/%d/%d", l.Role, l.Duty, l.Held, l.Stale, l.Asked))
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}

// personField is the first JSON field of t, or of a type within it, that names a person.
func personField(t reflect.Type, seen map[reflect.Type]bool) string {
	for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice || t.Kind() == reflect.Map {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct || seen[t] {
		return ""
	}
	seen[t] = true
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" && f.Anonymous {
			if p := personField(f.Type, seen); p != "" {
				return p
			}
			continue
		}
		if law44PersonFields[strings.ToLower(name)] {
			return name
		}
		if p := personField(f.Type, seen); p != "" {
			return name + "." + p
		}
	}
	return ""
}
