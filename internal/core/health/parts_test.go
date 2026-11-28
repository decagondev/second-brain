package health

import "testing"

// SB-6406: each part's 95th percentile this week and the week before, and, only when answer
// time warns, the part that grew most.
func TestAnswerParts(t *testing.T) {
	week := []map[string]int{{"search": 40, "check": 900, "model": 3000}, {"search": 50, "check": 950, "model": 3100}}
	before := []map[string]int{{"search": 45, "check": 100, "model": 2900}}
	p := AnswerPartsFrom([]string{"search", "check", "model"}, week, before, true)
	if p == nil || len(p.Parts) != 3 || p.Parts[1].P95Ms != 950 || p.Parts[1].P95MsBefore != 100 || p.Slowest != "check" {
		t.Fatalf("%+v", p)
	}
	if q := AnswerPartsFrom([]string{"check"}, week, before, false); q.Slowest != "" {
		t.Fatal("named a part with no warning")
	}
	if AnswerPartsFrom([]string{"check"}, nil, nil, true) != nil {
		t.Fatal("no answers")
	}
}
