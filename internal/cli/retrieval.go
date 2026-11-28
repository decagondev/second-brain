package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"example.com/second-brain/internal/errs"
)

// retrievalCompare runs a space's kept test questions without and with a retrieval setting
// (sb-eval(1), sb retrieval compare; SB-6307): POST /v1/admin/retrieval/compare. It writes
// nothing to the index; the cell keeps the result, which a steward's proposal to turn the
// setting on then carries.
func (e *env) retrievalCompare(args []string) int {
	const name = "sb retrieval compare"
	const usage = "usage: sb retrieval compare --space NAME --with rerank|exact (--cell URL | --tenant T) [--json]"
	var o cellOpts
	space, with := "", ""
	args = e.localArgs(args)
	for i := 0; i < len(args); i++ {
		took, err := o.take(args, &i)
		if err != nil {
			return e.fail(name, err)
		}
		if took {
			continue
		}
		switch {
		case args[i] == "--space" && i+1 < len(args):
			space = args[i+1]
			i++
		case args[i] == "--with" && i+1 < len(args):
			with = args[i+1]
			i++
		default:
			return e.fail(name, errs.New(errs.EUSAGE, "unexpected %s; %s", args[i], usage))
		}
	}
	if space == "" || (with != "rerank" && with != "exact") {
		return e.fail(name, errs.New(errs.EUSAGE, "name the space and the setting; %s", usage))
	}
	cellURL, _, err := e.cellURL(o)
	if err != nil {
		return e.fail(name, err)
	}
	body, _ := json.Marshal(map[string]string{"space": space, "with": with})
	raw, err := cellDo(http.MethodPost, cellURL, "/v1/admin/retrieval/compare", "application/json", body, 30*time.Minute)
	if err != nil {
		return e.fail(name, err)
	}
	var r struct {
		ID     string `json:"id"`
		Before struct {
			Cases int     `json:"cases"`
			A5    float64 `json:"at_5"`
			A10   float64 `json:"at_10"`
			P95   int64   `json:"p95_ms"`
		} `json:"before"`
		After struct {
			Cases int     `json:"cases"`
			A5    float64 `json:"at_5"`
			A10   float64 `json:"at_10"`
			P95   int64   `json:"p95_ms"`
		} `json:"after"`
		Cost float64 `json:"cost_per_answer_usd"`
	}
	if json.Unmarshal(raw, &r) != nil || r.ID == "" {
		return e.fail(name, errs.New(errs.EUNAVAIL, "the cell's answer isn't a comparison"))
	}
	if e.g.JSON {
		var all map[string]any
		_ = json.Unmarshal(raw, &all)
		return e.json(all)
	}
	fmt.Fprintf(e.out, "%s in %s, over %d kept test questions (%s):\n", with, space, r.After.Cases, r.ID)
	fmt.Fprintf(e.out, "  %-10s %9s %9s %9s\n", "", "recall@5", "recall@10", "p95 ms")
	fmt.Fprintf(e.out, "  %-10s %9.2f %9.2f %9d\n", "without", r.Before.A5, r.Before.A10, r.Before.P95)
	fmt.Fprintf(e.out, "  %-10s %9.2f %9.2f %9d\n", "with", r.After.A5, r.After.A10, r.After.P95)
	fmt.Fprintf(e.out, "  cost per answer: $%.4f\n", r.Cost)
	fmt.Fprintf(e.out, "A steward's proposal of retrieval: [%s] in %s now carries this result for 30 days.\n", with, space)
	return 0
}
