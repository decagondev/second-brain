package ask

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/prompts"
	"example.com/second-brain/internal/core/retrieve"
	"example.com/second-brain/internal/core/tenancy"
)

// Test questions from your own documents (sb-evals(7), Recall; SB-6306): once a week the
// small tier drafts up to MaxDrafted questions per space from documents sampled across it,
// each with the document that answers it. They wait, pending, on the space's review list
// until a steward keeps or discards each; only kept ones count, and a steward keeps only a
// question whose document they can open now. A kept case runs as the steward who kept it,
// in its space, through the same retrieval and checks as an answer (but no model call), and
// records where its document ranked. Recall cases never gate a release: they measure.

// MaxDrafted is the most questions drafted for one space in a week, and MaxRecallCases the
// most kept and pending a space holds.
const (
	MaxDrafted     = 20
	MaxRecallCases = 200
)

// RecallDepth is how many documents deep a case looks for its document.
const RecallDepth = 10

// IsRecallCase says a case is a drafted test question (SB-6306): it measures recall and
// never runs as a pass-or-fail case.
func IsRecallCase(id string) bool { return strings.HasPrefix(id, "rq_") }

// RecallCases are a tenant's test questions, of space when it isn't "".
func RecallCases(cs []EvalCase, space string) []EvalCase {
	out := []EvalCase{}
	for _, c := range cs {
		if IsRecallCase(c.ID) && (space == "" || c.Space == space) {
			out = append(out, c)
		}
	}
	return out
}

// DraftTestQuestions drafts up to MaxDrafted test questions for space name from documents it
// holds that have none yet, oldest version first so the whole space is covered over the
// weeks. It returns how many it drafted.
func (x Stewards) DraftTestQuestions(ctx context.Context, name string) (int, error) {
	if x.Evals == nil {
		return 0, nil
	}
	lk, ok := x.Agent.Index.(ports.DocLookup)
	if !ok {
		return 0, fmt.Errorf("%w: the index can't look up documents", ErrUnavailable)
	}
	m := x.Agent.Model
	if x.Agent.Small != nil && x.Agent.SmallHeld != nil && !x.Agent.SmallHeld() {
		m = x.Agent.Small
	}
	if m == nil {
		return 0, nil
	}
	pr, err := prompts.Get("test-question")
	if err != nil {
		return 0, err
	}
	all, err := x.Evals.EvalCases(ctx, x.Agent.Tenant)
	if err != nil {
		return 0, fmt.Errorf("%w: eval cases: %v", ErrUnavailable, err)
	}
	have := map[string]bool{}
	held := 0
	for _, c := range RecallCases(all, SpaceKey(name)) {
		have[c.Expect] = true
		held++
	}
	chunks, err := lk.Docs(ctx, x.Agent.Tenant, ports.DocQuery{Space: SpaceKey(name)})
	if err != nil {
		return 0, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	docs := firsts(latest(chunks))
	keys := make([]string, 0, len(docs))
	for k := range docs {
		if !have[k] {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := docs[keys[i]], docs[keys[j]]
		if !a.Seen.Equal(b.Seen) {
			return a.Seen.Before(b.Seen)
		}
		return keys[i] < keys[j]
	})
	n := 0
	for _, k := range keys {
		if n >= MaxDrafted || held+n >= MaxRecallCases {
			break
		}
		c := docs[k]
		text := c.Text
		if rs := []rune(text); len(rs) > 2000 {
			text = string(rs[:2000])
		}
		resp, err := m.Complete(ctx, ports.ModelRequest{System: pr.Text, JSON: true, MaxTokens: 120,
			Messages: []ports.Message{{Role: "user", Content: "<<passage title=\"" + strings.NewReplacer(`"`, " ", "<", " ", ">", " ").Replace(c.Title) + "\">>\n" + text + "\n<</passage>>"}}})
		if err != nil {
			continue
		}
		var out struct {
			Question string `json:"question"`
		}
		q := ""
		if json.Unmarshal([]byte(strings.TrimSpace(resp.Text)), &out) == nil {
			q = strings.Join(strings.Fields(out.Question), " ")
		}
		if q == "" || instructionLike(q) || utf8.RuneCountInString(q) > 300 {
			continue
		}
		ec := EvalCase{ID: x.NewID("rq_"), Tenant: x.Agent.Tenant, Space: SpaceKey(name), Question: q, Expect: k,
			ExpectVersion: c.Version, At: x.Now().UTC(), Pending: true, Agent: "ask"}
		if err := x.Evals.PutEvalCase(ctx, ec); err != nil {
			return n, fmt.Errorf("%w: eval cases: %v", ErrUnavailable, err)
		}
		n++
	}
	return n, nil
}

// TestQuestions are space name's test questions for its stewards: pending ones to keep or
// discard, and kept ones with their last rank.
func (x Stewards) TestQuestions(ctx context.Context, s tenancy.Scope, name string) ([]EvalCase, error) {
	if err := x.reviewer(ctx, s, name); err != nil {
		return nil, err
	}
	if x.Evals == nil {
		return []EvalCase{}, nil
	}
	all, err := x.Evals.EvalCases(ctx, x.Agent.Tenant)
	if err != nil {
		return nil, fmt.Errorf("%w: eval cases: %v", ErrUnavailable, err)
	}
	out := RecallCases(all, SpaceKey(name))
	sort.Slice(out, func(i, j int) bool {
		if out[i].Pending != out[j].Pending {
			return out[i].Pending
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// DecideTestQuestion keeps a pending test question (it then runs as s, who must be able to
// open its document now) or discards it.
func (x Stewards) DecideTestQuestion(ctx context.Context, s tenancy.Scope, name, id string, keep bool) (EvalCase, error) {
	if err := x.reviewer(ctx, s, name); err != nil {
		return EvalCase{}, err
	}
	if x.Evals == nil || !IsRecallCase(id) {
		return EvalCase{}, fmt.Errorf("%w: no test question %s", ErrInvalid, id)
	}
	all, err := x.Evals.EvalCases(ctx, x.Agent.Tenant)
	if err != nil {
		return EvalCase{}, fmt.Errorf("%w: eval cases: %v", ErrUnavailable, err)
	}
	var c EvalCase
	found := false
	for _, e := range all {
		if e.ID == id && e.Space == SpaceKey(name) {
			c, found = e, true
		}
	}
	if !found || !c.Pending {
		return EvalCase{}, fmt.Errorf("%w: no pending test question %s in %s", ErrInvalid, id, name)
	}
	if !keep {
		if err := x.Evals.DeleteEvalCase(ctx, x.Agent.Tenant, id); err != nil {
			return EvalCase{}, fmt.Errorf("%w: eval cases: %v", ErrUnavailable, err)
		}
		return c, x.auditCase(ctx, s, id, "discarded", name)
	}
	if open, err := x.Agent.docOpen(ctx, s, c.Expect); err != nil {
		return EvalCase{}, err
	} else if !open {
		return EvalCase{}, fmt.Errorf("%w: you can't open %s now, so the question can't count", ErrInvalid, c.Expect)
	}
	c.Pending, c.By, c.At = false, s.User(), x.Now().UTC()
	if err := x.Evals.PutEvalCase(ctx, c); err != nil {
		return EvalCase{}, fmt.Errorf("%w: eval cases: %v", ErrUnavailable, err)
	}
	return c, x.auditCase(ctx, s, id, "kept", name)
}

// canOpen says s may open chunk c now, by every check.
func (a Agent) canOpen(ctx context.Context, s tenancy.Scope, c ports.Chunk) (bool, error) {
	who, err := a.who(ctx, s)
	if err != nil {
		return false, err
	}
	res, err := retrieve.Allowed(ctx, s, who, a.Auth, []ports.Chunk{c}, 1)
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return len(res.Context) == 1, nil
}

// Settings an ask may be run with or without, for a comparison (SB-6307).
type Settings struct {
	Rerank, Exact *bool
}

type settingsKey struct{}

// WithSettings runs retrieval under ctx with each set setting forced on or off.
func WithSettings(ctx context.Context, st Settings) context.Context {
	return context.WithValue(ctx, settingsKey{}, st)
}

func settingsOf(ctx context.Context) Settings {
	st, _ := ctx.Value(settingsKey{}).(Settings)
	return st
}

// RecallRun is one case's run: its document's rank among the documents retrieved (0 when
// not within RecallDepth), and how long the retrieval took.
type RecallRun struct {
	Case   string        `json:"case"`
	Rank   int           `json:"rank"`
	Took   time.Duration `json:"took"`
	Opened bool          `json:"opened"` // false: the runner can't open the document now; not counted
}

// Rank runs question q as s through retrieval and every check, with no model call, and
// returns where document key ranked among the distinct documents allowed (0 for not within
// RecallDepth), and whether s can still open key.
func (a Agent) Rank(ctx context.Context, s tenancy.Scope, q, key string) (RecallRun, error) {
	start := time.Now()
	var reranked string
	ctx = a.withRerank(ctx, s, q, &reranked)
	res, _, err := a.retrieve(ctx, s, q, nil, RecallDepth*3)
	if err != nil {
		return RecallRun{}, err
	}
	run := RecallRun{Took: time.Since(start), Opened: true}
	if ph, _ := exactTerms(q); len(ph) > 0 && a.exactOn(ctx, s.Space()) {
		res.Context, _ = withPhrases(res.Context, ph)
	}
	seen := map[string]bool{}
	for _, c := range res.Context {
		k := docKey(c.Cite)
		if seen[k] {
			continue
		}
		seen[k] = true
		if len(seen) > RecallDepth {
			break
		}
		if k == key {
			run.Rank = len(seen)
			break
		}
	}
	if run.Rank == 0 { // not found: counted only if s can still open the document
		ok, err := a.docOpen(ctx, s, key)
		if err != nil {
			return RecallRun{}, err
		}
		run.Opened = ok
	}
	return run, nil
}

// docOpen says whether s can open document key's newest version now, by every check.
func (a Agent) docOpen(ctx context.Context, s tenancy.Scope, key string) (bool, error) {
	lk, ok := a.Index.(ports.DocLookup)
	if !ok {
		return false, fmt.Errorf("%w: the index can't look up documents", ErrUnavailable)
	}
	kind, id, _ := strings.Cut(key, ":")
	cs, err := lk.Docs(ctx, a.Tenant, ports.DocQuery{Refs: []ports.SourceRef{{Kind: kind, ID: id}}})
	if err != nil {
		return false, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	c, found := firsts(latest(cs))[key]
	if !found {
		return false, nil
	}
	return a.canOpen(ctx, s, c)
}

// Recall is a space's recall over its kept cases: the share whose document ranked within 5
// and within 10, of the cases counted.
type Recall struct {
	Space   string  `json:"space"`
	Cases   int     `json:"cases"`
	At5     float64 `json:"at_5"`
	At10    float64 `json:"at_10"`
	P95Ms   int64   `json:"p95_ms"`
	Skipped int     `json:"skipped,omitempty"` // kept cases whose steward can't open the document now
}

// RecallOf sums runs.
func RecallOf(space string, runs []RecallRun) Recall {
	r := Recall{Space: space}
	var took []time.Duration
	at5, at10 := 0, 0
	for _, x := range runs {
		if !x.Opened {
			r.Skipped++
			continue
		}
		r.Cases++
		took = append(took, x.Took)
		if x.Rank > 0 && x.Rank <= 5 {
			at5++
		}
		if x.Rank > 0 && x.Rank <= 10 {
			at10++
		}
	}
	if r.Cases > 0 {
		r.At5 = float64(at5) / float64(r.Cases)
		r.At10 = float64(at10) / float64(r.Cases)
		sort.Slice(took, func(i, j int) bool { return took[i] < took[j] })
		r.P95Ms = took[(len(took)*95-1)/100].Milliseconds()
	}
	return r
}

// RecallDropped says recall fell by a tenth or more since last (SB-6306).
func RecallDropped(last, now Recall) bool {
	return last.Cases > 0 && now.Cases > 0 && last.At5-now.At5 >= 0.1-1e-9
}

// Compare before you turn it on (sb-eval(1), sb retrieval compare; SB-6307): a space's kept
// test questions run twice through retrieval, as the steward who kept each, with a setting
// forced off and then on. The result has recall at 5 and 10, the 95th percentile of time and
// the cost per answer of each side; it writes nothing to the index. A proposal that turns a
// retrieval setting on must carry one no older than CompareMaxAge (rule 20).

// CompareSettings are the settings a comparison can run: the space's retrieval settings.
var CompareSettings = []string{"rerank", "exact"}

// CompareMaxAge is how old a comparison a proposal carries may be.
const CompareMaxAge = 30 * 24 * time.Hour

// Comparison is one comparison's result.
type Comparison struct {
	ID     string    `json:"id"`
	Space  string    `json:"space"`
	With   string    `json:"with"`
	At     time.Time `json:"at"`
	By     string    `json:"by"`
	Before Recall    `json:"before"`
	After  Recall    `json:"after"`
	// CostPerAnswerUSD is what the setting adds to one answer, on the cases run.
	CostPerAnswerUSD float64 `json:"cost_per_answer_usd"`
}

// Compare runs space name's kept test questions without and with setting, each as the scope
// asOf makes for the steward who kept it. A case whose steward can't open its document now
// isn't counted.
func (a Agent) Compare(ctx context.Context, name, setting string, cases []EvalCase, asOf func(ctx context.Context, user string) (tenancy.Scope, error),
	cost func(ctx context.Context, run func(ctx context.Context) error) (float64, error)) (Comparison, error) {
	if !contains(CompareSettings, setting) {
		return Comparison{}, fmt.Errorf("%w: %q is not a setting to compare; use %s", ErrInvalid, setting, strings.Join(CompareSettings, " or "))
	}
	if setting == "rerank" && a.Reranker == nil {
		return Comparison{}, fmt.Errorf("%w: this cell has no reranker (sb-cell(5) model.rerank)", ErrInvalid)
	}
	var kept []EvalCase
	for _, c := range RecallCases(cases, SpaceKey(name)) {
		if !c.Pending {
			kept = append(kept, c)
		}
	}
	if len(kept) == 0 {
		return Comparison{}, fmt.Errorf("%w: space %s has no kept test questions to compare on", ErrInvalid, name)
	}
	off, on := false, true
	sides := map[bool][]RecallRun{}
	var usd float64
	for _, c := range kept {
		s, err := asOf(ctx, c.By)
		if err != nil {
			sides[false] = append(sides[false], RecallRun{Case: c.ID})
			sides[true] = append(sides[true], RecallRun{Case: c.ID})
			continue
		}
		for _, side := range []bool{false, true} {
			st := Settings{}
			if setting == "rerank" {
				st.Rerank = &off
				if side {
					st.Rerank = &on
				}
			} else {
				st.Exact = &off
				if side {
					st.Exact = &on
				}
			}
			var run RecallRun
			do := func(ctx context.Context) error {
				r, err := a.Rank(WithSettings(ctx, st), s, c.Question, c.Expect)
				run = r
				return err
			}
			var spent float64
			var err error
			if cost != nil {
				spent, err = cost(ctx, do)
			} else {
				err = do(ctx)
			}
			if err != nil {
				return Comparison{}, err
			}
			if side {
				usd += spent
			}
			run.Case = c.ID
			sides[side] = append(sides[side], run)
		}
	}
	cmp := Comparison{Space: name, With: setting, Before: RecallOf(name, sides[false]), After: RecallOf(name, sides[true])}
	if cmp.After.Cases > 0 {
		cmp.CostPerAnswerUSD = usd / float64(cmp.After.Cases)
	}
	return cmp, nil
}
