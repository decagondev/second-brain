package laws

import (
	"fmt"
	"math/rand"

	"example.com/second-brain/internal/core/answer"
	"example.com/second-brain/internal/core/ask"
)

// LAW-45 Customer words come only from knowledge cleared for customers (SB-8505, SB-8506;
// sb-laws(7)). Random claims, each citing a random mix of cleared and uncleared documents
// (and some uncited), through the real split: every claim kept for the customer cites only
// cleared documents and cites something, and every claim with an uncleared cite is kept
// back for the person, none lost.

// CustomerSplit is the system under test.
type CustomerSplit struct {
	Split func(claims []answer.Claim, cleared func(string) bool) (send, internal []answer.Claim)
}

// RealCustomerSplit is the real one.
var RealCustomerSplit = CustomerSplit{Split: ask.CustomerClaims}

func law45(r *rand.Rand, d CustomerSplit) error {
	docs := []string{"docs:/notes/support/export.md@2", "tickets:articles/7@1", "docs:/Support/runbook.md@4", "crm:12@1", "file:ticket.txt#0-40"}
	ok := map[string]bool{docs[0]: true, docs[1]: true, docs[4]: true}
	cleared := func(c string) bool { return ok[c] }
	n := r.Intn(10)
	var claims []answer.Claim
	for i := 0; i < n; i++ {
		c := answer.Claim{Text: fmt.Sprintf("Claim %d.", i), Cites: []answer.Cite{}}
		for j := r.Intn(3); j > 0; j-- {
			c.Cites = append(c.Cites, answer.Cite{Cite: docs[r.Intn(len(docs))]})
		}
		c.Uncited = len(c.Cites) == 0
		claims = append(claims, c)
	}
	send, internal := d.Split(claims, cleared)
	if len(send)+len(internal) != len(claims) {
		return fmt.Errorf("%d claims split into %d and %d", len(claims), len(send), len(internal))
	}
	for _, c := range send {
		if c.Uncited || len(c.Cites) == 0 {
			return fmt.Errorf("an uncited claim would reach a customer: %q", c.Text)
		}
		for _, ct := range c.Cites {
			if !ok[ct.Cite] {
				return fmt.Errorf("%q would reach a customer citing %s, which isn't cleared", c.Text, ct.Cite)
			}
		}
	}
	return nil
}
