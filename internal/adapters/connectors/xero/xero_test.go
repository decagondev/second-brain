package xero

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"example.com/second-brain/internal/adapters/connectors/xero/xerotest"
	"example.com/second-brain/internal/core/connectorkit"
	"example.com/second-brain/internal/core/ledger"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/obs"
)

func setup(t *testing.T) (*xerotest.Fake, *Connector, *[]string) {
	t.Helper()
	f := xerotest.New()
	t.Cleanup(f.Server.Close)
	readers := &[]string{"fin@acme.example"}
	return f, &Connector{Base: f.Base(), HTTP: f.Server.Client(), Redact: obs.NewRedactor(),
		Creds: func(context.Context) (string, error) { return f.CredsJSON(*readers...), nil },
		Now:   func() time.Time { return time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC) }}, readers
}

type sandbox struct {
	f       *xerotest.Fake
	c       *Connector
	readers *[]string
}

func (s sandbox) Connector() ports.Connector { return s.c }
func (s sandbox) Doc() ports.SourceRef       { return ports.SourceRef{Kind: "accounting", ID: "accounts/a1"} }
func (s sandbox) Allowed() ports.UserRef {
	return ports.UserRef{ID: "usr_fin", Email: "fin@acme.example"}
}
func (s sandbox) Denied() ports.UserRef {
	return ports.UserRef{ID: "usr_bob", Email: "bob@acme.example"}
}
func (s sandbox) Refs(n int) []ports.SourceRef {
	out := make([]ports.SourceRef, n)
	for i := range out {
		out[i] = ports.SourceRef{Kind: "accounting", ID: fmt.Sprintf("accounts/a%d", i+1)}
	}
	return out
}
func (s sandbox) InjectACLFault(kind string) { s.f.FailNext(kind) }
func (s sandbox) Edit(ports.SourceRef) {
	s.f.PutAccount(xerotest.Account{ID: "a1", Code: "400", Name: "Software subscriptions", Type: "EXPENSE", Class: "EXPENSE"})
}
func (s sandbox) ChangePermissions(ports.SourceRef) {
	*s.readers = append(*s.readers, "cfo@acme.example")
}
func (s sandbox) Action() (ports.Action, bool) { return ports.Action{}, false }
func (s sandbox) Effects() int                 { return 0 }

func TestKit(t *testing.T) {
	f, c, readers := setup(t)
	for i := 1; i <= 120; i++ {
		f.PutAccount(xerotest.Account{ID: fmt.Sprintf("a%d", i), Code: fmt.Sprint(400 + i), Name: fmt.Sprintf("Account %d", i), Type: "EXPENSE", Class: "EXPENSE"})
	}
	connectorkit.Run(t, sandbox{f, c, readers})
}

// SB-8801: bank and tax numbers never leave the connector; bills, invoices, the profit and
// loss and the books in the shape every ledger adapter writes.
func TestTheLedgerRead(t *testing.T) {
	f, c, _ := setup(t)
	ctx := context.Background()
	f.PutAccount(xerotest.Account{ID: "a1", Code: "090", Name: "Business bank", Type: "BANK", Class: "ASSET", BankNumber: "BANKNUM-0011"})
	f.PutAccount(xerotest.Account{ID: "a2", Code: "400", Name: "Software", Type: "EXPENSE", Class: "EXPENSE"})
	f.PutInvoice(xerotest.Invoice{ID: "b7", Type: "ACCPAY", Contact: "Observa", Date: "2026-11-03", Due: "2026-12-03", Account: "400", Tracking: "Engineering",
		Total: 1200, Due2: 1200, TaxNumber: "GB-TAX-1"})
	f.PutInvoice(xerotest.Invoice{ID: "i9", Type: "ACCREC", Contact: "Gamma Parts", Date: "2026-11-10", Due: "2026-12-10", Total: 5000, Due2: 5000})
	f.PutInvoice(xerotest.Invoice{ID: "old", Type: "ACCPAY", Contact: "Old Co", Date: "2024-01-03", Due: "2024-02-03", Total: 10})
	f.LockPeriod("2026-10-31")
	set, cur, err := c.Changes(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprint(set)
	if !strings.Contains(got, "bills/b7") || !strings.Contains(got, "invoices/i9") || strings.Contains(got, "old") || !strings.Contains(got, "books") ||
		!strings.Contains(got, "reports/ProfitAndLoss/2025-11") || strings.Contains(got, "2025-10") {
		t.Fatalf("changes: %s", got)
	}
	var all []string
	for _, ch := range set {
		d, err := c.Fetch(ctx, ch.Ref)
		if err != nil {
			t.Fatalf("%s: %v", ch.Ref.ID, err)
		}
		all = append(all, fmt.Sprint(d))
	}
	if j := strings.Join(all, "\n"); strings.Contains(j, "BANKNUM") || strings.Contains(j, "TAX") {
		t.Fatalf("a number left the connector: %s", j)
	}
	b, _ := c.Fetch(ctx, ports.SourceRef{Kind: "accounting", ID: "bills/b7"})
	if b.Text != ledger.BillText("Observa", "1200.00", "1200.00", "2026-11-03", "2026-12-03", "400", "Engineering") {
		t.Fatalf("bill: %q", b.Text)
	}
	r, _ := c.Fetch(ctx, ports.SourceRef{Kind: "accounting", ID: "reports/ProfitAndLoss/2026-11"})
	if !strings.Contains(r.Text, "Software: 1200.00") {
		t.Fatalf("P&L: %q", r.Text)
	}
	bk, _ := c.Fetch(ctx, ports.SourceRef{Kind: "accounting", ID: "books"})
	if bk.Text != "Books closed through: 2026-10-31" {
		t.Fatalf("books: %q", bk.Text)
	}
	// A new bill after the cursor is reported; nothing else is.
	f.PutInvoice(xerotest.Invoice{ID: "b8", Type: "ACCPAY", Contact: "Observa", Date: "2026-11-18", Due: "2026-12-18", Account: "400", Total: 1200, Due2: 1200})
	set, _, err = c.Changes(ctx, cur)
	if err != nil || !strings.Contains(fmt.Sprint(set), "bills/b8") || strings.Contains(fmt.Sprint(set), "bills/b7") {
		t.Fatalf("changes after: %v %v", set, err)
	}
	if _, err := c.Fetch(ctx, ports.SourceRef{Kind: "accounting", ID: "payroll/x"}); err == nil {
		t.Fatal("payroll was fetched")
	}
}
