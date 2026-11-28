package ask

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode"

	"example.com/second-brain/internal/core/ingest"
	"example.com/second-brain/internal/core/ports"
)

// See it working (sb-ask(3), Streaming; SB-6401, SB-6402, SB-6404, SB-6406): an ask reports its
// steps as it goes, to a caller that asked to see them (WithProgress), and every ask times
// them for its trace. A step carries only its name, a count, and authorised sources: the
// passages every check allowed, their titles, owners and first lines, and a document the
// question names. The answer's text is never in a step: the caller gets it once, whole,
// after the citation check (LAW-34).

// The steps an ask reports, in order. An ask skips the ones it doesn't take.
const (
	StepRewriting     = "rewriting"      // a follow-up is rewritten (SB-6301)
	StepSearching     = "searching"      // the index is searched; Count is the sources searched
	StepChecking      = "checking"       // the live permission check
	StepReranking     = "reranking"      // the reranker orders what was allowed (SB-6302)
	StepSources       = "sources"        // the passages allowed, best first (SB-6402)
	StepDocument      = "document"       // a document the question names (SB-6404)
	StepWriting       = "writing"        // the model writes
	StepCheckingCites = "checking_cites" // the citation check
)

// The parts of an answer's time, in its trace (SB-6406), in milliseconds.
const (
	TimeRewrite   = "rewrite"
	TimeSearch    = "search"
	TimeCheck     = "check"
	TimeRerank    = "rerank"
	TimeModel     = "model"
	TimeCiteCheck = "cite_check"
	TimeCompose   = "compose"
)

// TimeParts are the parts of an answer's time, in order.
var TimeParts = []string{TimeRewrite, TimeSearch, TimeCheck, TimeRerank, TimeModel, TimeCiteCheck, TimeCompose}

var timeOf = map[string]string{StepRewriting: TimeRewrite, StepSearching: TimeSearch, StepChecking: TimeCheck,
	StepReranking: TimeRerank, StepWriting: TimeModel, StepCheckingCites: TimeCiteCheck}

// Step is one step of an ask as a caller sees it.
type Step struct {
	Step     string       `json:"step"`
	Count    int          `json:"count,omitempty"`
	Sources  []SourceCard `json:"sources,omitempty"`
	Document *SourceCard  `json:"document,omitempty"`
}

// SourceCard is one allowed passage or document, shown while an answer is written.
type SourceCard struct {
	Cite      string `json:"cite"`
	Title     string `json:"title,omitempty"`
	Owner     string `json:"owner,omitempty"`
	Lines     string `json:"lines,omitempty"` // the passage's first lines, as search shows them
	Reviewed  string `json:"reviewed,omitempty"`
	Space     string `json:"space,omitempty"`
	AskAbout  string `json:"ask_about,omitempty"` // KIND:ID, for Ask about it (SB-3004)
	ReadByAny bool   `json:"read_by_model,omitempty"`
}

type progressKey struct{}

// WithProgress has every ask under ctx report its steps to f, in order, from one goroutine.
func WithProgress(ctx context.Context, f func(Step)) context.Context {
	return context.WithValue(ctx, progressKey{}, f)
}

// ReportStep passes s to the progress function under ctx, if any: for an agent that isn't
// this package's (a fake, a proxy) to report a step the same way.
func ReportStep(ctx context.Context, s Step) {
	if st, ok := ctx.Value(stepsKey{}).(*stepper); ok && st != nil {
		step(ctx, s)
		return
	}
	if f, ok := ctx.Value(progressKey{}).(func(Step)); ok && f != nil {
		f(s)
	}
}

type stepsKey struct{}

// stepper times an ask's steps and passes them on.
type stepper struct {
	mu    sync.Mutex
	f     func(Step)
	now   func() time.Time
	part  string
	at    time.Time
	ms    map[string]int
	start time.Time
}

// withSteps starts timing an ask; the compose part runs from the last step to done.
func withSteps(ctx context.Context, now func() time.Time) (context.Context, *stepper) {
	if now == nil {
		now = time.Now
	}
	f, _ := ctx.Value(progressKey{}).(func(Step))
	t0 := now()
	st := &stepper{f: f, now: now, ms: map[string]int{}, at: t0, start: t0}
	return context.WithValue(WithProgress(ctx, nil), stepsKey{}, st), st
}

// step reports s and starts its part of the time, if it has one.
func step(ctx context.Context, s Step) {
	st, ok := ctx.Value(stepsKey{}).(*stepper)
	if !ok || st == nil {
		return
	}
	st.mu.Lock()
	if part, ok := timeOf[s.Step]; ok {
		st.close()
		st.part, st.at = part, st.now()
	}
	f := st.f
	st.mu.Unlock()
	if f != nil {
		f(s)
	}
}

func (st *stepper) close() {
	if st.part != "" {
		st.ms[st.part] += int(st.now().Sub(st.at) / time.Millisecond)
	}
}

// done ends the last part and returns the times; compose is the rest of the answer's time,
// everything no other part counted.
func (st *stepper) done() map[string]int {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.close()
	st.part, st.at = "", st.now()
	out := map[string]int{}
	sum := 0
	for k, v := range st.ms {
		out[k] = v
		sum += v
	}
	out[TimeCompose] = max(0, int(st.now().Sub(st.start)/time.Millisecond)-sum)
	return out
}

// sourcesStep is the sources step: the allowed passages, best first, at most MaxSourceCards.
func (a Agent) sourcesStep(ctx context.Context, chunks []ports.Chunk) Step {
	st := Step{Step: StepSources, Count: len(chunks)}
	seen := map[string]bool{}
	own := a.owners()
	for _, c := range chunks {
		k := docKey(c.Cite)
		if seen[k] || len(st.Sources) >= MaxSourceCards {
			continue
		}
		seen[k] = true
		st.Sources = append(st.Sources, a.cardOf(ctx, own, c))
	}
	return st
}

// showSources reports the allowed passages and, unless an agent answers, a document the
// question names, which the response carries too (SB-6402, SB-6404).
func (a Agent) showSources(ctx context.Context, q string, withDocument bool, chunks []ports.Chunk, resp *Response) {
	if len(chunks) == 0 {
		return
	}
	step(ctx, a.sourcesStep(ctx, chunks))
	if !withDocument {
		return
	}
	if card := a.documentCard(ctx, q, chunks); card != nil {
		resp.Document = card
		step(ctx, Step{Step: StepDocument, Document: card})
	}
}

// keepStopped keeps a stopped answer's trace, even though its asker's context has ended,
// and returns ErrStopped (SB-6402).
func (a Agent) keepStopped(ctx context.Context, t Trace) error {
	if err := a.Store.PutTrace(context.WithoutCancel(ctx), t); err != nil {
		return fmt.Errorf("%w: traces: %v", ErrUnavailable, err)
	}
	return ErrStopped
}

// sourceCount is how many sources an ask searches: the kinds it named, else the cell's.
func (a Agent) sourceCount(kinds []string) int {
	if len(kinds) > 0 {
		return len(kinds)
	}
	return len(a.Auth.Connectors)
}

// MaxSourceCards is the most sources a sources step shows.
const MaxSourceCards = 6

func (a Agent) cardOf(ctx context.Context, own *owners, c ports.Chunk) SourceCard {
	card := SourceCard{Cite: c.Cite, Title: c.Title, Lines: snippet(ingest.Shown(c.Text, c.Flags)), AskAbout: docKey(c.Cite), ReadByAny: c.ReadBy != ""}
	if o := own.of(ctx, c); o != nil {
		card.Owner = o.Email
	}
	if len(c.Spaces) > 0 {
		card.Space = strings.TrimPrefix(c.Spaces[0], "spc_")
	}
	if !c.Seen.IsZero() {
		card.Reviewed = c.Seen.UTC().Format("2006-01-02")
	}
	return card
}

// Instant document answers (sb-ask(3), Streaming; SB-6404): a question that is mostly one
// allowed document's title ("travel policy", "Q3 board deck") shows that document first.

// documentCard is the allowed document whose title the question mostly is, nil for none:
// every word of the question (but a few common ones) is in the title, and the title has at
// most twice as many words as the question.
func (a Agent) documentCard(ctx context.Context, q string, chunks []ports.Chunk) *SourceCard {
	qw := titleWords(q)
	if len(qw) == 0 || len(qw) > 6 {
		return nil
	}
	own := a.owners()
	for _, c := range chunks {
		tw := titleWords(c.Title)
		if len(tw) == 0 || len(tw) > 2*len(qw)+1 {
			continue
		}
		in := map[string]bool{}
		for _, w := range tw {
			in[w] = true
		}
		all := true
		for _, w := range qw {
			all = all && (in[w] || in[strings.TrimSuffix(w, "s")])
		}
		if all {
			card := a.cardOf(ctx, own, c)
			card.Lines = ""
			return &card
		}
	}
	return nil
}

var commonWords = map[string]bool{"the": true, "a": true, "an": true, "our": true, "my": true, "where": true, "is": true, "are": true,
	"what": true, "whats": true, "find": true, "show": true, "me": true, "of": true, "for": true, "to": true, "doc": true, "document": true,
	"der": true, "die": true, "das": true, "le": true, "la": true, "les": true, "el": true, "il": true, "de": true, "het": true}

func titleWords(s string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if !commonWords[w] {
			out = append(out, w)
		}
	}
	return out
}
