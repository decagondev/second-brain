package ask

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// Problem briefs, team agreements and the team health check (sb-departments(7), Decide
// and change; SB-7006, SB-7007). A brief is drafted by code from what the steward can open:
// the issue, the numbers it touches, documents a search finds for it, marked as found and
// not checked, and the open questions. An agreement is a document saying how fast one team
// answers another's requests; the brain measures it by code on both teams' scorecards. A
// health check asks a team eight plain statements each quarter and keeps only its totals,
// shown from five answers (LAW-36).

// DraftProblemBrief is a problem brief's draft kind.
const DraftProblemBrief = "brief"

// BriefIssue drafts a one-page brief for issue id of space name, as s (one of its
// stewards), and puts it in the queue (SB-7006).
func (x Stewards) BriefIssue(ctx context.Context, s tenancy.Scope, name, id string) (StewardQuestion, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return StewardQuestion{}, err
	}
	q, err := x.question(ctx, name, id)
	if err != nil {
		return StewardQuestion{}, err
	}
	if q.Issue == nil {
		return StewardQuestion{}, fmt.Errorf("%w: not an issue", ErrInvalid)
	}
	var b reviewBuilder
	b.add("What's wrong", q.Question)
	// The numbers it touches: the metric that proposed it, and metrics whose names it uses.
	sc, err := x.Scorecard(ctx, s, name)
	if err != nil {
		return StewardQuestion{}, err
	}
	words := strings.Fields(norm(q.Question))
	for _, r := range sc.Metrics {
		touches := strings.HasSuffix(q.Issue.From, r.key)
		for _, w := range words {
			touches = touches || (len(w) > 3 && (w == norm(r.Title) || w == r.name))
		}
		if !touches || r.Latest == nil {
			continue
		}
		refs, err := x.metricRefs(ctx, r)
		if err != nil {
			return StewardQuestion{}, err
		}
		line := fmt.Sprintf("%s: %s %s against a target of %s, computed by code [%s]", r.Title, formatNumber(*r.Latest), r.Unit, formatNumber(r.Target), r.Title)
		if len(r.Points) > 1 {
			line += fmt.Sprintf("; %s the period before", formatNumber(r.Points[len(r.Points)-2].Value))
		}
		b.add("The numbers", line, append(refs, r.key)...)
	}
	// Possible causes: what a search for it finds, as the steward, marked as found.
	res, err := x.Agent.Search(ctx, s, SearchRequest{Query: cut(q.Question, 300)})
	if err != nil {
		return StewardQuestion{}, err
	}
	for i, r := range res.Results {
		if i == 3 {
			break
		}
		b.add("Possible causes", fmt.Sprintf("Found by a search, not checked: %s [%s]", r.Title, r.Title), docOf(r.Cite))
	}
	if res.Refused > 0 {
		b.add("Possible causes", fmt.Sprintf("and %d documents you can't open", res.Refused))
	}
	b.add("Options", "To fill in: two or three ways to fix it, and what each costs.")
	b.add("Open questions", "To fill in: what you'd need to know to choose.")
	var all []string
	for _, l := range b.lines {
		all = append(all, l.Sources...)
	}
	label, err := x.Agent.labelOf(ctx, uniq(all))
	if err != nil {
		return StewardQuestion{}, err
	}
	text := linesText(b.lines, []string{"What's wrong", "The numbers", "Possible causes", "Options", "Open questions"}, label)
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: firstLine("Brief: " + q.Question), Space: SpaceKey(name), At: x.Now().UTC(),
		Thread: &SavedThread{Text: text, Agent: "problem-brief", Kind: DraftProblemBrief, Release: x.Agent.Release, Doc: "issue:" + id, Sources: uniq(all), Lines: b.lines}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: sq.ID, State: "drafted", PayloadSHA256: hashOf(text),
		Reason: "problem brief drafted for an issue", Space: name}); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return sq, x.Store.PutStewardQuestion(ctx, sq)
}

// RecordAgreement is an agreement's record type.
const RecordAgreement = "agreement"

// AgreementMeta is what an agreement's front matter says: requests of category from space
// From to space To get a first reply within days working days.
type AgreementMeta struct {
	From, To, Category string
	Days               int
}

// ParseAgreement reads an agreement; problems say what is missing.
func ParseAgreement(text string) (AgreementMeta, []string, bool) {
	fm := frontMatter(text)
	if !strings.EqualFold(fm["type"], RecordAgreement) {
		return AgreementMeta{}, nil, false
	}
	a := AgreementMeta{From: strings.ToLower(strings.TrimSpace(fm["from"])), To: strings.ToLower(strings.TrimSpace(fm["to"])), Category: strings.TrimSpace(fm["category"])}
	var problems []string
	if n, ok := cellNumber(fm["first_reply_days"]); ok && n >= 1 && n <= 30 && n == float64(int(n)) {
		a.Days = int(n)
	} else {
		problems = append(problems, "first_reply_days must be a whole number of working days, 1 to 30")
	}
	if a.From == "" || a.To == "" || a.From == a.To {
		problems = append(problems, "from and to must name two spaces")
	}
	return a, problems, true
}

// AgreementRow is one agreement on a scorecard: of the requests of its category from From
// to To in the last 28 days, how many got a first reply within its days; counted by code.
type AgreementRow struct {
	Cite     string `json:"cite"`
	Title    string `json:"title"`
	From     string `json:"from"`
	To       string `json:"to"`
	Category string `json:"category,omitempty"`
	Days     int    `json:"days"`
	Met      int    `json:"met"`
	Total    int    `json:"total"`
	Green    bool   `json:"green"`
}

// agreements are the agreements space name is a side of, from either space, each s may
// open, measured now.
func (x Stewards) agreements(ctx context.Context, s tenancy.Scope, name string) ([]AgreementRow, error) {
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	var cand []record
	for _, sp := range names {
		cs, err := x.candidates(ctx, []string{sp}, RecordAgreement)
		if err != nil {
			return nil, err
		}
		for _, r := range cs {
			if a, problems, _ := ParseAgreement(r.c.Text); len(problems) == 0 && (a.From == name || a.To == name) {
				cand = append(cand, r)
			}
		}
	}
	open, _, err := x.Agent.allowedRecords(ctx, s, cand)
	if err != nil {
		return nil, err
	}
	var out []AgreementRow
	for _, r := range open {
		a, _, _ := ParseAgreement(r.c.Text)
		met, total, err := x.measureAgreement(ctx, a)
		if err != nil {
			return nil, err
		}
		out = append(out, AgreementRow{Cite: r.c.Cite, Title: titleOrID(r.c), From: a.From, To: a.To, Category: a.Category, Days: a.Days, Met: met, Total: total,
			Green: total == 0 || float64(met) >= 0.9*float64(total)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Title < out[j].Title })
	return out, nil
}

// measureAgreement counts the requests to a.To in the last 28 days from a member of a.From,
// of its category, and those with a first reply (or claim) within a.Days working days.
func (x Stewards) measureAgreement(ctx context.Context, a AgreementMeta) (int, int, error) {
	if x.Members == nil {
		return 0, 0, nil
	}
	emails, err := x.Members(ctx, SpaceKey(a.From))
	if err != nil {
		return 0, 0, nil //nolint:nilerr // a space the cell doesn't have sends nothing
	}
	from := map[string]bool{}
	for _, e := range emails {
		if x.Owner == nil {
			break
		}
		if id, ok, err := x.Owner(ctx, e); err == nil && ok {
			from[id] = true
		}
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(a.To))
	if err != nil {
		return 0, 0, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	now := x.Now()
	met, total := 0, 0
	for _, q := range qs {
		if q.Request == nil || !from[q.Asker] || now.Sub(q.At) > 28*24*time.Hour || (a.Category != "" && !strings.EqualFold(q.Request.Category, a.Category)) {
			continue
		}
		total++
		first := time.Time{}
		if q.Reply != nil {
			first = q.Reply.At
		}
		if !q.FirstClaim.IsZero() && (first.IsZero() || q.FirstClaim.Before(first)) {
			first = q.FirstClaim
		}
		if !first.IsZero() && !first.After(AddWorkingDays(q.At, a.Days, x.Zone)) {
			met++
		}
	}
	return met, total, nil
}

// The health check (SB-7007).
const (
	MinHealthAnswers = 5
	HealthGreen      = "green"
	HealthAmber      = "amber"
	HealthRed        = "red"
)

// HealthStatements are the eight plain statements a team rates each quarter.
var HealthStatements = []string{
	"The work is clear",
	"We can ask each other for help",
	"We deliver what we say we will",
	"We learn from our mistakes",
	"We have what we need to do the work",
	"Our meetings are worth the time",
	"Decisions are clear and stick",
	"I'd recommend this team to a friend",
}

// HealthRound is one quarter of a space's health check as the cell keeps it: each
// statement's counts of green, amber and red, how many comments were left, and who has
// answered (user ids), never what anyone answered (LAW-36).
type HealthRound struct {
	Quarter  string   `json:"quarter"`
	Counts   [][3]int `json:"counts"`
	Comments int      `json:"comments"`
	Answered []string `json:"answered"`
	Proposed []int    `json:"proposed,omitempty"` // statements that proposed an issue
}

// HealthStore keeps each space's health check rounds, newest last.
type HealthStore interface {
	HealthRounds(ctx context.Context, tenant, space string) ([]HealthRound, error)
	PutHealthRounds(ctx context.Context, tenant, space string, rs []HealthRound) error
}

// HealthAnswer is POST /v1/spaces/NAME/health-check: a rating for each statement, in order.
type HealthAnswer struct {
	Ratings []string `json:"ratings"`
	Comment string   `json:"comment"`
}

// AnswerHealth records a member's answers to this quarter's health check of space name:
// only the counts move and the member is marked as having answered; their ratings and
// comment are never kept (LAW-36). Once a quarter.
func (x Stewards) AnswerHealth(ctx context.Context, s tenancy.Scope, name string, in HealthAnswer) error {
	if err := x.member(ctx, s, name); err != nil {
		return err
	}
	if x.Health == nil || x.HealthOn == nil || !x.HealthOn(name) {
		return fmt.Errorf("%w: space %s runs no health check", ErrInvalid, name)
	}
	if len(in.Ratings) != len(HealthStatements) || len([]rune(in.Comment)) > MaxInput {
		return fmt.Errorf("%w: rate each of the %d statements green, amber or red", ErrInvalid, len(HealthStatements))
	}
	idx := make([]int, len(in.Ratings))
	for i, r := range in.Ratings {
		switch strings.ToLower(strings.TrimSpace(r)) {
		case HealthGreen:
			idx[i] = 0
		case HealthAmber:
			idx[i] = 1
		case HealthRed:
			idx[i] = 2
		default:
			return fmt.Errorf("%w: rate each of the %d statements green, amber or red", ErrInvalid, len(HealthStatements))
		}
	}
	q := quarterOf(x.Now().In(zoneOr(x.Zone)))
	rs, err := x.Health.HealthRounds(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return fmt.Errorf("%w: health: %v", ErrUnavailable, err)
	}
	if rs, err = RecordHealth(rs, q, s.User(), idx, strings.TrimSpace(in.Comment) != ""); err != nil {
		return err
	}
	if err := x.Health.PutHealthRounds(ctx, x.Agent.Tenant, SpaceKey(name), rs); err != nil {
		return fmt.Errorf("%w: health: %v", ErrUnavailable, err)
	}
	_, err = x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: SpaceKey(name), State: "answered", Reason: "health check answered", Space: name})
	return err
}

// RecordHealth is rounds with user's answers for quarter added (ratings: 0 green, 1 amber,
// 2 red, one per statement): only each statement's counts move, the comment is a count,
// and the user is marked as having answered, nothing else; a second answer in a quarter is
// refused. At most 8 quarters are kept (LAW-36).
func RecordHealth(rounds []HealthRound, quarter, user string, ratings []int, comment bool) ([]HealthRound, error) {
	if len(ratings) != len(HealthStatements) {
		return nil, fmt.Errorf("%w: rate each of the %d statements", ErrInvalid, len(HealthStatements))
	}
	rs := append([]HealthRound(nil), rounds...)
	if len(rs) == 0 || rs[len(rs)-1].Quarter != quarter {
		rs = append(rs, HealthRound{Quarter: quarter, Counts: make([][3]int, len(HealthStatements)), Answered: []string{}})
	}
	cur := rs[len(rs)-1]
	cur.Counts = append([][3]int(nil), cur.Counts...)
	cur.Answered = append([]string(nil), cur.Answered...)
	if contains(cur.Answered, user) {
		return nil, fmt.Errorf("%w: you have answered this quarter's check", ErrInvalid)
	}
	for i, k := range ratings {
		if k < 0 || k > 2 {
			return nil, fmt.Errorf("%w: a rating is green, amber or red", ErrInvalid)
		}
		cur.Counts[i][k]++
	}
	if comment {
		cur.Comments++
	}
	cur.Answered = append(cur.Answered, user)
	sort.Strings(cur.Answered) // in no order that says who answered when
	rs[len(rs)-1] = cur
	if len(rs) > 8 {
		rs = rs[len(rs)-8:]
	}
	return rs, nil
}

// TotalsOf is a round as it may be shown to anyone (LAW-36).
func TotalsOf(r HealthRound) HealthTotals { return totalsOf(r) }

// HealthTotals are one quarter's totals as anyone sees them: nil counts below
// MinHealthAnswers answers.
type HealthTotals struct {
	Quarter  string   `json:"quarter"`
	Answers  int      `json:"answers"`
	Counts   [][3]int `json:"counts,omitempty"`
	Comments int      `json:"comments,omitempty"`
	Enough   bool     `json:"enough"`
}

// HealthView is GET /v1/spaces/NAME/health-check for a member.
type HealthView struct {
	Space      string         `json:"space"`
	Statements []string       `json:"statements"`
	Quarter    string         `json:"quarter"`
	Answered   bool           `json:"answered"`
	Rounds     []HealthTotals `json:"rounds"`
}

// totalsOf is a round as it may be shown: counts only from MinHealthAnswers answers.
func totalsOf(r HealthRound) HealthTotals {
	t := HealthTotals{Quarter: r.Quarter, Answers: len(r.Answered), Enough: len(r.Answered) >= MinHealthAnswers}
	if t.Enough {
		t.Counts, t.Comments = r.Counts, r.Comments
	}
	return t
}

// HealthOf is space name's health check for one of its members: this quarter's statements,
// whether they answered, and every round's totals from enough answers.
func (x Stewards) HealthOf(ctx context.Context, s tenancy.Scope, name string) (HealthView, error) {
	if err := x.member(ctx, s, name); err != nil {
		return HealthView{}, err
	}
	if x.Health == nil || x.HealthOn == nil || !x.HealthOn(name) {
		return HealthView{}, fmt.Errorf("%w: space %s runs no health check", ErrInvalid, name)
	}
	rs, err := x.Health.HealthRounds(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return HealthView{}, fmt.Errorf("%w: health: %v", ErrUnavailable, err)
	}
	v := HealthView{Space: name, Statements: HealthStatements, Quarter: quarterOf(x.Now().In(zoneOr(x.Zone))), Rounds: []HealthTotals{}}
	for _, r := range rs {
		if r.Quarter == v.Quarter {
			v.Answered = contains(r.Answered, s.User())
		}
		v.Rounds = append(v.Rounds, totalsOf(r))
	}
	return v, nil
}

// ProposeHealthIssues proposes an issue for each statement of this quarter's check that
// more than half of at least MinHealthAnswers answers rated red, once a statement and
// quarter (the business tick).
func (x Stewards) ProposeHealthIssues(ctx context.Context, name string) (int, error) {
	if x.Health == nil || x.HealthOn == nil || !x.HealthOn(name) {
		return 0, nil
	}
	rs, err := x.Health.HealthRounds(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil || len(rs) == 0 {
		return 0, err
	}
	cur := rs[len(rs)-1]
	if len(cur.Answered) < MinHealthAnswers {
		return 0, nil
	}
	n := 0
	for i, c := range cur.Counts {
		if 2*c[2] <= len(cur.Answered) {
			continue
		}
		ok, err := x.ProposeIssue(ctx, name, fmt.Sprintf("health:%s:%d", cur.Quarter, i), fmt.Sprintf("The team's health check: most rated \"%s\" red in %s", HealthStatements[i], cur.Quarter))
		if err != nil {
			return n, err
		}
		if ok {
			n++
		}
	}
	return n, nil
}
