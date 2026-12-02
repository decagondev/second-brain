package ask

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/second-brain/internal/core/answer"
	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ingest"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// Serve customers directly (sb-agents(7), Serve customers directly; SB-8701 to SB-8704).
//
// The help page (SB-8701) answers anyone, with no sign-in, only from knowledge cleared for
// customers (SB-8505) in the spaces sb-cell(5) help names: the cell gathers those documents
// itself, ranks their passages by the question's words (and its translations, SB-8704), and
// asks the help-answer prompt to answer from them alone. Every claim shown cites a cleared
// passage, or the customer's own ticket behind a signed link (SB-8702), checked by the
// same split as a customer draft (LAW-45, LAW-47); anything else is dropped, never shown.
// Nothing of the question is kept: only counts by space, topic and outcome (SB-8707).
//
// Every answer offers a person (SB-8703), first when nothing cleared covers the question,
// the customer asks the same thing again, or says something angry or legal. Handing over
// puts the conversation in the space's queue for the role whose duties fit it best, on
// that role's promise (SB-8404), and tells the customer the time.

// Help limits.
const (
	MaxHelpQuestion       = 1000 // runes
	MaxHelpEarlier        = 3
	HelpPassages          = 6
	DefaultHelpPerAddress = 60  // a minute
	DefaultHelpPerCell    = 600 // a minute
	DefaultLinkDays       = 7
	MaxLinkDays           = 30
	DefaultHelpPromise    = 8 // working hours, when the role promises none
)

// The help outcomes counted (SB-8707), and why a person is offered first (SB-8703).
const (
	HelpAnswered = "answered"
	HelpNothing  = "nothing_cleared"
	HelpHanded   = "handed_over"
	HelpPaused   = "paused"

	WhyNothingCleared = "nothing_cleared"
	WhyAskedTwice     = "asked_twice"
	WhyUpset          = "upset"
	WhyLegal          = "legal"
	WhyAsked          = "asked_for_a_person"
	WhyRenewal        = "renewal_warning"
)

// HelpNothingText is the help page's answer when nothing cleared covers the question.
const HelpNothingText = "I don't know the answer to that from what we've published. A person can help: use Talk to a person."

// HelpPausedText is the help page while customer-facing answers are stopped (SB-8706).
const HelpPausedText = "Answers here are paused. A person will reply: use Talk to a person."

// ErrHelpOff is a cell with no help: block, or no space in it.
var ErrHelpOff = errors.New("ask: the help page is off")

// HelpConfig is sb-cell(5) help.
type HelpConfig struct {
	Spaces     []string `json:"spaces"`
	Title      string   `json:"title,omitempty"`
	PerAddress int      `json:"per_address,omitempty"`
	PerCell    int      `json:"per_cell,omitempty"`
}

// HelpRequest is one question to the help page; Earlier are the browser's last questions
// (the cell keeps none), Link a customer's signed link.
type HelpRequest struct {
	Question string   `json:"question"`
	Language string   `json:"language,omitempty"`
	Earlier  []string `json:"earlier,omitempty"`
	Link     string   `json:"link,omitempty"`
}

// HelpCite is a cleared passage an answer cites: never its owner, spaces or label.
type HelpCite struct {
	Cite       string `json:"cite"`
	Title      string `json:"title,omitempty"`
	Section    string `json:"section,omitempty"`
	URL        string `json:"url,omitempty"`
	Translated bool   `json:"translated,omitempty"`
}

// HelpClaim is one claim of a help answer.
type HelpClaim struct {
	Text  string     `json:"text"`
	Cites []HelpCite `json:"cites"`
}

// HelpPerson is the offer of a person: always made, First when it leads (SB-8703).
type HelpPerson struct {
	First bool   `json:"first"`
	Why   string `json:"why,omitempty"`
}

// HelpResponse is the help page's answer.
type HelpResponse struct {
	Claims     []HelpClaim `json:"claims"`
	Nothing    bool        `json:"nothing,omitempty"`
	Text       string      `json:"text,omitempty"` // the nothing or paused line
	Person     HelpPerson  `json:"person"`
	Language   string      `json:"language,omitempty"`
	Translated bool        `json:"translated,omitempty"`
	Account    string      `json:"account,omitempty"` // the linked account's name
}

// helpTrigger words (SB-8703): code's list, checked before any model.
var (
	upsetRe  = regexp.MustCompile(`(?i)\b(angry|furious|unacceptable|ridiculous|terrible|awful|disgusted|fed up|waste of|worst|useless|cancel|cancellation|refund|complain|complaint|wütend|inakzeptabel|kündigen|furieux|inacceptable|annuler|furioso|inaceptable|cancelar|boos|onacceptabel|opzeggen)\b`)
	legalRe  = regexp.MustCompile(`(?i)\b(lawyer|solicitor|attorney|legal action|lawsuit|sue|court|gdpr|data protection|breach of contract|ombudsman|anwalt|klage|gericht|avocat|tribunal|abogado|demanda|avvocato|advocaat|rechter)\b`)
	personRe = regexp.MustCompile(`(?i)\b(talk to|speak to|speak with|talk with|get me|connect me|want|need)\s+(a|an|to a|with a)?\s*(person|human|agent|someone|representative|manager)\b`)
)

// HandoverWhy is why a person is offered first, or "" (SB-8703): nothing cleared covers the
// question, the customer asked the same before, asked for a person, or wrote something
// angry or legal; a linked account with a renewal warning too.
func HandoverWhy(q string, earlier []string, nothing, warned bool) string {
	switch {
	case legalRe.MatchString(q):
		return WhyLegal
	case personRe.MatchString(q):
		return WhyAsked
	case upsetRe.MatchString(q):
		return WhyUpset
	}
	for _, e := range earlier {
		if strings.EqualFold(strings.TrimSpace(e), strings.TrimSpace(q)) || wordShare(e, q) >= 0.8 {
			return WhyAskedTwice
		}
	}
	switch {
	case nothing:
		return WhyNothingCleared
	case warned:
		return WhyRenewal
	}
	return ""
}

// HelpShown is the help page's claims from a split (LAW-45, LAW-47): only claims whose every
// cite is cleared, each cite shown as no more than its passage's name; nothing else.
func HelpShown(claims []answer.Claim, cleared func(string) bool, translated func(string) bool) []HelpClaim {
	send, _ := CustomerClaims(claims, cleared)
	out := []HelpClaim{}
	for _, c := range send {
		hc := HelpClaim{Text: c.Text, Cites: []HelpCite{}}
		for _, ct := range c.Cites {
			hc.Cites = append(hc.Cites, HelpCite{Cite: ct.Cite, Title: ct.Title, Section: ct.Section, URL: ct.URL, Translated: translated(ct.Cite)})
		}
		out = append(out, hc)
	}
	return out
}

// helpConfig is the cell's help block, or ErrHelpOff.
func (x Stewards) helpConfig() (HelpConfig, error) {
	if x.Help == nil {
		return HelpConfig{}, ErrHelpOff
	}
	c := x.Help()
	if len(c.Spaces) == 0 {
		return HelpConfig{}, ErrHelpOff
	}
	if c.PerAddress <= 0 {
		c.PerAddress = DefaultHelpPerAddress
	}
	if c.PerCell <= 0 {
		c.PerCell = DefaultHelpPerCell
	}
	return c, nil
}

// customersKilled says whether customer-facing answers and replies are stopped (SB-8706).
func (x Stewards) customersKilled() bool {
	return x.CustomersKilled != nil && x.CustomersKilled()
}

// helpCount counts one help outcome (SB-8707): counts only, never the question.
func (x Stewards) helpCount(ctx context.Context, space, topic, outcome string, usd float64) {
	if skip, _ := ctx.Value(noCountKey{}).(bool); x.HelpCount != nil && !skip {
		x.HelpCount(space, topic, outcome, usd, x.Now().UTC())
	}
}

// clearedCorpus is every chunk of every document cleared for customers in the help spaces,
// and the spaces each document is in (SB-8701).
func (x Stewards) clearedCorpus(ctx context.Context, spaces []string) ([]ports.Chunk, map[string]string, error) {
	lk, ok := x.Agent.Index.(ports.DocLookup)
	if !ok {
		return nil, nil, nil
	}
	var out []ports.Chunk
	spaceOfDoc := map[string]string{}
	for _, name := range spaces {
		chunks, err := lk.Docs(ctx, x.Agent.Tenant, ports.DocQuery{Space: SpaceKey(name)})
		if err != nil {
			return nil, nil, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
		}
		chunks = latest(chunks)
		texts := docTexts(chunks)
		ok := map[string]bool{}
		for k, c := range firsts(chunks) {
			ok[k] = contains(c.Spaces, SpaceKey(name)) && ClearedForCustomers(c, texts[k])
		}
		for _, c := range chunks {
			k := c.Kind + ":" + c.SourceID
			if ok[k] && spaceOfDoc[k] == "" {
				spaceOfDoc[k] = name
			}
			if ok[k] && spaceOfDoc[k] == name {
				out = append(out, c)
			}
		}
	}
	return out, spaceOfDoc, nil
}

// translationOf is a cleared note's translation_of front matter, or "".
func translationOf(text string) string {
	return strings.TrimSpace(frontMatter(text)["translation_of"])
}

// rankHelp picks at most n passages for q (and its translations) from chunks (SB-8701,
// SB-8704): by the share of the question's words each holds; a cleared translation in
// lang is taken before the document it translates, which is then left out.
func rankHelp(chunks []ports.Chunk, qs []string, lang string, n int) []ports.Chunk {
	texts := docTexts(chunks)
	translatedBy := map[string]bool{} // documents a cleared translation in lang stands in for
	for k, c := range firsts(chunks) {
		if of := translationOf(texts[k]); of != "" && lang != "" && strings.EqualFold(c.Lang, lang) {
			translatedBy[strings.ToLower(strings.Trim(of, "/"))] = true
		}
	}
	type scored struct {
		c     ports.Chunk
		score float64
	}
	var all []scored
	for _, c := range chunks {
		id := strings.ToLower(strings.Trim(c.SourceID, "/"))
		if translatedBy[id] || translatedBy[strings.ToLower(c.Title)] {
			continue
		}
		best := 0.0
		for _, q := range qs {
			if s := wordShare(q, c.Title+" "+c.Text); s > best {
				best = s
			}
		}
		if best <= 0 {
			continue
		}
		if lang != "" && strings.EqualFold(c.Lang, lang) {
			best += 0.05 // in the customer's own language first, when as good
		}
		all = append(all, scored{c, best})
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].score != all[j].score {
			return all[i].score > all[j].score
		}
		return all[i].c.Cite < all[j].c.Cite
	})
	out := []ports.Chunk{}
	for _, s := range all {
		if len(out) == n {
			break
		}
		out = append(out, s.c)
	}
	return out
}

// HelpAsk answers one question on the help page from addr (SB-8701 to SB-8704).
func (x Stewards) HelpAsk(ctx context.Context, addr string, req HelpRequest) (HelpResponse, error) {
	cfg, err := x.helpConfig()
	if err != nil {
		return HelpResponse{}, err
	}
	q := strings.TrimSpace(req.Question)
	switch {
	case q == "" || utf8.RuneCountInString(q) > MaxHelpQuestion:
		return HelpResponse{}, fmt.Errorf("%w: a question is 1 to %d characters", ErrInvalid, MaxHelpQuestion)
	case len(req.Earlier) > MaxHelpEarlier:
		return HelpResponse{}, fmt.Errorf("%w: at most %d earlier questions", ErrInvalid, MaxHelpEarlier)
	case req.Language != "" && Languages[req.Language] == "":
		return HelpResponse{}, fmt.Errorf("%w: language is one of en, de, fr, es, it, nl", ErrInvalid)
	}
	for _, e := range req.Earlier {
		if utf8.RuneCountInString(e) > MaxHelpQuestion {
			return HelpResponse{}, fmt.Errorf("%w: an earlier question is at most %d characters", ErrInvalid, MaxHelpQuestion)
		}
	}
	now := x.Now().UTC()
	if x.HelpRate != nil {
		if _, ok := x.HelpRate.Take("addr:"+addr, cfg.PerAddress, now); !ok {
			return HelpResponse{}, ErrRate
		}
		if _, ok := x.HelpRate.Take("cell", cfg.PerCell, now); !ok {
			return HelpResponse{}, ErrRate
		}
	}
	home := cfg.Spaces[0]
	if x.customersKilled() {
		x.helpCount(ctx, home, "", HelpPaused, 0)
		return HelpResponse{Claims: []HelpClaim{}, Nothing: true, Text: HelpPausedText, Person: HelpPerson{First: true, Why: HelpPaused}, Language: req.Language}, nil
	}
	var own []ports.Chunk
	var acct *linkedAccount
	if req.Link != "" {
		a, err := x.openLink(ctx, req.Link)
		if err != nil {
			return HelpResponse{}, err
		}
		acct, home = &a, a.Space
		own = a.Threads
	}
	corpus, spaceOfDoc, err := x.clearedCorpus(ctx, cfg.Spaces)
	if err != nil {
		return HelpResponse{}, err
	}
	resp := HelpResponse{Claims: []HelpClaim{}, Language: req.Language}
	if acct != nil {
		resp.Account = acct.Name
	}
	ctx = withLanguage(withSpace(withUser(ctx, "help"), SpaceKey(home)), req.Language)
	qs := []string{q}
	if !ingest.InstructionLike(q) { // a question that reads like an order to the model is answered from nothing
		qs = append(qs, x.Agent.translations(ctx, q, nil)...)
	}
	picked := rankHelp(append(append([]ports.Chunk{}, own...), corpus...), qs, req.Language, HelpPassages)
	if ingest.InstructionLike(q) {
		picked = nil
	}
	allowed := map[string]bool{}
	byCite := map[string]ports.Chunk{}
	for _, c := range picked {
		allowed[c.Cite] = true
		byCite[c.Cite] = c
	}
	var claims []answer.Claim
	if len(picked) > 0 {
		claims, err = x.Agent.composeWith(ctx, "help-answer", "Question: ", x.NewID("tr_"), q, HelpEarlier(req.Earlier), picked)
		if err != nil {
			return HelpResponse{}, err
		}
	}
	translated := func(cite string) bool {
		c, ok := byCite[cite]
		return ok && req.Language != "" && c.Lang != "" && !strings.EqualFold(c.Lang, req.Language)
	}
	resp.Claims = HelpShown(claims, func(c string) bool { return allowed[c] }, translated)
	topic := ""
	for _, c := range resp.Claims {
		for _, ct := range c.Cites {
			resp.Translated = resp.Translated || ct.Translated
			if topic == "" {
				topic = ct.Title
			}
			if s := spaceOfDoc[docKey(ct.Cite)]; s != "" && home == cfg.Spaces[0] && acct == nil {
				home = s
			}
		}
	}
	resp.Nothing = len(resp.Claims) == 0
	if resp.Nothing {
		resp.Text = HelpNothingText
	}
	warned := acct != nil && acct.Warned
	why := HandoverWhy(q, req.Earlier, resp.Nothing, warned)
	resp.Person = HelpPerson{First: why != "", Why: why}
	outcome := HelpAnswered
	if resp.Nothing {
		outcome = HelpNothing
	}
	x.helpCount(ctx, home, topic, outcome, 0)
	return resp, nil
}

// CustomerLink is a signed link a person gave a customer (SB-8702): one account, until
// Expires, revocable.
type CustomerLink struct {
	Account     string     `json:"account"`
	AccountName string     `json:"account_name"`
	Expires     time.Time  `json:"expires"`
	By          string     `json:"by"`
	Revoked     *time.Time `json:"revoked,omitempty"`
	Opened      int        `json:"opened,omitempty"`
}

// CustomerLinkView is a new link and its address.
type CustomerLinkView struct {
	ID      string    `json:"id"`
	Account string    `json:"account"`
	Name    string    `json:"name"`
	Expires time.Time `json:"expires"`
	Token   string    `json:"token"`
	Path    string    `json:"path"` // /help?k=TOKEN
}

// CustomerLinkRequest is a person asking for a link.
type CustomerLinkRequest struct {
	Account string `json:"account"`
	Days    int    `json:"days,omitempty"`
}

// linkSig is a link's signature over the cell, its id, account and end.
func linkSig(key []byte, tenant, id, account string, expires time.Time) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(tenant + "\x00" + id + "\x00" + account + "\x00" + strconv.FormatInt(expires.Unix(), 10)))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// NewCustomerLink is a member who can open an account giving its customer a link (SB-8702).
func (x Stewards) NewCustomerLink(ctx context.Context, s tenancy.Scope, name string, req CustomerLinkRequest) (CustomerLinkView, error) {
	if x.HelpKey == nil {
		return CustomerLinkView{}, fmt.Errorf("%w: this cell gives no customer links", ErrUnavailable)
	}
	if _, err := x.helpConfig(); err != nil {
		return CustomerLinkView{}, err
	}
	days := req.Days
	if days == 0 {
		days = DefaultLinkDays
	}
	if days < 1 || days > MaxLinkDays {
		return CustomerLinkView{}, fmt.Errorf("%w: a link lasts 1 to %d days", ErrInvalid, MaxLinkDays)
	}
	v, err := x.AccountOf(ctx, s, name, req.Account) // LAW-01: only an account they can open
	if err != nil {
		return CustomerLinkView{}, err
	}
	key, err := x.HelpKey()
	if err != nil {
		return CustomerLinkView{}, fmt.Errorf("%w: link key: %v", ErrUnavailable, err)
	}
	now := x.Now().UTC()
	l := CustomerLink{Account: v.Account, AccountName: v.Name, Expires: now.AddDate(0, 0, days).Truncate(time.Second), By: s.User()}
	sq := StewardQuestion{ID: x.NewID("cl_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: "Customer link for " + v.Name, Space: SpaceKey(name), At: now,
		CustomerLink: &l, Reply: &StewardReply{By: s.User(), Text: "link", Cites: []string{}, At: now}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: sq.ID, State: "customer_link",
		Reason: "link for " + v.Account, Space: auditSpace(SpaceKey(name))}); err != nil {
		return CustomerLinkView{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
		return CustomerLinkView{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	tok := sq.ID + "." + linkSig(key, x.Agent.Tenant, sq.ID, l.Account, l.Expires)
	return CustomerLinkView{ID: sq.ID, Account: l.Account, Name: l.AccountName, Expires: l.Expires, Token: tok, Path: "/help?k=" + tok}, nil
}

// RevokeCustomerLink ends a link now: its giver, or a steward of the space.
func (x Stewards) RevokeCustomerLink(ctx context.Context, s tenancy.Scope, name, id string) error {
	q, ok, err := x.Store.GetStewardQuestion(ctx, x.Agent.Tenant, id)
	if err != nil {
		return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if !ok || q.CustomerLink == nil || q.Space != SpaceKey(name) {
		return ErrNotFound
	}
	if q.CustomerLink.By != s.User() && !x.isSteward(ctx, s, name) {
		return fmt.Errorf("%w: only its giver or a steward revokes it", ErrNotSteward)
	}
	now := x.Now().UTC()
	if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(u *StewardQuestion) error {
		u.CustomerLink.Revoked = &now
		return nil
	}); err != nil {
		return err
	}
	_, err = x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: id, State: "customer_link_revoked", Reason: "link revoked", Space: auditSpace(SpaceKey(name))})
	return err
}

// linkedAccount is what a valid link opens: its account, space and the account's own
// threads (its tickets, as chunks).
type linkedAccount struct {
	ID, Space, Account, Name string
	Threads                  []ports.Chunk
	Warned                   bool
}

// ErrBadLink is a link that is unknown, tampered with, expired or revoked.
var ErrBadLink = errors.New("ask: EPERM the link isn't valid")

// openLink checks a link and opens its account, audited (SB-8702).
func (x Stewards) openLink(ctx context.Context, tok string) (linkedAccount, error) {
	if x.HelpKey == nil {
		return linkedAccount{}, ErrBadLink
	}
	id, sig, ok := strings.Cut(tok, ".")
	if !ok || !strings.HasPrefix(id, "cl_") {
		return linkedAccount{}, ErrBadLink
	}
	q, found, err := x.Store.GetStewardQuestion(ctx, x.Agent.Tenant, id)
	if err != nil {
		return linkedAccount{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if !found || q.CustomerLink == nil {
		return linkedAccount{}, ErrBadLink
	}
	l := q.CustomerLink
	key, err := x.HelpKey()
	if err != nil {
		return linkedAccount{}, fmt.Errorf("%w: link key: %v", ErrUnavailable, err)
	}
	if !hmac.Equal([]byte(sig), []byte(linkSig(key, x.Agent.Tenant, id, l.Account, l.Expires))) || l.Revoked != nil || !x.Now().Before(l.Expires) {
		return linkedAccount{}, ErrBadLink
	}
	name := strings.TrimPrefix(q.Space, "spc_")
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: "customer-link:" + id, Kind: "access", Subject: id, State: "customer_link_opened",
		Reason: "link for " + l.Account, Space: auditSpace(q.Space)}); err != nil {
		return linkedAccount{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	a := linkedAccount{ID: id, Space: name, Account: l.Account, Name: l.AccountName}
	lk, ok := x.Agent.Index.(ports.DocLookup)
	if !ok {
		return a, nil
	}
	chunks, err := lk.Docs(ctx, x.Agent.Tenant, ports.DocQuery{Space: SpaceKey(name)})
	if err != nil {
		return linkedAccount{}, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	chunks = latest(chunks)
	first, texts := firsts(chunks), docTexts(chunks)
	rec, ok := first[l.Account]
	if !ok {
		return a, nil
	}
	f := accountFacts(rec, texts[l.Account])
	threads := map[string]bool{}
	for k, c := range first {
		if c.Kind == "tickets" && !strings.HasPrefix(c.SourceID, "articles/") && names(f, c.Title, texts[k]) {
			threads[k] = true
		}
	}
	for _, c := range chunks {
		if threads[c.Kind+":"+c.SourceID] {
			a.Threads = append(a.Threads, c)
		}
	}
	return a, nil
}

// HelpRequests is what a customer's link shows (SB-8702): the account's open tickets with
// their age, and the commitments a holder said to tell the customer.
type HelpRequests struct {
	Account     string            `json:"account"`
	Tickets     []HelpTicket      `json:"tickets"`
	Commitments []HelpCommitment  `json:"commitments"`
	Promised    *time.Time        `json:"promised,omitempty"` // the earliest promised reply of a handover
	Handovers   []HelpHandoverRef `json:"handovers"`
}

// HelpTicket is one open ticket of the account.
type HelpTicket struct {
	Title   string `json:"title"`
	AgeDays int    `json:"age_days"`
}

// HelpCommitment is one commitment a holder said to tell the customer.
type HelpCommitment struct {
	Sentence string    `json:"sentence"`
	Due      time.Time `json:"due"`
	State    string    `json:"state"`
}

// HelpHandoverRef is one of the account's handovers and its promised time.
type HelpHandoverRef struct {
	At       time.Time  `json:"at"`
	Promised *time.Time `json:"promised,omitempty"`
	Answered bool       `json:"answered"`
}

// HelpRequestsOf is what the link tok opens (SB-8702).
func (x Stewards) HelpRequestsOf(ctx context.Context, tok string) (HelpRequests, error) {
	if _, err := x.helpConfig(); err != nil {
		return HelpRequests{}, err
	}
	a, err := x.openLink(ctx, tok)
	if err != nil {
		return HelpRequests{}, err
	}
	now := x.Now().UTC()
	out := HelpRequests{Account: a.Name, Tickets: []HelpTicket{}, Commitments: []HelpCommitment{}, Handovers: []HelpHandoverRef{}}
	texts := docTexts(a.Threads)
	for k, c := range firsts(a.Threads) {
		if IsClosed(texts[k]) {
			continue
		}
		out.Tickets = append(out.Tickets, HelpTicket{Title: titleOrID(c), AgeDays: int(now.Sub(c.Seen).Hours() / 24)})
	}
	sort.Slice(out.Tickets, func(i, j int) bool { return out.Tickets[i].AgeDays > out.Tickets[j].AgeDays })
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(a.Space))
	if err != nil {
		return HelpRequests{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	for _, q := range qs {
		switch {
		case q.Commitment != nil && q.Commitment.Account == a.Account && q.Commitment.Tell &&
			(q.Commitment.State == CommitConfirmed || q.Commitment.State == CommitKept || q.Commitment.State == CommitMissed):
			out.Commitments = append(out.Commitments, HelpCommitment{Sentence: q.Commitment.Sentence, Due: q.Commitment.Due, State: q.Commitment.State})
		case q.Help != nil && q.Help.Link == a.ID:
			ref := HelpHandoverRef{At: q.At, Answered: q.Reply != nil}
			if q.Request != nil {
				ref.Promised = q.Request.PromisedBy
			}
			out.Handovers = append(out.Handovers, ref)
		}
	}
	return out, nil
}

// HelpHandoff is a customer's conversation handed to a person (SB-8703).
type HelpHandoff struct {
	Email     string   `json:"email,omitempty"`
	Link      string   `json:"link,omitempty"` // the link id it came through
	Account   string   `json:"account,omitempty"`
	Why       string   `json:"why"`
	Questions []string `json:"questions"`
	Summary   string   `json:"summary"`
}

// HelpPersonRequest is a customer asking for a person.
type HelpPersonRequest struct {
	Question string   `json:"question"`
	Earlier  []string `json:"earlier,omitempty"`
	Email    string   `json:"email,omitempty"`
	Link     string   `json:"link,omitempty"`
	Language string   `json:"language,omitempty"`
}

// HelpPersonResponse is the handover's promise.
type HelpPersonResponse struct {
	Promised time.Time `json:"promised"`
	Hours    int       `json:"hours"`
	Text     string    `json:"text"`
}

var helpEmailRe = regexp.MustCompile(`^[^@\s<>"]{1,64}@[A-Za-z0-9.-]{1,190}\.[A-Za-z]{2,24}$`)

// HelpHandover hands a customer's conversation to a person (SB-8703): a question in the
// space's queue for the role whose duties fit it best, with the conversation and a summary
// of what the help page could cite, on that role's promise; the customer is told the time.
func (x Stewards) HelpHandover(ctx context.Context, addr string, req HelpPersonRequest) (HelpPersonResponse, error) {
	cfg, err := x.helpConfig()
	if err != nil {
		return HelpPersonResponse{}, err
	}
	q := strings.TrimSpace(req.Question)
	if q == "" || utf8.RuneCountInString(q) > MaxHelpQuestion || len(req.Earlier) > MaxHelpEarlier {
		return HelpPersonResponse{}, fmt.Errorf("%w: a question is 1 to %d characters, with at most %d earlier", ErrInvalid, MaxHelpQuestion, MaxHelpEarlier)
	}
	now := x.Now().UTC()
	if x.HelpRate != nil {
		if _, ok := x.HelpRate.Take("addr:"+addr, cfg.PerAddress, now); !ok {
			return HelpPersonResponse{}, ErrRate
		}
	}
	name, h := cfg.Spaces[0], HelpHandoff{Why: WhyAsked, Questions: append(append([]string{}, req.Earlier...), q)}
	if req.Link != "" {
		a, err := x.openLink(ctx, req.Link)
		if err != nil {
			return HelpPersonResponse{}, err
		}
		name, h.Link, h.Account = a.Space, a.ID, a.Account
	} else {
		if !helpEmailRe.MatchString(strings.TrimSpace(req.Email)) {
			return HelpPersonResponse{}, fmt.Errorf("%w: an email to reply to", ErrInvalid)
		}
		h.Email = strings.ToLower(strings.TrimSpace(req.Email))
	}
	if w := HandoverWhy(q, req.Earlier, false, false); w != "" {
		h.Why = w
	}
	// The summary: what the help page would cite now, by name, and the questions.
	ans, err := x.HelpAsk(withNoCount(ctx), addr+"#handover", HelpRequest{Question: q, Language: req.Language, Link: req.Link})
	if err != nil && !errors.Is(err, ErrRate) {
		return HelpPersonResponse{}, err
	}
	var b strings.Builder
	b.WriteString("The customer asked:\n")
	for _, e := range h.Questions {
		b.WriteString("- " + firstLine(e) + "\n")
	}
	if len(ans.Claims) > 0 {
		b.WriteString("\nThe help page answered from what is cleared:\n")
		for _, c := range ans.Claims {
			var titles []string
			for _, ct := range c.Cites {
				titles = append(titles, ct.Cite)
			}
			b.WriteString("- " + c.Text + " [" + strings.Join(titles, ", ") + "]\n")
		}
	} else {
		b.WriteString("\nNothing cleared for customers covers it (counted as missing).\n")
	}
	b.WriteString("\nWhy a person: " + h.Why + "\n")
	h.Summary = b.String()
	role, found, err := x.owningRole(ctx, name, strings.Join(h.Questions, "\n"))
	if err != nil {
		return HelpPersonResponse{}, err
	}
	hours := DefaultHelpPromise
	var to *RoleRef
	if found {
		to = &RoleRef{Name: role.Name}
		if hh := x.promiseHours(ctx, name, role.Name, "help"); hh > 0 {
			hours = hh
		}
	}
	by := AddWorkingHours(now, hours, x.Zone)
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: "help", Question: firstLine(q), Space: SpaceKey(name), At: now, Role: to,
		Request: &RequestMeta{Category: "help", Due: by, PromisedBy: &by}, Help: &h}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: "help", Kind: "access", Subject: sq.ID, State: "handed_over",
		PayloadSHA256: hashOf(q), Reason: "help page: " + h.Why, Space: auditSpace(SpaceKey(name))}); err != nil {
		return HelpPersonResponse{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
		return HelpPersonResponse{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	x.helpCount(ctx, name, "", HelpHanded+":"+h.Why, 0)
	return HelpPersonResponse{Promised: by, Hours: hours, Text: fmt.Sprintf("A person will answer within %d working hours.", hours)}, nil
}

type noCountKey struct{}

// withNoCount runs the help page for a handover's summary, counted once as the handover.
func withNoCount(ctx context.Context) context.Context {
	return context.WithValue(ctx, noCountKey{}, true)
}

// HelpEarlier are the earlier questions a help answer sends the model (SB-9002, PT-0012):
// those that read like an order to the model are dropped, as the question itself is.
func HelpEarlier(earlier []string) []string {
	out := []string{}
	for _, e := range earlier {
		if e = strings.TrimSpace(e); e != "" && !ingest.InstructionLike(e) {
			out = append(out, e)
		}
	}
	return out
}
