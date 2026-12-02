// Package xero is the read-only Xero ledger connector (sb-connector(3), accounting: xero;
// SB-8801, ADR-0027): the chart of accounts as declared fields, budgets, the profit and loss
// for the last 13 months, bills (ACCPAY) and invoices (ACCREC) dated in them, and the
// period lock date, written as every ledger adapter writes them (package ledger). Bank
// account numbers, tax numbers, contact details and payroll are never read. Standard
// library only.
package xero

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"example.com/second-brain/internal/core/ledger"
	"example.com/second-brain/internal/core/ports"
)

// Registrar learns secret values so logs can redact them.
type Registrar interface{ Register(secret string) }

// Declared are an account's fields; none is sensitive.
var Declared = []ports.Field{{Name: "Name"}, {Name: "AccountType"}, {Name: "Code"}, {Name: "Classification"}, {Name: "Description"}}

// Months is how many calendar months of reports, bills and invoices are indexed.
const Months = 13

// Readers is the prefilter entry for the company's listed readers.
const Readers = "xero:readers"

// Connector reads one Xero organisation.
type Connector struct {
	Base   string // "" is https://api.xero.com
	HTTP   *http.Client
	Redact Registrar
	// Creds returns vault://tenants/TENANT/connectors/accounting:
	// {"access_token": "…", "tenant_id": "…", "readers": ["…"]}.
	Creds func(ctx context.Context) (string, error)
	Now   func() time.Time
}

var (
	_ ports.Connector     = (*Connector)(nil)
	_ ports.FieldDeclarer = (*Connector)(nil)
)

// ErrNotSupported is Act on this read-only connector.
var ErrNotSupported = errors.New("ENOTSUP: xero connector is read-only")

// APIVersion is the connector contract version.
func (c *Connector) APIVersion() int { return ports.ConnectorAPIVersion }

// Fields declares an account's fields.
func (c *Connector) Fields() ([]ports.Field, bool) {
	return append([]ports.Field(nil), Declared...), true
}

// Act is not supported.
func (c *Connector) Act(context.Context, ports.Action, ports.IdempotencyKey) (ports.Receipt, error) {
	return ports.Receipt{}, ErrNotSupported
}

type creds struct {
	AccessToken string    `json:"access_token"`
	TenantID    string    `json:"tenant_id"`
	Readers     *[]string `json:"readers"`
}

func (c *Connector) creds(ctx context.Context) (creds, error) {
	raw, err := c.Creds(ctx)
	if err != nil {
		return creds{}, fmt.Errorf("xero: credentials: %w", err)
	}
	var k creds
	if err := json.Unmarshal([]byte(raw), &k); err != nil || k.AccessToken == "" || k.TenantID == "" {
		return creds{}, errors.New("xero: credentials must be {\"access_token\", \"tenant_id\", \"readers\"}")
	}
	if c.Redact != nil {
		c.Redact.Register(k.AccessToken)
	}
	return k, nil
}

type apiError struct{ status int }

func (e *apiError) Error() string { return fmt.Sprintf("xero: HTTP %d", e.status) }

// HTTPStatus is the status Xero answered with (ports.StatusError).
func (e *apiError) HTTPStatus() int { return e.status }

func (c *Connector) get(ctx context.Context, k creds, p string, q url.Values, since time.Time, v any) error {
	base := c.Base
	if base == "" {
		base = "https://api.xero.com"
	}
	u := base + "/api.xro/2.0" + p
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+k.AccessToken)
	req.Header.Set("Xero-tenant-id", k.TenantID)
	req.Header.Set("Accept", "application/json")
	if !since.IsZero() {
		req.Header.Set("If-Modified-Since", since.UTC().Format(http.TimeFormat))
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("xero: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotModified {
		return nil
	}
	if resp.StatusCode/100 != 2 {
		return &apiError{resp.StatusCode}
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(v)
}

// msDate is Xero's /Date(1700000000000+0000)/.
var msDate = regexp.MustCompile(`/Date\((-?\d+)`)

func micros(s string) (int, error) {
	m := msDate.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("xero: bad date %q", s)
	}
	ms, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return 0, err
	}
	return int(ms * 1000), nil
}

func day(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}

func amount(f float64) string { return strconv.FormatFloat(f, 'f', 2, 64) }

// account, invoice and budget hold only what may be read: never BankAccountNumber, TaxNumber
// or a contact's details.
type account struct {
	AccountID   string `json:"AccountID"`
	Code        string `json:"Code"`
	Name        string `json:"Name"`
	Type        string `json:"Type"`
	Class       string `json:"Class"`
	Description string `json:"Description"`
	Status      string `json:"Status"`
	Updated     string `json:"UpdatedDateUTC"`
}

type invoice struct {
	InvoiceID string `json:"InvoiceID"`
	Type      string `json:"Type"` // ACCPAY is a bill, ACCREC an invoice
	Contact   struct {
		Name string `json:"Name"`
	} `json:"Contact"`
	Total     float64 `json:"Total"`
	AmountDue float64 `json:"AmountDue"`
	Date      string  `json:"DateString"`
	Due       string  `json:"DueDateString"`
	Status    string  `json:"Status"`
	Updated   string  `json:"UpdatedDateUTC"`
	LineItems []struct {
		AccountCode string `json:"AccountCode"`
		Tracking    []struct {
			Name   string `json:"Name"`
			Option string `json:"Option"`
		} `json:"Tracking"`
	} `json:"LineItems"`
}

type budget struct {
	BudgetID    string `json:"BudgetID"`
	Description string `json:"Description"`
	Updated     string `json:"UpdatedDateUTC"`
	BudgetLines []struct {
		AccountCode    string `json:"AccountCode"`
		BudgetBalances []struct {
			Period string  `json:"Period"`
			Amount float64 `json:"Amount"`
		} `json:"BudgetBalances"`
	} `json:"BudgetLines"`
}

func (c *Connector) now() time.Time {
	if c.Now == nil {
		return time.Now().UTC()
	}
	return c.Now().UTC()
}

func (c *Connector) months() []string {
	n := c.now()
	first := time.Date(n.Year(), n.Month(), 1, 0, 0, 0, 0, time.UTC)
	out := make([]string, Months)
	for i := range out {
		out[i] = first.AddDate(0, -i, 0).Format("2006-01")
	}
	return out
}

func (c *Connector) since() string {
	m := c.months()
	return m[len(m)-1] + "-01"
}

func (c *Connector) accounts(ctx context.Context, k creds, since time.Time) ([]account, error) {
	var v struct {
		Accounts []account `json:"Accounts"`
	}
	if err := c.get(ctx, k, "/Accounts", nil, since, &v); err != nil {
		return nil, err
	}
	return v.Accounts, nil
}

// invoices pages through bills and invoices dated in the months indexed (100 a page).
func (c *Connector) invoices(ctx context.Context, k creds, since time.Time) ([]invoice, error) {
	from, _ := time.Parse("2006-01-02", c.since())
	where := fmt.Sprintf("Date>=DateTime(%d,%02d,%02d)", from.Year(), from.Month(), from.Day())
	var all []invoice
	for page := 1; page <= 100; page++ {
		var v struct {
			Invoices []invoice `json:"Invoices"`
		}
		if err := c.get(ctx, k, "/Invoices", url.Values{"where": {where}, "page": {strconv.Itoa(page)}}, since, &v); err != nil {
			return nil, err
		}
		all = append(all, v.Invoices...)
		if len(v.Invoices) < 100 {
			break
		}
	}
	return all, nil
}

func (c *Connector) budgets(ctx context.Context, k creds) ([]budget, error) {
	var v struct {
		Budgets []budget `json:"Budgets"`
	}
	if err := c.get(ctx, k, "/Budgets", nil, time.Time{}, &v); err != nil {
		return nil, err
	}
	return v.Budgets, nil
}

func docID(in invoice) string {
	if in.Type == "ACCPAY" {
		return "bills/" + in.InvoiceID
	}
	return "invoices/" + in.InvoiceID
}

// Fetch reads one account, budget, bill, invoice, monthly report or the books.
func (c *Connector) Fetch(ctx context.Context, ref ports.SourceRef) (ports.Document, error) {
	k, err := c.creds(ctx)
	if err != nil {
		return ports.Document{}, err
	}
	parts := strings.Split(ref.ID, "/")
	switch {
	case len(parts) == 2 && parts[0] == "accounts":
		as, err := c.accounts(ctx, k, time.Time{})
		if err != nil {
			return ports.Document{}, err
		}
		for _, a := range as {
			if a.AccountID != parts[1] || a.Status == "DELETED" {
				continue
			}
			ver, err := micros(a.Updated)
			if err != nil {
				return ports.Document{}, err
			}
			fields := map[string]string{"Name": a.Name, "AccountType": a.Type, "Code": a.Code, "Classification": a.Class, "Description": a.Description}
			for f, v := range fields {
				if v == "" {
					delete(fields, f)
				}
			}
			return ports.Document{Ref: ref, Version: ver, Title: a.Name, Fields: fields, ACLPrefilter: []string{Readers},
				Location: "accounts/" + a.Class + "/" + a.Name}, nil
		}
		return ports.Document{}, &apiError{http.StatusNotFound}
	case len(parts) == 2 && (parts[0] == "bills" || parts[0] == "invoices"):
		var v struct {
			Invoices []invoice `json:"Invoices"`
		}
		if err := c.get(ctx, k, "/Invoices/"+url.PathEscape(parts[1]), nil, time.Time{}, &v); err != nil {
			return ports.Document{}, err
		}
		if len(v.Invoices) != 1 || docID(v.Invoices[0]) != ref.ID {
			return ports.Document{}, &apiError{http.StatusNotFound}
		}
		in := v.Invoices[0]
		ver, err := micros(in.Updated)
		if err != nil {
			return ports.Document{}, err
		}
		if in.Type == "ACCPAY" {
			acct, class := "", ""
			if len(in.LineItems) > 0 {
				acct = in.LineItems[0].AccountCode
				if len(in.LineItems[0].Tracking) > 0 {
					class = in.LineItems[0].Tracking[0].Option
				}
			}
			return ports.Document{Ref: ref, Version: ver, Title: "Bill from " + in.Contact.Name + ", " + day(in.Date),
				Text:         ledger.BillText(in.Contact.Name, amount(in.Total), amount(in.AmountDue), day(in.Date), day(in.Due), acct, class),
				ACLPrefilter: []string{Readers}, Location: "bills/" + in.Contact.Name}, nil
		}
		return ports.Document{Ref: ref, Version: ver, Title: "Invoice to " + in.Contact.Name + ", " + day(in.Date),
			Text:         ledger.InvoiceText(in.Contact.Name, amount(in.Total), amount(in.AmountDue), day(in.Date), day(in.Due)),
			ACLPrefilter: []string{Readers}, Location: "invoices/" + in.Contact.Name}, nil
	case len(parts) == 2 && parts[0] == "budgets":
		bs, err := c.budgets(ctx, k)
		if err != nil {
			return ports.Document{}, err
		}
		for _, b := range bs {
			if b.BudgetID != parts[1] {
				continue
			}
			ver, err := micros(b.Updated)
			if err != nil {
				return ports.Document{}, err
			}
			var lines []string
			for _, l := range b.BudgetLines {
				for _, bal := range l.BudgetBalances {
					lines = append(lines, bal.Period+" "+l.AccountCode+": "+amount(bal.Amount))
				}
			}
			sort.Strings(lines)
			return ports.Document{Ref: ref, Version: ver, Title: b.Description, Text: strings.Join(lines, "\n"), ACLPrefilter: []string{Readers},
				Location: "budgets/" + b.Description}, nil
		}
		return ports.Document{}, &apiError{http.StatusNotFound}
	case len(parts) == 3 && parts[0] == "reports" && parts[1] == "ProfitAndLoss" && contains(c.months(), parts[2]):
		return c.report(ctx, k, ref, parts[2])
	case ref.ID == "books":
		var v struct {
			Organisations []struct {
				PeriodLockDate string `json:"PeriodLockDate"`
			} `json:"Organisations"`
		}
		if err := c.get(ctx, k, "/Organisation", nil, time.Time{}, &v); err != nil {
			return ports.Document{}, err
		}
		closed := ""
		if len(v.Organisations) > 0 {
			closed = day(v.Organisations[0].PeriodLockDate)
		}
		return ports.Document{Ref: ref, Version: int(c.now().Truncate(time.Hour).UnixMicro()), Title: "Books", Text: ledger.BooksText(closed),
			ACLPrefilter: []string{Readers}, Location: "books"}, nil
	}
	return ports.Document{}, fmt.Errorf("xero: bad document id %q", ref.ID)
}

func (c *Connector) report(ctx context.Context, k creds, ref ports.SourceRef, month string) (ports.Document, error) {
	start, _ := time.Parse("2006-01", month)
	end := start.AddDate(0, 1, -1)
	var v struct {
		Reports []struct {
			Rows []struct {
				RowType string `json:"RowType"`
				Cells   []struct {
					Value string `json:"Value"`
				} `json:"Cells"`
				Rows []struct {
					RowType string `json:"RowType"`
					Cells   []struct {
						Value string `json:"Value"`
					} `json:"Cells"`
				} `json:"Rows"`
			} `json:"Rows"`
		} `json:"Reports"`
	}
	q := url.Values{"fromDate": {start.Format("2006-01-02")}, "toDate": {end.Format("2006-01-02")}}
	if err := c.get(ctx, k, "/Reports/ProfitAndLoss", q, time.Time{}, &v); err != nil {
		return ports.Document{}, err
	}
	var lines []string
	if len(v.Reports) > 0 {
		for _, sec := range v.Reports[0].Rows {
			for _, r := range sec.Rows {
				if r.RowType == "Row" && len(r.Cells) >= 2 {
					lines = append(lines, r.Cells[0].Value+": "+r.Cells[1].Value)
				}
			}
		}
	}
	ver := int(start.UnixMicro())
	if month == c.months()[0] { // the open month: read again each hour
		ver = int(c.now().Truncate(time.Hour).UnixMicro())
	}
	return ports.Document{Ref: ref, Version: ver, Title: "Profit and loss, " + month, Text: strings.Join(lines, "\n"), ACLPrefilter: []string{Readers},
		Location: "reports/ProfitAndLoss/" + month}, nil
}

// ACL answers from the tenant's list of Xero readers. Anything Xero can't answer is Unknown
// (LAW-03).
func (c *Connector) ACL(ctx context.Context, u ports.UserRef, refs []ports.SourceRef) ([]ports.Verdict, error) {
	out := make([]ports.Verdict, len(refs))
	k, err := c.creds(ctx)
	if err != nil || k.Readers == nil || u.Email == "" {
		return out, nil //nolint:nilerr // an ACL that can't ask answers Unknown, never an error (LAW-03)
	}
	reader := false
	for _, r := range *k.Readers {
		reader = reader || strings.EqualFold(r, u.Email)
	}
	if !reader {
		for i := range out {
			out[i] = ports.VerdictDeny
		}
		return out, nil
	}
	ids, err := c.allIDs(ctx, k)
	if err != nil {
		return out, nil //nolint:nilerr // an ACL that can't ask answers Unknown, never an error (LAW-03)
	}
	exists := map[string]bool{}
	for _, id := range ids {
		exists[id] = true
	}
	for i, ref := range refs {
		out[i] = map[bool]ports.Verdict{true: ports.VerdictAllow, false: ports.VerdictDeny}[exists[ref.ID]]
	}
	return out, nil
}

func (c *Connector) allIDs(ctx context.Context, k creds) ([]string, error) {
	as, err := c.accounts(ctx, k, time.Time{})
	if err != nil {
		return nil, err
	}
	ins, err := c.invoices(ctx, k, time.Time{})
	if err != nil {
		return nil, err
	}
	bs, err := c.budgets(ctx, k)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, a := range as {
		if a.Status != "DELETED" {
			out = append(out, "accounts/"+a.AccountID)
		}
	}
	for _, in := range ins {
		if in.Status != "DELETED" && in.Status != "VOIDED" {
			out = append(out, docID(in))
		}
	}
	for _, b := range bs {
		out = append(out, "budgets/"+b.BudgetID)
	}
	for _, m := range c.months() {
		out = append(out, "reports/ProfitAndLoss/"+m)
	}
	return append(out, "books"), nil
}

type cursor struct {
	T       string `json:"t"`
	Readers string `json:"readers"`
	Hour    string `json:"hour,omitempty"`
}

func readersHash(k creds) string {
	if k.Readers == nil {
		return ""
	}
	rs := append([]string(nil), *k.Readers...)
	for i := range rs {
		rs[i] = strings.ToLower(rs[i])
	}
	sort.Strings(rs)
	h := sha256.Sum256([]byte(strings.Join(rs, "\n")))
	return hex.EncodeToString(h[:8])
}

// Changes reports what changed since the cursor (Xero's If-Modified-Since); "" lists all.
func (c *Connector) Changes(ctx context.Context, cur ports.Cursor) (ports.ChangeSet, ports.Cursor, error) {
	k, err := c.creds(ctx)
	if err != nil {
		return nil, cur, err
	}
	var prev cursor
	if cur != "" {
		if err := json.Unmarshal([]byte(cur), &prev); err != nil {
			return nil, cur, errors.New("xero: bad cursor")
		}
	}
	var since time.Time
	if prev.T != "" {
		if since, err = time.Parse(time.RFC3339, prev.T); err != nil {
			return nil, cur, errors.New("xero: bad cursor")
		}
	}
	latest := since
	seen := func(s string) {
		if m, err := micros(s); err == nil {
			if t := time.UnixMicro(int64(m)).UTC(); t.After(latest) {
				latest = t
			}
		}
	}
	var set ports.ChangeSet
	if cur == "" {
		ids, err := c.allIDs(ctx, k)
		if err != nil {
			return nil, cur, err
		}
		for _, id := range ids {
			set = append(set, ports.Change{Ref: ports.SourceRef{Kind: "accounting", ID: id}})
		}
		as, err := c.accounts(ctx, k, time.Time{})
		if err != nil {
			return nil, cur, err
		}
		ins, err := c.invoices(ctx, k, time.Time{})
		if err != nil {
			return nil, cur, err
		}
		for _, a := range as {
			seen(a.Updated)
		}
		for _, in := range ins {
			seen(in.Updated)
		}
	} else {
		as, err := c.accounts(ctx, k, since)
		if err != nil {
			return nil, cur, err
		}
		for _, a := range as {
			seen(a.Updated)
			set = append(set, ports.Change{Ref: ports.SourceRef{Kind: "accounting", ID: "accounts/" + a.AccountID}, Deleted: a.Status == "DELETED"})
		}
		ins, err := c.invoices(ctx, k, since)
		if err != nil {
			return nil, cur, err
		}
		for _, in := range ins {
			seen(in.Updated)
			set = append(set, ports.Change{Ref: ports.SourceRef{Kind: "accounting", ID: docID(in)}, Deleted: in.Status == "DELETED" || in.Status == "VOIDED"})
		}
		hour := c.now().Truncate(time.Hour).Format(time.RFC3339)
		if hour != prev.Hour || len(as) > 0 {
			set = append(set, ports.Change{Ref: ports.SourceRef{Kind: "accounting", ID: "reports/ProfitAndLoss/" + c.months()[0]}},
				ports.Change{Ref: ports.SourceRef{Kind: "accounting", ID: "books"}})
		}
		if h := readersHash(k); h != prev.Readers {
			ids, err := c.allIDs(ctx, k)
			if err != nil {
				return nil, cur, err
			}
			changed := map[string]bool{}
			for _, ch := range set {
				changed[ch.Ref.ID] = true
			}
			for _, id := range ids {
				if !changed[id] {
					set = append(set, ports.Change{Ref: ports.SourceRef{Kind: "accounting", ID: id}, ACLOnly: true})
				}
			}
		}
	}
	b, _ := json.Marshal(cursor{T: latest.Format(time.RFC3339), Readers: readersHash(k), Hour: c.now().Truncate(time.Hour).Format(time.RFC3339)})
	return set, ports.Cursor(b), nil
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}
