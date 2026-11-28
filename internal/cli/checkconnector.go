package cli

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"example.com/second-brain/internal/adapters/secrets/localvault"
	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/core/manifest"
	"example.com/second-brain/internal/errs"
)

const checkConnectorUse = "usage: sb selfhost check-connector box|dropbox|gitlab|zendesk|sites --config FILE [--vault DIR]"

// selfhostCheckConnector checks a W64 source's setup (SB-6507): its credentials answer and
// can't write, and every folder, project, view and site it names answers. It reads only and
// prints no secret.
func (e *env) selfhostCheckConnector(args []string) int {
	const cmd = "sb selfhost check-connector"
	args = e.localArgs(args)
	opt := map[string]string{}
	vendor := ""
	for i := 0; i < len(args); i++ {
		switch {
		case (args[i] == "--config" || args[i] == "--vault") && i+1 < len(args):
			opt[args[i]] = args[i+1]
			i++
		case vendor == "" && (args[i] == "box" || args[i] == "dropbox" || args[i] == "gitlab" || args[i] == "zendesk" || args[i] == "sites"):
			vendor = args[i]
		default:
			return e.fail(cmd, errs.New(errs.EUSAGE, checkConnectorUse))
		}
	}
	if opt["--config"] == "" || vendor == "" {
		return e.fail(cmd, errs.New(errs.EUSAGE, checkConnectorUse))
	}
	b, err := os.ReadFile(opt["--config"])
	if err != nil {
		return e.fail(cmd, errs.New(errs.EINVAL, "can't read %s", opt["--config"]))
	}
	cfg, err := wire.Parse(b)
	if err != nil {
		return e.fail(cmd, errs.New(errs.EINVAL, "%s: %v", opt["--config"], err))
	}
	mb, err := os.ReadFile(cfg.Manifest)
	if err != nil {
		return e.fail(cmd, errs.New(errs.EINVAL, "can't read the manifest %s", cfg.Manifest))
	}
	m, ds := manifest.Check(mb)
	if len(ds) > 0 {
		return e.fail(cmd, errs.New(errs.EMANIFEST, "%s: %s", cfg.Manifest, manifest.Count(len(ds))))
	}
	kind := ""
	for k, v := range m.Connectors {
		if v == vendor {
			kind = k
		}
	}
	if kind == "" {
		return e.fail(cmd, errs.New(errs.EINVAL, "the manifest has no %s connector", vendor))
	}
	vault := opt["--vault"]
	if vault == "" {
		vault = cfg.Vault
	}
	v := localvault.Dir{Root: vault}
	secret := func(name string) func(context.Context) (string, error) {
		return func(ctx context.Context) (string, error) { return v.Get(ctx, "vault://tenants/"+cfg.Tenant+"/"+name) }
	}
	conn, _, err := wire.FilesConnector(cfg, m, kind, vendor, secret, nil, &http.Client{Timeout: 30 * time.Second})
	if err != nil {
		return e.fail(cmd, errs.New(errs.EINVAL, "%v", err))
	}
	lines, err := wire.CheckConnector(context.Background(), conn, m)
	if err != nil {
		return e.fail(cmd, errs.New(errs.EINVAL, "%v", err))
	}
	failed := 0
	for _, l := range lines {
		if !l.OK {
			failed++
		}
	}
	if e.g.JSON {
		_ = e.json(map[string]any{"checks": lines, "failed": failed})
	} else {
		for _, l := range lines {
			s := "ok"
			switch {
			case !l.OK:
				s = "fail"
			case l.Warn:
				s = "warn"
			}
			fmt.Fprintf(e.out, "%-4s %-24s %s\n", s, l.Check, l.What)
			if l.Fix != "" {
				fmt.Fprintf(e.out, "     fix: %s\n", l.Fix)
			}
		}
	}
	if failed > 0 {
		return 1
	}
	return 0
}
