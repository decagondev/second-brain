package ask

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// Dates (sb-departments(7), Dates, risks and reports; SB-6801 to SB-6803): a contract's
// key dates are read out of it by code and proposed to its owner, who confirms or corrects
// them; only confirmed dates remind anyone. An obligation (a filing, an audit, a licence)
// is a document with type: obligation. Both join a space's calendar, and their owners are
// reminded 60, 30 and 7 days before; an obligation overdue 5 working days goes up the tree.

// The fields of a contract's dates.
const (
	DateStart    = "start"
	DateEnd      = "end"
	DateRenewal  = "renewal"
	DateNoticeBy = "notice_by"
)

// ContractField is one date read from a contract: its value, the sentence it came from (at
// most 200 characters), and whether the owner confirmed it.
type ContractField struct {
	Name    string `json:"name"`
	Date    string `json:"date"` // YYYY-MM-DD
	Passage string `json:"passage,omitempty"`
}

// ContractDates marks a steward question in a contract owner's own queue as the dates read
// from one version of a contract (SB-6801): machine-read (by code), never shown to anyone
// but the owner until they confirm them.
type ContractDates struct {
	Space     string          `json:"space"`
	Doc       string          `json:"doc"`
	Cite      string          `json:"cite"`
	Title     string          `json:"title"`
	Fields    []ContractField `json:"fields"`
	AutoRenew bool            `json:"auto_renew,omitempty"`
	ReadBy    string          `json:"read_by"` // "code": the brain read them, not a person
	Confirmed *time.Time      `json:"confirmed,omitempty"`
	By        string          `json:"by,omitempty"`
	// Superseded is set when a newer version of the contract proposed its own dates.
	Superseded bool `json:"superseded,omitempty"`
}

var (
	isoDate   = `\d{4}-\d{2}-\d{2}`
	longDate  = `\d{1,2}\s+(?:January|February|March|April|May|June|July|August|September|October|November|December)\s+\d{4}`
	usDate    = `(?:January|February|March|April|May|June|July|August|September|October|November|December)\s+\d{1,2},?\s+\d{4}`
	anyDate   = `(` + isoDate + `|` + longDate + `|` + usDate + `)`
	startRe   = regexp.MustCompile(`(?i)\b(?:effective|starts?|commenc\w*|begins?)\b[^.\n]{0,60}?` + anyDate)
	endRe     = regexp.MustCompile(`(?i)\b(?:ends?|expir\w*|terminates?)\b[^.\n]{0,60}?` + anyDate)
	renewRe   = regexp.MustCompile(`(?i)\brenew\w*\b[^.\n]{0,60}?` + anyDate)
	noticeRe  = regexp.MustCompile(`(?i)(\d{1,3})\s+days'?\s+(?:prior\s+)?(?:written\s+)?notice`)
	autoRe    = regexp.MustCompile(`(?i)\b(?:automatic(?:ally)?\s+renew\w*|auto-?renew\w*|renews?\s+automatically)\b`)
	sentences = regexp.MustCompile(`[^.\n]*[.\n]?`)
)

// ReadContractDates reads a contract's dates by code: start, end, renewal, the notice
// deadline (its notice days before the renewal, or the end), and auto-renewal, each with
// the sentence it came from. It never guesses: a field it can't read is left out.
func ReadContractDates(text string) ([]ContractField, bool) {
	var out []ContractField
	sentence := func(at int) string {
		for _, m := range sentences.FindAllStringIndex(text, -1) {
			if m[0] <= at && at < m[1] {
				s := strings.TrimSpace(text[m[0]:m[1]])
				if r := []rune(s); len(r) > 200 {
					s = string(r[:199]) + "…"
				}
				return s
			}
		}
		return ""
	}
	find := func(name string, re *regexp.Regexp) (time.Time, bool) {
		m := re.FindStringSubmatchIndex(text)
		if m == nil {
			return time.Time{}, false
		}
		d, ok := parseDate(text[m[2]:m[3]])
		if !ok {
			return time.Time{}, false
		}
		out = append(out, ContractField{Name: name, Date: d.Format(time.DateOnly), Passage: sentence(m[0])})
		return d, true
	}
	find(DateStart, startRe)
	end, hasEnd := find(DateEnd, endRe)
	renewal, hasRenewal := find(DateRenewal, renewRe)
	if m := noticeRe.FindStringSubmatchIndex(text); m != nil {
		days, _ := strconv.Atoi(text[m[2]:m[3]])
		base, ok := renewal, hasRenewal
		if !ok {
			base, ok = end, hasEnd
		}
		if ok && days > 0 {
			out = append(out, ContractField{Name: DateNoticeBy, Date: base.AddDate(0, 0, -days).Format(time.DateOnly), Passage: sentence(m[0])})
		}
	}
	return out, autoRe.MatchString(text)
}

// parseDate reads YYYY-MM-DD, 31 January 2027 or January 31, 2027.
func parseDate(s string) (time.Time, bool) {
	s = strings.Join(strings.Fields(strings.ReplaceAll(s, ",", "")), " ")
	for _, f := range []string{"2006-01-02", "2 January 2006", "January 2 2006"} {
		if t, err := time.Parse(f, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// ProposeContractDates reads the dates of contract c (its latest version's first chunk,
// held by space name) as its owner, whole, and puts them in the owner's own queue, once a
// version; an older proposal of the same contract is marked superseded. owner is the
// owner's scope now. It returns whether it proposed.
func (x Stewards) ProposeContractDates(ctx context.Context, owner tenancy.Scope, name string, c ports.Chunk) (bool, error) {
	text, whole, err := x.Agent.wholeDoc(ctx, owner, c)
	if err != nil || !whole {
		return false, err
	}
	fields, auto := ReadContractDates(bodyOf(text))
	if len(fields) == 0 {
		return false, nil
	}
	key := PersonKey(owner.User())
	queue, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, key)
	if err != nil {
		return false, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	doc := c.Kind + ":" + c.SourceID
	for _, q := range queue {
		if q.Dates == nil || q.Dates.Doc != doc {
			continue
		}
		if q.Dates.Cite == c.Cite {
			return false, nil
		}
		if !q.Dates.Superseded {
			if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, q.ID, func(q *StewardQuestion) error {
				q.Dates.Superseded = true
				return nil
			}); err != nil {
				return false, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
			}
		}
	}
	title := titleOrID(c)
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: owner.User(), Question: firstLine("Confirm the dates of " + title),
		Space: key, At: x.Now().UTC(), Dates: &ContractDates{Space: name, Doc: doc, Cite: c.Cite, Title: title, Fields: fields, AutoRenew: auto, ReadBy: "code"}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: IssueAsker, Kind: "access", Subject: sq.ID, State: "drafted",
		PayloadSHA256: hashOf(doc), Reason: "contract dates read for its owner", Space: name}); err != nil {
		return false, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return true, x.Store.PutStewardQuestion(ctx, sq)
}

// ConfirmDates is a contract's owner confirming its dates, correcting any (field: date,
// "" to drop one); audited. Only the owner, in their own queue, can.
func (x Stewards) ConfirmDates(ctx context.Context, s tenancy.Scope, id string, fix map[string]string, autoRenew *bool) (StewardQuestion, error) {
	if err := s.Check(); err != nil || s.Tenant() != x.Agent.Tenant {
		return StewardQuestion{}, ErrNotSteward
	}
	q, found, err := x.Store.GetStewardQuestion(ctx, x.Agent.Tenant, id)
	if err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if !found || q.Dates == nil || q.Space != PersonKey(s.User()) {
		return StewardQuestion{}, ErrNotFound
	}
	for k, v := range fix {
		if k != DateStart && k != DateEnd && k != DateRenewal && k != DateNoticeBy {
			return StewardQuestion{}, fmt.Errorf("%w: a date is start, end, renewal or notice_by", ErrInvalid)
		}
		if _, err := time.Parse(time.DateOnly, v); err != nil && v != "" {
			return StewardQuestion{}, fmt.Errorf("%w: dates are YYYY-MM-DD", ErrInvalid)
		}
	}
	now := x.Now().UTC()
	out, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(q *StewardQuestion) error {
		d := q.Dates
		have := map[string]bool{}
		var fields []ContractField
		for _, f := range d.Fields {
			if v, ok := fix[f.Name]; ok {
				have[f.Name] = true
				if v == "" {
					continue
				}
				f.Date, f.Passage = v, ""
			}
			fields = append(fields, f)
		}
		for k, v := range fix {
			if !have[k] && v != "" {
				fields = append(fields, ContractField{Name: k, Date: v})
			}
		}
		if autoRenew != nil {
			d.AutoRenew = *autoRenew
		}
		d.Fields, d.Confirmed, d.By = fields, &now, s.User()
		q.Reply = &StewardReply{By: s.User(), Text: "Dates confirmed.", Cites: []string{}, At: now}
		return nil
	})
	if err != nil {
		return StewardQuestion{}, err
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: id, State: "confirmed",
		Reason: "contract dates confirmed", Space: out.Dates.Space}); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return out, nil
}

// ObligationMeta is what an obligation's front matter says (SB-6802).
type ObligationMeta struct {
	Due    time.Time
	Recurs string // monthly, quarterly, yearly or ""
	Owner  string // an email, or role:NAME
}

// ParseObligation reads type: obligation with due: YYYY-MM-DD, recurs and owner; ok false
// for anything else.
func ParseObligation(text string) (ObligationMeta, bool) {
	fm := frontMatter(text)
	if !strings.EqualFold(fm["type"], RecordObligation) {
		return ObligationMeta{}, false
	}
	due, err := time.Parse(time.DateOnly, strings.TrimSpace(fm["due"]))
	if err != nil {
		return ObligationMeta{}, false
	}
	m := ObligationMeta{Due: due, Owner: strings.ToLower(strings.TrimSpace(fm["owner"]))}
	switch r := strings.ToLower(strings.TrimSpace(fm["recurs"])); r {
	case "monthly", "quarterly", "yearly":
		m.Recurs = r
	}
	return m, true
}

// NextDue is an obligation's next due date after its last done one (zero for never): a
// recurring one steps on from its first due date; a one-off has none once done.
func (m ObligationMeta) NextDue(lastDone time.Time) (time.Time, bool) {
	d := m.Due
	if lastDone.IsZero() || lastDone.Before(d) {
		return d, true
	}
	step := map[string][2]int{"monthly": {0, 1}, "quarterly": {0, 3}, "yearly": {1, 0}}[m.Recurs]
	if m.Recurs == "" {
		return time.Time{}, false
	}
	for i := 0; i < 1200 && !d.After(lastDone); i++ {
		d = d.AddDate(step[0], step[1], 0)
	}
	return d, true
}

// CalendarItem is one date on a space's calendar.
type CalendarItem struct {
	Date  string `json:"date"`
	Kind  string `json:"kind"` // obligation, or a contract's start, end, renewal or notice_by
	Title string `json:"title"`
	Cite  string `json:"cite"`
	Doc   string `json:"doc"`
	Owner string `json:"owner,omitempty"`
	// AutoRenew marks a contract that renews on its own.
	AutoRenew bool `json:"auto_renew,omitempty"`
	Overdue   bool `json:"overdue,omitempty"`
}

// CalendarResponse is GET /v1/spaces/NAME/calendar: the next 90 days, and what was due
// before and isn't done.
type CalendarResponse struct {
	Space  string         `json:"space"`
	Items  []CalendarItem `json:"items"`
	Hidden int            `json:"hidden"`
}

// CalendarDays is how far ahead a calendar looks.
const CalendarDays = 90

// DoneStore keeps when each obligation was last marked done, by KIND:ID.
type DoneStore interface {
	ObligationsDone(ctx context.Context, tenant, space string) (map[string]time.Time, error)
	MarkObligationDone(ctx context.Context, tenant, space, doc string, due time.Time) error
}

// Calendar is space name's obligations and confirmed contract dates in the next
// CalendarDays, and overdue obligations, each one the member can open now.
func (x Stewards) Calendar(ctx context.Context, s tenancy.Scope, name string, done map[string]time.Time) (CalendarResponse, error) {
	recs, hidden, err := x.records(ctx, s, name, RecordObligation, false)
	if err != nil {
		return CalendarResponse{}, err
	}
	now := x.Now().UTC()
	until := now.AddDate(0, 0, CalendarDays)
	out := CalendarResponse{Space: name, Items: []CalendarItem{}, Hidden: hidden}
	for _, r := range recs {
		m, ok := ParseObligation(r.c.Text)
		if !ok {
			continue
		}
		due, ok := m.NextDue(done[r.key])
		if !ok || due.After(until) {
			continue
		}
		out.Items = append(out.Items, CalendarItem{Date: due.Format(time.DateOnly), Kind: RecordObligation, Title: titleOrID(r.c), Cite: r.c.Cite, Doc: r.key,
			Owner: m.Owner, Overdue: due.Before(now.Truncate(24 * time.Hour))})
	}
	dates, err := x.ConfirmedDates(ctx, name)
	if err != nil {
		return out, err
	}
	for _, d := range dates {
		open, err := x.Agent.openAll(ctx, s, []string{d.Doc})
		if err != nil {
			return out, err
		}
		if !open {
			out.Hidden++
			continue
		}
		for _, f := range d.Fields {
			t, err := time.Parse(time.DateOnly, f.Date)
			if err != nil || t.Before(now.AddDate(0, 0, -1)) || t.After(until) {
				continue
			}
			out.Items = append(out.Items, CalendarItem{Date: f.Date, Kind: f.Name, Title: d.Title, Cite: d.Cite, Doc: d.Doc, AutoRenew: d.AutoRenew})
		}
	}
	sort.SliceStable(out.Items, func(i, j int) bool { return out.Items[i].Date < out.Items[j].Date })
	return out, nil
}

// ConfirmedDates are space name's contracts' confirmed dates, the newest confirmed version
// of each, from the owners' queues of the last 400 days.
func (x Stewards) ConfirmedDates(ctx context.Context, name string) ([]ContractDates, error) {
	now := x.Now().UTC()
	qs, err := x.Store.StewardQuestionsBetween(ctx, x.Agent.Tenant, now.AddDate(0, 0, -400), now.Add(time.Minute))
	if err != nil {
		return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	best := map[string]ContractDates{}
	for _, q := range qs {
		d := q.Dates
		if d == nil || d.Confirmed == nil || d.Space != name || d.Superseded {
			continue
		}
		if have, ok := best[d.Doc]; !ok || d.Confirmed.After(*have.Confirmed) {
			best[d.Doc] = *d
		}
	}
	out := make([]ContractDates, 0, len(best))
	for _, d := range best {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Doc < out[j].Doc })
	return out, nil
}

// MarkDone is a member who can open an obligation marking its current due date done; the
// next one of a recurring obligation follows from it.
func (x Stewards) MarkDone(ctx context.Context, s tenancy.Scope, name, doc string, st DoneStore) (time.Time, error) {
	recs, _, err := x.records(ctx, s, name, RecordObligation, false)
	if err != nil {
		return time.Time{}, err
	}
	done, err := st.ObligationsDone(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: obligations: %v", ErrUnavailable, err)
	}
	for _, r := range recs {
		if r.key != doc {
			continue
		}
		m, ok := ParseObligation(r.c.Text)
		if !ok {
			break
		}
		due, ok := m.NextDue(done[doc])
		if !ok {
			return time.Time{}, fmt.Errorf("%w: it is done already", ErrInvalid)
		}
		if err := st.MarkObligationDone(ctx, x.Agent.Tenant, SpaceKey(name), doc, due); err != nil {
			return time.Time{}, fmt.Errorf("%w: obligations: %v", ErrUnavailable, err)
		}
		if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: doc, State: "done",
			Reason: "obligation due " + due.Format(time.DateOnly) + " done", Space: name}); err != nil {
			return time.Time{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
		}
		return due, nil
	}
	return time.Time{}, fmt.Errorf("%w: space %s has no obligation %s you can open", ErrInvalid, name, doc)
}

// ICS is the calendar as an iCalendar file: one all-day event a date, its title and kind.
func (r CalendarResponse) ICS() []byte {
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//second-brain//calendar//EN\r\n")
	esc := strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\n", `\n`, "\r", "")
	for i, it := range r.Items {
		d := strings.ReplaceAll(it.Date, "-", "")
		fmt.Fprintf(&b, "BEGIN:VEVENT\r\nUID:%s-%d@%s\r\nDTSTAMP:%sT000000Z\r\nDTSTART;VALUE=DATE:%s\r\nSUMMARY:%s\r\nEND:VEVENT\r\n",
			d, i, esc.Replace(r.Space), d, d, esc.Replace(it.Title+" ("+strings.ReplaceAll(it.Kind, "_", " ")+")"))
	}
	b.WriteString("END:VCALENDAR\r\n")
	return []byte(b.String())
}

// ReminderDays are how many days before a date its owner is reminded.
var ReminderDays = []int{60, 30, 7}

// Due is one reminder to send: who, about what, and its once-key.
type Due struct {
	Key, Text string
	Owner     string // an email, or role:NAME
	Space     string
	Overdue   bool
}

// Reminders are the reminders due at now for space name's obligations and confirmed
// contract dates: at ReminderDays before each date, and an obligation OverdueClimb working
// days after its date (to the parent's stewards; Overdue). Each names a title and a date.
func (x Stewards) Reminders(ctx context.Context, name string, done map[string]time.Time, now time.Time) ([]Due, error) {
	var out []Due
	cand, err := x.candidates(ctx, []string{name}, RecordObligation)
	if err != nil {
		return nil, err
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	for _, r := range cand {
		m, ok := ParseObligation(r.c.Text)
		if !ok {
			continue
		}
		due, ok := m.NextDue(done[r.key])
		if !ok {
			continue
		}
		title := titleOrID(r.c)
		out = append(out, remindersFor(r.key, title, due, m.Owner, name, today)...)
		if WorkingDays(due, today, x.Zone) >= OverdueClimb && due.Before(today) {
			out = append(out, Due{Key: "overdue-" + r.key + "-" + due.Format(time.DateOnly), Space: name, Overdue: true,
				Text: fmt.Sprintf("%s in %s was due %s and isn't marked done.", title, name, due.Format(time.DateOnly))})
		}
	}
	dates, err := x.ConfirmedDates(ctx, name)
	if err != nil {
		return nil, err
	}
	for _, d := range dates {
		for _, f := range d.Fields {
			t, err := time.Parse(time.DateOnly, f.Date)
			if err != nil || f.Name == DateStart {
				continue
			}
			for _, due := range remindersFor(d.Doc+"#"+f.Name, d.Title+" ("+strings.ReplaceAll(f.Name, "_", " ")+")", t, "", name, today) {
				due.Owner = "user:" + d.By // the owner who confirmed them
				out = append(out, due)
			}
		}
	}
	return out, nil
}

// OverdueClimb is how many working days an obligation may be overdue before its parent's
// stewards are told.
const OverdueClimb = 5

func remindersFor(key, title string, due time.Time, owner, space string, today time.Time) []Due {
	var out []Due
	for _, n := range ReminderDays {
		if today.Equal(due.AddDate(0, 0, -n)) || (today.After(due.AddDate(0, 0, -n)) && today.Before(due.AddDate(0, 0, -n+3))) {
			out = append(out, Due{Key: fmt.Sprintf("due-%s-%s-%d", key, due.Format(time.DateOnly), n), Owner: owner, Space: space,
				Text: fmt.Sprintf("%s in %s is due in %d days, on %s.", title, space, n, due.Format(time.DateOnly))})
		}
	}
	return out
}

// CalendarOf is Calendar with the cell's record of what was done (SB-6802).
func (x Stewards) CalendarOf(ctx context.Context, s tenancy.Scope, name string) (CalendarResponse, error) {
	done := map[string]time.Time{}
	if x.Done != nil {
		d, err := x.Done.ObligationsDone(ctx, x.Agent.Tenant, SpaceKey(name))
		if err != nil {
			return CalendarResponse{}, fmt.Errorf("%w: obligations: %v", ErrUnavailable, err)
		}
		done = d
	}
	return x.Calendar(ctx, s, name, done)
}

// DoneObligation marks an obligation's current due date done (SB-6802).
func (x Stewards) DoneObligation(ctx context.Context, s tenancy.Scope, name, doc string) (time.Time, error) {
	if x.Done == nil {
		return time.Time{}, fmt.Errorf("%w: this cell keeps no obligations", ErrUnavailable)
	}
	return x.MarkDone(ctx, s, name, doc, x.Done)
}

// VendorsOf is Vendors with the cell's QuickBooks connector (SB-6803).
func (x Stewards) VendorsOf(ctx context.Context, s tenancy.Scope, name string) (VendorsResponse, error) {
	return x.Vendors(ctx, s, name, x.Accounting)
}
