package wire

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/budget"
	"example.com/second-brain/internal/core/health"
	"example.com/second-brain/internal/core/tenancy"
)

// Recall on the company's own documents (SB-6306) and comparisons (SB-6307). The evals job
// drafts each space's test questions at most once a week and measures recall on its kept
// ones every run; health shows recall per space and warns when it fell by a tenth since the
// week before. A comparison an operator runs is kept under state/retrieval/compare, and a
// steward's proposal that turns the setting on must carry a recent one.

// RecallPath is where the evals job keeps each space's recall, this week's and the week
// before's.
func RecallPath(state string) string { return filepath.Join(state, "evals", "recall.json") }

func comparePath(state, space, with string) string {
	return filepath.Join(state, "retrieval", "compare", space+"-"+with+".json")
}

// recallState is recall.json: by space, the last run, the week before's and when each week
// began; and when each space's questions were last drafted.
type recallState struct {
	Spaces  map[string]recallWeeks `json:"spaces"`
	Drafted map[string]time.Time   `json:"drafted"`
}

type recallWeeks struct {
	Now       ask.Recall `json:"now"`
	Before    ask.Recall `json:"before"`
	WeekStart time.Time  `json:"week_start"`
}

func readRecall(state string) (recallState, error) {
	st := recallState{Spaces: map[string]recallWeeks{}, Drafted: map[string]time.Time{}}
	b, err := os.ReadFile(RecallPath(state))
	if errors.Is(err, fs.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	if err := json.Unmarshal(b, &st); err != nil {
		return st, err
	}
	if st.Spaces == nil {
		st.Spaces = map[string]recallWeeks{}
	}
	if st.Drafted == nil {
		st.Drafted = map[string]time.Time{}
	}
	return st, nil
}

func writeJSONFile(p string, v any) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// runRecall drafts each space's test questions once a week and measures every space's
// kept ones, as their stewards (SB-6306).
func (c *Cell) runRecall(ctx context.Context, now time.Time) error {
	st, err := readRecall(c.Config.State)
	if err != nil {
		return err
	}
	m := c.Manifest()
	names := make([]string, 0, len(m.Spaces))
	for n := range m.Spaces {
		names = append(names, n)
	}
	sort.Strings(names)
	x := c.Parts().Stewards
	for _, n := range names {
		if now.Sub(st.Drafted[n]) >= 7*24*time.Hour {
			if _, err := x.DraftTestQuestions(ctx, n); err != nil {
				return err
			}
			st.Drafted[n] = now
		}
	}
	cases, err := c.Traces.EvalCases(ctx, c.Config.Tenant)
	if err != nil {
		return err
	}
	agent := c.Parts().Agent
	for _, n := range names {
		var runs []ask.RecallRun
		for _, rc := range ask.RecallCases(cases, ask.SpaceKey(n)) {
			if rc.Pending {
				continue
			}
			s, err := c.ScopeAs(ctx, rc.By, rc.Space)
			if err != nil {
				runs = append(runs, ask.RecallRun{Case: rc.ID}) // the steward has gone: not counted
				continue
			}
			r, err := agent.Rank(ctx, s, rc.Question, rc.Expect)
			if err != nil {
				return err
			}
			r.Case = rc.ID
			runs = append(runs, r)
		}
		if len(runs) == 0 {
			continue
		}
		w := st.Spaces[n]
		if w.WeekStart.IsZero() {
			w.WeekStart = now
		} else if now.Sub(w.WeekStart) >= 7*24*time.Hour {
			w.Before, w.WeekStart = w.Now, now
		}
		w.Now = ask.RecallOf(n, runs)
		st.Spaces[n] = w
	}
	return writeJSONFile(RecallPath(c.Config.State), st)
}

// recallHealth is health's recall lines, nil when no space has kept test questions.
func (c *Cell) recallHealth() []health.Recall {
	st, err := readRecall(c.Config.State)
	if err != nil {
		return []health.Recall{{Space: "*", Unknown: true}}
	}
	var out []health.Recall
	for n, w := range st.Spaces {
		out = append(out, health.Recall{Space: n, Cases: w.Now.Cases, At5: w.Now.At5, At10: w.Now.At10, At5Before: w.Before.At5,
			Warning: ask.RecallDropped(w.Before, w.Now)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Space < out[j].Space })
	return out
}

var compareName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// compare runs and keeps one comparison (SB-6307), audited as the operator's.
func (c *Cell) compare(ctx context.Context, s tenancy.Scope, space, with string) (ask.Comparison, error) {
	if !compareName.MatchString(space) {
		return ask.Comparison{}, fmt.Errorf("%w: no space %q", ask.ErrInvalid, space)
	}
	if _, ok := c.Manifest().Spaces[space]; !ok {
		return ask.Comparison{}, fmt.Errorf("%w: no space %q", ask.ErrInvalid, space)
	}
	cases, err := c.Traces.EvalCases(ctx, c.Config.Tenant)
	if err != nil {
		return ask.Comparison{}, err
	}
	asOf := func(ctx context.Context, user string) (tenancy.Scope, error) {
		return c.ScopeAs(ctx, user, ask.SpaceKey(space))
	}
	cost := func(ctx context.Context, run func(ctx context.Context) error) (float64, error) {
		tctx, t := budget.WithTally(ctx)
		err := run(tctx)
		return t.USD(), err
	}
	cmp, err := c.Parts().Agent.Compare(ctx, space, with, cases, asOf, cost)
	if err != nil {
		return ask.Comparison{}, err
	}
	cmp.ID, cmp.At, cmp.By = c.NewID("cmp_"), time.Now().UTC(), s.User()
	if _, err := c.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "config", Subject: cmp.ID, State: "compared",
		Reason: fmt.Sprintf("retrieval %s in %s: recall@5 %.2f to %.2f over %d", with, space, cmp.Before.At5, cmp.After.At5, cmp.After.Cases), Space: ask.SpaceKey(space)}); err != nil {
		return ask.Comparison{}, err
	}
	return cmp, writeJSONFile(comparePath(c.Config.State, space, with), cmp)
}

// compared is the latest kept comparison of a space and setting.
func (c *Cell) compared(space, with string) (ask.Comparison, bool) {
	if !compareName.MatchString(space) || !compareName.MatchString(with) || strings.Contains(space+with, "..") {
		return ask.Comparison{}, false
	}
	b, err := os.ReadFile(comparePath(c.Config.State, space, with))
	if err != nil {
		return ask.Comparison{}, false
	}
	var cmp ask.Comparison
	if json.Unmarshal(b, &cmp) != nil {
		return ask.Comparison{}, false
	}
	return cmp, true
}
