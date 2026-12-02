package ask

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/second-brain/internal/core/answer"
	"example.com/second-brain/internal/core/approvals"
	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ingest"
	"example.com/second-brain/internal/core/policy"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/retrieve"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/core/toolbus"
)

// Questions to the stewards (sb-ask(3); SB-1704) and replies published as notes (SB-1705).
const (
	MaxReply       = 4000
	MaxReplyCites  = 10
	MaxNoteReaders = 500
	MaxNoteTitle   = 200
	// NoteTool is the tool a steward's publish calls on the folder connector.
	NoteTool = "note-publish"
)

// Askable are the notices after which a question may go to the stewards.
var Askable = map[string]bool{NoticeNoSources: true, NoticeNoAccess: true, NoticeMostUncited: true}

// StewardReply is a steward's answer: their own text and the cites they added.
type StewardReply struct {
	By    string    `json:"by"`
	Text  string    `json:"text"`
	Cites []string  `json:"cites"`
	At    time.Time `json:"at"`
	Note  string    `json:"note,omitempty"` // the note's receipt, once published (SB-1705)
	// NoteTitle is the note's title, so it can be republished to fewer readers (SB-2004).
	NoteTitle string `json:"note_title,omitempty"`
	// NoteAt is when it was first published as a note, so the asker is told once (SB-2102).
	NoteAt time.Time `json:"note_at,omitzero"`
	// NoteQuestion is whether the steward kept the question's text in the note (SB-3401).
	NoteQuestion bool `json:"note_question,omitempty"`
}

// StewardQuestion is one question sent to the people who know.
type StewardQuestion struct {
	ID       string        `json:"id"`
	Tenant   string        `json:"tenant"`
	Asker    string        `json:"asker"`
	Question string        `json:"question"`
	Space    string        `json:"space"` // spc_NAME or company
	Trace    string        `json:"trace"`
	At       time.Time     `json:"at"`
	Reply    *StewardReply `json:"reply,omitempty"`
	// Claim is a steward's "I'll answer this" (SB-2502); a reply ends it.
	Claim *StewardClaim `json:"claim,omitempty"`
	// FromSpace is the space it was sent from when that space had no active steward, so
	// it went to the company queue (SB-3102), by name.
	FromSpace string `json:"from_space,omitempty"`
	// Like is the question of the same queue it looks like when it was sent (SB-3402).
	Like string `json:"like,omitempty"`
	// Also is company when the company-wide answerers see it too, because it waited
	// Waited working days in its space (SB-3404).
	Also   string `json:"also,omitempty"`
	Waited int    `json:"waited,omitempty"`
	// Up are the queues above its own it has reached, in order, by space key: a team's
	// department's, then company (SB-3904). It stays in each one it reached.
	Up []string `json:"up,omitempty"`
	// Report marks a report of the answer Trace by its asker (SB-3606).
	Report *AnswerReport `json:"report,omitempty"`
	// Thread marks a chat thread saved to the stewards (SB-3703).
	Thread *SavedThread `json:"thread,omitempty"`
	// Draft marks a draft a steward started from a found-nothing term (SB-3705).
	Draft *NoteDraft `json:"draft,omitempty"`
	// Request marks a request to a department, with its category and due date (SB-4104).
	Request *RequestMeta `json:"request,omitempty"`
	// Shared are the cites its sender shared with a request (SB-4502).
	Shared []SharedCite `json:"shared,omitempty"`
	// Waiting is a request waiting on another space (SB-4504).
	Waiting *Wait `json:"waiting,omitempty"`
	// FirstClaim is when a steward first claimed it, which a reply doesn't end (SB-4507).
	FirstClaim time.Time `json:"first_claim,omitzero"`
	// Rhythm marks a step a rhythm offered (SB-4801), and Project a project's request to add
	// a member or a lesson to publish (SB-4803, SB-4804).
	Rhythm  *RhythmRef  `json:"rhythm,omitempty"`
	Project *ProjectRef `json:"project,omitempty"`
	// Issue marks an item on the team's issues list (SB-6605).
	Issue *IssueMeta `json:"issue,omitempty"`
	// Role marks a question sent to a role of its space (SB-6702), Handover a role that
	// changed hands (SB-6705) and Offer a scheduled procedure's run to start (SB-6704).
	Role     *RoleRef      `json:"role,omitempty"`
	Handover *RoleHandover `json:"handover,omitempty"`
	Offer    *RunOffer     `json:"offer,omitempty"`
	// Dates marks a contract's dates read for its owner to confirm (SB-6801).
	Dates *ContractDates `json:"dates,omitempty"`
	// Proposal marks a proposal in its space's queue, and a person's part in one (input,
	// decide, answer), a decision to look at again or one to know, in their own (SB-7002 to
	// SB-7005).
	Proposal *ProposalMeta `json:"proposal,omitempty"`
	// Capture is the questions put to a holder leaving a role (SB-8206).
	Capture *Capture `json:"capture,omitempty"`
	// HandoverAsk is a new holder's request for this person's handover brief (SB-8407).
	HandoverAsk *HandoverAsk `json:"handover_ask,omitempty"`
	// Commitment is a promise to a customer found in a document (SB-8501), with its role.
	Commitment *Commitment `json:"commitment,omitempty"`
	// Drill is a kept drill or a drill's run, its one record (SB-8601, LAW-46).
	Drill *DrillMeta `json:"drill,omitempty"`
	// Rule marks a company rule's notice to its owner that it blocked an agent's output
	// (SB-7201); StandIn asks a role's holder to let its head work as them (SB-7203).
	Rule    *RuleBlock  `json:"rule,omitempty"`
	StandIn *StandInAsk `json:"stand_in,omitempty"`
	// Correction marks a change a person's correction proposed (SB-7406).
	Correction *CorrectionMeta `json:"correction,omitempty"`
	// CustomerLink is a signed link given to a customer (SB-8702), Help a customer's
	// conversation handed to a person (SB-8703), and Sample a sent customer reply checked
	// after it went (SB-8705).
	CustomerLink *CustomerLink `json:"customer_link,omitempty"`
	Help         *HelpHandoff  `json:"help,omitempty"`
	Sample       *ReplySample  `json:"sample,omitempty"`
	// Close is a month's close marks (SB-8802), Spend a spend request and its decision
	// (SB-8805), and BillFlag a bill code flagged before it's approved (SB-8806).
	Close    *CloseMarks `json:"close,omitempty"`
	Spend    *SpendAsk   `json:"spend,omitempty"`
	BillFlag *BillFlag   `json:"bill_flag,omitempty"`
	// PeopleChange is a change in the HR system proposed to the stewards (SB-8901).
	PeopleChange *PeopleChange `json:"people_change,omitempty"`
}

// StewardStore keeps questions to stewards, under retention, by asker and by space.
type StewardStore interface {
	PutStewardQuestion(ctx context.Context, q StewardQuestion) error
	GetStewardQuestion(ctx context.Context, tenant, id string) (StewardQuestion, bool, error)
	StewardQuestionsOf(ctx context.Context, tenant, asker string) ([]StewardQuestion, error)
	StewardQueue(ctx context.Context, tenant, space string) ([]StewardQuestion, error)
	UpdateStewardQuestion(ctx context.Context, tenant, id string, f func(*StewardQuestion) error) (StewardQuestion, error)
	StewardQuestionsBetween(ctx context.Context, tenant string, from, to time.Time) ([]StewardQuestion, error)
}

// NoteBus is the tool bus as notes use it.
type NoteBus interface {
	Invoke(ctx context.Context, s tenancy.Scope, c toolbus.Call) (approvals.Action, error)
}

// SpaceFacts are who answers a space's questions (its stewards, or questions_to for
// company) and its label; ok is false when nobody does.
type SpaceFacts func(space string) (stewards []string, label string, ok bool)

// Stewards is the questions-to-stewards service for one cell.
type Stewards struct {
	// Work keeps heads' work items and stand-ins (SB-7203, SB-7204), and ProcedureGate says
	// whether an agent run of a procedure at a version may start (SB-7207); nil keeps none
	// and starts none.
	Work          WorkStore
	ProcedureGate func(ctx context.Context, doc string, version int) error
	// Acts is the tool bus every agent's act and undo runs through, approved by its own
	// person (SB-7401, SB-7403, SB-7405); nil runs none.
	Acts ActBus
	// Shadows keep shadow runs, and FirstRing is whether this cell is in the first ring, on
	// the testing channel (SB-4704). Either nil runs no shadow.
	Shadows   ShadowStore
	FirstRing func() bool
	Agent     Agent
	Store     StewardStore
	Audit     Auditor
	Policy    policy.Kernel
	Facts     SpaceFacts
	NewID     func(prefix string) string
	Now       func() time.Time
	// Notes (SB-1705): the bus with note-publish, and the emails of a space's members now
	// (every active user for company). A nil Bus is a cell without notes.
	Bus     NoteBus
	Readers func(ctx context.Context, space string) ([]string, error)
	// Gone says whether an owner's email is no active user in the directory now (SB-2201).
	// nil is a cell that can't tell: its review list names no document for its owner.
	Gone func(ctx context.Context, email string) (bool, error)
	// Evals keeps the tenant's eval cases, and Feedback finds the report one is made from
	// (SB-2204); nil keeps none.
	Evals    EvalStore
	Feedback FeedbackReader
	// Marks keeps review marks, Claimant says whether a claim's holder is a steward now, and
	// Replies keeps reply templates (SB-2501 to SB-2503); nil keeps or shows none.
	Marks    MarkStore
	Claimant Claimant
	Replies  TemplateStore
	// Suggested keeps each space's suggested questions (SB-3307); nil keeps none.
	Suggested SuggestedStore
	// StartItems is a space's start_here list by name, and Members the emails of its active
	// members now (SB-2907); nil checks no start_here items.
	StartItems func(name string) []string
	Members    func(ctx context.Context, space string) ([]string, error)
	// Policies keeps policies to read and reads (SB-4103), and ScopeOf is the one active
	// user with an email as a scope now, to check what a member can open; nil keeps none.
	Policies PolicyStore
	ScopeOf  func(ctx context.Context, email string) (tenancy.Scope, bool, error)
	// Unstewarded says whether a space (spc_NAME) has no active steward now (none), and
	// whether the directory could tell (known) (SB-3102); nil never reroutes.
	Unstewarded func(ctx context.Context, space string) (none, known bool, err error)
	// Caretakers keeps documents' caretakers (SB-3405); nil keeps none.
	Caretakers CaretakerStore
	// Zone is the working week's time zone (SB-3404); nil is UTC.
	Zone *time.Location
	// Help is sb-cell(5) help (SB-8701), HelpKey the key customer links are signed with
	// (SB-8702), HelpRate the help page's limits, HelpCount counts its outcomes (SB-8707)
	// and CustomersKilled says customer-facing answers and replies are stopped (SB-8706).
	// A nil Help is a cell with no help page.
	Help            func() HelpConfig
	HelpKey         func() ([]byte, error)
	HelpRate        *Rate
	HelpCount       func(space, topic, outcome string, usd float64, at time.Time)
	HelpCounts      func(month string) ([]HelpTally, error)
	CustomersKilled func() bool
	// Finance is a space's sb-space(5) finance fields (SB-8802 to SB-8807); nil is the defaults.
	Finance func(name string) FinanceSettings
	// People keeps the HR facts last seen (SB-8901); nil reads no HR changes.
	PeopleSeen PeopleSeen
	// PauseAgent pauses an agent in the named spaces, as s, with a reason (SB-7704); nil can't.
	PauseAgent func(ctx context.Context, s tenancy.Scope, agent string, spaces []string, reason string) error
	// CRMFields are the CRM fields a space's agents may update, and DraftsFolder where they
	// write new documents (SB-7603, SB-7605); nil allows none.
	CRMFields    func(name string) []string
	DraftsFolder func(name string) string
	// ChannelSpace is the space a chat channel belongs to in the manifest (SB-7601); nil
	// places every channel in the act's own space.
	ChannelSpace func(channel string) (string, bool)
	// MaxWorking is how many items each agent of a space works at once, 0 for the default
	// (SB-7507); nil is the default everywhere.
	MaxWorking func(name string) int
	// Consult says whether a space's agents may ask other departments (sb-space(5) consult,
	// SB-7906); nil lets them.
	Consult func(name string) bool
	// Standup says whether a space's head gets a daily stand-up (sb-space(5) standup,
	// SB-8301); nil drafts none.
	Standup func(name string) bool
	// Away says whether a person's calendar shows them out of office at a moment (SB-8004);
	// nil reads no calendar.
	Away func(ctx context.Context, email string, at time.Time) (bool, error)
	// HandoverBrief writes person's handover brief as s (SB-1707), for a successor whom the
	// last holder agreed to brief (SB-8407); nil writes none.
	HandoverBrief func(ctx context.Context, s tenancy.Scope, person string) (HandoverResponse, error)
	// RenewalDays is a space's renewal_days (SB-8504); nil or 0 is 90.
	RenewalDays func(name string) int
	// Drills says whether a space drills each quarter (sb-space(5) drills, SB-8606); nil is yes.
	DrillsOn func(name string) bool
	// Children are a department's team spaces, by name (SB-3905); nil is a flat cell.
	Children func(name string) []string
	// ReviewAfter is a space's review_after_days, for its row in a roll-up; nil uses the
	// department's.
	ReviewAfter func(name string) int
	// Parent is a space's department by name, "" for none, and StewardPeople the active
	// people in a space's steward groups now (SB-3906); nil names none.
	Parent        func(name string) string
	StewardPeople func(ctx context.Context, space string) ([]answer.Person, error)
	// Owner is the one active user with an email, ok false for none or several (SB-3706);
	// nil asks no owner.
	Owner func(ctx context.Context, email string) (id string, ok bool, err error)
	// Requests are space name's request categories and due days, ok false for none (SB-4104).
	Requests func(name string) (categories []string, dueDays int, ok bool)
	// BudgetShare is the share of a space's budget its branch spent this month, ok false for
	// a space with none (SB-4503); nil shows no budgets.
	BudgetShare func(ctx context.Context, name string) (share float64, ok bool, err error)
	// ActionsOf are a transcript's action items as a scope reads them (SB-4203); nil reads
	// none.
	ActionsOf func(ctx context.Context, s tenancy.Scope, doc string) ([]DraftAction, error)
	// Actions keeps confirmed action items, for their waits (SB-4504); nil reads none.
	Actions ActionStore
	// Rescope is user as a scope in space now, with their branch scopes for a branch draft,
	// for a redraft (SB-4602); nil redrafts nothing.
	Rescope func(ctx context.Context, user, space string, branch bool) (context.Context, tenancy.Scope, error)
	// Saved are the saved questions, for shared routines (SB-4603); nil shares none.
	Saved SharedStore
	// Done keeps when obligations were last done (SB-6802), and Accounting is the QuickBooks
	// connector's kind for vendors' spend (SB-6803); nil and "" keep and read none.
	Done       DoneStore
	Accounting string
	// AgendaSkill is the instruction of space name's team-meeting skill, "" for none, which
	// renames and reorders its agenda's sections (SB-6902); nil keeps the usual ones.
	AgendaSkill func(name string) string
	// Asks are the traces the brain's own measure found_nothing counts (SB-6902); nil counts
	// none.
	Asks ReviewSource
	// ProjectsIn are a space's projects, for the targets of its plan they support (SB-6904);
	// nil lists none.
	ProjectsIn func(ctx context.Context, name string) ([]Project, error)
	// Health keeps each space's health check counts, and HealthOn says whether a space runs
	// one (SB-7007); nil runs none.
	Health   HealthStore
	HealthOn func(name string) bool
	// AccessReviews are the cell's people reviews, for a control's evidence (SB-7101); nil
	// has none.
	AccessReviews func(ctx context.Context) ([]AccessReviewFact, error)
	// MeetingOf is a space's meeting day, "" for none, for its setup (SB-7106).
	MeetingOf func(name string) string
}

// ErrNotSteward is a caller who isn't a steward of the space (EPERM).
var ErrNotSteward = errors.New("ask: EPERM not a steward of this space")

// ReplyView is a reply as the asker sees it: cites checked live for them, the rest counted.
type ReplyView struct {
	Text    string    `json:"text"`
	At      time.Time `json:"at"`
	Cites   []Result  `json:"cites"`
	Dropped int       `json:"dropped"`
	Note    bool      `json:"note"`
}

// AskerItem is one of the asker's own questions.
type AskerItem struct {
	ID       string     `json:"id"`
	Question string     `json:"question"`
	Space    string     `json:"space"`
	At       time.Time  `json:"at"`
	State    string     `json:"state"` // open or answered
	Reply    *ReplyView `json:"reply,omitempty"`
	// Request is a request's category and due date (SB-4104).
	Request *RequestMeta `json:"request,omitempty"`
}

// StewardItem is a question as stewards see it: never who asked.
type StewardItem struct {
	// HandoverAsk is a new holder asking for this person's handover brief (SB-8407).
	HandoverAsk *HandoverAsk  `json:"handover_ask,omitempty"`
	ID          string        `json:"id"`
	Question    string        `json:"question"`
	At          time.Time     `json:"at"`
	State       string        `json:"state"`
	Reply       *StewardReply `json:"reply,omitempty"`
	Claim       *ClaimView    `json:"claim,omitempty"`
	// FromSpace is the space with no active steward it came from (SB-3102), or the space
	// that left it open Waited working days (SB-3404).
	FromSpace string `json:"from_space,omitempty"`
	Waited    int    `json:"waited,omitempty"`
	// Like is the question of the queue it looks like (SB-3402), and Overdue an open
	// question OverdueAfter working days old (SB-3404).
	Like    string `json:"like,omitempty"`
	Overdue bool   `json:"overdue,omitempty"`
	// Report is a reported answer as the steward may see it (SB-3606): it names its asker.
	Report *ReportView `json:"report,omitempty"`
	// Thread is a saved chat thread (SB-3703): it names who saved it.
	Thread *ThreadView `json:"thread,omitempty"`
	Draft  *NoteDraft  `json:"draft,omitempty"`
	// Request is a request's category and due date (SB-4104); it is overdue past Due.
	Request *RequestMeta `json:"request,omitempty"`
	// Shared are the request's shared cites the steward can open now, and SharedHidden how
	// many they can't (SB-4502).
	Shared       []SharedCite `json:"shared,omitempty"`
	SharedHidden int          `json:"shared_hidden,omitempty"`
	// Waiting is a request's wait on another space (SB-4504).
	Waiting *Wait `json:"waiting,omitempty"`
	// Rhythm and Project mark a rhythm's step and a project's request (SB-4801, SB-4803).
	Rhythm  *RhythmRef  `json:"rhythm,omitempty"`
	Project *ProjectRef `json:"project,omitempty"`
	// Issue marks an issue (SB-6605); Role, Handover and Offer as on the question (SB-6702,
	// SB-6704, SB-6705).
	Issue    *IssueMeta     `json:"issue,omitempty"`
	Role     *RoleRef       `json:"role,omitempty"`
	Handover *RoleHandover  `json:"handover,omitempty"`
	Offer    *RunOffer      `json:"offer,omitempty"`
	Dates    *ContractDates `json:"dates,omitempty"`
	Proposal *ProposalMeta  `json:"proposal,omitempty"`
}

// SpaceKey is a space name as a record's space: spc_NAME, or company.
func SpaceKey(name string) string {
	if name == "company" || IsPerson(name) {
		return name
	}
	return "spc_" + name
}

func hashOf(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func auditSpace(space string) string {
	if space == "company" || IsPerson(space) {
		return ""
	}
	return space
}

// Send sends the asker's question to the people who answer the space it was asked in.
// trace must be the asker's own answer there, one nothing answered.
func (x Stewards) Send(ctx context.Context, s tenancy.Scope, text, trace string) (StewardQuestion, error) {
	q, err := question(s, x.Agent.Tenant, text)
	if err != nil {
		return StewardQuestion{}, err
	}
	t, err := x.Agent.Trace(ctx, s, trace)
	if err != nil || t.User != s.User() || t.Space != s.Space() || t.Response.Agent == AgentSearch || t.Response.Agent == AgentLimited ||
		t.Response.Notice == nil || !Askable[*t.Response.Notice] {
		return StewardQuestion{}, fmt.Errorf("%w: send a question from your own answer that nothing answered, in the same space", ErrInvalid)
	}
	if _, _, ok := x.Facts(s.Space()); !ok {
		return StewardQuestion{}, fmt.Errorf("%w: nobody answers questions sent from here", ErrInvalid)
	}
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: q, Space: s.Space(), Trace: trace, At: x.Now().UTC()}
	if sq.Space != "company" && x.Unstewarded != nil {
		// Only a definite "nobody" reroutes: an unknown directory keeps it in the space,
		// which never widens who reads it on a guess (LAW-03).
		if none, known, err := x.Unstewarded(ctx, sq.Space); err == nil && known && none {
			if _, _, ok := x.Facts("company"); ok {
				sq.FromSpace, sq.Space = strings.TrimPrefix(sq.Space, "spc_"), "company"
			}
		}
	}
	sq.Like = x.repeat(ctx, sq)
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: sq.ID, State: "asked",
		PayloadSHA256: hashOf(q), Reason: "question to stewards", Space: auditSpace(sq.Space)}); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	return sq, nil
}

// Mine lists the asker's own questions, with each reply's cites checked live for them.
func (x Stewards) Mine(ctx context.Context, s tenancy.Scope) ([]AskerItem, error) {
	if err := s.Check(); err != nil || s.Tenant() != x.Agent.Tenant {
		return nil, fmt.Errorf("%w: no valid scope for this cell", ErrInvalid)
	}
	qs, err := x.Store.StewardQuestionsOf(ctx, x.Agent.Tenant, s.User())
	if err != nil {
		return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	out := []AskerItem{}
	for _, q := range qs {
		it := AskerItem{ID: q.ID, Question: q.Question, Space: q.Space, At: q.At, State: "open", Request: q.Request}
		if q.Reply != nil {
			it.State = "answered"
			cites, dropped, err := x.Agent.CheckCites(ctx, s, q.Reply.Cites)
			if err != nil {
				return nil, err
			}
			it.Reply = &ReplyView{Text: q.Reply.Text, At: q.Reply.At, Cites: cites, Dropped: dropped, Note: q.Reply.Note != ""}
		}
		out = append(out, it)
	}
	return out, nil
}

// steward decides, now, whether s answers questions for space name (or company).
func (x Stewards) steward(ctx context.Context, s tenancy.Scope, name string) ([]string, string, error) {
	if err := s.Check(); err != nil || s.Tenant() != x.Agent.Tenant {
		return nil, "", ErrNotSteward
	}
	key := SpaceKey(name)
	if IsPerson(key) { // one person's own queue (SB-3706): theirs alone
		if key != PersonKey(s.User()) {
			return nil, "", ErrNotSteward
		}
		return []string{"user:" + s.User()}, "", nil
	}
	stewards, label, ok := x.Facts(key)
	if !ok {
		return nil, "", ErrNotSteward
	}
	var groups []string
	for _, g := range s.Groups() {
		groups = append(groups, "group:"+g)
	}
	dec := x.Policy.Authorise(ctx, s, "answer_questions", policy.Entity{Type: "SpaceConfig", ID: name, Tenant: x.Agent.Tenant,
		Attrs: map[string]any{"stewards": stewards}}, map[string]any{"groups": groups})
	if dec.Decision != policy.Allow {
		return nil, "", ErrNotSteward
	}
	return stewards, label, nil
}

// Queue is the space's questions for its stewards: open ones first, then newest.
func (x Stewards) Queue(ctx context.Context, s tenancy.Scope, name string) ([]StewardItem, error) {
	stewards, _, err := x.steward(ctx, s, name)
	if err != nil {
		return nil, err
	}
	qs, err := x.queue(ctx, name)
	if err != nil {
		return nil, err
	}
	out := []StewardItem{}
	now := x.Now().UTC()
	for _, q := range qs {
		if q.Thread != nil && q.Thread.Discarded {
			continue
		}
		it := StewardItem{ID: q.ID, Question: q.Question, At: q.At, State: "open", Reply: q.Reply, FromSpace: q.FromSpace, Like: partner(q, qs), Waiting: q.Waiting}
		if q.Thread != nil {
			it.Thread = &ThreadView{By: q.Asker, Link: q.Thread.Link, Text: q.Thread.Text, Agent: q.Thread.Agent, Kind: q.Thread.Kind, Actions: q.Thread.Actions, Supersede: q.Thread.Supersede,
				Versions: q.Thread.Versions, Rounds: q.Thread.Rounds, Diff: threadDiff(q.Thread), Mark: draftMark(q.Thread), Lender: q.Thread.Lender, Front: q.Thread.Front, Dept: q.Thread.Dept, Label: q.Thread.Label}
			if q.Thread.Agent != "" {
				it.Thread.Trace = q.Trace
				it.Thread.Sections, it.Thread.Comments = DraftSections(q.Thread.Text), roundComments(q.Thread) // SB-4902
				it.Thread.Changed = q.Thread.Changed                                                           // SB-4905
				it.Thread.Suggestions = q.Thread.Suggestions                                                   // SB-5202
			}
			hide := q.Asker != s.User()
			if q.Thread.Kind == DraftLent || q.Thread.Kind == DraftPrecedent { // LAW-31: for any steward who can open every cite (SB-7206 too)
				hide = x.lentHidden(ctx, s, q.Thread)
			}
			if q.Thread.Agent == ProposalAsker { // SB-7002: a decision drafted by code from a proposal, for every steward to publish
				hide = false
			}
			if q.Thread.Agent != "" && hide {
				it.Thread.Text, it.Thread.Hidden, it.Thread.Actions, it.Thread.Supersede, it.Thread.Trace = "", true, nil, nil, ""
				it.Thread.Versions, it.Thread.Diff, it.Thread.Sections, it.Thread.Comments, it.Thread.Changed = nil, nil, nil, nil, nil
				it.Thread.Suggestions = nil
			}
		}
		it.Draft, it.Request, it.Rhythm, it.Project, it.Issue = q.Draft, q.Request, q.Rhythm, q.Project, q.Issue
		it.Role, it.Handover, it.Offer, it.Dates, it.Proposal = q.Role, q.Handover, q.Offer, q.Dates, q.Proposal
		it.HandoverAsk = q.HandoverAsk
		if it.Shared, it.SharedHidden, err = x.sharedView(ctx, s, q.Shared); err != nil {
			return nil, err
		}
		if waitedFor(q, SpaceKey(name)) {
			it.FromSpace, it.Waited = strings.TrimPrefix(q.Space, "spc_"), q.Waited
		}
		if it.Report, err = x.reportView(ctx, s, q); err != nil {
			return nil, err
		}
		if q.Reply != nil {
			it.State = "answered"
		} else if it.Claim, err = x.claimView(ctx, s, q.Claim, stewards, now); err != nil {
			return nil, err
		} else {
			it.Overdue = WorkingDays(q.At, now, x.Zone) >= OverdueAfter
			if q.Request != nil {
				it.Overdue = now.After(q.Request.Due)
			}
		}
		out = append(out, it)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if (out[i].State == "open") != (out[j].State == "open") {
			return out[i].State == "open"
		}
		return out[i].At.After(out[j].At)
	})
	return out, nil
}

// queue is the space's questions, newest first: on the company-wide queue, with those
// that waited in their space (SB-3404).
func (x Stewards) queue(ctx context.Context, name string) ([]StewardQuestion, error) {
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if IsPerson(SpaceKey(name)) {
		return qs, nil
	}
	all, err := x.Store.StewardQuestionsBetween(ctx, x.Agent.Tenant, time.Time{}, x.Now().UTC().Add(time.Minute))
	if err != nil {
		return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	for _, q := range all {
		if q.Space != SpaceKey(name) && waitedFor(q, SpaceKey(name)) {
			qs = append(qs, q)
		}
	}
	sort.SliceStable(qs, func(i, j int) bool { return qs[i].At.After(qs[j].At) })
	return qs, nil
}

func (x Stewards) question(ctx context.Context, name, id string) (StewardQuestion, error) {
	q, found, err := x.Store.GetStewardQuestion(ctx, x.Agent.Tenant, id)
	if err != nil {
		return q, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	if !found || (q.Space != SpaceKey(name) && !waitedFor(q, SpaceKey(name))) {
		return q, ErrNotSteward // another space's question looks like none
	}
	return q, nil
}

// Reply records a steward's answer. Every cite must be one the steward can open now.
func (x Stewards) Reply(ctx context.Context, s tenancy.Scope, name, id, text string, cites []string) (StewardQuestion, error) {
	return x.ReplyBoth(ctx, s, name, id, text, cites, false)
}

// ReplyBoth is Reply; with both, the same reply also goes to the open question id looks
// like (SB-3402), each its own reply and audit row.
func (x Stewards) ReplyBoth(ctx context.Context, s tenancy.Scope, name, id, text string, cites []string, both bool) (StewardQuestion, error) {
	q, err := x.reply(ctx, s, name, id, text, cites)
	if err != nil || !both {
		return q, err
	}
	qs, err := x.queue(ctx, name)
	if err != nil {
		return q, err
	}
	if other := partner(q, qs); other != "" {
		if _, err := x.reply(ctx, s, name, other, text, cites); err != nil && !errors.Is(err, ErrInvalid) {
			return q, err // already answered is fine: Answer both answers what's still open
		}
	}
	return q, nil
}

func (x Stewards) reply(ctx context.Context, s tenancy.Scope, name, id, text string, cites []string) (StewardQuestion, error) {
	if _, _, _, err := x.stewardFor(ctx, s, name, id); err != nil { // SB-8107: or the holder its duty draft is for
		return StewardQuestion{}, err
	}
	if _, err := x.question(ctx, name, id); err != nil {
		return StewardQuestion{}, err
	}
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > MaxReply {
		return StewardQuestion{}, fmt.Errorf("%w: a reply is 1 to %d characters", ErrInvalid, MaxReply)
	}
	uniq := map[string]bool{}
	for _, c := range cites {
		uniq[c] = true
	}
	if len(cites) > MaxReplyCites || len(uniq) != len(cites) {
		return StewardQuestion{}, fmt.Errorf("%w: at most %d cites, each once", ErrInvalid, MaxReplyCites)
	}
	if len(cites) > 0 {
		ok, dropped, err := x.Agent.CheckCites(ctx, s, cites)
		if err != nil {
			return StewardQuestion{}, err
		}
		if dropped > 0 || len(ok) != len(cites) {
			return StewardQuestion{}, fmt.Errorf("%w: cite only documents you can open now", ErrInvalid)
		}
	}
	if cites == nil {
		cites = []string{}
	}
	r := &StewardReply{By: s.User(), Text: text, Cites: cites, At: x.Now().UTC()}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: id, State: "answered",
		PayloadSHA256: hashOf(text), Reason: "steward reply", Space: auditSpace(SpaceKey(name))}); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(q *StewardQuestion) error {
		if q.Reply != nil {
			return fmt.Errorf("%w: this question already has a reply", ErrInvalid)
		}
		q.Reply = r
		q.Claim = nil
		return nil
	})
}

// CheckCites shows a person the cites they can open now, as a search would, and counts the rest.
func (a Agent) CheckCites(ctx context.Context, s tenancy.Scope, cites []string) ([]Result, int, error) {
	if len(cites) == 0 {
		return []Result{}, 0, nil
	}
	lk, ok := a.Index.(ports.CiteLookup)
	if !ok {
		return nil, 0, fmt.Errorf("%w: the index can't look up cites", ErrUnavailable)
	}
	chunks, err := lk.ChunksOf(ctx, a.Tenant, cites)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	who, err := a.who(ctx, s)
	if err != nil {
		return nil, 0, err
	}
	res, err := retrieve.Allowed(ctx, s, who, a.Auth, chunks, len(chunks))
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	byCite := map[string]ports.Chunk{}
	for _, c := range res.Context {
		if _, seen := byCite[c.Cite]; !seen {
			byCite[c.Cite] = c
		}
	}
	own := a.owners()
	out := []Result{}
	seen := map[string]bool{}
	for _, c := range cites {
		ch, ok := byCite[c]
		if !ok || seen[c] {
			continue
		}
		seen[c] = true
		r := a.result(ctx, own, ch)
		r.Snippet = ""
		out = append(out, r)
	}
	return out, len(seen0(cites)) - len(out), nil
}

func seen0(cites []string) map[string]bool {
	m := map[string]bool{}
	for _, c := range cites {
		m[c] = true
	}
	return m
}

// who is the scope's user as connectors know them: by the directory's primary email.
func (a Agent) who(ctx context.Context, s tenancy.Scope) (ports.UserRef, error) {
	who := ports.UserRef{ID: s.User()}
	if a.Emails != nil {
		e, err := a.Emails(ctx, s.User())
		if err != nil {
			return who, fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
		}
		if len(e) > 0 {
			who.Email = e[0]
		}
	}
	return who, nil
}

// NoteRequest is a steward's note: a title they write, and readers, if fewer than the default.
type NoteRequest struct {
	Title   string   `json:"title"`
	Readers []string `json:"readers,omitempty"`
	// KeepQuestion puts the question's text in the note (SB-3401); a republish keeps what
	// the first publish chose.
	KeepQuestion bool `json:"keep_question,omitempty"`
	// Confirm is the count of narrower cites the steward saw and accepts; nil previews.
	Confirm *int `json:"confirm,omitempty"`
	// Supersedes is the older decision (KIND:ID) a decisions draft's note replaces, which
	// the steward confirms (SB-4505).
	Supersedes string `json:"supersedes,omitempty"`
}

// NotePreview is what the steward confirms before a note is published.
type NotePreview struct {
	Path     string `json:"path"`
	Readers  int    `json:"readers"`
	Narrower int    `json:"narrower"` // cites some of the note's readers can't open
	// Similar are documents of the space that read the same, checked as the steward (SB-3707).
	Similar []Result `json:"similar,omitempty"`
}

// NoteResult is a published note.
type NoteResult struct {
	NotePreview
	Action  string `json:"action"`
	State   string `json:"state"`
	Receipt string `json:"receipt,omitempty"`
}

// NoteSchema is note-publish's payload schema, pinned by the release bundle (sb-release(7)).
const NoteSchema = `{"type":"object","additionalProperties":false,"required":["markdown","readers","owner"],"properties":{"markdown":{"type":"string","minLength":1,"maxLength":65536},"readers":{"type":"array","minItems":1,"maxItems":500,"items":{"type":"string"}},"owner":{"type":"string"},"label":{"type":"string"}}}`

// NotePayload is note-publish's payload on the folder connector (sb-connector(3), Notes).
type NotePayload struct {
	Markdown string   `json:"markdown"`
	Readers  []string `json:"readers"`
	Owner    string   `json:"owner"`
	Label    string   `json:"label,omitempty"`
}

// Note previews, or publishes, a reply as a note (SB-1705). It needs a reply, readers no
// wider than the space's members, and the steward's confirmation of the narrower count.
func (x Stewards) Note(ctx context.Context, s tenancy.Scope, name, id string, req NoteRequest) (NoteResult, error) {
	if IsPerson(SpaceKey(name)) {
		return NoteResult{}, fmt.Errorf("%w: a reply to you can't be published as a note", ErrInvalid)
	}
	if x.Bus == nil || x.Readers == nil {
		return NoteResult{}, fmt.Errorf("%w: this cell doesn't publish notes (sb-tenant(5), notes)", ErrInvalid)
	}
	stewards, label, holder, err := x.stewardFor(ctx, s, name, id) // SB-8107
	if err != nil {
		return NoteResult{}, err
	}
	q, err := x.question(ctx, name, id)
	if err != nil {
		return NoteResult{}, err
	}
	if q.Reply == nil {
		return NoteResult{}, fmt.Errorf("%w: reply first; a note is a reply", ErrInvalid)
	}
	if n := openSuggestions(q.Thread); n > 0 { // SB-5202
		return NoteResult{}, fmt.Errorf("%w: accept or reject the draft's %d open suggestions first", ErrInvalid, n)
	}
	if waitedFor(q, SpaceKey(name)) {
		return NoteResult{}, fmt.Errorf("%w: publish this note from its own space, %s", ErrInvalid, strings.TrimPrefix(q.Space, "spc_"))
	}
	// A reply that is a note already is republished: the same text to fewer readers, the
	// note's readers now that are still members, or fewer (SB-2004). Never wider.
	republish := q.Reply.Note != ""
	title := strings.TrimSpace(req.Title)
	if republish && title == "" {
		title = q.Reply.NoteTitle
	}
	if title == "" || utf8.RuneCountInString(title) > MaxNoteTitle || strings.ContainsAny(title, "\n\r") {
		return NoteResult{}, fmt.Errorf("%w: a note needs a one-line title of 1 to %d characters", ErrInvalid, MaxNoteTitle)
	}
	all, err := x.Readers(ctx, q.Space)
	if err != nil {
		return NoteResult{}, fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
	}
	path := notePath(name, id, q.Thread)
	var was ports.Chunk
	if republish {
		if was, err = x.noteNow(ctx, path); err != nil {
			return NoteResult{}, err
		}
		all = still(all, was)
	}
	readers, err := narrowed(all, req.Readers)
	if err != nil {
		return NoteResult{}, err
	}
	p := NotePreview{Path: path, Readers: len(readers)}
	if p.Narrower, err = x.narrower(ctx, q.Reply.Cites, readers); err != nil {
		return NoteResult{}, err
	}
	front, err := x.noteFront(ctx, s, q, req.Supersedes) // SB-4505
	if err != nil {
		return NoteResult{}, err
	}
	if req.Confirm == nil {
		p.Similar = x.similar(ctx, s, name, q.Reply.Text) // SB-3707: a warning only
		return NoteResult{NotePreview: p}, nil
	}
	if *req.Confirm != p.Narrower {
		return NoteResult{}, fmt.Errorf("%w: %d of the cites are narrower than the note now; preview again and confirm that", ErrInvalid, p.Narrower)
	}
	who, err := x.Agent.who(ctx, s)
	if err != nil || who.Email == "" {
		return NoteResult{}, fmt.Errorf("%w: the steward has no email to own the note", ErrUnavailable)
	}
	owner := strings.ToLower(who.Email)
	if republish && was.Owner != "" { // the same note: its owner stays, whoever republishes it
		owner = strings.ToLower(was.Owner)
	}
	if cl := x.Agent.citesLabel(ctx, q.Reply.Cites); cl != "" { // SB-5405, LAW-32: the note keeps its cites' label
		label = ingest.Highest(label, cl)
		front = append(front, "sensitivity: "+label)
	}
	front = append(front, markFront(q, owner, x.emailOf(ctx, q.Asker), x.emailsOf(ctx, editorsOf(q.Thread)))...) // SB-4706, SB-5204
	keep := req.KeepQuestion
	if republish {
		keep = q.Reply.NoteQuestion
	}
	asked := ""
	if keep {
		asked = q.Question
	}
	payload, _ := json.Marshal(NotePayload{Markdown: noteText(title, q.Reply, asked, x.Now().UTC().Add(NoteReviewIn), front...), Readers: readers, Owner: owner, Label: label})
	var groups []string
	for _, g := range s.Groups() {
		groups = append(groups, "group:"+g)
	}
	if holder { // SB-8107: the holder counts as a steward of this one draft (stewardFor added them to stewards)
		groups = append(groups, "user:"+s.User())
	}
	a, err := x.Bus.Invoke(ctx, s, toolbus.Call{Agent: "steward", Tool: NoteTool, Target: p.Path, Payload: payload,
		Context: map[string]any{"stewards": stewards, "groups": groups}})
	if err != nil {
		return NoteResult{}, err
	}
	out := NoteResult{NotePreview: p, Action: a.ID, State: string(a.State), Receipt: a.Receipt}
	if a.State == approvals.Ran && a.Receipt != "" {
		if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(q *StewardQuestion) error {
			if q.Reply.Note == "" {
				q.Reply.NoteAt = x.Now().UTC()
			}
			q.Reply.Note, q.Reply.NoteTitle, q.Reply.NoteQuestion = a.Receipt, title, keep
			return nil
		}); err != nil {
			return out, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		if holder && !republish { // SB-8107: the stewards are told once, and may retire it
			if err := x.tellDutyPublished(ctx, name, owner, title, a.Receipt); err != nil {
				return out, err
			}
		}
	}
	return out, nil
}

// noteKind is the connector kind notes are written to and indexed from.
const noteKind = "docs"

// noteNow is a published note as the index holds it now: its readers and owner.
func (x Stewards) noteNow(ctx context.Context, path string) (ports.Chunk, error) {
	lk, ok := x.Agent.Index.(ports.DocLookup)
	if !ok {
		return ports.Chunk{}, fmt.Errorf("%w: the index can't look up documents", ErrUnavailable)
	}
	cs, err := lk.Docs(ctx, x.Agent.Tenant, ports.DocQuery{Refs: []ports.SourceRef{{Kind: noteKind, ID: path}}})
	if err != nil {
		return ports.Chunk{}, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	for _, c := range firsts(latest(cs)) {
		return c, nil
	}
	return ports.Chunk{}, fmt.Errorf("%w: the note isn't indexed yet; republish it after the next sync", ErrUnavailable)
}

// still is the members who can read the note now: never anyone it wasn't published to.
func still(members []string, note ports.Chunk) []string {
	had := map[string]bool{}
	for _, r := range note.ACLPrefilter {
		had[strings.ToLower(r)] = true
	}
	var out []string
	for _, m := range members {
		if had[strings.ToLower(m)] {
			out = append(out, m)
		}
	}
	return out
}

// wider is how many of a note's readers aren't members of its space now (SB-2004): its
// owner aside, who is the steward that published it.
func wider(note ports.Chunk, members map[string]bool) int {
	n := 0
	for _, r := range note.ACLPrefilter {
		if r = strings.ToLower(r); r != strings.ToLower(note.Owner) && !members[r] {
			n++
		}
	}
	return n
}

// narrowed is the note's readers: the default, or a subset of it. Never wider.
func narrowed(all, asked []string) ([]string, error) {
	have := map[string]bool{}
	for _, e := range all {
		have[strings.ToLower(e)] = true
	}
	var out []string
	if len(asked) == 0 {
		for e := range have {
			out = append(out, e)
		}
	} else {
		seen := map[string]bool{}
		for _, e := range asked {
			e = strings.ToLower(strings.TrimSpace(e))
			if !have[e] {
				return nil, fmt.Errorf("%w: a note's readers can only be fewer than the space's members", ErrInvalid)
			}
			if !seen[e] {
				seen[e] = true
				out = append(out, e)
			}
		}
	}
	sort.Strings(out)
	if len(out) == 0 || len(out) > MaxNoteReaders {
		return nil, fmt.Errorf("%w: a note has 1 to %d readers", ErrInvalid, MaxNoteReaders)
	}
	return out, nil
}

// narrower counts the reply's cites that some of the note's readers can't open at the
// source now: a note is new text, and the source's ACL can't follow it.
func (x Stewards) narrower(ctx context.Context, cites, readers []string) (int, error) {
	if len(cites) == 0 {
		return 0, nil
	}
	lk, ok := x.Agent.Index.(ports.CiteLookup)
	if !ok {
		return 0, fmt.Errorf("%w: the index can't look up cites", ErrUnavailable)
	}
	chunks, err := lk.ChunksOf(ctx, x.Agent.Tenant, cites)
	if err != nil {
		return 0, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	narrow := map[string]bool{}
	for _, c := range cites {
		found := false
		for _, ch := range chunks {
			found = found || ch.Cite == c
		}
		if !found {
			narrow[c] = true // gone from the index: nobody can be shown it
		}
	}
	for _, r := range readers {
		vs := x.Agent.Auth.Check(ctx, ports.UserRef{ID: r, Email: r}, chunks)
		for _, ch := range chunks {
			if vs[ch.Kind+":"+ch.SourceID] != ports.VerdictAllow {
				narrow[ch.Cite] = true
			}
		}
	}
	return len(narrow), nil
}

// NoteReviewIn is how far ahead a note's review_by is when it is published (SB-3403).
const NoteReviewIn = 180 * 24 * time.Hour

// noteText is the note's Markdown: front matter with its review_by date, the steward's
// title, the question when they kept it, the reply, and the cites they gave. Never the asker.
func noteText(title string, r *StewardReply, question string, due time.Time, front ...string) string {
	var b strings.Builder
	b.WriteString("---\nreview_by: " + due.UTC().Format("2006-01-02") + "\n")
	for _, l := range front {
		b.WriteString(l + "\n")
	}
	b.WriteString("---\n")
	b.WriteString("# " + title + "\n\n")
	if question != "" {
		b.WriteString("Question: " + question + "\n\n")
	}
	b.WriteString(r.Text + "\n")
	if len(r.Cites) > 0 {
		b.WriteString("\nSources:\n\n")
		for _, c := range r.Cites {
			b.WriteString("- " + c + "\n")
		}
	}
	return b.String()
}

// editorsOf are who edited a draft in place (SB-5202).
func editorsOf(t *SavedThread) []string {
	if t == nil {
		return nil
	}
	return t.Editors
}

// emailOf is user's first address, "" when the directory has none or can't say.
func (x Stewards) emailOf(ctx context.Context, user string) string {
	if x.Agent.Emails == nil || user == "" {
		return ""
	}
	es, err := x.Agent.Emails(ctx, user)
	if err != nil || len(es) == 0 {
		return ""
	}
	return es[0]
}

// emailsOf are users' first addresses, comma separated.
func (x Stewards) emailsOf(ctx context.Context, users []string) string {
	var out []string
	for _, u := range users {
		if e := x.emailOf(ctx, u); e != "" {
			out = append(out, e)
		}
	}
	return strings.Join(out, ", ")
}

// notePath is where a reply is published as a note: a status update under updates/
// (SB-4102), a check-in under goals/ (SB-4207), an agenda under meetings/ (SB-6606), and
// the brain's business drafts under their own folders (SB-6705, SB-6805, SB-6806).
func notePath(name, id string, t *SavedThread) string {
	dir := ""
	if t != nil {
		dir = map[string]string{DraftUpdate: "updates/", DraftLeaderWeek: "updates/", DraftCheckin: "goals/", DraftMeeting: "meetings/",
			DraftBusinessReview: "reviews/", DraftCompanyUpdate: "updates/", DraftRisk: "risks/"}[t.Kind]
	}
	return "notes/" + name + "/" + dir + id + ".md"
}
