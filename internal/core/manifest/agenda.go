package manifest

import (
	"fmt"
	"strings"
)

// The weekly meeting's skill (sb-space(5), skills; sb-departments(7), The weekly team
// meeting; SB-6902): a space's skill named team-meeting renames and reorders its agenda's
// sections, never drops one. Its instruction lists sections, separated by new lines or
// semicolons, as "Section" or "Section = New name", in the order the agenda puts them;
// a section it leaves out keeps its name and follows those it lists, in the usual order.

// AgendaSkill is the name of the skill that shapes a space's agenda.
const AgendaSkill = "team-meeting"

// AgendaSections are the agenda's sections, in their usual order.
var AgendaSections = []string{"Still open from last week", "Metrics off target", "Goals at risk", "Headlines", "Issues", "Action items due"}

// MaxSectionName is the longest name a section may be given.
const MaxSectionName = 40

// AgendaSection is one section of an agenda: its own name and the name it shows.
type AgendaSection struct {
	Section, Name string
}

// AgendaOrder is the agenda's sections in the order and with the names instruction gives,
// every section once; an error says why an instruction is refused: a section it doesn't
// know, one listed twice, or one given no name (which would drop it).
func AgendaOrder(instruction string) ([]AgendaSection, error) {
	var out []AgendaSection
	seen := map[string]bool{}
	for _, it := range strings.FieldsFunc(instruction, func(r rune) bool { return r == '\n' || r == ';' }) {
		it = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(it), "-*"))
		if it == "" {
			continue
		}
		sec, name, renamed := strings.Cut(it, "=")
		sec, name = strings.TrimSpace(sec), strings.TrimSpace(name)
		known := ""
		for _, s := range AgendaSections {
			if strings.EqualFold(s, sec) {
				known = s
			}
		}
		switch {
		case known == "":
			return nil, fmt.Errorf("names %q, which isn't one of the agenda's sections (%s)", sec, strings.Join(AgendaSections, ", "))
		case seen[known]:
			return nil, fmt.Errorf("lists %q twice", known)
		case renamed && name == "":
			return nil, fmt.Errorf("gives %q no name; a skill renames and reorders the agenda's sections, never drops one", known)
		case len([]rune(name)) > MaxSectionName || strings.ContainsAny(name, "#[]`"):
			return nil, fmt.Errorf("names %q with more than %d characters or with # [ ] `", known, MaxSectionName)
		}
		if !renamed {
			name = known
		}
		seen[known] = true
		out = append(out, AgendaSection{Section: known, Name: name})
	}
	for _, s := range AgendaSections {
		if !seen[s] {
			out = append(out, AgendaSection{Section: s, Name: s})
		}
	}
	return out, nil
}

// agendaProblem is why a team-meeting skill's instruction is refused, "" when it isn't.
func agendaProblem(instruction string) string {
	if _, err := AgendaOrder(instruction); err != nil {
		return err.Error()
	}
	return ""
}
