package ask

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"example.com/second-brain/internal/core/ports"
)

// The write tools the cell does itself (sb-agents(7), The first things agents may do;
// SB-7405): a reply to an internal request as a note, and a procedure step ticked or
// assigned. Each acts as the head's person, on the cell's own records, once per act, and can
// be undone. The vendors' tools (tickets, chat, calendar, mail) are adapters (ports.ActTool).
// Only the tool bus calls any of them (toolbus.Bus.RunOwn, UndoOwn).

// InternalTools are the cell's own write tools.
func (x Stewards) InternalTools() map[string]ports.ActTool {
	return map[string]ports.ActTool{
		"note-reply":  noteReply{x},
		"step-tick":   stepTool{x, false},
		"step-assign": stepTool{x, true},
	}
}

type noteReply struct{ x Stewards }

// Act answers the request a.Target with the act's text and cites, as the person: only a request
// nobody has answered, in the act's space.
func (t noteReply) Act(ctx context.Context, a ports.ToolAct) (string, error) {
	var p struct {
		Text  string   `json:"text"`
		Cites []string `json:"cites"`
	}
	if err := json.Unmarshal(a.Payload, &p); err != nil || strings.TrimSpace(p.Text) == "" {
		return "", errors.New("note-reply takes text")
	}
	now := t.x.Now().UTC()
	q, err := t.x.Store.UpdateStewardQuestion(ctx, t.x.Agent.Tenant, a.Target, func(q *StewardQuestion) error {
		if q.Space != SpaceKey(a.Space) || q.Request == nil {
			return fmt.Errorf("%w: not a request of %s", ErrInvalid, a.Space)
		}
		if q.Reply != nil {
			return fmt.Errorf("%w: it is answered", ErrInvalid)
		}
		q.Reply = &StewardReply{By: a.User, Text: p.Text, Cites: p.Cites, At: now}
		return nil
	})
	if err != nil {
		return "", err
	}
	return "reply:" + q.ID, nil
}

// Undo takes the reply back while it is still the act's.
func (t noteReply) Undo(ctx context.Context, a ports.ToolAct, _ string) (string, error) {
	_, err := t.x.Store.UpdateStewardQuestion(ctx, t.x.Agent.Tenant, a.Target, func(q *StewardQuestion) error {
		if q.Reply == nil || q.Reply.By != a.User || q.Reply.Note != "" {
			return fmt.Errorf("%w: the reply has changed or was published", ErrInvalid)
		}
		q.Reply = nil
		return nil
	})
	if err != nil {
		return "", err
	}
	return "unreplied:" + a.Target, nil
}

type stepTool struct {
	x      Stewards
	assign bool
}

// Act ticks, or assigns to payload's to, the procedure step a.Target: one of the person's own.
func (t stepTool) Act(ctx context.Context, a ports.ToolAct) (string, error) {
	if t.x.Actions == nil {
		return "", errors.New("no action items here")
	}
	act, found, err := t.x.Actions.GetAction(ctx, t.x.Agent.Tenant, a.Target)
	if err != nil {
		return "", err
	}
	if !found || act.Run == "" || act.User != a.User || act.Space != a.Space {
		return "", fmt.Errorf("%w: not a step of the person's in %s", ErrInvalid, a.Space)
	}
	if !t.assign {
		if act.DoneAt != nil {
			return "", fmt.Errorf("%w: the step is done", ErrInvalid)
		}
		now := t.x.Now().UTC()
		act.DoneAt = &now
		if err := t.x.Actions.PutAction(ctx, act); err != nil {
			return "", err
		}
		return "ticked:" + act.ID, nil
	}
	var p struct {
		To string `json:"to"`
	}
	if err := json.Unmarshal(a.Payload, &p); err != nil || !strings.Contains(p.To, "@") || t.x.Owner == nil {
		return "", errors.New("step-assign takes to, an email")
	}
	user, ok, err := t.x.Owner(ctx, strings.ToLower(p.To))
	if err != nil || !ok {
		return "", fmt.Errorf("%w: %s is no one active person", ErrInvalid, p.To)
	}
	prev := act.Email
	act.Owner, act.Email, act.User = strings.ToLower(p.To), strings.ToLower(p.To), user
	if err := t.x.Actions.PutAction(ctx, act); err != nil {
		return "", err
	}
	return "assigned:" + act.ID + ":" + prev, nil
}

// Undo unticks the step, or gives it back to whom it was assigned from.
func (t stepTool) Undo(ctx context.Context, a ports.ToolAct, receipt string) (string, error) {
	act, found, err := t.x.Actions.GetAction(ctx, t.x.Agent.Tenant, a.Target)
	if err != nil || !found {
		return "", fmt.Errorf("%w: no such step", ErrInvalid)
	}
	if !t.assign {
		act.DoneAt = nil
		return "unticked:" + act.ID, t.x.Actions.PutAction(ctx, act)
	}
	parts := strings.SplitN(receipt, ":", 3)
	if len(parts) != 3 || t.x.Owner == nil {
		return "", fmt.Errorf("%w: the receipt doesn't say whose it was", ErrInvalid)
	}
	user, ok, err := t.x.Owner(ctx, parts[2])
	if err != nil || !ok {
		return "", fmt.Errorf("%w: %s is no one active person", ErrInvalid, parts[2])
	}
	act.Owner, act.Email, act.User = parts[2], parts[2], user
	return "unassigned:" + act.ID, t.x.Actions.PutAction(ctx, act)
}
