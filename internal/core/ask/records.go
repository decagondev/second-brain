package ask

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/prompts"
	"example.com/second-brain/internal/core/tenancy"
)

// Ask the records (sb-ask(3), Ask the records; SB-7105): a question about the company's
// records ("which vendors renew before March and cost over 10k?") is turned by the small
// tier into a filter, shown to the person, and run by code over the records they can open,
// as a table with each row cited. The model writes only the filter; every row and number is
// the code's, and a filter the code can't run is said, never guessed (LAW-14).

// RecordTypes are the record types a filter may name.
var RecordTypes = []string{RecordMetric, RecordGoal, RecordRole, RecordProcedure, RecordObligation, RecordVendor, RecordRisk, RecordContract, RecordControl, RecordAgreement,
	RecordProposal, RecordDecisionRights, RecordStrategy}

// The filter's operators.
var recordOps = []string{"<=", ">=", "!=", "=", "<", ">", "contains"}

// The limits of a filter and its answer.
const (
	MaxConditions = 6
	MaxRecordRows = 50
)

// Condition is one condition of a filter.
type Condition struct {
	Field string `json:"field"`
	Op    string `json:"op"`
	Value string `json:"value"`
}

// RecordFilter is a record type and the conditions every row meets.
type RecordFilter struct {
	Type  string      `json:"type"`
	Where []Condition `json:"where"`
}

// String is the filter as the person sees it: "vendors where annual_cost > 10000 and …".
func (f RecordFilter) String() string {
	s := f.Type + "s"
	for i, c := range f.Where {
		if i == 0 {
			s += " where "
		} else {
			s += " and "
		}
		s += c.Field + " " + c.Op + " " + c.Value
	}
	return s
}

// ParseWhere reads a filter's conditions as the API takes them, comma separated:
// "renewal<2027-03-01,annual_cost>10000".
func ParseWhere(v string) ([]Condition, error) {
	var out []Condition
	for _, it := range strings.Split(v, ",") {
		it = strings.TrimSpace(it)
		if it == "" {
			continue
		}
		found := false
		for _, op := range recordOps {
			sep := op
			if op == "contains" {
				sep = " contains "
			}
			if f, val, ok := strings.Cut(it, sep); ok {
				out = append(out, Condition{Field: strings.ToLower(strings.TrimSpace(f)), Op: op, Value: strings.TrimSpace(val)})
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("%w: %q isn't FIELD OP VALUE", ErrInvalid, it)
		}
	}
	return out, nil
}

// check is why a filter can't be run, "" when it can.
func (f RecordFilter) check() string {
	if !contains(RecordTypes, f.Type) {
		return "the type must be one of " + strings.Join(RecordTypes, ", ")
	}
	if len(f.Where) > MaxConditions {
		return fmt.Sprintf("at most %d conditions", MaxConditions)
	}
	for _, c := range f.Where {
		if !roleNameRe.MatchString(strings.ReplaceAll(c.Field, "_", "-")) {
			return fmt.Sprintf("%q isn't a field name", c.Field)
		}
		if !contains(recordOps, c.Op) {
			return fmt.Sprintf("%q isn't an operator", c.Op)
		}
		if c.Value == "" || utf8.RuneCountInString(c.Value) > 100 {
			return "a value is 1 to 100 characters"
		}
	}
	return ""
}

// holds says whether value v (a front matter field) meets c: as numbers when both are, as
// dates (YYYY-MM-DD) when both are, else as words, case blind.
func (c Condition) holds(v string) bool {
	v = strings.TrimSpace(v)
	if v == "" {
		return false
	}
	cmp := 0
	a, aok := cellNumber(v)
	b, bok := cellNumber(c.Value)
	_, ad := parseUntil(v, nil)
	_, bd := parseUntil(c.Value, nil)
	switch {
	case c.Op == "contains":
		return strings.Contains(strings.ToLower(v), strings.ToLower(c.Value))
	case ad && bd:
		cmp = strings.Compare(v, c.Value)
	case aok && bok:
		switch {
		case a < b:
			cmp = -1
		case a > b:
			cmp = 1
		}
	default:
		if c.Op != "=" && c.Op != "!=" {
			return false // an order on words isn't run
		}
		cmp = strings.Compare(strings.ToLower(v), strings.ToLower(c.Value))
	}
	switch c.Op {
	case "=":
		return cmp == 0
	case "!=":
		return cmp != 0
	case "<":
		return cmp < 0
	case "<=":
		return cmp <= 0
	case ">":
		return cmp > 0
	case ">=":
		return cmp >= 0
	}
	return false
}

// RecordRow is one record that meets a filter.
type RecordRow struct {
	Cite   string            `json:"cite"`
	Title  string            `json:"title"`
	Space  string            `json:"space"`
	Values map[string]string `json:"values"`
}

// RecordsResponse is GET /v1/records and POST /v1/records/ask.
type RecordsResponse struct {
	Asked   string       `json:"asked,omitempty"`
	Filter  string       `json:"filter"`
	Parsed  RecordFilter `json:"parsed"`
	Columns []string     `json:"columns"`
	Rows    []RecordRow  `json:"rows"`
	// Hidden counts the records of the type the person can't open; Unknown names the
	// filter's fields no record of the type has, so the filter can't be what was meant.
	Hidden  int      `json:"hidden"`
	Unknown []string `json:"unknown,omitempty"`
	More    int      `json:"more,omitempty"`
	ByCode  string   `json:"by_code"`
}

// Records runs filter f as s over the records of its type in every space s is a member of,
// each s may open now; the rest are counted (SB-7105).
func (x Stewards) Records(ctx context.Context, s tenancy.Scope, f RecordFilter) (RecordsResponse, error) {
	if err := s.Check(); err != nil || s.Tenant() != x.Agent.Tenant {
		return RecordsResponse{}, fmt.Errorf("%w: no valid scope for this cell", ErrInvalid)
	}
	f.Type = strings.ToLower(strings.TrimSpace(f.Type))
	if why := f.check(); why != "" {
		return RecordsResponse{}, fmt.Errorf("%w: the filter can't be run: %s", ErrInvalid, why)
	}
	out := RecordsResponse{Filter: f.String(), Parsed: f, Columns: []string{}, Rows: []RecordRow{}, ByCode: "Every row is chosen by code from the records' front matter."}
	names, err := x.spaceNames(ctx)
	if err != nil {
		return out, err
	}
	seenField := map[string]bool{}
	seenDoc := map[string]bool{}
	var rows []RecordRow
	for _, name := range names {
		if x.member(ctx, s, name) != nil {
			continue
		}
		recs, hidden, err := x.records(ctx, s, name, f.Type, false)
		if err != nil {
			return out, err
		}
		out.Hidden += hidden
		for _, r := range recs {
			if seenDoc[r.key] {
				continue
			}
			seenDoc[r.key] = true
			for k := range r.fm {
				seenField[k] = true
			}
			ok := true
			for _, c := range f.Where {
				ok = ok && c.holds(r.fm[c.Field])
			}
			if !ok {
				continue
			}
			vals := map[string]string{}
			for _, c := range f.Where {
				vals[c.Field] = r.fm[c.Field]
			}
			if o := r.fm["owner"]; o != "" {
				vals["owner"] = o
			}
			rows = append(rows, RecordRow{Cite: r.c.Cite, Title: titleOrID(r.c), Space: name, Values: vals})
		}
	}
	for _, c := range f.Where {
		if !seenField[c.Field] && !contains(out.Unknown, c.Field) {
			out.Unknown = append(out.Unknown, c.Field)
		}
		if !contains(out.Columns, c.Field) {
			out.Columns = append(out.Columns, c.Field)
		}
	}
	out.Columns = append(out.Columns, "owner")
	sort.Slice(rows, func(i, j int) bool { return rows[i].Title < rows[j].Title })
	if len(rows) > MaxRecordRows {
		out.More, rows = len(rows)-MaxRecordRows, rows[:MaxRecordRows]
	}
	out.Rows = rows
	return out, nil
}

// recordFields are, for the filter prompt, the front matter field names the records of each
// type s can open use, at most 20 a type.
func (x Stewards) recordFields(ctx context.Context, s tenancy.Scope) (map[string][]string, error) {
	names, err := x.spaceNames(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for _, name := range names {
		if x.member(ctx, s, name) != nil {
			continue
		}
		for _, typ := range RecordTypes {
			recs, _, err := x.records(ctx, s, name, typ, false)
			if err != nil {
				return nil, err
			}
			for _, r := range recs {
				for k := range r.fm {
					if k != "type" && !contains(out[typ], k) && len(out[typ]) < 20 {
						out[typ] = append(out[typ], k)
					}
				}
			}
		}
	}
	for k := range out {
		sort.Strings(out[k])
	}
	return out, nil
}

// AskRecords turns question into a filter with the small tier (the main one when it is
// held), shows it, and runs it by code as s (SB-7105). A question the model can't turn into
// a filter the code can run is EINVAL, with the reason.
func (x Stewards) AskRecords(ctx context.Context, s tenancy.Scope, question string) (RecordsResponse, error) {
	q, err := question0(question)
	if err != nil {
		return RecordsResponse{}, err
	}
	a := x.Agent
	m := a.Model
	if a.Small != nil && a.SmallHeld != nil && !a.SmallHeld() {
		m = a.Small
	}
	if m == nil {
		return RecordsResponse{}, fmt.Errorf("%w: no model to read the question", ErrUnavailable)
	}
	fields, err := x.recordFields(ctx, s)
	if err != nil {
		return RecordsResponse{}, err
	}
	pr, err := prompts.Get("records")
	if err != nil {
		return RecordsResponse{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	var b strings.Builder
	types := make([]string, 0, len(fields))
	for t := range fields {
		types = append(types, t)
	}
	sort.Strings(types)
	for _, t := range types {
		b.WriteString("Type " + t + ": " + strings.Join(fields[t], ", ") + "\n")
	}
	b.WriteString("Today is " + x.Now().UTC().Format("2006-01-02") + ".\n")
	b.WriteString("<<question>>\n" + q + "\n<</question>>")
	resp, err := m.Complete(ctx, ports.ModelRequest{System: pr.Text, JSON: true, MaxTokens: 300, Messages: []ports.Message{{Role: "user", Content: b.String()}}})
	if err != nil {
		return RecordsResponse{}, fmt.Errorf("%w: the model: %v", ErrUnavailable, err)
	}
	var f RecordFilter
	if json.Unmarshal([]byte(strings.TrimSpace(resp.Text)), &f) != nil || strings.TrimSpace(f.Type) == "" {
		return RecordsResponse{}, fmt.Errorf("%w: the question couldn't be turned into a filter over the records; try naming a record type and its fields", ErrInvalid)
	}
	for i := range f.Where {
		f.Where[i].Field = strings.ToLower(strings.TrimSpace(f.Where[i].Field))
		f.Where[i].Op = strings.TrimSpace(f.Where[i].Op)
		f.Where[i].Value = strings.TrimSpace(f.Where[i].Value)
	}
	out, err := x.Records(ctx, s, f)
	if err != nil {
		return RecordsResponse{}, err
	}
	out.Asked = q
	return out, nil
}

// question0 is a question checked for length.
func question0(q string) (string, error) {
	q = strings.TrimSpace(q)
	if q == "" || utf8.RuneCountInString(q) > MaxQuestion {
		return "", fmt.Errorf("%w: a question is 1 to %d characters", ErrInvalid, MaxQuestion)
	}
	return q, nil
}
