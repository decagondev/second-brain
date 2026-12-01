package ask

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/tenancy"
)

// One front door (sb-agents(7), Agents that know the company; SB-7905): a person sends a
// request without knowing who handles it. Code matches it against the responsibilities of
// the roles of every space the person may send requests to, by the words they share with
// each responsibility and the category its triggers name; the best match becomes that
// space's request to that role, and its head or job agent takes it as any request. Two
// equally good matches, or none, ask the person to choose; nothing is sent then. The person
// sees the role and its space, never whom its agent stands in for.

// MaxDoorChoices is how many roles the front door offers when it can't choose.
const MaxDoorChoices = 3

// DoorRequest is POST /v1/requests.
type DoorRequest struct {
	Text string `json:"text"`
	// Space and Role are the person's choice, from Choices of an earlier answer.
	Space string `json:"space,omitempty"`
	Role  string `json:"role,omitempty"`
}

// DoorChoice is one role the front door could send a request to.
type DoorChoice struct {
	Space          string `json:"space"`
	Role           string `json:"role"`
	Responsibility string `json:"responsibility"`
	Category       string `json:"category"`
	score          int
}

// DoorResponse is the front door's answer: where it sent the request, or the roles to
// choose from.
type DoorResponse struct {
	Sent    *DoorChoice  `json:"sent,omitempty"`
	ID      string       `json:"id,omitempty"`
	Work    string       `json:"work,omitempty"`
	Due     *time.Time   `json:"due,omitempty"`
	Choices []DoorChoice `json:"choices"`
	Why     string       `json:"why,omitempty"`
	// By says how the role was chosen: code (shared words) or model (the small tier, when
	// no words matched), or the asker (SB-8103).
	By string `json:"by,omitempty"`
	// Stewards is the space whose stewards got a request nothing matched, as a question
	// (SB-8103); Question is its id.
	Stewards string `json:"stewards,omitempty"`
	Question string `json:"question,omitempty"`
	// PromisedHours is the working hours the role promises to answer in (SB-8302).
	PromisedHours int `json:"promised_hours,omitempty"`
}

// How the front door chose.
const (
	DoorByCode  = "code"
	DoorByModel = "model"
	DoorByAsker = "asker"
)

// DoorPrompt is the prompt the small tier chooses a role with when no words matched.
const DoorPrompt = "front-door"

// doorWords are a text's words of four letters or more, cut to their first five, so that
// "invoice" and "invoices" meet.
func doorWords(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return (r < 'a' || r > 'z') && (r < '0' || r > '9') }) {
		if len(w) < 4 {
			continue
		}
		if len(w) > 5 {
			w = w[:5]
		}
		out[w] = true
	}
	return out
}

// FrontDoor is s sending text through the front door.
func (x Stewards) FrontDoor(ctx context.Context, s tenancy.Scope, req DoorRequest) (DoorResponse, error) {
	if strings.TrimSpace(req.Text) == "" {
		return DoorResponse{}, fmt.Errorf("%w: a request has text", ErrInvalid)
	}
	choices, err := x.doorChoices(ctx, s, req.Text, false)
	if err != nil {
		return DoorResponse{}, err
	}
	out := DoorResponse{Choices: []DoorChoice{}, By: DoorByCode}
	var pick *DoorChoice
	if len(choices) == 0 && req.Space == "" && req.Role == "" { // SB-8103: the small tier, then the asker's own stewards
		all, err := x.doorChoices(ctx, s, req.Text, true)
		if err != nil {
			return DoorResponse{}, err
		}
		if c, why, ok := x.doorByModel(ctx, req.Text, all); ok {
			pick, out.By, out.Why = &c, DoorByModel, why
		} else {
			return x.doorToStewards(ctx, s, req.Text)
		}
	}
	switch {
	case pick != nil:
	case req.Space != "" || req.Role != "":
		all, err := x.doorChoices(ctx, s, req.Text, true) // the asker may choose any role the model could have
		if err != nil {
			return DoorResponse{}, err
		}
		for i := range all {
			if all[i].Space == req.Space && all[i].Role == req.Role {
				pick = &all[i]
			}
		}
		if pick == nil {
			return DoorResponse{}, fmt.Errorf("%w: %s/%s doesn't take requests like this from you", ErrInvalid, req.Space, req.Role)
		}
		out.By = DoorByAsker
	case len(choices) > 1 && choices[0].score == choices[1].score:
		out.Why = "more than one role does this; choose one"
		for i := 0; i < len(choices) && i < MaxDoorChoices; i++ {
			out.Choices = append(out.Choices, choices[i])
		}
		return out, nil
	default:
		pick = &choices[0]
	}
	q, err := x.RequestTo(ctx, s, pick.Space, pick.Category, req.Text, nil, pick.Role)
	if err != nil {
		return DoorResponse{}, err
	}
	out.Sent, out.ID, out.Due = pick, q.ID, &q.Request.Due
	out.PromisedHours = x.promiseHours(ctx, pick.Space, pick.Role, pick.Category) // SB-8302
	it, err := x.TakeRequest(ctx, q)
	if err != nil {
		return DoorResponse{}, err
	}
	if it != nil {
		out.Work = it.ID
	}
	return out, nil
}

// doorChoices are the roles whose responsibilities take text, best first: in each space s
// is a member of that takes requests, each responsibility with a request trigger that shares
// a word with text, scored by the words shared; with all, those that share none too.
func (x Stewards) doorChoices(ctx context.Context, s tenancy.Scope, text string, all bool) ([]DoorChoice, error) {
	if x.Requests == nil {
		return nil, nil
	}
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	want := doorWords(text)
	var out []DoorChoice
	for _, name := range names {
		cats, _, ok := x.Requests(name)
		if !ok || len(cats) == 0 {
			continue
		}
		if err := x.member(ctx, s, name); err != nil {
			if errors.Is(err, ErrNotMember) || errors.Is(err, ErrNotFound) {
				continue
			}
			return nil, err
		}
		roles, err := x.Roles(ctx, s, name)
		if err != nil {
			return nil, err
		}
		visible := map[string]bool{}
		for _, r := range roles.Roles {
			markRoles(r, visible)
		}
		cand, err := x.candidates(ctx, []string{name}, RecordRole)
		if err != nil {
			return nil, err
		}
		for _, r := range cand {
			m, ok := ParseRole(r.c.Text, r.c.SourceID)
			if !ok || !visible[m.Name] {
				continue
			}
			for _, resp := range Responsibilities(r.c.Text) {
				for _, t := range resp.Triggers {
					from, cat, _ := strings.Cut(strings.ToLower(strings.TrimSpace(t)), ":")
					if from != "request" {
						continue
					}
					category := ""
					for _, c := range cats {
						if cat == "" || strings.EqualFold(c, cat) {
							category = c
							break
						}
					}
					if category == "" {
						continue
					}
					score := 0
					for w := range doorWords(resp.Text + " " + category) {
						if want[w] {
							score++
						}
					}
					if score > 0 || all {
						out = append(out, DoorChoice{Space: name, Role: m.Name, Responsibility: resp.Text, Category: category, score: score})
					}
				}
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].score != out[j].score {
			return out[i].score > out[j].score
		}
		return out[i].Space+out[i].Role < out[j].Space+out[j].Role
	})
	// One line a role: its best responsibility.
	seen := map[string]bool{}
	uniqd := out[:0]
	for _, c := range out {
		if !seen[c.Space+"/"+c.Role] {
			seen[c.Space+"/"+c.Role] = true
			uniqd = append(uniqd, c)
		}
	}
	return uniqd, nil
}

// markRoles marks a role and those nested under it.
func markRoles(r RoleView, into map[string]bool) {
	into[r.Name] = true
	for _, c := range r.Under {
		markRoles(c, into)
	}
}
