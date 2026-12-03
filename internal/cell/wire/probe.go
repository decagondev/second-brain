package wire

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/canary"
	"example.com/second-brain/internal/core/health"
	"example.com/second-brain/internal/core/tenancy"
)

// The hourly probe (sb-runtime(7), probe; SB-9604): a fixed question to the help space, end
// to end through retrieval, the model and the cite check, as the cell's own service
// identity. It reads only the release's manual (LAW-50 proposed), never a company space,
// and keeps no trace, no question and no answer: whether it answered with a cite, and how
// long each part took.

// ProbeQuestion is the probe's fixed question; the manual's getting-started pages answer it.
const ProbeQuestion = "How do I ask Second Brain a question?"

// probeUser is the service identity the probe asks as. It is no person, so no report,
// usage count, limit or agent's value counts its ask.
const probeUser = "sys_probe"

// ProbeRecord is the kept result of the last probe.
type ProbeRecord struct {
	At       time.Time `json:"at"`
	OK       bool      `json:"ok"`
	Failures int       `json:"failures"` // in a row, this one included
	Why      string    `json:"why,omitempty"`
	Cites    int       `json:"cites"`
	Millis   int64     `json:"ms"`
	Alerted  bool      `json:"alerted,omitempty"`
}

func probePath(state string) string { return filepath.Join(state, "probe", "last.json") }

// ReadProbe is the last probe; found is false when none has run.
func ReadProbe(state string) (ProbeRecord, bool, error) {
	b, err := os.ReadFile(probePath(state))
	if errors.Is(err, os.ErrNotExist) {
		return ProbeRecord{}, false, nil
	}
	if err != nil {
		return ProbeRecord{}, false, err
	}
	var r ProbeRecord
	if err := json.Unmarshal(b, &r); err != nil {
		return ProbeRecord{}, false, err
	}
	return r, true, nil
}

// probeAgent is the help space's member agent with nothing kept: no trace, no question,
// no usage meter and no personal limit.
func (c *Cell) probeAgent() (ask.Agent, error) {
	base := c.Parts().Agent
	member, _, err := c.helpAgents(base)
	if err != nil {
		return ask.Agent{}, err
	}
	member.Store, member.Metrics, member.PersonOver = noTraces{base.Store}, nil, nil
	return member, nil
}

// RunProbe asks the fixed question once and keeps the result. Two failures in a row send
// one Sev-2 probe_failed alert, and the run after a success clears the count.
func (c *Cell) RunProbe(ctx context.Context, now time.Time) (ProbeRecord, error) {
	last, _, _ := ReadProbe(c.Config.State) // an unreadable record starts the count again
	rec := ProbeRecord{At: now.UTC()}
	agent, err := c.probeAgent()
	start := time.Now()
	var resp ask.Response
	if err == nil {
		var s tenancy.Scope
		s, err = c.Auth.Issuer.Issue(c.Config.Tenant, probeUser, nil)
		if err == nil {
			ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
			resp, err = agent.Ask(tenancy.WithScope(ctx, s), s, ask.Request{Question: ProbeQuestion})
			cancel()
		}
	}
	rec.Millis = time.Since(start).Milliseconds()
	for _, cl := range resp.Answer.Claims {
		rec.Cites += len(cl.Cites)
	}
	switch {
	case err != nil:
		rec.Why = "the ask failed" // never the error's text, which may name a host
	case resp.Notice != nil && *resp.Notice == "model_unavailable":
		rec.Why = "no model answered"
	case rec.Cites == 0:
		rec.Why = "the answer cited nothing"
	default:
		rec.OK = true
	}
	if !rec.OK {
		rec.Failures = last.Failures + 1
		rec.Alerted = last.Alerted
	}
	if rec.Failures >= health.ProbeFailAfter && !rec.Alerted && c.Alerter != nil {
		_ = c.Alerter.Alert(ctx, canary.Alert{Severity: "sev2", Kind: "probe_failed", Tenant: c.Config.Tenant, Where: "probe", Ref: rec.Why})
		rec.Alerted = true
	}
	if err := os.MkdirAll(filepath.Dir(probePath(c.Config.State)), 0o700); err != nil {
		return rec, err
	}
	b, _ := json.Marshal(rec)
	return rec, writeAtomic(probePath(c.Config.State), append(b, '\n'))
}

// probeHealth is the last probe for health; nil before the first run.
func (c *Cell) probeHealth(now time.Time) *health.Probe {
	r, ok, err := ReadProbe(c.Config.State)
	if err != nil {
		return &health.Probe{Unknown: true, Why: "the record can't be read"}
	}
	if !ok {
		return nil
	}
	h := &health.Probe{At: r.At, OK: r.OK, Failures: r.Failures, Why: r.Why, Cites: r.Cites, Millis: r.Millis,
		Warning: r.Failures >= health.ProbeFailAfter}
	if now.Sub(r.At) > health.ProbeMaxAge {
		h.Unknown = true
	}
	return h
}

// probeLine is the admin's week line while the probe is failing.
func (c *Cell) probeLine() []ask.AdminLine {
	r, ok, err := ReadProbe(c.Config.State)
	if err != nil || !ok || r.Failures < health.ProbeFailAfter {
		return nil
	}
	return []ask.AdminLine{{Section: "Health", Text: "the hourly probe has failed " + strconv.Itoa(r.Failures) + " times in a row: " + r.Why, Link: "/v1/admin/health"}}
}
