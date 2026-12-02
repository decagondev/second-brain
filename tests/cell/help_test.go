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

	"example.com/second-brain/internal/adapters/connectors/hubspot/hubspottest"
	"example.com/second-brain/internal/adapters/connectors/linear/lineartest"
	"example.com/second-brain/internal/adapters/oidc/oidctest"
	"example.com/second-brain/internal/cell/ingestsvc"
	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/cell/wire/celltest"
	"example.com/second-brain/internal/core/ask"
)

// SB-8701 to SB-8707 through a running cell. The help page, with no sign-in, answers how to
// export from the note cleared for customers and never from the internal runbook; a question
// only the runbook covers offers a person first. A link for Gamma Parts shows its open ticket
// and the commitment its holder said to tell it, and ends when revoked. A handover lands in
// the support lead's queue on the role's promise. sb kill customers pauses the page, and the
// served view counts it all with no question text.
func TestServeCustomersDirectlyThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	for path, text := range map[string]string{
		"Support/.acl":                  "read domain:acme.example\n",
		"Support/roles/support-lead.md": "---\ntype: role\nholders: sam@acme.example\n---\n# Support lead\n\n- Answer customer tickets and exports questions [triggers: request] [within: 4h]\n",
		"Support/export-runbook.md":     "Export runbook: the CSV export job runs on host exp-1 and restarts at midnight.",
		"notes/support/.acl":            "read domain:acme.example\n",
		"notes/support/export.md":       "---\naudience: customers\n---\n# Export to CSV\n\nTo export to CSV, open Reports and press Export to CSV.",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().UTC() // wall clock ok: fixture dates relative to today
	due := now.AddDate(0, 0, 10).Format(time.DateOnly)
	lin, hub := lineartest.New(), hubspottest.New()
	t.Cleanup(lin.Server.Close)
	t.Cleanup(hub.Server.Close)
	lin.AddUser("U1", "sam@acme.example", false)
	lin.AddTeam("T1", "SUP", false, "U1")
	lin.Put("i2", "T1", "Gamma Parts export broken", "Gamma Parts can't export. We'll have the export fixed by "+due+".")
	lin.Tag("i2", nil, "Todo", "unstarted")
	hub.AddUser("h1", "sam@acme.example", "r_sales", false)
	hub.Put("companies/c1", "Gamma Parts", "Buys freight capacity each quarter.", hub.Owner("sam@acme.example"), "")
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, customersManifest, map[string]string{"connectors/tickets": lin.Key,
			"connectors/crm": `{"token": "` + hub.Token + `", "roles": {"r_sales": "owned"}}`})
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}, "tickets": {Base: lin.Endpoint()}, "crm": {Base: hub.Base()}}
		cfg.Help = &ask.HelpConfig{Spaces: []string{"support"}, Title: "Acme help", PerAddress: 12}
		return cfg
	})
	r.signIn(t, "sam")
	sam := r.idp.User
	for _, name := range []string{"support", "support-leads", "sb-operators"} {
		if code, body := r.do(t, "POST", "/scim/v2/Groups", `{"displayName":"`+name+`","members":[{"value":"`+sam+`"}]}`,
			"Authorization", "Bearer scim-token", "Content-Type", "application/scim+json"); code != http.StatusCreated {
			t.Fatalf("SCIM group: %d %s", code, body)
		}
	}
	ctx := context.Background()
	if fails := (&ingestsvc.Service{Cell: r.cell, Alert: &alerts{}}).SyncAll(ctx); len(fails) > 0 {
		t.Fatal(fails)
	}
	if err := r.cell.Kill.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	helpAsk := func(body string) (int, ask.HelpResponse, string) {
		t.Helper()
		code, out := r.do(t, "POST", "/v1/help/ask", body)
		var a ask.HelpResponse
		_ = json.Unmarshal([]byte(out), &a)
		return code, a, out
	}

	// SB-8701: the page, and an answer from cleared knowledge only.
	if code, out := r.do(t, "GET", "/help", ""); code != 200 || !strings.Contains(out, "Acme help") || !strings.Contains(out, "/help/help.js") {
		t.Fatalf("help page: %d %s", code, out)
	}
	code, a, out := helpAsk(`{"question":"How do I export to CSV?"}`)
	if code != 200 || len(a.Claims) == 0 || a.Nothing || strings.Contains(out, "runbook") || strings.Contains(out, "exp-1") || !strings.Contains(out, "notes/support/export.md") {
		t.Fatalf("export answer: %d %s", code, out)
	}
	if a.Person.First || strings.Contains(out, "owner") {
		t.Fatalf("a plain answer put a person first, or named an owner: %s", out)
	}
	// SB-8703: what only the runbook covers is nothing; a person first.
	code, a, out = helpAsk(`{"question":"When does host exp-1 restart?"}`)
	if code != 200 || !a.Nothing || len(a.Claims) != 0 || !a.Person.First || a.Person.Why != ask.WhyNothingCleared || strings.Contains(out, "midnight") {
		t.Fatalf("runbook question: %d %s", code, out)
	}
	if _, a, _ := helpAsk(`{"question":"I want to cancel, this is unacceptable"}`); a.Person.Why != ask.WhyUpset {
		t.Fatalf("an upset customer: %+v", a.Person)
	}

	// SB-8702: a link for Gamma Parts, with the commitment sam said to tell it.
	x := r.cell.Parts().Stewards
	if _, err := x.FindCommitments(ctx, now); err != nil {
		t.Fatal(err)
	}
	_, listed := r.do(t, "GET", "/v1/spaces/support/commitments", "")
	var cl ask.CommitmentList
	if err := json.Unmarshal([]byte(listed), &cl); err != nil || len(cl.Items) != 1 {
		t.Fatalf("commitments: %s", listed)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/support/commitments/"+cl.Items[0].ID, `{"confirm":true,"tell":true}`); code != 200 {
		t.Fatalf("confirm: %d %s", code, out)
	}
	code, out = r.do(t, "POST", "/v1/spaces/support/customer-links", `{"account":"crm:companies/c1"}`)
	var link ask.CustomerLinkView
	if err := json.Unmarshal([]byte(out), &link); err != nil || code != 200 || link.Token == "" || link.Name != "Gamma Parts" {
		t.Fatalf("link: %d %s", code, out)
	}
	code, out = r.do(t, "GET", "/v1/help/requests?k="+link.Token, "")
	var reqs ask.HelpRequests
	if err := json.Unmarshal([]byte(out), &reqs); err != nil || code != 200 || reqs.Account != "Gamma Parts" || len(reqs.Tickets) != 1 ||
		len(reqs.Commitments) != 1 || reqs.Commitments[0].Due.Format(time.DateOnly) != due {
		t.Fatalf("requests: %d %s", code, out)
	}
	if code, _ := r.do(t, "GET", "/v1/help/requests?k="+link.Token+"x", ""); code != http.StatusForbidden {
		t.Fatalf("a tampered link: %d", code)
	}
	code, a, out = helpAsk(`{"question":"Is the Gamma Parts export broken fixed?","link":"` + link.Token + `"}`)
	if code != 200 || a.Account != "Gamma Parts" || !strings.Contains(out, "tickets:") {
		t.Fatalf("an ask behind the link: %d %s", code, out)
	}

	// SB-8703: a handover on the support lead's 4-hour promise.
	code, out = r.do(t, "POST", "/v1/help/person", `{"question":"My export is still broken","link":"`+link.Token+`"}`)
	var hp ask.HelpPersonResponse
	if err := json.Unmarshal([]byte(out), &hp); err != nil || code != 200 || hp.Hours != 4 || !strings.Contains(hp.Text, "4 working hours") {
		t.Fatalf("handover: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/help/person", `{"question":"Help"}`); code != http.StatusBadRequest {
		t.Fatalf("a handover with no way to reply: %d %s", code, out)
	}
	if code, out := r.do(t, "DELETE", "/v1/spaces/support/customer-links/"+link.ID, ""); code != 200 {
		t.Fatalf("revoke: %d %s", code, out)
	}
	if code, _ := r.do(t, "GET", "/v1/help/requests?k="+link.Token, ""); code != http.StatusForbidden {
		t.Fatalf("a revoked link: %d", code)
	}

	// SB-8706: sb kill customers pauses the page.
	if code, out := r.do(t, "POST", "/v1/admin/kill", `{"scope":"customers","reason":"drill"}`); code != 200 {
		t.Fatalf("kill customers: %d %s", code, out)
	}
	if err := r.cell.Kill.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	if _, a, out := helpAsk(`{"question":"How do I export to CSV?"}`); len(a.Claims) != 0 || a.Person.Why != ask.HelpPaused {
		t.Fatalf("paused: %s", out)
	}

	// SB-8707: counted, with no question text.
	code, out = r.do(t, "GET", "/v1/spaces/support/customers/served", "")
	var sv ask.ServedView
	if err := json.Unmarshal([]byte(out), &sv); err != nil || code != 200 || sv.Answered < 2 || sv.Nothing < 1 || sv.Paused != 1 || len(sv.Handed) != 1 ||
		strings.Contains(out, "exp-1") || strings.Contains(out, "cancel") {
		t.Fatalf("served: %d %s", code, out)
	}

	// SB-8701: past help.per_address a minute, ERATE.
	for i := 0; i < 12; i++ {
		if code, _ := r.do(t, "POST", "/v1/help/ask", `{"question":"x"}`); code == http.StatusTooManyRequests {
			return
		}
	}
	t.Fatal("no limit on one address")
}
