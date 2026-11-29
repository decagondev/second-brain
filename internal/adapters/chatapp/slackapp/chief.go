package slackapp

import (
	"context"
	"errors"
	"strings"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/tenancy"
)

// Talk to the orchestrator in a DM (sb-ask(3), The orchestrator; SB-7303): a direct message
// that starts with @chief reaches chief-of-staff for the people who may use it. A question
// about work under way is answered by code; an instruction gives a plan and a link to the web
// app, where it runs only when they press Run: no plan runs from chat (LAW-15).

// Chief is the orchestrator; ask.Legwork is one.
type Chief interface {
	Talk(ctx context.Context, s tenancy.Scope, text string) (ask.TalkReply, error)
}

// The orchestrator's replies.
const (
	MsgChiefDirect = "Talk to the orchestrator in a direct message to the brain."
	MsgChiefNo     = "Only operators and the executive team use the orchestrator."
	MsgChiefDown   = "The orchestrator can't answer right now. Try again later."
)

// ChiefText is a message's text for the orchestrator, without its @chief.
func ChiefText(text string) (string, bool) { return ask.ChiefText(text) }

// TalkToChief is chatUser's message to the orchestrator in channel, and the reply to show
// them: the status lines, or the plan's lines and its link.
func (a *App) TalkToChief(ctx context.Context, chatUser, channel, text string) string {
	if !direct(channel) && !strings.Contains(channel, "__") { // Slack's directmessage, Mattermost's a__b
		return MsgChiefDirect
	}
	if a.Chief == nil {
		return MsgChiefDown
	}
	s, err := a.Scope(ctx, chatUser)
	if err != nil {
		return MsgNoMatch
	}
	r, err := a.Chief.Talk(ctx, s, text)
	switch {
	case errors.Is(err, ask.ErrNotOperator):
		return MsgChiefNo
	case errors.Is(err, ask.ErrInvalid):
		return ErrText(err)
	case err != nil:
		return MsgChiefDown
	}
	out := strings.Join(r.Lines, "\n")
	if r.Link != "" {
		out += "\nRun it in the web app: " + strings.TrimRight(a.Base, "/") + r.Link
	}
	return out
}
