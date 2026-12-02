package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"example.com/second-brain/internal/adapters/model/ollama"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/providers"
	"example.com/second-brain/internal/errs"

	oai "example.com/second-brain/internal/adapters/model/openaicompat"
)

// The local stack's doctor and seed (sb(1), make local; docs/runbooks/local.md; SB-9202,
// SB-9203).

// Runbook is the local runbook; every fix the doctor names is an anchor in it.
const Runbook = "docs/runbooks/local.md"

// Finding is one doctor check: what it checked, whether it passed, and the fix.
type Finding struct {
	Check  string `json:"check"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail,omitempty"`
	Fix    string `json:"fix,omitempty"`
	// Anchor is the runbook section the fix points at.
	Anchor string `json:"anchor,omitempty"`
}

// DoctorFixes are the runbook sections the doctor can point at, so a test holds each one
// to the runbook.
var DoctorFixes = []string{"install-ollama", "ollama-from-wsl", "pull-the-models", "the-model-answers", "install-postgres", "install-pgvector",
	"ports-in-use", "install-go", "install-node", "disk-space", "switch-provider", "offline"}

// localProbes are what the doctor asks the machine; tests replace them.
type localProbes struct {
	run       func(name string, args ...string) (string, error)
	readFile  func(string) ([]byte, error)
	listen    func(addr string) error
	http      *http.Client
	freeBytes func(dir string) (int64, error)
}

func realProbes() localProbes {
	return localProbes{
		run: func(name string, args ...string) (string, error) {
			b, err := exec.Command(name, args...).CombinedOutput()
			return string(b), err
		},
		readFile: os.ReadFile,
		listen: func(addr string) error {
			l, err := net.Listen("tcp", addr)
			if err == nil {
				_ = l.Close()
			}
			return err
		},
		http: &http.Client{Timeout: 2 * time.Minute},
		freeBytes: func(dir string) (int64, error) {
			out, err := exec.Command("df", "-Pk", dir).Output()
			if err != nil {
				return 0, err
			}
			lines := strings.Split(strings.TrimSpace(string(out)), "\n")
			f := strings.Fields(lines[len(lines)-1])
			if len(f) < 4 {
				return 0, fmt.Errorf("df: %q", lines[len(lines)-1])
			}
			kb, err := strconv.ParseInt(f[3], 10, 64)
			return kb * 1024, err
		},
	}
}

var probes = realProbes()

// DoctorOptions are what make local asks the doctor about.
type DoctorOptions struct {
	Ollama, DSN, Provider, Model, Embed string
	Port                                int
	Offline                             bool
}

var (
	versionRe = regexp.MustCompile(`(\d+)\.(\d+)`)
	maintDSN  = regexp.MustCompile(`^(postgres(?:ql)?://[^/?]*/)[^?]*`)
)

// Doctor checks the machine for make local: WSL and how it reaches Ollama, the models, the
// model answering with thinking off, Postgres and pgvector, the ports, Go, Node and disk.
func Doctor(ctx context.Context, o DoctorOptions, p localProbes) []Finding {
	var out []Finding
	add := func(check string, ok bool, detail, fix, anchor string) {
		f := Finding{Check: check, OK: ok, Detail: detail}
		if !ok {
			f.Fix, f.Anchor = fix, anchor
		}
		out = append(out, f)
	}
	wsl := false
	if b, err := p.readFile("/proc/version"); err == nil && strings.Contains(strings.ToLower(string(b)), "microsoft") {
		wsl = true
	}
	if o.Provider == "ollama" || o.Embed != "" {
		probe := ollama.Probe{Base: o.Ollama, HTTP: p.http}
		v, err := probe.Version(ctx)
		switch {
		case err == nil:
			add("ollama", true, "Ollama "+v+" at "+o.Ollama, "", "")
		case wsl:
			add("ollama", false, "Ollama can't be reached at "+o.Ollama+" from WSL",
				"Ollama on Windows must listen beyond its own loopback: set OLLAMA_HOST=0.0.0.0 for your Windows user, restart Ollama, and let WSL through the Windows firewall on port 11434", "ollama-from-wsl")
		default:
			add("ollama", false, "Ollama can't be reached at "+o.Ollama, "install and start Ollama, or set SB_OLLAMA to its address", "install-ollama")
		}
		if err == nil {
			if o.Provider == "ollama" {
				m, err := probe.Show(ctx, o.Model)
				switch {
				case err != nil:
					add("model", false, o.Model+" isn't on the Ollama server", "ollama pull "+o.Model, "pull-the-models")
				case o.Offline && m.Remote:
					add("model", false, o.Model+" runs on "+m.RemoteHost+", not this machine", "offline needs a model on this machine, such as llama3.1:8b: SB_LOCAL_MODEL=llama3.1:8b", "offline")
				default:
					where := "on this machine"
					if m.Remote {
						where = "on Ollama's servers (prompts leave this machine)"
					}
					add("model", true, o.Model+" runs "+where, "", "")
					out = append(out, answers(ctx, o, p))
				}
			}
			if o.Embed != "" {
				if m, err := probe.Show(ctx, o.Embed); err != nil || m.EmbedDim == 0 {
					add("embedder", false, o.Embed+" isn't an embedding model on the Ollama server", "ollama pull "+o.Embed, "pull-the-models")
				} else {
					add("embedder", true, fmt.Sprintf("%s, %d dimensions, on this machine", o.Embed, m.EmbedDim), "", "")
				}
			}
		}
	}
	if o.Provider != "ollama" {
		pr, ok := providers.Lookup(o.Provider)
		switch {
		case !ok:
			add("provider", false, o.Provider+" isn't a provider sb-models(7) names", "pick one of "+strings.Join(providers.Names(), ", "), "switch-provider")
		case o.Offline && pr.Place != providers.PlaceMachine:
			add("provider", false, o.Provider+" is a hosted API", "offline needs a provider on this machine: ollama, llamacpp, vllm or lmstudio", "offline")
		case !pr.Keyless && os.Getenv(pr.KeyEnv) == "":
			add("provider", false, o.Provider+" needs its key in $"+pr.KeyEnv, "export "+pr.KeyEnv+"=… before make local", "switch-provider")
		default:
			add("provider", true, o.Provider+": "+pr.Note, "", "")
		}
	}
	if s, err := p.run("psql", o.DSN, "-Atc", "select 1"); err != nil {
		if strings.Contains(s, "does not exist") {
			add("postgres", true, "Postgres answers; make local creates the database", "", "")
		} else {
			add("postgres", false, "Postgres doesn't answer at "+o.DSN, "install Postgres 17 and start it: sudo apt install -y postgresql-17 && sudo service postgresql start", "install-postgres")
		}
	} else {
		add("postgres", true, "Postgres answers", "", "")
	}
	if s, err := p.run("psql", maintDSN.ReplaceAllString(o.DSN, "${1}postgres"), "-Atc", "select count(*) from pg_available_extensions where name = 'vector'"); err != nil || strings.TrimSpace(s) != "1" {
		add("pgvector", false, "pgvector isn't installed", "sudo apt install -y postgresql-17-pgvector", "install-pgvector")
	} else {
		add("pgvector", true, "pgvector is installed", "", "")
	}
	for _, port := range []int{o.Port, o.Port + 1} {
		if err := p.listen(fmt.Sprintf("127.0.0.1:%d", port)); err != nil {
			add(fmt.Sprintf("port %d", port), false, fmt.Sprintf("something already listens on %d (an earlier make local? make local-stop)", port),
				"make local-stop, or SB_LOCAL_PORT=another port", "ports-in-use")
		} else {
			add(fmt.Sprintf("port %d", port), true, "free", "", "")
		}
	}
	tool := func(name, at, want string, major, minor int, anchor, fix string) {
		s, err := p.run(name, at)
		m := versionRe.FindStringSubmatch(s)
		if err != nil || m == nil {
			add(name, false, name+" isn't installed", fix, anchor)
			return
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		if a < major || (a == major && b < minor) {
			add(name, false, fmt.Sprintf("%s %s.%s is older than %s", name, m[1], m[2], want), fix, anchor)
			return
		}
		add(name, true, fmt.Sprintf("%s %s.%s", name, m[1], m[2]), "", "")
	}
	tool("go", "version", "1.24", 1, 24, "install-go", "install Go 1.24 in WSL (GOTOOLCHAIN=local)")
	tool("node", "-v", "22", 22, 0, "install-node", "install Node 22 in WSL")
	home, _ := os.UserHomeDir()
	if free, err := p.freeBytes(home); err != nil || free < 2<<30 {
		add("disk", false, "less than 2 GB free in "+home, "free some space; the database, index and web build need about 2 GB", "disk-space")
	} else {
		add("disk", true, fmt.Sprintf("%d GB free", free>>30), "", "")
	}
	return out
}

// answers asks the model one short question through Ollama with thinking off, as the cell
// will (SB-9104).
func answers(ctx context.Context, o DoctorOptions, p localProbes) Finding {
	pr, _ := providers.Lookup("ollama")
	c := oai.Client{BaseURL: strings.TrimRight(o.Ollama, "/") + "/v1", HTTP: p.http, ThinkingOff: pr.ThinkingOff,
		Key: func(context.Context) (string, error) { return "", nil }}
	resp, err := c.Complete(ctx, ports.ModelRequest{Model: o.Model, MaxTokens: 64, Messages: []ports.Message{{Role: "user", Content: "Reply with the single word: ok"}}})
	if err != nil || strings.TrimSpace(resp.Text) == "" {
		detail := "the model answered nothing"
		if err != nil {
			detail = "the model didn't answer"
		}
		return Finding{Check: "answers", OK: false, Detail: detail, Fix: "a cloud model needs `ollama signin` on the Windows side; try `ollama run " + o.Model + "` there", Anchor: "the-model-answers"}
	}
	return Finding{Check: "answers", OK: true, Detail: "the model answers with thinking off"}
}

// localDoctor is sb local doctor (sb(1); SB-9202). With --key-variable PROVIDER it only
// prints the provider's key variable, for make local.
func (e *env) localDoctor(args []string) int {
	const cmd = "sb local doctor"
	args = e.localArgs(args)
	o := DoctorOptions{Ollama: "http://127.0.0.1:11434", DSN: "postgres:///sb_local?host=/var/run/postgresql", Provider: "ollama",
		Model: "glm-5.2:cloud", Embed: "nomic-embed-text", Port: 8080}
	for i := 0; i < len(args); i++ {
		next := func() string {
			if i+1 < len(args) {
				i++
				return args[i]
			}
			return ""
		}
		switch args[i] {
		case "--ollama":
			o.Ollama = next()
		case "--dsn":
			o.DSN = next()
		case "--provider":
			o.Provider = next()
		case "--model":
			o.Model = next()
		case "--embed":
			o.Embed = next()
		case "--port":
			o.Port, _ = strconv.Atoi(next())
		case "--offline":
			o.Offline = true
		case "--key-variable":
			p, ok := providers.Lookup(next())
			if !ok {
				return e.fail(cmd, errs.New(errs.EINVAL, "not a provider sb-models(7) names"))
			}
			return e.json(map[string]string{"provider": p.Name, "variable": p.KeyEnv})
		default:
			return e.fail(cmd, errs.New(errs.EUSAGE, "usage: %s [--ollama URL] [--dsn DSN] [--port N] [--provider P] [--model M] [--embed M] [--offline]", cmd))
		}
	}
	if o.Port == 0 {
		return e.fail(cmd, errs.New(errs.EUSAGE, "--port needs a number"))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	findings := Doctor(ctx, o, probes)
	bad := 0
	for _, f := range findings {
		if !f.OK {
			bad++
		}
	}
	if e.g.JSON {
		e.json(map[string]any{"findings": findings, "runbook": Runbook})
	} else {
		for _, f := range findings {
			mark := "ok  "
			if !f.OK {
				mark = "FAIL"
			}
			fmt.Fprintf(e.out, "%s %-10s %s\n", mark, f.Check, f.Detail)
			if !f.OK {
				fmt.Fprintf(e.out, "     fix: %s (%s#%s)\n", f.Fix, Runbook, f.Anchor)
			}
		}
	}
	if bad > 0 {
		return errs.Exit(errs.New(errs.EINVAL, "doctor"))
	}
	return 0
}

// localSeed is sb local seed --cell URL --scim-token-file FILE --people FILE --ids FILE
// (SB-9203): the seeded company's people and groups provisioned over SCIM, as a company's
// IdP would. Their ids are kept in --ids, so running it again changes nothing. It prints
// one line a person.
func (e *env) localSeed(args []string) int {
	const cmd = "sb local seed"
	args = e.localArgs(args)
	var cell, tokenFile, peopleFile, idsFile string
	for i := 0; i+1 < len(args); i += 2 {
		switch args[i] {
		case "--cell":
			cell = strings.TrimRight(args[i+1], "/")
		case "--scim-token-file":
			tokenFile = args[i+1]
		case "--people":
			peopleFile = args[i+1]
		case "--ids":
			idsFile = args[i+1]
		}
	}
	if cell == "" || tokenFile == "" || peopleFile == "" || idsFile == "" || len(args)%2 != 0 {
		return e.fail(cmd, errs.New(errs.EUSAGE, "usage: %s --cell URL --scim-token-file FILE --people FILE --ids FILE", cmd))
	}
	token, err := os.ReadFile(tokenFile)
	if err != nil {
		return e.fail(cmd, errs.New(errs.EINVAL, "can't read %s", tokenFile))
	}
	var people []struct {
		User, Email, Name, Role string
		Groups                  []string
	}
	b, err := os.ReadFile(peopleFile)
	if err != nil || json.Unmarshal(b, &people) != nil {
		return e.fail(cmd, errs.New(errs.EINVAL, "%s isn't a list of people", peopleFile))
	}
	var ids struct{ Users, Groups map[string]string }
	if b, err := os.ReadFile(idsFile); err == nil {
		_ = json.Unmarshal(b, &ids)
	}
	if ids.Users == nil {
		ids.Users, ids.Groups = map[string]string{}, map[string]string{}
	}
	scim := func(method, path, body string) (int, string, error) {
		req, err := http.NewRequest(method, cell+"/scim/v2"+path, strings.NewReader(body))
		if err != nil {
			return 0, "", err
		}
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(token)))
		req.Header.Set("Content-Type", "application/scim+json")
		resp, err := probes.http.Do(req)
		if err != nil {
			return 0, "", err
		}
		defer func() { _ = resp.Body.Close() }()
		rb, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return resp.StatusCode, string(rb), nil
	}
	members := map[string][]string{}
	var order []string
	for _, p := range people {
		if _, ok := ids.Users[p.User]; !ok {
			code, body, err := scim("POST", "/Users", fmt.Sprintf(`{"userName":%q,"name":{"formatted":%q},"emails":[{"value":%q}]}`, p.User, p.Name, p.Email))
			var u struct{ ID string }
			if err != nil || code != http.StatusCreated || json.Unmarshal([]byte(body), &u) != nil {
				return e.fail(cmd, errs.New(errs.EUNAVAIL, "SCIM couldn't add %s (%d); see the api's log", p.User, code))
			}
			ids.Users[p.User] = u.ID
		}
		for _, g := range p.Groups {
			if len(members[g]) == 0 {
				order = append(order, g)
			}
			members[g] = append(members[g], fmt.Sprintf(`{"value":%q}`, ids.Users[p.User]))
		}
	}
	for _, g := range order {
		body := fmt.Sprintf(`{"displayName":%q,"members":[%s]}`, g, strings.Join(members[g], ","))
		if id, ok := ids.Groups[g]; ok {
			if code, _, err := scim("PUT", "/Groups/"+id, body); err == nil && code/100 == 2 {
				continue
			}
		}
		code, rb, err := scim("POST", "/Groups", body)
		var grp struct{ ID string }
		if err != nil || code != http.StatusCreated || json.Unmarshal([]byte(rb), &grp) != nil {
			return e.fail(cmd, errs.New(errs.EUNAVAIL, "SCIM couldn't add the group %s (%d)", g, code))
		}
		ids.Groups[g] = grp.ID
	}
	nb, _ := json.MarshalIndent(ids, "", " ")
	if err := os.MkdirAll(filepath.Dir(idsFile), 0o700); err != nil {
		return e.fail(cmd, errs.New(errs.EINVAL, "%v", err))
	}
	if err := os.WriteFile(idsFile, nb, 0o600); err != nil {
		return e.fail(cmd, errs.New(errs.EINVAL, "%v", err))
	}
	if e.g.JSON {
		return e.json(ids)
	}
	var lines bytes.Buffer
	for _, p := range people {
		fmt.Fprintf(&lines, "%s (%s)\n", p.Name, p.Role)
	}
	_, _ = e.out.Write(lines.Bytes())
	return 0
}
