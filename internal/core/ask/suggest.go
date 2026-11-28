package ask

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"example.com/second-brain/internal/core/tenancy"
)

// Suggestions as you type (sb-ask(3), Suggestions; SB-6403): after MinSuggest characters, the
// titles of documents the person can open now whose title has a word starting with what they
// typed, from the keyword index with no embedding and no model call, checked live as a
// search is; the web UI adds the person's own recent and saved questions and the space's
// suggested ones. Nothing typed is kept, and no trace is written.

// MinSuggest is how many characters start suggestions, and MaxSuggestions how many come back.
const (
	MinSuggest     = 3
	MaxSuggestions = 8
)

// TypedSuggestion is one document title offered while typing.
type TypedSuggestion struct {
	Title string `json:"title"`
	Cite  string `json:"cite"`
	Doc   string `json:"document"` // KIND:ID, for Ask about it
}

type noVectorKey struct{}

// withNoVector searches the keyword ranking only.
func withNoVector(ctx context.Context) context.Context {
	return context.WithValue(ctx, noVectorKey{}, true)
}

func noVector(ctx context.Context) bool { v, _ := ctx.Value(noVectorKey{}).(bool); return v }

// Suggest is what the person typed, prefix, as document titles they can open now.
func (a Agent) Suggest(ctx context.Context, s tenancy.Scope, prefix string) ([]TypedSuggestion, error) {
	if err := s.Check(); err != nil || s.Tenant() != a.Tenant {
		return nil, fmt.Errorf("%w: no valid scope for this cell", ErrInvalid)
	}
	p := strings.TrimSpace(prefix)
	if utf8.RuneCountInString(p) < MinSuggest || utf8.RuneCountInString(p) > 200 {
		return []TypedSuggestion{}, nil
	}
	if a.Killed == nil || a.Killed(ctx) || spaceKilled(a.SpaceKilled, s) {
		return nil, ErrKilled
	}
	res, _, err := a.retrieve(withNoVector(ctx), s, p, nil, 40)
	if err != nil {
		return nil, err
	}
	words := strings.Fields(strings.ToLower(p))
	last := words[len(words)-1]
	out := []TypedSuggestion{}
	seen := map[string]bool{}
	for _, c := range res.Context {
		k := docKey(c.Cite)
		if seen[k] || c.Title == "" {
			continue
		}
		seen[k] = true
		if !titleHas(c.Title, last) {
			continue
		}
		out = append(out, TypedSuggestion{Title: c.Title, Cite: c.Cite, Doc: k})
		if len(out) >= MaxSuggestions {
			break
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return len(out[i].Title) < len(out[j].Title) })
	return out, nil
}

// titleHas says a word of title starts with prefix, ignoring case.
func titleHas(title, prefix string) bool {
	for _, w := range strings.FieldsFunc(strings.ToLower(title), func(r rune) bool { return r == ' ' || r == '-' || r == '_' || r == '/' || r == '.' }) {
		if strings.HasPrefix(w, prefix) {
			return true
		}
	}
	return false
}
