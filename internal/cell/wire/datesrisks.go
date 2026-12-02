package wire

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/manifest"
	"example.com/second-brain/internal/core/notify"
	"example.com/second-brain/internal/core/ports"
)

// Dates, risks and reports (SB-6801 to SB-6806): the business tick's part that reads
// contracts' dates for their owners, reminds owners of what is due, tells vendors' and
// risks' owners what to fix, proposes risks, and drafts each month's business review.
// When each obligation was last done is kept under state/business, one file a space.

// doneFiles keeps obligations' done dates as JSON files under state/business.
type doneFiles struct{ dir string }

func (d doneFiles) path(space string) (string, bool) {
	if !spaceKeyFile.MatchString(space) {
		return "", false
	}
	return filepath.Join(d.dir, "done-"+space+".json"), true
}

func (d doneFiles) ObligationsDone(_ context.Context, _, space string) (map[string]time.Time, error) {
	out := map[string]time.Time{}
	p, ok := d.path(space)
	if !ok {
		return out, nil
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	return out, json.Unmarshal(b, &out)
}

func (d doneFiles) MarkObligationDone(ctx context.Context, tenant, space, doc string, due time.Time) error {
	m, err := d.ObligationsDone(ctx, tenant, space)
	if err != nil {
		return err
	}
	p, ok := d.path(space)
	if !ok {
		return errors.New("wire: not a space")
	}
	m[doc] = due
	return writeJSONFile(p, m)
}

func (c *Cell) obligationsDone() doneFiles {
	return doneFiles{filepath.Join(c.Config.State, "business")}
}

// accountingKind is the manifest's ledger connector's kind (QuickBooks or Xero), "" for none.
func accountingKind(m manifest.Tenant) string {
	for kind, vendor := range m.Connectors {
		if strings.HasPrefix(vendor, "quickbooks") || vendor == "xero" {
			return kind
		}
	}
	return ""
}

// datesRisks is one space's part of the tick for dates, registers and the review.
func (c *Cell) datesRisks(ctx context.Context, m manifest.Tenant, name string, now time.Time, st *businessState) ([]notify.AgentAlert, error) {
	key := ask.SpaceKey(name)
	x := c.Parts().Stewards
	var out []notify.AgentAlert
	// SB-6801: each contract version's dates, read for its owner once.
	contracts, err := c.contractDocs(ctx, m, name)
	if err != nil {
		return nil, err
	}
	for _, ch := range contracts {
		if st.Contracts[ch.Cite] || ch.Owner == "" {
			continue
		}
		st.Contracts[ch.Cite] = true
		ids, err := c.activeByEmail(ctx, ch.Owner)
		if err != nil || len(ids) != 1 {
			continue
		}
		s, err := c.ScopeAs(ctx, ids[0], key)
		if err != nil {
			continue
		}
		if ok, err := x.ProposeContractDates(ctx, s, name, ch); err != nil {
			return nil, err
		} else if ok {
			out = append(out, notify.AgentAlert{Kind: notify.KindDue, Key: "dates-" + hashKey(ch.Cite), To: ids, Space: name,
				Text: "The dates of one of your contracts in " + name + " were read from it. Please confirm them in your questions."})
		}
	}
	// SB-6802: reminders at 60, 30 and 7 days, and overdue obligations up the tree.
	done, err := c.obligationsDone().ObligationsDone(ctx, c.Config.Tenant, key)
	if err != nil {
		return nil, err
	}
	dues, err := x.Reminders(ctx, name, done, now)
	if err != nil {
		return nil, err
	}
	for _, d := range dues {
		var to []string
		if d.Overdue {
			up := m.Spaces[name].Parent
			if up == "" {
				up = name
			}
			if to, err = c.stewardIDs(ctx, m, ask.SpaceKey(up)); err != nil {
				return nil, err
			}
		} else if id, ok := strings.CutPrefix(d.Owner, "user:"); ok {
			to = []string{id}
		} else if email, err := c.ownerEmail(ctx, name, d.Owner); err != nil {
			return nil, err
		} else if email != "" {
			if to, err = c.activeByEmail(ctx, email); err != nil {
				return nil, err
			}
		}
		if len(to) == 0 {
			if to, err = c.stewardIDs(ctx, m, key); err != nil { // an owner gone, or a vacant role: the stewards
				return nil, err
			}
		}
		out = append(out, notify.AgentAlert{Kind: notify.KindDue, Key: hashKey(d.Key), To: to, Text: d.Text, Space: name})
	}
	// SB-6803: a vendor with personal data and no contract, to its owner once.
	vendors, err := c.recordDocs(ctx, key, ask.RecordVendor)
	if err != nil {
		return nil, err
	}
	for _, ch := range vendors {
		v, ok := ask.ParseVendor(ch.Text, ch.Kind)
		if !ok || !v.HoldsPersonal() || v.Contract != "" {
			continue
		}
		if to := c.ownerIDs(ctx, name, v.Owner); len(to) > 0 {
			out = append(out, notify.AgentAlert{Kind: notify.KindBusiness, Key: "vendor-" + hashKey(ch.Cite), To: to, Space: name,
				Text: "Your vendor " + titleOf(ch) + " in " + name + " " + ask.FlagNoContract + "."})
		}
	}
	// SB-6804: risks past review to their owners; risks proposed from reviews, issues, metrics.
	review, err := x.RisksForReview(ctx, name, now)
	if err != nil {
		return nil, err
	}
	for _, r := range review {
		if to := c.ownerIDs(ctx, name, r.Owner); len(to) > 0 {
			out = append(out, notify.AgentAlert{Kind: notify.KindBusiness, Key: "risk-" + hashKey(r.Key()+r.ReviewBy), To: to, Space: name,
				Text: "Your risk " + r.Title + " in " + name + " was due for review on " + r.ReviewBy + "."})
		}
	}
	if err := c.proposeRisks(ctx, name, now); err != nil {
		return nil, err
	}
	// SB-6805: the month's business review, the first working day after 08:00.
	if m.Spaces[name].BusinessReview {
		zone := workZone(m)
		month, first := ask.PeriodStart(now, "monthly", zone)
		if first && now.In(zone).Hour() >= 8 && st.Reviews[name] != month {
			user, err := c.firstSteward(ctx, m, key)
			if err != nil {
				return nil, err
			}
			if user != "" {
				// As the steward across the company, as the API reads a space's branch: the
				// review covers the teams under it that the steward is a member of.
				if s, err := c.ScopeAs(ctx, user, ""); err == nil {
					if _, err := x.DraftReview(ctx, s, name, accountingKind(m), now); err != nil {
						return nil, err
					}
					st.Reviews[name] = month
				}
			}
		}
	}
	return out, nil
}

// ownerIDs are an owner's (an email or role:NAME) active user ids in space name now.
func (c *Cell) ownerIDs(ctx context.Context, name, owner string) []string {
	email, err := c.ownerEmail(ctx, name, owner)
	if err != nil || email == "" {
		return nil
	}
	ids, err := c.activeByEmail(ctx, email)
	if err != nil || len(ids) != 1 {
		return nil
	}
	return ids
}

// contractDocs are a space's contracts' latest first chunks: type: contract, and every
// document under the folders its contracts names that the space holds.
func (c *Cell) contractDocs(ctx context.Context, m manifest.Tenant, name string) ([]ports.Chunk, error) {
	key := ask.SpaceKey(name)
	out, err := c.recordDocs(ctx, key, ask.RecordContract)
	if err != nil {
		return nil, err
	}
	folders := m.Spaces[name].Contracts
	lk, ok := c.Index.(ports.DocLookup)
	if !ok || len(folders) == 0 {
		return out, nil
	}
	var q ports.DocQuery
	for _, f := range folders {
		kind, id, _ := strings.Cut(f, ":")
		q.Under = append(q.Under, ports.SourceRef{Kind: kind, ID: id})
	}
	chunks, err := lk.Docs(ctx, c.Config.Tenant, q)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, ch := range out {
		seen[ch.Kind+":"+ch.SourceID] = true
	}
	for _, ch := range latest(chunks) {
		k := ch.Kind + ":" + ch.SourceID
		if ch.Start != 0 || seen[k] || !contains(ch.Spaces, key) {
			continue
		}
		seen[k] = true
		out = append(out, ch)
	}
	return out, nil
}

// proposeRisks proposes a risk to a space's stewards from each incident review drafted in
// its queue, each issue open 4 weeks and each metric red 4 periods running, once each.
func (c *Cell) proposeRisks(ctx context.Context, name string, now time.Time) error {
	key := ask.SpaceKey(name)
	x := c.Parts().Stewards
	qs, err := c.Traces.StewardQueue(ctx, c.Config.Tenant, key)
	if err != nil {
		return err
	}
	for _, q := range qs {
		switch {
		case q.Thread != nil && q.Thread.Kind == ask.DraftReview:
			if _, err := x.ProposeRisk(ctx, name, "review:"+q.ID, strings.TrimPrefix(q.Question, "Review: "), "an incident review was drafted"); err != nil {
				return err
			}
		case q.Issue != nil && q.Issue.Solved == nil && now.Sub(q.At) >= 28*24*time.Hour:
			if _, err := x.ProposeRisk(ctx, name, "issue:"+q.ID, q.Question, "an issue has been open for 4 weeks"); err != nil {
				return err
			}
		}
	}
	snaps, err := c.scores().MetricSnapshots(ctx, c.Config.Tenant, key)
	if err != nil {
		return err
	}
	metrics, err := c.metricDocs(ctx, key)
	if err != nil {
		return err
	}
	for _, ch := range metrics {
		meta, problems, _ := ask.ParseMetric(ch.Text)
		pts := snaps[ch.Kind+":"+ch.SourceID].Points
		if len(problems) > 0 || len(pts) < 4 {
			continue
		}
		red := true
		for _, p := range pts[len(pts)-4:] {
			red = red && !meta.Green(p.Value)
		}
		if red {
			if _, err := x.ProposeRisk(ctx, name, "metric:"+ch.Kind+":"+ch.SourceID, titleOf(ch)+" off target", "a metric has been off target for 4 periods"); err != nil {
				return err
			}
		}
	}
	return nil
}
