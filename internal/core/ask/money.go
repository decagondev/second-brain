package ask

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// Run the money (sb-agents(7), Run the money; SB-8801 to SB-8807, LAW-48).
//
// The ledger (QuickBooks or Xero, read-only) is read by code from a finance space's ledger
// documents: accounts and their balances, budgets, the monthly profit and loss, bills and
// invoices with their dates and what is still open, and the date the books are closed
// through. Every view shows what it used, each line with its cite, and only to a reader who
// can open every ledger document it used (LAW-01, LAW-35). Nothing here posts, pays,
// approves or changes anything in the ledger (LAW-48): the month's close is checked, a
// variance explained, cash forecast, a purchase asked for and decided, and a bill checked,
// and a person does whatever moves money, in the ledger itself.

// Finance defaults.
const (
	DefaultVariancePercent = 10
	DefaultVarianceAmount  = 1000
	CashWeeks              = 13
	DuplicateBillDays      = 7
	PayrollMonths          = 3
)

// The close's steps (SB-8802).
const (
	CloseBank          = "bank-reconciled"
	CloseUncategorised = "no-uncategorised"
	CloseBillsIn       = "bills-entered"
	CloseAccruals      = "accruals-drafted"
	CloseLocked        = "books-locked"
)

// LedgerTxn is one bill or invoice.
type LedgerTxn struct {
	Key     string  `json:"-"`
	Cite    string  `json:"cite"`
	Party   string  `json:"party"` // the vendor or customer
	Account string  `json:"account,omitempty"`
	Class   string  `json:"class,omitempty"`
	Amount  float64 `json:"amount"`
	Open    float64 `json:"open"`
	Dated   string  `json:"dated"`
	Due     string  `json:"due"`
}

// LedgerLine is one amount on a report or budget, with its cite.
type LedgerLine struct {
	Amount float64
	Cite   string
}

// Ledger is what the finance views read from a space's ledger documents.
type Ledger struct {
	Cash        float64
	CashCites   []string
	Bills       []LedgerTxn
	Invoices    []LedgerTxn
	PL          map[string]map[string]LedgerLine // month -> line -> amount
	Budget      map[string]map[string]LedgerLine // month -> line -> amount
	BooksClosed string
	BooksCite   string
	Docs        []string // every ledger document used, KIND:ID
}

var ledgerLineRe = regexp.MustCompile(`^([^:\n]{1,120}):\s*(-?[0-9][0-9,]*(?:\.[0-9]+)?)\s*$`)

// fieldsOf reads "Name: value" lines.
func fieldsOf(text string) map[string]string {
	out := map[string]string{}
	for _, l := range strings.Split(text, "\n") {
		k, v, ok := strings.Cut(l, ":")
		if ok {
			out[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return out
}

func num(s string) float64 {
	f, _ := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(s), ",", ""), 64)
	return f
}

// ParseLedgerTxn reads a bill's or invoice's text (sb-connector(3), Ledgers).
func ParseLedgerTxn(text string) (LedgerTxn, bool) {
	f := fieldsOf(text)
	party := f["Vendor"]
	if party == "" {
		party = f["Customer"]
	}
	if party == "" || f["Amount"] == "" {
		return LedgerTxn{}, false
	}
	return LedgerTxn{Party: party, Account: f["Account"], Class: f["Class"], Amount: num(f["Amount"]), Open: num(f["Open"]), Dated: f["Dated"], Due: f["Due"]}, true
}

// ParseBudget reads a budget's lines into months: a QuickBooks budget ("Period: A to B",
// then "Account: amount" spread evenly over its months) or a Xero one ("YYYY-MM CODE:
// amount", the code named by names).
func ParseBudget(text string, names map[string]string) map[string]map[string]float64 {
	out := map[string]map[string]float64{}
	add := func(month, line string, v float64) {
		if out[month] == nil {
			out[month] = map[string]float64{}
		}
		out[month][line] += v
	}
	var months []string
	for _, l := range strings.Split(text, "\n") {
		if p, ok := strings.CutPrefix(l, "Period: "); ok {
			a, b, _ := strings.Cut(p, " to ")
			from, e1 := time.Parse(time.DateOnly, strings.TrimSpace(a))
			to, e2 := time.Parse(time.DateOnly, strings.TrimSpace(b))
			if e1 == nil && e2 == nil {
				for m := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, time.UTC); !m.After(to); m = m.AddDate(0, 1, 0) {
					months = append(months, m.Format("2006-01"))
				}
			}
			continue
		}
		m := ledgerLineRe.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		line, v := strings.TrimSpace(m[1]), num(m[2])
		if mon, code, ok := strings.Cut(line, " "); ok && isMonth(mon) {
			if n := names[code]; n != "" {
				code = n
			}
			add(mon, code, v)
			continue
		}
		for _, mon := range months {
			add(mon, line, v/float64(len(months)))
		}
	}
	return out
}

// isMonth says whether s is a month, YYYY-MM (found by FuzzLedgerAndPeopleText).
func isMonth(s string) bool {
	_, err := time.Parse("2006-01", s)
	return err == nil && len(s) == 7
}

// isLedger says whether a document is a ledger's, of the cell's accounting connector.
func (x Stewards) isLedger(c ports.Chunk) bool {
	return x.Accounting != "" && c.Kind == x.Accounting
}

// ledgerOf is space name's ledger as s may read it: ErrNotFound unless s can open every
// ledger document the space holds (LAW-01), or the space holds none.
func (x Stewards) ledgerOf(ctx context.Context, s *tenancy.Scope, name string) (Ledger, error) {
	if s != nil {
		if err := x.member(ctx, *s, name); err != nil {
			return Ledger{}, err
		}
	}
	first, texts, err := x.spaceDocs(ctx, name, time.Time{})
	if err != nil {
		return Ledger{}, err
	}
	l := Ledger{PL: map[string]map[string]LedgerLine{}, Budget: map[string]map[string]LedgerLine{}}
	names := map[string]string{}
	keys := make([]string, 0, len(first))
	for k, c := range first {
		if x.isLedger(c) {
			keys = append(keys, k)
			if f := fieldsOf(texts[k]); f["Code"] != "" {
				names[f["Code"]] = f["Name"]
			}
		}
	}
	if len(keys) == 0 {
		return Ledger{}, fmt.Errorf("%w: space %s holds no ledger", ErrNotFound, name)
	}
	sort.Strings(keys)
	if s != nil {
		if open, err := x.Agent.openAll(ctx, *s, keys); err != nil {
			return Ledger{}, err
		} else if !open {
			return Ledger{}, fmt.Errorf("%w: you can't open the whole ledger", ErrNotFound)
		}
	}
	l.Docs = keys
	for _, k := range keys {
		c, text := first[k], texts[k]
		id := strings.TrimPrefix(c.SourceID, "/")
		switch {
		case strings.HasPrefix(id, "accounts/"):
			if f := fieldsOf(text); strings.EqualFold(f["AccountType"], "BANK") {
				l.Cash += num(f["CurrentBalance"])
				l.CashCites = append(l.CashCites, c.Cite)
			}
		case strings.HasPrefix(id, "bills/"), strings.HasPrefix(id, "invoices/"):
			t, ok := ParseLedgerTxn(text)
			if !ok {
				continue
			}
			t.Key, t.Cite = k, c.Cite
			if strings.HasPrefix(id, "bills/") {
				l.Bills = append(l.Bills, t)
			} else {
				l.Invoices = append(l.Invoices, t)
			}
		case strings.HasPrefix(id, "reports/ProfitAndLoss/"):
			month := strings.TrimPrefix(id, "reports/ProfitAndLoss/")
			lines := map[string]LedgerLine{}
			for _, ln := range strings.Split(text, "\n") {
				if m := ledgerLineRe.FindStringSubmatch(ln); m != nil {
					lines[strings.TrimSpace(m[1])] = LedgerLine{Amount: num(m[2]), Cite: c.Cite}
				}
			}
			l.PL[month] = lines
		case strings.HasPrefix(id, "budgets/"):
			for month, lines := range ParseBudget(text, names) {
				if l.Budget[month] == nil {
					l.Budget[month] = map[string]LedgerLine{}
				}
				for line, v := range lines {
					cur := l.Budget[month][line]
					l.Budget[month][line] = LedgerLine{Amount: cur.Amount + v, Cite: c.Cite}
				}
			}
		case id == "books":
			l.BooksClosed, l.BooksCite = strings.TrimSpace(strings.TrimPrefix(text, "Books closed through:")), c.Cite
		}
	}
	sort.Slice(l.Bills, func(i, j int) bool { return l.Bills[i].Dated+l.Bills[i].Key < l.Bills[j].Dated+l.Bills[j].Key })
	sort.Slice(l.Invoices, func(i, j int) bool {
		return l.Invoices[i].Dated+l.Invoices[i].Key < l.Invoices[j].Dated+l.Invoices[j].Key
	})
	return l, nil
}

// vendorsOf are space name's vendor register, by title, as the business tick reads it.
func (x Stewards) vendorsOf(ctx context.Context, name string) (map[string]VendorMeta, map[string]string, error) {
	cand, err := x.candidates(ctx, []string{name}, RecordVendor)
	if err != nil {
		return nil, nil, err
	}
	out, cites := map[string]VendorMeta{}, map[string]string{}
	for _, r := range cand {
		if m, ok := ParseVendor(r.c.Text, r.c.Kind); ok {
			t := strings.ToLower(strings.TrimSpace(titleOrID(r.c)))
			out[t], cites[t] = m, r.c.Cite
		}
	}
	return out, cites, nil
}

// vendorFor is the register's vendor a party names: the same name, or one of the two
// containing the other.
func vendorFor(reg map[string]VendorMeta, party string) (string, VendorMeta, bool) {
	p := strings.ToLower(strings.TrimSpace(party))
	if m, ok := reg[p]; ok {
		return p, m, true
	}
	names := make([]string, 0, len(reg))
	for n := range reg {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if len(n) >= 3 && len(p) >= 3 && (strings.Contains(p, n) || strings.Contains(n, p)) {
			return n, reg[n], true
		}
	}
	return "", VendorMeta{}, false
}

// CloseStep is one step of the month's close (SB-8802).
type CloseStep struct {
	Step   string   `json:"step"`
	Name   string   `json:"name"`
	Pass   bool     `json:"pass"`
	Person bool     `json:"person,omitempty"` // a person marks it done
	Items  []string `json:"items"`
	Cites  []string `json:"cites"`
	By     string   `json:"by,omitempty"`
}

// CloseView is a month's close.
type CloseView struct {
	Space    string      `json:"space"`
	Month    string      `json:"month"`
	Steps    []CloseStep `json:"steps"`
	Closed   bool        `json:"closed"`
	ClosedOn string      `json:"closed_on,omitempty"`
	Days     int         `json:"working_days,omitempty"` // after the month's end
	Method   string      `json:"method"`
}

// CloseMethod says how the close is checked.
const CloseMethod = "Checked by code against the ledger: the month's profit and loss has no uncategorised amount, every vendor on the register with an annual cost has a bill dated in the month (an accrual is drafted for each that hasn't), and the books are closed through the month's end. The bank reconciliation is marked by a person, with evidence. Nothing is posted."

// CloseMarks are a month's marked steps, in the space's queue (SB-8802).
type CloseMarks struct {
	Month    string            `json:"month"`
	Marks    map[string]string `json:"marks"` // step -> who, with their evidence
	ClosedOn string            `json:"closed_on,omitempty"`
}

var uncategorisedRe = regexp.MustCompile(`(?i)uncategori[sz]ed|ask my accountant|suspense`)

// CheckClose is the close's steps by code, from a ledger, the register and marks (pure).
func CheckClose(l Ledger, reg map[string]VendorMeta, regCites map[string]string, month string, marks map[string]string) []CloseStep {
	end, _ := time.Parse("2006-01", month)
	end = end.AddDate(0, 1, -1)
	steps := []CloseStep{}
	bank := CloseStep{Step: CloseBank, Name: "Bank accounts reconciled through the month's end", Person: true, Items: []string{}, Cites: append([]string{}, l.CashCites...)}
	if by, ok := marks[CloseBank]; ok {
		bank.Pass, bank.By = true, by
	} else {
		bank.Items = append(bank.Items, "waits for a person to mark it, with evidence")
	}
	steps = append(steps, bank)
	unc := CloseStep{Step: CloseUncategorised, Name: "No uncategorised amounts", Pass: true, Items: []string{}, Cites: []string{}}
	lines := keysOf(l.PL[month])
	for _, line := range lines {
		v := l.PL[month][line]
		if uncategorisedRe.MatchString(line) && math.Abs(v.Amount) >= 0.005 {
			unc.Pass = false
			unc.Items = append(unc.Items, fmt.Sprintf("%s: %.2f", line, v.Amount))
			unc.Cites = append(unc.Cites, v.Cite)
		}
	}
	if l.PL[month] == nil {
		unc.Pass = false
		unc.Items = append(unc.Items, "no profit and loss for "+month+" in the ledger")
	}
	steps = append(steps, unc)
	billed := map[string]bool{}
	for _, b := range l.Bills {
		if strings.HasPrefix(b.Dated, month) {
			if n, _, ok := vendorFor(reg, b.Party); ok {
				billed[n] = true
			}
		}
	}
	in := CloseStep{Step: CloseBillsIn, Name: "Every recurring vendor billed for the month", Pass: true, Items: []string{}, Cites: []string{}}
	acc := CloseStep{Step: CloseAccruals, Name: "Accruals drafted for vendors not yet billed", Pass: true, Items: []string{}, Cites: []string{}}
	for _, n := range keysOf(reg) {
		m := reg[n]
		if !m.HasCost || m.AnnualCost <= 0 || billed[n] {
			continue
		}
		in.Pass = false
		in.Items = append(in.Items, "no bill from "+n+" dated in "+month)
		in.Cites = append(in.Cites, regCites[n])
		acc.Items = append(acc.Items, fmt.Sprintf("accrue %s: %.2f (a twelfth of its annual cost)", n, m.AnnualCost/12))
		acc.Cites = append(acc.Cites, regCites[n])
	}
	steps = append(steps, in, acc)
	lock := CloseStep{Step: CloseLocked, Name: "Books closed through the month's end", Items: []string{}, Cites: []string{}}
	if l.BooksCite != "" {
		lock.Cites = append(lock.Cites, l.BooksCite)
	}
	if l.BooksClosed != "" && l.BooksClosed >= end.Format(time.DateOnly) {
		lock.Pass = true
	} else {
		lock.Items = append(lock.Items, "the books are closed through "+orNone(l.BooksClosed))
	}
	steps = append(steps, lock)
	return steps
}

func orNone(s string) string {
	if s == "" {
		return "no date"
	}
	return s
}

// closeMarks is the month's marks in space name's queue, and its question's id ("" for none).
func (x Stewards) closeMarks(ctx context.Context, name, month string) (CloseMarks, string, error) {
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return CloseMarks{}, "", fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	for _, q := range qs {
		if q.Close != nil && q.Close.Month == month {
			return *q.Close, q.ID, nil
		}
	}
	return CloseMarks{Month: month, Marks: map[string]string{}}, "", nil
}

// CloseOf is a month's close of space name for a reader of its whole ledger (SB-8802).
func (x Stewards) CloseOf(ctx context.Context, s tenancy.Scope, name, month string) (CloseView, error) {
	if month == "" {
		month = x.Now().UTC().AddDate(0, -1, 0).Format("2006-01")
	}
	if _, err := time.Parse("2006-01", month); err != nil {
		return CloseView{}, fmt.Errorf("%w: month is YYYY-MM", ErrInvalid)
	}
	l, err := x.ledgerOf(ctx, &s, name)
	if err != nil {
		return CloseView{}, err
	}
	reg, cites, err := x.vendorsOf(ctx, name)
	if err != nil {
		return CloseView{}, err
	}
	marks, _, err := x.closeMarks(ctx, name, month)
	if err != nil {
		return CloseView{}, err
	}
	v := CloseView{Space: name, Month: month, Steps: CheckClose(l, reg, cites, month, marks.Marks), Method: CloseMethod, ClosedOn: marks.ClosedOn}
	v.Closed = true
	for _, st := range v.Steps {
		v.Closed = v.Closed && st.Pass
	}
	if marks.ClosedOn != "" {
		v.Days = closeDays(month, marks.ClosedOn)
	}
	return v, nil
}

// closeDays is how many working days after month's end the close was done on day.
func closeDays(month, day string) int {
	end, err := time.Parse("2006-01", month)
	if err != nil {
		return 0
	}
	end = end.AddDate(0, 1, 0)
	done, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return 0
	}
	n := 0
	for d := end; !d.After(done); d = d.AddDate(0, 0, 1) {
		if wd := d.Weekday(); wd != time.Saturday && wd != time.Sunday {
			n++
		}
	}
	return n
}

// CloseMark is POST /v1/spaces/NAME/close/MONTH/steps/STEP.
type CloseMark struct {
	Evidence string `json:"evidence"`
}

// MarkCloseStep is a steward or a holder of a finance role marking a person's step done,
// with evidence (SB-8802): only the bank reconciliation is a person's step.
func (x Stewards) MarkCloseStep(ctx context.Context, s tenancy.Scope, name, month, step string, m CloseMark) (CloseView, error) {
	if step != CloseBank {
		return CloseView{}, fmt.Errorf("%w: only %s is marked by a person; the rest are checked by code", ErrInvalid, CloseBank)
	}
	if strings.TrimSpace(m.Evidence) == "" {
		return CloseView{}, fmt.Errorf("%w: say what shows it is done", ErrInvalid)
	}
	if _, err := x.ledgerOf(ctx, &s, name); err != nil {
		return CloseView{}, err
	}
	cur, id, err := x.closeMarks(ctx, name, month)
	if err != nil {
		return CloseView{}, err
	}
	now := x.Now().UTC()
	mark := s.User() + ": " + firstLine(m.Evidence)
	if id == "" {
		cur.Marks[step] = mark
		sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: "The close of " + month, Space: SpaceKey(name), At: now,
			Close: &cur, Reply: &StewardReply{By: s.User(), Text: "close", Cites: []string{}, At: now}}
		if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
			return CloseView{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
	} else if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(u *StewardQuestion) error {
		u.Close.Marks[step] = mark
		return nil
	}); err != nil {
		return CloseView{}, err
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: "close:" + month, State: "close_" + step,
		Reason: "close step marked", Space: auditSpace(SpaceKey(name))}); err != nil {
		return CloseView{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return x.CloseOf(ctx, s, name, month)
}

// ledgerSpaces are the spaces holding ledger documents.
func (x Stewards) ledgerSpaces(ctx context.Context) ([]string, error) {
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, n := range names {
		first, _, err := x.spaceDocs(ctx, n, time.Time{})
		if err != nil {
			return nil, err
		}
		for _, c := range first {
			if x.isLedger(c) {
				out = append(out, n)
				break
			}
		}
	}
	return out, nil
}

// Closes is the business tick's part for SB-8802: on working days of a new month, last
// month's close is checked; the first day every step passes it is recorded, and the space's
// stewards are told how many working days it took.
func (x Stewards) Closes(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	if x.Accounting == "" {
		return nil, nil
	}
	spaces, err := x.ledgerSpaces(ctx)
	if err != nil {
		return nil, err
	}
	month := now.UTC().AddDate(0, -1, 0).Format("2006-01")
	var out []WorkNotice
	for _, name := range spaces {
		marks, id, err := x.closeMarks(ctx, name, month)
		if err != nil {
			return nil, err
		}
		if marks.ClosedOn != "" {
			continue
		}
		l, err := x.ledgerOf(ctx, nil, name)
		if err != nil {
			return nil, err
		}
		reg, cites, err := x.vendorsOf(ctx, name)
		if err != nil {
			return nil, err
		}
		pass := true
		for _, st := range CheckClose(l, reg, cites, month, marks.Marks) {
			pass = pass && st.Pass
		}
		if !pass || id == "" {
			continue
		}
		day := now.UTC().Format(time.DateOnly)
		if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(u *StewardQuestion) error {
			u.Close.ClosedOn = day
			return nil
		}); err != nil {
			return nil, err
		}
		to, err := x.stewardUsers(ctx, name)
		if err != nil {
			return nil, err
		}
		out = append(out, WorkNotice{To: to, Key: "close/" + name + "/" + month,
			Text: fmt.Sprintf("%s's %s close passed every check on working day %d.", name, month, closeDays(month, day))})
	}
	return out, nil
}

// stewardUsers are space name's active stewards, by user id.
func (x Stewards) stewardUsers(ctx context.Context, name string) ([]string, error) {
	if x.StewardPeople == nil {
		return nil, nil
	}
	ps, err := x.StewardPeople(ctx, SpaceKey(name))
	if err != nil {
		return nil, err
	}
	emails := make([]string, 0, len(ps))
	for _, p := range ps {
		emails = append(emails, p.Email)
	}
	return x.usersOf(ctx, emails), nil
}

// Variance is one line's month against its budget and the same month last year (SB-8803).
type Variance struct {
	Line     string        `json:"line"`
	Actual   float64       `json:"actual"`
	Budget   float64       `json:"budget"`
	LastYear *float64      `json:"last_year,omitempty"`
	Delta    float64       `json:"delta"`
	Percent  float64       `json:"percent"`
	Cites    []string      `json:"cites"`
	Causes   []VarianceWhy `json:"causes"`
	NoCause  bool          `json:"no_cause,omitempty"`
}

// VarianceWhy is one cause code found, with its cite.
type VarianceWhy struct {
	Text string `json:"text"`
	Cite string `json:"cite"`
}

// VariancesView is a month's variances.
type VariancesView struct {
	Space     string     `json:"space"`
	Month     string     `json:"month"`
	Percent   int        `json:"threshold_percent"`
	Amount    int        `json:"threshold_amount"`
	Variances []Variance `json:"variances"`
	Method    string     `json:"method"`
}

// VarianceMethod says how variances are found and explained.
const VarianceMethod = "Found by code: each profit and loss line of the month against its budget, over the space's threshold in both percent and amount, beside the same month last year. Causes are found by code, each cited: the month's bills on that line by vendor, a vendor billed this month for the first time in the last three, a decided agent hire for staff lines. A line with none says so; nothing is guessed."

var staffLineRe = regexp.MustCompile(`(?i)payroll|salar|wage|staff|contractor|software|subscription`)

// ExplainVariances is a month's variances over the thresholds (pure): l's lines against
// their budget, causes from the month's bills and hires.
func ExplainVariances(l Ledger, month string, pct, amt int, hires []Hire) []Variance {
	out := []Variance{}
	start, err := time.Parse("2006-01", month)
	if err != nil {
		return out
	}
	lastYear := start.AddDate(-1, 0, 0).Format("2006-01")
	prior := map[string]bool{} // vendors billed in the three months before
	for i := 1; i <= 3; i++ {
		m := start.AddDate(0, -i, 0).Format("2006-01")
		for _, b := range l.Bills {
			if strings.HasPrefix(b.Dated, m) {
				prior[strings.ToLower(b.Party)] = true
			}
		}
	}
	for _, line := range keysOf(l.Budget[month]) {
		bud := l.Budget[month][line]
		act := l.PL[month][line]
		delta := act.Amount - bud.Amount
		if bud.Amount == 0 || math.Abs(delta) < float64(amt) || math.Abs(delta)/math.Abs(bud.Amount)*100 < float64(pct) {
			continue
		}
		v := Variance{Line: line, Actual: act.Amount, Budget: bud.Amount, Delta: delta, Percent: math.Round(delta/math.Abs(bud.Amount)*1000) / 10,
			Cites: []string{}, Causes: []VarianceWhy{}}
		for _, c := range []string{act.Cite, bud.Cite} {
			if c != "" {
				v.Cites = append(v.Cites, c)
			}
		}
		if ly, ok := l.PL[lastYear][line]; ok {
			a := ly.Amount
			v.LastYear = &a
			v.Cites = append(v.Cites, ly.Cite)
		}
		byVendor := map[string]float64{}
		vendorCite := map[string]string{}
		for _, b := range l.Bills {
			if strings.HasPrefix(b.Dated, month) && strings.EqualFold(b.Account, line) {
				byVendor[b.Party] += b.Amount
				if vendorCite[b.Party] == "" {
					vendorCite[b.Party] = b.Cite
				}
			}
		}
		for _, p := range keysOf(byVendor) {
			why := fmt.Sprintf("bills from %s this month: %.2f", p, byVendor[p])
			if !prior[strings.ToLower(p)] {
				why += ", a vendor not billed in the three months before"
			}
			v.Causes = append(v.Causes, VarianceWhy{Text: why, Cite: vendorCite[p]})
		}
		if staffLineRe.MatchString(line) {
			for _, h := range hires {
				if h.State == HireHired && h.Decided != nil && h.Decided.UTC().Format("2006-01") == month && h.Case != nil {
					v.Causes = append(v.Causes, VarianceWhy{Text: fmt.Sprintf("agent %s hired for %s this month, forecast %.2f a month", h.Agent, h.Role, h.Case.CostUSD),
						Cite: "hire:" + h.ID})
				}
			}
		}
		v.NoCause = len(v.Causes) == 0
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return math.Abs(out[i].Delta) > math.Abs(out[j].Delta) })
	return out
}

// thresholds are space name's variance thresholds.
func (x Stewards) thresholds(name string) (int, int) {
	p, a := DefaultVariancePercent, DefaultVarianceAmount
	if x.Finance != nil {
		f := x.Finance(name)
		if f.VariancePercent > 0 {
			p = f.VariancePercent
		}
		if f.VarianceAmount > 0 {
			a = f.VarianceAmount
		}
	}
	return p, a
}

// FinanceSettings are a space's sb-space(5) finance fields.
type FinanceSettings struct {
	VariancePercent int
	VarianceAmount  int
	CashFloor       float64
	LedgerClass     string
}

// VariancesOf is a month's variances in space name for a reader of its whole ledger.
func (x Stewards) VariancesOf(ctx context.Context, s tenancy.Scope, name, month string) (VariancesView, error) {
	if month == "" {
		month = x.Now().UTC().AddDate(0, -1, 0).Format("2006-01")
	}
	if _, err := time.Parse("2006-01", month); err != nil {
		return VariancesView{}, fmt.Errorf("%w: month is YYYY-MM", ErrInvalid)
	}
	l, err := x.ledgerOf(ctx, &s, name)
	if err != nil {
		return VariancesView{}, err
	}
	var hires []Hire
	if x.Work != nil {
		if hires, err = x.Work.Hires(ctx, x.Agent.Tenant); err != nil {
			return VariancesView{}, fmt.Errorf("%w: hires: %v", ErrUnavailable, err)
		}
	}
	p, a := x.thresholds(name)
	return VariancesView{Space: name, Month: month, Percent: p, Amount: a, Variances: ExplainVariances(l, month, p, a, hires), Method: VarianceMethod}, nil
}

// CashWeek is one week of cash ahead (SB-8804).
type CashWeek struct {
	Week    string   `json:"week"` // its Monday
	In      float64  `json:"in"`
	Out     float64  `json:"out"`
	Balance float64  `json:"balance"`
	Inputs  []string `json:"inputs"`
}

// CashView is 13 weeks of cash, by code.
type CashView struct {
	Space  string     `json:"space"`
	Start  float64    `json:"start"`
	Weeks  []CashWeek `json:"weeks"`
	Lowest float64    `json:"lowest"`
	LowAt  string     `json:"lowest_week"`
	Floor  float64    `json:"floor,omitempty"`
	Below  bool       `json:"below_floor,omitempty"`
	Cites  []string   `json:"cites"`
	Method string     `json:"method"`
}

// CashMethod says how cash ahead is forecast.
const CashMethod = "Arithmetic by code: today's bank balances; open invoices in by their due week, open bills out by theirs (anything past due in the first week); each department's payroll as the average of its last three months' payroll lines, spread by week; vendors on the register with an annual cost and no bill in the ledger, a fifty-second of it each week; and each agent hired with a business case, its forecast monthly cost. No model forecasts any of it."

var payrollRe = regexp.MustCompile(`(?i)payroll|salar|wage`)

// ForecastCash is cash ahead by code (pure): from l, the register's vendors with no bill,
// hired agents' monthly costs, starting the week of now.
func ForecastCash(l Ledger, reg map[string]VendorMeta, hired []float64, now time.Time, floor float64) CashView {
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	monday := day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
	v := CashView{Start: math.Round(l.Cash*100) / 100, Weeks: []CashWeek{}, Floor: floor, Cites: append([]string{}, l.CashCites...), Method: CashMethod}
	weeks := make([]CashWeek, CashWeeks)
	for i := range weeks {
		weeks[i] = CashWeek{Week: monday.AddDate(0, 0, 7*i).Format(time.DateOnly), Inputs: []string{}}
	}
	weekOf := func(due string) int {
		d, err := time.Parse(time.DateOnly, due)
		if err != nil || d.Before(monday) {
			return 0
		}
		i := int(d.Sub(monday).Hours() / 24 / 7)
		if i >= CashWeeks {
			return -1
		}
		return i
	}
	for _, in := range l.Invoices {
		if in.Open <= 0 {
			continue
		}
		if i := weekOf(in.Due); i >= 0 {
			weeks[i].In += in.Open
			weeks[i].Inputs = append(weeks[i].Inputs, fmt.Sprintf("+%.2f invoice to %s due %s", in.Open, in.Party, in.Due))
			v.Cites = append(v.Cites, in.Cite)
		}
	}
	billed := map[string]bool{}
	for _, b := range l.Bills {
		if n, _, ok := vendorFor(reg, b.Party); ok {
			billed[n] = true
		}
		if b.Open <= 0 {
			continue
		}
		if i := weekOf(b.Due); i >= 0 {
			weeks[i].Out += b.Open
			weeks[i].Inputs = append(weeks[i].Inputs, fmt.Sprintf("-%.2f bill from %s due %s", b.Open, b.Party, b.Due))
			v.Cites = append(v.Cites, b.Cite)
		}
	}
	// Payroll: the last three months of payroll lines, as a weekly amount.
	months := keysOf(l.PL)
	sort.Sort(sort.Reverse(sort.StringSlice(months)))
	cur := now.UTC().Format("2006-01")
	payroll, n := 0.0, 0
	for _, m := range months {
		if m >= cur || n == PayrollMonths {
			continue
		}
		for line, a := range l.PL[m] {
			if payrollRe.MatchString(line) {
				payroll += a.Amount
				v.Cites = append(v.Cites, a.Cite)
			}
		}
		n++
	}
	weekly := 0.0
	if n > 0 {
		weekly = payroll / float64(n) * 12 / 52
	}
	for _, name := range keysOf(reg) {
		m := reg[name]
		if m.HasCost && m.AnnualCost > 0 && !billed[name] {
			weekly += m.AnnualCost / 52
		}
	}
	for _, c := range hired {
		weekly += c * 12 / 52
	}
	bal := l.Cash
	v.Lowest, v.LowAt = math.Inf(1), ""
	for i := range weeks {
		if weekly > 0 {
			weeks[i].Out += weekly
			weeks[i].Inputs = append(weeks[i].Inputs, fmt.Sprintf("-%.2f payroll, recurring vendors and hired agents a week", weekly))
		}
		bal += weeks[i].In - weeks[i].Out
		weeks[i].In, weeks[i].Out = math.Round(weeks[i].In*100)/100, math.Round(weeks[i].Out*100)/100
		weeks[i].Balance = math.Round(bal*100) / 100
		if weeks[i].Balance < v.Lowest {
			v.Lowest, v.LowAt = weeks[i].Balance, weeks[i].Week
		}
	}
	v.Weeks = weeks
	v.Below = floor > 0 && v.Lowest < floor
	v.Cites = uniq(v.Cites)
	return v
}

// hiredCosts are the hired agents' forecast monthly costs.
func (x Stewards) hiredCosts(ctx context.Context) ([]float64, error) {
	if x.Work == nil {
		return nil, nil
	}
	hs, err := x.Work.Hires(ctx, x.Agent.Tenant)
	if err != nil {
		return nil, fmt.Errorf("%w: hires: %v", ErrUnavailable, err)
	}
	var out []float64
	for _, h := range hs {
		if h.State == HireHired && h.Retired == "" && h.Case != nil && h.Case.CostUSD > 0 {
			out = append(out, h.Case.CostUSD)
		}
	}
	return out, nil
}

// CashOf is cash ahead in space name for a reader of its whole ledger (SB-8804).
func (x Stewards) CashOf(ctx context.Context, s tenancy.Scope, name string) (CashView, error) {
	l, err := x.ledgerOf(ctx, &s, name)
	if err != nil {
		return CashView{}, err
	}
	return x.cash(ctx, name, l)
}

func (x Stewards) cash(ctx context.Context, name string, l Ledger) (CashView, error) {
	reg, _, err := x.vendorsOf(ctx, name)
	if err != nil {
		return CashView{}, err
	}
	hired, err := x.hiredCosts(ctx)
	if err != nil {
		return CashView{}, err
	}
	floor := 0.0
	if x.Finance != nil {
		floor = x.Finance(name).CashFloor
	}
	v := ForecastCash(l, reg, hired, x.Now().UTC(), floor)
	v.Space = name
	return v, nil
}

// CashWarnings is the business tick's part for SB-8804: on Mondays, a space whose lowest
// week falls under its floor tells its stewards, counts only.
func (x Stewards) CashWarnings(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	if x.Accounting == "" || now.In(x.zone()).Weekday() != time.Monday {
		return nil, nil
	}
	spaces, err := x.ledgerSpaces(ctx)
	if err != nil {
		return nil, err
	}
	var out []WorkNotice
	for _, name := range spaces {
		l, err := x.ledgerOf(ctx, nil, name)
		if err != nil {
			return nil, err
		}
		v, err := x.cash(ctx, name, l)
		if err != nil {
			return nil, err
		}
		if !v.Below {
			continue
		}
		to, err := x.stewardUsers(ctx, name)
		if err != nil {
			return nil, err
		}
		out = append(out, WorkNotice{To: to, Key: "cash/" + name + "/" + now.UTC().Format(time.DateOnly),
			Text: fmt.Sprintf("Early warning: %s's cash ahead falls under its floor in the week of %s. See GET /v1/spaces/%s/cash.", name, v.LowAt, name)})
	}
	return out, nil
}
