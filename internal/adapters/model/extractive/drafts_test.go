package extractive

import (
	"context"
	"strings"
	"testing"

	"example.com/second-brain/internal/core/ports"
)

func TestDraftsFromTheWordsAlone(t *testing.T) {
	m := Model{}
	ask := func(system, msg string) string {
		t.Helper()
		r, err := m.Complete(context.Background(), ports.ModelRequest{System: system, Messages: []ports.Message{{Role: "user", Content: msg}}})
		if err != nil {
			t.Fatal(err)
		}
		return r.Text
	}
	q := ask("You write one question for a knowledge check that a company's new agent", "<<P1 title=\"Match\">>\nMatch the invoice to its order. Then pay it.\n<</P1>>")
	if !strings.Contains(q, `"cites":["P1"]`) || !strings.Contains(q, "Match the invoice to its order") {
		t.Error(q)
	}
	door := "You route one request a person sent to their company's front door to the role that handles"
	roles := "<<roles>>\nR1: helpdesk in it: Fix broken screens and laptops (equipment)\nR2: ap-clerk in fin: Pay invoices (payments)\n<</roles>>\n"
	if got := ask(door, roles+"<<request>>\nmy screen is flickering\n<</request>>"); !strings.Contains(got, `"role": "R1"`) {
		t.Error(got)
	}
	if got := ask(door, roles+"<<request>>\nbake a cake\n<</request>>"); !strings.Contains(got, `"role": ""`) {
		t.Error(got)
	}
}
