package ask

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/prompts"
)

// Follow-ups that keep their subject (sb-ask(3), Follow-ups; SB-6301): a later question of
// a conversation ("and in Germany?") is rewritten into one standalone search query from the
// earlier questions the model reads (SB-2901) and the space's glossary, by the small tier
// while the evals job doesn't hold it (else the main one, LAW-06), with the bundled prompt
// rewrite. The query is searched beside the question, as a glossary meaning is, so the two
// fuse (SB-2706); the model still answers the person's own words. A first question is never
// rewritten, and a rewrite that fails, reads like an instruction (LAW-09) or says nothing
// new leaves the question searched as asked. The trace keeps the query for the asker's
// context view.

// MaxRewritten bounds the characters of a rewritten query.
const MaxRewritten = 1000

type earlierKey struct{}

type earlierVal struct {
	earlier []string
	into    *string
}

// withEarlier gives retrieve the conversation's earlier questions the model reads, and a
// place to leave the rewritten query.
func withEarlier(ctx context.Context, earlier []string, into *string) context.Context {
	return context.WithValue(ctx, earlierKey{}, earlierVal{earlier: earlier, into: into})
}

func earlierOf(ctx context.Context) ([]string, *string) {
	v, _ := ctx.Value(earlierKey{}).(earlierVal)
	return v.earlier, v.into
}

// rewrite is q as one standalone search query, or "" for none.
func (a Agent) rewrite(ctx context.Context, q string, earlier []string, terms []Term) string {
	if len(earlier) == 0 || utf8.RuneCountInString(q) > 2000 {
		return ""
	}
	m := a.Model
	if a.Small != nil && a.SmallHeld != nil && !a.SmallHeld() {
		m = a.Small
	}
	if m == nil {
		return ""
	}
	pr, err := prompts.Get("rewrite")
	if err != nil {
		return ""
	}
	step(ctx, Step{Step: StepRewriting})
	var b strings.Builder
	for _, t := range terms {
		b.WriteString("Glossary: " + t.Term + " means " + t.Means + "\n")
	}
	for _, e := range earlier {
		b.WriteString("<<earlier>>\n" + e + "\n<</earlier>>\n")
	}
	b.WriteString("<<question>>\n" + q + "\n<</question>>")
	resp, err := m.Complete(ctx, ports.ModelRequest{System: pr.Text, JSON: true, MaxTokens: 300,
		Messages: []ports.Message{{Role: "user", Content: b.String()}}})
	if err != nil {
		return ""
	}
	var out struct {
		Query string `json:"query"`
	}
	if json.Unmarshal([]byte(strings.TrimSpace(resp.Text)), &out) != nil {
		return ""
	}
	r := strings.Join(strings.Fields(out.Query), " ")
	if r == "" || strings.EqualFold(r, strings.Join(strings.Fields(q), " ")) || instructionLike(r) || utf8.RuneCountInString(r) > MaxRewritten {
		return ""
	}
	return r
}
