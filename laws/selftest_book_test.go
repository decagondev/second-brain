package laws

import (
	"context"
	"math/rand"
	"testing"
	"time"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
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

// SB-7301, SB-7304, SB-7503: a planner that keeps a head that doesn't work, a handoff check that
// lets a chain grow, or a job agent that passes work on, is caught.
func TestSelfDelegationPastThreeLevelsIsCaught(t *testing.T) {
	failsSomewhere(t, "a plan to a head that doesn't work", func(r *rand.Rand) error {
		return law38(r, Delegator{MayHand: ask.MayHand, Plan: func(ctx context.Context, m ports.Model, s tenancy.Scope, in string, heads []ask.Head, now time.Time, z *time.Location) ([]ask.WorkPlanItem, error) {
			items, err := ask.PlanWorkItems(ctx, m, s, in, heads, now, z)
			return append(items, ask.WorkPlanItem{Space: "nowhere", Head: "head-nowhere", Bounds: ask.WorkPlanBounds{Spaces: []string{"nowhere"}, Actions: []string{}}}), err
		}}, RealLentGate)
	})
	failsSomewhere(t, "a chain that grows", func(r *rand.Rand) error {
		return law38(r, Delegator{Plan: ask.PlanWorkItems, MayHand: func(chain []string, to string) bool { return true }}, RealLentGate)
	})
	failsSomewhere(t, "a job agent that passes work on", func(r *rand.Rand) error { // SB-7503
		return law38(r, Delegator{Plan: ask.PlanWorkItems, MayHand: ask.MayHand, MayRoute: func(from, to string) bool {
			return ask.MayRoute(from, to) || ask.IsJob(from) && ask.IsJob(to)
		}}, RealLentGate)
	})
	failsSomewhere(t, "a job agent that hands to a head", func(r *rand.Rand) error {
		return law38(r, Delegator{Plan: ask.PlanWorkItems, MayHand: ask.MayHand, MayHandFrom: func(agent string, chain []string, to string) bool {
			return ask.MayHand(chain, to)
		}}, RealLentGate)
	})
}

// SB-7401, SB-7402: a grant check that lets money through, or ignores a withdrawal, and
// numbers that count an undo as fine, are caught.
func TestSelfActingWithoutAGrantIsCaught(t *testing.T) {
	failsSomewhere(t, "money through a grant", func(r *rand.Rand) error {
		return law39(r, GrantCheck{Numbers: ask.NumbersOf, Covers: func(g ask.Grant, action, space string, p ask.ActPayload, label string, used int, now time.Time) (bool, string) {
			if action == "payment" {
				return true, ""
			}
			return g.Covers(action, space, p, label, used, now)
		}})
	})
	failsSomewhere(t, "a withdrawn grant still covers", func(r *rand.Rand) error {
		return law39(r, GrantCheck{Numbers: ask.NumbersOf, Covers: func(g ask.Grant, action, space string, p ask.ActPayload, label string, used int, now time.Time) (bool, string) {
			g.Withdrawn = nil
			return g.Covers(action, space, p, label, used, now)
		}})
	})
	failsSomewhere(t, "an undo counted as fine", func(r *rand.Rand) error {
		return law39(r, GrantCheck{Covers: RealGrantCheck.Covers, Numbers: func(acts []ask.AgentAct, space, head, action string, rh float64, now time.Time) ask.AutonomyNumbers {
			for i := range acts {
				if acts[i].State == ask.ActUndone {
					acts[i].State = ask.ActRan
				}
			}
			return ask.NumbersOf(acts, space, head, action, rh, now)
		}})
	})
}
