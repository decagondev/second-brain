package ask

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/prompts"
	"example.com/second-brain/internal/core/tenancy"
)

// The front door everywhere (sb-agents(7), Agents that know the company; SB-8103). When no
// role's words match a request, the small tier chooses from the roles the asker may send
// requests to, only from that list and with its reason; when it can't, or chooses none, the
// request goes to the stewards of the asker's own space as a question, so nothing falls
// through. The chat apps send a direct message that starts with "request:" through the same
// door.

// MaxDoorRoles is how many roles the small tier is shown at most.
const MaxDoorRoles = 40

// doorByModel asks the small tier to choose one of choices for text.
func (x Stewards) doorByModel(ctx context.Context, text string, choices []DoorChoice) (DoorChoice, string, bool) {
	m := x.smallOrMain()
	if m == nil || len(choices) == 0 {
		return DoorChoice{}, "", false
	}
	pr, err := prompts.Get(DoorPrompt)
	if err != nil {
		return DoorChoice{}, "", false
	}
	if len(choices) > MaxDoorRoles {
		choices = choices[:MaxDoorRoles]
	}
	clean := strings.NewReplacer("<", " ", ">", " ", "\n", " ")
	var b strings.Builder
	for i, c := range choices {
		fmt.Fprintf(&b, "R%d: %s in %s: %s (%s)\n", i+1, clean.Replace(c.Role), clean.Replace(c.Space), clean.Replace(c.Responsibility), clean.Replace(c.Category))
	}
	resp, err := m.Complete(WithTier(ctx, TierSmall), ports.ModelRequest{System: pr.Text, JSON: true, MaxTokens: 120,
		Messages: []ports.Message{{Role: "user", Content: "<<roles>>\n" + b.String() + "<</roles>>\n<<request>>\n" + clean.Replace(cut(text, 2000)) + "\n<</request>>"}}})
	if err != nil {
		return DoorChoice{}, "", false
	}
	var out struct {
		Role string `json:"role"`
		Why  string `json:"why"`
	}
	if json.Unmarshal([]byte(strings.TrimSpace(resp.Text)), &out) != nil || !strings.HasPrefix(out.Role, "R") {
		return DoorChoice{}, "", false
	}
	n, err := strconv.Atoi(strings.TrimPrefix(out.Role, "R"))
	if err != nil || n < 1 || n > len(choices) { // only a role it was shown (LAW-03)
		return DoorChoice{}, "", false
	}
	why := strings.Join(strings.Fields(out.Why), " ")
	if instructionLike(why) {
		why = ""
	}
	return choices[n-1], cut(why, 200), true
}

// ownSpace is the asker's own space: the one their request was made in, else the deepest
// space they are a member of, else company.
func (x Stewards) ownSpace(ctx context.Context, s tenancy.Scope) string {
	if sp := s.Space(); sp != "" && sp != "company" && !IsPerson(sp) {
		return strings.TrimPrefix(sp, "spc_")
	}
	names, err := x.spaceNames(ctx)
	if err != nil {
		return "company"
	}
	sort.Strings(names)
	best, depth := "company", -1
	for _, name := range names {
		if name == "company" || x.member(ctx, s, name) != nil {
			continue
		}
		d := 0
		if x.Parent != nil {
			seen := map[string]bool{name: true}
			for p := x.Parent(name); p != "" && !seen[p]; p = x.Parent(p) {
				seen[p] = true
				d++
			}
		}
		if d > depth {
			best, depth = name, d
		}
	}
	return best
}

// doorToStewards sends a request nothing matched to the stewards of s's own space, as a
// question from s.
func (x Stewards) doorToStewards(ctx context.Context, s tenancy.Scope, text string) (DoorResponse, error) {
	out := DoorResponse{Choices: []DoorChoice{}}
	q, err := question(s, x.Agent.Tenant, text)
	if err != nil {
		return out, err
	}
	own := x.ownSpace(ctx, s)
	if _, _, ok := x.Facts(SpaceKey(own)); !ok {
		out.Why = "no role you can send requests to says it does this, and your own space has no stewards to ask; ask a space directly"
		return out, nil
	}
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: q, Space: SpaceKey(own), At: x.Now().UTC()}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: sq.ID, State: "asked",
		PayloadSHA256: hashOf(q), Reason: "front door request no role matched", Space: auditSpace(sq.Space)}); err != nil {
		return out, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
		return out, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	out.Stewards, out.Question = own, sq.ID
	out.Why = "no role you can send requests to says it does this, so it went to the stewards of " + own
	return out, nil
}

// DoorPrefix starts a chat app's direct message that goes through the front door.
const DoorPrefix = "request:"

// DoorText is the request in a chat message that starts with DoorPrefix (any case), and
// whether it does.
func DoorText(msg string) (string, bool) {
	t := strings.TrimSpace(msg)
	if len(t) < len(DoorPrefix) || !strings.EqualFold(t[:len(DoorPrefix)], DoorPrefix) {
		return "", false
	}
	return strings.TrimSpace(t[len(DoorPrefix):]), true
}

// DoorReply is the chat app's reply to a front door answer, in plain text.
func DoorReply(r DoorResponse) string {
	switch {
	case r.Sent != nil:
		return "Sent to the " + r.Sent.Role + " role in " + r.Sent.Space + "."
	case r.Stewards != "":
		return "No role says it does this, so it went to the stewards of " + r.Stewards + "."
	case len(r.Choices) > 0:
		var names []string
		for _, c := range r.Choices {
			names = append(names, c.Role+" in "+c.Space)
		}
		return "More than one role does this: " + strings.Join(names, ", ") + ". Send it again from the web app to choose."
	default:
		return r.Why
	}
}
