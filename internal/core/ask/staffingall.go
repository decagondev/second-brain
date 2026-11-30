package ask

import (
	"context"
	"sort"

	"example.com/second-brain/internal/core/tenancy"
)

// Where to hire, across the company (sb-agents(7), The company learns; SB-8104): operators
// see the staffing list of every space, ranked together. A space the operator isn't a member
// of shows only as counts, its roles and procedures unnamed (LAW-35).

// StaffingCount is a space an operator can't open, as counts only.
type StaffingCount struct {
	Space      string `json:"space"`
	Roles      int    `json:"roles"`
	Procedures int    `json:"procedures_passed"`
	OpenItems  int    `json:"open_items"`
}

// CompanyStaffing is GET /v1/admin/staffing.
type CompanyStaffing struct {
	Lines   []StaffingLine  `json:"lines"`
	Counted []StaffingCount `json:"counted"`
	Method  string          `json:"method"`
}

// CompanyStaffing is where an agent would help next across every space, for operators.
func (l Legwork) CompanyStaffing(ctx context.Context, s tenancy.Scope) (CompanyStaffing, error) {
	if !l.isOperator(ctx, s) {
		return CompanyStaffing{}, ErrNotOperator
	}
	x := l.Stewards
	out := CompanyStaffing{Lines: []StaffingLine{}, Counted: []StaffingCount{}, Method: StaffingMethod}
	names, err := x.spaceNames(ctx)
	if err != nil {
		return CompanyStaffing{}, err
	}
	sort.Strings(names)
	for _, name := range names {
		st, err := x.staffing(ctx, name)
		if err != nil {
			return CompanyStaffing{}, err
		}
		if len(st.Lines) == 0 {
			continue
		}
		if x.member(ctx, s, name) == nil {
			out.Lines = append(out.Lines, st.Lines...)
			continue
		}
		c := StaffingCount{Space: name, Roles: len(st.Lines)}
		for _, ln := range st.Lines {
			c.Procedures += len(ln.Gated)
			c.OpenItems += ln.Open
		}
		out.Counted = append(out.Counted, c)
	}
	sort.SliceStable(out.Lines, func(i, j int) bool {
		a, b := out.Lines[i], out.Lines[j]
		if len(a.Gated) != len(b.Gated) {
			return len(a.Gated) > len(b.Gated)
		}
		if a.Minutes != b.Minutes {
			return a.Minutes > b.Minutes
		}
		return a.Open > b.Open
	})
	return out, nil
}
