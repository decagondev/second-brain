package ask

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"example.com/second-brain/internal/core/tenancy"
)

// Numbers that explain themselves and early warnings (sb-departments(7), Driver trees and
// early warnings; SB-6905, SB-6906): a metric whose source is formula is computed by code
// from other metrics of its space (customers * revenue_per_customer), so the scorecard can
// draw the tree and rank which driver moved it, by substitution. Every metric's pace to the
// end of the quarter and its usual range are arithmetic too, and each says how it was
// worked out (rule 22). Nothing here is written by a model, and the week's events shown
// beside a move are context, never a cause.

// The methods named beside each computed signal.
const (
	MethodShares = "Each driver's share is the change in the metric when that driver alone moves from the period before to the latest, the others held where they were."
	MethodPace   = "A straight line through this quarter's values so far, carried to the quarter's last period."
	MethodRange  = "The middle 80% (10th to 90th percentile) of the values before the latest, up to 13 periods."
	ThatWeekNote = "Happened at the same time; not shown to cause it."
)

// MinWarnPoints is how many values a metric needs before it warns (SB-6906).
const MinWarnPoints = 4

// MaxFormulaDrivers is the most metrics a formula names.
const MaxFormulaDrivers = 8

// formula is a parsed arithmetic expression over metric names: + - * / and parentheses.
type formula struct {
	op          byte // 0 for a leaf
	left, right *formula
	name        string
	num         float64
	isNum       bool
}

// ParseFormula reads "a * b", "revenue = customers * revenue_per_customer" (the left side
// is ignored), names being lower case letters, digits, - and _; it returns the formula and
// the metric names it uses.
func ParseFormula(expr string) (*formula, []string, error) {
	if _, rhs, ok := strings.Cut(expr, "="); ok {
		expr = rhs
	}
	p := &fparser{s: strings.TrimSpace(expr)}
	f, err := p.expr()
	if err != nil {
		return nil, nil, err
	}
	p.space()
	if p.i != len(p.s) {
		return nil, nil, fmt.Errorf("formula: unexpected %q", p.s[p.i:])
	}
	var names []string
	var walk func(*formula)
	walk = func(f *formula) {
		if f == nil {
			return
		}
		if f.op == 0 && !f.isNum && !contains(names, f.name) {
			names = append(names, f.name)
		}
		walk(f.left)
		walk(f.right)
	}
	walk(f)
	if len(names) == 0 {
		return nil, nil, fmt.Errorf("formula: names no metric")
	}
	if len(names) > MaxFormulaDrivers {
		return nil, nil, fmt.Errorf("formula: at most %d metrics", MaxFormulaDrivers)
	}
	return f, names, nil
}

type fparser struct {
	s     string
	i     int
	depth int
}

func (p *fparser) space() {
	for p.i < len(p.s) && p.s[p.i] == ' ' {
		p.i++
	}
}

func (p *fparser) expr() (*formula, error) {
	l, err := p.term()
	if err != nil {
		return nil, err
	}
	for {
		p.space()
		if p.i < len(p.s) && (p.s[p.i] == '+' || p.s[p.i] == '-') {
			op := p.s[p.i]
			p.i++
			r, err := p.term()
			if err != nil {
				return nil, err
			}
			l = &formula{op: op, left: l, right: r}
			continue
		}
		return l, nil
	}
}

func (p *fparser) term() (*formula, error) {
	l, err := p.atom()
	if err != nil {
		return nil, err
	}
	for {
		p.space()
		if p.i < len(p.s) && (p.s[p.i] == '*' || p.s[p.i] == '/') {
			op := p.s[p.i]
			p.i++
			r, err := p.atom()
			if err != nil {
				return nil, err
			}
			l = &formula{op: op, left: l, right: r}
			continue
		}
		return l, nil
	}
}

func (p *fparser) atom() (*formula, error) {
	p.space()
	if p.i >= len(p.s) {
		return nil, fmt.Errorf("formula: ends too soon")
	}
	if p.s[p.i] == '(' {
		if p.depth++; p.depth > 8 {
			return nil, fmt.Errorf("formula: too deep")
		}
		p.i++
		f, err := p.expr()
		if err != nil {
			return nil, err
		}
		p.space()
		if p.i >= len(p.s) || p.s[p.i] != ')' {
			return nil, fmt.Errorf("formula: a ( isn't closed")
		}
		p.i++
		p.depth--
		return f, nil
	}
	j := p.i
	for j < len(p.s) && (unicode.IsDigit(rune(p.s[j])) || p.s[j] == '.') {
		j++
	}
	if j > p.i {
		n, err := strconv.ParseFloat(p.s[p.i:j], 64)
		if err != nil {
			return nil, fmt.Errorf("formula: bad number %q", p.s[p.i:j])
		}
		p.i = j
		return &formula{num: n, isNum: true}, nil
	}
	for j < len(p.s) && (p.s[j] >= 'a' && p.s[j] <= 'z' || p.s[j] >= '0' && p.s[j] <= '9' || p.s[j] == '_' || p.s[j] == '-') {
		j++
	}
	if j == p.i {
		return nil, fmt.Errorf("formula: unexpected %q", p.s[p.i:])
	}
	name := p.s[p.i:j]
	p.i = j
	return &formula{name: name}, nil
}

// eval is the formula's value with vars; ok false for a missing name or a division by 0.
func (f *formula) eval(vars map[string]float64) (float64, bool) {
	if f.op == 0 {
		if f.isNum {
			return f.num, true
		}
		v, ok := vars[f.name]
		return v, ok
	}
	l, ok := f.left.eval(vars)
	if !ok {
		return 0, false
	}
	r, ok := f.right.eval(vars)
	if !ok {
		return 0, false
	}
	switch f.op {
	case '+':
		return l + r, true
	case '-':
		return l - r, true
	case '*':
		return l * r, true
	case '/':
		if r == 0 {
			return 0, false
		}
		return l / r, true
	}
	return 0, false
}

// metricName is the name a formula uses for a metric: its front matter's name:, else its
// file's name without the extension, lower case.
func metricName(sourceID, text string) string {
	if n := strings.ToLower(strings.TrimSpace(frontMatter(text)["name"])); n != "" {
		return n
	}
	base := sourceID[strings.LastIndex(sourceID, "/")+1:]
	if i := strings.LastIndex(base, "."); i > 0 {
		base = base[:i]
	}
	return strings.ToLower(base)
}

// formulaMetric computes a formula metric's points as s (its owner) from the kept values of
// the metrics it names in its space, each one s may open: a period every driver has a value
// for gets one. Refs are the drivers and what their values were counted from, so a reader
// who can't open them all sees the formula's value counted, never shown (LAW-35).
func (x Stewards) formulaMetric(ctx context.Context, s tenancy.Scope, space string, m MetricMeta) ([]MetricPoint, []string, error) {
	f, names, err := ParseFormula(m.Params["formula"])
	if err != nil || x.Agent.Scores == nil {
		return nil, nil, nil //nolint:nilerr // a bad formula is a problem for its owner (ParseMetric), never a value
	}
	cand, err := x.candidates(ctx, []string{space}, RecordMetric)
	if err != nil {
		return nil, nil, err
	}
	open, _, err := x.Agent.allowedRecords(ctx, s, cand)
	if err != nil {
		return nil, nil, err
	}
	snaps, err := x.Agent.Scores.MetricSnapshots(ctx, x.Agent.Tenant, SpaceKey(space))
	if err != nil {
		return nil, nil, fmt.Errorf("%w: metrics: %v", ErrUnavailable, err)
	}
	series := map[string]map[string]float64{}
	var refs []string
	for _, r := range open {
		n := metricName(r.c.SourceID, r.c.Text)
		if !contains(names, n) {
			continue
		}
		snap := snaps[r.key]
		if open, err := x.Agent.openAll(ctx, s, snap.Refs); err != nil || !open {
			return nil, nil, err
		}
		series[n] = map[string]float64{}
		for _, p := range snap.Points {
			series[n][p.Period] = p.Value
		}
		refs = append(refs, r.key)
		refs = append(refs, snap.Refs...)
	}
	if len(series) < len(names) {
		return nil, nil, nil // a driver s can't open, or not yet computed: no value
	}
	var periods []string
	for p := range series[names[0]] {
		periods = append(periods, p)
	}
	sort.Strings(periods)
	var out []MetricPoint
	for _, p := range periods {
		vars := map[string]float64{}
		all := true
		for _, n := range names {
			v, ok := series[n][p]
			if !ok {
				all = false
				break
			}
			vars[n] = v
		}
		if !all {
			continue
		}
		if v, ok := f.eval(vars); ok {
			out = append(out, MetricPoint{Period: p, Value: v})
		}
	}
	return out, uniq(refs), nil
}

// DriverShare is one driver's part of a formula metric's latest change.
type DriverShare struct {
	Name  string  `json:"name"`
	Cite  string  `json:"cite,omitempty"`
	From  float64 `json:"from"`
	To    float64 `json:"to"`
	Share float64 `json:"share"` // of the metric's change, -1 to 1 and beyond for offsetting drivers
}

// driverShares are the top three drivers of a formula row's change from its period before
// the latest to the latest, by substitution, from the driver rows the reader sees; hidden
// counts the drivers they can't see, whose shares aren't worked out at all.
func driverShares(row MetricRow, rows map[string]MetricRow) ([]DriverShare, int) {
	f, names, err := ParseFormula(row.meta.Params["formula"])
	if err != nil || len(row.Points) < 2 {
		return nil, 0
	}
	prev, last := row.Points[len(row.Points)-2], row.Points[len(row.Points)-1]
	old, now := map[string]float64{}, map[string]float64{}
	cites := map[string]string{}
	hidden := 0
	for _, n := range names {
		d, ok := rows[n]
		if !ok {
			hidden++
			continue
		}
		var o, w *float64
		for _, p := range d.Points {
			p := p
			if p.Period == prev.Period {
				o = &p.Value
			}
			if p.Period == last.Period {
				w = &p.Value
			}
		}
		if o == nil || w == nil {
			hidden++
			continue
		}
		old[n], now[n], cites[n] = *o, *w, d.Cite
	}
	if hidden > 0 {
		return nil, hidden
	}
	base, ok := f.eval(old)
	total := last.Value - prev.Value
	if !ok || total == 0 {
		return []DriverShare{}, 0
	}
	var out []DriverShare
	for _, n := range names {
		vars := map[string]float64{}
		for k, v := range old {
			vars[k] = v
		}
		vars[n] = now[n]
		v, ok := f.eval(vars)
		if !ok {
			continue
		}
		out = append(out, DriverShare{Name: n, Cite: cites[n], From: old[n], To: now[n], Share: math.Round(100*(v-base)/total) / 100})
	}
	sort.SliceStable(out, func(i, j int) bool { return math.Abs(out[i].Share) > math.Abs(out[j].Share) })
	if len(out) > 3 {
		out = out[:3]
	}
	return out, 0
}

// periodQuarter is the quarter (YYYY-Qn) a period (YYYY-Www or YYYY-MM) falls in, by its
// Thursday for a week.
func periodQuarter(period string) (string, bool) {
	t, ok := periodStart(period)
	if !ok {
		return "", false
	}
	return fmt.Sprintf("%d-Q%d", t.Year(), (int(t.Month())-1)/3+1), true
}

// periodStart is a period's Thursday (a week) or its 15th (a month), at noon UTC.
func periodStart(period string) (time.Time, bool) {
	if y, w, ok := strings.Cut(period, "-W"); ok {
		yy, err1 := strconv.Atoi(y)
		ww, err2 := strconv.Atoi(w)
		if err1 != nil || err2 != nil || ww < 1 || ww > 53 {
			return time.Time{}, false
		}
		// ISO week 1 holds January 4th; its Thursday is the week's.
		jan4 := time.Date(yy, 1, 4, 12, 0, 0, 0, time.UTC)
		mon := jan4.AddDate(0, 0, -((int(jan4.Weekday())+6)%7)+7*(ww-1))
		return mon.AddDate(0, 0, 3), true
	}
	t, err := time.Parse("2006-01", period)
	if err != nil {
		return time.Time{}, false
	}
	return t.AddDate(0, 0, 14).Add(12 * time.Hour), true
}

// periodsInQuarter is how many weeks (13) or months (3) a quarter has.
func periodsInQuarter(cadence string) int {
	if cadence == "monthly" {
		return 3
	}
	return 13
}

// paceOf is the metric's value at the end of now's quarter, on a straight line (least
// squares) through this quarter's values so far, and whether it has the MinWarnPoints it
// needs.
func paceOf(points []MetricPoint, cadence string, now time.Time) (float64, bool) {
	q := fmt.Sprintf("%d-Q%d", now.Year(), (int(now.Month())-1)/3+1)
	var ys []float64
	for _, p := range points {
		if pq, ok := periodQuarter(p.Period); ok && pq == q {
			ys = append(ys, p.Value)
		}
	}
	if len(ys) < MinWarnPoints {
		return 0, false
	}
	n := float64(len(ys))
	var sx, sy, sxx, sxy float64
	for i, y := range ys {
		x := float64(i)
		sx, sy, sxx, sxy = sx+x, sy+y, sxx+x*x, sxy+x*y
	}
	slope := (n*sxy - sx*sy) / (n*sxx - sx*sx)
	icept := (sy - slope*sx) / n
	end := float64(periodsInQuarter(cadence) - 1)
	if end < n-1 {
		end = n - 1
	}
	return math.Round((icept+slope*end)*100) / 100, true
}

// usualRange is the 10th to 90th percentile of the values before the latest, up to
// MetricPeriods, linearly between ranks; ok false with fewer than MinWarnPoints of them.
func usualRange(points []MetricPoint) (lo, hi float64, ok bool) {
	if len(points) < MinWarnPoints+1 {
		return 0, 0, false
	}
	var vs []float64
	for _, p := range points[:len(points)-1] {
		vs = append(vs, p.Value)
	}
	if len(vs) > MetricPeriods {
		vs = vs[len(vs)-MetricPeriods:]
	}
	sort.Float64s(vs)
	pct := func(q float64) float64 {
		r := q * float64(len(vs)-1)
		i := int(math.Floor(r))
		if i+1 >= len(vs) {
			return vs[len(vs)-1]
		}
		return vs[i] + (r-float64(i))*(vs[i+1]-vs[i])
	}
	return math.Round(pct(0.1)*100) / 100, math.Round(pct(0.9)*100) / 100, true
}

// Warnings fills a row's pace and usual range (SB-6906).
func (r *MetricRow) warnings(now time.Time) {
	if v, ok := paceOf(r.Points, r.Cadence, now); ok {
		r.Pace = &v
		r.OffPace = !r.meta.Green(v)
	}
	if lo, hi, ok := usualRange(r.Points); ok {
		r.Usual = []float64{lo, hi}
		last := r.Points[len(r.Points)-1].Value
		r.OutOfRange = last < lo || last > hi
	}
}

// MetricWarning is one warning for a metric's owner (SB-6906): off pace for its quarter,
// or out of its usual range, once per quarter or period.
type MetricWarning struct {
	Key, Text string
}

// WarningsOf are the warnings a metric's kept values give at now, for a notice to its owner
// in space: the pace once a quarter, the range once a period. A notice names no metric and
// no number (it may go to chat); the scorecard shows both, with the method.
func WarningsOf(m MetricMeta, space string, snap MetricSnapshot, now time.Time) []MetricWarning {
	r := MetricRow{Points: snap.Points, Cadence: m.Cadence, meta: m}
	r.warnings(now)
	var out []MetricWarning
	if r.Pace != nil && r.OffPace {
		q := fmt.Sprintf("%d-Q%d", now.Year(), (int(now.Month())-1)/3+1)
		out = append(out, MetricWarning{Key: "pace-" + q, Text: fmt.Sprintf("One of your metrics in %s is on pace to miss its target by the end of %s. Its scorecard shows the numbers and how the pace is worked out.", space, q)})
	}
	if r.OutOfRange && len(r.Usual) == 2 {
		last := snap.Points[len(snap.Points)-1]
		out = append(out, MetricWarning{Key: "range-" + last.Period, Text: fmt.Sprintf("One of your metrics in %s was outside its usual range in %s. Its scorecard shows the numbers and how the range is worked out.", space, last.Period)})
	}
	return out
}

// WeekItem is something published in a space the week a number moved: context, labelled
// as such, never a cause.
type WeekItem struct {
	Title string `json:"title"`
	Cite  string `json:"cite"`
}

// ThatWeek is what a scorecard shows beside numbers that moved (SB-6905).
type ThatWeek struct {
	Note   string     `json:"note"`
	Items  []WeekItem `json:"items"`
	Hidden int        `json:"hidden"`
}
