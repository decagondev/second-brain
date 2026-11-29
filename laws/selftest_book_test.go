package laws

import (
	"math/rand"
	"testing"

	"example.com/second-brain/internal/core/ask"
)

// SB-7203: a stand-in check that takes any holder's consent, or runs with two holders, is
// caught.
func TestSelfAHeadThatReachesPastItsPersonIsCaught(t *testing.T) {
	failsSomewhere(t, "any holder's consent", func(r *rand.Rand) error {
		return law37(r, func(space string, m ask.RoleMeta, active []string, cs []ask.StandIn, userOf func(string) (string, bool)) (ask.StandIn, bool) {
			for _, c := range cs {
				if m.Agent != "" && len(active) > 0 && c.Role == m.Name {
					return ask.StandIn{Email: active[0], User: c.User}, true
				}
			}
			return ask.StandIn{}, false
		}, RealLentGate)
	})
	failsSomewhere(t, "two holders", func(r *rand.Rand) error {
		return law37(r, func(space string, m ask.RoleMeta, active []string, cs []ask.StandIn, userOf func(string) (string, bool)) (ask.StandIn, bool) {
			if len(active) > 1 {
				active = active[:1]
			}
			return ask.StandInFor(space, m, active, cs, userOf)
		}, RealLentGate)
	})
}

// SB-7201: a check that passes a malformed rule, or a team that drops its department's
// rules, is caught.
func TestSelfARuleThatLetsUnknownPassIsCaught(t *testing.T) {
	failsSomewhere(t, "malformed rules pass", func(r *rand.Rand) error {
		return law40(r, RuleGuard{Parse: ask.ParseRule, Up: ask.RulesUp, Blocks: func(rules []ask.Rule, o ask.Output) bool {
			var ok []ask.Rule
			for _, rl := range rules {
				if len(rl.Problems) == 0 {
					ok = append(ok, rl)
				}
			}
			return ask.Blocks(ok, o)
		}})
	})
	failsSomewhere(t, "a team drops its department's rules", func(r *rand.Rand) error {
		return law40(r, RuleGuard{Parse: ask.ParseRule, Blocks: ask.Blocks, Up: func(own map[string][]ask.Rule, chain []string) []ask.Rule {
			return ask.RulesUp(own, chain[:1])
		}})
	})
}
