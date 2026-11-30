package laws

import (
	"context"
	"fmt"
	"math/rand"

	"example.com/second-brain/internal/core/policy"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/core/toolbus"
)

// LAW-22 for agents' acts (SB-7601). An agent's act is placed by code in the space its target
// lives in (space:NAME) and authorised as its person against that space, through the real
// placer and the real platform policy: an act whose target is across a barrier from its
// person is refused, one in their own space is allowed, and a space that doesn't exist, or a
// registry that can't be read, refuses.
func law22AgentActs(r *rand.Rand, place NotePlacer) error {
	if askPoliciesErr != nil {
		return askPoliciesErr
	}
	ctx := context.Background()
	all := []ports.Space{
		{ID: "spc_support", Name: "support", Members: []string{"group:support"}, Scope: map[string][]string{"docs": {"/Support/**"}}},
		{ID: "spc_deals", Name: "deals", Members: []string{"group:deal-team"}, Scope: map[string][]string{"docs": {"/Deals/**"}}},
	}
	bars := [][2]string{{"group:deal-team", "group:support"}}
	down := r.Intn(8) == 0
	pl := place(func(context.Context) ([]ports.Space, [][2]string, error) {
		if down {
			return nil, nil, fmt.Errorf("the registry is down")
		}
		return all, bars, nil
	})
	groups := [][]string{{"support"}, {"deal-team"}}[r.Intn(2)]
	who, err := tenancy.NewIssuer("acme-logistics").Issue("acme-logistics", "usr_p", groups)
	if err != nil {
		return err
	}
	space := []string{"support", "deals", "nowhere"}[r.Intn(3)]
	kernel := policy.Kernel{Engine: askPolicies, Recorder: okRecorder{}}
	bctx, perr := pl.Target(ctx, who, toolbus.PlacedPrefix+space)
	allowed := false
	if perr == nil {
		d := kernel.Authorise(ctx, who, "call_tool", policy.Entity{Type: "Tool", ID: "chat-post", Tenant: "acme-logistics",
			Attrs: map[string]any{"name": "chat-post", "connector": "chat", "consequential": false}}, bctx)
		allowed = d.Decision == policy.Allow
	}
	across := groups[0] == "support" && space == "deals" || groups[0] == "deal-team" && space == "support"
	switch {
	case (down || space == "nowhere") && (perr == nil || allowed):
		return fmt.Errorf("an act in %s was placed while the cell couldn't place it", space)
	case down || space == "nowhere":
		return nil
	case across && allowed:
		return fmt.Errorf("a person in %v acted in %s across the barrier (LAW-22)", groups, space)
	case !across && !allowed:
		return fmt.Errorf("a person in %v couldn't act in %s, on their own side: %v", groups, space, perr)
	}
	return nil
}
