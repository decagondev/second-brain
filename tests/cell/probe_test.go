package cell

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"example.com/second-brain/internal/core/kill"
)

// SB-9604: the probe asks the help space as the cell's service identity, answers with a
// cite and keeps no trace; health shows it; two failures in a row warn, alert once and
// reach the admin's week; a success clears the count.
func TestTheHourlyProbe(t *testing.T) {
	r, _ := startSeeded(t)
	ctx := context.Background()
	c := r.cell
	tenant := c.Config.Tenant
	before, err := c.Traces.Between(ctx, tenant, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	rec, err := c.RunProbe(ctx, time.Now())
	if err != nil || !rec.OK || rec.Cites == 0 || rec.Failures != 0 {
		t.Fatalf("a healthy probe: %+v %v", rec, err)
	}
	after, _ := c.Traces.Between(ctx, tenant, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if len(after) != len(before) {
		t.Fatalf("the probe kept a trace: %d then %d", len(before), len(after))
	}
	h, err := c.Health(ctx, time.Now())
	if err != nil || h.Probe == nil || !h.Probe.OK || h.Probe.Warning {
		t.Fatalf("health: %+v %v", h.Probe, err)
	}
	b, _ := json.Marshal(h.Probe)
	if strings.Contains(string(b), "Second Brain") {
		t.Fatalf("health holds the probe's text: %s", b)
	}
	if err := c.Kill.Store.Set(ctx, tenant, kill.Switch{Scope: "tenant", Reason: "test", Actor: "usr_test", At: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := c.Kill.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 3; i++ {
		rec, err = c.RunProbe(ctx, time.Now())
		if err != nil || rec.OK || rec.Failures != i || rec.Why == "" {
			t.Fatalf("failure %d: %+v %v", i, rec, err)
		}
	}
	if h, _ := c.Health(ctx, time.Now()); h.Probe == nil || !h.Probe.Warning {
		t.Fatalf("two failures in a row don't warn: %+v", h.Probe)
	}
	if !rec.Alerted {
		t.Fatal("no alert after two failures")
	}
	if err := c.Kill.Store.Clear(ctx, tenant, "tenant"); err != nil {
		t.Fatal(err)
	}
	if err := c.Kill.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	if rec, err = c.RunProbe(ctx, time.Now()); err != nil || !rec.OK || rec.Failures != 0 || rec.Alerted {
		t.Fatalf("a success doesn't clear the count: %+v %v", rec, err)
	}
}

// SB-9605: the status page says, in plain words, whether asking and search work and how
// fresh the person's own sources are; it holds no host, release or error text.
func TestTheStatusPage(t *testing.T) {
	r, ids := startSeeded(t)
	r.switchTo(t, ids["sam"])
	code, out := r.do(t, "GET", "/v1/status", "")
	if code != 200 || !strings.Contains(out, `"state":"unknown"`) || !strings.Contains(out, `"Documents"`) || !strings.Contains(out, "Up to date.") {
		t.Fatalf("before the probe: %d %s", code, out)
	}
	if _, err := r.cell.RunProbe(context.Background(), time.Now()); err != nil {
		t.Fatal(err)
	}
	_, out = r.do(t, "GET", "/v1/status", "")
	var p struct {
		Asking struct{ State string }
		Search struct{ State string }
	}
	if json.Unmarshal([]byte(out), &p) != nil || p.Asking.State != "working" || p.Search.State != "working" {
		t.Fatalf("after the probe: %s", out)
	}
	for _, bad := range []string{"http", "rel_", "127.0.0.1", "file://"} {
		if strings.Contains(out, bad) {
			t.Fatalf("the status page says %q: %s", bad, out)
		}
	}
}
