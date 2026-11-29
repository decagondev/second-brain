package slackapp

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

type issues struct {
	raised []string // space: text
	fail   error
}

func (f *issues) RaiseIssue(_ context.Context, _ tenancy.Scope, name, text string, _ []string) (ask.StewardQuestion, error) {
	if f.fail != nil {
		return ask.StewardQuestion{}, f.fail
	}
	f.raised = append(f.raised, name+": "+text)
	return ask.StewardQuestion{ID: "qs_1"}, nil
}

// SB-6902: /issue in a space's channel raises an issue there, for a member only; outside a
// space's channel it says where issues go; nothing is asked of the model.
func TestIssueCommandRaisesAnIssueInTheChannelsSpace(t *testing.T) {
	for _, tc := range []struct{ command, text, want string }{
		{"/issue", "The dock scanner jams", ""},
		{"/ask", "/issue The dock scanner jams", ""},
	} {
		if got, ok := IssueText(tc.command, tc.text); !ok || got != "The dock scanner jams" {
			t.Fatalf("%q %q: %q %v", tc.command, tc.text, got, ok)
		}
	}
	if _, ok := IssueText("/ask", "/issues are bad"); ok {
		t.Fatal("a question that starts with /issues isn't an issue")
	}
	st := &fakeSpaces{}
	_ = st.PutSpace(context.Background(), ports.Space{ID: "spc_ops", Tenant: tenant, Name: "ops", Members: []string{"group:staff"}, Channels: []string{"#ops"}})
	ag := &agent{}
	a, _ := newApp(directory, ag)
	a.Spaces = st
	is := &issues{}
	a.Issues = is
	reply := func(channel, text string) string {
		form := command("UALICE", text)
		form.Set("command", "/issue")
		form.Set("channel_name", channel)
		w := send(a, "/chat/slack/commands", form, now, "")
		var m Message
		_ = json.Unmarshal(w.Body.Bytes(), &m)
		return m.Text
	}
	if got := reply("ops", "The dock scanner jams"); got != "Raised on ops's issues list. Its stewards will rank it." || len(is.raised) != 1 || is.raised[0] != "ops: The dock scanner jams" {
		t.Fatalf("%q %v", got, is.raised)
	}
	if got := reply("general", "x"); got != MsgIssueNoSpace {
		t.Fatal(got)
	}
	if got := reply("ops", ""); got != MsgIssueUsage {
		t.Fatal(got)
	}
	a.Groups = func(context.Context, string, string) ([]string, error) { return []string{"other"}, nil }
	if got := reply("ops", "x"); got != MsgNotMember || len(is.raised) != 1 {
		t.Fatalf("a non-member raised one: %q", got)
	}
	a.Groups = func(context.Context, string, string) ([]string, error) { return []string{"staff"}, nil }
	is.fail = errors.New("down")
	if got := reply("ops", "x"); got != MsgIssueDown {
		t.Fatal(got)
	}
	if len(ag.asked) != 0 {
		t.Fatalf("the model was asked: %v", ag.asked)
	}
}
