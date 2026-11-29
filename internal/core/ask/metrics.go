package ask

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/retrieve"
	"example.com/second-brain/internal/core/tenancy"
)

// Metrics (sb-departments(7), Run the week; SB-6601, SB-6602): a document with type: metric
// names a number a team runs on, its owner and target, and where the number lives. The
// value is computed by code, never by a model (LAW-14): each week, as the metric's owner,
// from a sheet, QuickBooks report lines, CRM records, tickets or the brain's own counts.
// Only numbers and the documents they were counted from are kept. Someone who can't open
// the metric or every document its value was counted from sees it counted, never its value
// (LAW-35).

// The values a metric's front matter may take.
var (
	MetricUnits      = []string{"count", "percent", "currency", "days"}
	MetricDirections = []string{"up", "down"}
	MetricCadences   = []string{"weekly", "monthly"}
	MetricSources    = []string{"sheet", "quickbooks", "hubspot", "tickets", "brain", "formula"}
	MetricOps        = []string{OpSum, OpCount, OpAverage, OpMin, OpMax, "last"}
	// BrainMeasures are the brain's own counts a metric may track, for its space.
	BrainMeasures = []string{"requests_overdue", "questions_open", "goals_at_risk", "first_reply_days", "policy_read_share", "found_nothing"}
)

// MetricPeriods is how many weeks (or months) a metric keeps and a scorecard shows.
const MetricPeriods = 13

// MetricMeta is what a metric's front matter says.
type MetricMeta struct {
	Owner, Unit, Direction, Cadence, Source string
	Target                                  float64
	// Params are the source's own keys: sheet, column, op, date_column, where, connector,
	// report, line, object, field, label, status, measure.
	Params map[string]string
}

// ParseMetric reads a metric's front matter: ok is false for a document that isn't a
// metric, and problems say what is missing or wrong, for its owner. A metric with a
// problem is never shown with a value.
func ParseMetric(text string) (MetricMeta, []string, bool) {
	fm := frontMatter(text)
	if !strings.EqualFold(fm["type"], RecordMetric) {
		return MetricMeta{}, nil, false
	}
	m := MetricMeta{Owner: strings.ToLower(fm["owner"]), Unit: strings.ToLower(fm["unit"]), Direction: strings.ToLower(fm["direction"]),
		Cadence: strings.ToLower(fm["cadence"]), Source: strings.ToLower(fm["source"]), Params: map[string]string{}}
	for _, k := range []string{"sheet", "sheet_name", "column", "op", "date_column", "where", "connector", "report", "line", "object", "field", "label", "status", "measure", "formula"} {
		if v := strings.TrimSpace(fm[k]); v != "" {
			m.Params[k] = v
		}
	}
	if m.Unit == "" {
		m.Unit = "count"
	}
	if m.Direction == "" {
		m.Direction = "up"
	}
	if m.Cadence == "" {
		m.Cadence = "weekly"
	}
	var problems []string
	if m.Owner == "" {
		problems = append(problems, "owner is missing")
	}
	if !contains(MetricUnits, m.Unit) {
		problems = append(problems, "unit must be one of "+strings.Join(MetricUnits, ", "))
	}
	if !contains(MetricDirections, m.Direction) {
		problems = append(problems, "direction must be up or down")
	}
	if !contains(MetricCadences, m.Cadence) {
		problems = append(problems, "cadence must be weekly or monthly")
	}
	if t, ok := cellNumber(fm["target"]); ok {
		m.Target = t
	} else {
		problems = append(problems, "target must be a number")
	}
	problems = append(problems, sourceProblems(&m)...)
	return m, problems, true
}

func sourceProblems(m *MetricMeta) []string {
	p := m.Params
	need := func(keys ...string) []string {
		var out []string
		for _, k := range keys {
			if p[k] == "" {
				out = append(out, k+" is missing for source "+m.Source)
			}
		}
		return out
	}
	op := strings.ToLower(p["op"])
	switch m.Source {
	case "sheet":
		if op == "" {
			op = OpSum
		}
		out := need("sheet")
		if op != OpCount {
			out = append(out, need("column")...)
		}
		if !contains(MetricOps, op) {
			out = append(out, "op must be one of "+strings.Join(MetricOps, ", "))
		}
		p["op"] = op
		return out
	case "quickbooks":
		if p["report"] == "" {
			p["report"] = "ProfitAndLoss"
		}
		if p["connector"] == "" {
			p["connector"] = "accounting"
		}
		m.Cadence = "monthly"
		return need("line")
	case "hubspot":
		if op == "" {
			op = OpCount
		}
		if p["connector"] == "" {
			p["connector"] = "crm"
		}
		out := need("object")
		if op != OpCount {
			out = append(out, need("field")...)
		}
		if op != OpCount && op != OpSum {
			out = append(out, "op must be count or sum")
		}
		p["op"] = op
		return out
	case "tickets":
		if p["status"] == "" {
			p["status"] = "open"
		}
		out := need("connector")
		if p["status"] != "open" && p["status"] != "closed" {
			out = append(out, "status must be open or closed")
		}
		return out
	case "formula": // SB-6905: computed from other metrics of the space
		if p["formula"] == "" {
			return need("formula")
		}
		if _, _, err := ParseFormula(p["formula"]); err != nil {
			return []string{err.Error()}
		}
		return nil
	case "brain":
		if !contains(BrainMeasures, p["measure"]) {
			return []string{"measure must be one of " + strings.Join(BrainMeasures, ", ")}
		}
		return nil
	case "":
		return []string{"source is missing"}
	}
	return []string{"source must be one of " + strings.Join(MetricSources, ", ")}
}

// MetricPoint is one week's (or month's) value.
type MetricPoint struct {
	Period string  `json:"period"` // YYYY-Www or YYYY-MM
	Value  float64 `json:"value"`
}

// MetricSnapshot is what the brain keeps of one metric: its values, newest last, and the
// documents they were counted from (KIND:ID). Numbers and ids only, never text.
type MetricSnapshot struct {
	Doc    string        `json:"doc"`
	Points []MetricPoint `json:"points"`
	Refs   []string      `json:"refs,omitempty"`
	At     time.Time     `json:"at"`
}

// MetricStore keeps each space's metric snapshots, by the metric's KIND:ID.
type MetricStore interface {
	MetricSnapshots(ctx context.Context, tenant, space string) (map[string]MetricSnapshot, error)
	PutMetricSnapshots(ctx context.Context, tenant, space string, m map[string]MetricSnapshot) error
}

// PeriodOf is t's week (YYYY-Www, ISO) or month (YYYY-MM).
func PeriodOf(t time.Time, cadence string) string {
	if cadence == "monthly" {
		return t.Format("2006-01")
	}
	y, w := t.ISOWeek()
	return fmt.Sprintf("%d-W%02d", y, w)
}

// lastPeriods are the MetricPeriods periods ending with now's, oldest first.
func lastPeriods(now time.Time, cadence string) []string {
	out := make([]string, 0, MetricPeriods)
	for i := MetricPeriods - 1; i >= 0; i-- {
		t := now.AddDate(0, 0, -7*i)
		if cadence == "monthly" {
			t = time.Date(now.Year(), now.Month(), 1, 12, 0, 0, 0, time.UTC).AddDate(0, -i, 0)
		}
		out = append(out, PeriodOf(t, cadence))
	}
	return out
}

// Green says whether value meets a metric's target in its direction.
func (m MetricMeta) Green(v float64) bool {
	if m.Direction == "down" {
		return v <= m.Target
	}
	return v >= m.Target
}

// MetricRow is one metric on a scorecard, as the person who looks may see it.
type MetricRow struct {
	Cite      string        `json:"cite"`
	Title     string        `json:"title"`
	URL       string        `json:"url,omitempty"`
	Space     string        `json:"space"`
	Owner     string        `json:"owner"`
	Unit      string        `json:"unit"`
	Direction string        `json:"direction"`
	Cadence   string        `json:"cadence"`
	Target    float64       `json:"target"`
	Points    []MetricPoint `json:"points"`
	// Latest and Green are the newest value and whether it meets the target; nil before the
	// first value. RedTwice is red in each of the last two periods.
	Latest   *float64 `json:"latest,omitempty"`
	Green    *bool    `json:"green,omitempty"`
	RedTwice bool     `json:"red_twice,omitempty"`
	// Formula is a formula metric's expression, Drivers its top three drivers' shares of
	// its latest change and DriversHidden the drivers the reader can't see, whose shares
	// aren't worked out (SB-6905).
	Formula       string        `json:"formula,omitempty"`
	Drivers       []DriverShare `json:"drivers,omitempty"`
	DriversHidden int           `json:"drivers_hidden,omitempty"`
	// Pace is the value on pace for the quarter's end and OffPace whether it misses the
	// target; Usual is the usual range and OutOfRange whether the latest is outside it
	// (SB-6906).
	Pace       *float64  `json:"pace,omitempty"`
	OffPace    bool      `json:"off_pace,omitempty"`
	Usual      []float64 `json:"usual,omitempty"`
	OutOfRange bool      `json:"out_of_range,omitempty"`
	key        string
	name       string
	meta       MetricMeta
}

// MetricProblem is a metric that can't be shown with a value, for its owner.
type MetricProblem struct {
	Cite    string   `json:"cite"`
	Title   string   `json:"title"`
	Reasons []string `json:"reasons"`
}

// ScorecardResponse is GET /v1/spaces/NAME/scorecard.
type ScorecardResponse struct {
	Space   string      `json:"space"`
	Metrics []MetricRow `json:"metrics"`
	// Hidden counts the metrics the person can't open, or whose value was counted from a
	// document they can't open: counted, never shown (LAW-35).
	Hidden   int             `json:"hidden"`
	Problems []MetricProblem `json:"problems"`
	// ThatWeek is what was published in the space the week a number moved, shown as
	// context, never as a cause; Methods say how each computed signal is worked out
	// (SB-6905, SB-6906).
	ThatWeek *ThatWeek         `json:"that_week,omitempty"`
	Methods  map[string]string `json:"methods"`
	// Agreements are the service agreements the space is a side of, measured by code, and
	// Health its latest health check's totals, shown from enough answers (SB-7006, SB-7007).
	Agreements []AgreementRow `json:"agreements,omitempty"`
	Health     *HealthTotals  `json:"health,omitempty"`
}

// Scorecard is space name's metrics, and its teams' the person is a member of, with their
// last MetricPeriods values against their targets (SB-6603).
func (x Stewards) Scorecard(ctx context.Context, s tenancy.Scope, name string) (ScorecardResponse, error) {
	recs, hidden, err := x.records(ctx, s, name, RecordMetric, true)
	if err != nil {
		return ScorecardResponse{}, err
	}
	out := ScorecardResponse{Space: name, Metrics: []MetricRow{}, Problems: []MetricProblem{}, Hidden: hidden,
		Methods: map[string]string{"drivers": MethodShares, "pace": MethodPace, "usual": MethodRange}}
	snaps := map[string]map[string]MetricSnapshot{}
	var mine map[string]bool
	for _, r := range recs {
		if _, ok := snaps[r.space]; !ok {
			snaps[r.space] = map[string]MetricSnapshot{}
			if x.Agent.Scores != nil {
				if snaps[r.space], err = x.Agent.Scores.MetricSnapshots(ctx, x.Agent.Tenant, SpaceKey(r.space)); err != nil {
					return out, fmt.Errorf("%w: metrics: %v", ErrUnavailable, err)
				}
			}
		}
		row, problems, ok, err := x.Agent.MetricRowOf(ctx, s, r.c, r.space, snaps[r.space][r.key])
		if err != nil {
			return out, err
		}
		if len(problems) > 0 {
			if mine == nil {
				mine = x.emailSet(ctx, s.User())
			}
			if m, _, _ := ParseMetric(r.c.Text); mine[m.Owner] {
				res := x.Agent.result(ctx, nil, r.c)
				out.Problems = append(out.Problems, MetricProblem{Cite: r.c.Cite, Title: res.Title, Reasons: problems})
			}
			continue
		}
		if !ok {
			out.Hidden++
			continue
		}
		out.Metrics = append(out.Metrics, row)
	}
	if out.Agreements, err = x.agreements(ctx, s, name); err != nil { // SB-7006
		return out, err
	}
	if x.Health != nil && x.HealthOn != nil && x.HealthOn(name) { // SB-7007
		rs, err := x.Health.HealthRounds(ctx, x.Agent.Tenant, SpaceKey(name))
		if err != nil {
			return out, fmt.Errorf("%w: health: %v", ErrUnavailable, err)
		}
		if len(rs) > 0 {
			t := totalsOf(rs[len(rs)-1])
			out.Health = &t
		}
	}
	// Driver shares from the rows the reader sees, and what else happened (SB-6905).
	byName := map[string]MetricRow{}
	moved := false
	for _, r := range out.Metrics {
		if r.Space == name {
			byName[r.name] = r
		}
		moved = moved || r.OutOfRange || (r.Green != nil && !*r.Green)
	}
	for i, r := range out.Metrics {
		if r.Formula != "" {
			out.Metrics[i].Drivers, out.Metrics[i].DriversHidden = driverShares(r, byName)
		}
	}
	if moved {
		heads, hidden, err := x.headlines(ctx, s, name, x.Agent.now().Add(-7*24*time.Hour))
		if err != nil {
			return out, err
		}
		tw := &ThatWeek{Note: ThatWeekNote, Items: []WeekItem{}, Hidden: hidden}
		for _, h := range heads {
			tw.Items = append(tw.Items, WeekItem{Title: titleOrID(h), Cite: h.Cite})
		}
		out.ThatWeek = tw
	}
	sort.SliceStable(out.Metrics, func(i, j int) bool {
		if out.Metrics[i].Space != out.Metrics[j].Space {
			return out.Metrics[i].Space == name || (out.Metrics[j].Space != name && out.Metrics[i].Space < out.Metrics[j].Space)
		}
		return out.Metrics[i].Title < out.Metrics[j].Title
	})
	return out, nil
}

// MetricRowOf is metric chunk c (a first chunk) as s may see it, with its kept snapshot:
// problems for a metric with a bad field; ok false when s can't open every document its
// value was counted from now (LAW-35). The metric itself must already have passed the
// checks for s.
func (a Agent) MetricRowOf(ctx context.Context, s tenancy.Scope, c ports.Chunk, space string, snap MetricSnapshot) (MetricRow, []string, bool, error) {
	m, problems, isMetric := ParseMetric(c.Text)
	if !isMetric || len(problems) > 0 {
		return MetricRow{}, problems, false, nil
	}
	if open, err := a.openAll(ctx, s, snap.Refs); err != nil || !open {
		return MetricRow{}, nil, false, err
	}
	res := a.result(ctx, nil, c)
	title := res.Title
	if title == "" {
		title = c.Cite
	}
	row := MetricRow{Cite: c.Cite, Title: title, URL: res.URL, Space: space, Owner: m.Owner, Unit: m.Unit, Direction: m.Direction,
		Cadence: m.Cadence, Target: m.Target, Points: []MetricPoint{}, key: c.Kind + ":" + c.SourceID, meta: m,
		name: metricName(c.SourceID, c.Text), Formula: m.Params["formula"]}
	if snap.Doc == row.key {
		row.Points = append(row.Points, snap.Points...)
	}
	if n := len(row.Points); n > 0 {
		v := row.Points[n-1].Value
		g := m.Green(v)
		row.Latest, row.Green = &v, &g
		row.RedTwice = n >= 2 && !g && !m.Green(row.Points[n-2].Value)
		row.warnings(a.now()) // SB-6906
	}
	return row, nil, true, nil
}

// emailSet is a person's addresses, lower case.
func (x Stewards) emailSet(ctx context.Context, user string) map[string]bool {
	out := map[string]bool{}
	if x.Agent.Emails == nil {
		return out
	}
	es, err := x.Agent.Emails(ctx, user)
	if err != nil {
		return out
	}
	for _, e := range es {
		out[strings.ToLower(e)] = true
	}
	return out
}

// brainMeasure is one of the brain's own counts for space name now (SB-6602), and the
// documents it was counted from: the open requests past due, the open questions, the goals
// at risk or off track (or whose key results are), and the median working days to a first
// reply over the last 28 days; and (SB-6902) the share of the branch's members, in percent,
// who have read the current version of the space's policies they can open, and the asks
// in the space over the last 7 days that found nothing.
func (x Stewards) brainMeasure(ctx context.Context, name, measure string, now time.Time) (float64, []string, bool, error) {
	switch measure {
	case "policy_read_share":
		sts, err := x.policyStatuses(ctx, name)
		if err != nil || len(sts) == 0 {
			return 0, nil, false, err
		}
		read, all := 0, 0
		var refs []string
		for _, st := range sts {
			read += st.ReadCount
			all += st.ReadCount + len(st.NotRead)
			refs = append(refs, st.Doc)
		}
		if all == 0 {
			return 0, nil, false, nil
		}
		sort.Strings(refs)
		return math.Round(1000*float64(read)/float64(all)) / 10, uniq(refs), true, nil
	case "found_nothing":
		if x.Asks == nil {
			return 0, nil, false, nil
		}
		ts, err := x.Asks.Between(ctx, x.Agent.Tenant, now.Add(-7*24*time.Hour), now)
		if err != nil {
			return 0, nil, false, fmt.Errorf("%w: traces: %v", ErrUnavailable, err)
		}
		return float64(FoundNothingBySpace(ts, now.Add(-7*24*time.Hour), now)[SpaceKey(name)]), nil, true, nil
	}
	if measure == "goals_at_risk" {
		lk, ok := x.Agent.Index.(ports.DocLookup)
		if !ok {
			return 0, nil, false, nil
		}
		chunks, err := lk.Docs(ctx, x.Agent.Tenant, ports.DocQuery{Space: SpaceKey(name)})
		if err != nil {
			return 0, nil, false, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
		}
		var refs []string
		for k, c := range firsts(latest(chunks)) {
			if g, ok := ParseGoal(c.Text); ok && (g.Status == "at risk" || g.Status == "off track") {
				refs = append(refs, k)
			}
		}
		sort.Strings(refs)
		return float64(len(refs)), refs, true, nil
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return 0, nil, false, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	var n float64
	var days []int
	for _, q := range qs {
		if q.Space != SpaceKey(name) || (q.Thread != nil && (q.Thread.Agent != "" || q.Thread.Discarded)) || q.Draft != nil || q.Issue != nil || q.Rhythm != nil || q.Project != nil {
			continue
		}
		switch measure {
		case "requests_overdue":
			if q.Request != nil && q.Reply == nil && now.After(q.Request.Due) {
				n++
			}
		case "questions_open":
			if q.Request == nil && q.Reply == nil {
				n++
			}
		case "first_reply_days":
			if q.Reply != nil && now.Sub(q.At) <= 28*24*time.Hour {
				days = append(days, WorkingDays(q.At, q.Reply.At, x.Zone))
			}
		}
	}
	if measure == "first_reply_days" {
		if len(days) == 0 {
			return 0, nil, false, nil
		}
		sort.Ints(days)
		return float64(days[len(days)/2]), nil, true, nil
	}
	return n, nil, true, nil
}

// ComputeMetric is metric c's value now, computed as s (its owner) from its source, merged
// into its kept snapshot: the points this run could compute replace those of the same
// period, the rest are kept, and only the last MetricPeriods remain. A source s can't
// read whole gives no new point.
func (x Stewards) ComputeMetric(ctx context.Context, s tenancy.Scope, c ports.Chunk, space string, was MetricSnapshot, now time.Time) (MetricSnapshot, error) {
	m, problems, ok := ParseMetric(c.Text)
	key := c.Kind + ":" + c.SourceID
	snap := MetricSnapshot{Doc: key, At: now.UTC()}
	if was.Doc == key {
		snap.Points = append(snap.Points, was.Points...)
	}
	if !ok || len(problems) > 0 {
		return snap, nil
	}
	pts, refs, err := x.measure(ctx, s, c, space, m, now)
	if err != nil {
		return snap, err
	}
	snap.Refs = uniq(refs)
	by := map[string]float64{}
	for _, p := range snap.Points {
		by[p.Period] = p.Value
	}
	for _, p := range pts {
		by[p.Period] = math.Round(p.Value*1e6) / 1e6
	}
	periods := make([]string, 0, len(by))
	for p := range by {
		periods = append(periods, p)
	}
	sort.Strings(periods)
	if len(periods) > MetricPeriods {
		periods = periods[len(periods)-MetricPeriods:]
	}
	snap.Points = nil
	for _, p := range periods {
		snap.Points = append(snap.Points, MetricPoint{Period: p, Value: by[p]})
	}
	return snap, nil
}

// measure computes a metric's points from its source, and the documents counted.
func (x Stewards) measure(ctx context.Context, s tenancy.Scope, c ports.Chunk, space string, m MetricMeta, now time.Time) ([]MetricPoint, []string, error) {
	switch m.Source {
	case "sheet":
		return x.Agent.sheetMetric(ctx, s, c, m, now)
	case "quickbooks":
		return x.Agent.reportMetric(ctx, s, m)
	case "hubspot", "tickets":
		return x.Agent.recordsMetric(ctx, s, space, m, now)
	case "formula":
		return x.formulaMetric(ctx, s, space, m)
	case "brain":
		v, refs, ok, err := x.brainMeasure(ctx, space, m.Params["measure"], now)
		if err != nil || !ok {
			return nil, nil, err
		}
		return []MetricPoint{{Period: PeriodOf(now, m.Cadence), Value: v}}, refs, nil
	}
	return nil, nil, nil
}

// sheetMetric reads the sheet a metric names, whole, as s: with a date_column, one value
// for each of the last periods from the rows dated in it; without, one value now.
func (a Agent) sheetMetric(ctx context.Context, s tenancy.Scope, c ports.Chunk, m MetricMeta, now time.Time) ([]MetricPoint, []string, error) {
	kind, id := c.Kind, strings.TrimPrefix(m.Params["sheet"], "/")
	if k, rest, ok := strings.Cut(m.Params["sheet"], ":"); ok && !strings.Contains(k, "/") {
		kind, id = k, strings.TrimPrefix(rest, "/")
	}
	if m.Params["connector"] != "" {
		kind = m.Params["connector"]
	}
	lk, ok := a.Index.(ports.DocLookup)
	if !ok {
		return nil, nil, nil
	}
	all, err := lk.Docs(ctx, a.Tenant, ports.DocQuery{Refs: []ports.SourceRef{{Kind: kind, ID: id}}})
	if err != nil {
		return nil, nil, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	all = latest(all)
	if len(all) == 0 {
		return nil, nil, nil
	}
	chunks, err := a.sheetChunks(ctx, s, all[0].Cite)
	if err != nil || len(chunks) == 0 {
		return nil, nil, err
	}
	text, whole := wholeText(chunks)
	if !whole {
		return nil, nil, nil
	}
	var sh *sheet
	for _, x := range sheetsOf(text) {
		if m.Params["sheet_name"] == "" || norm(x.Name) == norm(m.Params["sheet_name"]) {
			x := x
			sh = &x
			break
		}
	}
	if sh == nil {
		return nil, nil, nil
	}
	plan := tablePlan{Op: m.Params["op"], Column: m.Params["column"]}
	if col, val, ok := strings.Cut(m.Params["where"], "="); ok {
		plan.Where = []TableFilter{{Column: strings.TrimSpace(col), Equals: strings.TrimSpace(val)}}
	}
	refs := []string{kind + ":" + id}
	dc := m.Params["date_column"]
	if dc == "" {
		v, ok := sheetValue(*sh, plan)
		if !ok {
			return nil, refs, nil
		}
		return []MetricPoint{{Period: PeriodOf(now, m.Cadence), Value: v}}, refs, nil
	}
	col := columnOf(sh.Rows[0], dc)
	if col < 0 {
		return nil, refs, nil
	}
	buckets := map[string][][]string{}
	for _, row := range sh.Rows[1:] {
		if t, ok := dateOf(cell(row, col)); ok {
			p := PeriodOf(t, m.Cadence)
			buckets[p] = append(buckets[p], row)
		}
	}
	var out []MetricPoint
	for _, p := range lastPeriods(now, m.Cadence) {
		rows, ok := buckets[p]
		if !ok {
			continue
		}
		if v, ok := sheetValue(sheet{Name: sh.Name, Rows: append([][]string{sh.Rows[0]}, rows...)}, plan); ok {
			out = append(out, MetricPoint{Period: p, Value: v})
		}
	}
	return out, refs, nil
}

// sheetValue is a plan's value over a sheet: the table tool's operations, and last, the
// column's value in the last row that has a number.
func sheetValue(sh sheet, p tablePlan) (float64, bool) {
	if p.Op != "last" {
		r, ok := runTable(sh, p)
		return r.Value, ok
	}
	col := columnOf(sh.Rows[0], p.Column)
	if col < 0 {
		return 0, false
	}
	for i := len(sh.Rows) - 1; i >= 1; i-- {
		if v, ok := cellNumber(cell(sh.Rows[i], col)); ok {
			return v, true
		}
	}
	return 0, false
}

// dateOf reads a cell as a date: YYYY-MM-DD, with or without a time after it.
func dateOf(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if len(s) >= 10 {
		if t, err := time.Parse("2006-01-02", s[:10]); err == nil {
			return t.Add(12 * time.Hour), true
		}
	}
	return time.Time{}, false
}

// reportMetric reads a QuickBooks report line, one value a month, from each month's
// report s may open.
func (a Agent) reportMetric(ctx context.Context, s tenancy.Scope, m MetricMeta) ([]MetricPoint, []string, error) {
	lk, ok := a.Index.(ports.DocLookup)
	if !ok {
		return nil, nil, nil
	}
	conn := m.Params["connector"]
	all, err := lk.Docs(ctx, a.Tenant, ports.DocQuery{Under: []ports.SourceRef{{Kind: conn, ID: "reports/" + m.Params["report"] + "/"}}})
	if err != nil {
		return nil, nil, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	docs, err := a.openDocs(ctx, s, latest(all))
	if err != nil {
		return nil, nil, err
	}
	var out []MetricPoint
	var refs []string
	for key, text := range docs {
		month := key[strings.LastIndex(key, "/")+1:]
		if _, err := time.Parse("2006-01", month); err != nil {
			continue
		}
		if v, ok := lineValue(text, m.Params["line"]); ok {
			out = append(out, MetricPoint{Period: month, Value: v})
			refs = append(refs, key)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Period < out[j].Period })
	sort.Strings(refs)
	return out, refs, nil
}

// recordsMetric counts (or sums) the CRM records or tickets the metric's space holds that
// s may open now, one value for now.
func (a Agent) recordsMetric(ctx context.Context, s tenancy.Scope, space string, m MetricMeta, now time.Time) ([]MetricPoint, []string, error) {
	lk, ok := a.Index.(ports.DocLookup)
	if !ok {
		return nil, nil, nil
	}
	all, err := lk.Docs(ctx, a.Tenant, ports.DocQuery{Space: SpaceKey(space)})
	if err != nil {
		return nil, nil, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	var mine []ports.Chunk
	for _, c := range latest(all) {
		if c.Kind != m.Params["connector"] {
			continue
		}
		if m.Source == "hubspot" && !strings.HasPrefix(c.SourceID, m.Params["object"]+"/") {
			continue
		}
		mine = append(mine, c)
	}
	docs, err := a.openDocs(ctx, s, mine)
	if err != nil {
		return nil, nil, err
	}
	keys := make([]string, 0, len(docs))
	for k := range docs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var v float64
	var refs []string
	for _, k := range keys {
		text := docs[k]
		if m.Source == "tickets" {
			if l := m.Params["label"]; l != "" && !IsIncident(text, []string{l}) {
				continue
			}
			if IsClosed(text) != (m.Params["status"] == "closed") {
				continue
			}
			v++
			refs = append(refs, k)
			continue
		}
		if col, val, ok := strings.Cut(m.Params["where"], "="); ok {
			if got, _ := lineText(text, col); norm(got) != norm(val) {
				continue
			}
		}
		if m.Params["op"] == OpSum {
			n, ok := lineValue(text, m.Params["field"])
			if !ok {
				continue
			}
			v += n
		} else {
			v++
		}
		refs = append(refs, k)
	}
	return []MetricPoint{{Period: PeriodOf(now, m.Cadence), Value: v}}, refs, nil
}

// openDocs are the whole texts of chunks' documents that s may open now, each version's
// every chunk checked, by KIND:ID: a document with any chunk closed is left out.
func (a Agent) openDocs(ctx context.Context, s tenancy.Scope, chunks []ports.Chunk) (map[string]string, error) {
	out := map[string]string{}
	if len(chunks) == 0 {
		return out, nil
	}
	who, err := a.who(ctx, s)
	if err != nil {
		return nil, err
	}
	res, err := retrieve.Allowed(ctx, s, who, a.Auth, chunks, len(chunks))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	total, open := map[string]int{}, map[string][]ports.Chunk{}
	for _, c := range chunks {
		total[c.Kind+":"+c.SourceID]++
	}
	for _, c := range res.Context {
		k := c.Kind + ":" + c.SourceID
		open[k] = append(open[k], c)
	}
	for k, cs := range open {
		if len(cs) != total[k] {
			continue
		}
		if text, whole := wholeText(cs); whole {
			out[k] = text
		}
	}
	return out, nil
}

// lineText is the value of a "Name: value" line, matched case and space blind.
func lineText(text, name string) (string, bool) {
	for _, l := range strings.Split(text, "\n") {
		k, v, ok := strings.Cut(l, ":")
		if ok && norm(k) == norm(name) && norm(name) != "" {
			return strings.TrimSpace(v), true
		}
	}
	return "", false
}

// lineValue is a "Name: value" line's value as a number.
func lineValue(text, name string) (float64, bool) {
	v, ok := lineText(text, name)
	if !ok {
		return 0, false
	}
	return cellNumber(v)
}

// metricPassage is the passage an answer about a metric carries: its newest computed
// value, the period it is for and its target, with the metric's own cite (SB-6601). The
// model quotes it; it never computes it.
func metricPassage(row MetricRow, c ports.Chunk) ports.Chunk {
	ch := c
	ch.ID = "metric_" + c.ID
	ch.Section = ""
	v := "no value yet"
	if row.Latest != nil {
		v = formatNumber(*row.Latest) + " " + row.Unit + " for " + row.Points[len(row.Points)-1].Period
	}
	ch.Text = fmt.Sprintf("Metric %s (computed by code, not written by a person or a model): %s, against a target of %s %s.",
		row.Title, v, formatNumber(row.Target), row.Unit)
	return ch
}

// isMetricChunk is a metric document's first chunk.
func isMetricChunk(c ports.Chunk) bool { return recordType(c) == RecordMetric }

// metricPassages are the passages for the metric documents among allowed, as s may see
// their values; a metric whose value s can't see gets none.
func (a Agent) metricPassages(ctx context.Context, s tenancy.Scope, allowed []ports.Chunk) ([]ports.Chunk, error) {
	if a.Scores == nil {
		return nil, nil
	}
	var out []ports.Chunk
	seen := map[string]bool{}
	for _, c := range allowed {
		k := c.Kind + ":" + c.SourceID
		if !isMetricChunk(c) || seen[k] {
			continue
		}
		seen[k] = true
		space := ""
		for _, sp := range c.Spaces {
			space = sp
			break
		}
		if space == "" {
			continue
		}
		snaps, err := a.Scores.MetricSnapshots(ctx, a.Tenant, space)
		if err != nil {
			return nil, fmt.Errorf("%w: metrics: %v", ErrUnavailable, err)
		}
		row, problems, ok, err := a.MetricRowOf(ctx, s, c, strings.TrimPrefix(space, "spc_"), snaps[k])
		if err != nil {
			return nil, err
		}
		if ok && len(problems) == 0 {
			out = append(out, metricPassage(row, c))
		}
	}
	return out, nil
}

// KeyResult is one key result of a goal: a metric and its quarter target (SB-6604).
type KeyResult struct {
	Metric   string   `json:"metric"`
	Cite     string   `json:"cite,omitempty"`
	Target   float64  `json:"target"`
	Latest   *float64 `json:"latest,omitempty"`
	Met      bool     `json:"met"`
	RedTwice bool     `json:"red_twice,omitempty"`
	// Hidden is a key result whose metric the person can't see: named only as it was
	// written in the goal, with no value (LAW-35).
	Hidden bool `json:"hidden,omitempty"`
}

// MaxKeyResults is the most key results a goal has.
const MaxKeyResults = 5

// keyResultsOf reads a goal's key_results: "Metric title=quarter target, …", at most
// MaxKeyResults; an item with no number is left out.
func keyResultsOf(v string) []KeyResult {
	var out []KeyResult
	for _, it := range listOf(v) {
		name, t, ok := strings.Cut(it, "=")
		if !ok {
			continue
		}
		n, ok := cellNumber(t)
		if !ok || strings.TrimSpace(name) == "" {
			continue
		}
		out = append(out, KeyResult{Metric: strings.TrimSpace(name), Target: n})
		if len(out) == MaxKeyResults {
			break
		}
	}
	return out
}

// fillKeyResults gives each key result its metric's row from rows (matched by title or the
// end of its source id), met against its quarter target in the metric's direction.
func fillKeyResults(krs []KeyResult, rows []MetricRow) []KeyResult {
	for i, kr := range krs {
		krs[i].Hidden = true
		for _, r := range rows {
			if norm(r.Title) != norm(kr.Metric) && !strings.HasSuffix(norm(r.key), norm(kr.Metric)) {
				continue
			}
			krs[i].Hidden, krs[i].Cite, krs[i].Latest, krs[i].RedTwice = false, r.Cite, r.Latest, r.RedTwice
			if r.Latest != nil {
				krs[i].Met = MetricMeta{Direction: r.Direction, Target: kr.Target}.Green(*r.Latest)
			}
			break
		}
	}
	return krs
}

// keyResultLine is a goal's key results as one line of a check-in's question.
func keyResultLine(krs []KeyResult) string {
	var parts []string
	for _, kr := range krs {
		if kr.Hidden || kr.Latest == nil {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s is %s against a quarter target of %s", kr.Metric, formatNumber(*kr.Latest), formatNumber(kr.Target)))
	}
	if len(parts) == 0 {
		return ""
	}
	return "Its key results, computed by code: " + strings.Join(parts, "; ") + "."
}

// atRisk says whether any visible key result has been red two periods running.
func atRisk(krs []KeyResult) bool {
	for _, kr := range krs {
		if kr.RedTwice && !kr.Hidden {
			return true
		}
	}
	return false
}

// CSV is the scorecard as the person sees it: one row a metric and period.
func (r ScorecardResponse) CSV() []byte {
	var b strings.Builder
	b.WriteString("space,metric,owner,unit,direction,target,period,value,on_target\n")
	q := func(s string) string {
		if strings.ContainsAny(s, ",\"\n") || strings.HasPrefix(s, "=") || strings.HasPrefix(s, "+") || strings.HasPrefix(s, "-") || strings.HasPrefix(s, "@") {
			return `"` + strings.ReplaceAll(strings.TrimLeft(s, "=+-@"), `"`, `""`) + `"`
		}
		return s
	}
	for _, m := range r.Metrics {
		meta := MetricMeta{Direction: m.Direction, Target: m.Target}
		for _, p := range m.Points {
			fmt.Fprintf(&b, "%s,%s,%s,%s,%s,%s,%s,%s,%t\n", q(m.Space), q(m.Title), q(m.Owner), m.Unit, m.Direction, formatNumber(m.Target), p.Period, formatNumber(p.Value), meta.Green(p.Value))
		}
	}
	return []byte(b.String())
}

// VisibleMetrics are the metric chunks (first chunks) s may see with a value now, with
// their kept snapshots by KIND:ID: the metric itself through every check a search makes,
// and every document its value was counted from; hidden counts the rest (LAW-35).
func (a Agent) VisibleMetrics(ctx context.Context, s tenancy.Scope, metrics []ports.Chunk, snaps map[string]MetricSnapshot) ([]MetricRow, int, error) {
	cand := make([]record, 0, len(metrics))
	for _, c := range metrics {
		cand = append(cand, record{c: c, key: c.Kind + ":" + c.SourceID})
	}
	open, hidden, err := a.allowedRecords(ctx, s, cand)
	if err != nil {
		return nil, 0, err
	}
	var out []MetricRow
	for _, r := range open {
		row, problems, ok, err := a.MetricRowOf(ctx, s, r.c, "", snaps[r.key])
		if err != nil {
			return nil, 0, err
		}
		if !ok || len(problems) > 0 {
			hidden++
			continue
		}
		out = append(out, row)
	}
	return out, hidden, nil
}

// Key is a metric row's KIND:ID.
func (r MetricRow) Key() string { return r.key }
