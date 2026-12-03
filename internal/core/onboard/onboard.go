// Package onboard is what teaches Second Brain inside the product (sb-ask(3), Getting
// started; SB-9401, SB-9402, SB-9407): a person's first-run guide, their getting-started
// checklist, and what's new for them. Progress is what the person did, never a click on
// Next: each step and item is ticked from evidence the cell already keeps.
package onboard

import (
	"errors"
	"sort"
	"time"
)

// The guide's three steps, in order (SB-9401).
const (
	StepAsk   = "ask"   // asked a question
	StepCheck = "check" // opened a cite's passage
	StepKeep  = "keep"  // saved an answer
)

// Steps are the guide's steps in order.
var Steps = []string{StepAsk, StepCheck, StepKeep}

// Marks are things a person did that no other store records, set by the endpoint where
// they happened (SB-9402).
const (
	MarkNotifications = "notifications" // saved their notification settings
	MarkReview        = "review"        // opened a review queue
	MarkSource        = "source"        // opened a source from an answer
	MarkAITool        = "ai-tool"       // connected an AI tool over MCP
)

var marks = map[string]bool{StepAsk: true, StepCheck: true, StepKeep: true, MarkNotifications: true, MarkReview: true, MarkSource: true, MarkAITool: true}

// State is a person's onboarding state, kept in their preferences (notify.Prefs.Onboard).
type State struct {
	// Done are the guide steps and marks the person has done, sorted, each once.
	Done []string `json:"done,omitempty"`
	// SkippedAt ends the guide for good; Restart clears it.
	SkippedAt *time.Time `json:"skipped_at,omitempty"`
	// Hidden hides the getting-started checklist.
	Hidden bool `json:"hidden,omitempty"`
	// News is the newest what's-new entry the person has seen, "" for none.
	News string `json:"news,omitempty"`
}

// ErrMark is a step or mark that isn't one.
var ErrMark = errors.New("onboard: EINVAL not a guide step or mark")

// Has says whether the person has done step or mark m.
func (s State) Has(m string) bool {
	for _, d := range s.Done {
		if d == m {
			return true
		}
	}
	return false
}

// Mark records that the person did m.
func (s State) Mark(m string) (State, error) {
	if !marks[m] {
		return s, ErrMark
	}
	if s.Has(m) {
		return s, nil
	}
	s.Done = append(append([]string(nil), s.Done...), m)
	sort.Strings(s.Done)
	return s, nil
}

// Skip ends the guide for good, at now.
func (s State) Skip(now time.Time) State {
	at := now.UTC()
	s.SkippedAt = &at
	return s
}

// Restart shows the guide again from its first step not done: only Restart the guide in
// Help does this.
func (s State) Restart() State {
	s.SkippedAt = nil
	var keep []string
	for _, d := range s.Done {
		if d != StepAsk && d != StepCheck && d != StepKeep {
			keep = append(keep, d)
		}
	}
	s.Done = keep
	return s
}

// Guide is what the web shows: the next step, or none once done or skipped.
type Guide struct {
	Show bool     `json:"show"`
	Next string   `json:"next,omitempty"`
	Done []string `json:"done"`
}

// GuideOf is the guide for a person with state s who, by the cell's own records, has asked
// (asked) and saved an answer (saved).
func GuideOf(s State, asked, saved bool) Guide {
	g := Guide{Done: []string{}}
	did := map[string]bool{StepAsk: asked || s.Has(StepAsk), StepCheck: s.Has(StepCheck), StepKeep: saved || s.Has(StepKeep)}
	for _, st := range Steps {
		if did[st] {
			g.Done = append(g.Done, st)
		} else if g.Next == "" {
			g.Next = st
		}
	}
	g.Show = s.SkippedAt == nil && g.Next != ""
	return g
}
