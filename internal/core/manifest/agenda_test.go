package manifest

import (
	"strings"
	"testing"
)

func TestAgendaOrderRenamesAndReordersNeverDrops(t *testing.T) {
	got, err := AgendaOrder("Issues = Problems\n- Headlines = News; metrics off target")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range got {
		names = append(names, s.Name)
	}
	want := "Problems,News,Metrics off target,Still open from last week,Goals at risk,Action items due"
	if strings.Join(names, ",") != want {
		t.Fatalf("got %s", strings.Join(names, ","))
	}
	for in, why := range map[string]string{
		"Headlines =":           "never drops one",
		"Gossip = News":         "isn't one of the agenda's sections",
		"Issues; Issues = Bugs": "twice",
		"Issues = [x]":          "# [ ] `",
	} {
		if _, err := AgendaOrder(in); err == nil || !strings.Contains(err.Error(), why) {
			t.Fatalf("%q: %v", in, err)
		}
	}
}
