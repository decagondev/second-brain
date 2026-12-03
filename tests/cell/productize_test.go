package cell

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/second-brain/internal/adapters/oidc/oidctest"
	"example.com/second-brain/internal/cell/ingestsvc"
	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/cell/wire/celltest"
)

// startSeeded runs a cell on examples/local's company, synced, and returns each person's id.
func startSeeded(t *testing.T) (running, map[string]string) {
	t.Helper()
	root := filepath.Join("..", "..", "examples", "local")
	man, err := os.ReadFile(filepath.Join(root, "tenant.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var people []localPerson
	b, err := os.ReadFile(filepath.Join(root, "people.json"))
	if err != nil || json.Unmarshal(b, &people) != nil {
		t.Fatalf("people.json: %v", err)
	}
	share, _ := filepath.Abs(filepath.Join(root, "share"))
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, string(man), map[string]string{"control-plane": cpToken})
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		return cfg
	})
	ids := r.seedLocal(t, people)
	if fails := (&ingestsvc.Service{Cell: r.cell, Alert: &alerts{}}).SyncAll(context.Background()); len(fails) > 0 {
		t.Fatal(fails)
	}
	return r, ids
}

type onboardingBody struct {
	Guide struct {
		Show bool
		Next string
		Done []string
	}
	Checklist struct {
		Role  string
		Items []struct {
			ID   string
			Done bool
		}
		Done int
	}
	News struct {
		Latest string
		Lines  []struct{ Audience, Text string }
	}
}

func (r running) onboarding(t *testing.T) onboardingBody {
	t.Helper()
	code, out := r.do(t, "GET", "/v1/me/onboarding", "")
	var v onboardingBody
	if code != 200 || json.Unmarshal([]byte(out), &v) != nil {
		t.Fatalf("onboarding: %d %s", code, out)
	}
	return v
}

// SB-9401, SB-9402, SB-9407: the guide and the checklist are ticked by what the person did,
// never by a click on Next; skipping ends the guide for good; what's new is by role.
func TestGuideAndChecklistThroughARunningCell(t *testing.T) {
	r, ids := startSeeded(t)
	r.switchTo(t, ids["sam"])
	v := r.onboarding(t)
	if !v.Guide.Show || v.Guide.Next != "ask" || v.Checklist.Role != "member" || v.Checklist.Done != 0 {
		t.Fatalf("a new person's guide and checklist: %+v", v)
	}
	if v.News.Latest != "W93" || len(v.News.Lines) == 0 {
		t.Fatalf("what's new: %+v", v.News)
	}
	for _, l := range v.News.Lines {
		if l.Audience != "member" {
			t.Fatalf("a member sees a %s line: %s", l.Audience, l.Text)
		}
	}
	if code, out := r.do(t, "POST", "/v1/ask", `{"question":"How much can a support agent refund without approval?","fresh":true}`); code != 200 {
		t.Fatalf("ask: %d %s", code, out)
	}
	if v = r.onboarding(t); v.Guide.Next != "check" || !v.Guide.Show {
		t.Fatalf("after asking, the guide's next step: %+v", v.Guide)
	}
	if code, out := r.do(t, "PUT", "/v1/me/onboarding", `{"done":"next"}`); code != 400 {
		t.Fatalf("a step that isn't one: %d %s", code, out)
	}
	r.do(t, "PUT", "/v1/me/onboarding", `{"done":"check"}`)
	r.do(t, "POST", "/v1/saved", `{"question":"How much can a support agent refund without approval?"}`)
	if v = r.onboarding(t); v.Guide.Show || len(v.Guide.Done) != 3 {
		t.Fatalf("after asking, checking and saving, the guide: %+v", v.Guide)
	}
	if v.Checklist.Done != 3 {
		t.Fatalf("the checklist after three things done: %+v", v.Checklist)
	}
	if code, _ := r.do(t, "PUT", "/v1/me/notifications", `{"off":[]}`); code != 200 {
		t.Fatal("notifications")
	}
	if v = r.onboarding(t); v.Checklist.Done != 4 {
		t.Fatalf("choosing notifications ticks it: %+v", v.Checklist)
	}

	// Skipping ends the guide for good; seeing what's new ends it too.
	r.switchTo(t, ids["noor"])
	r.do(t, "PUT", "/v1/me/onboarding", `{"skip":true,"news_seen":"W93"}`)
	if v = r.onboarding(t); v.Guide.Show || len(v.News.Lines) != 0 {
		t.Fatalf("after skipping and seeing what's new: %+v", v)
	}
	r.do(t, "PUT", "/v1/me/onboarding", `{"restart":true}`)
	if v = r.onboarding(t); !v.Guide.Show {
		t.Fatalf("restarted, the guide shows again: %+v", v.Guide)
	}

	// A steward has the steward's items; an operator sees the admin lines of what's new.
	r.switchTo(t, ids["ann"])
	v = r.onboarding(t)
	admin := false
	for _, l := range v.News.Lines {
		admin = admin || l.Audience == "admin"
	}
	if v.Checklist.Role != "steward" || !admin {
		t.Fatalf("the admin and steward's view: %+v", v)
	}
}

// SB-9403 (LAW-01): starters are offered only where the person could get a source now.
func TestStartersThroughARunningCell(t *testing.T) {
	r, ids := startSeeded(t)
	starters := func() map[string][]string {
		code, out := r.do(t, "GET", "/v1/me/starters", "")
		var v struct {
			Spaces []struct {
				Space    string
				Starters []struct{ Question, From string }
			}
		}
		if code != 200 || json.Unmarshal([]byte(out), &v) != nil {
			t.Fatalf("starters: %d %s", code, out)
		}
		m := map[string][]string{}
		for _, s := range v.Spaces {
			for _, q := range s.Starters {
				m[s.Space] = append(m[s.Space], q.Question)
			}
		}
		return m
	}
	r.switchTo(t, ids["sam"])
	got := starters()
	if len(got["support"]) == 0 {
		t.Fatalf("a support member sees no support starters: %v", got)
	}
	if _, ok := got["finance"]; ok {
		t.Fatalf("a support member is offered finance's starters: %v", got)
	}
	// A steward hides one; it's gone for everyone.
	hide := got["support"][0]
	r.switchTo(t, ids["sam"])
	if code, _ := r.do(t, "PUT", "/v1/spaces/support/starters/hidden", `{"question":`+jsonString(hide)+`,"hide":true}`); code != 403 {
		t.Fatalf("a member hid a starter: %d", code)
	}
	r.switchTo(t, ids["sue"])
	if code, out := r.do(t, "PUT", "/v1/spaces/support/starters/hidden", `{"question":`+jsonString(hide)+`,"hide":true}`); code != 200 {
		t.Fatalf("the steward hiding a starter: %d %s", code, out)
	}
	r.switchTo(t, ids["sam"])
	for _, q := range starters()["support"] {
		if q == hide {
			t.Fatalf("a hidden starter is still offered: %q", q)
		}
	}
}

// SB-9406 (LAW-50 proposed): the help space answers about Second Brain from its manual; a
// company answer never cites the manual, and a help answer never cites the company.
func TestHelpSpaceThroughARunningCell(t *testing.T) {
	r, ids := startSeeded(t)
	r.switchTo(t, ids["sam"])
	code, out := r.do(t, "POST", "/v1/manual/ask", `{"question":"How do I save an answer and share it?"}`)
	if code != 200 || !strings.Contains(out, "help:sb-") || strings.Contains(out, "docs:") {
		t.Fatalf("a help answer: %d %s", code, out)
	}
	if strings.Contains(out, "help:sb-cell.5") || strings.Contains(out, "help:sb-selfhost.7") {
		t.Fatalf("a member's help answer cites an operator's page: %s", out)
	}
	_, out = r.do(t, "POST", "/v1/ask", `{"question":"How do I save an answer and share it?","fresh":true}`)
	if strings.Contains(out, "help:") {
		t.Fatalf("a company answer cites the manual: %s", out)
	}
}
