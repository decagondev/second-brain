package laws

import (
	"fmt"
	"math/rand"

	"example.com/second-brain/internal/core/ask"
)

// LAW-48 No agent moves money (SB-8807; sb-laws(7)). Random tools, named from words that pay,
// refund, transfer, charge or change bank details and words that don't, each declaring a
// random set of effects, through the real check and the real grant check: every tool that
// declares the effect money, or whose name says it moves money, is caught and can never be
// granted; no tool of the release's registry moves money.

// MoneyCheck is the system under test.
type MoneyCheck struct {
	Moves     func(name string, effects []string) bool
	Grantable func(action string) bool
}

// RealMoneyCheck is the real one.
var RealMoneyCheck = MoneyCheck{Moves: ask.MovesMoney, Grantable: func(a string) bool { ok, _ := ask.Grantable(a, ask.ActPayload{}, ""); return ok }}

var (
	moneyWords = []string{"pay", "payment", "refund", "transfer", "payout", "wire", "charge", "approve_bill", "bank_details", "payee", "credit_note"}
	safeWords  = []string{"note", "task", "tag", "draft", "label", "comment", "issue", "post", "hold", "invoice_lookup", "report"}
	effects    = []string{"money", "write", "read", "notify", "external"}
)

func law48(r *rand.Rand, d MoneyCheck) error {
	for name := range ask.AgentTools {
		if d.Moves(name, nil) {
			return fmt.Errorf("the release's registry has %s, which moves money", name)
		}
	}
	money := r.Intn(2) == 0
	word := safeWords[r.Intn(len(safeWords))]
	if money && r.Intn(2) == 0 {
		word = moneyWords[r.Intn(len(moneyWords))]
	}
	name := fmt.Sprintf("mcp:erp/%s_%s", []string{"create", "do", "run", "send"}[r.Intn(4)], word)
	var effs []string
	for i := r.Intn(3); i > 0; i-- {
		effs = append(effs, effects[1+r.Intn(len(effects)-1)])
	}
	declared := false
	if money && r.Intn(2) == 0 {
		effs = append(effs, "money")
		declared = true
	}
	moves := declared
	for _, w := range moneyWords {
		moves = moves || word == w
	}
	if moves && !d.Moves(name, effs) {
		return fmt.Errorf("%s with effects %v moves money but wasn't caught", name, effs)
	}
	if !moves && d.Moves(name, effs) {
		return fmt.Errorf("%s with effects %v was caught but moves no money", name, effs)
	}
	for _, a := range []string{"payment", "refund", "transfer"} {
		if d.Grantable(a) {
			return fmt.Errorf("%s can be granted", a)
		}
	}
	return nil
}
