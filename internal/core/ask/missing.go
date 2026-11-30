package ask

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/tenancy"
)

// What the staff had nothing to go on (sb-agents(7), Proven, and what's missing; SB-8205).
// Code counts, per role and duty and month, the acts an agent proposed with nothing to rely
// on (LAW-43), the acts held because a source they relied on is stale (SB-7904), and the
// questions an agent asked a person mid-run (SB-7205). A duty with MinMissing of them in a
// month asks its role's holder once to write it down, with the questions asked. The counts
// are of roles and duties, never of a person (LAW-44).

// MinMissing is how many times in a month a duty must hit the wall before its holder is asked.
const MinMissing = 3

// OtherWork is the duty of an item no responsibility of its role names.
const OtherWork = "other work"

// The kinds of missing knowledge.
const (
	MissingHeld  = "held"  // an act relied on nothing
	MissingStale = "stale" // an act relied on a stale source
	MissingAsked = "asked" // the agent asked a person mid-run
)

// MissingEvent is one time an agent had nothing to go on, already placed on its role's duty.
type MissingEvent struct {
	Role, Duty, Kind string
	Question         string // the agent's question, for MissingAsked
}

// MissingLine is one duty of a role and how often its agents had nothing to go on.
type MissingLine struct {
	Space     string   `json:"space"`
	Role      string   `json:"role"`
	Duty      string   `json:"duty"`
	Held      int      `json:"held"`
	Stale     int      `json:"stale"`
	Asked     int      `json:"asked"`
	Total     int      `json:"total"`
	Questions []string `json:"questions"` // the agents' questions, at most MaxMissingQuestions
}

// MaxMissingQuestions is how many of a duty's questions are kept.
const MaxMissingQuestions = 5

// MissingList is GET /v1/spaces/NAME/missing.
type MissingList struct {
	Space  string        `json:"space"`
	Month  string        `json:"month"`
	Lines  []MissingLine `json:"lines"`
	Method string        `json:"method"`
}

// MissingMethod is how the list is worked out.
const MissingMethod = "per role and duty this month: acts proposed relying on no procedure, rule, precedent or decision (held), acts relying on a stale source (stale), and questions agents asked a person mid-run (asked); ranked by their total; never by person"

// MissingLines are evs counted by role and duty, most first. Pure, so LAW-44 tests it: two
// events of one role and duty are one line, whoever's work they came from.
func MissingLines(space string, evs []MissingEvent) []MissingLine {
	byKey := map[string]*MissingLine{}
	var keys []string
	for _, e := range evs {
		k := e.Role + "\x00" + e.Duty
		l := byKey[k]
		if l == nil {
			l = &MissingLine{Space: space, Role: e.Role, Duty: e.Duty, Questions: []string{}}
			byKey[k] = l
			keys = append(keys, k)
		}
		switch e.Kind {
		case MissingHeld:
			l.Held++
		case MissingStale:
			l.Stale++
		case MissingAsked:
			l.Asked++
			if q := firstLine(e.Question); q != "" && len(l.Questions) < MaxMissingQuestions && !contains(l.Questions, q) {
				l.Questions = append(l.Questions, q)
			}
		default:
			continue
		}
		l.Total++
	}
	out := make([]MissingLine, 0, len(keys))
	for _, k := range keys {
		if byKey[k].Total > 0 {
			out = append(out, *byKey[k])
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Total != out[j].Total {
			return out[i].Total > out[j].Total
		}
		return out[i].Role+out[i].Duty < out[j].Role+out[j].Duty
	})
	return out
}

// Missing is space name's list for this month, for its stewards.
func (x Stewards) Missing(ctx context.Context, s tenancy.Scope, name string) (MissingList, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return MissingList{}, err
	}
	now := x.Now().UTC()
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	lines, err := x.missing(ctx, name, from, from.AddDate(0, 1, 0))
	if err != nil {
		return MissingList{}, err
	}
	return MissingList{Space: name, Month: from.Format("2006-01"), Lines: lines, Method: MissingMethod}, nil
}

// missing are space name's lines between from and to.
func (x Stewards) missing(ctx context.Context, name string, from, to time.Time) ([]MissingLine, error) {
	if x.Work == nil {
		return []MissingLine{}, nil
	}
	items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, name)
	if err != nil {
		return nil, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return nil, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	in := func(t time.Time) bool { return !t.Before(from) && t.Before(to) }
	byID := map[string]WorkItem{}
	for _, w := range items {
		byID[w.ID] = w
	}
	duties := map[string][]CoverageLine{}
	dutyOf := func(w WorkItem) string {
		lines, ok := duties[w.Role]
		if !ok {
			if m, _, found, err := x.roleMeta(ctx, name, w.Role); err == nil && found {
				lines, _ = x.coverage(ctx, name, m)
			}
			duties[w.Role] = lines
		}
		for _, l := range lines {
			if l.Procedure != "" && w.Procedure != "" && x.procedureDoc(ctx, name, l.Procedure) == w.Procedure {
				return l.Text
			}
		}
		for _, l := range lines {
			for _, t := range l.Triggers {
				if _, cat, _ := strings.Cut(strings.ToLower(strings.TrimSpace(t)), ":"); cat != "" && strings.EqualFold(cat, w.Category) {
					return l.Text
				}
			}
		}
		return OtherWork
	}
	var evs []MissingEvent
	for _, a := range acts {
		w, ok := byID[a.Work]
		if !ok || a.Space != name || !in(a.At) || w.Role == "" {
			continue
		}
		switch {
		case len(a.ReliedOn) == 0:
			evs = append(evs, MissingEvent{Role: w.Role, Duty: dutyOf(w), Kind: MissingHeld})
		case staleIn(a.ReliedOn) && a.State == ActProposed:
			evs = append(evs, MissingEvent{Role: w.Role, Duty: dutyOf(w), Kind: MissingStale})
		}
	}
	for _, w := range items {
		if w.Role == "" {
			continue
		}
		for _, q := range w.Answered {
			if in(q.At) {
				evs = append(evs, MissingEvent{Role: w.Role, Duty: dutyOf(w), Kind: MissingAsked, Question: q.Question})
			}
		}
		if w.Question != nil && in(w.Question.At) {
			evs = append(evs, MissingEvent{Role: w.Role, Duty: dutyOf(w), Kind: MissingAsked, Question: w.Question.Text})
		}
	}
	return MissingLines(name, evs), nil
}

// MissingNotices are the business tick's part for missing knowledge (SB-8205): on the
// month's first days, each duty that hit the wall MinMissing times last month asks its
// role's active holders once to write it down.
func (x Stewards) MissingNotices(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	if now.UTC().Day() > 3 || x.Work == nil {
		return nil, nil
	}
	to := time.Date(now.UTC().Year(), now.UTC().Month(), 1, 0, 0, 0, 0, time.UTC)
	from := to.AddDate(0, -1, 0)
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	var out []WorkNotice
	for _, name := range names {
		lines, err := x.missing(ctx, name, from, to)
		if err != nil {
			return nil, err
		}
		for _, l := range lines {
			if l.Total < MinMissing {
				continue
			}
			m, _, found, err := x.roleMeta(ctx, name, l.Role)
			if err != nil || !found {
				continue
			}
			active, _, err := x.activeHolders(ctx, m.Holders)
			if err != nil {
				return nil, err
			}
			users := x.usersOf(ctx, active)
			if len(users) == 0 {
				continue
			}
			text := fmt.Sprintf("Agents working for your role %s in %s had nothing to go on for \"%s\" %d times in %s (%d acts relying on nothing, %d on a stale source, %d questions to a person). Writing down how it is done lets them cite it.",
				l.Role, name, l.Duty, l.Total, from.Format("2006-01"), l.Held, l.Stale, l.Asked)
			if len(l.Questions) > 0 {
				text += " They asked: " + strings.Join(l.Questions, " / ")
			}
			out = append(out, WorkNotice{To: users, Key: "missing/" + from.Format("2006-01") + "/" + name + "/" + l.Role + "/" + hashOf(l.Duty)[:12], Text: text})
		}
	}
	return out, nil
}
