package wire

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"example.com/second-brain/internal/adapters/connectors/box"
	"example.com/second-brain/internal/adapters/connectors/dropbox"
	"example.com/second-brain/internal/adapters/connectors/folder"
	"example.com/second-brain/internal/adapters/connectors/gitlab"
	"example.com/second-brain/internal/adapters/connectors/sites"
	"example.com/second-brain/internal/adapters/connectors/zendesk"
	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/ingest"
	"example.com/second-brain/internal/core/manifest"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/obs"
)

// Box, Dropbox, GitLab, Zendesk and public sites (ADR-0025; SB-6501 to SB-6507): each a
// connector built from connectors.KIND (base, folders, projects) and
// vault://tenants/TENANT/connectors/KIND, read-only. Sites come from the spaces' sites.

// FilesConnector is the connector of a W64 vendor, or false for another vendor.
func FilesConnector(cfg Config, m manifest.Tenant, kind, vendor string, secret func(string) func(context.Context) (string, error), redact *obs.Redactor, hc *http.Client) (ports.Connector, bool, error) {
	cc := cfg.Connectors[kind]
	creds := secret("connectors/" + kind)
	switch vendor {
	case "box":
		if len(cc.Folders) == 0 {
			return nil, true, errors.New("box needs connectors." + kind + ".folders")
		}
		return &box.Connector{Base: orDefault(cc.Base, "https://api.box.com"), Folders: cc.Folders, Creds: creds, HTTP: hc, Redact: redact, Text: folder.Text}, true, nil
	case "dropbox":
		if len(cc.Folders) == 0 {
			return nil, true, errors.New("dropbox needs connectors." + kind + ".folders")
		}
		base := orDefault(cc.Base, "https://api.dropboxapi.com")
		content := "https://content.dropboxapi.com"
		if cc.Base != "" {
			content = cc.Base
		}
		return &dropbox.Connector{Base: base, ContentBase: content, Folders: cc.Folders, Creds: creds, HTTP: hc, Redact: redact, Text: folder.Text}, true, nil
	case "gitlab":
		if len(cc.Projects) == 0 {
			return nil, true, errors.New("gitlab needs connectors." + kind + ".projects")
		}
		return &gitlab.Connector{Base: orDefault(cc.Base, "https://gitlab.com"), Projects: cc.Projects, Creds: creds, HTTP: hc, Redact: redact}, true, nil
	case "zendesk":
		if cc.Base == "" {
			return nil, true, errors.New("zendesk needs connectors." + kind + ".base, https://SUBDOMAIN.zendesk.com")
		}
		return &zendesk.Connector{Base: cc.Base, Creds: creds, HTTP: hc, Redact: redact, Text: folder.Text}, true, nil
	case "sites":
		names := spaceSites(m)
		return &sites.Connector{Sites: func() []string { return names }, HTTP: hc, Text: folder.Text}, true, nil
	}
	return nil, false, nil
}

func orDefault(v, d string) string {
	if v == "" {
		return d
	}
	return v
}

// spaceSites are the sites every space names, once each.
func spaceSites(m manifest.Tenant) []string {
	seen := map[string]bool{}
	var out []string
	for _, n := range sortedSpaces(m) {
		for _, s := range m.Spaces[n].Sites {
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return out
}

// supportEvents drafts a reply note for each new ticket in the Zendesk view each space names
// with on: [request-received] (SB-6505), as the space's first active steward. Only the
// manifest's views are read; the newest ticket seen is kept in state/requests/zendesk-SPACE,
// so a ticket starts one draft, and a view's first read starts from now. Nothing is sent.
func (c *Cell) supportEvents(ctx context.Context) error {
	m := c.Manifest()
	zd, ok := c.Parts().Connectors["tickets"].(*zendesk.Connector)
	if !ok {
		return nil
	}
	for _, name := range sortedSpaces(m) {
		sp := m.Spaces[name]
		if sp.SupportView == "" || !sp.Watches(ask.OnRequestReceived) || !spaceFile.MatchString(name) {
			continue
		}
		p := filepath.Join(c.requestsDir(), "zendesk-"+name)
		since := time.Now().UTC()
		if b, err := os.ReadFile(p); err == nil {
			if t, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(string(b))); err == nil {
				since = t
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		tickets, err := zd.View(ctx, sp.SupportView)
		if err != nil {
			c.Metrics.Add("sb_requests_failed_total", "Service queue reads that failed (SB-6206).", map[string]string{"space": name}, 1)
			continue
		}
		sort.Slice(tickets, func(i, j int) bool { return tickets[i].Created.Before(tickets[j].Created) })
		newest := since
		for _, t := range tickets {
			if !t.Created.After(since) {
				continue
			}
			key := "#" + strconv.FormatInt(t.ID, 10)
			text := "Ticket " + key + ": " + t.Subject + "\n\n" + t.Description
			req := ask.Request{Question: ask.RequestQuestion(t.Subject), File: &ask.FileUpload{Name: "ticket.txt", Data: []byte(text)}}
			if _, err := c.runDraft(ask.WithCustomer(ctx), ask.SpaceKey(name), ask.DraftServiceRequest, "Ticket: "+key+" "+t.Subject, req, false, ""); err != nil {
				return err
			}
			if t.Created.After(newest) {
				newest = t.Created
			}
		}
		if err := os.MkdirAll(c.requestsDir(), 0o700); err != nil {
			return err
		}
		if err := writeAtomic(p, []byte(newest.Format(time.RFC3339Nano)+"\n")); err != nil { // SB-9003: whole or not at all
			return err
		}
	}
	return nil
}

// gitlabHookSync syncs the code connector once, for a verified GitLab webhook.
var gitlabHookSync = func(c *Cell) {
	_ = ingest.Syncer{Pipeline: c.IngestPipeline("code", time.Now), Connector: "code", Cursors: c.Cursors, Now: time.Now}.Once(context.Background())
}

// gitlabHook mounts POST /hooks/gitlab (SB-6503): a GitLab webhook carrying the secret token
// (X-Gitlab-Token) starts a sync of the code connector now, so pr-opened doesn't wait. The
// body is never read as anything but a signal; a delivery without the token, or to a cell
// whose code connector isn't GitLab, is refused.
func (c *Cell) gitlabHook(mux *http.ServeMux) {
	mux.HandleFunc("POST /hooks/gitlab", func(w http.ResponseWriter, r *http.Request) {
		gl, ok := c.Parts().Connectors["code"].(*gitlab.Connector)
		if !ok || !gl.Verify(r.Context(), r.Header.Get("X-Gitlab-Token")) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		c.Metrics.Add("sb_gitlab_webhooks_total", "Verified GitLab webhooks, each a sync of the code connector (SB-6503).", nil, 1)
		c.hooks.Add(1)
		go func() { defer c.hooks.Done(); gitlabHookSync(c) }()
		w.WriteHeader(http.StatusNoContent)
	})
}

// Check is one line of a connector's setup check (SB-6507).
type Check struct {
	Check string `json:"check"`
	OK    bool   `json:"ok"`
	Warn  bool   `json:"warn,omitempty"` // passes, but names something to confirm by hand
	Fix   string `json:"fix,omitempty"`  // a section of docs/runbooks/connectors.md
	What  string `json:"what,omitempty"`
}

// ConnectorRunbook is where every setup check's fix is.
const ConnectorRunbook = "docs/runbooks/connectors.md"

// CheckConnector checks a W64 source's setup (sb selfhost check-connector; SB-6507): its
// credentials answer and can't write, and every folder, project, view and site it names
// answers. Box and Dropbox don't report an app's scopes, so their read-only line is a
// warning that names what to confirm in the vendor's console.
func CheckConnector(ctx context.Context, conn ports.Connector, m manifest.Tenant) ([]Check, error) {
	var out []Check
	add := func(check string, err error, fix, what string) {
		ch := Check{Check: check, OK: err == nil, What: what}
		if err != nil {
			ch.Fix = ConnectorRunbook + "#" + fix
		}
		out = append(out, ch)
	}
	warn := func(check, fix, what string) {
		out = append(out, Check{Check: check, OK: true, Warn: true, Fix: ConnectorRunbook + "#" + fix, What: what})
	}
	refused := func(bad []string) error {
		if len(bad) == 0 {
			return nil
		}
		return fmt.Errorf("write scopes: %s", strings.Join(bad, ", "))
	}
	switch x := conn.(type) {
	case *gitlab.Connector:
		scopes, err := x.Scopes(ctx)
		add("token", err, "gitlab-token", "")
		if err == nil {
			var bad []string
			for _, s := range scopes {
				for _, w := range gitlab.WriteScopes {
					if s == w {
						bad = append(bad, s)
					}
				}
			}
			add("read-only", refused(bad), "gitlab-token", strings.Join(bad, ", "))
		}
		for _, p := range x.Projects {
			add("project "+p, x.Reachable(ctx, p), "gitlab-projects", "")
		}
	case *zendesk.Connector:
		scopes, err := x.Scopes(ctx)
		add("token", err, "zendesk-token", "")
		if err == nil {
			var bad []string
			for _, s := range scopes {
				if s != "read" && !strings.HasSuffix(s, ":read") {
					bad = append(bad, s)
				}
			}
			add("read-only", refused(bad), "zendesk-token", strings.Join(bad, ", "))
		}
		for _, n := range sortedSpaces(m) {
			if v := m.Spaces[n].SupportView; v != "" {
				_, err := x.View(ctx, v)
				add("view "+v+" ("+n+")", err, "zendesk-views", "")
			}
		}
	case *box.Connector:
		_, err := x.Token(ctx)
		add("token", err, "box-app", "")
		if err == nil {
			_, _, err = x.Changes(ctx, "")
			add("folders", err, "box-folders", "")
		}
		warn("read-only", "box-app", "Box doesn't report an app's scopes: confirm it has only Read all files and folders")
	case *dropbox.Connector:
		_, _, err := x.Changes(ctx, "")
		add("folders", err, "dropbox-folders", "")
		warn("read-only", "dropbox-app", "Dropbox doesn't report a team token's scopes: confirm only files.content.read, sharing.read, team_info.read and members.read")
	case *sites.Connector:
		for _, s := range spaceSites(m) {
			add("site "+s, x.Reachable(ctx, s), "sites", "")
		}
	default:
		return nil, fmt.Errorf("%w: no setup check for this connector", ErrConfig)
	}
	return out, nil
}
