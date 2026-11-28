package ask

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"example.com/second-brain/internal/core/ports"
)

// Exact names and numbers (sb-ask(3), Finding the right passages; SB-6305): in a space whose
// manifest lists retrieval: [exact], the identifiers in a question (ticket keys such as
// ENG-1234, error codes, invoice and part numbers of four digits or more, file names) and
// anything in double quotes are matched exactly against chunk text and titles in a lane of
// their own, and a chunk the lane found is ranked above the fused ones (retrieve.Fuse). A
// quoted phrase keeps only chunks that contain it; when none the asker can open does, the
// answer says so in not_found and the model isn't called. Every chunk still takes every
// check: the lane only finds, it never lets anything in (LAW-01).

// MaxExact bounds the identifiers and phrases one question matches exactly.
const MaxExact = 5

var (
	quotedRE = regexp.MustCompile(`"([^"]{2,200})"|“([^”]{2,200})”`)
	identRE  = regexp.MustCompile(`\b(?:[A-Z][A-Z0-9]{1,9}-\d{1,7}|0x[0-9A-Fa-f]{4,}|[A-Za-z]{1,5}\d{3,}[A-Za-z0-9]*|\d{4,}(?:[-/]\d+)*|[\w-]{1,80}\.(?:pdf|docx?|xlsx?|pptx?|csv|md|txt|odt|ods))\b`)
	yearRE   = regexp.MustCompile(`^(19|20)\d{2}$`)
)

// exactTerms are q's quoted phrases and its identifiers, at most MaxExact, phrases first.
func exactTerms(q string) (phrases, idents []string) {
	seen := map[string]bool{}
	for _, m := range quotedRE.FindAllStringSubmatch(q, -1) {
		p := strings.TrimSpace(m[1] + m[2])
		if p != "" && !seen[strings.ToLower(p)] && len(phrases) < MaxExact {
			seen[strings.ToLower(p)] = true
			phrases = append(phrases, p)
		}
	}
	rest := quotedRE.ReplaceAllString(q, " ")
	for _, id := range identRE.FindAllString(rest, -1) {
		if yearRE.MatchString(id) || seen[strings.ToLower(id)] || len(phrases)+len(idents) >= MaxExact {
			continue // a year alone is a period, not a name
		}
		seen[strings.ToLower(id)] = true
		idents = append(idents, id)
	}
	return phrases, idents
}

// containsFold says text holds phrase, ignoring case and runs of spaces.
func containsFold(text, phrase string) bool {
	t := strings.ToLower(strings.Join(strings.Fields(text), " "))
	p := strings.ToLower(strings.Join(strings.Fields(phrase), " "))
	return p != "" && utf8.ValidString(p) && strings.Contains(t, p)
}

// withPhrases keeps the chunks that contain every quoted phrase, and names the phrases no
// allowed chunk contains.
func withPhrases(chunks []ports.Chunk, phrases []string) ([]ports.Chunk, []string) {
	if len(phrases) == 0 {
		return chunks, nil
	}
	var missing []string
	for _, p := range phrases {
		found := false
		for _, c := range chunks {
			if containsFold(c.Title+"\n"+c.Text, p) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, p)
		}
	}
	if len(missing) > 0 {
		return nil, missing
	}
	out := chunks[:0:0]
	for _, c := range chunks {
		ok := true
		for _, p := range phrases {
			ok = ok && containsFold(c.Title+"\n"+c.Text, p)
		}
		if ok {
			out = append(out, c)
		}
	}
	return out, nil
}

// exactOn says the exact lane is used for an ask in the scope's space.
func (a Agent) exactOn(ctx context.Context, space string) bool {
	if f := settingsOf(ctx).Exact; f != nil { // SB-6307: a comparison forces it
		return *f
	}
	return a.ExactOn != nil && a.ExactOn(space)
}
