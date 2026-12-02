package ask

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// Replies the agent sends (sb-agents(7), Replies sent under a grant; SB-8705 to SB-8707,
// LAW-47).
//
// A support-reply is the only tool whose result a customer reads. Without a customer grant it
// always waits for one tap. With one (a grant whose limits carry customer:, signed by the
// role's holder and cosigned by its decider where a decision right covers it), a reply goes
// only when CustomerReplyGoes says so: every claim cites knowledge cleared for customers or
// the customer's own ticket, the grant covers its topic and hours, its probation is over,
// no handover trigger fired, no person replied on the ticket in the last day, the head's
// level for support-reply wasn't dropped by a slip, the checker passed, and customer-facing
// replies aren't stopped. One reply in SampleEvery is sampled into its holder's queue after
// it went; two rejected in a week, or a complaint, an edit or a reopened ticket reported by
// a holder or steward, drop the level (SB-7402), which pauses the grant until its holder sets
// it again, and tell the grant's signer and decider (SB-8706).

// ToolCustomerReply is the one customer-facing write tool.
const ToolCustomerReply = "support-reply"

// Customer grant defaults.
const (
	DefaultProbationDays = 14
	DefaultSampleEvery   = 10
	SlipRejections       = 2 // rejected samples in SlipWindow
	SlipWindow           = 7 * 24 * time.Hour
	PersonReplyWindow    = 24 * time.Hour
)

// The slips a person may report (SB-8706).
const (
	SlipComplaint = "complaint"
	SlipEdited    = "edited"
	SlipRetracted = "retracted"
	SlipReopened  = "reopened"
	SlipRejected  = "samples_rejected"
)

// CustomerLimits are a customer grant's extra limits (SB-8705).
type CustomerLimits struct {
	Topics        []string `json:"topics,omitempty"` // spaces whose cleared knowledge it may cite; empty is the grant's spaces
	FromHour      int      `json:"from_hour,omitempty"`
	ToHour        int      `json:"to_hour,omitempty"` // 0 to 0 is any hour
	ProbationDays int      `json:"probation_days,omitempty"`
	SampleEvery   int      `json:"sample_every,omitempty"`
}

func (l CustomerLimits) probation() int {
	if l.ProbationDays <= 0 {
		return DefaultProbationDays
	}
	return l.ProbationDays
}

func (l CustomerLimits) every() int {
	if l.SampleEvery <= 0 {
		return DefaultSampleEvery
	}
	return l.SampleEvery
}

// inHours says whether hour (in the working zone) is within the grant's hours.
func (l CustomerLimits) inHours(hour int) bool {
	if l.FromHour == l.ToHour {
		return true
	}
	if l.FromHour < l.ToHour {
		return hour >= l.FromHour && hour < l.ToHour
	}
	return hour >= l.FromHour || hour < l.ToHour
}

// CustomerReplyFacts are what decides whether a reply goes to a customer by itself.
type CustomerReplyFacts struct {
	Killed         bool   // customer-facing replies are stopped
	Cited          bool   // it cites something
	AllCleared     bool   // every cite is cleared for customers or the customer's own
	Granted        bool   // an active customer grant covers it
	Probation      bool   // the grant is in its probation
	Trigger        string // a handover trigger fired on what the customer wrote
	PersonRecently bool   // a person replied on the ticket in the last day
	Level          int    // the head's level for support-reply
	Checked        bool   // the checker passed
	ReliedOK       bool   // what it relied on is fit (LAW-43)
}

// CustomerReplyGoes says whether a customer reply goes without a person's tap, and if not why
// (LAW-47). A reply that isn't cited or cites anything not cleared never goes at all.
func CustomerReplyGoes(f CustomerReplyFacts) (bool, string) {
	switch {
	case f.Killed:
		return false, "customer-facing replies are stopped"
	case !f.Cited || !f.AllCleared:
		return false, "a claim isn't cleared for customers (LAW-45)"
	case !f.Granted:
		return false, "no customer grant covers it"
	case f.Probation:
		return false, "probation: every reply is tapped by a person first"
	case f.Trigger != "":
		return false, "held for a person: " + f.Trigger
	case f.PersonRecently:
		return false, "a person replied on this ticket in the last day"
	case f.Level < 2:
		return false, "the grant is paused after a slip"
	case !f.Checked:
		return false, "the checker didn't pass it"
	case !f.ReliedOK:
		return false, "what it relied on isn't fit"
	}
	return true, ""
}

// customerFacts are the facts of act a under grant g (nil for none) with payload p.
func (x Stewards) customerFacts(ctx context.Context, a AgentAct, p ActPayload, g *Grant) (CustomerReplyFacts, error) {
	f := CustomerReplyFacts{Killed: x.customersKilled(), Cited: len(a.Cites) > 0, Granted: g != nil && g.Limits.Customer != nil,
		Level: a.Level, Checked: a.Checker.Pass}
	f.ReliedOK, _ = ReliedOK(a.ReliedOn)
	cleared, err := x.citesCleared(ctx, a.Cites, a.Target)
	if err != nil {
		return f, err
	}
	f.AllCleared = cleared
	if f.Granted {
		f.Probation = x.Now().UTC().Before(g.At.AddDate(0, 0, g.Limits.Customer.probation()))
	}
	f.Trigger = HandoverWhy(p.Fields["asked"], nil, false, p.Fields["warned"] == "true")
	acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return f, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	now := x.Now().UTC()
	for _, o := range acts {
		if o.ID != a.ID && o.Tool == ToolCustomerReply && o.Target == a.Target && o.State == ActRan && o.Grant == "" && now.Sub(o.RanAt) < PersonReplyWindow {
			f.PersonRecently = true // a reply a person tapped
		}
	}
	return f, nil
}

// citesCleared says whether every cite is a document cleared for customers, the ticket the
// reply answers (file: passages of it) or one of target's own threads.
func (x Stewards) citesCleared(ctx context.Context, cites []string, target string) (bool, error) {
	if len(cites) == 0 {
		return false, nil
	}
	var keys []string
	for _, c := range cites {
		keys = append(keys, docKey(c))
	}
	ok, err := x.Agent.clearedForKeys(ctx, keys, []string{target})
	if err != nil {
		return false, err
	}
	for _, c := range cites {
		if !ok(c) {
			return false, nil
		}
	}
	return true, nil
}

// ReplySample is a sent customer reply its holder checks after it went (SB-8705).
type ReplySample struct {
	Act     string     `json:"act"`
	Grant   string     `json:"grant"`
	Target  string     `json:"target"`
	Text    string     `json:"text"`
	Cites   []string   `json:"cites"`
	OK      *bool      `json:"ok,omitempty"`
	Decided *time.Time `json:"decided,omitempty"`
}

// customerTopic says whether g's customer topics cover the space the reply's cites are in.
func customerTopic(g Grant, p ActPayload) bool {
	l := g.Limits.Customer
	topics := l.Topics
	if len(topics) == 0 {
		topics = g.Spaces
	}
	return contains(topics, p.Fields["topic"])
}

// ReplyToCustomer proposes a customer reply for a head's work item w from its customer draft
// sq on ticket (SB-8705): only when a customer grant for the head exists; the act then goes
// by itself only as CustomerReplyGoes says, else waits for its person's tap.
func (x Stewards) ReplyToCustomer(ctx context.Context, w WorkItem, sq StewardQuestion, ticket string) (*AgentAct, error) {
	if x.Work == nil || sq.Thread == nil || !sq.Thread.Customer || sq.Thread.NothingCleared {
		return nil, nil
	}
	gs, err := x.Work.Grants(ctx, x.Agent.Tenant)
	if err != nil {
		return nil, fmt.Errorf("%w: grants: %v", ErrUnavailable, err)
	}
	now := x.Now().UTC()
	has := false
	for _, g := range gs {
		if g.Action == ToolCustomerReply && g.Limits.Customer != nil && g.Role == w.Role && g.Space == w.Space && g.Active(now) {
			has = true
		}
	}
	if !has {
		return nil, nil
	}
	text, _, _ := strings.Cut(sq.Thread.Text, InternalHeading)
	text = strings.TrimSpace(text)
	var cites []string
	for _, c := range sq.Thread.Sources {
		if ok, err := x.citesCleared(ctx, []string{c}, ticket); err != nil {
			return nil, err
		} else if ok {
			cites = append(cites, c)
		}
	}
	if text == "" || len(cites) == 0 {
		return nil, nil
	}
	payload, _ := json.Marshal(ActPayload{Text: text, Fields: map[string]string{"topic": w.Space, "asked": sq.Question}})
	a, err := x.ProposeAct(ctx, w, ToolCustomerReply, ticket, payload, cites, "")
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// sampleReply keeps one in SampleEvery replies sent under customer grant g for its holder
// to check (SB-8705).
func (x Stewards) sampleReply(ctx context.Context, a AgentAct) error {
	if a.Tool != ToolCustomerReply || a.Grant == "" || a.State != ActRan {
		return nil
	}
	g, found, err := x.Work.GetGrant(ctx, x.Agent.Tenant, a.Grant)
	if err != nil || !found || g.Limits.Customer == nil {
		return err
	}
	acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	n := 0
	for _, o := range acts {
		if o.Grant == g.ID && o.State == ActRan && o.Tool == ToolCustomerReply {
			n++
		}
	}
	if n == 0 || n%g.Limits.Customer.every() != 0 {
		return nil
	}
	var p ActPayload
	_ = json.Unmarshal(a.Payload, &p)
	now := x.Now().UTC()
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: g.SignedBy, Question: "Check a reply sent to a customer on " + a.Target,
		Space: SpaceKey(a.Space), At: now, Role: &RoleRef{Name: a.Role},
		Sample: &ReplySample{Act: a.ID, Grant: g.ID, Target: a.Target, Text: p.Text, Cites: append([]string{}, a.Cites...)}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: "agent:" + a.Head, Kind: "access", Subject: sq.ID, State: "reply_sampled",
		Reason: "sample of " + a.ID, Space: auditSpace(SpaceKey(a.Space))}); err != nil {
		return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return x.Store.PutStewardQuestion(ctx, sq)
}

// SampleDecision is POST /v1/spaces/NAME/customers/samples/ID.
type SampleDecision struct {
	OK     bool   `json:"ok"`
	Reason string `json:"reason,omitempty"`
}

// DecideSample is the grant's signer, or a steward, checking a sampled reply; the second
// rejection in a week is a slip (SB-8706).
func (x Stewards) DecideSample(ctx context.Context, s tenancy.Scope, name, id string, d SampleDecision) (ReplySample, error) {
	q, ok, err := x.Store.GetStewardQuestion(ctx, x.Agent.Tenant, id)
	if err != nil {
		return ReplySample{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if !ok || q.Sample == nil || q.Space != SpaceKey(name) {
		return ReplySample{}, ErrNotFound
	}
	if q.Asker != s.User() && !x.isSteward(ctx, s, name) {
		return ReplySample{}, fmt.Errorf("%w: only the grant's signer or a steward checks it", ErrNotSteward)
	}
	if q.Sample.OK != nil {
		return ReplySample{}, fmt.Errorf("%w: it was checked already", ErrInvalid)
	}
	now := x.Now().UTC()
	u, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(u *StewardQuestion) error {
		okv := d.OK
		u.Sample.OK, u.Sample.Decided = &okv, &now
		u.Reply = &StewardReply{By: s.User(), Text: map[bool]string{true: "fine", false: "rejected: " + firstLine(d.Reason)}[d.OK], Cites: []string{}, At: now}
		return nil
	})
	if err != nil {
		return ReplySample{}, err
	}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "approval", Subject: id, State: map[bool]string{true: "sample_ok", false: "sample_rejected"}[d.OK],
		Space: auditSpace(SpaceKey(name))}); err != nil {
		return ReplySample{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if !d.OK {
		qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
		if err != nil {
			return ReplySample{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		rejected := 0
		for _, o := range qs {
			if o.Sample != nil && o.Sample.Grant == u.Sample.Grant && o.Sample.OK != nil && !*o.Sample.OK && o.Sample.Decided != nil && now.Sub(*o.Sample.Decided) < SlipWindow {
				rejected++
			}
		}
		if rejected >= SlipRejections {
			if err := x.customerSlip(ctx, u.Sample.Grant, SlipRejected, s.User()); err != nil {
				return ReplySample{}, err
			}
		}
	}
	return *u.Sample, nil
}

// SlipReport is POST /v1/spaces/NAME/customers/slips: a person reporting a slip of a grant.
type SlipReport struct {
	Grant string `json:"grant"`
	Kind  string `json:"kind"` // complaint, edited, retracted or reopened
	Note  string `json:"note,omitempty"`
}

// ReportSlip is a holder or steward of the grant's space reporting a slip (SB-8706).
func (x Stewards) ReportSlip(ctx context.Context, s tenancy.Scope, name string, r SlipReport) error {
	switch r.Kind {
	case SlipComplaint, SlipEdited, SlipRetracted, SlipReopened:
	default:
		return fmt.Errorf("%w: kind is complaint, edited, retracted or reopened", ErrInvalid)
	}
	g, found, err := x.Work.GetGrant(ctx, x.Agent.Tenant, r.Grant)
	if err != nil {
		return fmt.Errorf("%w: grants: %v", ErrUnavailable, err)
	}
	if !found || g.Limits.Customer == nil || g.Space != name {
		return ErrNotFound
	}
	if g.SignedBy != s.User() && !x.isSteward(ctx, s, name) {
		return fmt.Errorf("%w: only the grant's signer or a steward reports a slip", ErrNotSteward)
	}
	return x.customerSlip(ctx, g.ID, r.Kind, s.User())
}

// customerSlip pauses customer grant id: the head's level for support-reply drops to 0, and
// its signer and decider are told with the evidence (SB-8706).
func (x Stewards) customerSlip(ctx context.Context, id, kind, by string) error {
	g, found, err := x.Work.GetGrant(ctx, x.Agent.Tenant, id)
	if err != nil || !found {
		return err
	}
	if err := x.dropLevel(ctx, g.Space, g.Head, ToolCustomerReply, "customer reply slip: "+kind); err != nil {
		return err
	}
	now := x.Now().UTC()
	to := []string{g.SignedBy}
	if g.CosignedBy != "" && g.CosignedBy != g.SignedBy {
		to = append(to, g.CosignedBy)
	}
	for _, u := range to {
		sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: u, Space: SpaceKey(g.Space), At: now,
			Question: "Customer replies under grant " + g.ID + " are paused after a slip (" + kind + "). Set the level again to resume."}
		if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
			return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
	}
	_, err = x.Audit.Write(ctx, audit.Event{Actor: by, Kind: "approval", Subject: g.ID, State: "customer_slip", Reason: kind, Space: auditSpace(SpaceKey(g.Space))})
	return err
}

// HelpTally is one count of the help page (SB-8707): a month, space, topic and outcome.
type HelpTally struct {
	Month   string  `json:"month"` // YYYY-MM
	Space   string  `json:"space"`
	Topic   string  `json:"topic"`
	Outcome string  `json:"outcome"`
	N       int     `json:"n"`
	USD     float64 `json:"usd"`
}

// ServedView is how customers are served in a space this month (SB-8707): counts only, by
// topic and outcome; no customer and no person.
type ServedView struct {
	Space    string         `json:"space"`
	Month    string         `json:"month"`
	Answered int            `json:"answered"`
	Nothing  int            `json:"nothing_cleared"`
	Handed   map[string]int `json:"handed_over"` // by why
	Topics   []TopicCount   `json:"topics"`
	Sent     int            `json:"sent"`
	Held     int            `json:"held"`
	Sampled  int            `json:"sampled"`
	Rejected int            `json:"rejected"`
	// FirstAnswerHours is the median hours from a handover to a person's reply.
	FirstAnswerHours float64 `json:"first_answer_hours"`
	Paused           int     `json:"paused"`
	Method           string  `json:"method"`
}

// TopicCount is one topic's answers.
type TopicCount struct {
	Topic string `json:"topic"`
	N     int    `json:"n"`
}

// ServedMethod says how the served view is counted.
const ServedMethod = "Counted by code: the help page's answers, nothing-cleared and handovers by outcome and topic; the support agent's replies sent, held for a tap, sampled and rejected; the median hours from a handover to a person's reply. No question text, customer or person is kept or shown."

// Served is space name's served view for its members (SB-8707).
func (x Stewards) Served(ctx context.Context, s tenancy.Scope, name string) (ServedView, error) {
	if err := x.member(ctx, s, name); err != nil {
		return ServedView{}, err
	}
	now := x.Now().UTC()
	month := now.Format("2006-01")
	v := ServedView{Space: name, Month: month, Handed: map[string]int{}, Topics: []TopicCount{}, Method: ServedMethod}
	if x.HelpCounts != nil {
		ts, err := x.HelpCounts(month)
		if err != nil {
			return ServedView{}, fmt.Errorf("%w: help counts: %v", ErrUnavailable, err)
		}
		topics := map[string]int{}
		for _, t := range ts {
			if t.Space != name {
				continue
			}
			switch {
			case t.Outcome == HelpAnswered:
				v.Answered += t.N
				if t.Topic != "" {
					topics[t.Topic] += t.N
				}
			case t.Outcome == HelpNothing:
				v.Nothing += t.N
			case t.Outcome == HelpPaused:
				v.Paused += t.N
			case strings.HasPrefix(t.Outcome, HelpHanded+":"):
				v.Handed[strings.TrimPrefix(t.Outcome, HelpHanded+":")] += t.N
			}
		}
		for t, n := range topics {
			v.Topics = append(v.Topics, TopicCount{Topic: t, N: n})
		}
		sort.Slice(v.Topics, func(i, j int) bool {
			if v.Topics[i].N != v.Topics[j].N {
				return v.Topics[i].N > v.Topics[j].N
			}
			return v.Topics[i].Topic < v.Topics[j].Topic
		})
	}
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	if x.Work != nil {
		acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
		if err != nil {
			return ServedView{}, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
		}
		for _, a := range acts {
			if a.Tool != ToolCustomerReply || a.Space != name || a.At.Before(from) {
				continue
			}
			switch {
			case a.State == ActRan && a.Grant != "":
				v.Sent++
			case a.State == ActProposed:
				v.Held++
			}
		}
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return ServedView{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	var waits []float64
	for _, q := range qs {
		if q.At.Before(from) {
			continue
		}
		if q.Sample != nil {
			v.Sampled++
			if q.Sample.OK != nil && !*q.Sample.OK {
				v.Rejected++
			}
		}
		if q.Help != nil && q.Reply != nil {
			waits = append(waits, q.Reply.At.Sub(q.At).Hours())
		}
	}
	if len(waits) > 0 {
		sort.Float64s(waits)
		v.FirstAnswerHours = waits[len(waits)/2]
	}
	return v, nil
}
