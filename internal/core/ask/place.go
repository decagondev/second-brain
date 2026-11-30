package ask

import (
	"context"
	"fmt"
	"strings"
)

// Acts in cells with barriers (sb-agents(7), Agents that act; SB-7601): every act's target is
// placed by code in the space it lives in, from the target's own record: a request by its
// question, a procedure step by its action item, a chat post by the space whose manifest
// lists its channel, and a vendor's ticket, calendar hold, note, document or mail by the space
// whose work it is. The tool bus then authorises the act against that space as its person, so
// an act across an information barrier is refused (LAW-22), and a target that can't be placed
// is refused too.

// ErrUnplaced is an act whose target can't be placed: it never runs.
var ErrUnplaced = fmt.Errorf("%w: the act's target can't be placed", ErrInvalid)

// placeAct is the space tool's target lives in, for an act of item space.
func (x Stewards) placeAct(ctx context.Context, tool, target, space string) (string, error) {
	switch tool {
	case "note-reply":
		qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(space))
		if err != nil {
			return "", fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		for _, q := range qs {
			if q.ID == target {
				return strings.TrimPrefix(q.Space, "spc_"), nil
			}
		}
		return "", fmt.Errorf("%w: no request %s in %s", ErrUnplaced, target, space)
	case "step-tick", "step-assign":
		if x.Actions == nil {
			return "", ErrUnplaced
		}
		act, found, err := x.Actions.GetAction(ctx, x.Agent.Tenant, target)
		if err != nil {
			return "", fmt.Errorf("%w: actions: %v", ErrUnavailable, err)
		}
		if !found || act.Space == "" {
			return "", fmt.Errorf("%w: no step %s", ErrUnplaced, target)
		}
		return act.Space, nil
	case "chat-post":
		if x.ChannelSpace != nil {
			if sp, ok := x.ChannelSpace(target); ok {
				return sp, nil
			}
		}
	}
	return space, nil
}
