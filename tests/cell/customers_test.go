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

const customersManifest = `tenant: acme-logistics
channel: stable
idp: oidc://login.acme.example
region: eu
connectors: { docs: folder, tickets: linear, crm: hubspot }
agents: [ask]
notes: true
spaces:
  support:
    template: support
    label: public
    agents: [ask]
    members: [group:support]
    stewards: [group:support-leads]
    renewal_days: 60
    scope: { docs: ["/Support/**", "/notes/support/**"], tickets: [SUP], crm: ["*"] }
`

// SB-8501 to SB-8507 through a running cell. A ticket's "we'll have it fixed by" is proposed
// to the support lead's holder, confirmed, and kept when the ticket closes. Gamma Parts'
// account shows its open ticket, its commitment and its renewal; 60 days before the renewal
// its holder gets the brief. A reply drafted for a customer cites only the note cleared for
// customers, the internal runbook kept under Internal: don't send. Three questions nothing
// cleared answered last month become a cleared-note draft.
func TestKeepPromisesToCustomersThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	for path, text := range map[string]string{
		"Support/.acl":                  "read domain:acme.example\n",
		"Support/roles/support-lead.md": "---\ntype: role\nholders: sam@acme.example\n---\n# Support lead\n\n- Answer customer tickets and keep what we promise accounts at renewal\n",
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
	now := time.Now().UTC()
	due := now.AddDate(0, 0, 10).Format(time.DateOnly)
	renewal := now.AddDate(0, 0, 30).Format(time.DateOnly)
	lin, hub := lineartest.New(), hubspottest.New()
	t.Cleanup(lin.Server.Close)
	t.Cleanup(hub.Server.Close)
	lin.AddUser("U1", "sam@acme.example", false)
	lin.AddTeam("T1", "SUP", false, "U1")
	lin.Put("i2", "T1", "Gamma Parts export broken", "Gamma Parts can't export. We'll have the export fixed by "+due+".")
	lin.Tag("i2", nil, "Todo", "unstarted")
	hub.AddUser("h1", "sam@acme.example", "r_sales", false)
	hub.Put("companies/c1", "Gamma Parts", "Buys freight capacity each quarter.\nRenewal date: "+renewal, hub.Owner("sam@acme.example"), "")
	hub.SetDomain("companies/c1", "gamma-parts.example")
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, customersManifest, map[string]string{"connectors/tickets": lin.Key,
			"connectors/crm": `{"token": "` + hub.Token + `", "roles": {"r_sales": "owned"}}`})
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}, "tickets": {Base: lin.Endpoint()}, "crm": {Base: hub.Base()}}
		return cfg
	})
	r.signIn(t, "sam")
	sam := r.idp.User
	for _, name := range []string{"support", "support-leads"} {
		if code, body := r.do(t, "POST", "/scim/v2/Groups", `{"displayName":"`+name+`","members":[{"value":"`+sam+`"}]}`,
			"Authorization", "Bearer scim-token", "Content-Type", "application/scim+json"); code != http.StatusCreated {
			t.Fatalf("SCIM group: %d %s", code, body)
		}
	}
	ctx := context.Background()
	svc := &ingestsvc.Service{Cell: r.cell, Alert: &alerts{}}
	sync := func() {
		t.Helper()
		if fails := svc.SyncAll(ctx); len(fails) > 0 {
			t.Fatal(fails)
		}
	}
	sync()
	x := r.cell.Parts().Stewards

	// SB-8501: the ticket's promise is proposed to sam, once.
	ns, err := x.FindCommitments(ctx, now)
	if err != nil || len(ns) != 1 || ns[0].To[0] != sam || !strings.Contains(ns[0].Text, "Gamma Parts") {
		t.Fatalf("found: %+v %v", ns, err)
	}
	if ns, err := x.FindCommitments(ctx, now); err != nil || len(ns) != 0 {
		t.Fatalf("proposed twice: %+v %v", ns, err)
	}
	code, out := r.do(t, "GET", "/v1/spaces/support/commitments", "")
	var list ask.CommitmentList
	if err := json.Unmarshal([]byte(out), &list); err != nil || code != 200 || len(list.Items) != 1 || list.Items[0].State != ask.CommitProposed ||
		list.Items[0].Role != "support-lead" || list.Items[0].Due.Format(time.DateOnly) != due || !strings.Contains(list.Items[0].Sentence, "fixed by") {
		t.Fatalf("commitments: %d %s", code, out)
	}
	id := list.Items[0].ID
	if code, out := r.do(t, "POST", "/v1/spaces/support/commitments/"+id, `{"confirm":true}`); code != 200 || !strings.Contains(out, `"state":"confirmed"`) {
		t.Fatalf("confirm: %d %s", code, out)
	}

	// SB-8503: the account at a glance.
	code, out = r.do(t, "GET", "/v1/accounts/companies/c1?space=support", "")
	var acct ask.AccountView
	if err := json.Unmarshal([]byte(out), &acct); err != nil || code != 200 || acct.Name != "Gamma Parts" || acct.Renewal != renewal ||
		len(acct.Tickets) != 1 || len(acct.Commitments) != 1 || acct.LastContact == "" {
		t.Fatalf("account: %d %s", code, out)
	}

	// SB-8504: 60 days before the renewal, sam's brief, once.
	ns, err = x.Renewals(ctx, now)
	if err != nil || len(ns) != 1 || !strings.HasPrefix(ns[0].Key, "renewal/crm:companies/c1/") {
		t.Fatalf("renewals: %+v %v", ns, err)
	}
	if ns, err := x.Renewals(ctx, now); err != nil || len(ns) != 0 {
		t.Fatalf("a second brief: %+v %v", ns, err)
	}

	// SB-8502: the ticket closes, and the commitment is kept.
	lin.Tag("i2", nil, "Done", "completed")
	sync()
	if _, err := x.Commitments(ctx, now); err != nil {
		t.Fatal(err)
	}
	code, out = r.do(t, "GET", "/v1/spaces/support/commitments", "")
	if code != 200 || !strings.Contains(out, `"state":"kept"`) || !strings.Contains(out, "closed") {
		t.Fatalf("kept: %d %s", code, out)
	}
	if code, out := r.do(t, "GET", "/v1/spaces/support/promises", ""); code != 200 || !strings.Contains(out, `"role":"support-lead","due":1,"kept":1`) {
		t.Fatalf("the month's commitments: %d %s", code, out)
	}

	// SB-8505, SB-8506: a customer reply cites only the cleared note.
	s, err := r.cell.ScopeAs(ctx, sam, ask.SpaceKey("support"))
	if err != nil {
		t.Fatal(err)
	}
	sq, err := x.AgentDraftFor(ask.WithCustomer(ctx), s, ask.DraftMail, "Mail: export to CSV", ask.Request{Question: "How do I export to CSV? Is the CSV export job on exp-1 running?"}, "")
	if err != nil {
		t.Fatal(err)
	}
	send, _, _ := strings.Cut(sq.Thread.Text, ask.InternalHeading)
	if !sq.Thread.Customer || strings.Contains(send, "exp-1") || strings.Contains(send, "runbook") {
		t.Fatalf("a customer reply with internal knowledge: %q", sq.Thread.Text)
	}

	// SB-8507: three questions nothing cleared answered last month become one draft.
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	for i, q := range []string{"Ticket: Pallet labels in Welsh?", "Ticket: pallet labels Welsh", "Ticket: Welsh pallet labels"} {
		if err := r.cell.Traces.PutStewardQuestion(ctx, ask.StewardQuestion{ID: "qs_gap" + string(rune('a'+i)), Tenant: "acme-logistics", Asker: sam, Space: ask.SpaceKey("support"),
			At: first.Add(time.Duration(i+1) * time.Hour), Question: q, Thread: &ask.SavedThread{Kind: ask.DraftServiceRequest, Customer: true, NothingCleared: true}}); err != nil {
			t.Fatal(err)
		}
	}
	nextMonth := first.AddDate(0, 1, 0).Add(8 * time.Hour)
	ns, err = x.CustomerGaps(ctx, nextMonth)
	if err != nil || len(ns) != 1 || !strings.Contains(ns[0].Text, "3 times") {
		t.Fatalf("gaps: %+v %v", ns, err)
	}
	if ns, err := x.CustomerGaps(ctx, nextMonth); err != nil || len(ns) != 0 {
		t.Fatalf("drafted twice: %+v %v", ns, err)
	}
}
