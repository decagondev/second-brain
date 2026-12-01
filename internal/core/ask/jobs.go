package ask

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// An agent for every job (sb-agents(7), Job agents; SB-7501 to SB-7503): beside the twelve
// heads, the release ships three job agents for each department template, job-NAME, and one
// generic job agent, job, which works from its role's own job description. A role names one
// (agent: job-accounts-payable, or agent: job); a head routes an item to a job agent of its
// department whose responsibility takes it, and a job agent never routes, hands off or
// delegates (LAW-38). A job agent works, like a head, only as the person it stands in for
// (LAW-37), and only once a named person decided to hire it (SB-7504).

// Job is one job of the catalogue: its agent's name, its department template, what it does
// and what it always leaves to a person.
type Job struct {
	Name, Template, Does, Person string
}

// AgentJob is the generic job agent, which works from its role's job description.
const AgentJob = "job"

// JobCatalog is the release's job agents, three for each department template, in the
// catalogue's order.
var JobCatalog = []Job{
	{"job-on-call-triage", "engineering", "triages incidents and alerts against the runbooks and files the tickets", "merging, deploying and closing an incident"},
	{"job-release-coordinator", "engineering", "keeps the release checklist, its tickets and its notes up to date", "merging and deploying"},
	{"job-docs-maintainer", "engineering", "finds documentation that drifted from the code and drafts the fixes", "merging and deploying"},
	{"job-feedback-analyst", "product", "groups feedback and requests into themes with their sources", "what goes on the roadmap"},
	{"job-spec-drafter", "product", "drafts specs and their open questions from the discussion", "what goes on the roadmap"},
	{"job-launch-coordinator", "product", "runs the launch checklist and chases its owners", "what goes on the roadmap and the launch date"},
	{"job-design-ops", "design", "keeps design requests, reviews and their files in order", "design decisions"},
	{"job-research-synthesis", "design", "summarises research sessions into findings with their sources", "design decisions"},
	{"job-design-system-check", "design", "checks a design against the design system and lists the differences", "design decisions"},
	{"job-account-research", "sales", "prepares account research and meeting briefs from the CRM and notes", "pricing, discounts, signing and anything sent to a prospect"},
	{"job-sales-ops", "sales", "keeps CRM records complete and files the follow-up tasks", "pricing, discounts and signing"},
	{"job-deal-desk", "sales", "checks a deal's terms against the pricing rules and drafts the quote notes", "pricing, discounts and signing"},
	{"job-content-drafter", "marketing", "drafts content from the brief and the brand guide", "anything published"},
	{"job-campaign-ops", "marketing", "keeps the campaign calendar, its assets and its tickets in order", "anything published and any spend"},
	{"job-brand-review", "marketing", "checks drafts against the brand guide and lists what to change", "anything published"},
	{"job-triage", "support", "tags, prioritises and routes incoming tickets and requests", "refunds and any reply a customer sees"},
	{"job-knowledge-base", "support", "drafts help articles from solved tickets", "anything published to customers"},
	{"job-escalations", "support", "prepares escalations with their history for the team that owns them", "refunds and any reply a customer sees"},
	{"job-onboarding", "people", "runs the onboarding checklist's steps and requests", "hiring, pay, performance and leaving: any decision about a named person"},
	{"job-recruiting-coordinator", "people", "schedules interviews and keeps the hiring checklist", "hiring and any decision about a named person"},
	{"job-policy-helpdesk", "people", "answers questions about the company's policies, cited", "any decision about a named person"},
	{"job-accounts-payable", "finance", "matches invoices to orders and receipts and files the exceptions", "moving money and approving spend"},
	{"job-close-accountant", "finance", "runs the close checklist's checks and lists the variances", "moving money and signing off the books"},
	{"job-expense-review", "finance", "checks expenses against the policy and flags what breaks it", "approving spend and moving money"},
	{"job-contract-intake", "legal", "takes in contract requests and finds the clauses and precedents they need", "advice, signing and any commitment"},
	{"job-obligations", "legal", "keeps the obligations calendar and files the reminders", "advice and any commitment"},
	{"job-nda-triage", "legal", "compares an NDA with the standard one and lists the differences", "advice, signing and any commitment"},
	{"job-helpdesk", "it-security", "answers IT requests from the runbooks and files the tickets", "granting access at the identity provider"},
	{"job-access-review", "it-security", "prepares access reviews and lists what looks wrong", "granting or removing access at the identity provider"},
	{"job-vendor-security", "it-security", "checks a vendor's security answers against the requirements", "approving a vendor"},
	{"job-procurement-intake", "operations", "takes in purchase requests and checks them against the policy", "contracts with vendors and approving spend"},
	{"job-vendor-coordinator", "operations", "keeps vendor records, renewals and their tickets up to date", "contracts with vendors"},
	{"job-facilities", "operations", "handles facilities requests and their tickets", "contracts with vendors and any spend"},
	{"job-executive-assistant", "executive", "prepares meetings, briefs and calendar holds for the executive", "every decision"},
	{"job-board-pack", "executive", "drafts the board pack from the plan, the numbers and the reviews", "every decision and anything sent to the board"},
	{"job-okr-tracker", "executive", "tracks key results against the plan and lists what is off track", "every decision"},
}

// Jobs are the bundled job agents, by name, with the generic job agent, whose template is the
// space's it works in.
var Jobs = func() map[string]Department {
	out := map[string]Department{AgentJob: {Name: AgentJob, Prompt: AgentJob, Lead: "Work: "}}
	for _, j := range JobCatalog {
		out[j.Name] = Department{Name: j.Name, Template: j.Template, Prompt: j.Name, Lead: "Work: "}
	}
	return out
}()

// JobNames are the job agents' names, the generic one too, sorted.
func JobNames() []string {
	out := make([]string, 0, len(Jobs))
	for n := range Jobs {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// IsJob says whether an agent is a bundled job agent, the generic one too.
func IsJob(name string) bool { _, ok := Jobs[name]; return ok }

// IsStaff says whether an agent may be named by a role: a head or a job agent.
func IsStaff(name string) bool { return IsHead(name) || IsJob(name) }

// JobOf is a job of the catalogue by its agent's name.
func JobOf(name string) (Job, bool) {
	for _, j := range JobCatalog {
		if j.Name == name {
			return j, true
		}
	}
	return Job{}, false
}

// staffDept is the head or job agent name as it runs in scope s: in a space of its template
// (the generic job agent in any department's space), not killed, and allowed by the policy
// kernel. It runs only as the person it stands in for (LAW-37), which the caller checked.
func (a Agent) staffDept(ctx context.Context, s tenancy.Scope, name string) (Department, error) {
	if IsHead(name) {
		return a.headDept(ctx, s, name)
	}
	d := Jobs[name]
	if !strings.HasPrefix(s.Space(), "spc_") || a.SpaceOf == nil {
		return Department{}, fmt.Errorf("%w: %s runs only in a department's space", ErrInvalid, name)
	}
	sp, found, err := a.SpaceOf(ctx, s.Space())
	if err != nil {
		return Department{}, fmt.Errorf("%w: spaces: %v", ErrUnavailable, err)
	}
	if !found || sp.Template == "" || (d.Template != "" && sp.Template != d.Template) {
		return Department{}, fmt.Errorf("%w: %s runs only in a %s space", ErrInvalid, name, orAny(d.Template))
	}
	d.Template = sp.Template
	return a.agentAllowed(ctx, s, d)
}

func orAny(t string) string {
	if t == "" {
		return "department"
	}
	return t
}

// Responsibility is one line of a role's job description (SB-7502): its text, and the
// procedure, triggers or [person] marks it carries.
type Responsibility struct {
	Text      string   `json:"text"`
	Procedure string   `json:"procedure,omitempty"`
	Triggers  []string `json:"triggers,omitempty"`
	Person    bool     `json:"always_person,omitempty"`
	// Within is the working hours it promises a request it takes is answered in,
	// [within: 8h] (SB-8302); 0 promises none.
	Within int `json:"within_hours,omitempty"`
}

var respMarkRe = regexp.MustCompile(`\[(procedure|triggers|person|within)(?::\s*([^\]]*))?\]`)

var withinRe = regexp.MustCompile(`^(\d{1,3})\s*h?$`)

// ParseResponsibility reads one responsibility: [procedure: NAME] names its procedure,
// [triggers: a, b] what takes it (as a procedure's triggers), and [person] that only a
// person does it. Marks it doesn't know are left in its text.
func ParseResponsibility(line string) Responsibility {
	r := Responsibility{}
	for _, m := range respMarkRe.FindAllStringSubmatch(line, -1) {
		switch m[1] {
		case "procedure":
			r.Procedure = strings.ToLower(strings.TrimSpace(m[2]))
		case "triggers":
			for _, t := range strings.Split(m[2], ",") {
				if t = strings.ToLower(strings.TrimSpace(t)); triggerRe.MatchString(t) {
					r.Triggers = append(r.Triggers, t)
				}
			}
		case "person":
			r.Person = true
		case "within": // SB-8302
			if m := withinRe.FindStringSubmatch(strings.ToLower(strings.TrimSpace(m[2]))); m != nil {
				if n, err := strconv.Atoi(m[1]); err == nil && n > 0 && n <= MaxPromiseHours {
					r.Within = n
				}
			}
		}
	}
	r.Text = strings.Join(strings.Fields(respMarkRe.ReplaceAllString(line, "")), " ")
	return r
}

// Responsibilities are a role document's job description: its body's list items.
func Responsibilities(text string) []Responsibility {
	var out []Responsibility
	for _, m := range listItemRe.FindAllStringSubmatch(bodyOf(text), 40) {
		if r := ParseResponsibility(strings.TrimSpace(m[1])); r.Text != "" {
			out = append(out, r)
		}
	}
	return out
}

// Takes says whether a responsibility's triggers take an item of from and category.
func (r Responsibility) Takes(from, category string) bool {
	for _, t := range r.Triggers {
		if TriggerMatches(t, from, category) {
			return true
		}
	}
	return false
}

// JobBrief is the generic job agent's instruction: its role's job description, as the role's
// owner wrote it (the owner's own instruction set, as a procedure is); nothing it reads while
// it works is ever an instruction (LAW-09).
func JobBrief(role string, rs []Responsibility) string {
	if len(rs) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Your job, as the role " + role + " describes it:\n")
	for _, r := range rs {
		line := "- " + r.Text
		if r.Person {
			line += " (always a person: draft only)"
		}
		if b.Len()+len(line) > MaxJobBrief {
			break
		}
		b.WriteString(line + "\n")
	}
	return b.String()
}

// MaxJobBrief is the most of a job description the generic job agent is given, in bytes, so
// the work itself always fits in a question.
const MaxJobBrief = 1500

// The levels of delegation (LAW-38, amended by SB-7503): the orchestrator delegates to heads,
// a head routes to a job agent of its department or hands to another head once, and a job
// agent never routes, hands off or delegates.
const (
	LevelOrchestrator = 1
	LevelHead         = 2
	LevelJob          = 3
	// MaxLevels is the deepest work goes.
	MaxLevels = 3
)

// LevelOfAgent is the delegation level an agent works at: 0 for none.
func LevelOfAgent(name string) int {
	switch {
	case name == AgentChief:
		return LevelOrchestrator
	case IsHead(name):
		return LevelHead
	case IsJob(name):
		return LevelJob
	}
	return 0
}

// MayRoute says whether agent from may pass an item down to agent to by code: only the
// orchestrator to a head, and a head to a job agent (LAW-38).
func MayRoute(from, to string) bool {
	lf, lt := LevelOfAgent(from), LevelOfAgent(to)
	return lf > 0 && lt == lf+1 && lt <= MaxLevels
}

// MayHandFrom says whether an item that agent works may be handed to another head: only a
// head's, within MayHand's chain rule (LAW-38).
func MayHandFrom(agent string, chain []string, to string) bool {
	return IsHead(agent) && MayHand(chain, to)
}

// route passes head h's item w to the job agent of its space, or a team below it, whose
// role's responsibility takes it and who works now (SB-7503): a new item linked to it, done as
// that role's person. The head's item waits for it. true when it was routed.
func (x Stewards) route(ctx context.Context, w *WorkItem, h Head) (bool, error) {
	spaces := []string{w.Space}
	if x.Children != nil {
		spaces = append(spaces, x.Children(w.Space)...)
	}
	for _, sp := range spaces {
		roles, texts, err := x.jobRoles(ctx, sp)
		if err != nil {
			return false, err
		}
		for i, m := range roles {
			if !MayRoute(h.Agent, m.Agent) {
				continue
			}
			takes := false
			for _, r := range Responsibilities(texts[i]) {
				takes = takes || !r.Person && r.Takes(w.From, w.Category)
			}
			if !takes {
				continue
			}
			jh, why, err := x.headOf(ctx, sp, m, true)
			if err != nil {
				return false, err
			}
			if why != "" {
				continue
			}
			n := x.newWork(jh, w.From, w.Source, w.Title)
			n.Category, n.Due, n.Objective, n.Plan, n.Shared = w.Category, w.Due, w.Objective, w.Plan, w.Shared
			n.Chain, n.Parent, n.Via = append([]string{}, w.Chain...), w.ID, h.Agent
			if err := x.putWork(ctx, &n); err != nil {
				return false, err
			}
			w.Routed, w.State, w.WaitsOn, w.Question = n.ID, WorkWaiting, nil, nil
			if _, err := x.Audit.Write(ctx, audit.Event{Actor: "agent:" + h.Agent, Kind: "access", Subject: w.ID, State: "work_routed",
				Reason: "to " + m.Agent + " (" + n.ID + ")", Space: auditSpace(SpaceKey(w.Space))}); err != nil {
				return false, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
			}
			if err := x.putWork(ctx, w); err != nil {
				return false, err
			}
			return true, x.workOn(ctx, &n)
		}
	}
	return false, nil
}

// routedBack brings a job agent's accepted item's result back to the head's item it was
// routed from, which is done with it (SB-7503).
func (x Stewards) routedBack(ctx context.Context, w WorkItem) error {
	if w.Via == "" || w.Parent == "" || x.Work == nil {
		return nil
	}
	p, ok, err := x.Work.GetWork(ctx, x.Agent.Tenant, w.Parent)
	if err != nil {
		return fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	if !ok || p.Routed != w.ID || !p.Open() {
		return nil
	}
	p.Result, p.State, p.Outcome, p.WaitsOn, p.Question = w.Result, WorkDone, w.Outcome, nil, nil
	return x.putWork(ctx, &p)
}

// staffFirst is what happens to an item before its head or job agent triages it: an item
// routed to a job agent waits for it (SB-7503); one whose agent has max_working items in hand
// stays queued (SB-7507); and a head's item goes to a job agent of its team when one takes it.
// true when the item's work is done for now.
func (x Stewards) staffFirst(ctx context.Context, w *WorkItem, h Head) (bool, error) {
	if w.Routed != "" {
		return true, nil
	}
	if busy, err := x.atCapacity(ctx, w); err != nil || busy {
		return true, err
	}
	w.State = WorkWorking
	if w.Precedent == "" && w.Answer == "" && w.Procedure == "" && IsHead(h.Agent) {
		return x.route(ctx, w, h)
	}
	return false, nil
}

// withJobBrief puts the generic job agent's job description before question q (SB-7501).
func (x Stewards) withJobBrief(ctx context.Context, h Head, q string) (string, error) {
	if hire, err := x.hiredFor(ctx, h.Space, h.Role, h.Agent); err == nil && hire != nil && hire.Induction != nil && len(hire.Induction.Cites) > 0 {
		q = PackLine0 + strings.Join(docKeys(hire.Induction.Cites), ", ") + "\n" + q // SB-8102: the pack's cites, never its text
	}
	if h.Agent != AgentJob {
		return q, nil
	}
	_, text, found, err := x.roleMeta(ctx, h.Space, h.Role)
	if err != nil || !found {
		return q, err
	}
	if b := JobBrief(h.Role, Responsibilities(text)); b != "" {
		q = b + "\n" + q
	}
	return q, nil
}

// PackLine0 opens the line a hired agent's question carries with its induction pack's cites.
const PackLine0 = "Your induction pack's sources, to cite where they apply: "
