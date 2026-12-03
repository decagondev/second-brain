package onboard

import (
	_ "embed"
	"fmt"
	"strings"
)

// WhatsNewFile is the release's own what's-new notes (SB-9407): under each `## ENTRY`
// heading, newest first, lines of `- AUDIENCE | FEATURE | TEXT | MANUAL`, where AUDIENCE is
// member, steward or admin, FEATURE is the rollout feature behind it or `-`, and MANUAL the
// manual section that teaches it. It ships in the binary, so it always matches the release.
//
//go:embed whatsnew.md
var WhatsNewFile string

// Audiences, least to most.
var Audiences = []string{"member", "steward", "admin"}

// NewsLine is one line of what's new.
type NewsLine struct {
	Entry    string `json:"entry"`
	Audience string `json:"audience"`
	Feature  string `json:"-"`
	Text     string `json:"text"`
	Manual   string `json:"manual"`
}

// ParseWhatsNew reads the notes; entries come back newest first.
func ParseWhatsNew(src string) ([]string, []NewsLine, error) {
	var entries []string
	var out []NewsLine
	for i, l := range strings.Split(src, "\n") {
		l = strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(l, "## "):
			entries = append(entries, strings.TrimSpace(l[3:]))
		case strings.HasPrefix(l, "- "):
			f := strings.Split(l[2:], "|")
			if len(f) != 4 || len(entries) == 0 {
				return nil, nil, fmt.Errorf("whatsnew.md:%d: want - AUDIENCE | FEATURE | TEXT | MANUAL under an entry", i+1)
			}
			n := NewsLine{Entry: entries[len(entries)-1], Audience: strings.TrimSpace(f[0]), Feature: strings.TrimSpace(f[1]), Text: strings.TrimSpace(f[2]), Manual: strings.TrimSpace(f[3])}
			if !contains(Audiences, n.Audience) || n.Text == "" || !strings.HasPrefix(n.Manual, "sb") {
				return nil, nil, fmt.Errorf("whatsnew.md:%d: bad line", i+1)
			}
			if n.Feature == "-" {
				n.Feature = ""
			}
			out = append(out, n)
		}
	}
	return entries, out, nil
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// News is what one person sees.
type News struct {
	Latest string     `json:"latest"`
	Lines  []NewsLine `json:"lines"`
}

// WhatsNewFor is what a person who has seen entry seen (or "" for none) sees now: the lines
// of every newer entry for their roles, leaving out a feature on is false for them. A person
// who has seen nothing sees the newest entry only.
func WhatsNewFor(entries []string, lines []NewsLine, seen string, roles map[string]bool, on func(feature string) bool) News {
	n := News{Lines: []NewsLine{}}
	if len(entries) == 0 {
		return n
	}
	n.Latest = entries[0]
	newer := map[string]bool{}
	for i, e := range entries {
		if e == seen || (seen == "" && i > 0) {
			break
		}
		newer[e] = true
	}
	for _, l := range lines {
		if !newer[l.Entry] || (l.Audience != "member" && !roles[l.Audience]) {
			continue
		}
		if l.Feature != "" && (on == nil || !on(l.Feature)) {
			continue
		}
		n.Lines = append(n.Lines, l)
	}
	return n
}
