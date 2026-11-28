package ask_test

import (
	"context"
	"testing"
)

// SB-6403: typing three characters suggests the titles the person can open whose words start
// with them, never a refused one, with no model call and no trace.
func TestSuggestionsAsYouType(t *testing.T) {
	ctx := context.Background()
	m := &model{}
	a, _ := setup(t, m)
	ix := a.Index.(index)
	for i := range ix {
		ix[i].Title = map[string]string{"refunds": "Refund limit policy", "salaries": "Refund salaries"}[ix[i].SourceID]
	}
	a.Languages = []string{"en", "de"}
	alice := scope(t, "alice")
	if got, err := a.Suggest(ctx, alice, "re"); err != nil || len(got) != 0 {
		t.Fatalf("two characters: %v %v", got, err)
	}
	got, err := a.Suggest(ctx, alice, "refu")
	if err != nil || len(got) != 1 || got[0].Title != "Refund limit policy" || got[0].Doc != "docs:refunds" {
		t.Fatalf("%+v %v", got, err)
	}
	if len(m.got) != 0 || len(a.Store.(*store).traces) != 0 {
		t.Fatalf("typing called the model %d times or wrote %d traces", len(m.got), len(a.Store.(*store).traces))
	}
}
