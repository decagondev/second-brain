package wire

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/ask"
)

// The help page's state (SB-8701, SB-8702, SB-8707): the key customer links are signed with,
// made once, and the month's counts. Nothing a customer asked is kept.
func (c *Cell) helpDir() string { return filepath.Join(c.Config.State, "help") }

// helpKey is the cell's customer-link key, made on first use: state/help/link.key.
func (c *Cell) helpKey() ([]byte, error) {
	c.helpMu.Lock()
	defer c.helpMu.Unlock()
	p := filepath.Join(c.helpDir(), "link.key")
	if b, err := os.ReadFile(p); err == nil && len(b) == 32 {
		return b, nil
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(c.helpDir(), 0o700); err != nil {
		return nil, err
	}
	return b, writeAtomic(p, b)
}

// helpTallies are state/help/served-YYYY-MM.json.
func (c *Cell) helpFile(month string) string {
	return filepath.Join(c.helpDir(), "served-"+month+".json")
}

func (c *Cell) helpCounts(month string) ([]ask.HelpTally, error) {
	c.helpMu.Lock()
	defer c.helpMu.Unlock()
	return readTallies(c.helpFile(month))
}

func readTallies(p string) ([]ask.HelpTally, error) {
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return []ask.HelpTally{}, nil
	}
	if err != nil {
		return nil, err
	}
	var out []ask.HelpTally
	return out, json.Unmarshal(b, &out)
}

// helpCount adds one outcome to its month's tally; a write that fails is a metric, never an
// answer withheld.
func (c *Cell) helpCount(space, topic, outcome string, usd float64, at time.Time) {
	c.Metrics.Add("sb_help_total", "Help page outcomes (SB-8707).", map[string]string{"outcome": outcome}, 1)
	c.helpMu.Lock()
	defer c.helpMu.Unlock()
	month := at.UTC().Format("2006-01")
	p := c.helpFile(month)
	ts, err := readTallies(p)
	if err != nil {
		ts = nil
	}
	found := false
	for i := range ts {
		if ts[i].Space == space && ts[i].Topic == topic && ts[i].Outcome == outcome {
			ts[i].N++
			ts[i].USD += usd
			found = true
		}
	}
	if !found {
		ts = append(ts, ask.HelpTally{Month: month, Space: space, Topic: topic, Outcome: outcome, N: 1, USD: usd})
	}
	sort.Slice(ts, func(i, j int) bool {
		if ts[i].Space != ts[j].Space {
			return ts[i].Space < ts[j].Space
		}
		if ts[i].Outcome != ts[j].Outcome {
			return ts[i].Outcome < ts[j].Outcome
		}
		return ts[i].Topic < ts[j].Topic
	})
	b, _ := json.Marshal(ts)
	if err := os.MkdirAll(c.helpDir(), 0o700); err == nil {
		if werr := writeAtomic(p, b); werr != nil {
			c.Metrics.Add("sb_help_count_failed_total", "Help counts that couldn't be written (SB-8707).", nil, 1)
		}
	}
}

// helpConfig is the cell's help block, read on each ask.
func (c *Cell) helpConfig() ask.HelpConfig {
	if c.Config.Help == nil {
		return ask.HelpConfig{}
	}
	return *c.Config.Help
}

// wireHelp gives the stewards' service the help page's parts (SB-8701 to SB-8707).
func (c *Cell) wireHelp(x *ask.Stewards) {
	x.Help, x.HelpKey, x.HelpRate = c.helpConfig, c.helpKey, &ask.Rate{}
	x.HelpCount, x.HelpCounts = c.helpCount, c.helpCounts
	x.CustomersKilled = c.Kill.CustomersKilled
}

// replyToCustomer proposes the support head's reply to the customer of a customer draft, when
// a customer grant exists (SB-8705); key is the ticket.
func (c *Cell) replyToCustomer(ctx context.Context, w ask.WorkItem, sq ask.StewardQuestion, key string) error {
	_, err := c.Parts().Stewards.ReplyToCustomer(ctx, w, sq, key)
	if errors.Is(err, ask.ErrInvalid) || errors.Is(err, ask.ErrKilled) {
		return nil // nothing cleared to send, or stopped: the draft waits for a person as before
	}
	return err
}

// ticketKey is the ticket of a service-request draft's title, "Ticket: #123 subject".
func ticketKey(title string) string {
	f := strings.Fields(strings.TrimPrefix(title, "Ticket: "))
	if len(f) == 0 {
		return ""
	}
	return f[0]
}
