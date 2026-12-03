package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/core/preflight"
	"example.com/second-brain/internal/errs"
	"example.com/second-brain/internal/version"
)

// selfhostPreflight is sb selfhost preflight --config FILE [--to RELEASE] (sb(1),
// sb-selfhost(7) Before an upgrade; SB-9601): whether the cell is fit to take RELEASE, each
// check with its reason and fix. Run the release's own sb to check the configuration under
// its schema; --to defaults to the release this sb is. It reads only, and keeps the result
// where health shows it.
func (e *env) selfhostPreflight(args []string) int {
	const cmd = "sb selfhost preflight"
	usage := errs.New(errs.EUSAGE, "usage: sb selfhost preflight --config FILE [--to RELEASE]")
	var file, to string
	for i := 0; i < len(args); i++ {
		if i+1 >= len(args) {
			return e.fail(cmd, usage)
		}
		switch args[i] {
		case "--config":
			file = args[i+1]
		case "--to":
			to = args[i+1]
		default:
			return e.fail(cmd, usage)
		}
		i++
	}
	if file == "" {
		return e.fail(cmd, usage)
	}
	if to == "" {
		to = "rel_" + version.Version
	}
	cfg, err := wire.Load(file)
	if err != nil {
		// The state directory is still where the backups and gates are kept.
		var bare struct {
			State string `json:"state"`
		}
		if b, rerr := os.ReadFile(file); rerr == nil {
			_ = json.Unmarshal(b, &bare)
		}
		cfg = wire.Config{State: bare.State}
	}
	r := preflight.Run(wire.PreflightFacts(cfg, err, to, time.Now()))
	if cfg.State != "" {
		_ = wire.WritePreflight(cfg.State, r) // health shows the last one; a read-only state still answers
	}
	if e.g.JSON {
		e.json(r)
	} else {
		fmt.Fprintf(e.out, "preflight for %s\n", r.To)
		for _, c := range r.Checks {
			mark := "ok  "
			if !c.OK {
				mark = "FAIL"
			}
			fmt.Fprintf(e.out, "  %s %-9s %s\n", mark, c.Name, c.Detail)
			if c.Fix != "" {
				fmt.Fprintf(e.out, "       fix: %s\n", c.Fix)
			}
		}
	}
	if !r.OK {
		fmt.Fprintf(e.err, "%s: %d of %d checks failed [EPREFLIGHT]\n", cmd, len(r.Failed()), len(r.Checks))
		return errs.Exit(errs.New(errs.EPREFLIGHT, "preflight"))
	}
	return 0
}
