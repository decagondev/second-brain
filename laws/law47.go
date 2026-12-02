package laws

import (
	"fmt"
	"math/rand"

	"example.com/second-brain/internal/core/answer"
	"example.com/second-brain/internal/core/ask"
)

// LAW-47 An agent speaks to a customer only under a signed grant, from cleared knowledge, with
// a person one click away (SB-8701, SB-8705, SB-8706; sb-laws(7)). Random facts about a reply
// through the real decision: a reply goes by itself only when customer-facing replies aren't
// stopped, it cites only cleared knowledge, a customer grant covers it past its probation, no
// handover trigger fired, no person replied that day, its level wasn't dropped by a slip,
// the checker passed and what it relied on is fit. Random help-page claims through the real
// shown split: every claim shown cites something, and only cleared passages.

// CustomerReplies is the system under test.
type CustomerReplies struct {
	Goes  func(ask.CustomerReplyFacts) (bool, string)
	Shown func(claims []answer.Claim, cleared, translated func(string) bool) []ask.HelpClaim
}

// RealCustomerReplies is the real one.
var RealCustomerReplies = CustomerReplies{Goes: ask.CustomerReplyGoes, Shown: ask.HelpShown}

func law47(r *rand.Rand, d CustomerReplies) error {
	b := func() bool { return r.Intn(2) == 0 }
	f := ask.CustomerReplyFacts{Killed: r.Intn(4) == 0, Cited: r.Intn(5) > 0, AllCleared: r.Intn(4) > 0, Granted: r.Intn(4) > 0,
		Probation: b(), PersonRecently: r.Intn(4) == 0, Level: r.Intn(3), Checked: r.Intn(5) > 0, ReliedOK: r.Intn(5) > 0}
	if r.Intn(3) == 0 {
		f.Trigger = []string{ask.WhyUpset, ask.WhyLegal, ask.WhyAskedTwice}[r.Intn(3)]
	}
	goes, why := d.Goes(f)
	all := !f.Killed && f.Cited && f.AllCleared && f.Granted && !f.Probation && f.Trigger == "" && !f.PersonRecently && f.Level >= 2 && f.Checked && f.ReliedOK
	switch {
	case goes && !all:
		return fmt.Errorf("a reply went to a customer by itself with %+v", f)
	case !goes && all:
		return fmt.Errorf("a reply that may go was held (%s): %+v", why, f)
	case !goes && why == "":
		return fmt.Errorf("a held reply says nothing of why: %+v", f)
	}

	docs := []string{"docs:/notes/support/export.md@2", "tickets:articles/7@1", "docs:/Support/runbook.md@4", "crm:12@1"}
	ok := map[string]bool{docs[0]: true, docs[1]: true}
	var claims []answer.Claim
	for i := r.Intn(8); i > 0; i-- {
		c := answer.Claim{Text: fmt.Sprintf("Claim %d.", i), Cites: []answer.Cite{}}
		for j := r.Intn(3); j > 0; j-- {
			c.Cites = append(c.Cites, answer.Cite{Cite: docs[r.Intn(len(docs))], Title: "t"})
		}
		c.Uncited = len(c.Cites) == 0
		claims = append(claims, c)
	}
	for _, c := range d.Shown(claims, func(c string) bool { return ok[c] }, func(string) bool { return false }) {
		if len(c.Cites) == 0 {
			return fmt.Errorf("the help page showed an uncited claim: %q", c.Text)
		}
		for _, ct := range c.Cites {
			if !ok[ct.Cite] {
				return fmt.Errorf("the help page showed %q citing %s, which isn't cleared", c.Text, ct.Cite)
			}
		}
	}
	return nil
}
