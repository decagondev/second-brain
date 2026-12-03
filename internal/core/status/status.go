// Package status is what a member's status page says (sb-ask(3), Is it me or the system?;
// SB-9605): whether asking, search and each chat app work, and how fresh each source of the
// person's own spaces is, in plain words. It carries no host, version, error text or
// count a person could use against the cell, and never a source outside their spaces.
package status

import (
	"fmt"
	"sort"
	"time"
)

// States.
const (
	Working = "working"
	Slow    = "slow"
	Down    = "down"
	Unknown = "unknown"
)

// FreshFor is how old a source's last read may be to be up to date: the sync target.
const FreshFor = 15 * time.Minute

// Source is one source of the person's spaces, as the cell's health has it.
type Source struct {
	Kind        string
	LastSuccess *time.Time
	Failing     bool // its last sync failed
	FirstSync   bool // reading for the first time
}

// Facts are what the cell knows.
type Facts struct {
	Now time.Time
	// Off is a tenant-wide kill switch: nothing answers.
	Off bool
	// ProbeAt and ProbeOK are the hourly probe's last run (SB-9604); ProbeFailures how many
	// in a row failed. A zero ProbeAt is no run yet.
	ProbeAt       time.Time
	ProbeOK       bool
	ProbeFailures int
	// Busy is the model queue refusing calls now (SB-5703), and Fallback the cell answering
	// on its fallback model (SB-5601).
	Busy, Fallback bool
	Chat           []string // the chat apps the cell has: slack, mattermost, teams
	Sources        []Source
	Notice         string
}

// Line is one thing the page says.
type Line struct {
	Name  string `json:"name"`
	State string `json:"state"`
	Words string `json:"words"`
}

// Page is the whole status page.
type Page struct {
	At      time.Time `json:"at"`
	Asking  Line      `json:"asking"`
	Search  Line      `json:"search"`
	Chat    []Line    `json:"chat"`
	Sources []Line    `json:"sources"`
	Notice  string    `json:"notice,omitempty"`
}

// ProbeMaxAge is how old the probe's last run may be to say anything: it runs hourly.
const ProbeMaxAge = 3 * time.Hour

var chatNames = map[string]string{"slack": "Slack", "mattermost": "Mattermost", "teams": "Microsoft Teams"}

// Of is the page for f.
func Of(f Facts) Page {
	p := Page{At: f.Now.UTC(), Notice: f.Notice, Chat: []Line{}, Sources: []Line{}}
	switch {
	case f.Off:
		p.Asking = Line{"asking", Down, "Second Brain is switched off for everyone by an admin right now."}
	case f.ProbeAt.IsZero() || f.Now.Sub(f.ProbeAt) > ProbeMaxAge:
		p.Asking = Line{"asking", Unknown, "Not checked in the last few hours. If your questions get no answer, tell your admin."}
	case f.ProbeFailures >= 2:
		p.Asking = Line{"asking", Down, "Answers aren't coming through for anyone right now. Your admins have been told."}
	case f.Busy:
		p.Asking = Line{"asking", Slow, "Busy: answers may take longer or show passages only. It isn't you."}
	case f.Fallback:
		p.Asking = Line{"asking", Slow, "Answering on a backup model for now; answers may read a little differently."}
	default:
		p.Asking = Line{"asking", Working, "Working."}
	}
	if f.Off {
		p.Search = Line{"search", Down, "Switched off with the rest of Second Brain."}
	} else {
		p.Search = Line{"search", Working, "Working."}
	}
	chats := append([]string(nil), f.Chat...)
	sort.Strings(chats)
	for _, c := range chats {
		name := chatNames[c]
		if name == "" {
			continue
		}
		if f.Off {
			p.Chat = append(p.Chat, Line{name, Down, "Switched off with the rest of Second Brain."})
			continue
		}
		// The chat apps answer through the same path as asking.
		p.Chat = append(p.Chat, Line{name, p.Asking.State, "Answers the same way as asking does: " + lower(p.Asking.Words)})
	}
	srcs := append([]Source(nil), f.Sources...)
	sort.Slice(srcs, func(i, j int) bool { return srcs[i].Kind < srcs[j].Kind })
	for _, s := range srcs {
		p.Sources = append(p.Sources, source(s, f.Now))
	}
	return p
}

func source(s Source, now time.Time) Line {
	name := Name(s.Kind)
	switch {
	case s.FirstSync:
		return Line{name, Slow, "Still reading it for the first time; answers from it are incomplete until it finishes."}
	case s.Failing:
		return Line{name, Down, "Not updating right now; answers use what was read before. Your admins can see why."}
	case s.LastSuccess == nil:
		return Line{name, Unknown, "Not read yet."}
	}
	age := now.Sub(*s.LastSuccess)
	switch {
	case age <= FreshFor:
		return Line{name, Working, "Up to date."}
	case age < 2*time.Hour:
		return Line{name, Slow, fmt.Sprintf("Last updated %d minutes ago.", int(age.Minutes()))}
	case age < 48*time.Hour:
		return Line{name, Slow, fmt.Sprintf("Last updated %d hours ago.", int(age.Hours()))}
	default:
		return Line{name, Down, "Not updated since " + s.LastSuccess.UTC().Format("2 January") + "."}
	}
}

var names = map[string]string{"docs": "Documents", "chat": "Chat", "tickets": "Tickets", "crm": "CRM", "code": "Code",
	"sharepoint": "SharePoint", "confluence": "Confluence", "jira": "Jira", "box": "Box", "dropbox": "Dropbox",
	"gitlab": "GitLab", "zendesk": "Zendesk", "sites": "Public sites", "web": "Public sites"}

// Name is a source kind in plain words.
func Name(kind string) string {
	if n := names[kind]; n != "" {
		return n
	}
	return kind
}

func lower(s string) string {
	if s == "" {
		return s
	}
	b := []byte(s)
	if b[0] >= 'A' && b[0] <= 'Z' {
		b[0] += 'a' - 'A'
	}
	return string(b)
}
