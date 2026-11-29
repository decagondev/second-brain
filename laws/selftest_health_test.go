package laws

import (
	"fmt"
	"math/rand"
	"testing"

	"example.com/second-brain/internal/core/ask"
)

// SB-7007: a health check that keeps who answered what, or shows a few answers' counts, is
// caught.
func TestSelfAHealthCheckThatKeepsWhoAnsweredWhatIsCaught(t *testing.T) {
	failsSomewhere(t, "answers kept by person", func(r *rand.Rand) error {
		return law36(r, HealthRecorder{Totals: ask.TotalsOf, Record: func(rs []ask.HealthRound, q, user string, ratings []int, comment bool) ([]ask.HealthRound, error) {
			out, err := ask.RecordHealth(rs, q, user, ratings, comment)
			if err != nil {
				return nil, err
			}
			cur := &out[len(out)-1]
			for i, a := range cur.Answered {
				if a == user {
					cur.Answered[i] = fmt.Sprintf("%s=%v", user, ratings)
				}
			}
			return out, nil
		}})
	})
	failsSomewhere(t, "counts shown from fewer than five answers", func(r *rand.Rand) error {
		return law36(r, HealthRecorder{Record: ask.RecordHealth, Totals: func(h ask.HealthRound) ask.HealthTotals {
			return ask.HealthTotals{Quarter: h.Quarter, Answers: len(h.Answered), Counts: h.Counts, Enough: true}
		}})
	})
}
