package cell

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/second-brain/internal/adapters/oidc/oidctest"
	"example.com/second-brain/internal/cell/ingestsvc"
	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/cell/wire/celltest"
	"example.com/second-brain/internal/core/ask"
)

// SB-7401 to SB-7406 through a running cell. Without a grant, the support head's ticket waits
// for its person's tap on that payload; a grant for a payment is refused; with a grant at
// level 2 an internal reply waits its hold, is stopped in it and never runs, and the next runs
// after the hold with a receipt naming the grant; a ticket is undone, which drops the head's
// level to 0 and proposes an eval case; a reply missing the step's required ticket number
// fails the checker and goes to the person; an uncited act is refused by code; a tool not in
// the registry is EPERM; mail-send can't reach level 2; and three edits taking out the same
// promise propose one rule.
func TestAgentsThatActThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	files := map[string]string{
		"Sup/roles/support-lead.md": "---\ntype: role\nholders: kim@acme.example\nagent: head-support\n---\n# Support lead\n",
		"Sup/queue.md":              "---\ntype: decision\n---\n# Payments queue\n\nThe payments queue was fixed on Friday under OPS-17.\n",
	}
	for path, text := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(share, filepath.Dir(path), ".acl"), []byte("read domain:acme.example\nowner kim@acme.example\n"), 0o644)
	}
	m := `tenant: acme-logistics
channel: stable
idp: oidc://login.acme.example
region: eu
connectors: { docs: folder }
agents: [ask]
spaces:
  support:
    template: support
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    requests: { categories: [Payments], due_days: 2 }
    scope: { docs: ["/Sup/**"] }
`
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, m, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		return cfg
	})
	ctx := context.Background()
	ids := map[string]string{}
	for _, n := range []string{"sam", "kim", "lee"} {
		r.signIn(t, n)
		ids[n] = r.idp.User
	}
	as := func(name string) {
		t.Helper()
		r.idp.User = ids[name]
		if code, body := r.do(t, "GET", "/login", ""); code != http.StatusNotFound {
			t.Fatalf("sign-in as %s: %d %s", name, code, body)
		}
	}
	for name, members := range map[string][]string{"all": {"sam", "kim", "lee"}, "leads": {"sam"}} {
		var ms []string
		for _, x := range members {
			ms = append(ms, `{"value":"`+ids[x]+`"}`)
		}
		if code, body := r.do(t, "POST", "/scim/v2/Groups", `{"displayName":"`+name+`","members":[`+strings.Join(ms, ",")+`]}`,
			"Authorization", "Bearer scim-token", "Content-Type", "application/scim+json"); code != http.StatusCreated {
			t.Fatalf("SCIM group: %d %s", code, body)
		}
	}
	if fails := (&ingestsvc.Service{Cell: r.cell, Alert: &alerts{}}).SyncAll(ctx); len(fails) > 0 {
		t.Fatal(fails)
	}
	as("kim")
	if code, out := r.do(t, "PUT", "/v1/me/agents/support/support-lead", ""); code != 200 {
		t.Fatalf("let it work: %d %s", code, out)
	}
	// An item with a result for kim to act on: a request she answers, drafted by the head.
	item := func(text string) string {
		t.Helper()
		as("lee")
		code, out := r.do(t, "POST", "/v1/spaces/support/requests", `{"category":"Payments","text":"`+text+`"}`)
		var res struct{ Work string }
		if err := json.Unmarshal([]byte(out), &res); err != nil || code != 200 || res.Work == "" {
			t.Fatalf("request: %d %s", code, out)
		}
		as("kim")
		if code, out := r.do(t, "POST", "/v1/me/work/"+res.Work+"/answer", `{"text":"Use the queue note."}`); code != 200 {
			t.Fatalf("answer: %d %s", code, out)
		}
		return res.Work
	}
	act := func(work, body string) (int, ask.AgentAct, string) {
		t.Helper()
		code, out := r.do(t, "POST", "/v1/me/work/"+work+"/act", body)
		var a ask.AgentAct
		_ = json.Unmarshal([]byte(out), &a)
		return code, a, out
	}

	// SB-7405: a tool not in the registry is EPERM; without a grant a ticket waits for one tap.
	w1 := item("Is the payments queue fixed?")
	if code, _, _ := act(w1, `{"tool":"wire-money","target":"x"}`); code != http.StatusForbidden {
		t.Fatalf("a tool not in the registry: %d", code)
	}
	code, a1, out := act(w1, `{"tool":"linear-issue","target":"SUP","payload":{"fields":{"ticket.priority":"high"}}}`)
	if code != 200 || a1.State != ask.ActProposed || a1.Level != 0 || a1.Grant != "" {
		t.Fatalf("a ticket without a grant: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/me/acts/"+a1.ID+"/do", `{"payload_sha256":"0000"}`); code != http.StatusBadRequest {
		t.Fatalf("a tap on another payload: %d %s", code, out)
	}
	code, out = r.do(t, "POST", "/v1/me/acts/"+a1.ID+"/do", `{"payload_sha256":"`+a1.PayloadSHA256+`"}`)
	if err := json.Unmarshal([]byte(out), &a1); err != nil || code != 200 || a1.State != ask.ActRan || a1.Receipt == "" || len(r.cell.RecordedTool("linear-issue").Acts()) != 1 {
		t.Fatalf("tapped: %d %s", code, out)
	}

	// SB-7401: a grant for a payment, and mail-send at level 2, are refused.
	grant := `{"action":"%s","limits":{"per_day":2,"audience":"internal","domains":["acme.example"]},"days":30,"reason":"Internal replies","hold_minutes":15}`
	for _, a := range []string{"payment", "mail-send"} {
		if code, out := r.do(t, "POST", "/v1/me/agents/support/support-lead/grants", strings.Replace(grant, "%s", a, 1)); code != http.StatusBadRequest {
			t.Fatalf("a grant for %s: %d %s", a, code, out)
		}
	}
	if code, out := r.do(t, "PUT", "/v1/me/agents/support/support-lead/level", `{"action":"mail-send","level":2}`); code != http.StatusBadRequest {
		t.Fatalf("mail-send at level 2: %d %s", code, out)
	}
	as("lee")
	if code, _ := r.do(t, "POST", "/v1/me/agents/support/support-lead/grants", strings.Replace(grant, "%s", "note-reply", 1)); code != http.StatusForbidden {
		t.Fatalf("lee signed kim's grant: %d", code)
	}
	as("kim")
	code, out = r.do(t, "POST", "/v1/me/agents/support/support-lead/grants", strings.Replace(grant, "%s", "note-reply", 1))
	var g ask.Grant
	if err := json.Unmarshal([]byte(out), &g); err != nil || code != 200 || g.SHA256 == "" {
		t.Fatalf("grant: %d %s", code, out)
	}
	for lv := 1; lv <= 2; lv++ {
		if code, out := r.do(t, "PUT", "/v1/me/agents/support/support-lead/level", `{"action":"note-reply","level":`+string(rune('0'+lv))+`}`); code != 200 {
			t.Fatalf("level %d: %d %s", lv, code, out)
		}
	}

	// SB-7403: a reply within the grant waits its hold; kim stops it and it never runs.
	w2 := item("When was the payments queue fixed?")
	reply := func(work string) string {
		_, out := r.do(t, "GET", "/v1/me/work", "")
		var ws struct{ Items []ask.WorkView }
		_ = json.Unmarshal([]byte(out), &ws)
		for _, it := range ws.Items {
			if it.ID == work {
				return it.Result.Text
			}
		}
		return ""
	}
	_ = reply(w2)
	var lw ask.WorkItem
	all, _ := r.cell.Parts().Stewards.Work.WorkIn(ctx, "acme-logistics", "support")
	for _, w := range all {
		if w.ID == w2 {
			lw = w
		}
	}
	code, a2, out := act(w2, `{"tool":"note-reply","target":"`+lw.Source+`"}`)
	if code != 200 || a2.State != ask.ActHeld || a2.Grant != g.ID || a2.HoldUntil.Before(time.Now().Add(14*time.Minute)) {
		t.Fatalf("held: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/me/acts/"+a2.ID+"/stop", ""); code != 200 || !strings.Contains(out, `"state":"stopped"`) {
		t.Fatalf("stop: %d %s", code, out)
	}
	if _, err := r.cell.RunBusiness(ctx, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if a, _, _ := r.cell.Parts().Stewards.Work.GetAct(ctx, "acme-logistics", a2.ID); a.State != ask.ActStopped || a.Receipt != "" {
		t.Fatalf("a stopped act ran: %+v", a)
	}
	// The next one runs after its hold, with a receipt that names the grant and the checks.
	w3 := item("Is OPS-17 done?")
	all, _ = r.cell.Parts().Stewards.Work.WorkIn(ctx, "acme-logistics", "support")
	for _, w := range all {
		if w.ID == w3 {
			lw = w
		}
	}
	_, a3, out := act(w3, `{"tool":"note-reply","target":"`+lw.Source+`"}`)
	if a3.State != ask.ActHeld {
		t.Fatalf("held again: %s", out)
	}
	if _, err := r.cell.RunBusiness(ctx, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	a3, _, _ = r.cell.Parts().Stewards.Work.GetAct(ctx, "acme-logistics", a3.ID)
	if a3.State != ask.ActRan || !strings.HasPrefix(a3.Receipt, "reply:") || a3.Grant != g.ID || len(a3.Checks) < 3 || len(a3.Cites) == 0 || a3.User != ids["kim"] {
		t.Fatalf("the receipt: %+v", a3)
	}

	// Every act ran through the tool bus: its Executing row ahead names its person's approval,
	// the tap or the grant, and the stopped one has none.
	execs := map[string]string{}
	rows, err := r.cell.Audit.Store.Range(ctx, 1, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Kind == "tool_call" && row.State == "Executing" {
			execs[row.Subject] = row.Approval
		}
	}
	if execs[a1.ID] != "tap:"+ids["kim"] || execs[a3.ID] != "grant:"+g.ID || execs[a2.ID] != "" {
		t.Fatalf("the acts' Executing rows: %v", execs)
	}

	// SB-7402, SB-7406: kim undoes the ticket; the head's level for it drops to 0 at once and an
	// eval case is proposed.
	if code, out := r.do(t, "PUT", "/v1/me/agents/support/support-lead/level", `{"action":"linear-issue","level":1}`); code != 200 {
		t.Fatalf("ticket level: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/me/acts/"+a1.ID+"/undo", ""); code != 200 || !strings.Contains(out, `"state":"undone"`) {
		t.Fatalf("undo: %d %s", code, out)
	}
	if !r.cell.RecordedTool("linear-issue").Undone(a1.Receipt) {
		t.Fatal("the ticket wasn't closed")
	}
	if _, out := r.do(t, "GET", "/v1/spaces/me/questions", ""); !strings.Contains(out, "Add an eval case") {
		t.Fatalf("no eval case proposed: %s", out)
	}
	if n, _ := r.cell.Parts().Stewards.LevelOf(ctx, "support", "head-support", "linear-issue"); n != 0 {
		t.Fatalf("an undo left the ticket's level at %d", n)
	}
	if n, _ := r.cell.Parts().Stewards.LevelOf(ctx, "support", "head-support", "note-reply"); n != 2 {
		t.Fatalf("an undo of a ticket dropped the reply's level: %d", n)
	}

	// SB-7404: an uncited act is refused by code; a reply missing the ticket number goes to kim.
	// (The head's drafts always cite here, so the refusal is checked by its code path.)
	if _, err := r.cell.Parts().Stewards.ProposeAct(ctx, ask.WorkItem{ID: "wk_x", Space: "support", Role: "support-lead"}, "chat-post", "#support", []byte(`{"text":"Fixed."}`), nil, ""); err == nil {
		t.Fatal("an uncited act passed")
	}
	a4, err := r.cell.Parts().Stewards.ProposeAct(ctx, ask.WorkItem{ID: w3, Space: "support", Role: "support-lead"}, "note-reply", lw.Source,
		[]byte(`{"text":"The queue is fixed."}`), []string{"docs:Sup/queue.md@1"}, `the reply names "OPS-17"`)
	if err != nil || a4.State != ask.ActProposed || a4.Checker == nil || a4.Checker.Pass || !strings.Contains(a4.Why, "checker") {
		t.Fatalf("the checker: %+v %v", a4, err)
	}

	// SB-7406: three edits that take out the same promise propose one rule to the stewards.
	for i, q := range []string{"Is the queue fixed now?", "Is the queue still fixed?", "Was the queue fixed?"} {
		w := item(q)
		before := reply(w)
		if before == "" {
			t.Fatalf("edit %d: no result", i)
		}
		edited := before + " We promise it stays fixed."
		if code, out := r.do(t, "POST", "/v1/me/work/"+w+"/accept", `{"text":`+jsonString(edited)+`}`); code != 200 {
			t.Fatalf("accept %d: %d %s", i, code, out)
		}
		_ = edited
	}
	as("sam")
	_, out = r.do(t, "GET", "/v1/spaces/support/questions", "")
	if strings.Count(out, "Propose a rule") != 0 {
		t.Fatalf("adding words proposed a rule: %s", out)
	}
	as("kim")
	for _, q := range []string{"Is the queue fixed today?", "Is the queue fixed again?", "Is the queue fixed yet?"} {
		w := item(q)
		before := reply(w) + " We promise delivery."
		if err := r.cell.Parts().Stewards.Edited(ctx, "support", w, before, strings.Replace(before, " We promise delivery.", "", 1)); err != nil {
			t.Fatal(err)
		}
	}
	as("sam")
	_, out = r.do(t, "GET", "/v1/spaces/support/questions", "")
	if strings.Count(out, "Propose a rule: never_words: [promise]") != 1 {
		t.Fatalf("the rule proposal: %s", out)
	}
}
