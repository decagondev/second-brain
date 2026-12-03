package activation

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func ids(prefix string, n int) []string {
	var out []string
	for i := 0; i < n; i++ {
		out = append(out, fmt.Sprintf("%s%d", prefix, i))
	}
	return out
}

func TestCountsPerSpaceAndSmallSpacesGroupedAsOther(t *testing.T) {
	ops := ids("ops", 6)
	people := map[string]Person{
		"ops0": {SignedIn: true, Asked: true, OpenedCite: true, Saved: true, CameBack: true, FinishedGuide: true, NewFoundNothing: 2},
		"ops1": {Asked: true},
		"ops2": {SignedIn: true},
	}
	spaces := map[string][]string{"operations": append(ops, "ops0"), "finance": ids("fin", 3), "legal": ids("leg", 2), "tiny": {"x"}}
	rows := Of(spaces, people)
	if len(rows) != 2 || rows[0].Space != "operations" || rows[1].Space != Other {
		t.Fatalf("%+v", rows)
	}
	r := rows[0]
	if r.Members != 6 || r.SignedIn != 3 || r.Asked != 2 || r.OpenedCite != 1 || r.Saved != 1 || r.CameBack != 1 || r.FinishedGuide != 1 || r.NewFoundNothing != 2 {
		t.Fatalf("%+v", r)
	}
	if rows[1].Members != 6 {
		t.Fatalf("other holds every smaller space's members once: %+v", rows[1])
	}
	if got := Of(map[string][]string{"a": ids("a", 2), "b": ids("b", 2)}, people); len(got) != 0 {
		t.Fatalf("an other too small to count is left out: %+v", got)
	}
	b, _ := json.Marshal(rows)
	if strings.Contains(string(b), "ops0") || strings.Contains(string(b), "fin1") {
		t.Fatalf("a row named someone: %s", b)
	}
	if _, ok := Space("finance", ids("fin", 3), people); ok {
		t.Fatal("a space under five members was counted")
	}
	if r, ok := Space("operations", ops, people); !ok || r.Asked != 2 {
		t.Fatalf("%+v", r)
	}
}

func TestCameBackIsASecondAskAWeekOn(t *testing.T) {
	d := time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC)
	if CameBack(nil) || CameBack([]time.Time{d}) || CameBack([]time.Time{d, d.Add(6 * 24 * time.Hour)}) {
		t.Fatal("too soon")
	}
	if !CameBack([]time.Time{d.Add(8 * 24 * time.Hour), d, d.Add(time.Hour)}) {
		t.Fatal("a week on is back")
	}
}
