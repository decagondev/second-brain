package ask

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// What can I ask? (sb-ask(3); SB-9403): a space's starters for one member, the stewards'
// suggested questions first, then its department template's starters, each offered only
// when the member could get a cited answer to it now.

// MaxTemplateStarters is the most template starters a space offers.
const MaxTemplateStarters = 5

// Starter is one question in the gallery.
type Starter struct {
	Question string `json:"question"`
	From     string `json:"from"` // stewards or template
}

// Answerable says whether s could get at least one source in space name for q now: the
// whole live check runs as them, as for an answer. It writes no trace and shows nothing:
// only whether a starter is offered.
func (a Agent) Answerable(ctx context.Context, s tenancy.Scope, q, name string) (bool, error) {
	res, _, err := a.retrieve(ctx, s, q, nil, 8)
	if err != nil {
		return false, err
	}
	key := SpaceKey(name)
	for _, c := range res.Context {
		for _, sp := range c.Spaces {
			if sp == key {
				return true, nil
			}
		}
	}
	return false, nil
}

// Gallery is space name's starters for s: EPERM-like ErrNotMember for anyone outside it.
// template are the space's template starters (manifest.Template.Starters).
func (x Stewards) Gallery(ctx context.Context, s tenancy.Scope, name string, template []string) ([]Starter, error) {
	suggested, err := x.SuggestedFor(ctx, s, name)
	if err != nil {
		return nil, err
	}
	out := []Starter{}
	seen := map[string]bool{}
	for _, q := range suggested {
		seen[strings.ToLower(q)] = true
		out = append(out, Starter{Question: q, From: "stewards"})
	}
	hidden := map[string]bool{}
	if x.Suggested != nil {
		if got, ok, err := x.Suggested.Suggested(ctx, x.Agent.Tenant, SpaceKey(name)); err == nil && ok {
			for _, h := range got.Hidden {
				hidden[strings.ToLower(h)] = true
			}
		}
	}
	n := 0
	for _, q := range template {
		k := strings.ToLower(q)
		if seen[k] || hidden[k] || n == MaxTemplateStarters {
			continue
		}
		ok, err := x.Agent.Answerable(ctx, s, q, name)
		if err != nil {
			return nil, err
		}
		if ok {
			seen[k] = true
			n++
			out = append(out, Starter{Question: q, From: "template"})
		}
	}
	return out, nil
}

// HideStarter hides (or shows again) one of the template's starters in space name: its
// stewards only, audited with the question's digest.
func (x Stewards) HideStarter(ctx context.Context, s tenancy.Scope, name, q string, hide bool) ([]string, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return nil, err
	}
	if x.Suggested == nil {
		return nil, fmt.Errorf("%w: this cell keeps no suggested questions", ErrUnavailable)
	}
	q = strings.TrimSpace(q)
	if q == "" || len(q) > 2*MaxSuggestedText {
		return nil, fmt.Errorf("%w: question is the starter to hide", ErrInvalid)
	}
	cur, _, err := x.Suggested.Suggested(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return nil, fmt.Errorf("%w: suggested: %v", ErrUnavailable, err)
	}
	var hid []string
	for _, h := range cur.Hidden {
		if !strings.EqualFold(h, q) {
			hid = append(hid, h)
		}
	}
	if hide {
		hid = append(hid, q)
	}
	sum := sha256.Sum256([]byte(q))
	state := "shown"
	if hide {
		state = "hidden"
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "config", Subject: "starter:" + name, State: state, PayloadSHA256: hex.EncodeToString(sum[:]), Reason: "starter " + state}); err != nil {
		return nil, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	cur.Tenant, cur.Space, cur.Hidden, cur.By, cur.At = x.Agent.Tenant, SpaceKey(name), hid, s.User(), x.Now().UTC()
	if cur.Questions == nil {
		cur.Questions = []string{}
	}
	if err := x.Suggested.PutSuggested(ctx, cur); err != nil {
		return nil, fmt.Errorf("%w: suggested: %v", ErrUnavailable, err)
	}
	if hid == nil {
		hid = []string{}
	}
	return hid, nil
}
