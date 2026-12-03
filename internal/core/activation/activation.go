// Package activation counts who got going in a rollout (sb-observability(7), Activation;
// SB-9506): per space of five or more members, how many signed in, asked, opened a cite,
// saved an answer, came back in their second week and finished the first-run guide. It
// counts people and returns counts only: no response holds a person's id, and spaces too
// small to count without naming someone are grouped as other.
package activation

import (
	"sort"
	"time"
)

// MinMembers is the fewest members a space is counted on its own with.
const MinMembers = 5

// Other is the row that holds every smaller space's members, counted once each.
const Other = "other"

// Window is how far back activation looks.
const Window = 30 * 24 * time.Hour

// Person is what one person did in the window. It never leaves this package's caller.
type Person struct {
	SignedIn, Asked, OpenedCite, Saved, CameBack, FinishedGuide bool
	// NewFoundNothing is how many of their asks found nothing while they were new (their
	// first 30 days of asking), for the stewards.
	NewFoundNothing int
}

// Row is one space's counts.
type Row struct {
	Space         string `json:"space"`
	Members       int    `json:"members"`
	SignedIn      int    `json:"signed_in"`
	Asked         int    `json:"asked"`
	OpenedCite    int    `json:"opened_cite"`
	Saved         int    `json:"saved"`
	CameBack      int    `json:"came_back"`
	FinishedGuide int    `json:"finished_guide"`
	// NewFoundNothing is asks by people new to asking that found nothing.
	NewFoundNothing int `json:"new_found_nothing"`
}

// CameBack says someone asked again at least seven days after their first ask: asks are
// their ask times in the window.
func CameBack(asks []time.Time) bool {
	if len(asks) < 2 {
		return false
	}
	first, last := asks[0], asks[0]
	for _, t := range asks[1:] {
		if t.Before(first) {
			first = t
		}
		if t.After(last) {
			last = t
		}
	}
	return last.Sub(first) >= 7*24*time.Hour
}

func (r *Row) add(p Person) {
	r.Members++
	for _, x := range []struct {
		ok bool
		n  *int
	}{{p.SignedIn || p.Asked, &r.SignedIn}, {p.Asked, &r.Asked}, {p.OpenedCite, &r.OpenedCite}, {p.Saved, &r.Saved},
		{p.CameBack, &r.CameBack}, {p.FinishedGuide, &r.FinishedGuide}} {
		if x.ok {
			*x.n++
		}
	}
	r.NewFoundNothing += p.NewFoundNothing
}

// Of is the rows for spaces (name → member ids) from what each person did (id → Person):
// spaces of MinMembers or more by name, sorted, then Other for the rest, if it reaches
// MinMembers people; a smaller Other is left out, since its counts could name someone.
func Of(spaces map[string][]string, people map[string]Person) []Row {
	var out []Row
	other := map[string]bool{}
	names := make([]string, 0, len(spaces))
	for n := range spaces {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		members := unique(spaces[n])
		if len(members) < MinMembers {
			for _, id := range members {
				other[id] = true
			}
			continue
		}
		r := Row{Space: n}
		for _, id := range members {
			r.add(people[id])
		}
		out = append(out, r)
	}
	if len(other) >= MinMembers {
		r := Row{Space: Other}
		for id := range other {
			r.add(people[id])
		}
		out = append(out, r)
	}
	return out
}

// Space is one space's row, for its stewards; ok is false for a space too small to count.
func Space(name string, members []string, people map[string]Person) (Row, bool) {
	rows := Of(map[string][]string{name: members}, people)
	if len(rows) != 1 || rows[0].Space != name {
		return Row{}, false
	}
	return rows[0], true
}

func unique(ids []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
