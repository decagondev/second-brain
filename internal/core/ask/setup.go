package ask

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// Set up in an afternoon (sb-departments(7), Prove it runs; SB-7106): a space's home lists
// the parts of its operating system it doesn't have yet, and for each a steward can draft a
// starter from what they can open: the plan from its goals, roles from who owns what,
// metrics from its sheets, procedures from documents that number their steps, obligations
// from its contracts' dates, and decision rights from its roles. Each draft is drafted by
// code, marked as written by the brain (LAW-28), and waits for the steward to edit and
// publish it (LAW-29).

// The parts of setup, in order.
const (
	SetupPlan       = "plan"
	SetupMetrics    = "metrics"
	SetupMeeting    = "meeting"
	SetupRoles      = "roles"
	SetupProcedures = "procedures"
	SetupDates      = "obligations"
	SetupRights     = "decision-rights"
	DraftSetup      = "setup"
	AgentSetup      = "setup"
)

// SetupParts are the parts in order.
var SetupParts = []string{SetupPlan, SetupMetrics, SetupMeeting, SetupRoles, SetupProcedures, SetupDates, SetupRights}

// SetupPart is one part and whether the space has it.
type SetupPart struct {
	Part string `json:"part"`
	Has  bool   `json:"has"`
}

// SetupResponse is GET /v1/spaces/NAME/setup, for its stewards.
type SetupResponse struct {
	Space   string      `json:"space"`
	Parts   []SetupPart `json:"parts"`
	Missing int         `json:"missing"`
}

// Setup lists which parts space name has (SB-7106), for its stewards; a part counts as had
// when the space, or for the plan and decision rights a space above it, holds one.
func (x Stewards) Setup(ctx context.Context, s tenancy.Scope, name string) (SetupResponse, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return SetupResponse{}, err
	}
	out := SetupResponse{Space: name}
	types := map[string]string{SetupPlan: RecordStrategy, SetupMetrics: RecordMetric, SetupRoles: RecordRole, SetupProcedures: RecordProcedure, SetupDates: RecordObligation, SetupRights: RecordDecisionRights}
	for _, p := range SetupParts {
		var has bool
		if p == SetupMeeting {
			has = x.MeetingOf != nil && x.MeetingOf(name) != ""
		} else {
			spaces := []string{name}
			if (p == SetupPlan || p == SetupRights) && x.Parent != nil {
				for sp := x.Parent(name); sp != "" && !contains(spaces, sp); sp = x.Parent(sp) {
					spaces = append(spaces, sp)
				}
			}
			cand, err := x.candidates(ctx, spaces, types[p])
			if err != nil {
				return out, err
			}
			has = len(cand) > 0
		}
		out.Parts = append(out.Parts, SetupPart{Part: p, Has: has})
		if !has {
			out.Missing++
		}
	}
	return out, nil
}

// DraftSetup drafts a starter for part of space name as s (one of its stewards), from what
// they can open, and puts it in the queue; nothing is set up until they publish it.
func (x Stewards) DraftSetup(ctx context.Context, s tenancy.Scope, name, part string) (StewardQuestion, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return StewardQuestion{}, err
	}
	me := x.emailOf(ctx, s.User())
	var text string
	var srcs []string
	var err error
	switch part {
	case SetupPlan:
		text, srcs, err = x.setupPlan(ctx, s, name, me)
	case SetupMetrics:
		text, srcs, err = x.setupMetrics(ctx, s, name, me)
	case SetupMeeting:
		text, err = x.setupMeeting(ctx, s, name)
	case SetupRoles:
		text, srcs, err = x.setupRoles(ctx, s, name, me)
	case SetupProcedures:
		text, srcs, err = x.setupProcedures(ctx, s, name, me)
	case SetupDates:
		text, srcs, err = x.setupDates(ctx, s, name, me)
	case SetupRights:
		text, srcs, err = x.setupRights(ctx, s, name)
	default:
		return StewardQuestion{}, fmt.Errorf("%w: part is one of %s", ErrInvalid, strings.Join(SetupParts, ", "))
	}
	if err != nil {
		return StewardQuestion{}, err
	}
	title := "Set up " + name + ": " + part
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: title, Space: SpaceKey(name), At: x.Now().UTC(),
		Thread: &SavedThread{Text: text, Agent: AgentSetup, Kind: DraftSetup, Release: x.Agent.Release, Asked: title, Sources: uniq(srcs)}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: sq.ID, State: "drafted", PayloadSHA256: hashOf(text),
		Reason: "setup drafted: " + part, Space: name}); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return sq, x.Store.PutStewardQuestion(ctx, sq)
}

// openFirsts are the first chunks of the documents space name holds that s may open now.
func (x Stewards) openFirsts(ctx context.Context, s tenancy.Scope, name string) ([]ports.Chunk, error) {
	lk, ok := x.Agent.Index.(ports.DocLookup)
	if !ok {
		return nil, nil
	}
	chunks, err := lk.Docs(ctx, x.Agent.Tenant, ports.DocQuery{Space: SpaceKey(name)})
	if err != nil {
		return nil, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	var cand []record
	for k, c := range firsts(latest(chunks)) {
		cand = append(cand, record{c: c, fm: frontMatter(c.Text), space: name, key: k})
	}
	sort.Slice(cand, func(i, j int) bool { return cand[i].key < cand[j].key })
	open, _, err := x.Agent.allowedRecords(ctx, s, cand)
	if err != nil {
		return nil, err
	}
	out := make([]ports.Chunk, 0, len(open))
	for _, r := range open {
		out = append(out, r.c)
	}
	return out, nil
}

func (x Stewards) setupPlan(ctx context.Context, s tenancy.Scope, name, me string) (string, []string, error) {
	recs, _, err := x.records(ctx, s, name, RecordGoal, false)
	if err != nil {
		return "", nil, err
	}
	var pri []string
	var srcs []string
	for i, r := range recs {
		if i == 5 {
			break
		}
		pri = append(pri, "- "+titleOrID(r.c))
		srcs = append(srcs, r.key)
	}
	if len(pri) == 0 {
		pri = []string{"- To write: up to five priorities for this quarter"}
	}
	return "---\ntype: strategy\nowner: " + me + "\n---\n# " + name + " plan\n\n## Purpose\nTo write: why " + name + " exists, in a sentence.\n\n## Values\n- To write\n\n" +
		"## Long-range target\nTo write: where " + name + " means to be in three to five years.\n\n## This year's targets\n- To write: up to five targets, each with [metric: NAME]\n\n" +
		"## This quarter's priorities\n" + strings.Join(pri, "\n") + "\n", srcs, nil
}

func (x Stewards) setupMetrics(ctx context.Context, s tenancy.Scope, name, me string) (string, []string, error) {
	docs, err := x.openFirsts(ctx, s, name)
	if err != nil {
		return "", nil, err
	}
	for _, c := range docs {
		ext := strings.ToLower(c.SourceID[strings.LastIndex(c.SourceID, ".")+1:])
		if ext != "csv" && ext != "xlsx" && ext != "ods" {
			continue
		}
		text, whole, err := x.Agent.wholeDoc(ctx, s, c)
		if err != nil || !whole {
			continue
		}
		for _, sh := range sheetsOf(text) {
			if len(sh.Rows) < 2 {
				continue
			}
			for col, head := range sh.Rows[0] {
				if _, ok := cellNumber(cell(sh.Rows[1], col)); !ok || strings.TrimSpace(head) == "" {
					continue
				}
				return "---\ntype: metric\nowner: " + me + "\nsource: sheet\nsheet: " + c.SourceID + "\ncolumn: " + head + "\nop: sum\ntarget: to set\n---\n# " + head + "\n\n" +
						"A starter metric from the column " + head + " of " + titleOrID(c) + ". Set its target, unit, direction and, if the sheet has dates, date_column; until then it is listed for you with the reason.\n",
					[]string{c.Kind + ":" + c.SourceID}, nil
			}
		}
	}
	return "---\ntype: metric\nowner: " + me + "\nsource: brain\nmeasure: questions_open\ntarget: 5\ndirection: down\n---\n# Open questions\n\n" +
		"No sheet with a column of numbers was found, so this starter counts the space's open questions. Change its source to a sheet, QuickBooks, HubSpot or tickets.\n", nil, nil
}

func (x Stewards) setupMeeting(ctx context.Context, s tenancy.Scope, name string) (string, error) {
	docs, err := x.openFirsts(ctx, s, name)
	if err != nil {
		return "", err
	}
	days := map[time.Weekday]int{}
	for _, c := range docs {
		if (TypeOf(c) == "transcript" || strings.Contains(strings.ToLower(c.SourceID), "transcript")) && !c.Seen.IsZero() {
			days[c.Seen.In(zoneOr(x.Zone)).Weekday()]++
		}
	}
	best, n := time.Tuesday, 0
	for d, c := range days {
		if c > n && d != time.Saturday && d != time.Sunday {
			best, n = d, c
		}
	}
	why := "No meeting transcripts were found, so Tuesday is a suggestion."
	if n > 0 {
		why = fmt.Sprintf("%d of the space's meeting transcripts were first seen on a %s.", n, best)
	}
	return "Ask an admin to set the space's weekly meeting day in sb-space(5): `meeting: " + strings.ToLower(best.String()) + "`. " + why +
		" The agenda is then drafted the working day before, for the stewards.", nil
}

func (x Stewards) setupRoles(ctx context.Context, s tenancy.Scope, name, me string) (string, []string, error) {
	docs, err := x.openFirsts(ctx, s, name)
	if err != nil {
		return "", nil, err
	}
	owned := map[string][]string{}
	var srcs []string
	for _, c := range docs {
		if o := strings.ToLower(c.Owner); o != "" {
			owned[o] = append(owned[o], titleOrID(c))
			srcs = append(srcs, c.Kind+":"+c.SourceID)
		}
	}
	people := make([]string, 0, len(owned))
	for p := range owned {
		people = append(people, p)
	}
	sort.Slice(people, func(i, j int) bool {
		return len(owned[people[i]]) > len(owned[people[j]]) || len(owned[people[i]]) == len(owned[people[j]]) && people[i] < people[j]
	})
	var b strings.Builder
	b.WriteString("---\ntype: role\nname: " + name + "-lead\nholders: " + me + "\n---\n# " + name + " lead\n\n- Runs the weekly meeting\n- Owns the plan on one page\n\n")
	b.WriteString("Who owns the space's documents now, as starters for more roles (save each as its own type: role document):\n")
	if len(people) > 3 {
		people = people[:3]
	}
	for _, p := range people {
		ts := owned[p]
		if len(ts) > 3 {
			ts = ts[:3]
		}
		fmt.Fprintf(&b, "\n- %s owns %d documents, such as %s", p, len(owned[p]), strings.Join(ts, ", "))
	}
	return b.String() + "\n", srcs, nil
}

var numberedRe = regexp.MustCompile(`(?m)^\s*\d+[.)]\s+\S`)

func (x Stewards) setupProcedures(ctx context.Context, s tenancy.Scope, name, me string) (string, []string, error) {
	docs, err := x.openFirsts(ctx, s, name)
	if err != nil {
		return "", nil, err
	}
	for _, c := range docs {
		if recordType(c) != "" {
			continue
		}
		text, whole, err := x.Agent.wholeDoc(ctx, s, c)
		if err != nil || !whole || len(numberedRe.FindAllString(text, -1)) < 3 {
			continue
		}
		var steps []string
		for _, mm := range listItemRe.FindAllStringSubmatch(bodyOf(text), 30) {
			steps = append(steps, fmt.Sprintf("%d. %s", len(steps)+1, strings.TrimSpace(mm[1])))
		}
		return "---\ntype: procedure\nowner: " + me + "\n---\n# " + titleOrID(c) + "\n\nA starter procedure from the steps of " + titleOrID(c) +
				" [" + titleOrID(c) + "]. Tag a step with [role:NAME] to give it to a role, and add schedule: monthly to have it offered.\n\n" + strings.Join(steps, "\n") + "\n",
			[]string{c.Kind + ":" + c.SourceID}, nil
	}
	return "---\ntype: procedure\nowner: " + me + "\n---\n# To name\n\nNo document that numbers its steps was found. Write the steps:\n\n1. To write\n2. To write\n3. To write\n", nil, nil
}

func (x Stewards) setupDates(ctx context.Context, s tenancy.Scope, name, me string) (string, []string, error) {
	recs, _, err := x.records(ctx, s, name, RecordContract, false)
	if err != nil {
		return "", nil, err
	}
	for _, r := range recs {
		text, whole, err := x.Agent.wholeDoc(ctx, s, r.c)
		if err != nil || !whole {
			continue
		}
		fields, _ := ReadContractDates(bodyOf(text))
		for _, f := range fields {
			if f.Name != DateNoticeBy && f.Name != DateRenewal {
				continue
			}
			return "---\ntype: obligation\ndue: " + f.Date + "\nowner: " + me + "\n---\n# Decide on renewing " + titleOrID(r.c) + "\n\n" +
					"A starter obligation from the " + strings.ReplaceAll(f.Name, "_", " ") + " date the brain read from " + titleOrID(r.c) + " [" + titleOrID(r.c) + "]; check it against the contract.\n",
				[]string{r.key}, nil
		}
	}
	return "---\ntype: obligation\ndue: to set\nrecurs: yearly\nowner: " + me + "\n---\n# To name: a filing, audit, certification or licence\n", nil, nil
}

func (x Stewards) setupRights(ctx context.Context, s tenancy.Scope, name string) (string, []string, error) {
	rs, err := x.Roles(ctx, s, name)
	if err != nil {
		return "", nil, err
	}
	lead := "ROLE"
	var srcs []string
	if len(rs.Roles) > 0 {
		lead = rs.Roles[0].Name
		srcs = append(srcs, docOf(rs.Roles[0].Cite))
	}
	return "---\ntype: decision-rights\n---\n# Who decides in " + name + "\n\n- Spending over the budget | decides: " + lead + " | consulted: to name | informed: to name\n" +
		"- Hiring | decides: " + lead + " | agree: to name\n- How we work together | decides: " + lead + " | consent: yes\n", srcs, nil
}
