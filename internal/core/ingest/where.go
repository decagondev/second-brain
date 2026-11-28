package ingest

import (
	"strings"
	"time"
	"unicode"
)

// Chunks that know where they sit (sb-ingest(7), Where a chunk sits; SB-6303): each chunk
// is embedded and keyword-indexed with a short header in front of its text, naming its
// document's title, location, section and the date the index first saw the version, so a
// passage that says only "it's 30 days" is found by "refund window" through its section.
// The header is never cited, shown or sent as the document's words: it lives in
// Chunk.Context, beside the text. With sb-cell(5) ingest.context: model, a one-line
// description of the document, written once per version by the small tier, joins it.

// MaxContext is the most characters of a chunk's header.
const MaxContext = 400

// ContextHeader is a chunk's header: its title, location, section and date, and the
// document's description when a model wrote one, each on its own line.
func ContextHeader(title, location, section string, seen time.Time, about string) string {
	var lines []string
	add := func(label, v string) {
		v = strings.Join(strings.Fields(v), " ")
		if v != "" {
			lines = append(lines, label+v)
		}
	}
	add("Document: ", title)
	add("In: ", location)
	if section != "" && section != title {
		add("Section: ", section)
	}
	if !seen.IsZero() {
		add("Date: ", seen.UTC().Format("2006-01-02"))
	}
	add("About: ", about)
	h := strings.Join(lines, "\n")
	if rs := []rune(h); len(rs) > MaxContext {
		h = string(rs[:MaxContext])
	}
	return h
}

// Keyword search in each language (sb-ingest(7), Languages; SB-6304): each chunk's
// language is told from its common words, and the index stems its keywords with that
// language's text search configuration, so "invoices" finds "invoice" and "Rechnungen"
// finds "Rechnung". A chunk whose language isn't clear stays "" (no stemming), and is still
// found by its exact words.

// Languages are the languages a chunk may be told to be in, by code.
var Languages = []string{"en", "de", "fr", "es", "it", "nl"}

var stopwords = map[string][]string{
	"en": {"the", "and", "of", "to", "is", "in", "that", "for", "with", "are", "this", "be", "on", "it", "as", "by", "or", "we", "you", "not"},
	"de": {"der", "die", "das", "und", "ist", "nicht", "mit", "von", "zu", "den", "auf", "für", "ein", "eine", "sich", "dem", "wir", "sie", "auch", "werden"},
	"fr": {"le", "la", "les", "et", "est", "des", "une", "un", "du", "pour", "dans", "que", "qui", "pas", "sur", "au", "avec", "nous", "vous", "sont"},
	"es": {"el", "los", "las", "y", "es", "del", "una", "un", "para", "por", "con", "que", "no", "se", "su", "al", "lo", "como", "más", "están"},
	"it": {"il", "di", "che", "è", "per", "una", "un", "della", "non", "sono", "con", "gli", "del", "si", "le", "nel", "anche", "alla", "questo", "dei"},
	"nl": {"de", "het", "een", "en", "van", "is", "dat", "niet", "voor", "met", "op", "zijn", "te", "ook", "wij", "aan", "bij", "wordt", "deze", "naar"},
}

var stopIndex = func() map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for l, ws := range stopwords {
		out[l] = map[string]bool{}
		for _, w := range ws {
			out[l][w] = true
		}
	}
	return out
}()

// LanguageOf is the language text is written in, from Languages, or "" when it isn't clear:
// at least three of one language's common words, and more than any other language's.
func LanguageOf(text string) string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) })
	count := map[string]int{}
	for _, w := range words {
		for _, l := range Languages {
			if stopIndex[l][w] {
				count[l]++
			}
		}
	}
	best, second := "", 0
	for _, l := range Languages {
		switch n := count[l]; {
		case best == "" || n > count[best]:
			if best != "" {
				second = count[best]
			}
			best = l
		case n > second:
			second = n
		}
	}
	if best == "" || count[best] < 3 || count[best] == second {
		return ""
	}
	return best
}
