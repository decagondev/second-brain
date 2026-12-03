package ask

import "strings"

// Spaces kept apart from the company's knowledge (LAW-50 proposed; sb-laws(7)): the built-in
// help space, made from the manual (SB-9406), and the sample space of a synthetic company
// (SB-9503). Their traces are left out of every report, usage count and value about the
// company, and their documents are cited only in answers asked in them.
const (
	HelpSpace   = "help"
	SampleSpace = "sample"
)

// Apart says whether space (a name, spc_NAME, or company) is kept apart.
func Apart(space string) bool {
	s := strings.TrimPrefix(space, "spc_")
	return s == HelpSpace || s == SampleSpace
}

// Counted says whether a trace counts as an ask about the company: not a search, an eval,
// a limited ask or a welcome, and not asked in a space kept apart.
func Counted(t Trace) bool {
	switch t.Response.Agent {
	case AgentSearch, AgentEval, AgentLimited, AgentWelcome:
		return false
	}
	return !Apart(t.Space)
}
