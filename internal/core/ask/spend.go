package ask

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// Spending (sb-agents(7), Run the money; SB-8805 to SB-8807, LAW-48): asking to spend, bills
// checked before a person approves them in the ledger, what each department costs, and the
// law that no agent moves money.

// SpendRequest is POST /v1/spaces/NAME/spend: what someone wants to buy.
type SpendRequest struct {
	What   string  `json:"what"`
	Vendor string  `json:"vendor,omitempty"`
	Amount float64 `json:"amount"`
	Per    string  `json:"per,omitempty"` // once, month or year
}

// SpendFacts are what code found for a spend request, each cited.
type SpendFacts struct {
	BudgetMonth   float64  `json:"budget_this_month"`
	SpentMonth    float64  `json:"spent_this_month"`
	LeftMonth     float64  `json:"left_this_month"`
	Vendor        string   `json:"vendor,omitempty"`
	VendorCite    string   `json:"vendor_cite,omitempty"`
	Contract      string   `json:"contract,omitempty"`
	AlreadyPaying []string `json:"already_paying"`
	Decider       string   `json:"decider"` // role:NAME, an email, or stewards
	DeciderCite   string   `json:"decider_cite,omitempty"`
	Cites         []string `json:"cites"`
	Hidden        bool     `json:"ledger_hidden,omitempty"` // the asker can't open the ledger: no amounts shown
}

// SpendAsk is a spend request in the space's queue, and its decision.
type SpendAsk struct {
	Request  SpendRequest `json:"request"`
	Facts    SpendFacts   `json:"facts"`
	Decision string       `json:"decision,omitempty"` // agree or decline
	By       string       `json:"by,omitempty"`
	Note     string       `json:"note,omitempty"`
}

// SpendDecision is POST /v1/spaces/NAME/spend/ID.
type SpendDecision struct {
	Agree bool   `json:"agree"`
	Note  string `json:"note,omitempty"`
}

var spendRightRe = regexp.MustCompile(`(?i)spend|purchas|buy|procure`)

// AskToSpend is a member asking to spend (SB-8805): code finds the month's budget left, the
// vendor and its contract, what the company already pays for that sounds alike and who
// decides, and puts it all in the space's queue for that decider. The purchase stays the
// asker's to make; nothing is bought.
func (x Stewards) AskToSpend(ctx context.Context, s tenancy.Scope, name string, r SpendRequest) (StewardQuestion, error) {
	if err := x.member(ctx, s, name); err != nil {
		return StewardQuestion{}, err
	}
	r.What = firstLine(r.What)
	switch {
	case r.What == "" || len([]rune(r.What)) > 300:
		return StewardQuestion{}, fmt.Errorf("%w: say what you want to buy, in at most 300 characters", ErrInvalid)
	case r.Amount <= 0 || math.IsInf(r.Amount, 0) || math.IsNaN(r.Amount):
		return StewardQuestion{}, fmt.Errorf("%w: amount is a positive number", ErrInvalid)
	case r.Per != "" && r.Per != "once" && r.Per != "month" && r.Per != "year":
		return StewardQuestion{}, fmt.Errorf("%w: per is once, month or year", ErrInvalid)
	}
	f := SpendFacts{AlreadyPaying: []string{}, Cites: []string{}, Decider: "stewards"}
	if l, err := x.ledgerSpend(ctx, s, name); err == nil {
		month := x.Now().UTC().Format("2006-01")
		for _, line := range keysOf(l.Budget[month]) {
			f.BudgetMonth += l.Budget[month][line].Amount
			f.Cites = append(f.Cites, l.Budget[month][line].Cite)
		}
		for _, line := range keysOf(l.PL[month]) {
			if a := l.PL[month][line]; a.Amount > 0 && !strings.Contains(strings.ToLower(line), "income") && !strings.Contains(strings.ToLower(line), "sales") {
				f.SpentMonth += a.Amount
			}
		}
		f.LeftMonth = math.Round((f.BudgetMonth-f.SpentMonth)*100) / 100
		f.BudgetMonth, f.SpentMonth = math.Round(f.BudgetMonth*100)/100, math.Round(f.SpentMonth*100)/100
	} else {
		f.Hidden = true
	}
	reg, cites, err := x.vendorsOf(ctx, name)
	if err != nil {
		return StewardQuestion{}, err
	}
	if r.Vendor != "" {
		if n, m, ok := vendorFor(reg, r.Vendor); ok {
			f.Vendor, f.VendorCite, f.Contract = n, cites[n], m.Contract
			f.Cites = append(f.Cites, cites[n])
		}
	}
	for _, n := range keysOf(reg) {
		if n != f.Vendor && wordShare(n, r.What) > 0 {
			f.AlreadyPaying = append(f.AlreadyPaying, n)
			f.Cites = append(f.Cites, cites[n])
		}
	}
	if rows, _, err := x.rightsOf(ctx, s, name); err == nil {
		for _, row := range rows {
			if spendRightRe.MatchString(row.Name) && row.Decides != "" {
				f.Decider, f.DeciderCite = row.Decides, row.Cite
				f.Cites = append(f.Cites, row.Cite)
				break
			}
		}
	}
	f.Cites = uniq(f.Cites)
	now := x.Now().UTC()
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: "Spend: " + r.What, Space: SpaceKey(name), At: now,
		Spend: &SpendAsk{Request: r, Facts: f}}
	if role := RoleOf(f.Decider); role != "" {
		sq.Role = &RoleRef{Name: role}
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: sq.ID, State: "spend_asked",
		PayloadSHA256: hashOf(r.What), Reason: "spend request", Space: auditSpace(SpaceKey(name))}); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	return sq, nil
}

// ledgerSpend is the ledger of the space holding one, as s reads it whole.
func (x Stewards) ledgerSpend(ctx context.Context, s tenancy.Scope, name string) (Ledger, error) {
	if l, err := x.ledgerOf(ctx, &s, name); err == nil {
		return l, nil
	}
	spaces, err := x.ledgerSpaces(ctx)
	if err != nil {
		return Ledger{}, err
	}
	for _, sp := range spaces {
		first, _, err := x.spaceDocs(ctx, sp, time.Time{})
		if err != nil {
			return Ledger{}, err
		}
		var keys []string
		for k, c := range first {
			if x.isLedger(c) {
				keys = append(keys, k)
			}
		}
		if open, err := x.Agent.openAll(ctx, s, keys); err == nil && open {
			return x.ledgerOf(ctx, nil, sp)
		}
	}
	return Ledger{}, ErrNotFound
}

// DecideSpend is the request's decider (a holder of its role, the email it names, or a
// steward when the chart names none) agreeing or declining; the asker is told.
func (x Stewards) DecideSpend(ctx context.Context, s tenancy.Scope, name, id string, d SpendDecision) (SpendAsk, error) {
	q, ok, err := x.Store.GetStewardQuestion(ctx, x.Agent.Tenant, id)
	if err != nil {
		return SpendAsk{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if !ok || q.Spend == nil || q.Space != SpaceKey(name) {
		return SpendAsk{}, ErrNotFound
	}
	if q.Spend.Decision != "" {
		return SpendAsk{}, fmt.Errorf("%w: it was decided already", ErrInvalid)
	}
	may := false
	if who := q.Spend.Facts.Decider; who == "stewards" {
		may = x.isSteward(ctx, s, name)
	} else if hs, err := x.holdersOf(ctx, name, who); err == nil {
		if ids := x.usersOf(ctx, hs); contains(ids, s.User()) {
			may = true
		}
	}
	if !may {
		return SpendAsk{}, fmt.Errorf("%w: only its decider decides it", ErrNotSteward)
	}
	now := x.Now().UTC()
	word := map[bool]string{true: DecideAgree, false: DecideDecline}[d.Agree]
	u, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(u *StewardQuestion) error {
		u.Spend.Decision, u.Spend.By, u.Spend.Note = word, s.User(), firstLine(d.Note)
		u.Reply = &StewardReply{By: s.User(), Text: word + ": " + firstLine(d.Note) + " The purchase is yours to make; nothing was bought.", Cites: []string{}, At: now}
		return nil
	})
	if err != nil {
		return SpendAsk{}, err
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "approval", Subject: id, State: "spend_" + word,
		Reason: "spend decided", Space: auditSpace(SpaceKey(name))}); err != nil {
		return SpendAsk{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return *u.Spend, nil
}

// BillFlag is a bill code found something wrong with, before a person approves it (SB-8806).
type BillFlag struct {
	Bill  string   `json:"bill"` // its cite
	Party string   `json:"vendor"`
	Why   []string `json:"why"`
}

// CheckBills flags open bills (pure): a likely duplicate (the same vendor and amount within
// DuplicateBillDays), more than the register's annual cost, or a vendor not on the register
// that no agreed spend request names.
func CheckBills(bills []LedgerTxn, reg map[string]VendorMeta, agreed []string) []BillFlag {
	out := []BillFlag{}
	byParty := map[string][]int{} // SB-9006: duplicates are looked for within a vendor's bills only
	for i, b := range bills {
		k := strings.ToLower(b.Party)
		byParty[k] = append(byParty[k], i)
	}
	for i, b := range bills {
		if b.Open <= 0 {
			continue
		}
		var why []string
		bd, _ := time.Parse(time.DateOnly, b.Dated)
		for _, j := range byParty[strings.ToLower(b.Party)] {
			o := bills[j]
			if i == j || math.Abs(o.Amount-b.Amount) >= 0.005 {
				continue
			}
			od, _ := time.Parse(time.DateOnly, o.Dated)
			if d := bd.Sub(od); d >= 0 && d <= DuplicateBillDays*24*time.Hour && (d > 0 || j < i) {
				why = append(why, "likely a duplicate of "+o.Cite)
				break
			}
		}
		if _, m, ok := vendorFor(reg, b.Party); ok {
			if m.HasCost && m.AnnualCost > 0 && b.Amount > m.AnnualCost {
				why = append(why, fmt.Sprintf("more than the vendor's annual cost on the register (%.2f)", m.AnnualCost))
			}
		} else {
			named := false
			for _, a := range agreed {
				named = named || wordShare(a, b.Party) > 0
			}
			if !named {
				why = append(why, "the vendor isn't on the register and no agreed spend request names it")
			}
		}
		if len(why) > 0 {
			out = append(out, BillFlag{Bill: b.Cite, Party: b.Party, Why: why})
		}
	}
	return out
}

// Bills is the business tick's part for SB-8806: each open bill code flags is put once in
// the space's queue for the role whose duties fit bills best, on its promise, and its
// holders are told a count. Approving and paying stay in the ledger, with a person.
func (x Stewards) Bills(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	if x.Accounting == "" {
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
		reg, _, err := x.vendorsOf(ctx, name)
		if err != nil {
			return nil, err
		}
		qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
		if err != nil {
			return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		flagged := map[string]bool{}
		var agreed []string
		for _, q := range qs {
			if q.BillFlag != nil {
				flagged[docKey(q.BillFlag.Bill)] = true
			}
			if q.Spend != nil && q.Spend.Decision == DecideAgree {
				agreed = append(agreed, q.Spend.Request.Vendor+" "+q.Spend.Request.What)
			}
		}
		role, found, err := x.owningRole(ctx, name, "pay supplier bills invoices accounts payable")
		if err != nil {
			return nil, err
		}
		n := 0
		for _, f := range CheckBills(l.Bills, reg, agreed) {
			if flagged[docKey(f.Bill)] {
				continue
			}
			f := f
			sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: "ledger", Question: "Check the bill from " + f.Party + " before it's approved",
				Space: SpaceKey(name), At: now.UTC(), BillFlag: &f}
			if found {
				sq.Role = &RoleRef{Name: role.Name}
				hours := DefaultHelpPromise
				if h := x.promiseHours(ctx, name, role.Name, "bills"); h > 0 {
					hours = h
				}
				by := AddWorkingHours(now.UTC(), hours, x.Zone)
				sq.Request = &RequestMeta{Category: "bills", Due: by, PromisedBy: &by}
			}
			if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
				return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
			}
			n++
		}
		if n == 0 || !found {
			continue
		}
		emails, _, err := x.RoleHolders(ctx, name, role.Name)
		if err != nil {
			return nil, err
		}
		out = append(out, WorkNotice{To: x.usersOf(ctx, emails), Key: "bills/" + name + "/" + now.UTC().Format(time.DateOnly),
			Text: fmt.Sprintf("%d bills in %s need a look before they're approved.", n, name)})
	}
	return out, nil
}

// SpaceSpend is what a department costs this quarter (SB-8807), for a reader of the ledger.
type SpaceSpend struct {
	Space      string        `json:"space"`
	Quarter    string        `json:"quarter"`
	Class      string        `json:"class,omitempty"`
	Ledger     float64       `json:"ledger"`
	TopVendors []VendorSpend `json:"top_vendors"`
	AIStaffUSD float64       `json:"ai_staff_usd"`
	Cites      []string      `json:"cites"`
	Method     string        `json:"method"`
}

// VendorSpend is one vendor's bills this quarter.
type VendorSpend struct {
	Vendor string  `json:"vendor"`
	Amount float64 `json:"amount"`
}

// SpendMethod says how a department's spend is counted.
const SpendMethod = "Counted by code: this quarter's bills in the ledger whose class is the space's ledger_class (every bill when it names none), their top five vendors, and the AI staff's cost in the space from the cost statement."

// SpendOf is space name's spend this quarter, for a member who can open the whole ledger.
func (x Stewards) SpendOf(ctx context.Context, s tenancy.Scope, name string) (SpaceSpend, error) {
	if err := x.member(ctx, s, name); err != nil {
		return SpaceSpend{}, err
	}
	l, err := x.ledgerSpend(ctx, s, name)
	if err != nil {
		return SpaceSpend{}, err
	}
	now := x.Now().UTC()
	q := (int(now.Month()) - 1) / 3
	from := time.Date(now.Year(), time.Month(q*3+1), 1, 0, 0, 0, 0, time.UTC)
	v := SpaceSpend{Space: name, Quarter: fmt.Sprintf("%d-Q%d", now.Year(), q+1), TopVendors: []VendorSpend{}, Cites: []string{}, Method: SpendMethod}
	if x.Finance != nil {
		v.Class = x.Finance(name).LedgerClass
	}
	byVendor := map[string]float64{}
	for _, b := range l.Bills {
		d, err := time.Parse(time.DateOnly, b.Dated)
		if err != nil || d.Before(from) || (v.Class != "" && !strings.EqualFold(b.Class, v.Class)) {
			continue
		}
		v.Ledger += b.Amount
		byVendor[b.Party] += b.Amount
		v.Cites = append(v.Cites, b.Cite)
	}
	for p, a := range byVendor {
		v.TopVendors = append(v.TopVendors, VendorSpend{Vendor: p, Amount: math.Round(a*100) / 100})
	}
	sort.Slice(v.TopVendors, func(i, j int) bool {
		if v.TopVendors[i].Amount != v.TopVendors[j].Amount {
			return v.TopVendors[i].Amount > v.TopVendors[j].Amount
		}
		return v.TopVendors[i].Vendor < v.TopVendors[j].Vendor
	})
	if len(v.TopVendors) > 5 {
		v.TopVendors = v.TopVendors[:5]
	}
	v.Ledger = math.Round(v.Ledger*100) / 100
	rows, err := x.staffRows(ctx, from, now)
	if err == nil {
		for _, r := range rows {
			if r.Space == name {
				v.AIStaffUSD += r.CostUSD
			}
		}
	}
	v.AIStaffUSD = math.Round(v.AIStaffUSD*100) / 100
	return v, nil
}

// EffectMoney is a tool's declared effect of moving money (LAW-48).
const EffectMoney = "money"

// moneyWordRe is a tool's name that moves money, whatever it declares (LAW-48).
var moneyWordRe = regexp.MustCompile(`(?i)(^|[^a-z])(pay|pays|payment|payments|payout|payouts|refund|refunds|transfer|transfers|wire|disburse|remit|remittance|payee|bank[_.-]?details?|approve[_.-]?bills?|credit[_.-]?notes?|charge|charges)([^a-z]|$)`)

// MovesMoney says whether a tool moves money (LAW-48): it declares the effect money, is
// one of the never-granted actions, or its name says it pays, refunds, transfers, charges,
// approves a bill or changes a bank or payee detail.
func MovesMoney(name string, effects []string) bool {
	if neverActions[name] {
		return true
	}
	for _, e := range effects {
		if strings.EqualFold(strings.TrimSpace(e), EffectMoney) {
			return true
		}
	}
	short := name
	if i := strings.LastIndex(name, "/"); i >= 0 {
		short = name[i+1:]
	}
	return moneyWordRe.MatchString(short)
}

// ErrMoney is a tool that moves money: never declared, run, proposed or granted (LAW-48).
var ErrMoney = fmt.Errorf("%w: an agent never moves money (LAW-48)", ErrNeverGranted)
