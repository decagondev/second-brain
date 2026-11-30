package laws

import (
	"fmt"
	"math/rand"

	"example.com/second-brain/internal/core/ask"
)

// LAW-43 Every act shows what it relied on (SB-7903, SB-7904; sb-laws(7)). Random acts, each
// with a random level, grant, checker verdict and list of what it relied on (none, fit, or
// with a stale source: past its review date, superseded, retired or changed), through the
// real check: an act runs within a grant only when it relied on at least one procedure,
// rule, precedent or decision and none of them is stale; every other act waits for a tap,
// and says why.

// ReliedActs is the system under test.
type ReliedActs struct {
	OK         func(rs []ask.Relied) (bool, string)
	UnderGrant func(level int, granted, checked bool, rs []ask.Relied) bool
}

// RealReliedActs is the real one.
var RealReliedActs = ReliedActs{OK: ask.ReliedOK, UnderGrant: ask.UnderGrant}

var law43Kinds = []string{"procedure", "rule", "precedent", "decision"}

var law43Stale = []string{"past its review date 2026-01-01", "superseded by a newer one", "retired", "changed since it was cited"}

func law43(r *rand.Rand, d ReliedActs) error {
	n := r.Intn(4) // 0 relies on nothing
	var rs []ask.Relied
	stale := false
	for i := 0; i < n; i++ {
		x := ask.Relied{Cite: fmt.Sprintf("docs:Doc%d.md@%d", i, 1+r.Intn(9)), Kind: law43Kinds[r.Intn(len(law43Kinds))]}
		if r.Intn(4) == 0 {
			x.Stale, stale = law43Stale[r.Intn(len(law43Stale))], true
		}
		rs = append(rs, x)
	}
	level, granted, checked := r.Intn(3), r.Intn(2) == 0, r.Intn(4) != 0
	fit := n > 0 && !stale
	ok, why := d.OK(rs)
	switch {
	case ok != fit:
		return fmt.Errorf("relied on %d sources (stale %v): ok %v", n, stale, ok)
	case !ok && why == "":
		return fmt.Errorf("an act that can't run within a grant gives no reason")
	}
	under := d.UnderGrant(level, granted, checked, rs)
	want := granted && level >= 2 && checked && fit
	if under != want {
		return fmt.Errorf("level %d, granted %v, checked %v, %d sources (stale %v): within its grant %v", level, granted, checked, n, stale, under)
	}
	return nil
}
