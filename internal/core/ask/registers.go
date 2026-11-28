package ask

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// The vendor and risk registers (sb-departments(7), Dates, risks and reports; SB-6803,
// SB-6804): documents with type: vendor and type: risk, listed for a space's members as
// each can open them, with numbers computed by code.

// VendorMeta is what a vendor's front matter says.
type VendorMeta struct {
	Owner      string
	AnnualCost float64
	HasCost    bool
	Contract   string // KIND:ID of its contract, or ""
	Data       string // what it holds, such as personal
}

// ParseVendor reads type: vendor; ok false for anything else.
func ParseVendor(text, kind string) (VendorMeta, bool) {
	fm := frontMatter(text)
	if !strings.EqualFold(fm["type"], RecordVendor) {
		return VendorMeta{}, false
	}
	m := VendorMeta{Owner: strings.ToLower(strings.TrimSpace(fm["owner"])), Data: strings.ToLower(strings.TrimSpace(fm["data"]))}
	m.AnnualCost, m.HasCost = cellNumber(fm["annual_cost"])
	if c := strings.TrimPrefix(strings.TrimSpace(fm["contract"]), "/"); c != "" {
		if k, rest, ok := strings.Cut(c, ":"); ok && !strings.Contains(k, "/") {
			m.Contract = k + ":" + strings.TrimPrefix(rest, "/")
		} else {
			m.Contract = kind + ":" + c
		}
	}
	return m, true
}

// HoldsPersonal is a vendor that says it holds personal data.
func (m VendorMeta) HoldsPersonal() bool { return strings.Contains(m.Data, "personal") }

// VendorView is one vendor on the register, as a member sees it.
type VendorView struct {
	Cite       string          `json:"cite"`
	Title      string          `json:"title"`
	Space      string          `json:"space"`
	Owner      string          `json:"owner,omitempty"`
	AnnualCost *float64        `json:"annual_cost,omitempty"`
	Data       string          `json:"data,omitempty"`
	Contract   string          `json:"contract,omitempty"`
	Dates      []ContractField `json:"dates,omitempty"`
	AutoRenew  bool            `json:"auto_renew,omitempty"`
	// Spend is the last 12 months of the QuickBooks report lines that name it, computed by
	// code from the reports the member can open; nil when there are none.
	Spend []MetricPoint `json:"spend,omitempty"`
	// Flag says what its owner should fix: personal data with no contract named.
	Flag string `json:"flag,omitempty"`
}

// VendorsResponse is GET /v1/spaces/NAME/vendors.
type VendorsResponse struct {
	Space   string       `json:"space"`
	Vendors []VendorView `json:"vendors"`
	Hidden  int          `json:"hidden"`
}

// FlagNoContract is a vendor that holds personal data with no contract named.
const FlagNoContract = "holds personal data with no contract named"

// Vendors are space name's vendors the member can open, with their contract's confirmed
// dates (when they can open the contract) and their spend (SB-6803).
func (x Stewards) Vendors(ctx context.Context, s tenancy.Scope, name, accounting string) (VendorsResponse, error) {
	recs, hidden, err := x.records(ctx, s, name, RecordVendor, false)
	if err != nil {
		return VendorsResponse{}, err
	}
	out := VendorsResponse{Space: name, Vendors: []VendorView{}, Hidden: hidden}
	dates, err := x.ConfirmedDates(ctx, name)
	if err != nil {
		return out, err
	}
	byDoc := map[string]ContractDates{}
	for _, d := range dates {
		byDoc[d.Doc] = d
	}
	var reports map[string]string
	for _, r := range recs {
		m, _ := ParseVendor(r.c.Text, r.c.Kind)
		v := VendorView{Cite: r.c.Cite, Title: titleOrID(r.c), Space: r.space, Owner: m.Owner, Data: m.Data, Contract: m.Contract}
		if m.HasCost {
			c := m.AnnualCost
			v.AnnualCost = &c
		}
		if m.HoldsPersonal() && m.Contract == "" {
			v.Flag = FlagNoContract
		}
		if d, ok := byDoc[m.Contract]; ok {
			if open, err := x.Agent.openAll(ctx, s, []string{m.Contract}); err != nil {
				return out, err
			} else if open {
				v.Dates, v.AutoRenew = d.Fields, d.AutoRenew
			}
		}
		if accounting != "" {
			if reports == nil {
				if reports, err = x.Agent.monthlyReports(ctx, s, accounting); err != nil {
					return out, err
				}
			}
			v.Spend = vendorSpend(reports, v.Title)
		}
		out.Vendors = append(out.Vendors, v)
	}
	return out, nil
}

// monthlyReports are the profit and loss reports of the accounting connector s may open
// now, by month (YYYY-MM).
func (a Agent) monthlyReports(ctx context.Context, s tenancy.Scope, conn string) (map[string]string, error) {
	out := map[string]string{}
	lk, ok := a.Index.(ports.DocLookup)
	if !ok {
		return out, nil
	}
	all, err := lk.Docs(ctx, a.Tenant, ports.DocQuery{Under: []ports.SourceRef{{Kind: conn, ID: "reports/ProfitAndLoss/"}}})
	if err != nil {
		return nil, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	docs, err := a.openDocs(ctx, s, latest(all))
	if err != nil {
		return nil, err
	}
	for k, t := range docs {
		out[k[strings.LastIndex(k, "/")+1:]] = t
	}
	return out, nil
}

// vendorSpend sums, for each of the last 12 months with a report, the report's lines whose
// name holds the vendor's name.
func vendorSpend(reports map[string]string, vendor string) []MetricPoint {
	name := norm(vendor)
	if name == "" {
		return nil
	}
	var months []string
	for m := range reports {
		if _, err := time.Parse("2006-01", m); err == nil {
			months = append(months, m)
		}
	}
	sort.Strings(months)
	if len(months) > 12 {
		months = months[len(months)-12:]
	}
	var out []MetricPoint
	for _, m := range months {
		sum, any := 0.0, false
		for _, l := range strings.Split(reports[m], "\n") {
			k, v, ok := strings.Cut(l, ":")
			if !ok || !strings.Contains(norm(k), name) {
				continue
			}
			if n, ok := cellNumber(v); ok {
				sum, any = sum+n, true
			}
		}
		if any {
			out = append(out, MetricPoint{Period: m, Value: sum})
		}
	}
	return out
}

// RiskMeta is what a risk's front matter says.
type RiskMeta struct {
	Likelihood, Impact int
	Owner, Mitigation  string
	ReviewBy           time.Time
}

// Score is likelihood times impact, 1 to 25.
func (m RiskMeta) Score() int { return m.Likelihood * m.Impact }

// ParseRisk reads type: risk with likelihood and impact of 1 to 5; ok false for anything
// else.
func ParseRisk(text string) (RiskMeta, bool) {
	fm := frontMatter(text)
	if !strings.EqualFold(fm["type"], RecordRisk) {
		return RiskMeta{}, false
	}
	l, err1 := strconv.Atoi(strings.TrimSpace(fm["likelihood"]))
	i, err2 := strconv.Atoi(strings.TrimSpace(fm["impact"]))
	if err1 != nil || err2 != nil || l < 1 || l > 5 || i < 1 || i > 5 {
		return RiskMeta{}, false
	}
	m := RiskMeta{Likelihood: l, Impact: i, Owner: strings.ToLower(strings.TrimSpace(fm["owner"])), Mitigation: strings.TrimSpace(fm["mitigation"])}
	if t, err := time.Parse(time.DateOnly, strings.TrimSpace(fm["review_by"])); err == nil {
		m.ReviewBy = t
	}
	return m, true
}

// RiskView is one risk on the register.
type RiskView struct {
	Cite       string `json:"cite"`
	Title      string `json:"title"`
	Space      string `json:"space"`
	Likelihood int    `json:"likelihood"`
	Impact     int    `json:"impact"`
	Score      int    `json:"score"`
	Owner      string `json:"owner,omitempty"`
	Mitigation string `json:"mitigation,omitempty"`
	ReviewBy   string `json:"review_by,omitempty"`
	Overdue    bool   `json:"overdue,omitempty"`
	key        string
}

// RisksResponse is GET /v1/spaces/NAME/risks: the branch's risks the member can open,
// highest score first, and counts by team.
type RisksResponse struct {
	Space  string         `json:"space"`
	Risks  []RiskView     `json:"risks"`
	Hidden int            `json:"hidden"`
	Teams  map[string]int `json:"teams,omitempty"`
}

// Risks are space name's risks and its teams' the member belongs to (SB-6804).
func (x Stewards) Risks(ctx context.Context, s tenancy.Scope, name string) (RisksResponse, error) {
	recs, hidden, err := x.records(ctx, s, name, RecordRisk, true)
	if err != nil {
		return RisksResponse{}, err
	}
	out := RisksResponse{Space: name, Risks: []RiskView{}, Hidden: hidden}
	now := x.Now().UTC()
	for _, r := range recs {
		m, ok := ParseRisk(r.c.Text)
		if !ok {
			out.Hidden++
			continue
		}
		v := RiskView{Cite: r.c.Cite, Title: titleOrID(r.c), Space: r.space, Likelihood: m.Likelihood, Impact: m.Impact, Score: m.Score(),
			Owner: m.Owner, Mitigation: m.Mitigation, key: r.key}
		if !m.ReviewBy.IsZero() {
			v.ReviewBy, v.Overdue = m.ReviewBy.Format(time.DateOnly), now.After(m.ReviewBy.Add(24*time.Hour))
		}
		if r.space != name {
			if out.Teams == nil {
				out.Teams = map[string]int{}
			}
			out.Teams[r.space]++
		}
		out.Risks = append(out.Risks, v)
	}
	sort.SliceStable(out.Risks, func(i, j int) bool {
		if out.Risks[i].Score != out.Risks[j].Score {
			return out.Risks[i].Score > out.Risks[j].Score
		}
		return out.Risks[i].Title < out.Risks[j].Title
	})
	return out, nil
}

// DraftRisk is a proposed risk's draft kind: a note the stewards publish under
// notes/NAME/risks/ with the risk's front matter already written.
const DraftRisk = "risk"

// ProposeRisk puts a drafted risk note in space name's queue, once for from: its front
// matter for the stewards to fill in, and why it was proposed. Nothing is published.
func (x Stewards) ProposeRisk(ctx context.Context, name, from, title, why string) (bool, error) {
	if _, _, ok := x.Facts(SpaceKey(name)); !ok {
		return false, nil
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return false, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	for _, q := range qs {
		if q.Thread != nil && q.Thread.Kind == DraftRisk && q.Thread.Doc == from {
			return false, nil
		}
	}
	text := "---\ntype: risk\nlikelihood: 3\nimpact: 3\nowner:\nmitigation:\nreview_by: " + x.Now().UTC().AddDate(0, 0, 30).Format(time.DateOnly) + "\n---\n" +
		"Proposed because " + why + ". Set the likelihood and impact (1 to 5), name an owner and a mitigation, then publish."
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: IssueAsker, Question: firstLine("Risk: " + title), Space: SpaceKey(name), At: x.Now().UTC(),
		Thread: &SavedThread{Text: text, Agent: "risk-register", Kind: DraftRisk, Doc: from, Release: x.Agent.Release}}
	if err := x.putIssue(ctx, IssueAsker, sq, "risk proposed"); err != nil {
		return false, err
	}
	return true, nil
}

// RisksForReview are space name's risks past their review date, as candidates (nothing
// shown): their KIND:ID, title and owner, for a reminder to the owner.
func (x Stewards) RisksForReview(ctx context.Context, name string, now time.Time) ([]RiskView, error) {
	cand, err := x.candidates(ctx, []string{name}, RecordRisk)
	if err != nil {
		return nil, err
	}
	var out []RiskView
	for _, r := range cand {
		if m, ok := ParseRisk(r.c.Text); ok && !m.ReviewBy.IsZero() && now.After(m.ReviewBy.Add(24*time.Hour)) && m.Owner != "" {
			out = append(out, RiskView{Title: titleOrID(r.c), Owner: m.Owner, ReviewBy: m.ReviewBy.Format(time.DateOnly), key: r.key})
		}
	}
	return out, nil
}

// Key is a risk's KIND:ID.
func (v RiskView) Key() string { return v.key }
