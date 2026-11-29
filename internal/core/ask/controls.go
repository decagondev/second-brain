package ask

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// Controls and evidence (sb-departments(7), Prove it runs; SB-7101 to SB-7103): a document
// with type: control names what it guards, its owner role, how often it must be shown to
// work, the frameworks it answers to (free text) and its evidence: a procedure's completed
// runs, a policy's read share, a quarter's access review, a document marked reviewed. Each
// period its status is computed by code from the brain's own records, never from what a
// person or a model says; a control missing its evidence reminds its owner, then proposes
// an issue, then a risk; and an admin can export a signed pack of the evidence, ids,
// dates and counts only, for an auditor.

// RecordControl is a control's record type.
const RecordControl = "control"

// The control statuses.
const (
	ControlMet     = "met"
	ControlPartial = "partial"
	ControlMissing = "missing"
)

// The evidence kinds a control names.
const (
	EvidenceProcedure    = "procedure"
	EvidencePolicy       = "policy"
	EvidenceAccessReview = "access_review"
	EvidenceReview       = "review"
)

// Evidence is one thing a control is shown to work by.
type Evidence struct {
	Kind  string  `json:"kind"`
	Doc   string  `json:"doc,omitempty"`   // KIND:PATH for a procedure, policy or review
	Level float64 `json:"level,omitempty"` // a policy's read share, percent
}

// ControlMeta is what a control's front matter says.
type ControlMeta struct {
	Owner      string     `json:"owner"` // role:NAME or an email
	Every      string     `json:"every"` // month, quarter or year
	Frameworks []string   `json:"frameworks,omitempty"`
	Evidence   []Evidence `json:"evidence"`
}

// ParseControl reads a control: evidence is a comma separated list of
// procedure:KIND:PATH, policy:KIND:PATH>=90, access_review and review:KIND:PATH; problems
// say what is missing or wrong.
func ParseControl(text string) (ControlMeta, []string, bool) {
	fm := frontMatter(text)
	if !strings.EqualFold(fm["type"], RecordControl) {
		return ControlMeta{}, nil, false
	}
	m := ControlMeta{Owner: whoOf(fm["owner"]), Every: strings.ToLower(strings.TrimSpace(fm["every"])), Frameworks: listOf(fm["frameworks"])}
	var problems []string
	if m.Owner == "" {
		problems = append(problems, "owner is missing")
	}
	if !contains([]string{"month", "quarter", "year"}, m.Every) {
		problems = append(problems, "every must be month, quarter or year")
	}
	for _, it := range listOf(fm["evidence"]) {
		kind, rest, _ := strings.Cut(strings.TrimSpace(it), ":")
		kind = strings.ToLower(kind)
		switch kind {
		case EvidenceAccessReview:
			m.Evidence = append(m.Evidence, Evidence{Kind: kind})
		case EvidenceProcedure, EvidenceReview:
			if !strings.Contains(rest, ":") {
				rest = "docs:" + strings.TrimPrefix(rest, "/")
			}
			m.Evidence = append(m.Evidence, Evidence{Kind: kind, Doc: rest})
		case EvidencePolicy:
			doc, lv, _ := strings.Cut(rest, ">=")
			e := Evidence{Kind: kind, Doc: strings.TrimSpace(doc), Level: 100}
			if !strings.Contains(e.Doc, ":") {
				e.Doc = "docs:" + strings.TrimPrefix(e.Doc, "/")
			}
			if n, ok := cellNumber(strings.TrimSuffix(strings.TrimSpace(lv), "%")); ok && n > 0 && n <= 100 {
				e.Level = n
			}
			m.Evidence = append(m.Evidence, e)
		default:
			problems = append(problems, fmt.Sprintf("evidence %q isn't procedure:, policy:, access_review or review:", it))
		}
	}
	if len(m.Evidence) == 0 {
		problems = append(problems, "evidence is missing")
	}
	return m, problems, true
}

// ControlPeriod is the period (YYYY-MM, YYYY-Qn or YYYY) t falls in, its start and end.
func ControlPeriod(every string, t time.Time) (string, time.Time, time.Time) {
	t = t.UTC()
	switch every {
	case "month":
		s := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
		return s.Format("2006-01"), s, s.AddDate(0, 1, 0)
	case "year":
		s := time.Date(t.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
		return s.Format("2006"), s, s.AddDate(1, 0, 0)
	}
	qm := time.Month((int(t.Month())-1)/3*3 + 1)
	s := time.Date(t.Year(), qm, 1, 0, 0, 0, 0, time.UTC)
	return quarterOf(s), s, s.AddDate(0, 3, 0)
}

// EvidenceItem is one piece of evidence found for a period: what it is, by id, when, who
// (the people the records name, by email) and a count. No document's words.
type EvidenceItem struct {
	Kind  string   `json:"kind"`
	Doc   string   `json:"doc,omitempty"`
	Ref   string   `json:"ref,omitempty"` // a run's id, a review's id
	At    string   `json:"at,omitempty"`  // RFC 3339
	By    []string `json:"by,omitempty"`
	Count int      `json:"count"`
	Of    int      `json:"of,omitempty"` // a policy's readers who can open it
	Met   bool     `json:"met"`
}

// ControlStatus is one control for one period.
type ControlStatus struct {
	Doc        string         `json:"doc"`
	Cite       string         `json:"cite"`
	Title      string         `json:"title"`
	Space      string         `json:"space"`
	Owner      string         `json:"owner"`
	Every      string         `json:"every"`
	Frameworks []string       `json:"frameworks,omitempty"`
	Period     string         `json:"period"`
	Status     string         `json:"status"`
	Evidence   []EvidenceItem `json:"evidence"`
	// Why says, for its owner and the stewards, what is missing.
	Why []string `json:"why,omitempty"`
}

// AccessReviewFact is one space's people review for a quarter, as the cell keeps it.
type AccessReviewFact struct {
	ID, Space, Quarter, Completed string
}

// controlStatus works out control c's status for the period at t, from the brain's own
// records only.
func (x Stewards) controlStatus(ctx context.Context, r record, m ControlMeta, at time.Time) (ControlStatus, error) {
	period, from, to := ControlPeriod(m.Every, at)
	st := ControlStatus{Doc: r.key, Cite: r.c.Cite, Title: titleOrID(r.c), Space: r.space, Owner: m.Owner, Every: m.Every, Frameworks: m.Frameworks, Period: period, Evidence: []EvidenceItem{}}
	met := 0
	for _, e := range m.Evidence {
		var items []EvidenceItem
		var err error
		switch e.Kind {
		case EvidenceProcedure:
			items, err = x.runEvidence(ctx, r.space, e.Doc, from, to)
		case EvidencePolicy:
			items, err = x.policyEvidence(ctx, r.space, e, at)
		case EvidenceAccessReview:
			items, err = x.reviewEvidence(ctx, r.space, from, to)
		case EvidenceReview:
			items, err = x.markEvidence(ctx, r.space, e.Doc, from, to)
		}
		if err != nil {
			return st, err
		}
		ok := false
		for _, it := range items {
			ok = ok || it.Met
		}
		if ok {
			met++
		} else {
			st.Why = append(st.Why, missingWhy(e, period))
			if len(items) == 0 {
				items = []EvidenceItem{{Kind: e.Kind, Doc: e.Doc}}
			}
		}
		st.Evidence = append(st.Evidence, items...)
	}
	switch {
	case met == len(m.Evidence):
		st.Status = ControlMet
	case met > 0:
		st.Status = ControlPartial
	default:
		st.Status = ControlMissing
	}
	return st, nil
}

func missingWhy(e Evidence, period string) string {
	switch e.Kind {
	case EvidenceProcedure:
		return "no completed run of " + e.Doc + " in " + period
	case EvidencePolicy:
		return fmt.Sprintf("fewer than %s%% have read the current version of %s", formatNumber(e.Level), e.Doc)
	case EvidenceAccessReview:
		return "no access review completed in " + period
	}
	return e.Doc + " wasn't marked reviewed in " + period
}

// runEvidence are the runs of procedure doc in space whose every step ended in [from, to).
func (x Stewards) runEvidence(ctx context.Context, space, doc string, from, to time.Time) ([]EvidenceItem, error) {
	if x.Actions == nil {
		return nil, nil
	}
	as, err := x.Actions.ActionsIn(ctx, x.Agent.Tenant, space)
	if err != nil {
		return nil, fmt.Errorf("%w: actions: %v", ErrUnavailable, err)
	}
	runs := map[string][]Action{}
	for _, a := range as {
		if a.Run != "" && a.Doc == doc {
			runs[a.Run] = append(runs[a.Run], a)
		}
	}
	var out []EvidenceItem
	for id, steps := range runs {
		var last time.Time
		done := true
		var by []string
		for _, s := range steps {
			if s.DoneAt == nil {
				done = false
				break
			}
			if s.DoneAt.After(last) {
				last = *s.DoneAt
			}
			if e := strings.ToLower(s.Email); e != "" && !contains(by, e) {
				by = append(by, e)
			}
		}
		if !done || last.Before(from) || !last.Before(to) {
			continue
		}
		sort.Strings(by)
		out = append(out, EvidenceItem{Kind: EvidenceProcedure, Doc: doc, Ref: id, At: last.UTC().Format(time.RFC3339), By: by, Count: len(steps), Met: true})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At < out[j].At })
	return out, nil
}

// policyEvidence is a policy's read share now among those who can open it, against the
// control's level.
func (x Stewards) policyEvidence(ctx context.Context, space string, e Evidence, at time.Time) ([]EvidenceItem, error) {
	sts, err := x.policyStatuses(ctx, space)
	if err != nil {
		return nil, err
	}
	for _, st := range sts {
		if st.Doc != e.Doc {
			continue
		}
		of := st.ReadCount + len(st.NotRead)
		share := 0.0
		if of > 0 {
			share = 100 * float64(st.ReadCount) / float64(of)
		}
		return []EvidenceItem{{Kind: EvidencePolicy, Doc: e.Doc, At: at.UTC().Format(time.RFC3339), Count: st.ReadCount, Of: of, Met: of > 0 && share >= e.Level}}, nil
	}
	return nil, nil
}

// reviewEvidence is the space's access reviews completed in [from, to).
func (x Stewards) reviewEvidence(ctx context.Context, space string, from, to time.Time) ([]EvidenceItem, error) {
	if x.AccessReviews == nil {
		return nil, nil
	}
	rs, err := x.AccessReviews(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: reviews: %v", ErrUnavailable, err)
	}
	var out []EvidenceItem
	for _, r := range rs {
		if r.Space != space && r.Space != SpaceKey(space) || r.Completed == "" {
			continue
		}
		t, err := time.Parse(time.RFC3339, r.Completed)
		if err != nil || t.Before(from) || !t.Before(to) {
			continue
		}
		out = append(out, EvidenceItem{Kind: EvidenceAccessReview, Ref: r.ID, At: t.UTC().Format(time.RFC3339), Count: 1, Met: true})
	}
	return out, nil
}

// markEvidence are the review marks on doc in [from, to).
func (x Stewards) markEvidence(ctx context.Context, space, doc string, from, to time.Time) ([]EvidenceItem, error) {
	if x.Marks == nil {
		return nil, nil
	}
	ms, err := x.Marks.ReviewMarks(ctx, x.Agent.Tenant, SpaceKey(space))
	if err != nil {
		return nil, fmt.Errorf("%w: marks: %v", ErrUnavailable, err)
	}
	var out []EvidenceItem
	for _, m := range ms {
		if m.Doc != doc || m.At.Before(from) || !m.At.Before(to) {
			continue
		}
		out = append(out, EvidenceItem{Kind: EvidenceReview, Doc: doc, At: m.At.UTC().Format(time.RFC3339), By: []string{strings.ToLower(x.emailOf(ctx, m.By))}, Count: 1, Met: true})
	}
	return out, nil
}

// ControlsResponse is GET /v1/spaces/NAME/controls.
type ControlsResponse struct {
	Space    string          `json:"space"`
	Controls []ControlStatus `json:"controls"`
	Hidden   int             `json:"hidden"`
	Problems []MetricProblem `json:"problems,omitempty"`
}

// Controls are space name's controls for one of its members, each one they can open with
// its status this period; the reasons for a gap only for its owner and the stewards.
func (x Stewards) Controls(ctx context.Context, s tenancy.Scope, name string) (ControlsResponse, error) {
	recs, hidden, err := x.records(ctx, s, name, RecordControl, false)
	if err != nil {
		return ControlsResponse{}, err
	}
	out := ControlsResponse{Space: name, Controls: []ControlStatus{}, Hidden: hidden}
	me := x.emailSet(ctx, s.User())
	steward := x.isSteward(ctx, s, name)
	now := x.Now()
	for _, r := range recs {
		m, problems, _ := ParseControl(r.c.Text)
		owners, err := x.holdersOf(ctx, name, m.Owner)
		if err != nil {
			return out, err
		}
		mine := steward || anyIn(owners, me)
		if len(problems) > 0 {
			if mine {
				out.Problems = append(out.Problems, MetricProblem{Cite: r.c.Cite, Title: titleOrID(r.c), Reasons: problems})
			}
			continue
		}
		st, err := x.controlStatus(ctx, r, m, now)
		if err != nil {
			return out, err
		}
		if !mine {
			st.Why = nil
		}
		out.Controls = append(out.Controls, st)
	}
	sort.Slice(out.Controls, func(i, j int) bool { return out.Controls[i].Title < out.Controls[j].Title })
	return out, nil
}

// ControlNotice is something the business tick tells or proposes about a control.
type ControlNotice struct {
	Key, Text, Space string
	To               []string // user ids
}

// ControlsDue works out, for the business tick, space name's controls at now (SB-7102):
// one missing evidence in the last 14 days of its period reminds its owner once; one that
// ended its last period missing proposes an issue, and one missing two periods running
// proposes a risk, each once.
func (x Stewards) ControlsDue(ctx context.Context, name string, now time.Time) ([]ControlNotice, error) {
	cand, err := x.candidates(ctx, []string{name}, RecordControl)
	if err != nil {
		return nil, err
	}
	var out []ControlNotice
	for _, r := range cand {
		m, problems, _ := ParseControl(r.c.Text)
		if len(problems) > 0 {
			continue
		}
		cur, err := x.controlStatus(ctx, r, m, now)
		if err != nil {
			return nil, err
		}
		_, _, end := ControlPeriod(m.Every, now)
		if cur.Status != ControlMet && end.Sub(now) <= 14*24*time.Hour {
			ids, err := x.ownerUsers(ctx, name, m.Owner)
			if err != nil {
				return nil, err
			}
			out = append(out, ControlNotice{Key: "control-" + hashOf(r.key)[:16] + "-" + cur.Period, Space: name, To: ids,
				Text: fmt.Sprintf("A control you own in %s is still missing evidence, and its period %s ends on %s.", name, cur.Period, end.AddDate(0, 0, -1).Format("2006-01-02"))})
		}
		_, start, _ := ControlPeriod(m.Every, now)
		prev, err := x.controlStatus(ctx, r, m, start.Add(-time.Hour))
		if err != nil {
			return nil, err
		}
		if prev.Status == ControlMet {
			continue
		}
		if _, err := x.ProposeIssue(ctx, name, "control:"+r.key+":"+prev.Period, "A control missed its evidence in "+prev.Period+": "+titleOrID(r.c)); err != nil {
			return nil, err
		}
		_, pstart, _ := ControlPeriod(m.Every, start.Add(-time.Hour))
		before, err := x.controlStatus(ctx, r, m, pstart.Add(-time.Hour))
		if err != nil {
			return nil, err
		}
		if before.Status != ControlMet {
			if _, err := x.ProposeRisk(ctx, name, "control:"+r.key, "A control without evidence: "+titleOrID(r.c),
				"It missed its evidence in "+before.Period+" and "+prev.Period+"."); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// ownerUsers are an owner's (role or email) active user ids, or the space's stewards'
// queue when a role is vacant ("": the caller tells the stewards).
func (x Stewards) ownerUsers(ctx context.Context, name, owner string) ([]string, error) {
	hs, err := x.holdersOf(ctx, name, owner)
	if err != nil || x.Owner == nil {
		return nil, err
	}
	var out []string
	for _, h := range hs {
		if id, ok, err := x.Owner(ctx, h); err != nil {
			return nil, fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
		} else if ok {
			out = append(out, id)
		}
	}
	return out, nil
}

// EvidencePack is the evidence for a framework over a span of time, for an auditor: each
// control that names it, its status each period and its evidence, ids, dates, people and
// counts only.
type EvidencePack struct {
	Tenant    string          `json:"tenant"`
	Framework string          `json:"framework"`
	From      string          `json:"from"`
	To        string          `json:"to"`
	Made      string          `json:"made"`
	Controls  []ControlStatus `json:"controls"`
}

// EvidenceKind is the signed document kind of an evidence pack.
const EvidenceKind = "evidence-pack"

// SignedPack is an evidence pack with its canonical SHA-256 and the cell's signature.
type SignedPack struct {
	Pack     EvidencePack `json:"pack"`
	SHA256   string       `json:"sha256"`
	SignedAt string       `json:"signed_at"`
	Sig      string       `json:"sig"`
	Key      string       `json:"key"`
}

// MaxPackPeriods is the most periods of one control a pack holds.
const MaxPackPeriods = 24

// Evidence is the pack for framework (matched case blind against a control's frameworks,
// "" for every control) over [from, to), across every space; for an admin, which the
// caller checks. Each control's periods that overlap the span are listed.
func (x Stewards) Evidence(ctx context.Context, framework string, from, to time.Time) (EvidencePack, error) {
	names, err := x.spaceNames(ctx)
	if err != nil {
		return EvidencePack{}, err
	}
	pack := EvidencePack{Tenant: x.Agent.Tenant, Framework: framework, From: from.UTC().Format("2006-01-02"), To: to.UTC().Format("2006-01-02"),
		Made: x.Now().UTC().Format(time.RFC3339), Controls: []ControlStatus{}}
	for _, name := range names {
		cand, err := x.candidates(ctx, []string{name}, RecordControl)
		if err != nil {
			return pack, err
		}
		for _, r := range cand {
			m, problems, _ := ParseControl(r.c.Text)
			if len(problems) > 0 || framework != "" && !anyFold(m.Frameworks, framework) {
				continue
			}
			for t, n := from, 0; t.Before(to) && n < MaxPackPeriods; n++ {
				st, err := x.controlStatus(ctx, r, m, t)
				if err != nil {
					return pack, err
				}
				st.Why = nil
				pack.Controls = append(pack.Controls, st)
				_, _, end := ControlPeriod(m.Every, t)
				t = end
			}
		}
	}
	return pack, nil
}

func anyFold(xs []string, x string) bool {
	for _, y := range xs {
		if strings.EqualFold(strings.TrimSpace(y), strings.TrimSpace(x)) {
			return true
		}
	}
	return false
}

// SignPack signs a pack with the cell's anchor key.
func SignPack(p EvidencePack, sg audit.Signer, now time.Time) (SignedPack, error) {
	raw, err := json.Marshal(p)
	if err != nil {
		return SignedPack{}, err
	}
	sha, err := recordSHA(raw)
	if err != nil {
		return SignedPack{}, err
	}
	at, sig, key := sg.SignDocument(EvidenceKind, sha, now)
	return SignedPack{Pack: p, SHA256: sha, SignedAt: at, Sig: sig, Key: key}, nil
}

// ErrPack is a pack that doesn't verify.
var ErrPack = errors.New("ask: the evidence pack doesn't verify")

// VerifyPack checks a signed pack's hash and signature, and its key against pinned when set.
func VerifyPack(doc []byte, pinned string) (SignedPack, error) {
	var raw struct {
		Pack     json.RawMessage `json:"pack"`
		SHA256   string          `json:"sha256"`
		SignedAt string          `json:"signed_at"`
		Sig      string          `json:"sig"`
		Key      string          `json:"key"`
	}
	if err := json.Unmarshal(doc, &raw); err != nil {
		return SignedPack{}, fmt.Errorf("%w: it isn't JSON: %v", ErrPack, err)
	}
	if sha, err := recordSHA(raw.Pack); err != nil || sha != raw.SHA256 {
		return SignedPack{}, fmt.Errorf("%w: the SHA-256 doesn't match the pack", ErrPack)
	}
	var sp SignedPack
	if err := json.Unmarshal(doc, &sp); err != nil {
		return SignedPack{}, fmt.Errorf("%w: %v", ErrPack, err)
	}
	if pinned != "" && pinned != raw.Key {
		return SignedPack{}, fmt.Errorf("%w: it was signed by %s, not the pinned key", ErrPack, raw.Key)
	}
	if !audit.VerifyDocument(EvidenceKind, sp.Pack.Tenant, raw.Key, raw.SHA256, raw.SignedAt, raw.Sig) {
		return SignedPack{}, fmt.Errorf("%w: the signature doesn't verify", ErrPack)
	}
	return sp, nil
}

// percentOf is n of all as a percent, one decimal.
func percentOf(n, all int) float64 {
	if all == 0 {
		return 0
	}
	return math.Round(1000*float64(n)/float64(all)) / 10
}
