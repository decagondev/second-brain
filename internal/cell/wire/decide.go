package wire

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/manifest"
	"example.com/second-brain/internal/core/notify"
)

// Decide and change (SB-7002 to SB-7007): the business tick's part for decisions. New
// proposals are opened and their consulted asked; proposals past their day pass by consent
// or go to their decider; decisions due come back to their deciders; decisions and policies
// that inform people tell them; and a space with health_check opens a check each quarter,
// with its counts kept under state/health, one file a space, counts and user ids only.

// healthFiles keeps health check rounds as JSON files under state/health.
type healthFiles struct{ dir string }

func (h healthFiles) path(space string) (string, bool) {
	if !spaceKeyFile.MatchString(space) {
		return "", false
	}
	return filepath.Join(h.dir, space+".json"), true
}

func (h healthFiles) HealthRounds(_ context.Context, _, space string) ([]ask.HealthRound, error) {
	p, ok := h.path(space)
	if !ok {
		return nil, nil
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []ask.HealthRound
	return out, json.Unmarshal(b, &out)
}

func (h healthFiles) PutHealthRounds(_ context.Context, _, space string, rs []ask.HealthRound) error {
	p, ok := h.path(space)
	if !ok {
		return errors.New("wire: not a space")
	}
	return writeJSONFile(p, rs)
}

func (c *Cell) healthFiles() healthFiles { return healthFiles{filepath.Join(c.Config.State, "health")} }

// decide is one space's part of the tick for deciding and changing.
func (c *Cell) decide(ctx context.Context, m manifest.Tenant, name string, now time.Time, st *businessState) ([]notify.AgentAlert, error) {
	x := c.Parts().Stewards
	key := ask.SpaceKey(name)
	proposals, err := c.recordDocs(ctx, key, ask.RecordProposal)
	if err != nil {
		return nil, err
	}
	for _, ch := range proposals {
		if _, err := x.OpenProposal(ctx, name, ch); err != nil {
			return nil, err
		}
	}
	if _, err := x.DueProposals(ctx, name, now); err != nil {
		return nil, err
	}
	if _, err := x.RevisitDecisions(ctx, name, now); err != nil {
		return nil, err
	}
	if _, err := x.InformDecisions(ctx, name, now); err != nil {
		return nil, err
	}
	var out []notify.AgentAlert
	if m.Spaces[name].HealthCheck != "" { // SB-7007
		zone := workZone(m)
		quarter, first := ask.PeriodStart(now, "quarterly", zone)
		if first && now.In(zone).Hour() >= 8 && st.Health[name] != quarter {
			emails, err := c.noteReaders(m)(ctx, key)
			if err != nil {
				return nil, err
			}
			var ids []string
			for _, e := range emails {
				if us, err := c.activeByEmail(ctx, e); err == nil && len(us) == 1 {
					ids = append(ids, us[0])
				}
			}
			if len(ids) > 0 {
				out = append(out, notify.AgentAlert{Kind: notify.KindBusiness, Key: "health-" + name + "-" + quarter, To: ids, Space: name,
					Text: "This quarter's team health check for " + name + " is open: eight statements to rate. Only the team's totals are kept."})
			}
			st.Health[name] = quarter
		}
		if _, err := x.ProposeHealthIssues(ctx, name); err != nil {
			return nil, err
		}
	}
	return out, nil
}
