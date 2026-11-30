package ask

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// Holders publish their own duties (sb-spaces(7), Notes; SB-8107): the procedure drafted for
// an undocumented duty of a role (SB-7802) may be replied to and published by the holder it
// was drafted for, as a steward would, even when they aren't one. Only that draft: its front
// matter says type: procedure and names them as owner. Every other note stays a steward's.
// The procedure's gate still runs before any agent uses it (SB-7207), and the space's
// stewards are told once, in their queue, so they can retire it (SB-2801).

// stewardFor is stewardship of space name for question id: a steward's, or the holder's its
// duty draft is for, whose own user then counts as a steward of it alone.
func (x Stewards) stewardFor(ctx context.Context, s tenancy.Scope, name, id string) ([]string, string, bool, error) {
	stewards, label, err := x.steward(ctx, s, name)
	if err == nil || !errors.Is(err, ErrNotSteward) {
		return stewards, label, false, err
	}
	q, qerr := x.question(ctx, name, id)
	if qerr != nil || !x.dutyHolderOf(ctx, s, q) {
		return nil, "", false, err
	}
	stewards, label, ok := x.Facts(SpaceKey(name))
	if !ok {
		return nil, "", false, err
	}
	return append(append([]string{}, stewards...), "user:"+s.User()), label, true, nil
}

// dutyHolderOf says whether q is a duty's procedure draft whose owner is one of s's emails.
func (x Stewards) dutyHolderOf(ctx context.Context, s tenancy.Scope, q StewardQuestion) bool {
	owner := DutyOwner(q)
	return owner != "" && x.emailSet(ctx, s.User())[owner]
}

// DutyOwner is the owner a duty's open procedure draft names (type: procedure), or "".
func DutyOwner(q StewardQuestion) string {
	if q.Thread == nil || q.Thread.Kind != DraftProcedure || q.Thread.Discarded {
		return ""
	}
	typed, owner := false, ""
	for _, f := range q.Thread.Front {
		k, v, _ := strings.Cut(f, ":")
		switch strings.TrimSpace(strings.ToLower(k)) {
		case "type":
			typed = strings.EqualFold(strings.TrimSpace(v), RecordProcedure)
		case "owner":
			owner = strings.ToLower(strings.TrimSpace(v))
		}
	}
	if !typed {
		return ""
	}
	return owner
}

// DutyPublishedQuestion opens the stewards' notice of a holder's published duty.
const DutyPublishedQuestion = "A role's holder published a procedure for their own duty"

// tellDutyPublished puts one notice in space name's queue that owner published title.
func (x Stewards) tellDutyPublished(ctx context.Context, name, owner, title, receipt string) error {
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: SpaceKey(name), At: x.Now().UTC(),
		Question: firstLine(DutyPublishedQuestion + ": " + title),
		Thread: &SavedThread{Kind: DraftDutyPublished, Text: owner + " published \"" + title + "\" (" + receipt + ") as the procedure of a duty of their own role. " +
			"Its gate runs before any agent uses it. Retire it from the space if it shouldn't stand."}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: RuleAsker, Kind: "access", Subject: sq.ID, State: "offered",
		Reason: "a holder published their own duty's procedure", Space: name}); err != nil {
		return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
		return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	return nil
}

// DraftDutyPublished is the stewards' notice of a holder's published duty (SB-8107).
const DraftDutyPublished = "duty-published"
