package ask

import (
	"strings"
	"testing"
)

// SB-7201: the discount-limit rule blocks 25% and lets 15% through; 19% is near it; a rule
// with an unknown check blocks and says why; a team's rules add to its department's.
func TestRulesBlockByCode(t *testing.T) {
	limit, ok := ParseRule("---\ntype: rule\nowner: role:finance-lead\napplies_to: heads\namount_at_most: 20% discount\n---\n# discount-limit\n\nNo discount over 20% without finance.\n")
	if !ok || len(limit.Problems) > 0 || limit.Check.Limit != 20 || !limit.Check.Percent || limit.Check.Unit != "discount" || limit.Sentence != "No discount over 20% without finance." {
		t.Fatalf("parse: %+v", limit)
	}
	out := func(text string) Output { return Output{Agent: "head-sales", Head: true, Text: text} }
	if b, _ := CheckRules([]Rule{limit}, out("We can offer beta-freight a 25% discount on renewal.")); len(b) != 1 || !strings.Contains(b[0].Why, "25%") {
		t.Fatalf("25%%: %+v", b)
	}
	if b, n := CheckRules([]Rule{limit}, out("We can offer a 15% discount.")); len(b) != 0 || len(n) != 0 {
		t.Fatalf("15%%: %+v %+v", b, n)
	}
	if b, n := CheckRules([]Rule{limit}, out("A discount of 19% is our best.")); len(b) != 0 || len(n) != 1 {
		t.Fatalf("19%%: %+v %+v", b, n)
	}
	if Blocks([]Rule{limit}, Output{Agent: "ask", Text: "a 50% discount"}) {
		t.Fatal("a rule for heads blocked the ask agent")
	}
	unknown, _ := ParseRule("---\ntype: rule\nowner: kim@acme.example\ncolour_at_most: blue\n---\n# odd\n")
	if len(unknown.Problems) == 0 || !Blocks([]Rule{unknown}, out("Anything at all.")) {
		t.Fatalf("an unknown check: %+v", unknown)
	}
	b, _ := CheckRules([]Rule{unknown}, out("x"))
	if !strings.Contains(b[0].Why, "can't be checked") {
		t.Fatalf("why: %+v", b)
	}
	field, _ := ParseRule("---\ntype: rule\nowner: kim@acme.example\nfield_required: ticket.priority\n---\n")
	if !Blocks([]Rule{field}, out("a draft with no fields")) || Blocks([]Rule{field}, Output{Agent: "x", Fields: map[string]string{"ticket.priority": "high"}}) {
		t.Fatal("field_required")
	}
	rcpt, _ := ParseRule("---\ntype: rule\nowner: kim@acme.example\nrecipients_within: acme-logistics.example\n---\n")
	if !Blocks([]Rule{rcpt}, Output{Agent: "x", Recipients: []string{"ann@beta-freight.example"}}) || !Blocks([]Rule{rcpt}, Output{Agent: "x", Recipients: []string{"not an email"}}) ||
		Blocks([]Rule{rcpt}, Output{Agent: "x", Recipients: []string{"ann@acme-logistics.example"}}) {
		t.Fatal("recipients_within")
	}
	label, _ := ParseRule("---\ntype: rule\nowner: kim@acme.example\nlabel_at_most: internal\n---\n")
	if !Blocks([]Rule{label}, Output{Agent: "x", Label: "confidential"}) || !Blocks([]Rule{label}, Output{Agent: "x", Label: "secret"}) || Blocks([]Rule{label}, Output{Agent: "x", Label: "public"}) {
		t.Fatal("label_at_most")
	}
	person, _ := ParseRule("---\ntype: rule\nowner: kim@acme.example\nnever_about_person: true\n---\n")
	if !Blocks([]Rule{person}, out("About lee@acme-logistics.example's leave")) {
		t.Fatal("never_about_person")
	}
	words, _ := ParseRule("---\ntype: rule\nowner: kim@acme.example\nnever_words: [guarantee, promise delivery]\n---\n")
	if !Blocks([]Rule{words}, out("We PROMISE DELIVERY by Friday")) || Blocks([]Rule{words}, out("No guarantees, but soon")) {
		t.Fatal("never_words")
	}
	// A team's rules only add to its department's.
	limit.Doc, words.Doc = "docs:sales/discount.md", "docs:emea/words.md"
	got := RulesUp(map[string][]Rule{"sales": {limit}, "sales-emea": {words}}, []string{"sales-emea", "sales"})
	if len(got) != 2 {
		t.Fatalf("the team's rules: %+v", got)
	}
}

// SB-7202: a step's markers are read and taken off its text.
func TestAgentStepMarkers(t *testing.T) {
	steps, ok := ParseProcedure("---\ntype: procedure\n---\n# Close\n\n1. Export the ledger [agent] [sources: Fin/ledger.md, docs:Fin/bank.md]\n2. Check totals [agent] [check: never_words: [estimate]] (after: 1)\n3. Approve [approve:controller]\n4. Sign [human] [agent]\n")
	if !ok || len(steps) != 4 {
		t.Fatalf("%+v", steps)
	}
	if !steps[0].Agent || steps[0].Text != "Export the ledger" || strings.Join(steps[0].Sources, ",") != "docs:Fin/ledger.md,docs:Fin/bank.md" {
		t.Fatalf("step 1: %+v", steps[0])
	}
	if steps[1].Check != "never_words: [estimate]" || steps[1].After != 1 || steps[1].Text != "Check totals" {
		t.Fatalf("step 2: %+v", steps[1])
	}
	if steps[2].Approve != "controller" || steps[2].Role != "controller" || steps[2].Agent {
		t.Fatalf("step 3: %+v", steps[2])
	}
	if steps[3].Agent || !steps[3].Human {
		t.Fatalf("a [human] step went to the agent: %+v", steps[3])
	}
}

// SB-7207: the gate opens only with 5 cases passed on this version and release.
func TestProcedureGate(t *testing.T) {
	five := make([]EvalCase, 5)
	if ok, why := GateOpen(five[:4], ProcedureGateState{}, false, 1, "r1"); ok || !strings.Contains(why, "4 of the 5") {
		t.Fatal(why)
	}
	if ok, _ := GateOpen(five, ProcedureGateState{Version: 1, Release: "r1", Passed: true}, true, 2, "r1"); ok {
		t.Fatal("a new version ran on the old gate")
	}
	if ok, why := GateOpen(five, ProcedureGateState{Version: 2, Release: "r1", Failed: []string{"ev_1"}}, true, 2, "r1"); ok || !strings.Contains(why, "held") {
		t.Fatal(why)
	}
	if ok, _ := GateOpen(five, ProcedureGateState{Version: 2, Release: "r1", Passed: true}, true, 2, "r1"); !ok {
		t.Fatal("a passed gate is shut")
	}
	rel, by := ProcedureCases([]EvalCase{{ID: "a"}, {ID: "b", Procedure: "docs:p.md"}})
	if len(rel) != 1 || len(by["docs:p.md"]) != 1 {
		t.Fatal("a procedure case would hold the release")
	}
}

// SB-7302: a procedure's triggers take the items they name; the heads cover every template.
func TestHeadTriggers(t *testing.T) {
	ts := Triggers("---\ntype: procedure\ntriggers: [request:Refunds, mail, sometimes]\n---\n")
	if strings.Join(ts, ",") != "request:refunds,mail" {
		t.Fatalf("triggers: %v", ts)
	}
	if !TriggerMatches("request:refunds", FromRequest, "Refunds") || TriggerMatches("request:refunds", FromRequest, "Access") || !TriggerMatches("mail", FromMail, "") || TriggerMatches("mail", FromTicket, "") {
		t.Fatal("matches")
	}
	if len(Heads) != 12 || !IsHead("head-it-security") || IsHead("head-payables") || agentOf("head-payables") != "" {
		t.Fatalf("heads: %v", HeadNames())
	}
	if !MayHand([]string{"sales"}, "legal") || MayHand([]string{"sales", "legal"}, "finance") || MayHand([]string{"sales"}, "sales") {
		t.Fatal("handoffs")
	}
}
