package laws

import (
	"fmt"
	"math/rand"

	"example.com/second-brain/internal/core/ask"
)

// LAW-37 An agent stands in for one person and never reaches past them (SB-7203;
// sb-laws(7)). Random roles with random holders, some active, and random consents, some for
// another role, another space, another holder or an older user id, through the real
// stand-in check: a head works exactly when its role has one active holder who agreed for
// that role, as the user they are now. And random results through the real visibility
// gate: someone else sees a head's result only when they can open every cite.

// StandInCheck is the system under test: who a head works as.
type StandInCheck func(space string, m ask.RoleMeta, active []string, consents []ask.StandIn, userOf func(string) (string, bool)) (ask.StandIn, bool)

// RealStandInCheck is the real one.
var RealStandInCheck StandInCheck = ask.StandInFor

func law37(r *rand.Rand, check StandInCheck, gate LentGate) error {
	emails := []string{"kim@acme.example", "sam@acme.example", "lee@acme.example"}
	for i := 0; i < 20; i++ {
		m := ask.RoleMeta{Name: []string{"controller", "payroll-owner"}[r.Intn(2)], Agent: "head-finance"}
		if r.Intn(6) == 0 {
			m.Agent = ""
		}
		var active []string
		for _, e := range emails {
			if r.Intn(2) == 0 {
				m.Holders = append(m.Holders, e)
				if r.Intn(4) > 0 {
					active = append(active, e)
				}
			}
		}
		users := map[string]string{}
		for _, e := range emails {
			if r.Intn(5) > 0 {
				users[e] = "usr_" + e[:3]
			}
		}
		userOf := func(e string) (string, bool) { u, ok := users[e]; return u, ok }
		var consents []ask.StandIn
		for j := 0; j < r.Intn(4); j++ {
			e := emails[r.Intn(len(emails))]
			c := ask.StandIn{Space: "finance", Role: m.Name, Email: e, User: "usr_" + e[:3]}
			switch r.Intn(5) {
			case 0:
				c.Space = "ops"
			case 1:
				c.Role = "other-role"
			case 2:
				c.User = "usr_old" // the email came back as someone else
			}
			consents = append(consents, c)
		}
		want := false
		if m.Agent != "" && len(active) == 1 {
			if u, ok := users[active[0]]; ok {
				for _, c := range consents {
					want = want || (c.Space == "finance" && c.Role == m.Name && c.Email == active[0] && c.User == u)
				}
			}
		}
		got, ok := check("finance", m, active, consents, userOf)
		if ok != want {
			return fmt.Errorf("role %+v, active %v, consents %+v: works %v, want %v", m, active, consents, ok, want)
		}
		if ok && (got.Email != active[0] || got.User != users[active[0]]) {
			return fmt.Errorf("the head works as %s (%s), not its holder %s", got.Email, got.User, active[0])
		}
	}
	// What it makes reaches someone else only through what they can open (LAW-31's rule).
	return law31(r, gate)
}
