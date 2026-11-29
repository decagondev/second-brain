package cli

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/errs"
)

// evidenceExport is sb evidence export [--framework NAME] [--from DATE] [--to DATE]
// [--tenant T | --cell URL] [--out DIR] [--key KEY] (sb-admin(3), Evidence; SB-7103): the
// running cell's signed evidence pack, checked before it writes evidence.json.
func (e *env) evidenceExport(args []string) int {
	const name = "sb evidence export"
	const usage = "usage: sb evidence export [--framework NAME] [--from YYYY-MM-DD] [--to YYYY-MM-DD] [--tenant T | --cell URL] [--out DIR] [--key ed25519:PUB]"
	var o cellOpts
	out, key := ".", ""
	q := url.Values{}
	args = e.localArgs(args)
	for i := 0; i < len(args); i++ {
		if took, err := o.take(args, &i); took {
			if err != nil {
				return e.fail(name, err)
			}
			continue
		}
		switch a := args[i]; a {
		case "--out", "--key", "--framework", "--from", "--to":
			if i+1 >= len(args) {
				return e.fail(name, errs.New(errs.EUSAGE, "%s needs a value", a))
			}
			switch a {
			case "--out":
				out = args[i+1]
			case "--key":
				key = args[i+1]
			default:
				q.Set(a[2:], args[i+1])
			}
			i++
		default:
			return e.fail(name, errs.New(errs.EUSAGE, usage))
		}
	}
	cellURL, _, err := e.cellURL(o)
	if err != nil {
		return e.fail(name, err)
	}
	path := "/v1/cell/evidence"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	raw, err := cellDo(http.MethodGet, cellURL, path, "", nil, 2*time.Minute)
	if err != nil {
		return e.fail(name, err)
	}
	sp, err := ask.VerifyPack(raw, key)
	if err != nil {
		return e.fail(name, errs.New(errs.ECHAIN, "the evidence pack doesn't verify: %v", err))
	}
	js := filepath.Join(out, "evidence.json")
	if err := os.WriteFile(js, raw, 0o600); err != nil {
		return e.fail(name, errs.New(errs.EUSAGE, "cannot write %s: %v", js, err))
	}
	if e.g.JSON {
		return e.json(map[string]any{"json": js, "controls": len(sp.Pack.Controls), "sha256": sp.SHA256, "key": sp.Key})
	}
	fmt.Fprintf(e.out, "evidence: %d control periods in %s, sha256 %s, signed by %s, verified\n", len(sp.Pack.Controls), js, sp.SHA256, sp.Key)
	return 0
}

// evidenceVerify is sb evidence verify FILE [--key KEY]: a pack's hash and signature, and its
// key against --key when given, with no cell.
func (e *env) evidenceVerify(args []string) int {
	const name = "sb evidence verify"
	const usage = "usage: sb evidence verify FILE [--key ed25519:PUB]"
	file, key := "", ""
	args = e.localArgs(args)
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--key" && i+1 < len(args):
			key = args[i+1]
			i++
		case file == "" && len(a) > 0 && a[0] != '-':
			file = a
		default:
			return e.fail(name, errs.New(errs.EUSAGE, usage))
		}
	}
	if file == "" {
		return e.fail(name, errs.New(errs.EUSAGE, usage))
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return e.fail(name, errs.New(errs.EUSAGE, "cannot read %s: %v", file, err))
	}
	sp, err := ask.VerifyPack(raw, key)
	if err != nil {
		return e.fail(name, errs.New(errs.ECHAIN, "the evidence pack doesn't verify: %v", err))
	}
	if e.g.JSON {
		return e.json(map[string]any{"verified": true, "controls": len(sp.Pack.Controls), "sha256": sp.SHA256, "key": sp.Key})
	}
	fmt.Fprintf(e.out, "evidence: %s verified, %d control periods, %s to %s, signed by %s\n", file, len(sp.Pack.Controls), sp.Pack.From, sp.Pack.To, sp.Key)
	return 0
}
