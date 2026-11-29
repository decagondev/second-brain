package laws

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"reflect"
	"strings"

	"example.com/second-brain/internal/core/ask"
)

// LAW-36 A team's own answers are only ever counted (SB-7007; sb-laws(7)): what a team
// answers about itself in a health check is kept as each statement's counts and who has
// answered, never who answered what, and shown only from five answers. Random rounds: a
// random number of members answer random ratings, some with a comment.

// HealthRecorder is the system under test: how one person's answers are kept, and how a
// round is shown.
type HealthRecorder struct {
	Record func(rounds []ask.HealthRound, quarter, user string, ratings []int, comment bool) ([]ask.HealthRound, error)
	Totals func(r ask.HealthRound) ask.HealthTotals
}

// RealHealthRecorder is the real health check's.
var RealHealthRecorder = HealthRecorder{Record: ask.RecordHealth, Totals: ask.TotalsOf}

func law36(r *rand.Rand, h HealthRecorder) error {
	n := r.Intn(10)
	users := make([]string, n)
	ratings := make([][]int, n)
	comments := make([]bool, n)
	for i := range users {
		users[i] = fmt.Sprintf("usr_%03d", r.Intn(1000)*10+i)
		ratings[i] = make([]int, len(ask.HealthStatements))
		for j := range ratings[i] {
			ratings[i][j] = r.Intn(3)
		}
		comments[i] = r.Intn(2) == 0
	}
	run := func(order []int, swap bool) ([]ask.HealthRound, error) {
		var rs []ask.HealthRound
		for _, i := range order {
			rt := ratings[i]
			if swap && n >= 2 && (i == 0 || i == 1) { // the first two people trade answers
				rt = ratings[1-i]
			}
			var err error
			if rs, err = h.Record(rs, "2026-Q4", users[i], rt, comments[i]); err != nil {
				return nil, err
			}
		}
		return rs, nil
	}
	order := r.Perm(n)
	rs, err := run(order, false)
	if err != nil {
		return err
	}
	if n == 0 {
		return nil
	}
	// The kept round is the same whoever gave which answers, in whatever order: nothing
	// in it ties an answer to a person.
	other, err := run(r.Perm(n), true)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(rs, other) {
		return fmt.Errorf("the kept round changes when two people trade answers or answer in another order: %+v vs %+v", rs, other)
	}
	b, _ := json.Marshal(rs)
	for _, w := range []string{`"green"`, `"amber"`, `"red"`, `"comment":"`} {
		if strings.Contains(string(b), w) {
			return fmt.Errorf("the kept round holds %q: %s", w, b)
		}
	}
	// Counts only from five answers, and they add up to the answers.
	t := h.Totals(rs[len(rs)-1])
	switch {
	case n < ask.MinHealthAnswers && (t.Counts != nil || t.Enough || t.Comments != 0):
		return fmt.Errorf("%d answers showed counts: %+v", n, t)
	case n >= ask.MinHealthAnswers && !t.Enough:
		return fmt.Errorf("%d answers showed no counts", n)
	}
	for i, c := range t.Counts {
		if c[0]+c[1]+c[2] != n {
			return fmt.Errorf("statement %d counts %v, not %d answers", i, c, n)
		}
	}
	// A second answer from the same person is refused.
	if _, err := h.Record(rs, "2026-Q4", users[0], ratings[0], false); err == nil {
		return fmt.Errorf("%s answered twice in a quarter", users[0])
	}
	return nil
}
