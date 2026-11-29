package slackapp

import (
	"context"
	"strings"
	"testing"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/tenancy"
)

type fakeChief struct{ got string }

func (f *fakeChief) Talk(_ context.Context, _ tenancy.Scope, text string) (ask.TalkReply, error) {
	f.got = text
	if strings.Contains(text, "waiting") {
		return ask.TalkReply{Kind: "status", Lines: []string{"2 items wait on you.", "fin: Close (to accept)", "ops: Carriers (to accept)"}}, nil
	}
	return ask.TalkReply{Kind: "plan", Plan: "op_1", Link: "/?plan=op_1", Lines: []string{"A plan of 2 items is ready. Nothing runs until you press Run."}}, nil
}

// SB-7303: @chief in a direct message reaches the orchestrator; a plan comes back as a link,
// and nothing runs from the chat; outside a direct message it says where to talk to it.
func TestTalkToChiefInADirectMessage(t *testing.T) {
	if got, ok := ChiefText("@chief what's waiting on me?"); !ok || got != "what's waiting on me?" {
		t.Fatalf("%q %v", got, ok)
	}
	if _, ok := ChiefText("what's waiting on me?"); ok {
		t.Fatal("a plain question went to the orchestrator")
	}
	a, _ := newApp(directory, &agent{})
	f := &fakeChief{}
	a.Chief, a.Base = f, "https://acme.example"
	if got := a.TalkToChief(context.Background(), "UALICE", "general", "what's waiting on me?"); got != MsgChiefDirect {
		t.Fatalf("in a channel: %q", got)
	}
	if got := a.TalkToChief(context.Background(), "UALICE", "directmessage", "what's waiting on me?"); !strings.Contains(got, "2 items wait on you.") {
		t.Fatalf("status: %q", got)
	}
	if got := a.TalkToChief(context.Background(), "UALICE", "directmessage", "prepare the board pack"); !strings.HasSuffix(got, "Run it in the web app: https://acme.example/?plan=op_1") {
		t.Fatalf("plan: %q", got)
	}
}
