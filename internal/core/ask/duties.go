package ask

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Undocumented duties (sb-agents(7), Job agents; SB-7802): each Monday, a responsibility of
// a role that nothing says how to do (a gap in its coverage, SB-7502) gets a procedure
// drafted by the sop-steps agent as the role's one active holder, from what the space has
// written down, in the space's queue where only that holder sees it until they publish it
// as a procedure. It is drafted once; a discarded one isn't drafted again for
// DutyQuietDays. Nothing changes until the holder publishes it and names it on the role.

// DraftProcedure is a procedure drafted for a role's holder, published as type: procedure.
const DraftProcedure = "procedure"

// DutyQuietDays is how long a discarded duty proposal stays quiet.
const DutyQuietDays = 90

// DutyTitle is the queue title of a duty's proposal, which is also how it is found again.
func DutyTitle(role, duty string) string {
	return firstLine("Procedure for " + role + ": " + duty)
}

var dutyNameRe = regexp.MustCompile(`[^a-z0-9]+`)

// dutyName is the procedure name a duty's draft publishes with.
func dutyName(role, duty string) string {
	n := strings.Trim(dutyNameRe.ReplaceAllString(strings.ToLower(role+"-"+duty), "-"), "-")
	if len(n) > 40 {
		n = strings.Trim(n[:40], "-")
	}
	return n
}

// ProposeDuties is the Monday part for undocumented duties (SB-7802).
func (x Stewards) ProposeDuties(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	zone := x.Zone
	if zone == nil {
		zone = time.UTC
	}
	if now.In(zone).Weekday() != time.Monday || x.Work == nil || x.Rescope == nil || x.Owner == nil {
		return nil, nil
	}
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	var out []WorkNotice
	for _, name := range names {
		cand, err := x.candidates(ctx, []string{name}, RecordRole)
		if err != nil {
			return nil, err
		}
		var queue []StewardQuestion
		queued := false
		for _, r := range cand {
			m, ok := ParseRole(r.c.Text, r.c.SourceID)
			if !ok {
				continue
			}
			lines, err := x.coverage(ctx, name, m)
			if err != nil {
				return nil, err
			}
			active, _, err := x.activeHolders(ctx, m.Holders)
			if err != nil {
				return nil, err
			}
			if len(active) != 1 {
				continue // one person to draft it for, or no one
			}
			for _, l := range lines {
				if !l.Gap {
					continue
				}
				if !queued {
					if queue, err = x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name)); err != nil {
						return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
					}
					queued = true
				}
				title := DutyTitle(m.Name, l.Text)
				if dutyProposed(queue, title, now) {
					continue
				}
				user, ok, err := x.Owner(ctx, active[0])
				if err != nil || !ok {
					continue
				}
				hctx, hs, err := x.Rescope(ctx, user, SpaceKey(name), false)
				if err != nil {
					continue
				}
				ask := Request{Agent: "sop-steps", Question: "Write the steps of a procedure for this responsibility of the " + m.Name + " role, from how it has been done here: " + l.Text}
				q, err := x.AgentDraft(hctx, hs, DraftProcedure, title, ask)
				if errors.Is(err, ErrInvalid) {
					ask.Agent = "" // the space doesn't use sop-steps (or it found nothing): the ask agent tries
					q, err = x.AgentDraft(hctx, hs, DraftProcedure, title, ask)
				}
				if errors.Is(err, ErrInvalid) || errors.Is(err, ErrKilled) {
					continue // nothing written down to draft it from, or the agent is stopped
				}
				if err != nil {
					return nil, err
				}
				front := []string{"type: procedure", "name: " + dutyName(m.Name, l.Text), "owner: " + active[0]}
				if q, err = x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, q.ID, func(sq *StewardQuestion) error {
					sq.Thread.Front = front
					return nil
				}); err != nil {
					return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
				}
				queue = append(queue, q)
				out = append(out, WorkNotice{To: []string{user}, Key: "duty/" + q.ID,
					Text: "\"" + firstLine(l.Text) + "\" in your role " + m.Name + " (" + name + ") has nothing written down on how it is done: a procedure is drafted for you to edit and publish, or discard."})
			}
		}
	}
	return out, nil
}

// dutyProposed says whether a duty's proposal is in the queue: open, or discarded within
// DutyQuietDays.
func dutyProposed(queue []StewardQuestion, title string, now time.Time) bool {
	for _, q := range queue {
		if q.Thread == nil || q.Thread.Kind != DraftProcedure || q.Question != title {
			continue
		}
		if !q.Thread.Discarded || now.Sub(q.At) < DutyQuietDays*24*time.Hour {
			return true
		}
	}
	return false
}
