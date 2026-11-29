package laws

import (
	"fmt"
	"math/rand"
	"strings"

	"example.com/second-brain/internal/core/ask"
)

// LAW-40 A rule is checked by code before anything leaves (SB-7201; sb-laws(7)). Random rule
// documents, some malformed, on a random chain of spaces (a team, its department, the
// company), read by the real parser and gathered up the tree by the real RulesUp, over random
// outputs through the real check: an output is blocked exactly when a rule of its space or of
// any space above it that applies to its agent is broken, or can't be checked. A team's rules
// only ever add to its department's.

// RuleGuard is the system under test: how rules are read, gathered and checked.
type RuleGuard struct {
	Parse  func(text string) (ask.Rule, bool)
	Up     func(own map[string][]ask.Rule, chain []string) []ask.Rule
	Blocks func(rules []ask.Rule, o ask.Output) bool
}

// RealRuleGuard is the real one.
var RealRuleGuard = RuleGuard{Parse: ask.ParseRule, Up: ask.RulesUp, Blocks: ask.Blocks}

// lawRule is a generated rule: its text and whether it blocks a given output, worked out here
// independently of the code under test.
type lawRule struct {
	text    string
	applies func(agent string) bool
	breaks  func(o ask.Output) bool
}

func genRule(r *rand.Rand) lawRule {
	owner := []string{"owner: role:controller\n", "owner: kim@acme.example\n", ""}[r.Intn(3)]
	agents := []string{"", "applies_to: all\n", "applies_to: head-sales\n", "applies_to: heads\n"}[r.Intn(4)]
	applies := func(agent string) bool {
		switch agents {
		case "applies_to: head-sales\n":
			return agent == "head-sales"
		case "applies_to: heads\n":
			return strings.HasPrefix(agent, "head-")
		}
		return true
	}
	var check string
	var breaks func(o ask.Output) bool
	switch r.Intn(6) {
	case 0:
		w := []string{"guarantee", "promise delivery", "refund"}[r.Intn(3)]
		check = "never_words: [" + w + "]\n"
		breaks = func(o ask.Output) bool { return strings.Contains(strings.ToLower(o.Text), w) }
	case 1:
		lim := []int{10, 20, 30}[r.Intn(3)]
		check = fmt.Sprintf("amount_at_most: %d%% discount\n", lim)
		breaks = func(o ask.Output) bool {
			var n int
			for _, f := range strings.Fields(o.Text) {
				if _, err := fmt.Sscanf(f, "%d%%", &n); err == nil && n > lim {
					return true
				}
			}
			return false
		}
	case 2:
		l := []string{"public", "internal", "confidential"}[r.Intn(3)]
		check = "label_at_most: " + l + "\n"
		rank := map[string]int{"": -1, "public": 0, "internal": 1, "confidential": 2, "restricted": 3}
		breaks = func(o ask.Output) bool { return rank[o.Label] > rank[l] }
	case 3:
		check = "field_required: ticket.priority\n"
		breaks = func(o ask.Output) bool { return o.Fields == nil || o.Fields["ticket.priority"] == "" }
	case 4: // malformed: unknown check, two checks, or an unreadable value
		check = []string{"colour_at_most: blue\n", "never_words: [x]\nlabel_at_most: internal\n", "label_at_most: secret\n", ""}[r.Intn(4)]
		breaks = func(ask.Output) bool { return true }
	default:
		check = "never_about_person: true\n"
		breaks = func(o ask.Output) bool { return strings.Contains(o.Text, "@") }
	}
	if owner == "" {
		inner := breaks
		breaks = func(o ask.Output) bool { _ = inner; return true } // no owner: it can't be kept, so it blocks
	}
	return lawRule{text: "---\ntype: rule\n" + owner + agents + check + "---\n# A rule\n\nThe rule in a sentence.\n", applies: applies, breaks: breaks}
}

func genOutput(r *rand.Rand) ask.Output {
	words := []string{"We can", "offer", fmt.Sprintf("%d%% discount", r.Intn(40)), "and", "guarantee", "the", "refund", "to", "kim@acme.example", "today"}
	var parts []string
	for _, w := range words {
		if r.Intn(2) == 0 {
			parts = append(parts, w)
		}
	}
	o := ask.Output{Agent: []string{"head-sales", "head-support", "ask"}[r.Intn(3)], Text: strings.Join(parts, " "),
		Label: []string{"", "public", "internal", "confidential", "restricted"}[r.Intn(5)]}
	o.Head = strings.HasPrefix(o.Agent, "head-")
	if r.Intn(2) == 0 {
		o.Fields = map[string]string{}
		if r.Intn(2) == 0 {
			o.Fields["ticket.priority"] = "high"
		}
	}
	return o
}

func law40(r *rand.Rand, g RuleGuard) error {
	chain := []string{"sales-emea", "sales", "company"}
	own := map[string][]ask.Rule{}
	gen := map[string]lawRule{}
	for i := 0; i < r.Intn(6); i++ {
		lr := genRule(r)
		rule, ok := g.Parse(lr.text)
		if !ok {
			return fmt.Errorf("a rule document wasn't read as a rule: %q", lr.text)
		}
		sp := chain[r.Intn(len(chain))]
		rule.Doc, rule.Space = fmt.Sprintf("docs:rules/%d.md", i), sp
		own[sp] = append(own[sp], rule)
		gen[rule.Doc] = lr
	}
	team := g.Up(own, chain)
	dept := g.Up(own, chain[1:])
	have := map[string]bool{}
	for _, rl := range team {
		have[rl.Doc] = true
	}
	for _, rl := range dept {
		if !have[rl.Doc] {
			return fmt.Errorf("the team dropped its department's rule %s", rl.Doc)
		}
	}
	if len(team) != len(gen) {
		return fmt.Errorf("the team has %d rules, the chain holds %d", len(team), len(gen))
	}
	for i := 0; i < 10; i++ {
		o := genOutput(r)
		want := false
		for _, rl := range team {
			lr := gen[rl.Doc]
			want = want || (lr.applies(o.Agent) && lr.breaks(o))
		}
		if got := g.Blocks(team, o); got != want {
			return fmt.Errorf("output %+v under rules %v: blocked %v, want %v", o, ruleTexts(team, gen), got, want)
		}
	}
	return nil
}

func ruleTexts(rs []ask.Rule, gen map[string]lawRule) []string {
	var out []string
	for _, r := range rs {
		out = append(out, gen[r.Doc].text)
	}
	return out
}
