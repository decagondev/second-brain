package ask_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/ports"
)

// stopper cancels its ask the moment the model is called, as an asker pressing Stop would.
type stopper struct{ cancel context.CancelFunc }

func (m stopper) Complete(ctx context.Context, _ ports.ModelRequest) (ports.ModelResponse, error) {
	m.cancel()
	<-ctx.Done()
	return ports.ModelResponse{}, ctx.Err()
}

// SB-6401, SB-6402, SB-6404, SB-6406: an ask reports its steps in order; the sources step
// holds only what every check allowed; no step holds the answer; a question that is a
// document's title shows that document first; the trace keeps each part's time. Stop
// cancels the model call, keeps the trace as stopped with no claims, and returns ErrStopped.
func TestStepsSourcesAndStop(t *testing.T) {
	ctx := context.Background()
	m := &model{reply: `{"claims":[{"text":"The limit is 500.","cites":["C1"]}]}`}
	a, _ := setup(t, m)
	ix := a.Index.(index)
	for i := range ix {
		ix[i].Title = map[string]string{"refunds": "Refund limit policy", "salaries": "Salaries"}[ix[i].SourceID]
	}
	alice := scope(t, "alice")
	var steps []ask.Step
	resp, err := a.Ask(ask.WithProgress(ctx, func(s ask.Step) { steps = append(steps, s) }), alice, ask.Request{Question: "refund limit"})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range steps {
		names = append(names, s.Step)
		b, _ := json.Marshal(s)
		if strings.Contains(string(b), "The limit is 500") || strings.Contains(string(b), "claims") {
			t.Fatalf("a step carried the answer: %s", b)
		}
		for _, c := range append(s.Sources, func() []ask.SourceCard {
			if s.Document != nil {
				return []ask.SourceCard{*s.Document}
			}
			return nil
		}()...) {
			if strings.Contains(c.Cite, "salaries") {
				t.Fatalf("a refused document was shown: %+v", c)
			}
		}
	}
	if got := strings.Join(names, ","); got != "searching,checking,sources,document,writing,checking_cites" {
		t.Fatalf("steps %s", got)
	}
	if resp.Document == nil || resp.Document.Title != "Refund limit policy" {
		t.Fatalf("document card %+v", resp.Document)
	}
	tr, _ := a.Trace(ctx, alice, resp.Trace)
	for _, part := range []string{ask.TimeSearch, ask.TimeCheck, ask.TimeModel, ask.TimeCiteCheck, ask.TimeCompose} {
		if _, ok := tr.Times[part]; !ok {
			t.Fatalf("no %s time: %v", part, tr.Times)
		}
	}
	if r, _ := a.Ask(ctx, alice, ask.Request{Question: "what is the refund limit for trains?"}); r.Document != nil {
		t.Fatal("a question with more than a title showed a card")
	}

	sctx, cancel := context.WithCancel(ctx)
	a.Model = stopper{cancel: cancel}
	if _, err := a.Ask(sctx, alice, ask.Request{Question: "refund limit"}); !errors.Is(err, ask.ErrStopped) {
		t.Fatalf("stop: %v", err)
	}
	stopped := 0
	for _, x := range a.Store.(*store).traces {
		if x.Stopped {
			stopped++
			if len(x.Response.Answer.Claims) != 0 {
				t.Fatal("a stopped answer kept claims")
			}
		}
	}
	if stopped != 1 {
		t.Fatalf("%d stopped traces", stopped)
	}
}
