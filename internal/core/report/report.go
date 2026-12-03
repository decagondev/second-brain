// Package report is the weekly leadership report and the usage API's numbers
// (sb-observability(7), Weekly leadership report; SB-606). Counts only, never content.
package report

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/approvals"
	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/health"
	"example.com/second-brain/internal/core/notify"
)

// Source reads one week of a cell's records.
// TreeSource is a Source that knows each space's department (SB-3905).
type TreeSource interface {
	ParentOf(space string) string
}

type Source interface {
	Traces(ctx context.Context, tenant string, from, to time.Time) ([]ask.Trace, error)
	Drafts(ctx context.Context, tenant string, from, to time.Time) (used, discarded int, err error)
	Actions(ctx context.Context, tenant string, from, to time.Time) ([]approvals.Action, error)
	Seats(ctx context.Context, tenant string) (int, error)
	Tokens(ctx context.Context, tenant string, from, to time.Time) (input, output int, err error)
}

// QuestionSource is a source that also has questions to stewards (SB-1704).
type QuestionSource interface {
	StewardQuestions(ctx context.Context, tenant string, from, to time.Time) ([]ask.StewardQuestion, error)
}

// FeedbackSource is a source that also has feedback, for usage by space (SB-3506).
type FeedbackSource interface {
	FeedbackBetween(ctx context.Context, tenant string, from, to time.Time) ([]ask.Feedback, error)
}

// ChangeSource is a source that knows which documents changed, by space (SB-1708).
type ChangeSource interface {
	ChangedDocs(ctx context.Context, tenant string, from, to time.Time) (map[string]int, error)
}

// Price is the release's price per million tokens.
type Price struct{ InputPerM, OutputPerM float64 }

// Report is one week.
type Report struct {
	Tenant        string    `json:"tenant"`
	Week          string    `json:"week"` // 2027-W10
	From, To      time.Time `json:"-"`
	ActiveUsers   int       `json:"active_users"`
	Seats         int       `json:"seats"`
	ActivePerSeat float64   `json:"active_per_seat"`
	Asks          int       `json:"asks"`
	Searches      int       `json:"searches"` // searches without the model (SB-1701)
	// SmallAsks are the asks the small model answered (SB-4405); tiered is any ask with a
	// tier, so the line shows only on a cell with a small model.
	SmallAsks int  `json:"small_asks,omitempty"`
	tiered    bool `json:"-"`
	// Limited is asks refused for asks_per_minute (SB-2305), never counted as asks.
	Limited int `json:"limited"`
	// Questions to stewards asked and answered this week, by space (SB-1704), never their text.
	QuestionsAsked    map[string]int `json:"questions_asked,omitempty"`
	QuestionsAnswered map[string]int `json:"questions_answered,omitempty"`
	// Changed documents this week by space, never rebuilt versions (SB-1708).
	Changed         map[string]int `json:"changed,omitempty"`
	CitedAnswerRate float64        `json:"cited_answer_rate"`
	// Stale counts the cited answers that rested mostly on stale cites (SB-2807).
	Stale ask.StaleCount `json:"stale_answers"`
	// Spaces is usage by space (SB-3506): fewer than 5 asks shows only that.
	Spaces []ask.SpaceUsage `json:"spaces,omitempty"`
	// Adoption is who asked of the seats, this week and last, by space (SB-3804).
	Adoption        *Adoption      `json:"adoption,omitempty"`
	Gaps            map[string]int `json:"gaps"`
	DraftsUsed      int            `json:"drafts_used"`
	DraftsDiscarded int            `json:"drafts_discarded"`
	Actions         map[string]int `json:"actions"`
	// Notify is the notify job's last run when the report was made (SB-2607); counts only.
	Notify *notify.RunRecord `json:"notify,omitempty"`
	// Prompt is the 95th percentile of input tokens per model call this week and the week
	// before (SB-2906).
	Prompt *health.Prompt `json:"prompt,omitempty"`
	// AnswerTime is seconds per answer this week and last (SB-3205).
	AnswerTime *health.AnswerTime `json:"answer_time,omitempty"`
	// AnswerParts is where answer time goes, part by part (SB-6406).
	AnswerParts *health.AnswerParts `json:"answer_parts,omitempty"`
	TokensIn    int                 `json:"tokens_in"`
	TokensOut   int                 `json:"tokens_out"`
	SpendUSD    float64             `json:"spend_usd"`
}

// WeekOf is the ISO week label and its Monday-to-Monday UTC bounds.
func WeekOf(t time.Time) (string, time.Time, time.Time) {
	d := t.UTC()
	from := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
	for from.Weekday() != time.Monday {
		from = from.AddDate(0, 0, -1)
	}
	y, w := from.ISOWeek()
	return fmt.Sprintf("%d-W%02d", y, w), from, from.AddDate(0, 0, 7)
}

// ParseWeek reads "2027-W10".
func ParseWeek(s string) (time.Time, time.Time, error) {
	var y, w int
	if _, err := fmt.Sscanf(s, "%d-W%d", &y, &w); err != nil || w < 1 || w > 53 {
		return time.Time{}, time.Time{}, fmt.Errorf("report: week must be like 2027-W10")
	}
	jan4 := time.Date(y, 1, 4, 0, 0, 0, 0, time.UTC) // always in ISO week 1
	mon := jan4
	for mon.Weekday() != time.Monday {
		mon = mon.AddDate(0, 0, -1)
	}
	from := mon.AddDate(0, 0, 7*(w-1))
	return from, from.AddDate(0, 0, 7), nil
}

// countAsk counts one answer: its tier and gap; it says whether any claim was cited.
func (r *Report) countAsk(t ask.Trace) bool {
	r.Asks++
	r.tiered = r.tiered || t.Tier != ""
	if t.Tier == ask.TierSmall {
		r.SmallAsks++
	}
	if t.Response.Notice != nil {
		r.Gaps[*t.Response.Notice]++
	}
	for _, c := range t.Response.Answer.Claims {
		if !c.Uncited && len(c.Cites) > 0 {
			return true
		}
	}
	return false
}

// Build computes one week.
func Build(ctx context.Context, src Source, tenant string, from, to time.Time, price Price) (Report, error) {
	label, _, _ := WeekOf(from)
	r := Report{Tenant: tenant, Week: label, From: from, To: to, Gaps: map[string]int{}, Actions: map[string]int{}}
	traces, err := src.Traces(ctx, tenant, from, to)
	if err != nil {
		return r, err
	}
	active := map[string]bool{}
	cited := 0
	for _, t := range withoutWelcomes(traces) {
		if t.Response.Agent == ask.AgentSearch {
			r.Searches++
			active[t.User] = true
			continue
		}
		if t.Response.Agent == ask.AgentLimited {
			r.Limited++
			continue
		}
		active[t.User] = true
		if r.countAsk(t) {
			cited++
		}
	}
	r.Stale = ask.StaleShare(traces, "")
	if fs, ok := src.(FeedbackSource); ok {
		fbs, err := fs.FeedbackBetween(ctx, tenant, from, to.Add(7*24*time.Hour))
		if err != nil {
			return r, err
		}
		r.Spaces = usageBySpace(src, traces, fbs)
	}
	if r.Asks > 0 {
		r.CitedAnswerRate = float64(cited) / float64(r.Asks)
	}
	if qs, ok := src.(QuestionSource); ok {
		got, err := qs.StewardQuestions(ctx, tenant, from, to)
		if err != nil {
			return r, err
		}
		r.QuestionsAsked, r.QuestionsAnswered = map[string]int{}, map[string]int{}
		for _, q := range got {
			sp := strings.TrimPrefix(q.Space, "spc_")
			r.QuestionsAsked[sp]++
			if q.Reply != nil {
				r.QuestionsAnswered[sp]++
			}
		}
	}
	if cs, ok := src.(ChangeSource); ok {
		if r.Changed, err = cs.ChangedDocs(ctx, tenant, from, to); err != nil {
			return r, err
		}
	}
	if r.DraftsUsed, r.DraftsDiscarded, err = src.Drafts(ctx, tenant, from, to); err != nil {
		return r, err
	}
	acts, err := src.Actions(ctx, tenant, from, to)
	if err != nil {
		return r, err
	}
	for _, a := range acts {
		r.Actions["proposed"]++
		switch a.State {
		case approvals.Ran:
			r.Actions["ran_with_receipt"]++
			r.Actions["approved"]++
		case approvals.DidNotRun:
			r.Actions["did_not_run"]++
			r.Actions["approved"]++
		case approvals.Rejected:
			r.Actions["rejected"]++
		case approvals.Expired:
			r.Actions["expired"]++
		case approvals.Drafted, approvals.PendingApproval, approvals.Approved, approvals.Executing:
			// still in flight: counted as proposed only
		}
	}
	if r.Seats, err = src.Seats(ctx, tenant); err != nil {
		return r, err
	}
	r.ActiveUsers = len(active)
	if r.Seats > 0 {
		r.ActivePerSeat = float64(r.ActiveUsers) / float64(r.Seats)
	}
	before, err := src.Traces(ctx, tenant, from.AddDate(0, 0, -7), from)
	if err != nil {
		return r, err
	}
	r.Adoption = AdoptionOf(traces, before, r.Seats)
	if ns, ok := src.(NotifySource); ok {
		rec, found, err := ns.LastNotify(ctx)
		if err != nil {
			return r, err
		}
		if found {
			r.Notify = &rec
		}
	}
	if ps, ok := src.(PromptSource); ok {
		week, err := ps.InputTokens(ctx, tenant, from, to)
		if err != nil {
			return r, err
		}
		before, err := ps.InputTokens(ctx, tenant, from.AddDate(0, 0, -7), from)
		if err != nil {
			return r, err
		}
		r.Prompt = health.PromptFrom(week, before)
	}
	if as, ok := src.(AnswerSource); ok {
		week, err := as.AnswerMillis(ctx, tenant, from, to)
		if err != nil {
			return r, err
		}
		before, err := as.AnswerMillis(ctx, tenant, from.AddDate(0, 0, -7), from)
		if err != nil {
			return r, err
		}
		r.AnswerTime = health.AnswerFrom(week, before)
	}
	r.AnswerParts = answerParts(ctx, src, tenant, from, to, r.AnswerTime != nil && r.AnswerTime.Warning) // SB-6406
	if r.TokensIn, r.TokensOut, err = src.Tokens(ctx, tenant, from, to); err != nil {
		return r, err
	}
	r.SpendUSD = float64(r.TokensIn)/1e6*price.InputPerM + float64(r.TokensOut)/1e6*price.OutputPerM
	return r, nil
}

// Markdown is the report as sent: numbers only, no links to content.
func (r Report) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Second Brain weekly report: %s, %s\n\n", r.Tenant, r.Week)
	fmt.Fprintf(&b, "| Measure | This week |\n|---|---|\n")
	fmt.Fprintf(&b, "| Weekly active users per seat | %d of %d (%.0f%%) |\n", r.ActiveUsers, r.Seats, 100*r.ActivePerSeat)
	if r.Adoption != nil {
		fmt.Fprintf(&b, "| Adoption | %s |\n", r.Adoption.line())
	}
	fmt.Fprintf(&b, "| Asks | %d |\n", r.Asks)
	fmt.Fprintf(&b, "| Searches | %d |\n", r.Searches)
	if r.tiered && r.Asks > 0 {
		fmt.Fprintf(&b, "| Asks on the small model | %d (%.0f%%) |\n", r.SmallAsks, 100*float64(r.SmallAsks)/float64(r.Asks))
	}
	fmt.Fprintf(&b, "| Asks refused by the per-person limit | %d |\n", r.Limited)
	fmt.Fprintf(&b, "| Cited-answer rate | %.0f%% |\n", 100*r.CitedAnswerRate)
	share := 0.0
	if r.Stale.Answers > 0 {
		share = 100 * float64(r.Stale.Stale) / float64(r.Stale.Answers)
	}
	fmt.Fprintf(&b, "| Answers resting on stale sources | %d of %d cited answers (%.0f%%) |\n", r.Stale.Stale, r.Stale.Answers, share)
	kinds := make([]string, 0, len(r.Gaps))
	for k := range r.Gaps {
		kinds = append(kinds, k)
	}
	sort.Slice(kinds, func(i, j int) bool {
		return r.Gaps[kinds[i]] > r.Gaps[kinds[j]] || (r.Gaps[kinds[i]] == r.Gaps[kinds[j]] && kinds[i] < kinds[j])
	})
	gaps := make([]string, len(kinds))
	for i, k := range kinds {
		gaps[i] = fmt.Sprintf("%s %d", k, r.Gaps[k])
	}
	if len(gaps) == 0 {
		gaps = []string{"none"}
	}
	fmt.Fprintf(&b, "| Gaps | %s |\n", strings.Join(gaps, ", "))
	if len(r.Spaces) > 0 {
		parts := make([]string, len(r.Spaces))
		for i, u := range r.Spaces {
			name := u.Space
			if u.Parent != "" {
				name = u.Parent + " / " + u.Space
			}
			if u.FewerThan5 {
				parts[i] = name + " fewer than 5 asks"
				continue
			}
			parts[i] = fmt.Sprintf("%s %d asks, %.0f%% found nothing, %.0f%% helpful", name, *u.Asks, 100**u.FoundNothing, 100**u.Helpful)
		}
		fmt.Fprintf(&b, "| Usage by space | %s |\n", strings.Join(parts, "; "))
	}
	if len(r.QuestionsAsked) > 0 {
		sps := make([]string, 0, len(r.QuestionsAsked))
		for k := range r.QuestionsAsked {
			sps = append(sps, k)
		}
		sort.Strings(sps)
		parts := make([]string, len(sps))
		for i, k := range sps {
			parts[i] = fmt.Sprintf("%s %d of %d", k, r.QuestionsAnswered[k], r.QuestionsAsked[k])
		}
		fmt.Fprintf(&b, "| Questions to stewards answered | %s |\n", strings.Join(parts, ", "))
	}
	if len(r.Changed) > 0 {
		sps := make([]string, 0, len(r.Changed))
		for k := range r.Changed {
			sps = append(sps, k)
		}
		sort.Strings(sps)
		parts := make([]string, len(sps))
		for i, k := range sps {
			parts[i] = fmt.Sprintf("%s %d", k, r.Changed[k])
		}
		fmt.Fprintf(&b, "| Documents changed | %s |\n", strings.Join(parts, ", "))
	}
	ratio := "n/a"
	if r.DraftsDiscarded > 0 {
		ratio = fmt.Sprintf("%.1f to 1", float64(r.DraftsUsed)/float64(r.DraftsDiscarded))
	}
	fmt.Fprintf(&b, "| Drafts used / discarded | %d / %d (%s) |\n", r.DraftsUsed, r.DraftsDiscarded, ratio)
	fmt.Fprintf(&b, "| Actions | %d proposed, %d approved, %d rejected, %d expired, %d ran with a receipt, %d did not run |\n",
		r.Actions["proposed"], r.Actions["approved"], r.Actions["rejected"], r.Actions["expired"], r.Actions["ran_with_receipt"], r.Actions["did_not_run"])
	fmt.Fprintf(&b, "| Spend | $%.2f (%d input, %d output tokens) |\n", r.SpendUSD, r.TokensIn, r.TokensOut)
	if p := r.Prompt; p != nil {
		grew := ""
		if p.Warning {
			grew = ", growing"
		}
		fmt.Fprintf(&b, "| Input tokens per model call (95th percentile) | %d (last week %d%s) |\n", p.P95, p.P95Before, grew)
	}
	if a := r.AnswerTime; a != nil {
		slower := ""
		if a.Warning {
			slower = ", slower"
		}
		fmt.Fprintf(&b, "| Seconds per answer (95th percentile) | %.1f (last week %.1f%s) |\n", a.P95Seconds, a.P95SecondsBefore, slower)
	}
	if p := r.AnswerParts; p != nil && p.Slowest != "" { // SB-6406
		for _, x := range p.Parts {
			if x.Part == p.Slowest {
				fmt.Fprintf(&b, "| Part of an answer that grew most | %s: %d ms (last week %d ms) |\n", x.Part, x.P95Ms, x.P95MsBefore)
			}
		}
	}
	if n := r.Notify; n != nil {
		state := ""
		if n.Error || n.Failed > 0 {
			state = ", failed"
		}
		fmt.Fprintf(&b, "| Notifications | last run %s by %s%s: %d sent, %d skipped, %d failed |\n", n.At.UTC().Format("2006-01-02 15:04 UTC"), n.Via, state, n.Sent, n.Skipped, n.Failed)
	}
	return b.String()
}

// AnswerSource is a Source that keeps each answer's duration (SB-3205).
type AnswerSource interface {
	AnswerMillis(ctx context.Context, tenant string, from, to time.Time) ([]int, error)
}

// PromptSource is a Source that keeps each model call's input tokens (SB-2906).
type PromptSource interface {
	InputTokens(ctx context.Context, tenant string, from, to time.Time) ([]int, error)
}

// NotifySource is a Source that keeps the notify job's last run (SB-2607).
type NotifySource interface {
	LastNotify(ctx context.Context) (notify.RunRecord, bool, error)
}

// Weekly builds last week's report and delivers it (Monday 07:00 UTC, to the approver
// groups through the cell's notification adapter).
func Weekly(ctx context.Context, src Source, tenant string, now time.Time, price Price, deliver func(ctx context.Context, markdown string) error) (Report, error) {
	_, thisMonday, _ := WeekOf(now)
	r, err := Build(ctx, src, tenant, thisMonday.AddDate(0, 0, -7), thisMonday, price)
	if err != nil {
		return r, err
	}
	return r, deliver(ctx, r.Markdown())
}

// usageBySpace is usage by space (SB-3506), each team under its department when src knows
// the tree (SB-3905).
func usageBySpace(src Source, traces []ask.Trace, fbs []ask.Feedback) []ask.SpaceUsage {
	rows := ask.UsageBySpace(traces, ask.Helpful(fbs))
	if ts, ok := src.(TreeSource); ok {
		rows = ask.Nest(rows, ts.ParentOf)
	}
	return rows
}

// withoutWelcomes leaves out welcome briefs' traces: no model ran, so they are no ask
// (SB-4006); and asks in a space kept apart, the help and sample spaces (LAW-50).
func withoutWelcomes(ts []ask.Trace) []ask.Trace {
	out := make([]ask.Trace, 0, len(ts))
	for _, t := range ts {
		if t.Response.Agent != ask.AgentWelcome && !ask.Apart(t.Space) {
			out = append(out, t)
		}
	}
	return out
}

// answerParts is where answer time went this week and the week before (SB-6406); nil when
// the traces can't be read or none was timed.
func answerParts(ctx context.Context, src Source, tenant string, from, to time.Time, warn bool) *health.AnswerParts {
	ts, err := src.Traces(ctx, tenant, from.AddDate(0, 0, -7), to)
	if err != nil {
		return nil
	}
	var week, before []map[string]int
	for _, t := range ts {
		switch {
		case len(t.Times) == 0 || t.Stopped:
		case t.At.Before(from):
			before = append(before, t.Times)
		default:
			week = append(week, t.Times)
		}
	}
	return health.AnswerPartsFrom(ask.TimeParts, week, before, warn)
}
