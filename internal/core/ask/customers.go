package ask

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"example.com/second-brain/internal/core/answer"
	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/prompts"
	"example.com/second-brain/internal/core/tenancy"
)

// Keep promises to customers (sb-agents(7), Keep promises to customers; SB-8501 to SB-8507).
//
// Commitments found (SB-8501): each day code reads a space's tickets, CRM records, mail and
// contracts first seen in the last CommitmentLookback for sentences where someone at the
// company promised a customer something by a date ("we'll send the fix by Friday"). The
// small tier, when the cell has one, confirms each is a commitment; the account is the CRM
// account the document names, and the owning role the space's role whose duties share the
// most words with it. Each is proposed to that role's holders; only the ones a holder
// confirms are tracked, and a declined one is never proposed again. A commitment is kept in
// the space's queue with its role, on the same clock as a promised request (SB-8404):
// nudged at three quarters of its time, told to the role above once missed, never moved
// (SB-8502). It is kept with evidence (its ticket closed, or a holder marking it kept) or
// missed, by code.
//
// The account at a glance (SB-8503) and the renewal brief (SB-8504) are put together by
// code from the documents naming the account that the reader can open; there is no score.
//
// Cleared for customers (SB-8505, LAW-45): a document is cleared when it is a published
// note whose front matter says audience: customers with a public label, or a Help Center
// article with no user segment. A draft meant for a customer cites only cleared documents
// and the customer's own threads; a claim with any other cite goes under "Internal: don't
// send", shown to the person, never in the text they send (SB-8506). Questions nothing
// cleared answered come back each month as a cleared-note draft, and a rising theme as an
// issue (SB-8507).

// AudienceCustomers is the front matter audience of a note cleared for customers.
const AudienceCustomers = "customers"

// The customer limits.
const (
	CommitmentLookback = 14 * 24 * time.Hour
	MaxCommitments     = 20 // a space's proposals a day
	CommitmentPrompt   = "commitment"
	QuietDays          = 45
	GapsToDraft        = 3
)

// The states of a commitment.
const (
	CommitProposed  = "proposed"
	CommitConfirmed = "confirmed"
	CommitDeclined  = "declined"
	CommitKept      = "kept"
	CommitMissed    = "missed"
)

// The customer draft kinds.
const (
	DraftRenewal  = "renewal"
	DraftCustomer = "customer-answer"
)

// InternalHeading starts the part of a customer draft that is never sent.
const InternalHeading = "## Internal: don't send"

// NothingCleared is a customer draft's text when nothing cleared for customers covers it.
const NothingCleared = "Nothing cleared for customers covers this. Write the answer customers may be given as a note with audience: customers, and a steward publishes it."

// Commitment is a promise to a customer found in a document (SB-8501).
type Commitment struct {
	Account     string     `json:"account"` // crm:ID
	AccountName string     `json:"account_name"`
	Doc         string     `json:"doc"` // KIND:ID it was said in
	Sentence    string     `json:"sentence"`
	Due         time.Time  `json:"due"`
	Role        string     `json:"role"`
	State       string     `json:"state"`
	By          string     `json:"by,omitempty"` // who confirmed, declined or marked it kept
	Decided     *time.Time `json:"decided,omitempty"`
	Evidence    string     `json:"evidence,omitempty"`
	Nudged      bool       `json:"nudged,omitempty"`
	Climbed     bool       `json:"climbed,omitempty"`
	// Tell is a holder saying the customer may see it behind their link (SB-8702).
	Tell bool `json:"tell,omitempty"`
}

// ClearedForCustomers says whether a document may be cited to a customer: a published note
// (under /notes/) with a public label whose front matter says audience: customers, or a
// Help Center article with no user segment. c is its first chunk and text its text.
func ClearedForCustomers(c ports.Chunk, text string) bool {
	if c.Kind == "tickets" && strings.HasPrefix(c.SourceID, "articles/") {
		return contains(c.ACLPrefilter, "anyone")
	}
	return c.Kind == noteKind && strings.HasPrefix(strings.TrimPrefix(c.SourceID, "/"), "notes/") && c.Label == "public" &&
		strings.EqualFold(strings.TrimSpace(frontMatter(text)["audience"]), AudienceCustomers)
}

// CustomerClaims splits a draft's claims for a customer (LAW-45): send are those whose every
// cite is cleared (or the customer's own), internal every other claim, uncited ones too.
func CustomerClaims(claims []answer.Claim, cleared func(cite string) bool) (send, internal []answer.Claim) {
	for _, c := range claims {
		ok := !c.Uncited && len(c.Cites) > 0
		for _, ct := range c.Cites {
			ok = ok && cleared(ct.Cite)
		}
		if ok {
			send = append(send, c)
		} else {
			internal = append(internal, c)
		}
	}
	return send, internal
}

type customerKey struct{}

// WithCustomer marks a draft as meant for a customer, whose own threads are own (KIND:ID).
func WithCustomer(ctx context.Context, own ...string) context.Context {
	return context.WithValue(ctx, customerKey{}, append([]string{}, own...))
}

// customerOf is a customer draft's own threads, and whether it is one.
func customerOf(ctx context.Context) ([]string, bool) {
	own, ok := ctx.Value(customerKey{}).([]string)
	return own, ok
}

// clearedFor is the cite check for a customer draft: a file the draft was given (the
// customer's own ticket or mail), one of own, or a cleared document.
func (a Agent) clearedFor(ctx context.Context, claims []answer.Claim, own []string) (func(string) bool, error) {
	var keys []string
	for _, c := range claims {
		for _, ct := range c.Cites {
			keys = append(keys, docKey(ct.Cite))
		}
	}
	return a.clearedForKeys(ctx, keys, own)
}

// clearedForKeys is clearedFor over documents by key (KIND:ID).
func (a Agent) clearedForKeys(ctx context.Context, keys, own []string) (func(string) bool, error) {
	cleared := map[string]bool{}
	for _, k := range own {
		cleared[k] = true
	}
	lk, ok := a.Index.(ports.DocLookup)
	if ok && len(keys) > 0 {
		var refs []ports.SourceRef
		for _, k := range uniq(keys) {
			kind, id, _ := strings.Cut(k, ":")
			refs = append(refs, ports.SourceRef{Kind: kind, ID: id})
		}
		chunks, err := lk.Docs(ctx, a.Tenant, ports.DocQuery{Refs: refs})
		if err != nil {
			return nil, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
		}
		chunks = latest(chunks)
		texts := docTexts(chunks)
		for k, c := range firsts(chunks) {
			cleared[k] = cleared[k] || ClearedForCustomers(c, texts[k])
		}
	}
	return func(cite string) bool {
		return strings.HasPrefix(cite, FileKind+":") || cleared[docKey(cite)]
	}, nil
}

// customerText is a customer draft's text (SB-8506): what may be sent, then what may not,
// under InternalHeading; nothing is the draft had nothing it may send.
func (a Agent) customerText(ctx context.Context, claims []answer.Claim, own []string) (text string, nothing bool, err error) {
	ok, err := a.clearedFor(ctx, claims, own)
	if err != nil {
		return "", false, err
	}
	send, internal := CustomerClaims(claims, ok)
	text = DraftText(Answer{Claims: send})
	if text == "" {
		text, nothing = NothingCleared+"\n", true
	}
	if in := DraftText(Answer{Claims: internal}); in != "" {
		text += "\n" + InternalHeading + "\n\n" + in
	}
	return text, nothing, nil
}

// commitRe finds a promise with a date: we or I, will, then "by" and the date words.
var commitRe = regexp.MustCompile(`(?i)\b(?:we|i)(?:'ll|’ll| will| shall| are going to| am going to)\s+([^.!?\n]{3,160}?)\s+by\s+([^.!?\n,;]{3,40})`)

var monthNames = map[string]time.Month{"january": 1, "february": 2, "march": 3, "april": 4, "may": 5, "june": 6, "july": 7, "august": 8,
	"september": 9, "october": 10, "november": 11, "december": 12, "jan": 1, "feb": 2, "mar": 3, "apr": 4, "jun": 6, "jul": 7, "aug": 8,
	"sep": 9, "sept": 9, "oct": 10, "nov": 11, "dec": 12}

var weekdays = map[string]time.Weekday{"monday": time.Monday, "tuesday": time.Tuesday, "wednesday": time.Wednesday, "thursday": time.Thursday,
	"friday": time.Friday, "saturday": time.Saturday, "sunday": time.Sunday}

var (
	isoDateRe   = regexp.MustCompile(`\b(\d{4})-(\d{2})-(\d{2})\b`)
	dayMonthRe  = regexp.MustCompile(`(?i)\b(\d{1,2})(?:st|nd|rd|th)?\s+([a-z]{3,9})\b`)
	monthDayRe  = regexp.MustCompile(`(?i)\b([a-z]{3,9})\s+(\d{1,2})(?:st|nd|rd|th)?\b`)
	endOfWeekRe = regexp.MustCompile(`(?i)\bend of (?:the |this )?week\b`)
	endOfMonRe  = regexp.MustCompile(`(?i)\bend of (?:the |this )?month\b`)
)

// CommitmentDate is the day words name, from the day said (when the document was seen):
// an ISO date, "4 December", "December 4", a weekday (the next one), tomorrow, the end of
// the week (Friday) or of the month. ok false when it names none or one before said.
func CommitmentDate(words string, said time.Time) (time.Time, bool) {
	day := time.Date(said.Year(), said.Month(), said.Day(), 0, 0, 0, 0, time.UTC)
	w := strings.ToLower(strings.TrimSpace(words))
	end := func(d time.Time) (time.Time, bool) {
		if d.Before(day) {
			return time.Time{}, false
		}
		return d.Add(17 * time.Hour), true // the end of the working day
	}
	inYear := func(m time.Month, d int) (time.Time, bool) {
		if d < 1 || d > 31 {
			return time.Time{}, false
		}
		t := time.Date(day.Year(), m, d, 0, 0, 0, 0, time.UTC)
		if t.Before(day) {
			t = t.AddDate(1, 0, 0)
		}
		return end(t)
	}
	switch {
	case isoDateRe.MatchString(w):
		t, err := time.Parse(time.DateOnly, isoDateRe.FindString(w))
		if err != nil {
			return time.Time{}, false
		}
		return end(t)
	case strings.HasPrefix(w, "tomorrow"):
		return end(day.AddDate(0, 0, 1))
	case endOfWeekRe.MatchString(w):
		d := day
		for d.Weekday() != time.Friday {
			d = d.AddDate(0, 0, 1)
		}
		return end(d)
	case endOfMonRe.MatchString(w):
		return end(time.Date(day.Year(), day.Month()+1, 0, 0, 0, 0, 0, time.UTC))
	}
	if m := dayMonthRe.FindStringSubmatch(w); m != nil {
		if mon, ok := monthNames[m[2]]; ok {
			d, _ := strconv.Atoi(m[1])
			return inYear(mon, d)
		}
	}
	if m := monthDayRe.FindStringSubmatch(w); m != nil {
		if mon, ok := monthNames[m[1]]; ok {
			d, _ := strconv.Atoi(m[2])
			return inYear(mon, d)
		}
	}
	for name, wd := range weekdays {
		if strings.HasPrefix(strings.TrimPrefix(w, "next "), name) {
			d := day.AddDate(0, 0, 1)
			for d.Weekday() != wd {
				d = d.AddDate(0, 0, 1)
			}
			return end(d)
		}
	}
	return time.Time{}, false
}

// FoundCommitment is one sentence code found and the day it names.
type FoundCommitment struct {
	Sentence string
	Due      time.Time
}

// FindCommitmentSentences are the promises with a date in text, said on said. Pure.
func FindCommitmentSentences(text string, said time.Time) []FoundCommitment {
	var out []FoundCommitment
	seen := map[string]bool{}
	for _, m := range commitRe.FindAllStringSubmatchIndex(text, -1) {
		due, ok := CommitmentDate(text[m[4]:m[5]], said)
		if !ok {
			continue
		}
		s := strings.Join(strings.Fields(text[m[0]:m[1]]), " ")
		if !seen[s] {
			seen[s] = true
			out = append(out, FoundCommitment{Sentence: cut(s, 300), Due: due})
		}
	}
	return out
}

// commitmentByModel is the small tier's word on whether sentence is a commitment to a
// customer: yes, and whether it gave one; with no model, code's finding stands.
func (x Stewards) commitmentByModel(ctx context.Context, sentence string) (bool, bool) {
	m := x.smallOrMain()
	if m == nil {
		return false, false
	}
	pr, err := prompts.Get(CommitmentPrompt)
	if err != nil {
		return false, false
	}
	clean := strings.NewReplacer("<", " ", ">", " ", "\n", " ")
	resp, err := m.Complete(WithTier(ctx, TierSmall), ports.ModelRequest{System: pr.Text, JSON: true, MaxTokens: 60,
		Messages: []ports.Message{{Role: "user", Content: "<<sentence>>\n" + clean.Replace(sentence) + "\n<</sentence>>"}}})
	if err != nil {
		return false, false
	}
	var out struct {
		Commitment *bool `json:"commitment"`
	}
	if json.Unmarshal([]byte(strings.TrimSpace(resp.Text)), &out) != nil || out.Commitment == nil {
		return false, false
	}
	return *out.Commitment, true
}

// spaceDocs are space name's latest documents' first chunks and texts.
func (x Stewards) spaceDocs(ctx context.Context, name string, since time.Time) (map[string]ports.Chunk, map[string]string, error) {
	lk, ok := x.Agent.Index.(ports.DocLookup)
	if !ok {
		return map[string]ports.Chunk{}, map[string]string{}, nil
	}
	chunks, err := lk.Docs(ctx, x.Agent.Tenant, ports.DocQuery{Space: SpaceKey(name), SeenSince: since})
	if err != nil {
		return nil, nil, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	chunks = latest(chunks)
	var own []ports.Chunk
	for _, c := range chunks {
		if contains(c.Spaces, SpaceKey(name)) {
			own = append(own, c)
		}
	}
	return firsts(own), docTexts(own), nil
}

// accountsIn are the CRM accounts of space name's documents, by key, with their facts.
func accountsIn(first map[string]ports.Chunk, texts map[string]string) map[string]AccountFacts {
	out := map[string]AccountFacts{}
	for k, c := range first {
		if c.Kind == "crm" {
			out[k] = accountFacts(c, texts[k])
		}
	}
	return out
}

// customerDoc says whether a document may hold a promise to a customer: a ticket (not a
// Help Center article), a CRM record, mail, or a contract.
func customerDoc(c ports.Chunk) bool {
	switch c.Kind {
	case "tickets":
		return !strings.HasPrefix(c.SourceID, "articles/")
	case "crm", "mail":
		return true
	}
	return contractTitleRe.MatchString(c.Title)
}

// owningRole is the space's role whose duties share the most words with text; "" for none.
func (x Stewards) owningRole(ctx context.Context, name, text string) (RoleMeta, bool, error) {
	cand, err := x.candidates(ctx, []string{name}, RecordRole)
	if err != nil {
		return RoleMeta{}, false, err
	}
	var best RoleMeta
	score, found := 0.0, false
	for _, r := range cand {
		m, ok := ParseRole(r.c.Text, r.c.SourceID)
		if !ok || len(m.Holders) == 0 {
			continue
		}
		sc := wordShare(r.c.Text, text)
		if !found || sc > score || (sc == score && m.Name < best.Name) {
			best, score, found = m, sc, true
		}
	}
	return best, found, nil
}

// FindCommitments is the business tick's part for SB-8501: new promises to customers are
// proposed to their owning role's holders, once each.
func (x Stewards) FindCommitments(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	spaces, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	var out []WorkNotice
	for _, name := range spaces {
		if _, _, ok := x.Facts(SpaceKey(name)); !ok {
			continue
		}
		first, texts, err := x.spaceDocs(ctx, name, now.Add(-CommitmentLookback))
		if err != nil {
			return nil, err
		}
		all, allTexts, err := x.spaceDocs(ctx, name, time.Time{})
		if err != nil {
			return nil, err
		}
		accounts := accountsIn(all, allTexts)
		if len(accounts) == 0 {
			continue
		}
		queue, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
		if err != nil {
			return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		known := map[string]bool{}
		for _, q := range queue {
			if q.Commitment != nil {
				known[q.Commitment.Doc+"|"+q.Commitment.Sentence] = true
			}
		}
		keys := make([]string, 0, len(first))
		for k := range first {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		n := 0
		for _, k := range keys {
			c := first[k]
			if !customerDoc(c) {
				continue
			}
			acct := ""
			if c.Kind == "crm" {
				acct = k
			} else {
				var aks []string
				for ak := range accounts {
					aks = append(aks, ak)
				}
				sort.Strings(aks)
				for _, ak := range aks {
					if names(accounts[ak], c.Title, texts[k]) {
						acct = ak
						break
					}
				}
			}
			if acct == "" {
				continue
			}
			said := c.Seen
			if said.IsZero() {
				said = now
			}
			for _, f := range FindCommitmentSentences(texts[k], said) {
				if known[k+"|"+f.Sentence] || n == MaxCommitments {
					continue
				}
				known[k+"|"+f.Sentence] = true
				if yes, asked := x.commitmentByModel(ctx, f.Sentence); asked && !yes {
					continue
				}
				m, ok, err := x.owningRole(ctx, name, f.Sentence)
				if err != nil {
					return nil, err
				}
				if !ok {
					continue
				}
				af := accounts[acct]
				sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: SpaceKey(name), At: now.UTC(), Role: &RoleRef{Name: m.Name},
					Question:   firstLine(fmt.Sprintf("A commitment to %s, due %s: confirm or decline it", af.Name, f.Due.Format(time.DateOnly))),
					Commitment: &Commitment{Account: acct, AccountName: af.Name, Doc: k, Sentence: f.Sentence, Due: f.Due, Role: m.Name, State: CommitProposed}}
				if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
					return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
				}
				n++
				active, _, _ := x.activeHolders(ctx, m.Holders)
				if to := x.usersOf(ctx, active); len(to) > 0 {
					out = append(out, WorkNotice{To: to, Key: "commitment/" + sq.ID,
						Text: fmt.Sprintf("A commitment to %s was found in %s, due %s. Confirm or decline it in %s.", af.Name, k, f.Due.Format(time.DateOnly), name)})
				}
			}
		}
	}
	return out, nil
}

// CommitmentDecision is POST /v1/spaces/NAME/commitments/ID.
type CommitmentDecision struct {
	Confirm  *bool  `json:"confirm,omitempty"`
	Due      string `json:"due,omitempty"` // YYYY-MM-DD, to correct the date when confirming
	Kept     bool   `json:"kept,omitempty"`
	Evidence string `json:"evidence,omitempty"`
	// Tell shows a confirmed commitment to the customer behind their link (SB-8702).
	Tell bool `json:"tell,omitempty"`
}

// DecideCommitment is a holder of the commitment's role (or a steward) confirming,
// declining or marking it kept.
func (x Stewards) DecideCommitment(ctx context.Context, s tenancy.Scope, name, id string, d CommitmentDecision) (CommitmentView, error) {
	q, ok, err := x.Store.GetStewardQuestion(ctx, x.Agent.Tenant, id)
	if err != nil {
		return CommitmentView{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if !ok || q.Commitment == nil || q.Space != SpaceKey(name) {
		return CommitmentView{}, ErrNotFound
	}
	if !x.mayDecideCommitment(ctx, s, name, q.Commitment.Role) {
		return CommitmentView{}, fmt.Errorf("%w: only a holder of %s or a steward decides it", ErrNotSteward, q.Commitment.Role)
	}
	now := x.Now().UTC()
	var due time.Time
	if d.Due != "" {
		if due, err = time.Parse(time.DateOnly, d.Due); err != nil {
			return CommitmentView{}, fmt.Errorf("%w: due is YYYY-MM-DD", ErrInvalid)
		}
		due = due.Add(17 * time.Hour)
	}
	state := ""
	switch {
	case d.Kept:
		state = CommitKept
	case d.Confirm != nil && *d.Confirm:
		state = CommitConfirmed
	case d.Confirm != nil:
		state = CommitDeclined
	default:
		return CommitmentView{}, fmt.Errorf("%w: confirm, or kept", ErrInvalid)
	}
	u, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(u *StewardQuestion) error {
		c := u.Commitment
		switch {
		case state == CommitKept && c.State != CommitConfirmed && c.State != CommitMissed:
			return fmt.Errorf("%w: only a confirmed commitment is kept", ErrInvalid)
		case state != CommitKept && c.State != CommitProposed:
			return fmt.Errorf("%w: it was %s already", ErrInvalid, c.State)
		}
		c.State, c.By, c.Decided = state, s.User(), &now
		if !due.IsZero() && state == CommitConfirmed {
			c.Due = due
		}
		if state == CommitConfirmed {
			c.Tell = d.Tell
		}
		if state == CommitKept {
			c.Evidence = firstLine("marked kept: " + d.Evidence)
		}
		if state != CommitConfirmed {
			u.Reply = &StewardReply{By: s.User(), Text: state, Cites: []string{}, At: now}
		}
		return nil
	})
	if err != nil {
		return CommitmentView{}, err
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: id, State: "commitment_" + state,
		Reason: "commitment to " + u.Commitment.Account, Space: auditSpace(SpaceKey(name))}); err != nil {
		return CommitmentView{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if err := x.commitmentWork(ctx, name, u, state); err != nil {
		return CommitmentView{}, err
	}
	return x.commitmentView(ctx, s, u)
}

// commitmentWork gives a confirmed commitment to its role's agent as a work item when the
// role has one working (SB-9004), on the commitment's own clock; the item is done when the
// commitment is kept. A role with no agent keeps it in the queue as before.
func (x Stewards) commitmentWork(ctx context.Context, name string, q StewardQuestion, state string) error {
	if x.Work == nil {
		return nil
	}
	if state == CommitKept {
		return x.closeCommitmentWork(ctx, name, q.ID)
	}
	if state != CommitConfirmed {
		return nil
	}
	h, why, err := x.HeadOf(ctx, name, q.Commitment.Role)
	if err != nil || why != "" {
		return nil //nolint:nilerr // no working agent: it stays with the role's holders
	}
	w := x.newWork(h, FromCommitment, q.ID, "Keep the promise to "+q.Commitment.AccountName+" by "+q.Commitment.Due.Format(time.DateOnly))
	due := q.Commitment.Due
	w.Due, w.PromisedBy = due.Format(time.DateOnly), &due
	return x.putWork(ctx, &w)
}

// closeCommitmentWork marks the work items of commitment id done.
func (x Stewards) closeCommitmentWork(ctx context.Context, name, id string) error {
	items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, name)
	if err != nil {
		return fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	for _, w := range items {
		if w.From == FromCommitment && w.Source == id && w.Open() {
			w := w
			w.State, w.Outcome = WorkDone, OutcomeAccepted
			if err := x.putWork(ctx, &w); err != nil {
				return err
			}
		}
	}
	return nil
}

func (x Stewards) mayDecideCommitment(ctx context.Context, s tenancy.Scope, name, role string) bool {
	if m, _, found, err := x.roleMeta(ctx, name, role); err == nil && found && x.isHolder(ctx, s, m) {
		return true
	}
	_, _, err := x.steward(ctx, s, name)
	return err == nil
}

// CommitmentView is a commitment as its reader may see it: the sentence only when they can
// open the document it was said in.
type CommitmentView struct {
	ID string `json:"id"`
	Commitment
	Hidden bool `json:"hidden,omitempty"`
}

func (x Stewards) commitmentView(ctx context.Context, s tenancy.Scope, q StewardQuestion) (CommitmentView, error) {
	v := CommitmentView{ID: q.ID, Commitment: *q.Commitment}
	ok, err := x.Agent.openAll(ctx, s, []string{q.Commitment.Doc})
	if err != nil {
		return CommitmentView{}, err
	}
	if !ok {
		v.Sentence, v.Evidence, v.Hidden = "", "", true
	}
	return v, nil
}

// CommitmentList is GET /v1/spaces/NAME/commitments.
type CommitmentList struct {
	Space string           `json:"space"`
	Items []CommitmentView `json:"items"`
}

// CommitmentsOf are space name's commitments, newest first, for a member.
func (x Stewards) CommitmentsOf(ctx context.Context, s tenancy.Scope, name string) (CommitmentList, error) {
	if err := x.member(ctx, s, name); err != nil {
		return CommitmentList{}, err
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return CommitmentList{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	out := CommitmentList{Space: name, Items: []CommitmentView{}}
	for _, q := range qs {
		if q.Commitment == nil || q.Commitment.State == CommitDeclined {
			continue
		}
		v, err := x.commitmentView(ctx, s, q)
		if err != nil {
			return CommitmentList{}, err
		}
		out.Items = append(out.Items, v)
	}
	return out, nil
}

// Commitments is the business tick's part for SB-8502: a confirmed commitment whose ticket
// is closed is kept; one past its time is missed and told to the role above, once; at three
// quarters of its time its holders (or a delegate) are told, once. Nothing is moved.
func (x Stewards) Commitments(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	spaces, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	var out []WorkNotice
	for _, name := range spaces {
		qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
		if err != nil {
			return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		var first map[string]ports.Chunk
		var texts map[string]string
		for _, q := range qs {
			c := q.Commitment
			if c == nil || c.State != CommitConfirmed {
				continue
			}
			if first == nil {
				if first, texts, err = x.spaceDocs(ctx, name, time.Time{}); err != nil {
					return nil, err
				}
			}
			state, evidence, nudge := "", "", false
			doc := first[c.Doc]
			switch {
			case doc.Kind == "tickets" && IsClosed(texts[c.Doc]):
				state, evidence = CommitKept, c.Doc+" closed"
			case !now.Before(c.Due) && !c.Climbed:
				state = CommitMissed
				if to := x.managersOf(ctx, name, c.Role); len(to) > 0 {
					out = append(out, WorkNotice{To: to, Key: "commitment-missed/" + q.ID,
						Text: fmt.Sprintf("A commitment to %s by %s, held by %s in %s, was missed. It stays with the role: nothing moves it by itself.", c.AccountName, c.Due.Format(time.DateOnly), c.Role, name)})
				}
			case !c.Nudged && now.Sub(q.At) >= c.Due.Sub(q.At)*3/4:
				nudge = true
				holders := []string{}
				if m, _, found, err := x.roleMeta(ctx, name, c.Role); err == nil && found {
					holders, _, _ = x.activeHolders(ctx, m.Holders)
				}
				if to := x.usersOf(ctx, x.withDelegates(ctx, name, c.Role, holders)); len(to) > 0 {
					out = append(out, WorkNotice{To: to, Key: "commitment-near/" + q.ID,
						Text: fmt.Sprintf("A commitment to %s is due %s (%s in %s).", c.AccountName, c.Due.Format(time.DateOnly), c.Role, name)})
				}
			default:
				continue
			}
			if state == CommitKept {
				if err := x.closeCommitmentWork(ctx, name, q.ID); err != nil { // SB-9004
					return nil, err
				}
			}
			if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, q.ID, func(u *StewardQuestion) error {
				if nudge {
					u.Commitment.Nudged = true
					return nil
				}
				u.Commitment.State, u.Commitment.Evidence = state, evidence
				u.Commitment.Climbed = u.Commitment.Climbed || state == CommitMissed
				return nil
			}); err != nil {
				return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
			}
		}
	}
	return out, nil
}

// CommitmentLine is one role's commitments this month in the monthly review (SB-8502).
type CommitmentLine struct {
	Role   string `json:"role"`
	Due    int    `json:"due"`
	Kept   int    `json:"kept"`
	Missed int    `json:"missed"`
}

// CommitmentLines are space name's commitments due from..to, kept and missed, by role.
func (x Stewards) CommitmentLines(ctx context.Context, name string, from, to time.Time) ([]CommitmentLine, error) {
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	by := map[string]*CommitmentLine{}
	for _, q := range qs {
		c := q.Commitment
		if c == nil || c.Due.Before(from) || !c.Due.Before(to) || (c.State != CommitKept && c.State != CommitMissed && c.State != CommitConfirmed) {
			continue
		}
		l := by[c.Role]
		if l == nil {
			l = &CommitmentLine{Role: c.Role}
			by[c.Role] = l
		}
		l.Due++
		switch c.State {
		case CommitKept:
			l.Kept++
		case CommitMissed:
			l.Missed++
		}
	}
	out := []CommitmentLine{}
	for _, l := range by {
		out = append(out, *l)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Role < out[j].Role })
	return out, nil
}

// AccountTicket is an open ticket of an account, for a reader who can open it.
type AccountTicket struct {
	Cite    string `json:"cite"`
	Title   string `json:"title"`
	AgeDays int    `json:"age_days"`
}

// AccountView is GET /v1/accounts/ID (SB-8503): every line cited, shown as the reader can
// open it, counted otherwise; no score.
type AccountView struct {
	Account       string           `json:"account"` // crm:ID
	Space         string           `json:"space"`
	Name          string           `json:"name"`
	Record        string           `json:"record"` // its cite
	Renewal       string           `json:"renewal,omitempty"`
	Tickets       []AccountTicket  `json:"tickets"`
	TicketsHidden int              `json:"tickets_hidden"`
	LastContact   string           `json:"last_contact,omitempty"` // YYYY-MM-DD
	LastCite      string           `json:"last_contact_cite,omitempty"`
	Commitments   []CommitmentView `json:"commitments"`
	NothingToGoOn int              `json:"nothing_to_go_on"`
	// OpenedRecent and OpenedBefore are its tickets opened in the last 90 days and the 90
	// before, from each ticket's Opened line (SB-9004).
	OpenedRecent int    `json:"tickets_opened_90_days"`
	OpenedBefore int    `json:"tickets_opened_prior_90_days"`
	Method       string `json:"method"`
}

// AccountMethod is how an account is put together.
const AccountMethod = "by code from the space's documents that name the account by its name or domain, each checked as you; open tickets are those without a closed Status line; no score"

// AccountOf is account crm:id of space name for s, who must be able to open its record.
func (x Stewards) AccountOf(ctx context.Context, s tenancy.Scope, name, id string) (AccountView, error) {
	if err := x.member(ctx, s, name); err != nil {
		return AccountView{}, err
	}
	key := "crm:" + strings.TrimPrefix(id, "crm:")
	first, texts, err := x.spaceDocs(ctx, name, time.Time{})
	if err != nil {
		return AccountView{}, err
	}
	rec, ok := first[key]
	if !ok {
		return AccountView{}, ErrNotFound
	}
	if open, err := x.Agent.openAll(ctx, s, []string{key}); err != nil {
		return AccountView{}, err
	} else if !open {
		return AccountView{}, ErrNotFound // LAW-01: no account they can't open
	}
	f := accountFacts(rec, texts[key])
	now := x.Now().UTC()
	v := AccountView{Account: key, Space: name, Name: f.Name, Record: rec.Cite, Renewal: f.Renewal, Tickets: []AccountTicket{}, Commitments: []CommitmentView{}, Method: AccountMethod}
	keys := make([]string, 0, len(first))
	for k := range first {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var last time.Time
	for _, k := range keys {
		c := first[k]
		if k == key || !names(f, c.Title, texts[k]) || (c.Kind == "tickets" && strings.HasPrefix(c.SourceID, "articles/")) {
			continue
		}
		open, err := x.Agent.openAll(ctx, s, []string{k})
		if err != nil {
			return AccountView{}, err
		}
		if c.Kind == "tickets" && !IsClosed(texts[k]) {
			if !open {
				v.TicketsHidden++
				continue
			}
			v.Tickets = append(v.Tickets, AccountTicket{Cite: c.Cite, Title: titleOrID(c), AgeDays: int(now.Sub(c.Seen).Hours() / 24)})
		}
		if open && c.Seen.After(last) {
			last, v.LastCite = c.Seen, c.Cite
		}
	}
	if !last.IsZero() {
		v.LastContact = last.Format(time.DateOnly)
	}
	sort.Slice(v.Tickets, func(i, j int) bool { return v.Tickets[i].AgeDays > v.Tickets[j].AgeDays })
	for _, k := range keys { // SB-9004: tickets opened in the last 90 days and the 90 before
		c := first[k]
		if c.Kind != "tickets" || strings.HasPrefix(c.SourceID, "articles/") || !names(f, c.Title, texts[k]) {
			continue
		}
		if d, ok := openedOn(texts[k]); ok {
			switch age := now.Sub(d); {
			case age <= 90*24*time.Hour:
				v.OpenedRecent++
			case age <= 180*24*time.Hour:
				v.OpenedBefore++
			}
		}
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return AccountView{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	for _, q := range qs {
		switch {
		case q.Commitment != nil && q.Commitment.Account == key && q.Commitment.State != CommitDeclined && q.Commitment.State != CommitProposed:
			cv, err := x.commitmentView(ctx, s, q)
			if err != nil {
				return AccountView{}, err
			}
			v.Commitments = append(v.Commitments, cv)
		case q.Thread != nil && q.Thread.NothingCleared && names(f, q.Question, ""):
			v.NothingToGoOn++
		}
	}
	return v, nil
}

// renewalDays is space name's renewal_days.
func (x Stewards) renewalDays(name string) int {
	if x.RenewalDays != nil {
		if d := x.RenewalDays(name); d > 0 {
			return d
		}
	}
	return 90
}

// renewalHolders are the active holders of the role that owns an account's renewal: the
// space's role whose duties share the most words with "renewal account customer".
func (x Stewards) renewalHolders(ctx context.Context, name string) ([]string, error) {
	m, ok, err := x.owningRole(ctx, name, "account renewal customer renewals accounts")
	if err != nil || !ok {
		return nil, err
	}
	active, _, err := x.activeHolders(ctx, m.Holders)
	return active, err
}

// Renewals is the business tick's part for SB-8504: renewal_days before an account's
// renewal, its owning role's holders get the renewal brief, drafted by code as each of them
// may see the account; and early warnings for an account that went quiet or noisy.
func (x Stewards) Renewals(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	if x.ScopeOf == nil {
		return nil, nil
	}
	spaces, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	var out []WorkNotice
	for _, name := range spaces {
		first, texts, err := x.spaceDocs(ctx, name, time.Time{})
		if err != nil {
			return nil, err
		}
		accounts := accountsIn(first, texts)
		if len(accounts) == 0 {
			continue
		}
		holders, err := x.renewalHolders(ctx, name)
		if err != nil {
			return nil, err
		}
		aks := make([]string, 0, len(accounts))
		for k := range accounts {
			aks = append(aks, k)
		}
		sort.Strings(aks)
		for _, ak := range aks {
			f := accounts[ak]
			for _, h := range holders {
				sc, ok, err := x.ScopeOf(ctx, h)
				if err != nil || !ok {
					continue
				}
				v, err := x.AccountOf(ctx, sc, name, strings.TrimPrefix(ak, "crm:"))
				if err != nil {
					continue // they can't open it: no brief for them
				}
				users := x.usersOf(ctx, []string{h})
				if len(users) != 1 {
					continue
				}
				if f.Renewal != "" {
					due, err := time.Parse(time.DateOnly, f.Renewal)
					if err == nil && !now.Before(due.AddDate(0, 0, -x.renewalDays(name))) && now.Before(due) {
						made, err := x.renewalBrief(ctx, users[0], v, now)
						if err != nil {
							return nil, err
						}
						if made {
							out = append(out, WorkNotice{To: users, Key: "renewal/" + ak + "/" + f.Renewal,
								Text: fmt.Sprintf("The renewal brief for %s, renewing %s, is drafted in your queue.", f.Name, f.Renewal)})
						}
					}
				}
				for _, w := range accountWarnings(v, now) {
					out = append(out, WorkNotice{To: users, Key: "account-warning/" + ak + "/" + w + "/" + now.Format("2006-01"), Text: fmt.Sprintf("Early warning on %s: %s.", f.Name, w)})
				}
			}
		}
	}
	return out, nil
}

var openedRe = regexp.MustCompile(`(?m)^Opened: (\d{4}-\d{2}-\d{2})$`)

// openedOn is the day a ticket's text says it was opened (SB-9004).
func openedOn(text string) (time.Time, bool) {
	m := openedRe.FindStringSubmatch(text)
	if m == nil {
		return time.Time{}, false
	}
	d, err := time.Parse(time.DateOnly, m[1])
	return d, err == nil
}

// accountWarnings are an account's early warnings, by code (SB-8504): two commitments
// missed in 90 days, or no contact in QuietDays.
func accountWarnings(v AccountView, now time.Time) []string {
	var out []string
	missed := 0
	for _, c := range v.Commitments {
		if c.State == CommitMissed && now.Sub(c.Due) <= 90*24*time.Hour {
			missed++
		}
	}
	if missed >= 2 {
		out = append(out, fmt.Sprintf("%d commitments missed in 90 days", missed))
	}
	if v.OpenedBefore > 0 && v.OpenedRecent >= 2*v.OpenedBefore && v.OpenedRecent >= 4 { // SB-9004
		out = append(out, fmt.Sprintf("tickets doubled: %d in the last 90 days, %d in the 90 before", v.OpenedRecent, v.OpenedBefore))
	}
	if v.LastContact != "" {
		if t, err := time.Parse(time.DateOnly, v.LastContact); err == nil && now.Sub(t) > QuietDays*24*time.Hour {
			out = append(out, fmt.Sprintf("no contact in %d days", int(now.Sub(t).Hours()/24)))
		}
	}
	return out
}

// renewalBrief puts account v's renewal brief in user's queue, once per renewal.
func (x Stewards) renewalBrief(ctx context.Context, user string, v AccountView, now time.Time) (bool, error) {
	title := firstLine("Renewal brief for " + v.Name + ", renewing " + v.Renewal)
	queue, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, PersonKey(user))
	if err != nil {
		return false, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	for _, q := range queue {
		if q.Question == title {
			return false, nil
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\nDrafted by code from what you can open [%s].\n\n", title, v.Record)
	kept, missed, open := 0, 0, 0
	for _, c := range v.Commitments {
		switch c.State {
		case CommitKept:
			kept++
		case CommitMissed:
			missed++
		default:
			open++
		}
	}
	fmt.Fprintf(&b, "## Commitments\n\n%d kept, %d missed, %d open.\n\n", kept, missed, open)
	for _, c := range v.Commitments {
		if c.Sentence != "" {
			fmt.Fprintf(&b, "- %s: %s, due %s [%s]\n", c.State, c.Sentence, c.Due.Format(time.DateOnly), c.Doc)
		}
	}
	fmt.Fprintf(&b, "\n## Open tickets\n\n%d open", len(v.Tickets))
	if v.TicketsHidden > 0 {
		fmt.Fprintf(&b, ", and %d you can't open", v.TicketsHidden)
	}
	b.WriteString(".\n\n")
	for _, t := range v.Tickets {
		fmt.Fprintf(&b, "- %s, %d days open [%s]\n", t.Title, t.AgeDays, t.Cite)
	}
	if v.LastContact != "" {
		fmt.Fprintf(&b, "\n## Last contact\n\n%s [%s]\n", v.LastContact, v.LastCite)
	}
	if ws := accountWarnings(v, now); len(ws) > 0 {
		fmt.Fprintf(&b, "\n## Early warnings\n\n- %s\n", strings.Join(ws, "\n- "))
	}
	q := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: PersonKey(user), At: now.UTC(), Question: title,
		Thread: &SavedThread{Kind: DraftRenewal, Text: b.String(), Dept: v.Space}}
	if err := x.Store.PutStewardQuestion(ctx, q); err != nil {
		return false, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	return true, nil
}

// gapWords are a customer question's significant words, sorted, as one key.
func gapWords(q string) string {
	stop := map[string]bool{"the": true, "a": true, "an": true, "to": true, "do": true, "i": true, "how": true, "can": true, "my": true, "we": true,
		"of": true, "in": true, "is": true, "it": true, "for": true, "and": true, "on": true, "what": true, "ticket": true, "re": true}
	var ws []string
	seen := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(q), func(r rune) bool { return (r < 'a' || r > 'z') && (r < '0' || r > '9') }) {
		if len(w) > 1 && !stop[w] && !seen[w] && !strings.HasPrefix(w, "#") {
			seen[w] = true
			ws = append(ws, w)
		}
	}
	sort.Strings(ws)
	return strings.Join(ws, " ")
}

// CustomerGaps is the business tick's part for SB-8507, on a month's first day: last month's
// customer drafts nothing cleared answered, grouped by their words; a group of GapsToDraft or
// more becomes a cleared-note draft in the space's queue, once, and a group at least half
// again last month's (and at least 4) an issue.
func (x Stewards) CustomerGaps(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	if now.Day() != 1 {
		return nil, nil
	}
	thisFrom := time.Date(now.Year(), now.Month()-1, 1, 0, 0, 0, 0, time.UTC)
	lastFrom := thisFrom.AddDate(0, -1, 0)
	month := thisFrom.Format("2006-01")
	spaces, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	var out []WorkNotice
	for _, name := range spaces {
		qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
		if err != nil {
			return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		this, last := map[string][]string{}, map[string]int{}
		drafted := map[string]bool{}
		for _, q := range qs {
			if q.Thread != nil && q.Thread.Kind == DraftCustomer {
				drafted[q.Thread.Goal] = true
			}
			if q.Thread == nil || !q.Thread.NothingCleared {
				continue
			}
			k := gapWords(strings.TrimPrefix(q.Question, "Ticket: "))
			if k == "" {
				continue
			}
			switch {
			case !q.At.Before(thisFrom) && q.At.Before(now):
				this[k] = append(this[k], q.Question)
			case !q.At.Before(lastFrom) && q.At.Before(thisFrom):
				last[k]++
			}
		}
		ks := make([]string, 0, len(this))
		for k := range this {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		for _, k := range ks {
			asked := this[k]
			if len(asked) >= GapsToDraft && !drafted[month+"/"+k] {
				var b strings.Builder
				fmt.Fprintf(&b, "# What customers asked: %s\n\nCustomers asked this %d times last month and nothing cleared for customers answered it:\n\n", k, len(asked))
				for i, a := range asked {
					if i == 10 {
						break
					}
					fmt.Fprintf(&b, "- %s\n", a)
				}
				b.WriteString("\nWrite the answer customers may be given here, from what the company's people answered. Published, it is cleared for customers.\n")
				sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: SpaceKey(name), At: now.UTC(),
					Question: firstLine("A cleared answer customers keep asking for: " + k),
					Thread:   &SavedThread{Kind: DraftCustomer, Text: b.String(), Goal: month + "/" + k, Front: []string{"audience: " + AudienceCustomers, "sensitivity: public"}}}
				if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
					return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
				}
				out = append(out, WorkNotice{To: x.usersOf(ctx, x.stewardEmails(ctx, name)), Key: "customer-gap/" + month + "/" + name + "/" + k,
					Text: fmt.Sprintf("Customers asked about %q %d times last month with nothing cleared to answer; a draft is in %s's queue.", k, len(asked), name)})
			}
			if n := len(asked); n >= 4 && float64(n) >= 1.5*float64(last[k]) && last[k] > 0 {
				if _, err := x.ProposeIssue(ctx, name, "customers:"+k, fmt.Sprintf("Customers ask more about %s: %d tickets last month, %d the month before", k, n, last[k])); err != nil {
					return nil, err
				}
			}
		}
	}
	return out, nil
}
