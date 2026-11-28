package ask_test

import (
	"context"
	"testing"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/ports"
)

// SB-6305: with the exact lane on, a ticket key in the question puts the chunk that names it
// first; a quoted phrase no allowed chunk contains is named in not_found and the model isn't
// called; an exact match the asker can't open is never returned; with the lane off, nothing
// changes.
func TestExactNamesAndNumbers(t *testing.T) {
	ctx := context.Background()
	m := &model{reply: `{"claims":[{"text":"It broke the export.","cites":["C1"]}]}`}
	a, _ := setup(t, m)
	ix := append(a.Index.(index),
		ports.Chunk{ID: "chk_eng", Tenant: tenant, Kind: "docs", SourceID: "eng", Version: 2, Cite: "docs:eng@2", Text: "ENG-1234 broke the refund export"},
		ports.Chunk{ID: "chk_sec", Tenant: tenant, Kind: "docs", SourceID: "sec", Version: 2, Cite: "docs:sec@2", Text: "ENG-1234 secret postmortem refund"})
	a.Index = wordIndex(ix)
	src := a.Auth.Connectors["docs"].(source)
	src["eng|alice"], src["sec|alice"] = ports.VerdictAllow, ports.VerdictDeny
	on := false
	a.ExactOn = func(string) bool { return on }
	alice := scope(t, "alice")
	q := ask.Request{Question: "what happened with ENG-1234 and the refund?"}
	resp, err := a.Ask(ctx, alice, q)
	if err != nil || resp.Answer.Claims[0].Cites[0].Cite != "docs:refunds@2" {
		t.Fatalf("off: %v %+v", err, resp.Answer)
	}
	on = true
	resp, err = a.Ask(ctx, alice, q)
	if err != nil || resp.Answer.Claims[0].Cites[0].Cite != "docs:eng@2" {
		t.Fatalf("on: the ticket's chunk isn't first: %v %+v", err, resp.Answer)
	}
	calls := len(m.got)
	resp, err = a.Ask(ctx, alice, ask.Request{Question: `which refund doc says "export was fixed"?`})
	if err != nil || len(resp.NotFound) != 1 || resp.NotFound[0] != "export was fixed" || len(m.got) != calls {
		t.Fatalf("a missing phrase: %v %+v (model calls %d)", err, resp, len(m.got)-calls)
	}
	resp, err = a.Ask(ctx, alice, ask.Request{Question: `which refund doc says "secret postmortem"?`})
	if err != nil || len(resp.NotFound) != 1 {
		t.Fatalf("a phrase only a refused document holds was found: %v %+v", err, resp)
	}
	resp, err = a.Ask(ctx, alice, ask.Request{Question: `which refund doc says "refund export"?`})
	if err != nil || len(resp.NotFound) != 0 || resp.Answer.Claims[0].Cites[0].Cite != "docs:eng@2" {
		t.Fatalf("a phrase that is there: %v %+v", err, resp)
	}
}
