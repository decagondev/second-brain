package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"example.com/second-brain/internal/core/golive"
	"example.com/second-brain/internal/core/manifest"
	"example.com/second-brain/internal/errs"
)

// Setting a company up in an afternoon (sb-tenant(1), sb-space(1); SB-9501 to SB-9507).

// cellArgs takes --cell and --tenant, and the flags named in more (each with a value).
func (e *env) cellArgs(name, usage string, args []string, more ...string) (cellOpts, map[string]string, int, bool) {
	var o cellOpts
	vals := map[string]string{}
	args = e.localArgs(args)
	for i := 0; i < len(args); i++ {
		took, err := o.take(args, &i)
		if err != nil {
			return o, nil, e.fail(name, err), false
		}
		if took {
			continue
		}
		known := false
		for _, f := range more {
			if args[i] == f && i+1 < len(args) {
				vals[f] = args[i+1]
				i++
				known = true
				break
			}
		}
		if !known {
			return o, nil, e.fail(name, errs.New(errs.EUSAGE, "%s", usage)), false
		}
	}
	return o, vals, 0, true
}

// tenantSetup is sb tenant setup (--cell URL | --tenant T): the setup checklist, exit 1 while
// any step is left (SB-9501).
func (e *env) tenantSetup(args []string) int {
	const name = "sb tenant setup"
	o, _, code, ok := e.cellArgs(name, "usage: sb tenant setup (--cell URL | --tenant T)", args)
	if !ok {
		return code
	}
	cellURL, _, err := e.cellURL(o)
	if err != nil {
		return e.fail(name, err)
	}
	raw, err := cellDo(http.MethodGet, cellURL, "/v1/cell/setup", "", nil, time.Minute)
	if err != nil {
		return e.fail(name, err)
	}
	var c golive.Checklist
	if json.Unmarshal(raw, &c) != nil {
		return e.fail(name, errs.New(errs.EUNAVAIL, "the cell's answer isn't a setup checklist"))
	}
	left := len(c.Steps) - c.Done
	if e.g.JSON {
		if code := e.json(c); code != 0 || left == 0 {
			return code
		}
		return 1
	}
	for _, s := range c.Steps {
		fmt.Fprintf(e.out, "%-8s %-22s %s\n", s.State, s.ID, s.Evidence)
		if s.Fix != "" {
			fmt.Fprintf(e.out, "         %-22s fix: %s\n", "", s.Fix)
		}
	}
	if left == 0 {
		fmt.Fprintln(e.out, "setup: done, the cell is live")
		return 0
	}
	fmt.Fprintf(e.out, "setup: %d of %d done; next: %s\n", c.Done, len(c.Steps), c.Next)
	return 1
}

// openFindings are the critical and high findings still open in a findings register
// (security/findings.yaml), by id: a check the cell can't make itself.
func openFindings(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []string
	id, sev := "", ""
	flush := func(status string) {
		if id != "" && (sev == "critical" || sev == "high") && status == "open" {
			out = append(out, id)
		}
	}
	for _, line := range strings.Split(string(b), "\n") {
		t := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(t, "- id:"):
			id, sev = strings.TrimSpace(strings.TrimPrefix(t, "- id:")), ""
		case strings.HasPrefix(t, "severity:"):
			sev = strings.TrimSpace(strings.TrimPrefix(t, "severity:"))
		case strings.HasPrefix(t, "status:"):
			flush(strings.TrimSpace(strings.TrimPrefix(t, "status:")))
		}
	}
	return out, nil
}

// readyVerdict is the cell's go or no-go with the findings register's check added.
func (e *env) readyVerdict(name, usage string, args []string) (v golive.Verdict, cellURL, reason string, code int, ok bool) {
	o, vals, code, ok := e.cellArgs(name, usage, args, "--findings", "--reason")
	if !ok {
		return v, "", "", code, false
	}
	cellURL, _, err := e.cellURL(o)
	if err != nil {
		return v, "", "", e.fail(name, err), false
	}
	raw, err := cellDo(http.MethodGet, cellURL, "/v1/cell/ready", "", nil, time.Minute)
	if err != nil {
		return v, "", "", e.fail(name, err), false
	}
	if json.Unmarshal(raw, &v) != nil {
		return v, "", "", e.fail(name, errs.New(errs.EUNAVAIL, "the cell's answer isn't a go-live check")), false
	}
	file := vals["--findings"]
	if file == "" {
		if _, err := os.Stat("security/findings.yaml"); err == nil {
			file = "security/findings.yaml"
		}
	}
	if file != "" {
		open, err := openFindings(file)
		if err != nil {
			return v, "", "", e.fail(name, errs.New(errs.EUSAGE, "can't read %s", file)), false
		}
		c := golive.Check{ID: "findings", OK: len(open) == 0, Evidence: "no critical or high finding open in " + file}
		if len(open) > 0 {
			c.Evidence, c.Fix = "open: "+strings.Join(open, ", "), "security/README.md"
		}
		v = v.Add(c)
	}
	return v, cellURL, vals["--reason"], 0, true
}

func (e *env) printVerdict(v golive.Verdict) {
	for _, c := range v.Checks {
		mark := "ok  "
		if !c.OK {
			mark = "FAIL"
		}
		fmt.Fprintf(e.out, "%s %-9s %s\n", mark, c.ID, c.Evidence)
		if c.Fix != "" {
			fmt.Fprintf(e.out, "               fix: %s\n", c.Fix)
		}
	}
	if v.Go {
		fmt.Fprintln(e.out, "ready: go")
	} else {
		fmt.Fprintf(e.out, "ready: no-go, %d blockers\n", len(v.Blockers))
	}
}

// tenantReady is sb tenant ready (--cell URL | --tenant T) [--findings FILE]: go or no-go,
// exit 1 on no-go (SB-9507).
func (e *env) tenantReady(args []string) int {
	const name = "sb tenant ready"
	v, _, _, code, ok := e.readyVerdict(name, "usage: sb tenant ready (--cell URL | --tenant T) [--findings FILE]", args)
	if !ok {
		return code
	}
	if e.g.JSON {
		if code := e.json(v); code != 0 || v.Go {
			return code
		}
		return 1
	}
	e.printVerdict(v)
	if !v.Go {
		return 1
	}
	return 0
}

// tenantLive is sb tenant live (--cell URL | --tenant T) --reason TEXT [--findings FILE]: on
// a go, marks the cell live, audited, and ends the setup checklist; ENOTREADY on no-go.
func (e *env) tenantLive(args []string) int {
	const name = "sb tenant live"
	v, cellURL, reason, code, ok := e.readyVerdict(name, "usage: sb tenant live (--cell URL | --tenant T) --reason TEXT [--findings FILE]", args)
	if !ok {
		return code
	}
	if strings.TrimSpace(reason) == "" {
		return e.fail(name, errs.New(errs.EUSAGE, "say why with --reason, such as --reason \"Gate 1 passed\""))
	}
	if !v.Go {
		e.printVerdict(v)
		return e.fail(name, errs.New(errs.ENOTREADY, "not ready to go live: %d blockers", len(v.Blockers)))
	}
	body, _ := json.Marshal(map[string]string{"reason": reason})
	if _, err := cellDo(http.MethodPost, cellURL, "/v1/cell/go-live", "application/json", body, time.Minute); err != nil {
		return e.fail(name, err)
	}
	if e.g.JSON {
		return e.json(map[string]any{"live": true})
	}
	fmt.Fprintln(e.out, "live: the cell is live; the setup checklist is done")
	return 0
}

// tenantTemplates is sb tenant templates: the company templates (SB-9502).
func (e *env) tenantTemplates(args []string) int {
	const name = "sb tenant templates"
	if len(e.localArgs(args)) != 0 {
		return e.fail(name, errs.New(errs.EUSAGE, "usage: sb tenant templates"))
	}
	all := manifest.TenantTemplates()
	if e.g.JSON {
		return e.json(map[string]any{"templates": all})
	}
	for _, t := range all {
		fmt.Fprintf(e.out, "%-10s %s\n", t.Name, t.About)
	}
	return 0
}

// tenantInit is sb tenant init FILE --template NAME: writes a company template's commented
// manifest to FILE, never over an existing file (SB-9502).
func (e *env) tenantInit(args []string) int {
	const name = "sb tenant init"
	const usage = "usage: sb tenant init FILE --template small|services|regulated"
	args = e.localArgs(args)
	var file, tpl string
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--template" && i+1 < len(args):
			tpl = args[i+1]
			i++
		case file == "" && !strings.HasPrefix(args[i], "-"):
			file = args[i]
		default:
			return e.fail(name, errs.New(errs.EUSAGE, usage))
		}
	}
	if file == "" || tpl == "" {
		return e.fail(name, errs.New(errs.EUSAGE, usage))
	}
	t, ok := manifest.TenantTemplateFor(tpl)
	if !ok {
		return e.fail(name, errs.New(errs.EUSAGE, "no template %q; sb tenant templates lists them", tpl))
	}
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return e.fail(name, errs.New(errs.EUSAGE, "can't create %s (it may exist already; init never overwrites)", file))
	}
	_, err = f.Write(t.Body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return e.fail(name, errs.New(errs.EUSAGE, "can't write %s", file))
	}
	if e.g.JSON {
		return e.json(map[string]any{"file": file, "template": tpl})
	}
	fmt.Fprintf(e.out, "%s: written from the %s template; edit it, then sb tenant check %s\n", file, tpl, file)
	return 0
}

// spaceSample is sb space add-sample|remove-sample (--cell URL | --tenant T) (SB-9503).
func (e *env) spaceSample(add bool, args []string) int {
	name := "sb space remove-sample"
	method := http.MethodDelete
	if add {
		name, method = "sb space add-sample", http.MethodPost
	}
	o, _, code, ok := e.cellArgs(name, "usage: "+name+" (--cell URL | --tenant T)", args)
	if !ok {
		return code
	}
	cellURL, _, err := e.cellURL(o)
	if err != nil {
		return e.fail(name, err)
	}
	if _, err := cellDo(method, cellURL, "/v1/cell/sample", "", nil, time.Minute); err != nil {
		return e.fail(name, err)
	}
	if e.g.JSON {
		return e.json(map[string]any{"sample": add})
	}
	if add {
		fmt.Fprintln(e.out, "sample: the sample space is loaded for operators and the pilot group")
	} else {
		fmt.Fprintln(e.out, "sample: the sample space is removed")
	}
	return 0
}
