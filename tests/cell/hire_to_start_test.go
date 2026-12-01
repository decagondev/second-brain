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

// SB-8201 through a running cell. People, IT and Finance each hire a job agent through its
// proposal: a request its head does first and a steward answers, a rehearsal over it, the
// induction pack its holder confirms, a knowledge check that passes, and the decider's yes.
// Then the hire-to-start procedure runs through all three, each step as its own job agent's
// person, on probation; with IT's agent taken off its role, its step is its holder's to do.
func TestHireToStartWithHiredAgentsThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	coordinator := "---\ntype: role\nholders: pat@acme.example\nagent: job-onboarding\nreports_to: people-lead\n---\n# Onboarding coordinator\n\n- Send offer letters [triggers: request:starters]\n"
	helpdesk := "---\ntype: role\nholders: ivy@acme.example\nagent: job-helpdesk\nreports_to: it-lead\n---\n# IT helpdesk\n\n- Order starters' laptops [triggers: request:equipment]\n"
	payroll := "---\ntype: role\nholders: fred@acme.example\nagent: job-accounts-payable\nreports_to: controller\n---\n# Payroll clerk\n\n- Set up payroll for starters [triggers: request:payroll]\n"
	files := map[string]string{
		"Ppl/roles/people-lead.md": "---\ntype: role\nholders: pia@acme.example\nagent: head-people\n---\n# People lead\n",
		"Ppl/roles/coordinator.md": coordinator,
		"Ppl/procedures/hire.md": "---\ntype: procedure\nowner: role:people-lead\n---\n# Hire to start\n\n1. Send the offer letter [agent role:ppl/coordinator] [sources: Ppl/offer.md]\n" +
			"2. Order the starter's laptop [agent role:it/helpdesk] [sources: It/laptops.md] (after: 1)\n3. Set up the starter's payroll [agent role:fin/payroll] [sources: Fin/payroll.md] (after: 2)\n",
		"Ppl/offer.md":            "# Offer letters\n\nThe offer letter is sent from the people team on the day the hire is approved.\n",
		"It/roles/it-lead.md":     "---\ntype: role\nholders: ian@acme.example\nagent: head-it-security\n---\n# IT lead\n",
		"It/roles/helpdesk.md":    helpdesk,
		"It/laptops.md":           "# Laptops\n\nA starter's laptop is ordered from the standard catalogue five working days before they start.\n",
		"Fin/roles/controller.md": "---\ntype: role\nholders: fay@acme.example\nagent: head-finance\n---\n# Controller\n",
		"Fin/roles/payroll.md":    payroll,
		"Fin/payroll.md":          "# Payroll set-up\n\nA starter is added to payroll by the payroll team before the first pay run after they start.\n",
	}
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(share, filepath.Dir(path), ".acl"), []byte("read domain:acme.example\nowner pia@acme.example\n"), 0o644)
	}
	for path, text := range files {
		write(path, text)
	}
	m := `tenant: acme-logistics
channel: stable
idp: oidc://login.acme.example
region: eu
connectors: { docs: folder }
agents: [ask]
notes: true
spaces:
  ppl:
    template: people
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    requests: { categories: [Starters], due_days: 2 }
    scope: { docs: ["/Ppl/**", "/notes/ppl/**"] }
  it:
    template: it-security
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    requests: { categories: [Equipment], due_days: 2 }
    scope: { docs: ["/It/**", "/notes/it/**"] }
  fin:
    template: finance
    label: internal
    members: [group:all]
    stewards: [group:leads]
    agents: []
    requests: { categories: [Payroll], due_days: 2 }
    scope: { docs: ["/Fin/**", "/notes/fin/**"] }
`
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, m, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		return cfg
	})
	ctx := context.Background()
	people := []string{"sam", "pia", "pat", "ian", "ivy", "fay", "fred", "lee"}
	ids := map[string]string{}
	for _, n := range people {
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
	for name, members := range map[string][]string{"all": people, "leads": {"sam"}} {
		var ms []string
		for _, x := range members {
			ms = append(ms, `{"value":"`+ids[x]+`"}`)
		}
		if code, body := r.do(t, "POST", "/scim/v2/Groups", `{"displayName":"`+name+`","members":[`+strings.Join(ms, ",")+`]}`,
			"Authorization", "Bearer scim-token", "Content-Type", "application/scim+json"); code != http.StatusCreated {
			t.Fatalf("SCIM group: %d %s", code, body)
		}
	}
	sync := func() {
		t.Helper()
		if fails := (&ingestsvc.Service{Cell: r.cell, Alert: &alerts{}}).SyncAll(ctx); len(fails) > 0 {
			t.Fatal(fails)
		}
	}
	sync()
	for _, p := range []string{"pia:ppl/people-lead", "pat:ppl/coordinator", "ian:it/it-lead", "ivy:it/helpdesk", "fay:fin/controller", "fred:fin/payroll"} {
		who, path, _ := strings.Cut(p, ":")
		as(who)
		if code, out := r.do(t, "PUT", "/v1/me/agents/"+path, ""); code != 200 {
			t.Fatalf("let it work (%s): %d %s", p, code, out)
		}
	}

	// Each department hires its job agent through the whole proposal (SB-7504, SB-7901, SB-7902).
	hire := func(space, role, agent, category, question, query, doc, holder string) {
		t.Helper()
		as("lee")
		if code, out := r.do(t, "POST", "/v1/spaces/"+space+"/requests", `{"category":"`+category+`","text":"`+question+`"}`); code != 200 {
			t.Fatalf("%s request: %d %s", space, code, out)
		}
		as("sam")
		_, out := r.do(t, "GET", "/v1/search?space="+space+"&q="+query, "")
		var found struct{ Results []struct{ Cite string } }
		if err := json.Unmarshal([]byte(out), &found); err != nil {
			t.Fatal(err)
		}
		cite := ""
		for _, f := range found.Results {
			if strings.Contains(f.Cite, doc) {
				cite = f.Cite
			}
		}
		if cite == "" {
			t.Fatalf("%s search: %s", space, out)
		}
		_, out = r.do(t, "GET", "/v1/spaces/"+space+"/questions", "")
		var qs struct{ Items []ask.StewardItem }
		_ = json.Unmarshal([]byte(out), &qs)
		for _, q := range qs.Items {
			if q.Request != nil && q.Reply == nil {
				if code, out := r.do(t, "POST", "/v1/spaces/"+space+"/questions/"+q.ID+"/reply", `{"text":"Yes.","cites":["`+cite+`"]}`); code != 200 {
					t.Fatalf("%s reply: %d %s", space, code, out)
				}
			}
		}
		code, out := r.do(t, "POST", "/v1/spaces/"+space+"/heads/rehearse", `{"role":"`+role+`"}`)
		var rh ask.Rehearsal
		if err := json.Unmarshal([]byte(out), &rh); err != nil || code != 200 || rh.Head != agent || rh.Cases == 0 {
			t.Fatalf("%s rehearse: %d %s", space, code, out)
		}
		code, out = r.do(t, "POST", "/v1/spaces/"+space+"/roles/"+role+"/hire", `{"agent":"`+agent+`"}`)
		var h ask.Hire
		if err := json.Unmarshal([]byte(out), &h); err != nil || code != 200 {
			t.Fatalf("%s propose: %d %s", space, code, out)
		}
		as(holder)
		if code, out := r.do(t, "POST", "/v1/spaces/"+space+"/hires/"+h.ID+"/induction", ""); code != 200 {
			t.Fatalf("%s induction: %d %s", space, code, out)
		}
		if code, out := r.do(t, "PUT", "/v1/spaces/"+space+"/hires/"+h.ID+"/knowledge", `{"questions":[{"question":"`+question+`","expect":["docs:`+doc+`"]}]}`); code != 200 {
			t.Fatalf("%s knowledge: %d %s", space, code, out)
		}
		if code, out := r.do(t, "POST", "/v1/spaces/"+space+"/hires/"+h.ID+"/knowledge/run", ""); code != 200 || !strings.Contains(out, `"passed":1,"of":1`) {
			t.Fatalf("%s knowledge check: %d %s", space, code, out)
		}
		as("sam")
		code, out = r.do(t, "POST", "/v1/spaces/"+space+"/hires/"+h.ID+"/decide", `{"yes":true}`)
		if err := json.Unmarshal([]byte(out), &h); err != nil || code != 200 || h.State != ask.HireHired || !h.OnProbation(time.Now()) {
			t.Fatalf("%s hire: %d %s", space, code, out)
		}
	}
	hire("ppl", "coordinator", "job-onboarding", "Starters", "When is the offer letter sent?", "offer+letter+sent", "Ppl/offer.md", "pat")
	hire("it", "helpdesk", "job-helpdesk", "Equipment", "When is a starter's laptop ordered?", "starter+laptop+ordered", "It/laptops.md", "ivy")
	hire("fin", "payroll", "job-accounts-payable", "Payroll", "When is a starter added to payroll?", "starter+added+payroll", "Fin/payroll.md", "fred")

	// The procedure's gate, then a run through the three hired agents.
	const doc = "docs:Ppl/procedures/hire.md"
	as("sam")
	for i := 0; i < 5; i++ {
		if code, out := r.do(t, "POST", "/v1/spaces/ppl/evals", `{"procedure":"`+doc+`","step":1,"expect":"docs:Ppl/offer.md"}`); code != 200 {
			t.Fatalf("procedure case: %d %s", code, out)
		}
	}
	if _, err := r.cell.RunEvals(ctx); err != nil {
		t.Fatal(err)
	}
	as("pia")
	code, out := r.do(t, "POST", "/v1/spaces/ppl/runs", `{"doc":"`+doc+`","agent":true}`)
	var rv ask.RunView
	if err := json.Unmarshal([]byte(out), &rv); err != nil || code != 200 || len(rv.Steps) != 3 {
		t.Fatalf("run: %d %s", code, out)
	}
	for i, want := range []string{"pat@acme.example", "ivy@acme.example", "fred@acme.example"} {
		if rv.Steps[i].Owner != want || !rv.Steps[i].Agent {
			t.Fatalf("step %d should be its hired agent's person's, %s: %s", i+1, want, out)
		}
	}
	for _, p := range []string{"ppl:job-onboarding", "it:job-helpdesk", "fin:job-accounts-payable"} {
		space, agent, _ := strings.Cut(p, ":")
		if code, out := r.do(t, "GET", "/v1/spaces/"+space+"/roles", ""); code != 200 || !strings.Contains(out, `"name":"`+agent+`","mark":"AI","status":"probation"`) {
			t.Fatalf("%s's chart: %d %s", space, code, out)
		}
	}
	// IT's role names no agent now: its step is ivy's to do.
	write("It/roles/helpdesk.md", strings.Replace(helpdesk, "agent: job-helpdesk\n", "", 1))
	sync()
	as("pia")
	code, out = r.do(t, "POST", "/v1/spaces/ppl/runs", `{"doc":"`+doc+`","agent":true}`)
	var rv2 ask.RunView
	if err := json.Unmarshal([]byte(out), &rv2); err != nil || code != 200 || rv2.Steps[1].Agent || rv2.Steps[1].Owner != "ivy@acme.example" || rv2.Steps[1].Action == "" {
		t.Fatalf("a step whose role has no agent: %d %s", code, out)
	}
}
