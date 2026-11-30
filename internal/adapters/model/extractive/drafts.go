package extractive

import (
	"encoding/json"
	"regexp"
	"strings"
)

// Drafts the small tier writes (SB-8102, SB-8103), from the words alone: a knowledge
// question about its passage's first sentence, citing it, and the front door's role, the
// listed one sharing the most words of four letters or more with the request, or none.

var (
	passageRe = regexp.MustCompile(`(?s)<<P1 title="([^"]*)">>\n(.*?)\n<</P1>>`)
	roleRe    = regexp.MustCompile(`(?m)^(R[0-9]+): (.*)$`)
	requestRe = regexp.MustCompile(`(?s)<<request>>\n(.*?)\n<</request>>`)
)

// knowledgeQuestion asks what the passage's first sentence answers.
func knowledgeQuestion(msg string) string {
	m := passageRe.FindStringSubmatch(msg)
	if m == nil {
		return `{"question": "", "cites": []}`
	}
	s := strings.TrimSuffix(firstSentence(body(m[2])), ".")
	if s == "" {
		s = m[1]
	}
	b, _ := json.Marshal(map[string]any{"question": "What do we do about this: " + s + "?", "cites": []string{"P1"}})
	return string(b)
}

// stems are a text's words of four letters or more, cut to their first five.
func stems(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return (r < 'a' || r > 'z') && (r < '0' || r > '9') }) {
		if len(w) < 4 {
			continue
		}
		if len(w) > 5 {
			w = w[:5]
		}
		out[w] = true
	}
	return out
}

// doorRole chooses the listed role sharing the most stems with the request; ties and none
// choose none.
func doorRole(msg string) string {
	rq := requestRe.FindStringSubmatch(msg)
	if rq == nil {
		return `{"role": "", "why": "no request"}`
	}
	want := stems(rq[1])
	best, score, tie := "", 0, false
	for _, r := range roleRe.FindAllStringSubmatch(msg, -1) {
		n := 0
		for w := range stems(r[2]) {
			if want[w] {
				n++
			}
		}
		switch {
		case n > score:
			best, score, tie = r[1], n, false
		case n == score && n > 0:
			tie = true
		}
	}
	if best == "" || tie {
		return `{"role": "", "why": "no one role covers it"}`
	}
	return `{"role": "` + best + `", "why": "its responsibility shares the request's words"}`
}
