package slackapp

import (
	"context"
	"errors"
	"strings"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/tenancy"
)

// /issue in chat (sb-ask(3), The chat app; SB-6902): /issue TEXT in a space's channel raises
// an issue on that space's list, as Raise an issue on its home does. Slack and Mattermost
// send it as its own slash command; in Teams, a message that starts with /issue does the
// same. Only the issue's text is kept, never the channel's messages.

// Issues raises an issue in a space; ask.Stewards is one.
type Issues interface {
	RaiseIssue(ctx context.Context, s tenancy.Scope, name, text string, cites []string) (ask.StewardQuestion, error)
}

// Replies /issue gives.
const (
	MsgIssueUsage   = "Raise an issue: /issue The dock scanner jams every morning"
	MsgIssueRaised  = "Raised on %s's issues list. Its stewards will rank it."
	MsgIssueNoSpace = "Issues are raised in a space's channel, and this channel isn't one."
	MsgIssueDown    = "The issue couldn't be raised just now. Try again in a minute."
)

// IssueText is the issue's text when a command is /issue, or a message starts with /issue.
func IssueText(command, text string) (string, bool) {
	text = strings.TrimSpace(text)
	if strings.EqualFold(strings.TrimSpace(command), "/issue") {
		return text, true
	}
	if rest, ok := cutFold(text, "/issue"); ok && (rest == "" || rest[0] == ' ') {
		return strings.TrimSpace(rest), true
	}
	return "", false
}

func cutFold(s, prefix string) (string, bool) {
	if len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
		return s[len(prefix):], true
	}
	return s, false
}

// SpaceOf is the space whose channels list channel, "" for none.
func (a *App) SpaceOf(ctx context.Context, channel string) (string, error) {
	if a.Spaces == nil || channel == "" || channel == "directmessage" || channel == "privategroup" {
		return "", nil
	}
	all, err := a.Spaces.Spaces(ctx, a.Tenant)
	if err != nil {
		return "", err
	}
	for _, sp := range all {
		for _, ch := range sp.Channels {
			if ch == "#"+channel {
				return sp.Name, nil
			}
		}
	}
	return "", nil
}

// RaiseIssue raises text as chatUser on the issues list of the space channel belongs to,
// and is the reply to show them.
func (a *App) RaiseIssue(ctx context.Context, chatUser, channel, text string) string {
	if text == "" {
		return MsgIssueUsage
	}
	if a.Issues == nil {
		return MsgIssueDown
	}
	s, err := a.Scope(ctx, chatUser)
	if err != nil {
		return MsgNoMatch
	}
	name, err := a.SpaceOf(ctx, channel)
	if err != nil {
		return MsgSpacesDown
	}
	if name == "" {
		return MsgIssueNoSpace
	}
	if _, msg := a.InSpace(ctx, s, channel); msg != "" {
		return msg
	}
	if _, err := a.Issues.RaiseIssue(ctx, s, name, text, nil); err != nil {
		if errors.Is(err, ask.ErrInvalid) {
			return ErrText(err)
		}
		return MsgIssueDown
	}
	return strings.Replace(MsgIssueRaised, "%s", name, 1)
}
