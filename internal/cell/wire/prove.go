package wire

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"example.com/second-brain/internal/api"
	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/manifest"
	"example.com/second-brain/internal/core/notify"
	"example.com/second-brain/internal/errs"
)

// Prove it runs (SB-7101 to SB-7106): controls in the business tick, the people reviews a
// control's evidence counts, the signed evidence pack for an admin and the control plane,
// and the admin's week's line on spaces whose operating system has parts below half.

// prove is one space's part of the tick for controls: a reminder to an owner, or to the
// stewards when the owner role is vacant (SB-7102).
func (c *Cell) prove(ctx context.Context, m manifest.Tenant, name string, now time.Time) ([]notify.AgentAlert, error) {
	ns, err := c.Parts().Stewards.ControlsDue(ctx, name, now)
	if err != nil {
		return nil, err
	}
	var out []notify.AgentAlert
	for _, n := range ns {
		to := n.To
		if len(to) == 0 {
			to = c.groupUsers(ctx, m.Spaces[name].Stewards)
		}
		if len(to) > 0 {
			out = append(out, notify.AgentAlert{Kind: notify.KindDue, Key: n.Key, To: to, Text: n.Text, Space: name})
		}
	}
	return out, nil
}

// accessReviews are the cell's people reviews, for controls' evidence (SB-7101).
func (c *Cell) accessReviews(ctx context.Context) ([]ask.AccessReviewFact, error) {
	if c.Reviews == nil {
		return nil, nil
	}
	rs, err := c.Reviews.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ask.AccessReviewFact, 0, len(rs))
	for _, r := range rs {
		if r.Kind != "" { // an agent review isn't a people review
			continue
		}
		out = append(out, ask.AccessReviewFact{ID: r.ID, Space: r.Space, Quarter: r.Quarter, Completed: r.Completed})
	}
	return out, nil
}

// evidencePack is a framework's evidence over [from, to), signed with the anchor key.
func (c *Cell) evidencePack(ctx context.Context, framework string, from, to time.Time) (ask.SignedPack, error) {
	p, err := c.Parts().Stewards.Evidence(ctx, framework, from, to)
	if err != nil {
		return ask.SignedPack{}, err
	}
	sg, err := c.AnchorSigner(ctx)
	if err != nil {
		return ask.SignedPack{}, err
	}
	return ask.SignPack(p, sg, time.Now())
}

// evidenceCP is GET /v1/cell/evidence for the control plane and sb evidence export.
func (c *Cell) evidenceCP(w http.ResponseWriter, r *http.Request) {
	if !c.guardControlPlane(w, r) {
		return
	}
	from, to, ok := api.PackSpan(r.URL.Query().Get("from"), r.URL.Query().Get("to"), time.Now())
	if !ok {
		refuseJSON(w, errs.EINVAL, "from and to are dates, YYYY-MM-DD, from before to, at most two years apart.")
		return
	}
	sp, err := c.evidencePack(r.Context(), r.URL.Query().Get("framework"), from, to)
	if err != nil {
		refuseJSON(w, errs.EUNAVAIL, "The evidence pack can't be made right now.")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(sp)
}

// operatingLine is the admin's week's line: how many spaces have a part of their operating
// system below half this quarter (SB-7104).
func (c *Cell) operatingLine(ctx context.Context, m manifest.Tenant, now time.Time) ([]ask.AdminLine, error) {
	x := c.Parts().Stewards
	n := 0
	for _, name := range sortedSpaces(m) {
		parts, err := x.OperatingParts(ctx, name, now)
		if err != nil {
			return nil, err
		}
		if ask.Fallen(parts) > 0 {
			n++
		}
	}
	if n == 0 {
		return nil, nil
	}
	return []ask.AdminLine{{Section: "Operating", Text: "spaces with a part of their operating system below half this quarter: " + strconv.Itoa(n), Link: "/?tab=answer"}}, nil
}
