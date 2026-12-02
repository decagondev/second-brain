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

	"example.com/second-brain/internal/adapters/connectors/quickbooks/qbotest"
	"example.com/second-brain/internal/adapters/oidc/oidctest"
	"example.com/second-brain/internal/cell/ingestsvc"
	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/cell/wire/celltest"
	"example.com/second-brain/internal/core/ask"
)

const moneyManifest = `tenant: acme-logistics
channel: stable
idp: oidc://login.acme.example
region: eu
connectors: { docs: folder, accounting: quickbooks }
agents: [ask]
spaces:
  finance:
    template: finance
    label: restricted
    agents: [ask]
    members: [group:finance]
    stewards: [group:fin-leads]
    variance_amount: 500
    cash_floor: 100000
    scope: { docs: ["/Fin/**"], accounting: ["**"] }
  eng:
    template: engineering
    label: internal
    agents: [ask]
    members: [group:eng]
    stewards: [group:eng]
    ledger_class: Engineering
    scope: { docs: ["/Eng/**"] }
`

// SB-8801 to SB-8807 through a running cell, on a recorded QuickBooks. Last month's close
// fails where the ledger says (an uncategorised amount, a vendor not billed) and passes the
// books' lock; the bank step is a person's. This month's software line, over budget, is
// explained by its bills. Cash ahead falls under the floor. A purchase is asked for and
// decided by the role the chart names. Two bills are flagged before they're approved, once.
// Engineering's spend is its class's bills. A member who can't open the ledger sees none of
// it.
func TestRunTheMoneyThroughARunningCell(t *testing.T) {
	share := t.TempDir()
	for path, text := range map[string]string{
		"Fin/.acl":                      "read domain:acme.example\n",
		"Fin/roles/accounts-payable.md": "---\ntype: role\nholders: kim@acme.example\n---\n# Accounts payable\n\n- Pay supplier bills and invoices [triggers: request] [within: 8h]\n",
		"Fin/vendors/observa.md":        "---\ntype: vendor\nowner: kim@acme.example\nannual_cost: 12000\n---\n# Observa\n\nObservability.\n",
		"Fin/rights.md":                 "---\ntype: decision-rights\n---\n# Who decides\n\n- Purchases | decides: role:accounts-payable\n",
		"Eng/.acl":                      "read domain:acme.example\n",
		"Eng/start.md":                  "# Engineering\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(share, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(share, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().UTC() // wall clock ok: fixture dates relative to today
	this := now.Format("2006-01")
	last := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -1, 0)
	lastMonth := last.Format("2006-01")
	day := func(d time.Time) string { return d.Format(time.DateOnly) }
	q := qbotest.New()
	t.Cleanup(q.Server.Close)
	q.PutAccount(qbotest.Account{ID: "a1", Name: "Operating account", Type: "Bank", Classification: "Asset", Balance: 125000.5, AcctNum: "ACCTNUM-7788"})
	q.PutAccount(qbotest.Account{ID: "a2", Name: "Software", Type: "Expense", Classification: "Expense", Balance: 1200})
	q.PutAccount(qbotest.Account{ID: "a3", Name: "Uncategorized Expense", Type: "Expense", Classification: "Expense", Balance: 340})
	q.PutAccount(qbotest.Account{ID: "a4", Name: "Payroll Expenses", Type: "Expense", Classification: "Expense", Balance: 30000})
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	q.PutBudget(qbotest.Budget{ID: "b1", Name: "This month", Start: day(first), End: day(first.AddDate(0, 1, -1)), Lines: map[string]float64{"Software": 500}})
	q.PutBill(qbotest.Bill{ID: "7", Vendor: "Observa", Amount: 1200, Open: 1200, Dated: day(first), Due: day(now.AddDate(0, 0, 10)), Account: "Software", Class: "Engineering"})
	q.PutBill(qbotest.Bill{ID: "8", Vendor: "Observa", Amount: 1200, Open: 1200, Dated: day(first.AddDate(0, 0, 2)), Due: day(now.AddDate(0, 0, 12)), Account: "Software", Class: "Engineering"})
	q.PutBill(qbotest.Bill{ID: "9", Vendor: "Unknown Ltd", Amount: 300, Open: 300, Dated: day(first), Due: day(now.AddDate(0, 0, 5)), Account: "Office"})
	q.PutInvoice(qbotest.Invoice{ID: "10", Customer: "Gamma Parts", Amount: 5000, Open: 5000, Dated: day(first), Due: day(now.AddDate(0, 0, 14))})
	q.CloseBooks(day(first.AddDate(0, 0, -1)))
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, moneyManifest, map[string]string{"connectors/accounting": q.CredsJSON("kim@acme.example")})
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}, "accounting": {Base: q.Base()}}
		return cfg
	})
	ids := map[string]string{}
	for _, n := range []string{"lee", "kim"} {
		r.signIn(t, n)
		ids[n] = r.idp.User
	}
	for name, members := range map[string][]string{"finance": {"kim", "lee"}, "fin-leads": {"kim"}, "eng": {"kim"}} {
		var ms []string
		for _, x := range members {
			ms = append(ms, `{"value":"`+ids[x]+`"}`)
		}
		if code, body := r.do(t, "POST", "/scim/v2/Groups", `{"displayName":"`+name+`","members":[`+strings.Join(ms, ",")+`]}`,
			"Authorization", "Bearer scim-token", "Content-Type", "application/scim+json"); code != http.StatusCreated {
			t.Fatalf("SCIM group: %d %s", code, body)
		}
	}
	ctx := context.Background()
	if fails := (&ingestsvc.Service{Cell: r.cell, Alert: &alerts{}}).SyncAll(ctx); len(fails) > 0 {
		t.Fatal(fails)
	}
	get := func(path string, v any) (int, string) {
		t.Helper()
		code, out := r.do(t, "GET", path, "")
		_ = json.Unmarshal([]byte(out), v)
		return code, out
	}

	// SB-8802: last month's close, checked by code; the bank step is a person's.
	var cl ask.CloseView
	code, out := get("/v1/spaces/finance/close?month="+lastMonth, &cl)
	if code != 200 || len(cl.Steps) != 5 || cl.Closed || strings.Contains(out, "ACCTNUM") {
		t.Fatalf("close: %d %s", code, out)
	}
	steps := map[string]ask.CloseStep{}
	for _, s := range cl.Steps {
		steps[s.Step] = s
	}
	if steps[ask.CloseUncategorised].Pass || !strings.Contains(strings.Join(steps[ask.CloseUncategorised].Items, " "), "Uncategorized Expense: 340.00") ||
		steps[ask.CloseBillsIn].Pass || !strings.Contains(strings.Join(steps[ask.CloseAccruals].Items, " "), "accrue observa: 1000.00") ||
		!steps[ask.CloseLocked].Pass || steps[ask.CloseBank].Pass {
		t.Fatalf("steps: %s", out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/finance/close/"+lastMonth+"/steps/"+ask.CloseBank, `{"evidence":"Statement matched to 125000.50"}`); code != 200 || !strings.Contains(out, `"by":"`+ids["kim"]) {
		t.Fatalf("mark: %d %s", code, out)
	}
	if code, _ := r.do(t, "POST", "/v1/spaces/finance/close/"+lastMonth+"/steps/"+ask.CloseLocked, `{"evidence":"I say so"}`); code != http.StatusBadRequest {
		t.Fatalf("a code step marked by a person: %d", code)
	}

	// SB-8803: this month's software line, explained by its bills.
	var vv ask.VariancesView
	code, out = get("/v1/spaces/finance/variances?month="+this, &vv)
	if code != 200 || len(vv.Variances) != 1 || vv.Variances[0].Line != "Software" || vv.Variances[0].Delta != 700 ||
		len(vv.Variances[0].Causes) != 1 || !strings.Contains(vv.Variances[0].Causes[0].Text, "Observa") {
		t.Fatalf("variances: %d %s", code, out)
	}

	// SB-8804: cash ahead by arithmetic, under its floor.
	var cv ask.CashView
	code, out = get("/v1/spaces/finance/cash", &cv)
	if code != 200 || cv.Start != 125000.5 || len(cv.Weeks) != 13 || !cv.Below || cv.Floor != 100000 {
		t.Fatalf("cash: %d %s", code, out)
	}

	// SB-8805: a purchase, decided by the role the chart names; nothing is bought.
	code, out = r.do(t, "POST", "/v1/spaces/finance/spend", `{"what":"10 seats of a design tool","vendor":"Figmo","amount":4800,"per":"year"}`)
	var sq ask.StewardQuestion
	if err := json.Unmarshal([]byte(out), &sq); err != nil || code != 200 || sq.Spend == nil || sq.Spend.Facts.Decider != "role:accounts-payable" {
		t.Fatalf("spend: %d %s", code, out)
	}
	if code, out := r.do(t, "POST", "/v1/spaces/finance/spend/"+sq.ID, `{"agree":true,"note":"Within budget"}`); code != 200 || !strings.Contains(out, `"decision":"agree"`) {
		t.Fatalf("decide: %d %s", code, out)
	}

	// SB-8806: the duplicate and the unknown vendor's bill, flagged once.
	x := r.cell.Parts().Stewards
	ns, err := x.Bills(ctx, now)
	if err != nil || len(ns) != 1 || !strings.HasPrefix(ns[0].Text, "2 bills") {
		t.Fatalf("bills: %+v %v", ns, err)
	}
	if ns, err := x.Bills(ctx, now); err != nil || len(ns) != 0 {
		t.Fatalf("flagged twice: %+v %v", ns, err)
	}

	// SB-8807: engineering's spend is its class's bills, for a reader of the ledger.
	var sp ask.SpaceSpend
	code, out = get("/v1/spaces/eng/spend", &sp)
	if code != 200 || sp.Ledger != 2400 || len(sp.TopVendors) != 1 || sp.TopVendors[0].Vendor != "Observa" {
		t.Fatalf("spend: %d %s", code, out)
	}

	// LAW-01, LAW-35: lee, no ledger reader, sees none of it.
	r.idp.User = ids["lee"]
	if code, body := r.do(t, "GET", "/login", ""); code != http.StatusNotFound {
		t.Fatalf("sign-in as lee: %d %s", code, body)
	}
	for _, p := range []string{"/v1/spaces/finance/close", "/v1/spaces/finance/variances", "/v1/spaces/finance/cash"} {
		if code, out := r.do(t, "GET", p, ""); code != http.StatusForbidden || strings.Contains(out, "125000") {
			t.Fatalf("%s for lee: %d %s", p, code, out)
		}
	}
}
