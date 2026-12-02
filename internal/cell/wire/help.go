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
	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/canary"
	"example.com/second-brain/internal/core/manifest"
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

// wireHelp gives the stewards' service the help page's parts (SB-8701 to SB-8707) and the
// HR system's last-seen facts (SB-8901).
func (c *Cell) wireHelp(x *ask.Stewards, m manifest.Tenant) {
	x.Help, x.HelpKey, x.HelpRate = c.helpConfig, c.helpKey, &ask.Rate{}
	x.HelpCount, x.HelpCounts = c.helpCount, c.helpCounts
	x.CustomersKilled = c.Kill.CustomersKilled
	if _, ok := m.Connectors[ask.HRISKind]; ok {
		x.PeopleSeen = peopleSeen{c} // SB-8901, SB-8902
	}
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

// customersDrillsMoney is the business tick's part for customers (SB-8501 to SB-8507), the
// quarterly drill (SB-8606) and the ledger (SB-8802 to SB-8806).
func (c *Cell) customersDrillsMoney(ctx context.Context, now time.Time) ([]ask.WorkNotice, error) {
	x := c.Parts().Stewards
	var out []ask.WorkNotice
	for _, part := range []func(context.Context, time.Time) ([]ask.WorkNotice, error){
		x.FindCommitments, // SB-8501
		x.Commitments,     // SB-8502
		x.Renewals,        // SB-8504
		x.CustomerGaps,    // SB-8507: the month's first day
		x.DrillRhythm,     // SB-8606: a quarter's first working days
		c.money,           // SB-8802, SB-8804, SB-8806
		x.PeopleChanges,   // SB-8901
		x.CoverAhead,      // SB-8902
	} {
		ns, err := c.Safely(ctx, part, now)
		if err != nil {
			return nil, err
		}
		out = append(out, ns...)
	}
	return out, nil
}

// Safely runs one part of the business tick: a panic in it is recovered, audited and raised
// as a Sev-2 alert, and the tick goes on without that part's notices (SB-9003).
func (c *Cell) Safely(ctx context.Context, part func(context.Context, time.Time) ([]ask.WorkNotice, error), now time.Time) (out []ask.WorkNotice, err error) {
	defer func() {
		if p := recover(); p != nil {
			out, err = nil, nil
			c.Metrics.Add("sb_tick_panics_total", "Parts of the business tick that panicked and were recovered (SB-9003).", nil, 1)
			_, _ = c.Audit.Write(ctx, audit.Event{Actor: "sys_jobs", Kind: "config", Subject: "business-tick", State: "panic_recovered", Reason: "a part of the business tick panicked"})
			_ = c.Alerter.Alert(ctx, canary.Alert{Severity: "sev2", Kind: "tick_panic", Tenant: c.Config.Tenant, Where: "business tick", Ref: "SB-9003"})
		}
	}()
	return part(ctx, now)
}

// money is the business tick's part for the ledger (SB-8802, SB-8804, SB-8806): last month's
// close checked, Monday's cash warnings and bills flagged before they're approved.
func (c *Cell) money(ctx context.Context, now time.Time) ([]ask.WorkNotice, error) {
	x := c.Parts().Stewards
	closes, err := x.Closes(ctx, now)
	if err != nil {
		return nil, err
	}
	cash, err := x.CashWarnings(ctx, now)
	if err != nil {
		return nil, err
	}
	bills, err := x.Bills(ctx, now)
	if err != nil {
		return nil, err
	}
	return append(append(closes, cash...), bills...), nil
}

// peopleSeen keeps the HR facts last seen in state/people/seen.json (SB-8901): titles,
// departments, managers and dates by work email, nothing else.
type peopleSeen struct{ c *Cell }

func (p peopleSeen) path() string { return filepath.Join(p.c.Config.State, "people", "seen.json") }

func (p peopleSeen) Seen(context.Context) (map[string]ask.PersonFacts, error) {
	out := map[string]ask.PersonFacts{}
	b, err := os.ReadFile(p.path())
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	return out, json.Unmarshal(b, &out)
}

func (p peopleSeen) SetSeen(_ context.Context, m map[string]ask.PersonFacts) error {
	if err := os.MkdirAll(filepath.Dir(p.path()), 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return writeAtomic(p.path(), b)
}

// finance is a space's sb-space(5) finance fields (SB-8803, SB-8804, SB-8807).
func financeOf(m manifest.Tenant) func(name string) ask.FinanceSettings {
	return func(name string) ask.FinanceSettings {
		sp := m.Spaces[name]
		return ask.FinanceSettings{VariancePercent: sp.VariancePercent, VarianceAmount: sp.VarianceAmount, CashFloor: float64(sp.CashFloor), LedgerClass: sp.LedgerClass}
	}
}

// ticketKey is the ticket of a service-request draft's title, "Ticket: #123 subject".
func ticketKey(title string) string {
	f := strings.Fields(strings.TrimPrefix(title, "Ticket: "))
	if len(f) == 0 {
		return ""
	}
	return f[0]
}
