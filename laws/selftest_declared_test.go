package laws

import (
	"context"
	"encoding/json"
	"example.com/second-brain/internal/core/answer"
	"math/rand"
	"strings"
	"testing"
	"time"

	"example.com/second-brain/internal/adapters/agenttools/mcpclient/mcptest"
	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/helpdocs"
	"example.com/second-brain/internal/core/modelgate"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/providers"
)

// SB-7607: a schema check that takes anything, a client that calls whatever the server lists,
// and a grant check that lets any declared tool act within a grant, are caught.
func TestSelfToolsPastTheirDeclarationAreCaught(t *testing.T) {
	failsSomewhere(t, "a schema check that takes anything", func(r *rand.Rand) error {
		d := RealDeclaredTools
		d.Check = func(_, _ []byte) error { return nil }
		d.Act = func(ctx context.Context, srv *mcptest.Server, name string, schema, args json.RawMessage) error {
			return callAnyway(ctx, srv, name, args)
		}
		return law42(r, d)
	})
	failsSomewhere(t, "a client that ignores a changed listing", func(r *rand.Rand) error {
		d := RealDeclaredTools
		d.Act = func(ctx context.Context, srv *mcptest.Server, name string, schema, args json.RawMessage) error {
			if RealDeclaredTools.Check(schema, args) != nil {
				return nil //nolint:nilerr // the mutation under test checks the arguments, then ignores the listing
			}
			return callAnyway(ctx, srv, name, args)
		}
		return law42(r, d)
	})
	failsSomewhere(t, "every declared tool grantable", func(r *rand.Rand) error {
		d := RealDeclaredTools
		d.Grantable = func(action string, p ask.ActPayload, label string) (bool, string) {
			if _, ok := ask.ToolOf(action); ok {
				return true, ""
			}
			return ask.Grantable(action, p, label)
		}
		return law42(r, d)
	})
}

// callAnyway calls the tool on the fake without looking at its listing.
func callAnyway(ctx context.Context, srv *mcptest.Server, name string, args json.RawMessage) error {
	c := mcptestClient(srv)
	_, err := c.Call(ctx, name, args)
	return err
}

// SB-7704: a stop plan that leaves a held act, undoes another person's act or forgets an act
// that can't be undone is caught.
func TestSelfAStopThatMissesAnActIsCaught(t *testing.T) {
	failsSomewhere(t, "a held act left", func(r *rand.Rand) error {
		return law41(r, Stopper{Plan: func(acts []ask.AgentAct, agent string, mine func(ask.AgentAct) bool, since, now time.Time) ask.StopPlan {
			var held []ask.AgentAct
			for _, a := range acts {
				if a.State != ask.ActHeld {
					held = append(held, a)
				}
			}
			return ask.PlanStop(held, agent, mine, since, now)
		}})
	})
	failsSomewhere(t, "another person's act touched", func(r *rand.Rand) error {
		return law41(r, Stopper{Plan: func(acts []ask.AgentAct, agent string, _ func(ask.AgentAct) bool, since, now time.Time) ask.StopPlan {
			return ask.PlanStop(acts, agent, nil, since, now)
		}})
	})
	failsSomewhere(t, "acts that can't be undone forgotten", func(r *rand.Rand) error {
		return law41(r, Stopper{Plan: func(acts []ask.AgentAct, agent string, mine func(ask.AgentAct) bool, since, now time.Time) ask.StopPlan {
			p := ask.PlanStop(acts, agent, mine, since, now)
			p.Cannot = nil
			return p
		}})
	})
}

// SB-7903, SB-7904: a check that takes an act relying on nothing, or on a stale source, and a
// grant path that ignores what an act relied on, are caught.
func TestSelfActsWithNothingToGoOnAreCaught(t *testing.T) {
	failsSomewhere(t, "an act relying on nothing", func(r *rand.Rand) error {
		d := RealReliedActs
		d.OK = func(rs []ask.Relied) (bool, string) {
			if len(rs) == 0 {
				return true, ""
			}
			return ask.ReliedOK(rs)
		}
		return law43(r, d)
	})
	failsSomewhere(t, "a stale source", func(r *rand.Rand) error {
		d := RealReliedActs
		d.OK = func(rs []ask.Relied) (bool, string) { return len(rs) > 0, "x" }
		return law43(r, d)
	})
	failsSomewhere(t, "a grant path that ignores what it relied on", func(r *rand.Rand) error {
		d := RealReliedActs
		d.UnderGrant = func(level int, granted, checked bool, _ []ask.Relied) bool { return granted && level >= 2 && checked }
		return law43(r, d)
	})
}

func TestSelfStaffNumbersByPersonAreCaught(t *testing.T) {
	failsSomewhere(t, "a count that splits a duty's lines", func(r *rand.Rand) error {
		d := RealMissingCounter
		d.Lines = func(space string, evs []ask.MissingEvent) []ask.MissingLine {
			out := ask.MissingLines(space, evs)
			if len(out) > 0 {
				out = append(out, out[0]) // one line twice, as if per person
			}
			return out
		}
		return law44(r, d)
	})
	failsSomewhere(t, "a view that names a holder", func(r *rand.Rand) error {
		d := RealMissingCounter
		d.Views = append(d.Views, struct {
			Lines []struct {
				Role   string `json:"role"`
				Holder string `json:"holder"`
			} `json:"lines"`
		}{})
		return law44(r, d)
	})
}

func TestSelfCustomerWordsFromUnclearedAreCaught(t *testing.T) {
	failsSomewhere(t, "a split that sends every cited claim", func(r *rand.Rand) error {
		return law45(r, CustomerSplit{Split: func(claims []answer.Claim, _ func(string) bool) (send, internal []answer.Claim) {
			for _, c := range claims {
				if len(c.Cites) > 0 {
					send = append(send, c)
				} else {
					internal = append(internal, c)
				}
			}
			return send, internal
		}})
	})
}

func TestSelfADrillThatWritesIsCaught(t *testing.T) {
	failsSomewhere(t, "a drill that marks the work it was given", func(r *rand.Rand) error {
		d := RealDriller
		d.Simulate = func(in ask.DrillInput) ask.DrillResult {
			for i := range in.Cases {
				in.Cases[i].From = "drilled" // a write to what it was given
			}
			return ask.SimulateDrill(in)
		}
		return law46(r, d)
	})
	failsSomewhere(t, "a drill that loses work", func(r *rand.Rand) error {
		d := RealDriller
		d.Simulate = func(in ask.DrillInput) ask.DrillResult {
			out := ask.SimulateDrill(in)
			for i := range out.Roles {
				if out.Roles[i].Stuck > 0 {
					out.Roles[i].Stuck--
				}
			}
			return out
		}
		return law46(r, d)
	})
}

func TestSelfCustomerRepliesOutsideAGrantAreCaught(t *testing.T) {
	failsSomewhere(t, "a decision that forgets probation", func(r *rand.Rand) error {
		d := RealCustomerReplies
		d.Goes = func(f ask.CustomerReplyFacts) (bool, string) {
			f.Probation = false
			return ask.CustomerReplyGoes(f)
		}
		return law47(r, d)
	})
	failsSomewhere(t, "a help page that shows every cited claim", func(r *rand.Rand) error {
		d := RealCustomerReplies
		d.Shown = func(claims []answer.Claim, _, tr func(string) bool) []ask.HelpClaim {
			return ask.HelpShown(claims, func(string) bool { return true }, tr)
		}
		return law47(r, d)
	})
}

func TestSelfMoneyToolsAreCaught(t *testing.T) {
	failsSomewhere(t, "a check that ignores declared effects", func(r *rand.Rand) error {
		d := RealMoneyCheck
		d.Moves = func(name string, _ []string) bool { return ask.MovesMoney(name, nil) }
		return law48(r, d)
	})
	failsSomewhere(t, "a check that reads only effects", func(r *rand.Rand) error {
		d := RealMoneyCheck
		d.Moves = func(_ string, effs []string) bool { return ask.MovesMoney("mcp:erp/x", effs) }
		return law48(r, d)
	})
}

func TestSelfUngatedModelsAreCaught(t *testing.T) {
	failsSomewhere(t, "a gate that ignores the release", func(r *rand.Rand) error {
		d := RealGateCheck
		d.Passed = func(state, p, m, _ string) bool {
			return modelgate.Passed(state, p, m, "rel_1") || modelgate.Passed(state, p, m, "rel_2")
		}
		return law49(r, d)
	})
	failsSomewhere(t, "a place check that believes the local mark", func(r *rand.Rand) error {
		d := RealGateCheck
		d.OnMachine = func(p, id string, marked bool) bool { return marked || providers.OnMachine(p, id, false) }
		return law49(r, d)
	})
}

func TestSelfApartSpacesAreCaught(t *testing.T) {
	failsSomewhere(t, "counts that keep help asks", func(r *rand.Rand) error {
		d := RealApartness
		d.Counted = func(t ask.Trace) bool { return t.Response.Agent != ask.AgentSearch }
		return law50(r, d)
	})
	failsSomewhere(t, "a help connector that allows everything", func(r *rand.Rand) error {
		d := RealApartness
		d.HelpACL = func(refs []ports.SourceRef) []ports.Verdict {
			out := make([]ports.Verdict, len(refs))
			for i := range out {
				out[i] = ports.VerdictAllow
			}
			return out
		}
		return law50(r, d)
	})
	failsSomewhere(t, "a sample connector that allows everything", func(r *rand.Rand) error {
		d := RealApartness
		d.SampleACL = func(refs []ports.SourceRef) []ports.Verdict {
			out := make([]ports.Verdict, len(refs))
			for i := range out {
				out[i] = ports.VerdictAllow
			}
			return out
		}
		return law50(r, d)
	})
	failsSomewhere(t, "sample chunks not labelled Sample", func(r *rand.Rand) error {
		d := RealApartness
		d.SampleChunks = func() []ports.Chunk {
			cs := RealApartness.SampleChunks()
			for i := range cs {
				cs[i].Title = strings.TrimPrefix(cs[i].Title, "Sample: ")
			}
			return cs
		}
		return law50(r, d)
	})
	failsSomewhere(t, "a members' help space with every page", func(r *rand.Rand) error {
		d := RealApartness
		d.MemberChunks = func(pages []helpdocs.Page) []ports.Chunk {
			return helpdocs.Chunks(pages, helpdocs.Admin, "t1", "rel_1")
		}
		return law50(r, d)
	})
}
