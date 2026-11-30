package ask

import (
	"context"
	"fmt"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ingest"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// The monthly business review and the update to everyone (sb-departments(7), Dates, risks
// and reports; SB-6805, SB-6806). Both are drafted by code from what one steward can open,
// every line naming the documents it came from, with the highest label among them; both
// wait for a steward, who edits and publishes them. The update keeps only the review's
// lines every member of the space can open.

// The drafts' kinds, and what marks them.
const (
	DraftBusinessReview = "business-review"
	DraftCompanyUpdate  = "company-update"
	AgentBusinessReview = "business-review"
)

// The review's sections, in order.
const (
	ReviewScorecard = "Scorecard"
	ReviewGoals     = "Goals and key results"
	ReviewBudget    = "Budget against actual"
	ReviewRisks     = "Top risks"
	ReviewDates     = "Dates in the next 90 days"
	ReviewDecisions = "Decisions"
	ReviewIssues    = "Open issues"
	ReviewStaff     = "AI staff" // SB-7705
)

// DraftLine is one line of a drafted review or update, with the documents it came from
// (KIND:ID): the update keeps a line only when everyone can open all of them.
type DraftLine struct {
	Section string   `json:"section"`
	Text    string   `json:"text"`
	Sources []string `json:"sources,omitempty"`
}

// reviewBuilder collects a review's lines by section.
type reviewBuilder struct{ lines []DraftLine }

func (b *reviewBuilder) add(section, text string, sources ...string) {
	n := 0
	for _, l := range b.lines {
		if l.Section == section {
			n++
		}
	}
	if n >= MaxAgendaLines {
		return
	}
	b.lines = append(b.lines, DraftLine{Section: section, Text: strings.Join(strings.Fields(text), " "), Sources: uniq(sources)})
}

// linesText is lines as a draft's text, by section in order.
func linesText(lines []DraftLine, order []string, label string) string {
	var out []string
	for _, sec := range order {
		var ls []string
		for _, l := range lines {
			if l.Section == sec {
				ls = append(ls, "- "+l.Text)
			}
		}
		if len(ls) > 0 {
			out = append(out, "## "+sec+"\n"+strings.Join(ls, "\n"))
		}
	}
	t := strings.Join(out, "\n\n")
	if ll := LabelLine(label); ll != "" && t != "" {
		t = ll + "\n\n" + t
	}
	if r := []rune(t); len(r) > MaxReply {
		t = string(r[:MaxReply-1]) + "…"
	}
	return t
}

var reviewOrder = []string{ReviewScorecard, ReviewGoals, ReviewBudget, ReviewRisks, ReviewDates, ReviewDecisions, ReviewIssues, ReviewStaff}

// DraftReview drafts space name's business review for the month before now as s (one of
// its stewards) and puts it in its queue (SB-6805). accounting is the QuickBooks connector's
// kind, "" for none.
func (x Stewards) DraftReview(ctx context.Context, s tenancy.Scope, name, accounting string, now time.Time) (StewardQuestion, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return StewardQuestion{}, err
	}
	var b reviewBuilder
	sc, err := x.Scorecard(ctx, s, name)
	if err != nil {
		return StewardQuestion{}, err
	}
	for _, r := range sc.Metrics {
		if r.Latest == nil {
			continue
		}
		state := "on target"
		if !*r.Green {
			state = "off target"
		}
		refs, err := x.metricRefs(ctx, r)
		if err != nil {
			return StewardQuestion{}, err
		}
		b.add(ReviewScorecard, fmt.Sprintf("%s: %s %s against %s (%s) [%s]", r.Title, formatNumber(*r.Latest), r.Unit, formatNumber(r.Target), state, r.Title), append(refs, r.key)...)
	}
	gs, err := x.Goals(ctx, s, name)
	if err != nil {
		return StewardQuestion{}, err
	}
	for _, g := range flatGoals(gs.Quarters) {
		if g.Status == "done" {
			continue
		}
		srcs := []string{g.key}
		line := g.Title
		if g.Status != "" {
			line += " (" + g.Status + ")"
		}
		if krl := keyResultLine(g.KeyResults); krl != "" {
			line += ". " + strings.TrimPrefix(krl, "Its key results, computed by code: ")
			for _, kr := range g.KeyResults {
				if kr.Cite != "" {
					srcs = append(srcs, docOf(kr.Cite))
				}
			}
		}
		b.add(ReviewGoals, line+" ["+g.Title+"]", srcs...)
	}
	if accounting != "" {
		if err := x.budgetLines(ctx, s, accounting, now, &b); err != nil {
			return StewardQuestion{}, err
		}
	}
	rs, err := x.Risks(ctx, s, name)
	if err != nil {
		return StewardQuestion{}, err
	}
	for i, r := range rs.Risks {
		if i == 5 {
			break
		}
		b.add(ReviewRisks, fmt.Sprintf("%s: score %d of 25 [%s]", r.Title, r.Score, r.Title), r.key)
	}
	for _, sp := range x.branchOf(ctx, s, name, true) { // the branch's dates, each space's own
		cal, err := x.CalendarOf(ctx, s, sp)
		if err != nil {
			return StewardQuestion{}, err
		}
		for _, it := range cal.Items {
			where := ""
			if sp != name {
				where = ", " + sp
			}
			b.add(ReviewDates, fmt.Sprintf("%s: %s (%s%s) [%s]", it.Date, it.Title, strings.ReplaceAll(it.Kind, "_", " "), where, it.Title), it.Doc)
		}
	}
	heads, _, err := x.headlines(ctx, s, name, now.AddDate(0, -1, 0))
	if err != nil {
		return StewardQuestion{}, err
	}
	for _, h := range heads {
		if isDecision(h) {
			b.add(ReviewDecisions, h.Title+" ["+h.Title+"]", h.Kind+":"+h.SourceID)
		}
	}
	iss, err := x.Issues(ctx, s, name)
	if err != nil {
		return StewardQuestion{}, err
	}
	for i, it := range iss.Open {
		if i == 5 {
			break
		}
		b.add(ReviewIssues, it.Text) // a queue item, no document: the update leaves it out
	}
	staff, err := x.staffLines4Review(ctx, name, now) // SB-7705: counted by code, no document
	if err != nil {
		return StewardQuestion{}, err
	}
	for _, l := range staff {
		b.add(ReviewStaff, l)
	}
	if relied, err := x.Relied(ctx, s, name); err == nil { // SB-8003: the five sources the staff used most
		for i, r := range relied.Sources {
			if i == 5 {
				break
			}
			b.add(ReviewStaff, fmt.Sprintf("Relied on %d times: %s", r.Acts, r.Title))
		}
	}
	var all []string
	for _, l := range b.lines {
		all = append(all, l.Sources...)
	}
	label, err := x.Agent.labelOf(ctx, uniq(all))
	if err != nil {
		return StewardQuestion{}, err
	}
	month := now.AddDate(0, -1, 0).Format("2006-01")
	text := linesText(b.lines, reviewOrder, label)
	if text == "" {
		text = "Nothing to review for " + month + " that you can open."
	}
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: firstLine("Business review: " + name + ", " + month),
		Space: SpaceKey(name), At: x.Now().UTC(), Thread: &SavedThread{Text: text, Agent: AgentBusinessReview, Kind: DraftBusinessReview, Release: x.Agent.Release,
			Sources: uniq(all), Lines: b.lines}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: sq.ID, State: "drafted",
		PayloadSHA256: hashOf(text), Reason: "business review drafted", Space: name}); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return sq, x.Store.PutStewardQuestion(ctx, sq)
}

// metricRefs are the documents a metric's kept value was counted from.
func (x Stewards) metricRefs(ctx context.Context, r MetricRow) ([]string, error) {
	if x.Agent.Scores == nil {
		return nil, nil
	}
	snaps, err := x.Agent.Scores.MetricSnapshots(ctx, x.Agent.Tenant, SpaceKey(r.Space))
	if err != nil {
		return nil, fmt.Errorf("%w: metrics: %v", ErrUnavailable, err)
	}
	return snaps[r.key].Refs, nil
}

// budgetLines are last month's profit and loss lines that a budget names, each with its
// budget, and the month's totals, as s may open them.
func (x Stewards) budgetLines(ctx context.Context, s tenancy.Scope, conn string, now time.Time, b *reviewBuilder) error {
	month := now.AddDate(0, -1, 0).Format("2006-01")
	reports, err := x.Agent.monthlyReports(ctx, s, conn)
	if err != nil {
		return err
	}
	actual, ok := reports[month]
	if !ok {
		return nil
	}
	report := conn + ":reports/ProfitAndLoss/" + month
	lk, ok := x.Agent.Index.(ports.DocLookup)
	if !ok {
		return nil
	}
	all, err := lk.Docs(ctx, x.Agent.Tenant, ports.DocQuery{Under: []ports.SourceRef{{Kind: conn, ID: "budgets/"}}})
	if err != nil {
		return fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	budgets, err := x.Agent.openDocs(ctx, s, latest(all))
	if err != nil {
		return err
	}
	for _, l := range strings.Split(actual, "\n") {
		k, v, ok := strings.Cut(l, ":")
		n, isNum := cellNumber(v)
		if !ok || !isNum {
			continue
		}
		for key, bt := range budgets {
			if bv, ok := lineValue(bt, k); ok {
				period, _ := lineText(bt, "Period")
				b.add(ReviewBudget, fmt.Sprintf("%s: %s in %s, against a budget of %s for %s", strings.TrimSpace(k), formatNumber(n), month, formatNumber(bv), period), report, key)
			}
		}
		if lk := norm(k); lk == "total income" || lk == "total expenses" || lk == "net income" {
			b.add(ReviewBudget, fmt.Sprintf("%s: %s in %s", strings.TrimSpace(k), formatNumber(n), month), report)
		}
	}
	return nil
}

// labelOf is the highest label among documents (KIND:ID) as indexed now.
func (a Agent) labelOf(ctx context.Context, keys []string) (string, error) {
	lk, ok := a.Index.(ports.DocLookup)
	if !ok || len(keys) == 0 {
		return "", nil
	}
	refs := make([]ports.SourceRef, 0, len(keys))
	for _, k := range keys {
		kind, id, _ := strings.Cut(k, ":")
		refs = append(refs, ports.SourceRef{Kind: kind, ID: id})
	}
	cs, err := lk.Docs(ctx, a.Tenant, ports.DocQuery{Refs: refs})
	if err != nil {
		return "", fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	best := ""
	for _, c := range latest(cs) {
		best = ingest.Highest(best, c.Label)
	}
	return best, nil
}

// MaxUpdateAudience is the most members an update to everyone checks, one by one.
const MaxUpdateAudience = 1000

// DraftUpdate is a steward drafting an update for everyone in space name from its
// published business review id (SB-6806): each line kept only when every member can open
// every document it came from now; the rest are counted. The draft waits in the queue.
func (x Stewards) DraftUpdate(ctx context.Context, s tenancy.Scope, name, id string) (StewardQuestion, int, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return StewardQuestion{}, 0, err
	}
	q, err := x.question(ctx, name, id)
	if err != nil {
		return StewardQuestion{}, 0, err
	}
	if q.Thread == nil || q.Thread.Kind != DraftBusinessReview || q.Reply == nil || q.Reply.Note == "" {
		return StewardQuestion{}, 0, fmt.Errorf("%w: draft an update from a business review once it is published", ErrInvalid)
	}
	if x.Members == nil || x.ScopeOf == nil {
		return StewardQuestion{}, 0, fmt.Errorf("%w: this cell can't check a space's audience", ErrUnavailable)
	}
	members, err := x.Members(ctx, SpaceKey(name))
	if err != nil {
		return StewardQuestion{}, 0, fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
	}
	if len(members) > MaxUpdateAudience {
		return StewardQuestion{}, 0, fmt.Errorf("%w: a space of more than %d members", ErrInvalid, MaxUpdateAudience)
	}
	var scopes []tenancy.Scope
	for _, m := range members {
		ms, ok, err := x.ScopeOf(ctx, m)
		if err != nil {
			return StewardQuestion{}, 0, fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
		}
		if ok {
			scopes = append(scopes, ms)
		}
	}
	var kept []DraftLine
	left := 0
	for _, l := range q.Thread.Lines {
		if len(l.Sources) == 0 {
			left++
			continue
		}
		everyone := true
		for _, ms := range scopes {
			open, err := x.Agent.openAll(ctx, ms, l.Sources)
			if err != nil {
				return StewardQuestion{}, 0, err
			}
			if !open {
				everyone = false
				break
			}
		}
		if everyone {
			kept = append(kept, l)
		} else {
			left++
		}
	}
	var all []string
	for _, l := range kept {
		all = append(all, l.Sources...)
	}
	label, err := x.Agent.labelOf(ctx, uniq(all))
	if err != nil {
		return StewardQuestion{}, 0, err
	}
	text := linesText(kept, reviewOrder, label)
	if text == "" {
		text = "Nothing in the review can go to everyone in the space."
	}
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: firstLine(strings.Replace(q.Question, "Business review", "Update for everyone", 1)),
		Space: SpaceKey(name), At: x.Now().UTC(), Thread: &SavedThread{Text: text, Agent: AgentBusinessReview, Kind: DraftCompanyUpdate, Release: x.Agent.Release,
			Sources: uniq(all), Lines: kept}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: sq.ID, State: "drafted",
		PayloadSHA256: hashOf(text), Reason: fmt.Sprintf("update for everyone drafted, %d lines left out", left), Space: name}); err != nil {
		return StewardQuestion{}, 0, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return sq, left, x.Store.PutStewardQuestion(ctx, sq)
}
