// Package preflight checks that a cell is fit to take a release before the updater admits
// it (sb-selfhost(7), Before an upgrade; SB-9601): its configuration reads under the
// release's schema, a backup is under a day old, the restore drill passed lately, the disk
// has room, nothing is in flight that an update would drop, and every model has passed the
// gate for the release. Each failure says why and what to do. It judges facts only;
// gathering them is the caller's.
package preflight

import (
	"fmt"
	"sort"
	"time"
)

// Thresholds.
const (
	BackupMaxAge  = 24 * time.Hour
	DrillMaxAge   = 16 * 24 * time.Hour // a weekly drill may miss one week (SB-9606)
	MinRunwayDays = 14
)

// Gate is one model the configuration names, and whether its gate record passes for the
// release being checked.
type Gate struct {
	Route    string `json:"route"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Passed   bool   `json:"passed"`
}

// Facts are what the caller found. A zero time is "none found"; Box false is a cell with no
// self-hosted box, whose backups, drill and disk are its platform's (they are not checked).
type Facts struct {
	To        string // the release being checked
	Now       time.Time
	ConfigErr error // the configuration under the release's schema; nil reads
	Box       bool
	// LastBackup is the newest database dump on the box.
	LastBackup time.Time
	LastDrill  time.Time
	DrillOK    bool
	// RunwayDays is how many days the fullest disk has left at its rate of growth; Runway
	// false is unknown (too few samples), which passes with a note.
	RunwayDays float64
	Runway     bool
	Growing    bool
	// Pending are the model batches submitted and not yet collected (SB-5701).
	Pending int
	Gates   []Gate
}

// Check is one judgment.
type Check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
	Fix    string `json:"fix,omitempty"`
}

// Result is the whole preflight.
type Result struct {
	To     string    `json:"to"`
	At     time.Time `json:"at"`
	OK     bool      `json:"ok"`
	Checks []Check   `json:"checks"`
	// Forced is the reason an operator gave to update anyway (sb-updater --force).
	Forced string `json:"forced,omitempty"`
	// Audited says the cell has written the forced update to its audit log.
	Audited bool `json:"audited,omitempty"`
}

// Failed are the checks that failed.
func (r Result) Failed() []Check {
	var out []Check
	for _, c := range r.Checks {
		if !c.OK {
			out = append(out, c)
		}
	}
	return out
}

const runbook = "docs/runbooks/selfhost.md#"

// Run judges f.
func Run(f Facts) Result {
	r := Result{To: f.To, At: f.Now.UTC()}
	add := func(name string, ok bool, detail, fix string) {
		if ok {
			fix = ""
		}
		r.Checks = append(r.Checks, Check{Name: name, OK: ok, Detail: detail, Fix: fix})
	}
	if f.ConfigErr != nil {
		add("config", false, f.ConfigErr.Error(), "change the configuration as the error says, then run the release's sb cell check-config FILE (sb config explain KEY says what a key is)")
	} else {
		add("config", true, "reads under "+orNone(f.To)+"'s schema", "")
	}
	if f.Box {
		day := func(t time.Time) string { return t.UTC().Format("2006-01-02 15:04") }
		switch {
		case f.LastBackup.IsZero():
			add("backup", false, "no database dump found", "systemctl start sb-selfhost-dbdump.service (see "+runbook+"backup)")
		case f.Now.Sub(f.LastBackup) > BackupMaxAge:
			add("backup", false, "the newest dump is from "+day(f.LastBackup)+", more than 24 hours ago", "systemctl start sb-selfhost-dbdump.service (see "+runbook+"backup)")
		default:
			add("backup", true, "dumped "+day(f.LastBackup), "")
		}
		switch {
		case f.LastDrill.IsZero():
			add("drill", false, "no restore drill has run", "tools/selfhost/restore.sh --drill (see "+runbook+"restore)")
		case !f.DrillOK:
			add("drill", false, "the last drill failed ("+day(f.LastDrill)+")", "tools/selfhost/restore.sh --drill (see "+runbook+"restore)")
		case f.Now.Sub(f.LastDrill) > DrillMaxAge:
			add("drill", false, "the last drill passed "+day(f.LastDrill)+", more than 16 days ago", "tools/selfhost/restore.sh --drill (see "+runbook+"restore)")
		default:
			add("drill", true, "passed "+day(f.LastDrill), "")
		}
		switch {
		case !f.Runway:
			add("disk", true, "not enough samples to tell the runway yet", "")
		case f.Growing && f.RunwayDays < MinRunwayDays:
			add("disk", false, fmt.Sprintf("about %.0f days of disk left at this rate", f.RunwayDays), "free or add disk (see "+runbook+"disk-runway)")
		case f.Growing:
			add("disk", true, fmt.Sprintf("about %.0f days of disk left", f.RunwayDays), "")
		default:
			add("disk", true, "use isn't growing", "")
		}
	}
	if f.Pending > 0 {
		add("in flight", false, fmt.Sprintf("%d model batches are submitted and not yet collected", f.Pending), "wait for the next notify run to collect them (by 06:00), or update after it")
	} else {
		add("in flight", true, "no batches waiting", "")
	}
	gates := append([]Gate(nil), f.Gates...)
	sort.SliceStable(gates, func(i, j int) bool { return gates[i].Route < gates[j].Route })
	var missing []string
	for _, g := range gates {
		if !g.Passed {
			missing = append(missing, g.Route+" ("+g.Provider+"/"+g.Model+")")
		}
	}
	if len(missing) > 0 {
		add("gates", false, fmt.Sprintf("not gated for %s: %v", orNone(f.To), missing), "run the release's sb model gate --config FILE --route ROUTE for each (sb-models(7), The gate)")
	} else {
		add("gates", true, fmt.Sprintf("%d models passed for %s", len(gates), orNone(f.To)), "")
	}
	r.OK = len(r.Failed()) == 0
	return r
}

func orNone(s string) string {
	if s == "" {
		return "the release"
	}
	return s
}
