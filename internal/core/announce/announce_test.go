package announce

import (
	"errors"
	"strings"
	"testing"
)

func TestEachAnnouncementNamesTheCompanyAndItsStarters(t *testing.T) {
	d := Data{Company: "Acme Logistics", URL: "https://sb.acme.example", Spaces: []string{"support", "operations"},
		Starters: []string{"What do I do when a shipment is late?", "Who approves a refund?", "What are the depot hours?", "A fourth"}}
	for _, n := range Names {
		m, err := Render(n, d)
		if err != nil || m.Subject == "" || !strings.Contains(m.Text, d.URL) || !strings.Contains(m.Text, "operations, support") {
			t.Fatalf("%s: %+v %v", n, m, err)
		}
		if !strings.Contains(m.Text, "Who approves a refund?") || strings.Contains(m.Text, "A fourth") {
			t.Fatalf("%s lists the first %d starters only: %s", n, MaxStarters, m.Text)
		}
	}
	m, _ := Render(Launch, Data{URL: "https://x"})
	if !strings.Contains(m.Subject, "your company") || !strings.Contains(m.Text, "the company's documents") || strings.Contains(m.Text, "start with") {
		t.Fatalf("%+v", m)
	}
	if _, err := Render("party", d); !errors.Is(err, ErrUnknown) {
		t.Fatal(err)
	}
}

func TestEachPersonGetsEachAnnouncementOnceAndOnlyOnAConfirmedCount(t *testing.T) {
	sent := map[string][]string{PilotInvite: {"u2"}}
	p := Pending(PilotInvite, []string{"u3", "u1", "u2", "u1"}, sent)
	if strings.Join(p, ",") != "u1,u3" {
		t.Fatal(p)
	}
	if got := Pending(Launch, []string{"u2"}, sent); len(got) != 1 {
		t.Fatal(got)
	}
	if err := Confirm(p, 2); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{0, 1, 3} {
		if err := Confirm(p, n); !errors.Is(err, ErrCount) {
			t.Fatalf("%d: %v", n, err)
		}
	}
	if err := Confirm(nil, 0); !errors.Is(err, ErrCount) {
		t.Fatal("nobody to send to is not a send")
	}
}
