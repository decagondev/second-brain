// Package golive is a cell's way from an empty manifest to live (sb-onboarding(7); SB-9501,
// SB-9507): the setup checklist, read from the cell's own records, and the go or no-go
// before `sb tenant live`. Nothing here is ticked by hand, and nothing names a person.
package golive

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Manual is the page whose sections explain each step and each check.
const Manual = "sb-onboarding.7.md"

// Gate1Share is the share of thumbs-up the pilot needs before going live (Gate 1).
const Gate1Share = 0.70

// FreshFor is how old a connector's last good sync may be at go-live.
const FreshFor = 24 * time.Hour

// DrillWithin is how recent a passing restore drill must be at go-live, on a box.
const DrillWithin = 8 * 24 * time.Hour

// Connector is one source as the setup checklist sees it.
type Connector struct {
	Kind       string
	LastGood   *time.Time
	FirstSync  bool   // a first sync is under way
	Failure    string // the class of the last failed sync, if it failed last
	Fix        string // the runbook section for Failure
	Configured bool   // credentials are stored for it
}

// Verified is the last run of `sb tenant verify` against this cell.
type Verified struct {
	At     time.Time `json:"at"`
	Passed bool      `json:"passed"`
	Failed []string  `json:"failed,omitempty"`
}

// Facts are what the cell's records say now. The zero value is a cell with nothing done.
type Facts struct {
	Now time.Time
	// Gated is a main model that passed this cell's gate; Ungated the routes that didn't.
	Gated   bool
	Ungated []string
	// Connectors are the manifest's connectors.
	Connectors []Connector
	// PilotGroup is the manifest's pilot group, and PilotMembers how many people are in it.
	PilotGroup   string
	PilotMembers int
	// Asked is how many questions people asked in the last 14 days, help and sample apart.
	Asked int
	// Feedback and Up are the feedback given in the last 14 days and how much was a thumbs-up.
	Feedback, Up int
	Verified     *Verified
	// Box is a self-hosted cell; LastDrill its last restore drill and DrillOK its result.
	Box       bool
	LastDrill *time.Time
	DrillOK   bool
	// Sample is the sample space still loaded (SB-9503).
	Sample bool
	// Live is when the cell went live (SB-9507), nil before.
	Live *time.Time
}

// State is a step's or a check's state.
type State string

// States.
const (
	Done    State = "done"
	Todo    State = "todo"
	Failing State = "failing"
)

// Step is one line of the setup checklist.
type Step struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	State    State  `json:"state"`
	Evidence string `json:"evidence"`
	Fix      string `json:"fix,omitempty"`
}

// Checklist is the setup checklist; Live ends it.
type Checklist struct {
	Steps []Step `json:"steps"`
	Done  int    `json:"done"`
	Live  bool   `json:"live"`
	Next  string `json:"next,omitempty"`
}

func anchor(a string) string { return Manual + "#" + a }

func step(id, title string, ok bool, failing bool, evidence, fix string) Step {
	s := Step{ID: id, Title: title, State: Todo, Evidence: evidence}
	switch {
	case ok:
		s.State = Done
	case failing:
		s.State = Failing
	}
	if !ok {
		s.Fix = fix
	}
	return s
}

// Setup is the checklist from f, in the order sb-onboarding(7) takes it.
func Setup(f Facts) Checklist {
	var out []Step
	out = append(out, modelStep(f))
	out = append(out, connectorSteps(f)...)
	pilot := f.PilotGroup != "" && f.PilotMembers > 0
	ev := "no pilot_group in the manifest"
	if f.PilotGroup != "" {
		ev = fmt.Sprintf("%d people in %s", f.PilotMembers, f.PilotGroup)
	}
	out = append(out, step("pilot", "Add the pilot group", pilot, false, ev, anchor("days-1-14-pilot")))
	out = append(out, step("asked", "The pilot asks real questions", f.Asked > 0, false,
		fmt.Sprintf("%d questions in the last 14 days", f.Asked), anchor("days-1-14-pilot")))
	g1, ev1 := gate1(f)
	out = append(out, step("feedback", "Gate 1: thumbs-up at least 70%", g1, f.Feedback > 0, ev1, anchor("running-the-pilot-review")))
	v, evv := verified(f)
	out = append(out, step("verify", "sb tenant verify passes", v, f.Verified != nil, evv, anchor("days-1-14-pilot")))
	liveEv := "not live yet"
	if f.Live != nil {
		liveEv = "live since " + f.Live.UTC().Format(time.DateOnly)
	}
	out = append(out, step("live", "Go live", f.Live != nil, false, liveEv, anchor("ready-to-go-live")))
	c := Checklist{Steps: out, Live: f.Live != nil}
	for _, s := range out {
		if s.State == Done {
			c.Done++
		} else if c.Next == "" {
			c.Next = s.ID
		}
	}
	return c
}

func modelStep(f Facts) Step {
	ev := "the main model passed the gate"
	if !f.Gated {
		ev = "no model has passed this cell's gate, so answers give passages only"
	} else if len(f.Ungated) > 0 {
		ev = "not gated: " + strings.Join(f.Ungated, ", ")
	}
	return step("model", "A model that passed the gate", f.Gated && len(f.Ungated) == 0, f.Gated, ev, "sb-models.7.md#the-gate")
}

func connectorSteps(f Facts) []Step {
	if len(f.Connectors) == 0 {
		return []Step{step("connectors", "Connect a source", false, false, "no connectors in the manifest", anchor("connecting-a-source"))}
	}
	cs := append([]Connector(nil), f.Connectors...)
	sort.Slice(cs, func(i, j int) bool { return cs[i].Kind < cs[j].Kind })
	var out []Step
	for _, c := range cs {
		id := "connector:" + c.Kind
		switch {
		case !c.Configured:
			out = append(out, step(id, "Connect "+c.Kind, false, false, "no credentials stored", anchor("connecting-a-source")))
		case c.Failure != "":
			out = append(out, Step{ID: id, Title: "Connect " + c.Kind, State: Failing, Evidence: "the last sync failed: " + c.Failure, Fix: c.Fix})
		case c.FirstSync || c.LastGood == nil:
			out = append(out, step(id, "Connect "+c.Kind, false, false, "the first sync is under way", anchor("connecting-a-source")))
		default:
			out = append(out, step(id, "Connect "+c.Kind, true, false, "last good sync "+c.LastGood.UTC().Format(time.RFC3339), ""))
		}
	}
	return out
}

func gate1(f Facts) (bool, string) {
	if f.Feedback == 0 {
		return false, "no feedback in the last 14 days"
	}
	share := float64(f.Up) / float64(f.Feedback)
	return share >= Gate1Share, fmt.Sprintf("%d of %d thumbs-up (%.0f%%)", f.Up, f.Feedback, share*100)
}

func verified(f Facts) (bool, string) {
	if f.Verified == nil {
		return false, "sb tenant verify hasn't run against this cell"
	}
	if !f.Verified.Passed {
		return false, "sb tenant verify failed on " + f.Verified.At.UTC().Format(time.DateOnly) + ": " + strings.Join(f.Verified.Failed, ", ")
	}
	return true, "passed on " + f.Verified.At.UTC().Format(time.DateOnly)
}

// Check is one line of the go or no-go.
type Check struct {
	ID       string `json:"id"`
	OK       bool   `json:"ok"`
	Evidence string `json:"evidence"`
	Fix      string `json:"fix,omitempty"`
}

// Verdict is the go or no-go: Go only when every check passes.
type Verdict struct {
	Go       bool    `json:"go"`
	Checks   []Check `json:"checks"`
	Blockers []Check `json:"blockers"`
}

// Add adds a check made outside the cell (the release's open findings) and judges again.
func (v Verdict) Add(c Check) Verdict {
	v.Checks = append(v.Checks, c)
	if !c.OK {
		v.Blockers = append(v.Blockers, c)
	}
	v.Go = len(v.Blockers) == 0
	return v
}

// Ready is the go or no-go from the cell's own evidence (SB-9507): verify, a gated model,
// Gate 1's numbers, fresh sources, a recent drill on a box and no sample space.
func Ready(f Facts) Verdict {
	v := Verdict{Blockers: []Check{}}
	add := func(id string, ok bool, ev, fix string) {
		c := Check{ID: id, OK: ok, Evidence: ev}
		if !ok {
			c.Fix = fix
		}
		v = v.Add(c)
	}
	ok, ev := verified(f)
	add("verify", ok, ev, anchor("days-1-14-pilot"))
	m := modelStep(f)
	add("model", m.State == Done, m.Evidence, m.Fix)
	ok, ev = gate1(f)
	add("gate1", ok, ev, anchor("running-the-pilot-review"))
	ok, ev, fix := fresh(f)
	add("fresh", ok, ev, fix)
	ok, ev, fix = drill(f)
	add("drill", ok, ev, fix)
	sev := "no sample space"
	if f.Sample {
		sev = "the sample space is still loaded"
	}
	add("sample", !f.Sample, sev, anchor("the-sample-space"))
	return v
}

func fresh(f Facts) (bool, string, string) {
	if len(f.Connectors) == 0 {
		return false, "no connectors", anchor("connecting-a-source")
	}
	var stale []string
	for _, c := range f.Connectors {
		if c.FirstSync || c.Failure != "" || c.LastGood == nil || f.Now.Sub(*c.LastGood) > FreshFor {
			stale = append(stale, c.Kind)
		}
	}
	sort.Strings(stale)
	if len(stale) > 0 {
		return false, "not fresh: " + strings.Join(stale, ", "), anchor("connecting-a-source")
	}
	return true, fmt.Sprintf("%d connectors synced in the last day", len(f.Connectors)), ""
}

func drill(f Facts) (bool, string, string) {
	const fix = "docs/runbooks/selfhost.md#restore"
	if !f.Box {
		return true, "a managed cell: its backups are drilled by the platform", ""
	}
	if f.LastDrill == nil {
		return false, "no restore drill on this box", fix
	}
	if !f.DrillOK {
		return false, "the last restore drill failed", fix
	}
	if f.Now.Sub(*f.LastDrill) > DrillWithin {
		return false, "the last restore drill is older than 8 days", fix
	}
	return true, "restore drill passed on " + f.LastDrill.UTC().Format(time.DateOnly), ""
}
