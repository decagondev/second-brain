package ask

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// The company learns (sb-agents(7), The company learns; SB-8001 to SB-8003, SB-8006,
// SB-8007). Everything here is counted by code from the records the cell keeps; nothing
// changes a procedure, an agent or a hiring until a person does.

// Thresholds of learning.
const (
	MinStepRuns    = 3  // runs of a month in which a step was skipped or asked about
	MinLessonSeats = 3  // spaces in which a job was corrected the same way
	ReliedDays     = 30 // how far back the staff's sources are counted
	ReliedDueDays  = 14 // a source coming due this soon is marked
)

var stepAskedRe = regexp.MustCompile(`(?i)\bStep (\d+)\b`)

// DraftProcedureChange is a change to a procedure suggested from its runs (SB-8001).
const DraftProcedureChange = "procedure-change"

// CodeDraftedNote ends a draft code wrote because no model could (SB-8102).
const CodeDraftedNote = "(Drafted by code: no model could write the change.)"

// ProcedureChanges is the monthly part for procedures (SB-8001), on the month's first days:
// a step that was skipped, or that its person was asked about (a failed check, nothing to
// cite, a rule), in at least MinStepRuns of last month's runs gets a change suggested to the
// space's stewards, citing those runs. Publishing a changed procedure reruns its gate.
func (x Stewards) ProcedureChanges(ctx context.Context, now time.Time) ([]WorkNotice, error) {
	if now.UTC().Day() > 3 || x.Work == nil {
		return nil, nil
	}
	to := time.Date(now.UTC().Year(), now.UTC().Month(), 1, 0, 0, 0, 0, time.UTC)
	from := to.AddDate(0, -1, 0)
	month := from.Format("2006-01")
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	l := Legwork{Stewards: x, Actions: x.Actions, Agent: x.Agent}
	var out []WorkNotice
	for _, name := range names {
		items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, name)
		if err != nil {
			return nil, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
		}
		runs := map[string]map[int][]string{} // procedure -> step -> runs
		mark := func(proc string, step int, run string) {
			if runs[proc] == nil {
				runs[proc] = map[int][]string{}
			}
			for _, r := range runs[proc][step] {
				if r == run {
					return
				}
			}
			runs[proc][step] = append(runs[proc][step], run)
		}
		for _, w := range items {
			if w.Run == "" || w.Procedure == "" || w.At.Before(from) || !w.At.Before(to) {
				continue
			}
			for _, a := range w.Answered {
				if m := stepAskedRe.FindStringSubmatch(a.Question); m != nil {
					n, _ := strconv.Atoi(m[1])
					mark(w.Procedure, n, w.Run)
				}
			}
			steps, err := l.runSteps(ctx, name, w.Run)
			if err != nil {
				return nil, err
			}
			for _, st := range steps {
				if st.Skipped {
					mark(w.Procedure, st.Step, w.Run)
				}
			}
		}
		if len(runs) == 0 {
			continue
		}
		queue, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
		if err != nil {
			return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		procs := make([]string, 0, len(runs))
		for p := range runs {
			procs = append(procs, p)
		}
		sort.Strings(procs)
		for _, proc := range procs {
			steps := make([]int, 0, len(runs[proc]))
			for n := range runs[proc] {
				steps = append(steps, n)
			}
			sort.Ints(steps)
			for _, n := range steps {
				rs := runs[proc][n]
				if len(rs) < MinStepRuns {
					continue
				}
				sort.Strings(rs)
				title := firstLine(fmt.Sprintf("Change step %d of %s? (%s)", n, proc, month))
				dup := false
				for _, q := range queue {
					dup = dup || q.Question == title
				}
				if dup {
					continue
				}
				text := fmt.Sprintf("Step %d of %s was skipped, or its person was asked about it, in %d runs in %s: %s. Its procedure's owner may change the step; publishing it runs the procedure's gate again, and agents don't run it until it passes.",
					n, proc, len(rs), month, strings.Join(rs, ", "))
				q, ok := x.changeByModel(ctx, name, proc, n, title, text) // SB-8102: the sop-steps agent writes the change
				if !ok {
					q = StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: SpaceKey(name), At: now.UTC(), Question: title,
						Thread: &SavedThread{Text: text + " " + CodeDraftedNote, Kind: DraftProcedureChange, Sources: []string{proc}}}
					if err := x.Store.PutStewardQuestion(ctx, q); err != nil {
						return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
					}
				}
				queue = append(queue, q)
				if to := x.usersOf(ctx, x.stewardEmails(ctx, name)); len(to) > 0 {
					out = append(out, WorkNotice{To: to, Key: "procedure-change/" + q.ID, Text: "A step of a procedure in " + name + " keeps being skipped or asked about: a change is suggested in its queue."})
				}
			}
		}
	}
	return out, nil
}

// The kinds of correction a job's lessons count (SB-8002).
const (
	LessonEdited     = "edited"
	LessonDiscarded  = "discarded"
	LessonHandedBack = "handed_back"
	LessonBlocked    = "rule_blocked"
)

// JobLesson is one kind of correction one job had in at least MinLessonSeats spaces: counts
// by space, never the items' text (LAW-35).
type JobLesson struct {
	Job    string         `json:"job"`
	Kind   string         `json:"kind"`
	Spaces map[string]int `json:"spaces"`
	Month  string         `json:"month"`
}

// Text is the lesson as a notice to the job's owners.
func (j JobLesson) Text() string {
	names := make([]string, 0, len(j.Spaces))
	for s, n := range j.Spaces {
		names = append(names, fmt.Sprintf("%s %d", s, n))
	}
	sort.Strings(names)
	return fmt.Sprintf("%s's work was %s in %d spaces in %s (%s): a prompt line or an eval case for the next release may help.", j.Job, strings.ReplaceAll(j.Kind, "_", " "), len(j.Spaces), j.Month, strings.Join(names, ", "))
}

// JobLessons are last month's lessons across every seat of each job agent (SB-8002).
func (x Stewards) JobLessons(ctx context.Context, now time.Time) ([]JobLesson, error) {
	if x.Work == nil {
		return nil, nil
	}
	to := time.Date(now.UTC().Year(), now.UTC().Month(), 1, 0, 0, 0, 0, time.UTC)
	from := to.AddDate(0, -1, 0)
	items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return nil, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
	}
	by := map[string]map[string]map[string]int{} // job -> kind -> space -> count
	add := func(job, kind, space string) {
		if by[job] == nil {
			by[job] = map[string]map[string]int{}
		}
		if by[job][kind] == nil {
			by[job][kind] = map[string]int{}
		}
		by[job][kind][space]++
	}
	for _, w := range items {
		if !IsJob(w.Head) || w.At.Before(from) || !w.At.Before(to) {
			continue
		}
		switch w.Outcome {
		case OutcomeEdited:
			add(w.Head, LessonEdited, w.Space)
		case OutcomeDiscarded:
			add(w.Head, LessonDiscarded, w.Space)
		case OutcomeHandedBack:
			add(w.Head, LessonHandedBack, w.Space)
		}
		if w.Blocked != "" {
			add(w.Head, LessonBlocked, w.Space)
		}
	}
	var out []JobLesson
	for job, kinds := range by {
		for kind, spaces := range kinds {
			if len(spaces) >= MinLessonSeats {
				out = append(out, JobLesson{Job: job, Kind: kind, Spaces: spaces, Month: from.Format("2006-01")})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Job+out[i].Kind < out[j].Job+out[j].Kind })
	return out, nil
}

// ReliedSource is one document the AI staff relied on in a space (SB-8003).
type ReliedSource struct {
	Cite     string   `json:"cite"`
	Title    string   `json:"title"`
	Kind     string   `json:"kind"`
	Owner    string   `json:"owner,omitempty"`
	ReviewBy string   `json:"review_by,omitempty"`
	Due      bool     `json:"due,omitempty"` // its review date is within ReliedDueDays
	Acts     int      `json:"acts"`
	Agents   []string `json:"agents"`
}

// ReliedList is GET /v1/spaces/NAME/relied.
type ReliedList struct {
	Space   string         `json:"space"`
	Sources []ReliedSource `json:"sources"`
	Hidden  int            `json:"hidden"`
}

// Relied is space name's documents its agents' acts relied on in the last ReliedDays, most
// used first and those coming due marked, for its stewards, as they may open them.
func (x Stewards) Relied(ctx context.Context, s tenancy.Scope, name string) (ReliedList, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return ReliedList{}, err
	}
	out := ReliedList{Space: name, Sources: []ReliedSource{}}
	if x.Work == nil {
		return out, nil
	}
	acts, err := x.Work.ActsIn(ctx, x.Agent.Tenant, "")
	if err != nil {
		return ReliedList{}, fmt.Errorf("%w: acts: %v", ErrUnavailable, err)
	}
	now := x.Now().UTC()
	by := map[string]*ReliedSource{}
	agents := map[string]map[string]bool{}
	for _, a := range acts {
		if a.Space != name || a.At.Before(now.AddDate(0, 0, -ReliedDays)) {
			continue
		}
		for _, r := range a.ReliedOn {
			k := docKey(r.Cite)
			if by[k] == nil {
				by[k] = &ReliedSource{Cite: r.Cite, Kind: r.Kind, Owner: r.Owner}
				agents[k] = map[string]bool{}
			}
			by[k].Acts++
			agents[k][a.Head] = true
		}
	}
	if len(by) == 0 {
		return out, nil
	}
	cites := make([]string, 0, len(by))
	for _, r := range by {
		cites = append(cites, r.Cite)
	}
	open, _, err := x.Agent.CheckCites(ctx, s, cites)
	if err != nil {
		return ReliedList{}, err
	}
	titles := map[string]string{}
	for _, o := range open {
		titles[docKey(o.Cite)] = o.Title
	}
	review := map[string]time.Time{}
	if lk, ok := x.Agent.Index.(ports.DocLookup); ok {
		refs := []ports.SourceRef{}
		for k := range by {
			kind, id, _ := strings.Cut(k, ":")
			refs = append(refs, ports.SourceRef{Kind: kind, ID: id})
		}
		chunks, err := lk.Docs(ctx, x.Agent.Tenant, ports.DocQuery{Refs: refs})
		if err != nil {
			return ReliedList{}, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
		}
		for k, c := range firsts(latest(chunks)) {
			review[k] = c.ReviewBy
		}
	}
	for k, r := range by {
		t, ok := titles[k]
		if !ok {
			out.Hidden++
			continue
		}
		r.Title = t
		if rb := review[k]; !rb.IsZero() {
			r.ReviewBy = rb.Format(time.DateOnly)
			r.Due = rb.Before(now.AddDate(0, 0, ReliedDueDays))
		}
		for ag := range agents[k] {
			r.Agents = append(r.Agents, ag)
		}
		sort.Strings(r.Agents)
		out.Sources = append(out.Sources, *r)
	}
	sort.Slice(out.Sources, func(i, j int) bool {
		a, b := out.Sources[i], out.Sources[j]
		if a.Due != b.Due {
			return a.Due
		}
		if a.Acts != b.Acts {
			return a.Acts > b.Acts
		}
		return a.Cite < b.Cite
	})
	return out, nil
}

// bindingDecisions are the open decisions of space name that name a subject act a touches
// (SB-8006): its target, its payload's text and fields, or a document it cites. A decision a
// newer one supersedes no longer binds.
func (x Stewards) bindingDecisions(ctx context.Context, name string, a AgentAct, p ActPayload) ([]string, string, error) {
	cand, err := x.candidates(ctx, []string{name}, "decision")
	if err != nil {
		return nil, "", err
	}
	supers, err := x.supersededIn(ctx, name)
	if err != nil {
		return nil, "", err
	}
	hay := []string{a.Target, p.Text}
	for _, v := range p.Fields {
		hay = append(hay, v)
	}
	hay = append(hay, a.Cites...)
	text := strings.ToLower(strings.Join(hay, " \n "))
	var out []string
	why := ""
	for _, r := range cand {
		if supers[r.key] != "" {
			continue
		}
		for _, sub := range listOf(r.fm["subjects"]) {
			sub = strings.ToLower(strings.TrimSpace(sub))
			if len(sub) < 3 || !regexp.MustCompile(`(^|[^a-z0-9])`+regexp.QuoteMeta(sub)+`($|[^a-z0-9])`).MatchString(text) {
				continue
			}
			out = append(out, r.c.Cite)
			if why == "" {
				why = "the decision \"" + titleOrID(r.c) + "\" covers " + sub + ": a person taps it"
			}
			break
		}
	}
	return out, why, nil
}

// StaffingLine is one role without an agent and what says an agent would help (SB-8007).
type StaffingLine struct {
	// Space is the role's space, on the company-wide list and in planning (SB-8104).
	Space      string   `json:"space,omitempty"`
	Role       string   `json:"role"`
	Gated      []string `json:"procedures_passed"` // its procedures that passed their gate
	Triggers   int      `json:"responsibilities_with_triggers"`
	Minutes    int      `json:"minutes_declared"`
	Open       int      `json:"open_items"`
	Missing    int      `json:"missing_this_month,omitempty"` // SB-8205
	Suggest    string   `json:"suggest,omitempty"`            // a job agent of the release
	SuggestWhy string   `json:"suggest_why,omitempty"`
	// Over says demand ahead passes the role's hands (SB-8605, SB-9004), with why.
	Over      bool     `json:"over_capacity,omitempty"`
	OverKnown []string `json:"over_known,omitempty"`
}

// StaffingList is GET /v1/spaces/NAME/staffing.
type StaffingList struct {
	Space  string         `json:"space"`
	Lines  []StaffingLine `json:"lines"`
	Method string         `json:"method"`
}

// StaffingMethod is how the staffing list is worked out.
const StaffingMethod = "each role with no agent and at least one procedure that passed its gate, ranked by those procedures, then the minutes they declare, then its responsibilities with triggers; the job agent suggested is the one of the space's template whose description shares the most words with the role's responsibilities"

// Staffing is space name's roles where an agent would help next, for its stewards (SB-8007).
func (x Stewards) Staffing(ctx context.Context, s tenancy.Scope, name string) (StaffingList, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return StaffingList{}, err
	}
	return x.staffing(ctx, name)
}

// staffing is space name's staffing list, for a reader already checked.
func (x Stewards) staffing(ctx context.Context, name string) (StaffingList, error) {
	out := StaffingList{Space: name, Lines: []StaffingLine{}, Method: StaffingMethod}
	cand, err := x.candidates(ctx, []string{name}, RecordRole)
	if err != nil {
		return StaffingList{}, err
	}
	template := ""
	if x.Agent.SpaceOf != nil {
		if sp, found, err := x.Agent.SpaceOf(ctx, SpaceKey(name)); err == nil && found {
			template = sp.Template
		}
	}
	var items []WorkItem
	if x.Work != nil {
		if items, err = x.Work.WorkIn(ctx, x.Agent.Tenant, name); err != nil {
			return StaffingList{}, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
		}
	}
	now := x.Now().UTC()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	missingNow, err := x.missing(ctx, name, month, month.AddDate(0, 1, 0)) // SB-8205
	if err != nil {
		return StaffingList{}, err
	}
	over := map[string]DemandLine{} // SB-9004: demand ahead joins the list
	if in, err := x.drillInput(ctx, name, now); err == nil {
		if cases, err := x.history(ctx, name, now.AddDate(0, 0, -7*HistoryWeeks)); err == nil {
			known, err := x.knownDates(ctx, name, now)
			if err != nil {
				return StaffingList{}, err
			}
			for _, l := range ForecastDemand(in.Roles, cases, now, known...) {
				if l.Over {
					over[l.Role] = l
				}
			}
		}
	}
	for _, r := range cand {
		m, ok := ParseRole(r.c.Text, r.c.SourceID)
		if !ok || m.Agent != "" {
			continue
		}
		lines, err := x.coverage(ctx, name, m)
		if err != nil {
			return StaffingList{}, err
		}
		l := StaffingLine{Space: name, Role: m.Name}
		if d, ok := over[m.Name]; ok {
			l.Over, l.OverKnown = true, d.Known
		}
		words := ""
		for _, c := range lines {
			words += " " + c.Text
			if len(c.Triggers) > 0 {
				l.Triggers++
			}
			if c.Procedure != "" && c.Covered == CoverAgent {
				l.Gated = append(l.Gated, c.Procedure)
				l.Minutes += x.procedureMinutes(ctx, name, x.procedureDoc(ctx, name, c.Procedure))
			}
		}
		if len(l.Gated) == 0 {
			continue
		}
		for _, w := range items {
			if w.Role == m.Name && w.Open() {
				l.Open++
			}
		}
		for _, ml := range missingNow {
			if ml.Role == m.Name {
				l.Missing += ml.Total
			}
		}
		best := 0.0
		for _, j := range JobCatalog {
			if j.Template != template {
				continue
			}
			if sc := wordShare(words, j.Does); sc > best {
				best, l.Suggest, l.SuggestWhy = sc, j.Name, j.Does
			}
		}
		out.Lines = append(out.Lines, l)
	}
	sort.Slice(out.Lines, func(i, j int) bool {
		a, b := out.Lines[i], out.Lines[j]
		if len(a.Gated) != len(b.Gated) {
			return len(a.Gated) > len(b.Gated)
		}
		if a.Minutes != b.Minutes {
			return a.Minutes > b.Minutes
		}
		if a.Triggers != b.Triggers {
			return a.Triggers > b.Triggers
		}
		return a.Role < b.Role
	})
	return out, nil
}

// procedureDoc is the document key (KIND:ID) of space name's procedure called proc, "" for none.
func (x Stewards) procedureDoc(ctx context.Context, name, proc string) string {
	cand, err := x.candidates(ctx, []string{name}, RecordProcedure)
	if err != nil {
		return ""
	}
	for _, r := range cand {
		if procName(r.c.SourceID, r.fm) == proc {
			return r.key
		}
	}
	return ""
}
