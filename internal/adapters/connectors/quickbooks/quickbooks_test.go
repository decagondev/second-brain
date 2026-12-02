package quickbooks

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"example.com/second-brain/internal/adapters/connectors/quickbooks/qbotest"
	"example.com/second-brain/internal/core/connectorkit"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/obs"
)

func setup(t *testing.T) (*qbotest.Fake, *Connector, *[]string) {
	t.Helper()
	f := qbotest.New()
	t.Cleanup(f.Server.Close)
	readers := &[]string{"fin@acme.example"}
	return f, &Connector{Base: f.Base(), HTTP: f.Server.Client(), Redact: obs.NewRedactor(),
		Creds: func(context.Context) (string, error) { return f.CredsJSON(*readers...), nil },
		Now:   func() time.Time { return time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC) }}, readers
}

type sandbox struct {
	f       *qbotest.Fake
	c       *Connector
	readers *[]string
}

func (s sandbox) Connector() ports.Connector { return s.c }
func (s sandbox) Doc() ports.SourceRef       { return ports.SourceRef{Kind: "accounting", ID: "budgets/b1"} }
func (s sandbox) Allowed() ports.UserRef {
	return ports.UserRef{ID: "usr_fin", Email: "fin@acme.example"}
}
func (s sandbox) Denied() ports.UserRef {
	return ports.UserRef{ID: "usr_bob", Email: "bob@acme.example"}
}
func (s sandbox) Refs(n int) []ports.SourceRef {
	out := make([]ports.SourceRef, n)
	for i := range out {
		out[i] = ports.SourceRef{Kind: "accounting", ID: fmt.Sprintf("budgets/b%d", i+1)}
	}
	return out
}
func (s sandbox) InjectACLFault(kind string) { s.f.FailNext(kind) }
func (s sandbox) Edit(ports.SourceRef) {
	s.f.PutBudget(qbotest.Budget{ID: "b1", Name: "FY27 opex", Start: "2027-01-01", End: "2027-12-31", Lines: map[string]float64{"Travel": 1200}})
}
func (s sandbox) ChangePermissions(ports.SourceRef) {
	*s.readers = append(*s.readers, "cfo@acme.example")
}
func (s sandbox) Action() (ports.Action, bool) { return ports.Action{}, false }
func (s sandbox) Effects() int                 { return 0 }

func TestKit(t *testing.T) {
	f, c, readers := setup(t)
	for i := 1; i <= 200; i++ {
		f.PutBudget(qbotest.Budget{ID: fmt.Sprintf("b%d", i), Name: fmt.Sprintf("Budget %d", i), Start: "2027-01-01", End: "2027-12-31",
			Lines: map[string]float64{"Travel": 1000}})
	}
	connectorkit.Run(t, sandbox{f, c, readers})
}

// SB-1105, SB-8801: account numbers never leave the connector; reports cover the last 13
// months, so a month sits beside the same month last year.
func TestNumbersNeverRead(t *testing.T) {
	f, c, _ := setup(t)
	ctx := context.Background()
	f.PutAccount(qbotest.Account{ID: "a1", Name: "Operating account", Type: "Bank", Classification: "Asset", Balance: 125000.5,
		AcctNum: "ACCTNUM-7788", BankNum: "BANKNUM-0011"})
	f.PutAccount(qbotest.Account{ID: "a2", Name: "Sales", Type: "Income", Classification: "Revenue", Balance: 98000})
	d, err := c.Fetch(ctx, ports.SourceRef{Kind: "accounting", ID: "accounts/a1"})
	if err != nil || d.Fields["Name"] != "Operating account" || d.Location != "accounts/Asset/Operating account" {
		t.Fatalf("%+v %v", d, err)
	}
	if strings.Contains(fmt.Sprint(d), "ACCTNUM") || strings.Contains(fmt.Sprint(d), "BANKNUM") {
		t.Fatalf("an account number left the connector: %+v", d)
	}
	set, _, err := c.Changes(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprint(set)
	if !strings.Contains(got, "reports/ProfitAndLoss/2026-11") || !strings.Contains(got, "reports/BalanceSheet/2025-11") || strings.Contains(got, "2025-10") {
		t.Fatalf("report months: %s", got)
	}
	r, err := c.Fetch(ctx, ports.SourceRef{Kind: "accounting", ID: "reports/ProfitAndLoss/2026-11"})
	if err != nil || !strings.Contains(r.Text, "Sales: 98000") || strings.Contains(r.Text, "Operating account") {
		t.Fatalf("P&L: %q %v", r.Text, err)
	}
	if _, err := c.Fetch(ctx, ports.SourceRef{Kind: "accounting", ID: "reports/ProfitAndLoss/2024-01"}); err == nil {
		t.Fatal("a report outside the 13 months was fetched")
	}
	if _, err := c.Fetch(ctx, ports.SourceRef{Kind: "accounting", ID: "payroll/x"}); err == nil {
		t.Fatal("payroll was fetched")
	}
}

// SB-8801: bills and invoices dated in the months indexed, and the books' close date, in the
// shape every ledger adapter writes; nothing older is listed.
func TestBillsInvoicesAndTheBooks(t *testing.T) {
	f, c, _ := setup(t)
	ctx := context.Background()
	f.PutBill(qbotest.Bill{ID: "7", Vendor: "Observa", Amount: 1200, Open: 1200, Dated: "2026-11-03", Due: "2026-12-03", Account: "Software", Class: "Engineering"})
	f.PutBill(qbotest.Bill{ID: "8", Vendor: "Old Co", Amount: 10, Dated: "2024-01-03", Due: "2024-02-03", Account: "Software"})
	f.PutInvoice(qbotest.Invoice{ID: "9", Customer: "Gamma Parts", Amount: 5000, Open: 5000, Dated: "2026-11-10", Due: "2026-12-10"})
	f.CloseBooks("2026-10-31")
	set, _, err := c.Changes(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprint(set)
	if !strings.Contains(got, "bills/7") || strings.Contains(got, "bills/8") || !strings.Contains(got, "invoices/9") || !strings.Contains(got, "books") {
		t.Fatalf("changes: %s", got)
	}
	b, err := c.Fetch(ctx, ports.SourceRef{Kind: "accounting", ID: "bills/7"})
	if err != nil || b.Text != BillText("Observa", "1200.00", "1200.00", "2026-11-03", "2026-12-03", "Software", "Engineering") {
		t.Fatalf("bill: %q %v", b.Text, err)
	}
	in, err := c.Fetch(ctx, ports.SourceRef{Kind: "accounting", ID: "invoices/9"})
	if err != nil || !strings.Contains(in.Text, "Customer: Gamma Parts") || !strings.Contains(in.Text, "Due: 2026-12-10") {
		t.Fatalf("invoice: %q %v", in.Text, err)
	}
	bk, err := c.Fetch(ctx, ports.SourceRef{Kind: "accounting", ID: "books"})
	if err != nil || bk.Text != "Books closed through: 2026-10-31" {
		t.Fatalf("books: %q %v", bk.Text, err)
	}
}

// The open month's reports are read again once an hour, with a newer version, because
// transactions don't touch any account.
func TestOpenMonthReportsRefresh(t *testing.T) {
	f, c, _ := setup(t)
	ctx := context.Background()
	f.PutAccount(qbotest.Account{ID: "a2", Name: "Sales", Type: "Income", Classification: "Revenue", Balance: 98000})
	now := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	c.Now = func() time.Time { return now }
	_, cur, err := c.Changes(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	ref := ports.SourceRef{Kind: "accounting", ID: "reports/ProfitAndLoss/2026-11"}
	before, err := c.Fetch(ctx, ref)
	if err != nil {
		t.Fatal(err)
	}
	if set, _, _ := c.Changes(ctx, cur); len(set) != 0 {
		t.Fatalf("within the hour: %+v", set)
	}
	now = now.Add(time.Hour)
	set, _, err := c.Changes(ctx, cur)
	listed := false
	for _, ch := range set {
		listed = listed || ch.Ref == ref
	}
	after, _ := c.Fetch(ctx, ref)
	if err != nil || !listed || after.Version <= before.Version {
		t.Fatalf("an hour later: listed %v, version %d -> %d (%v)", listed, before.Version, after.Version, err)
	}
}

// An account change in the same second as the last sync is still reported, once.
func TestSameSecondChangeIsNotLost(t *testing.T) {
	f, c, _ := setup(t)
	ctx := context.Background()
	_, cur, err := c.Changes(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	f.Frozen = true
	f.PutAccount(qbotest.Account{ID: "a9", Name: "Petty cash", Type: "Bank", Classification: "Asset"})
	set, cur, err := c.Changes(ctx, cur)
	n := 0
	for _, ch := range set {
		if ch.Ref.ID == "accounts/a9" {
			n++
		}
	}
	if err != nil || n != 1 {
		t.Fatalf("same-second change: %+v %v", set, err)
	}
	set, _, _ = c.Changes(ctx, cur)
	for _, ch := range set {
		if ch.Ref.ID == "accounts/a9" {
			t.Fatal("reported twice")
		}
	}
}
