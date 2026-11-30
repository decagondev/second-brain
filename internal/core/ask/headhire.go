package ask

import (
	"context"
	"fmt"
	"time"
)

// Heads are hired too (sb-agents(7), Job agents; SB-7801): a head on a role goes through the
// same hiring as a job agent (SB-7504). Heads that were working before hiring applied to
// them keep working for HeadGraceDays from the first business tick that saw them, while
// their space's stewards are told once to propose the hire; after that an unhired head
// stops at its next step and its open items go to its role's holder.

// The head window.
const (
	// HireGrace is the state of the cell's one record of the window for unhired heads.
	HireGrace = "grace"
	// HeadGraceDays is how long heads keep working unhired.
	HeadGraceDays = 30
	// HeadGraceID is the id of that record.
	HeadGraceID = "hi_head_grace"
)

// headGrace is the cell's window for unhired heads, nil before a business tick has opened it.
func (x Stewards) headGrace(ctx context.Context) (*Hire, error) {
	hs, err := x.hires(ctx)
	if err != nil {
		return nil, err
	}
	for i := range hs {
		if hs[i].ID == HeadGraceID {
			return &hs[i], nil
		}
	}
	return nil, nil
}

// headGraceOver says whether the window for unhired heads has ended; it hasn't before it
// was opened, so a cell that has just been updated keeps its heads working.
func (x Stewards) headGraceOver(ctx context.Context) (bool, error) {
	g, err := x.headGrace(ctx)
	if err != nil || g == nil {
		return false, err
	}
	return x.Now().UTC().Format(time.DateOnly) > g.Probation, nil
}

// HireHeads is the business tick's part for heads (SB-7801): it opens the window once, tells
// each space's stewards once about every unhired head while it lasts, and, once it is over,
// tells them once that the head stopped. SweepWork hands the stopped heads' items over.
func (x Stewards) HireHeads(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	if x.Work == nil {
		return nil, nil
	}
	g, err := x.headGrace(ctx)
	if err != nil {
		return nil, err
	}
	if g == nil {
		g = &Hire{ID: HeadGraceID, Tenant: x.Agent.Tenant, State: HireGrace, By: "release", At: now.UTC(),
			Probation: now.UTC().AddDate(0, 0, HeadGraceDays).Format(time.DateOnly)}
		if err := x.auditHire(ctx, "system", *g, "head_grace"); err != nil {
			return nil, err
		}
		if err := x.Work.PutHire(ctx, *g); err != nil {
			return nil, fmt.Errorf("%w: hires: %v", ErrUnavailable, err)
		}
	}
	over := now.UTC().Format(time.DateOnly) > g.Probation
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
		for _, r := range cand {
			m, ok := ParseRole(r.c.Text, r.c.SourceID)
			if !ok || !IsHead(m.Agent) {
				continue
			}
			hi, err := x.hiredFor(ctx, name, m.Name, m.Agent)
			if err != nil {
				return nil, err
			}
			if hi != nil {
				continue
			}
			to := x.usersOf(ctx, x.stewardEmails(ctx, name))
			if len(to) == 0 {
				continue
			}
			if over {
				out = append(out, WorkNotice{To: to, Key: "head-unhired/" + name + "/" + m.Name + "/" + g.Probation,
					Text: fmt.Sprintf("%s on the role %s in %s stopped: no one hired it. Its open items went to the role's holder. Propose its hire to start it again.", m.Agent, m.Name, name)})
				continue
			}
			out = append(out, WorkNotice{To: to, Key: "head-hire/" + name + "/" + m.Name + "/" + g.Probation,
				Text: fmt.Sprintf("%s on the role %s in %s isn't hired yet. It keeps working until %s; propose its hire (POST /v1/spaces/%s/roles/%s/hire) before then.", m.Agent, m.Name, name, g.Probation, name, m.Name)})
		}
	}
	return out, nil
}

// handToHolder moves an item whose head stopped unhired to its role's active holders
// (SB-7801); with none, to the space's stewards as any stopped head's item.
func (x Stewards) handToHolder(ctx context.Context, w *WorkItem, why string) error {
	m, _, found, err := x.roleMeta(ctx, w.Space, w.Role)
	if err != nil {
		return err
	}
	var to []string
	if found {
		if to, _, err = x.activeHolders(ctx, m.Holders); err != nil {
			return err
		}
	}
	if len(to) == 0 {
		return x.stopHead(ctx, w, why)
	}
	w.Stopped, w.State = why, WorkWaiting
	w.Question = &HeadQuestion{Text: "The head stopped (" + why + "): take this over or discard it.", Why: "head_stopped", At: x.Now().UTC()}
	w.WaitsOn = to
	return x.putWork(ctx, w)
}
