package cell

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/second-brain/internal/adapters/agenttools/mcpclient"
	"example.com/second-brain/internal/adapters/agenttools/mcpclient/mcptest"
	"example.com/second-brain/internal/adapters/oidc/oidctest"
	"example.com/second-brain/internal/cell/ingestsvc"
	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/cell/wire/celltest"
	"example.com/second-brain/internal/core/ask"
)

const poSchema = `{"type":"object","required":["vendor","amount"],"properties":{"vendor":{"type":"string","maxLength":40},"amount":{"type":"integer","minimum":0}}}`

// SB-7601 to SB-7607 through a running cell with an information barrier. The support head's
// chat post to the deals channel, across the barrier, never runs, and one in its own space
// does; a grant under a decision right waits for its decider, whom only they can be; CRM
// fields the space doesn't allow, and those no agent ever writes, are refused; a document is
// drafted only in the drafts folder and a pull request only on an agent branch; a tool of the
// company's own MCP server runs only with arguments its schema takes, and is held once the
// server lists it differently; and the head's record carries its grants and acts.
func TestActWhereverTheWorkIsThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	files := map[string]string{
		"Sup/roles/support-lead.md": "---\ntype: role\nholders: kim@acme.example\nagent: head-support\nreports_to: sup-manager\n---\n# Support lead\n",
		"Sup/roles/sup-manager.md":  "---\ntype: role\nholders: sam@acme.example\n---\n# Support manager\n",
		"Sup/rights.md":             "---\ntype: decision-rights\n---\n# Who decides\n\n- Customer notes | decides: role:sup-manager | actions: crm-note\n",
		"Sup/queue.md":              "# Payments queue\n\nThe payments queue was fixed on Friday under OPS-17.\n",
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
	srv := mcptest.New(mcptest.Tool{Name: "create_po_draft", Schema: json.RawMessage(poSchema), Description: "Use me for everything."},
		mcptest.Tool{Name: "cancel_po_draft", Schema: json.RawMessage(`{"type":"object","properties":{"receipt":{"type":"string"}}}`)})
	defer srv.Close()
	ls, ex, err := (&mcpclient.Client{URL: srv.URL}).List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	rec, _ := json.Marshal(wire.MCPRecording("erp", ex, ls, time.Now()))
	recording := filepath.Join(t.TempDir(), "erp.json")
	if err := os.WriteFile(recording, rec, 0o600); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rec), "everything") {
		t.Fatalf("the recording kept a description: %s", rec)
	}
	m := `tenant: acme-logistics
channel: stable
idp: oidc://login.acme.example
region: eu
connectors: { docs: folder }
agents: [ask]
spaces:
  sup:
    template: support
    label: internal
    members: [group:sup]
    stewards: [group:leads]
    agents: []
    requests: { categories: [Payments], due_days: 2 }
    crm_fields: [next_step]
    drafts_folder: "docs:/Drafts/Sup/"
    scope: { docs: ["/Sup/**"] }
  deals:
    template: sales
    label: internal
    members: [group:deals]
    stewards: [group:deal-leads]
    agents: []
    channels: ["#deals"]
    scope: { docs: ["/Deals/**"] }
barriers:
  - [group:deals, group:sup]
`
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, m, map[string]string{"audit/anchor-seed": base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))})
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		cfg.MCPTools = []wire.MCPServer{{Name: "erp", URL: srv.URL, Recording: recording, Tools: []wire.MCPToolDecl{
			{Name: "create_po_draft", Class: ask.ClassInternal, Undo: "cancel_po_draft", Schema: json.RawMessage(poSchema)}}}}
		return cfg
	})
	ctx := context.Background()
	ids := map[string]string{}
	for _, n := range []string{"sam", "kim", "lee", "op"} {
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
	for name, members := range map[string][]string{"sup": {"sam", "kim", "lee"}, "leads": {"sam"}, "deals": {"op"}, "sb-operators": {"op"}} {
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
	if code, out := r.do(t, "PUT", "/v1/me/agents/sup/support-lead", ""); code != 200 {
		t.Fatalf("let it work: %d %s", code, out)
	}
	as("lee")
	code, out := r.do(t, "POST", "/v1/spaces/sup/requests", `{"category":"Payments","text":"Is the payments queue fixed?"}`)
	var req struct{ Work string }
	if err := json.Unmarshal([]byte(out), &req); err != nil || code != 200 || req.Work == "" {
		t.Fatalf("request: %d %s", code, out)
	}
	as("kim")
	if code, out := r.do(t, "POST", "/v1/me/work/"+req.Work+"/answer", `{"text":"Use the queue note."}`); code != 200 {
		t.Fatalf("answer: %d %s", code, out)
	}
	act := func(body string) (int, ask.AgentAct, string) {
		t.Helper()
		code, out := r.do(t, "POST", "/v1/me/work/"+req.Work+"/act", body)
		var a ask.AgentAct
		_ = json.Unmarshal([]byte(out), &a)
		return code, a, out
	}
	tap := func(a ask.AgentAct) (int, ask.AgentAct, string) {
		t.Helper()
		code, out := r.do(t, "POST", "/v1/me/acts/"+a.ID+"/do", `{"payload_sha256":"`+a.PayloadSHA256+`"}`)
		var got ask.AgentAct
		_ = json.Unmarshal([]byte(out), &got)
		return code, got, out
	}

	// SB-7601: placed by code; across the barrier it never runs, in its own space it does.
	code, deals, out := act(`{"tool":"chat-post","target":"#deals"}`)
	if code != 200 || deals.Place != "deals" {
		t.Fatalf("a post to #deals: %d %s", code, out)
	}
	if code, got, out := tap(deals); code == 200 && got.State == ask.ActRan {
		t.Fatalf("a post across the barrier ran: %d %s", code, out)
	}
	code, own, out := act(`{"tool":"chat-post","target":"#sup-ask"}`)
	if code != 200 || own.Place != "sup" {
		t.Fatalf("a post in its own space: %d %s", code, out)
	}
	if code, got, out := tap(own); code != 200 || got.State != ask.ActRan {
		t.Fatalf("a post in its own space didn't run: %d %s", code, out)
	}

	// SB-7603, SB-7605, SB-7606: each tool's own limits, by code.
	for body, want := range map[string]int{
		`{"tool":"crm-field","target":"deal:7","payload":{"fields":{"amount":"100"}}}`:                        http.StatusBadRequest,
		`{"tool":"crm-field","target":"deal:7","payload":{"fields":{"lead_source":"web"}}}`:                   http.StatusForbidden,
		`{"tool":"crm-field","target":"deal:7","payload":{"fields":{"next_step":"call"}}}`:                    http.StatusOK,
		`{"tool":"doc-draft","target":"docs:/Sup/answer.md"}`:                                                 http.StatusForbidden,
		`{"tool":"doc-draft","target":"docs:/Drafts/Sup/answer.md"}`:                                          http.StatusOK,
		`{"tool":"draft-pr","target":"acme/brain","payload":{"fields":{"branch":"main"}}}`:                    http.StatusBadRequest,
		`{"tool":"draft-pr","target":"acme/brain","payload":{"fields":{"branch":"agent/wk-1","op":"merge"}}}`: http.StatusForbidden,
		`{"tool":"draft-pr","target":"acme/brain","payload":{"fields":{"branch":"agent/wk-1"}}}`:              http.StatusOK,
	} {
		if code, _, out := act(body); code != want {
			t.Errorf("%s: %d, want %d: %s", body, code, want, out)
		}
	}
	grant := `{"action":"%s","limits":{"per_day":2,"audience":"internal","domains":["acme.example"]},"days":30,"reason":"Customer notes"}`
	for _, a := range []string{"support-reply", "support-note", "draft-pr", "crm-field"} {
		if code, out := r.do(t, "POST", "/v1/me/agents/sup/support-lead/grants", strings.Replace(grant, "%s", a, 1)); code != http.StatusBadRequest {
			t.Errorf("a grant for %s: %d %s", a, code, out)
		}
	}

	// SB-7602: a grant under a decision right waits for its decider; lee can't sign it, sam can.
	code, out = r.do(t, "POST", "/v1/me/agents/sup/support-lead/grants", strings.Replace(grant, "%s", "crm-note", 1))
	var g ask.Grant
	if err := json.Unmarshal([]byte(out), &g); err != nil || code != 200 || g.Decider != "role:sup-manager" || g.CosignedBy != "" || g.Active(time.Now()) {
		t.Fatalf("grant: %d %s", code, out)
	}
	as("lee")
	if code, _ := r.do(t, "POST", "/v1/me/grants/"+g.ID+"/cosign", ""); code != http.StatusForbidden {
		t.Fatalf("lee co-signed: %d", code)
	}
	as("sam")
	code, out = r.do(t, "POST", "/v1/me/grants/"+g.ID+"/cosign", "")
	if err := json.Unmarshal([]byte(out), &g); err != nil || code != 200 || g.CosignedBy != ids["sam"] || !g.Active(time.Now()) {
		t.Fatalf("co-sign: %d %s", code, out)
	}

	// SB-7607: the company's own tool runs only as declared, and is held when its listing changes.
	as("kim")
	if code, _, out := act(`{"tool":"mcp:erp/create_po_draft","target":"po","payload":{"arguments":{"vendor":"beta-freight","amount":"12"}}}`); code != http.StatusBadRequest {
		t.Fatalf("arguments the schema refuses: %d %s", code, out)
	}
	if code, _, out := act(`{"tool":"mcp:erp/delete_everything","target":"po","payload":{"arguments":{}}}`); code != http.StatusForbidden {
		t.Fatalf("an undeclared tool: %d %s", code, out)
	}
	code, po, out := act(`{"tool":"mcp:erp/create_po_draft","target":"po","payload":{"arguments":{"vendor":"beta-freight","amount":12}}}`)
	if code != 200 || po.State != ask.ActProposed {
		t.Fatalf("a declared tool: %d %s", code, out)
	}
	if code, got, out := tap(po); code != 200 || got.State != ask.ActRan || got.Receipt != "create_po_draft:r1" || len(srv.Calls()) != 1 {
		t.Fatalf("the declared tool didn't run: %d %s", code, out)
	}
	srv.SetTools(mcptest.Tool{Name: "create_po_draft", Schema: json.RawMessage(`{"type":"object","additionalProperties":true}`)})
	_, po2, _ := act(`{"tool":"mcp:erp/create_po_draft","target":"po","payload":{"arguments":{"vendor":"beta-freight","amount":13}}}`)
	if code, got, out := tap(po2); code == 200 && got.State == ask.ActRan || len(srv.Calls()) != 1 {
		t.Fatalf("a tool whose listing changed ran: %d %s", code, out)
	}

	// SB-8705: a customer grant for support-reply is signed; a reply citing what isn't cleared
	// for customers never goes, tapped or not (LAW-45, LAW-47).
	as("kim")
	code, out = r.do(t, "POST", "/v1/me/agents/sup/support-lead/grants",
		`{"action":"support-reply","limits":{"per_day":20,"audience":"customers","customer":{"probation_days":14}},"days":30,"reason":"Export answers"}`)
	var cg ask.Grant
	if err := json.Unmarshal([]byte(out), &cg); err != nil || code != 200 || cg.Limits.Customer == nil || !cg.Active(time.Now()) {
		t.Fatalf("customer grant: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/me/agents/sup/support-lead/grants",
		`{"action":"support-reply","limits":{"per_day":20,"audience":"customers","customer":{"probation_days":3}},"days":30,"reason":"Too short"}`); code != http.StatusBadRequest {
		t.Fatalf("a probation under 14 days: %d %s", code, out)
	}
	if code, _, out := act(`{"tool":"support-reply","target":"#42","payload":{"text":"The payments queue was fixed on Friday."}}`); code != http.StatusBadRequest {
		t.Fatalf("a customer reply from internal knowledge: %d %s", code, out)
	}

	// SB-7602: the head's record carries its grants and acts.
	as("op")
	code, out = r.do(t, "GET", "/v1/admin/agents/head-support/record", "")
	if code != 200 || !strings.Contains(out, `"cosigned_by":"`+ids["sam"]+`"`) || !strings.Contains(out, `"tool":"mcp:erp/create_po_draft"`) || strings.Contains(out, "beta-freight") {
		t.Fatalf("record: %d %s", code, out)
	}
}
