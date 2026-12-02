package cell

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/second-brain/internal/core/ask"
)

// SB-9003: a part of the business tick that panics is recovered, audited and raised as a
// Sev-2 alert, and the tick goes on; an error is still an error.
func TestATickPartThatPanicsIsRecovered(t *testing.T) {
	r, _, _, got := jobsCell(t, false)
	ctx := context.Background()
	ns, err := r.cell.Safely(ctx, func(context.Context, time.Time) ([]ask.WorkNotice, error) {
		panic("a part of the tick broke")
	}, time.Now()) // wall clock ok: the part ignores it
	if err != nil || ns != nil {
		t.Fatalf("a panicking part: %v %v", ns, err)
	}
	n := 0
	for _, a := range got.got {
		if a.Kind == "tick_panic" && a.Severity == "sev2" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("alerts: %+v", got.got)
	}
	rows, _ := r.cell.Audit.Store.Range(ctx, 1, 1<<20)
	found := false
	for _, x := range rows {
		found = found || x.State == "panic_recovered"
	}
	if !found {
		t.Fatal("the panic wasn't audited")
	}
	want := errors.New("a part's error")
	if _, err := r.cell.Safely(ctx, func(context.Context, time.Time) ([]ask.WorkNotice, error) { return nil, want }, time.Now()); !errors.Is(err, want) { // wall clock ok: ignored
		t.Fatalf("an error was swallowed: %v", err)
	}
}
