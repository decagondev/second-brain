package ask

import (
	"testing"
	"time"
)

// SB-7902, SB-7905: questions drafted from a pack, the 80% bar, and the front door's words.

func TestKnowledgeQuestionsComeFromThePack(t *testing.T) {
	p := InductionPack{Lines: []PackLine{
		{Kind: PackResponsibility, Title: "Match invoices"},
		{Kind: PackDecision, Title: "Terms", Cite: "docs:Fin/terms.md@3"},
		{Kind: PackProcedure, Title: "Match an invoice", Cite: "docs:Fin/match.md@2"},
		{Kind: PackTerm, Title: "PO: purchase order"},
	}}
	qs := draftKnowledge(p)
	if len(qs) != 2 || qs[0].Expect[0] != "docs:Fin/match.md" || qs[0].Question != `What are the steps of "Match an invoice"?` || qs[1].Expect[0] != "docs:Fin/terms.md" {
		t.Fatalf("%+v", qs)
	}
	at := time.Now()
	for _, c := range []struct {
		passed, of int
		ok         bool
	}{{8, 10, true}, {7, 10, false}, {1, 1, true}, {1, 2, false}, {4, 5, true}, {0, 0, false}} {
		k := &Knowledge{Passed: c.passed, Of: c.of, At: &at}
		if k.OK() != c.ok {
			t.Errorf("%d of %d: %v", c.passed, c.of, k.OK())
		}
	}
	if (&Knowledge{Passed: 10, Of: 10}).OK() {
		t.Error("a check that never ran")
	}
}

func TestTheFrontDoorMatchesWordStems(t *testing.T) {
	w := doorWords("Please pay Invoices INV-17 for Beta")
	for _, want := range []string{"pleas", "invoi", "beta"} {
		if !w[want] {
			t.Errorf("%q missing from %v", want, w)
		}
	}
	if w["pay"] || w["for"] {
		t.Errorf("short words kept: %v", w)
	}
}
