package wire

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/box"
	"example.com/second-brain/internal/core/health"
	"example.com/second-brain/internal/core/modelgate"
	"example.com/second-brain/internal/core/preflight"
)

// preflightPath is the last preflight the updater or sb selfhost preflight ran (SB-9601).
func preflightPath(state string) string { return filepath.Join(state, "preflight", "last.json") }

// PreflightFacts gathers what the preflight judges for cfg and the release to (SB-9601):
// configErr is the configuration read under the checking binary's schema; the box's facts
// come from its host step (state/host/facts.json) and the disk samples the cell keeps; the
// batches waiting and each route's gate record come from the state directory.
func PreflightFacts(cfg Config, configErr error, to string, now time.Time) preflight.Facts {
	f := preflight.Facts{To: to, Now: now, ConfigErr: configErr}
	if cfg.State == "" {
		return f
	}
	if st, err := os.Stat(filepath.Join(cfg.State, "host")); err == nil && st.IsDir() {
		f.Box = true
		if b, err := os.ReadFile(filepath.Join(cfg.State, "host", "facts.json")); err == nil {
			if bf, err := box.Parse(b); err == nil {
				if bf.LastDump != nil {
					f.LastBackup = *bf.LastDump
				}
				if bf.LastDrill != nil {
					f.LastDrill, f.DrillOK = *bf.LastDrill, bf.DrillOK
				}
			}
		}
		var hist []box.Sample
		if b, err := os.ReadFile(diskHistoryPath(cfg.State)); err == nil {
			_ = json.Unmarshal(b, &hist)
		}
		paths := map[string]bool{}
		for _, s := range hist {
			paths[s.Path] = true
		}
		names := make([]string, 0, len(paths))
		for p := range paths {
			names = append(names, p)
		}
		sort.Strings(names)
		f.RunwayDays = math.Inf(1)
		for _, p := range names {
			days, ok, growing := box.Runway(hist, p)
			if !ok {
				continue
			}
			f.Runway = true
			if growing && days < f.RunwayDays {
				f.RunwayDays, f.Growing = days, true
			}
		}
	}
	if pbs, err := (batchStore{filepath.Join(cfg.State, "batches")}).ListBatches(context.Background()); err == nil {
		f.Pending = len(pbs)
	} else {
		f.Pending = 1 // a store it can't read isn't empty (LAW-06)
	}
	if configErr == nil {
		for _, r := range Routes(cfg) {
			mc := r.Cfg.Model
			ok := modelgate.Passed(cfg.State, mc.Provider, mc.ID, to) || (mc.Provider == "extractive" && r.Name != "fallback")
			f.Gates = append(f.Gates, preflight.Gate{Route: r.Name, Provider: mc.Provider, Model: mc.ID, Passed: ok})
		}
	}
	return f
}

// WritePreflight keeps r as the cell's last preflight.
func WritePreflight(state string, r preflight.Result) error {
	p := preflightPath(state)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(p, append(b, '\n'))
}

// ReadPreflight is the cell's last preflight; found is false when none has run.
func ReadPreflight(state string) (preflight.Result, bool, error) {
	b, err := os.ReadFile(preflightPath(state))
	if errors.Is(err, os.ErrNotExist) {
		return preflight.Result{}, false, nil
	}
	if err != nil {
		return preflight.Result{}, false, err
	}
	var r preflight.Result
	if err := json.Unmarshal(b, &r); err != nil {
		return preflight.Result{}, false, fmt.Errorf("preflight: %s: %v", preflightPath(state), err)
	}
	return r, true, nil
}

// preflightHealth is the last preflight for health (SB-9601); nil when none has run.
func (c *Cell) preflightHealth() *health.Preflight {
	r, ok, err := ReadPreflight(c.Config.State)
	if err != nil {
		return &health.Preflight{Failed: []string{"unreadable"}, Warning: true}
	}
	if !ok {
		return nil
	}
	h := &health.Preflight{To: r.To, At: r.At, OK: r.OK, Forced: r.Forced, Warning: !r.OK}
	for _, f := range r.Failed() {
		h.Failed = append(h.Failed, f.Name)
	}
	return h
}

// auditPreflight writes a forced update to the audit log once (SB-9601): the updater runs
// on its own, with no audit log, so it records the reason and the cell audits it.
func (c *Cell) auditPreflight(ctx context.Context) error {
	r, ok, err := ReadPreflight(c.Config.State)
	if err != nil || !ok || r.Forced == "" || r.Audited {
		return err
	}
	var failed []string
	for _, f := range r.Failed() {
		failed = append(failed, f.Name)
	}
	if _, err := c.Audit.Write(ctx, audit.Event{Actor: "sys_updater", Kind: "release", Subject: "release:" + r.To, State: "forced",
		Reason: "updated although the preflight failed (" + strings.Join(failed, ", ") + "): " + r.Forced}); err != nil {
		return err
	}
	r.Audited = true
	return WritePreflight(c.Config.State, r)
}

// preflightLine is the admin's week line for a failed or forced preflight in the week.
func (c *Cell) preflightLine(from, to time.Time) []ask.AdminLine {
	r, ok, err := ReadPreflight(c.Config.State)
	if err != nil || !ok || r.OK || r.At.Before(from) || !r.At.Before(to) {
		return nil
	}
	var failed []string
	for _, f := range r.Failed() {
		failed = append(failed, f.Name)
	}
	text := "the preflight for " + r.To + " failed: " + strings.Join(failed, ", ")
	if r.Forced != "" {
		text = r.To + " was forced past a failed preflight (" + strings.Join(failed, ", ") + ")"
	}
	return []ask.AdminLine{{Section: "Upgrades", Text: text, Link: "/v1/admin/health"}}
}

// drillLine is the admin's week line while the box's restore drill warns or fails
// (SB-9606): late, failed, or never run.
func (c *Cell) drillLine(now time.Time) []ask.AdminLine {
	b := c.box(now)
	if b == nil {
		return nil
	}
	for _, l := range b.Checks {
		if l.Check == "restore drill" && (l.Verdict == box.Warn || l.Verdict == box.Fail) {
			return []ask.AdminLine{{Section: "Health", Text: "restore drill: " + l.Detail, Link: "/v1/admin/health"}}
		}
	}
	return nil
}
