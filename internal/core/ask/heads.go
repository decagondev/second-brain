package ask

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"example.com/second-brain/internal/core/policy"
	"example.com/second-brain/internal/core/tenancy"
)

// A head for every department (sb-agents(7), Heads that stand in for a person; SB-7302): one
// bundled head-NAME agent for each of the twelve templates, which a role of a space of that
// template names (agent: head-finance). A head triages each item by code first: a procedure
// of its space whose triggers match runs (SB-7202), a precedent that fits is followed
// (SB-7206), and otherwise it asks its person (SB-7205). The department agents stay as they
// are, for asking.

// HeadTemplates are the templates with a head, in the catalogue's order.
var HeadTemplates = []string{"engineering", "product", "design", "sales", "marketing", "support", "people", "finance", "legal", "it-security", "operations", "executive"}

// Heads are the bundled heads, by name.
var Heads = func() map[string]Department {
	out := map[string]Department{}
	for _, t := range HeadTemplates {
		n := "head-" + t
		out[n] = Department{Name: n, Template: t, Prompt: n, Lead: "Work: "}
	}
	return out
}()

// HeadNames are the heads' names, sorted.
func HeadNames() []string {
	out := make([]string, 0, len(Heads))
	for n := range Heads {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// IsHead says whether an agent is a bundled head.
func IsHead(name string) bool { _, ok := Heads[name]; return ok }

// headDept checks that head name may run for this scope: in a space of its own template,
// not killed or paused there, and allowed by the policy kernel. A head runs only as its
// role's holder (LAW-37), which the caller has checked.
func (a Agent) headDept(ctx context.Context, s tenancy.Scope, name string) (Department, error) {
	d := Heads[name]
	if !strings.HasPrefix(s.Space(), "spc_") || a.SpaceOf == nil {
		return Department{}, fmt.Errorf("%w: %s runs only in a %s space", ErrInvalid, name, d.Template)
	}
	sp, found, err := a.SpaceOf(ctx, s.Space())
	if err != nil {
		return Department{}, fmt.Errorf("%w: spaces: %v", ErrUnavailable, err)
	}
	if !found || sp.Template != d.Template {
		return Department{}, fmt.Errorf("%w: %s runs only in a %s space", ErrInvalid, name, d.Template)
	}
	return a.agentAllowed(ctx, s, d)
}

// agentAllowed checks that head or job agent d isn't killed and that the policy kernel lets
// it run for this scope.
func (a Agent) agentAllowed(ctx context.Context, s tenancy.Scope, d Department) (Department, error) {
	name := d.Name
	if a.AgentKilled == nil || a.AgentKilled(name) {
		return Department{}, ErrKilled
	}
	use := a.Auth.Policy.Authorise(ctx, s, "use_agent", policy.Entity{Type: "Agent", ID: name, Tenant: a.Tenant,
		Attrs: map[string]any{"name": name, "consequential": false, "enabled": true}}, nil)
	if use.Decision != policy.Allow {
		return Department{}, fmt.Errorf("%w: agent %s: %s", ErrInvalid, name, use.Reason)
	}
	return d, nil
}

// agentOf is the agent a head's or job agent's draft asks with: its bundled agent, else the
// ask agent.
func agentOf(head string) string {
	if IsStaff(head) {
		return head
	}
	return ""
}

// triggerRe is one trigger: a work item's from, and optionally a category after a colon.
var triggerRe = regexp.MustCompile(`^(request|mail|ticket|service|orchestrator|handoff)(?::(.+))?$`)

// Triggers reads a procedure's triggers: front matter (a list of request, request:CATEGORY,
// mail, ticket, service, orchestrator or handoff); one that isn't is left out.
func Triggers(text string) []string {
	var out []string
	for _, t := range listOf(frontMatter(text)["triggers"]) {
		if triggerRe.MatchString(strings.ToLower(strings.TrimSpace(t))) {
			out = append(out, strings.ToLower(strings.TrimSpace(t)))
		}
	}
	return out
}

// TriggerMatches says whether a trigger takes an item of from and category.
func TriggerMatches(trigger, from, category string) bool {
	m := triggerRe.FindStringSubmatch(trigger)
	if m == nil || m[1] != from {
		return false
	}
	return m[2] == "" || strings.EqualFold(strings.TrimSpace(m[2]), category)
}

// procedureFor is the procedure of space name with an [agent] step whose triggers take an
// item of from and category, as s opens it whole; "" for none.
func (x Stewards) procedureFor(ctx context.Context, s tenancy.Scope, name, from, category string) (string, error) {
	recs, _, err := x.records(ctx, s, name, RecordProcedure, false)
	if err != nil {
		return "", err
	}
	for _, r := range recs {
		ok := false
		for _, t := range listOf(r.fm["triggers"]) {
			ok = ok || TriggerMatches(strings.ToLower(strings.TrimSpace(t)), from, category)
		}
		if !ok {
			continue
		}
		text, whole, err := x.Agent.wholeDoc(ctx, s, r.c)
		if err != nil {
			return "", err
		}
		steps, _ := ParseProcedure(text)
		for _, st := range steps {
			if st.Agent && whole {
				return r.key, nil
			}
		}
	}
	return "", nil
}

// Triage is how a head takes an item, decided by code: a procedure, a precedent, or a plan
// to ask its person about.
const (
	TriageProcedure = "procedure"
	TriagePrecedent = "precedent"
	TriageAsk       = "ask"
)
