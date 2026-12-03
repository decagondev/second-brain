// Package announce is the built-in announcements for a rollout (sb-onboarding(7), Inviting
// people and announcing it; SB-9505): a pilot invitation, the company launch and office
// hours, filled in with the company's own spaces and starter questions. A send goes only to
// the count an admin confirmed, and each person gets each announcement once.
package announce

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Names of the built-in announcements, in the order a rollout uses them.
const (
	PilotInvite = "pilot-invite"
	Launch      = "launch"
	OfficeHours = "office-hours"
)

// Names are every announcement.
var Names = []string{PilotInvite, Launch, OfficeHours}

// MaxStarters is how many starter questions an announcement lists.
const MaxStarters = 3

// ErrUnknown is an announcement that isn't built in.
var ErrUnknown = errors.New("announce: no such announcement")

// ErrCount is a send whose confirmed count isn't the count to send to now.
var ErrCount = errors.New("announce: the confirmed count isn't the count to send to")

// Data fills an announcement in: the company, the cell's web address, the spaces the group
// can ask in and starter questions from them.
type Data struct {
	Company  string
	URL      string
	Spaces   []string
	Starters []string
}

// Message is a filled-in announcement.
type Message struct {
	Name    string `json:"name"`
	Subject string `json:"subject"`
	Text    string `json:"text"`
}

// Render fills in announcement name.
func Render(name string, d Data) (Message, error) {
	company := d.Company
	if company == "" {
		company = "your company"
	}
	spaces := "the company's documents"
	if len(d.Spaces) > 0 {
		s := append([]string(nil), d.Spaces...)
		sort.Strings(s)
		spaces = strings.Join(s, ", ")
	}
	var try strings.Builder
	for i, q := range d.Starters {
		if i == MaxStarters {
			break
		}
		fmt.Fprintf(&try, "\n- %s", q)
	}
	starters := ""
	if try.Len() > 0 {
		starters = "\n\nSome questions to start with:" + try.String()
	}
	how := "Ask a question in your own words, open a cite to check the answer, and keep the answers you'll need again."
	switch name {
	case PilotInvite:
		return Message{Name: name, Subject: "You're in the Second Brain pilot at " + company,
			Text: fmt.Sprintf("You're one of the first people at %s to use Second Brain, which answers questions from %s and cites where each answer came from. It only ever shows you what you can already open.\n\n%s%s\n\nStart at %s. For two weeks, ask it real work questions and give each answer a thumbs up or down: that decides when everyone gets it.", company, spaces, how, starters, d.URL)}, nil
	case Launch:
		return Message{Name: name, Subject: "Second Brain is open to everyone at " + company,
			Text: fmt.Sprintf("Second Brain answers questions from %s, with a cite for every claim, and only from what you can already open.\n\n%s%s\n\nStart at %s. The first time you sign in, three short steps show you around, and the Help button explains any screen.", spaces, how, starters, d.URL)}, nil
	case OfficeHours:
		return Message{Name: name, Subject: "Second Brain office hours",
			Text: fmt.Sprintf("Bring a question you couldn't get answered, or one it answered badly, to this week's Second Brain office hours. We'll look at it together, and a missing document or a wrong answer becomes something we fix.\n\nYou can ask about %s at %s.%s", spaces, d.URL, starters)}, nil
	}
	return Message{}, fmt.Errorf("%w: %q", ErrUnknown, name)
}

// Pending are the members who haven't had announcement name yet, sorted; sent holds who had
// each announcement.
func Pending(name string, members []string, sent map[string][]string) []string {
	had := map[string]bool{}
	for _, id := range sent[name] {
		had[id] = true
	}
	var out []string
	seen := map[string]bool{}
	for _, id := range members {
		if !had[id] && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// Confirm says a send may go: confirm is the count the admin was shown, and it must be the
// count to send to now (a group that changed since the preview is previewed again).
func Confirm(pending []string, confirm int) error {
	if confirm != len(pending) || confirm == 0 {
		return fmt.Errorf("%w: %d confirmed, %d to send to now", ErrCount, confirm, len(pending))
	}
	return nil
}
