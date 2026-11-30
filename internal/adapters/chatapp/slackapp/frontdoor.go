package slackapp

import (
	"context"
	"errors"
	"strings"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/tenancy"
)

// The front door in chat (sb-agents(7), Agents that know the company; SB-8103): a direct
// message that starts with "request:" goes through the cell's front door as its sender,
// exactly as POST /v1/requests does, and the reply says which role in which space took it,
// whose stewards got it, or which roles could; choosing among them is done in the web app.

// Door is the front door; ask.Stewards is one.
type Door interface {
	FrontDoor(ctx context.Context, s tenancy.Scope, req ask.DoorRequest) (ask.DoorResponse, error)
}

// The front door's replies.
const (
	MsgDoorDirect = "Send a request in a direct message to the brain."
	MsgDoorDown   = "The front door can't take requests right now. Try again later."
)

// DoorText is a message's request, without its "request:".
func DoorText(text string) (string, bool) { return ask.DoorText(text) }

// SendRequest is chatUser's request through the front door from channel, and the reply.
func (a *App) SendRequest(ctx context.Context, chatUser, channel, text string) string {
	if !direct(channel) && !strings.Contains(channel, "__") { // Slack's directmessage, Mattermost's a__b
		return MsgDoorDirect
	}
	if a.Door == nil {
		return MsgDoorDown
	}
	s, err := a.Scope(ctx, chatUser)
	if err != nil {
		return MsgNoMatch
	}
	r, err := a.Door.FrontDoor(ctx, s, ask.DoorRequest{Text: text})
	switch {
	case errors.Is(err, ask.ErrInvalid):
		return ErrText(err)
	case err != nil:
		return MsgDoorDown
	}
	return ask.DoorReply(r)
}
