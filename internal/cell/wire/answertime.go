package wire

import (
	"context"
	"time"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/health"
)

// answerParts is where answer time went this week and the week before (SB-6406), from the
// traces' part times: counts only, never a question or a person.
func (c *Cell) answerParts(ctx context.Context, now time.Time, warn bool) (*health.AnswerParts, error) {
	times := func(from, to time.Time) ([]map[string]int, error) {
		ts, err := c.Traces.Between(ctx, c.Config.Tenant, from, to)
		if err != nil {
			return nil, err
		}
		var out []map[string]int
		for _, t := range ts {
			if len(t.Times) > 0 && !t.Stopped {
				out = append(out, t.Times)
			}
		}
		return out, nil
	}
	week, err := times(now.Add(-7*24*time.Hour), now)
	if err != nil {
		return nil, err
	}
	before, err := times(now.Add(-14*24*time.Hour), now.Add(-7*24*time.Hour))
	if err != nil {
		return nil, err
	}
	return health.AnswerPartsFrom(ask.TimeParts, week, before, warn), nil
}

// AnswerTime is the admin's view of it (GET /v1/admin/answer-time), warning as health does.
func (c *Cell) AnswerTime(ctx context.Context) (*health.AnswerParts, error) {
	r, err := c.Health(ctx, time.Now())
	if err != nil {
		return nil, err
	}
	if r.AnswerParts == nil {
		return &health.AnswerParts{Parts: []health.PartTime{}}, nil
	}
	return r.AnswerParts, nil
}
