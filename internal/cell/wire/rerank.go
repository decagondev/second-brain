package wire

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"example.com/second-brain/internal/adapters/model/rerank"
	"example.com/second-brain/internal/core/budget"
	"example.com/second-brain/internal/core/manifest"
	"example.com/second-brain/internal/core/ports"
)

// The reranker (SB-6302; sb-cell(5), model.rerank): a llama.cpp server with --reranking
// (the rerank profile on a box, local: true) or a provider's rerank endpoint, its key at
// vault://tenants/TENANT/model-rerank. It is used only in a space whose manifest lists
// retrieval: [rerank], only while the evals job has gated it for the release the cell runs
// (LAW-06), inside model.region (LAW-33, checked at start), and, when it has a price, only
// while the month's spend is under budget. Each call counts in the answer's cost and the
// month's spend.

// RerankGatePath is where the evals job writes the release the reranker passed.
func RerankGatePath(state string) string { return filepath.Join(state, "evals", "rerank-gated") }

// ErrRerankBudget is a reranker the month's budget has no room for.
var ErrRerankBudget = errors.New("wire: the month's budget has no room for the reranker")

// checkRerank checks model.rerank: a base and an id, a price unless local, and a region
// inside model.region (LAW-33).
func (c Config) checkRerank() error {
	r := c.Model.Rerank
	if r.Base == "" && r.ID == "" {
		return nil
	}
	if r.Base == "" || r.ID == "" {
		return fmt.Errorf("%w: model.rerank needs a base and an id", ErrConfig)
	}
	if !r.Local && r.Per1KUSD <= 0 {
		return fmt.Errorf("%w: model.rerank needs per_1k_usd unless local, or the budget can't be kept", ErrConfig)
	}
	if c.Model.Region != "" && !r.Local && r.Region != c.Model.Region {
		return fmt.Errorf("%w: model.rerank.region %q is outside model.region %q", ErrConfig, r.Region, c.Model.Region)
	}
	return nil
}

// rerankClient is the configured reranker, nil for none.
func (c *Cell) rerankClient() ports.Reranker {
	r := c.Config.Model.Rerank
	if r.Base == "" {
		return nil
	}
	hc := c.opt.ConnectorHTTP
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	var key func(context.Context) (string, error)
	if !r.Local {
		key = c.Secret("model-rerank")
	}
	return rerank.Client{Base: r.Base, Model: r.ID, Key: key, HTTP: hc}
}

// metered is the reranker an answer uses: gated, within the budget, and counted.
type metered struct {
	c *Cell
	r ports.Reranker
}

func (m metered) Rerank(ctx context.Context, q string, ps []string) ([]float64, error) {
	c := m.c
	if !c.gated(RerankGatePath(c.Config.State)) {
		return nil, ErrNotGated
	}
	price := c.Config.Model.Rerank.Per1KUSD
	month := time.Now().UTC().Format("2006-01")
	meter := c.Usage.Spend()
	if b := float64(c.Manifest().BudgetUSDMonth); price > 0 && b > 0 {
		if spent, err := meter.Spent(ctx, c.Config.Tenant, month); err != nil || spent >= b {
			return nil, ErrRerankBudget // over the budget, or one that can't be read: nothing is sent
		}
	}
	start := time.Now()
	scores, err := m.r.Rerank(ctx, q, ps)
	c.Metrics.Add("sb_rerank_calls_total", "Reranker calls by outcome (SB-6302).", map[string]string{"ok": strconv.FormatBool(err == nil)}, 1)
	c.Metrics.Add("sb_rerank_seconds_total", "Seconds spent reranking (SB-6302).", nil, time.Since(start).Seconds())
	if err != nil {
		return nil, err
	}
	if usd := price / 1000; usd > 0 {
		budget.TallyOf(ctx).AddUSD(usd)
		if err := meter.Add(ctx, c.Config.Tenant, month, usd); err != nil {
			return nil, err
		}
	}
	return scores, nil
}

// reranker is what the ask agent reranks with, nil for none.
func (c *Cell) reranker() ports.Reranker {
	r := c.rerankClient()
	if r == nil {
		return nil
	}
	return metered{c: c, r: r}
}

// usesIn says a space turns retrieval setting r on (SB-6302, SB-6305): its own retrieval,
// else its department's. A company-wide ask uses none.
func usesIn(m manifest.Tenant, r string) func(space string) bool {
	return func(space string) bool {
		if len(space) < 4 || space[:4] != "spc_" {
			return false
		}
		return m.Effective(space[4:]).Uses(r)
	}
}

// RerankProbes is how many probes the reranker must order right.
const RerankProbes = 3

// gateRerank writes the reranker's gate for this release: shown a passage holding a random
// code word among unrelated ones, it must score that passage highest, every time.
func (c *Cell) gateRerank(ctx context.Context, rnd *rand.Rand) error {
	r := c.rerankClient()
	if r == nil {
		return nil
	}
	ok := true
	for i := 0; i < RerankProbes && ok; i++ {
		word := fmt.Sprintf("K%06d", rnd.Intn(1000000))
		ps := []string{"The canteen opens at eight and closes at three.", "Parking permits are renewed every January.",
			"The vault code for the archive room is " + word + ".", "Printers on the second floor take A3 paper."}
		rnd.Shuffle(len(ps), func(a, b int) { ps[a], ps[b] = ps[b], ps[a] })
		scores, err := r.Rerank(ctx, "What is the vault code for the archive room?", ps)
		if err != nil || len(scores) != len(ps) {
			ok = false
			break
		}
		best := 0
		for j := range scores {
			if scores[j] > scores[best] {
				best = j
			}
		}
		ok = ps[best] == "The vault code for the archive room is "+word+"."
	}
	return writeGate(RerankGatePath(c.Config.State), c.Release, ok)
}
