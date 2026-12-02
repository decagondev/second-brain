// Package xerotest is a recorded fake of the parts of the Xero accounting API the ledger
// connector uses (SB-8801): accounts, invoices and bills (with If-Modified-Since and paging),
// budgets, the profit and loss report and the organisation's period lock date. Accounts carry
// bank account numbers and contacts carry tax numbers, so a test can check they are never
// stored.
package xerotest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"time"
)

// Account is a fake account.
type Account struct {
	ID, Code, Name, Type, Class string
	BankNumber                  string // never to be stored
	Updated                     time.Time
	Deleted                     bool
}

// Invoice is a fake bill (Type ACCPAY) or invoice (ACCREC).
type Invoice struct {
	ID, Type, Contact, Date, Due, Account, Tracking string
	Total, Due2                                     float64 // Due2 is what is still owed
	TaxNumber                                       string  // never to be stored
	Updated                                         time.Time
	Voided                                          bool
}

// Budget is a fake budget: by account code, an amount per period (YYYY-MM).
type Budget struct {
	ID, Description string
	Lines           map[string]map[string]float64
	Updated         time.Time
}

// Fake is one organisation.
type Fake struct {
	Server   *httptest.Server
	TenantID string
	Token    string

	mu       sync.Mutex
	clock    time.Time
	accounts map[string]*Account
	invoices map[string]*Invoice
	budgets  map[string]*Budget
	lock     string
	faults   []string
}

// New starts a fake over TLS.
func New() *Fake {
	f := &Fake{TenantID: "xt-4410", Token: "xero_fake_access_0123", clock: time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC),
		accounts: map[string]*Account{}, invoices: map[string]*Invoice{}, budgets: map[string]*Budget{}}
	mux := http.NewServeMux()
	p := "/api.xro/2.0"
	mux.HandleFunc("GET "+p+"/Accounts", f.auth(f.listAccounts))
	mux.HandleFunc("GET "+p+"/Invoices", f.auth(f.listInvoices))
	mux.HandleFunc("GET "+p+"/Invoices/{id}", f.auth(f.oneInvoice))
	mux.HandleFunc("GET "+p+"/Budgets", f.auth(f.listBudgets))
	mux.HandleFunc("GET "+p+"/Reports/ProfitAndLoss", f.auth(f.report))
	mux.HandleFunc("GET "+p+"/Organisation", f.auth(f.org))
	f.Server = httptest.NewTLSServer(mux)
	return f
}

// Base is the API's base URL.
func (f *Fake) Base() string { return f.Server.URL }

// CredsJSON is what the vault holds for the connector, with these readers.
func (f *Fake) CredsJSON(readers ...string) string {
	b, _ := json.Marshal(map[string]any{"access_token": f.Token, "tenant_id": f.TenantID, "readers": readers})
	return string(b)
}

func (f *Fake) tick() time.Time {
	f.clock = f.clock.Add(time.Second)
	return f.clock
}

// PutAccount creates or edits an account.
func (f *Fake) PutAccount(a Account) {
	f.mu.Lock()
	defer f.mu.Unlock()
	a.Updated = f.tick()
	f.accounts[a.ID] = &a
}

// PutInvoice creates or edits a bill or invoice.
func (f *Fake) PutInvoice(in Invoice) {
	f.mu.Lock()
	defer f.mu.Unlock()
	in.Updated = f.tick()
	f.invoices[in.ID] = &in
}

// PutBudget creates or edits a budget.
func (f *Fake) PutBudget(b Budget) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b.Updated = f.tick()
	f.budgets[b.ID] = &b
}

// LockPeriod sets the period lock date (YYYY-MM-DD).
func (f *Fake) LockPeriod(day string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lock = day
}

// FailNext makes the next call fail: "500", "timeout" or "404".
func (f *Fake) FailNext(kind string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.faults = append(f.faults, kind)
}

func (f *Fake) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+f.Token || r.Header.Get("Xero-tenant-id") != f.TenantID {
			http.Error(w, `{"Title":"Unauthorized"}`, http.StatusUnauthorized)
			return
		}
		f.mu.Lock()
		var fault string
		if len(f.faults) > 0 {
			fault, f.faults = f.faults[0], f.faults[1:]
		}
		f.mu.Unlock()
		switch fault {
		case "500":
			http.Error(w, "error", http.StatusInternalServerError)
			return
		case "timeout":
			time.Sleep(time.Second)
			http.Error(w, "error", http.StatusBadGateway)
			return
		case "404":
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		next(w, r)
	}
}

func msDate(t time.Time) string { return fmt.Sprintf("/Date(%d+0000)/", t.UnixMilli()) }

func since(r *http.Request) time.Time {
	t, _ := time.Parse(http.TimeFormat, r.Header.Get("If-Modified-Since"))
	return t
}

func write(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (f *Fake) listAccounts(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := since(r)
	out := []map[string]any{}
	for _, id := range keys(f.accounts) {
		a := f.accounts[id]
		if !s.IsZero() && !a.Updated.After(s) {
			continue
		}
		status := "ACTIVE"
		if a.Deleted {
			status = "DELETED"
		}
		out = append(out, map[string]any{"AccountID": a.ID, "Code": a.Code, "Name": a.Name, "Type": a.Type, "Class": a.Class,
			"BankAccountNumber": a.BankNumber, "Status": status, "UpdatedDateUTC": msDate(a.Updated)})
	}
	write(w, map[string]any{"Accounts": out})
}

func (f *Fake) invoiceJSON(in *Invoice) map[string]any {
	status := "AUTHORISED"
	if in.Voided {
		status = "VOIDED"
	}
	return map[string]any{"InvoiceID": in.ID, "Type": in.Type, "Contact": map[string]string{"Name": in.Contact, "TaxNumber": in.TaxNumber},
		"Total": in.Total, "AmountDue": in.Due2, "DateString": in.Date + "T00:00:00", "DueDateString": in.Due + "T00:00:00", "Status": status,
		"UpdatedDateUTC": msDate(in.Updated),
		"LineItems":      []any{map[string]any{"AccountCode": in.Account, "Tracking": []any{map[string]string{"Name": "Department", "Option": in.Tracking}}}}}
}

func (f *Fake) listInvoices(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := since(r)
	from := ""
	if where := r.URL.Query().Get("where"); strings.HasPrefix(where, "Date>=DateTime(") {
		var y, m, d int
		_, _ = fmt.Sscanf(strings.TrimPrefix(where, "Date>=DateTime("), "%d,%d,%d", &y, &m, &d)
		from = fmt.Sprintf("%04d-%02d-%02d", y, m, d)
	}
	out := []map[string]any{}
	for _, id := range keys(f.invoices) {
		in := f.invoices[id]
		if (!s.IsZero() && !in.Updated.After(s)) || in.Date < from {
			continue
		}
		out = append(out, f.invoiceJSON(in))
	}
	if r.URL.Query().Get("page") != "1" && r.URL.Query().Get("page") != "" {
		out = []map[string]any{}
	}
	write(w, map[string]any{"Invoices": out})
}

func (f *Fake) oneInvoice(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	in, ok := f.invoices[r.PathValue("id")]
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	write(w, map[string]any{"Invoices": []any{f.invoiceJSON(in)}})
}

func (f *Fake) listBudgets(w http.ResponseWriter, _ *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []map[string]any{}
	for _, id := range keys(f.budgets) {
		b := f.budgets[id]
		var lines []map[string]any
		for _, code := range keys(b.Lines) {
			var bals []map[string]any
			for _, per := range keys(b.Lines[code]) {
				bals = append(bals, map[string]any{"Period": per, "Amount": b.Lines[code][per]})
			}
			lines = append(lines, map[string]any{"AccountCode": code, "BudgetBalances": bals})
		}
		out = append(out, map[string]any{"BudgetID": b.ID, "Description": b.Description, "UpdatedDateUTC": msDate(b.Updated), "BudgetLines": lines})
	}
	write(w, map[string]any{"Budgets": out})
}

// report is one row per active revenue or expense account, its amount the sum of the
// month's bills (expenses) and invoices (revenue) on that account's code.
func (f *Fake) report(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	from, to := r.URL.Query().Get("fromDate"), r.URL.Query().Get("toDate")
	var rows []map[string]any
	for _, id := range keys(f.accounts) {
		a := f.accounts[id]
		if a.Deleted || (a.Class != "REVENUE" && a.Class != "EXPENSE") {
			continue
		}
		sum := 0.0
		for _, in := range f.invoices {
			if in.Account == a.Code && !in.Voided && in.Date >= from && in.Date <= to {
				sum += in.Total
			}
		}
		rows = append(rows, map[string]any{"RowType": "Row", "Cells": []map[string]string{{"Value": a.Name}, {"Value": fmt.Sprintf("%.2f", sum)}}})
	}
	write(w, map[string]any{"Reports": []any{map[string]any{"Rows": []any{map[string]any{"RowType": "Section", "Rows": rows}}}}})
}

func (f *Fake) org(w http.ResponseWriter, _ *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	lock := ""
	if f.lock != "" {
		lock = f.lock + "T00:00:00"
	}
	write(w, map[string]any{"Organisations": []any{map[string]string{"Name": "Acme Logistics", "PeriodLockDate": lock, "TaxNumber": "GB-TAX-0099"}}})
}
