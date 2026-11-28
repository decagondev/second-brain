// Package gitlab is the code: gitlab connector (SB-6503; sb-connector(3)): the projects
// sb-cell(5) connectors.code.projects names, on gitlab.com or a self-managed GitLab, with
// their READMEs and docs folders, wiki pages, issues and merge requests, read with a
// read-only token. The live check asks GitLab whether the person may see each project now:
// any signed-in user for a public or internal project, a member at reporter or above for a
// private one. A merge request is a pull request to work events (SB-5301), and a webhook
// verified with its secret token starts a sync at once. Read-only, standard library only
// (ADR-0025).
package gitlab

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"example.com/second-brain/internal/core/ports"
)

// Credentials are vault://tenants/TENANT/connectors/code: a token with read_api and
// read_repository only, and the webhook secret token.
type Credentials struct {
	Token   string `json:"token"`
	Webhook string `json:"webhook_secret,omitempty"`
}

// Registrar is the log redactor, told each secret.
type Registrar interface{ Register(secret string) }

// Connector is one GitLab.
type Connector struct {
	Base     string // https://gitlab.com
	Projects []string
	Creds    func(ctx context.Context) (string, error)
	HTTP     *http.Client
	Redact   Registrar
	Now      func() time.Time

	mu    sync.Mutex
	users map[string]userAt
	stamp map[string]int // a wiki page's version from the last listing
}

type userAt struct {
	id  int
	err error
	at  time.Time
}

// GitLabUsers is the prefilter entry for an item any GitLab user may see, pending the live
// check.
const GitLabUsers = "gitlab:users"

const kind = "code"

// ACLDeadline bounds one ACL batch.
const ACLDeadline = 800 * time.Millisecond

// Reporter is the access level that may read a private project's code, issues and requests.
const Reporter = 20

var _ ports.Connector = (*Connector)(nil)

// Error is GitLab's refusal by status, with its Retry-After.
type Error struct {
	Status int
	Wait   time.Duration
}

func (e *Error) Error() string { return fmt.Sprintf("gitlab: HTTP %d", e.Status) }

// HTTPStatus implements ports.StatusError.
func (e *Error) HTTPStatus() int { return e.Status }

// RetryAfter implements ingest.RetryAfter.
func (e *Error) RetryAfter() time.Duration { return e.Wait }

// APIVersion implements ports.Connector.
func (c *Connector) APIVersion() int { return ports.ConnectorAPIVersion }

func (c *Connector) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

// Credentials reads the vault's credentials.
func (c *Connector) Credentials(ctx context.Context) (Credentials, error) {
	raw, err := c.Creds(ctx)
	if err != nil {
		return Credentials{}, err
	}
	var cr Credentials
	if json.Unmarshal([]byte(raw), &cr) != nil || cr.Token == "" {
		return Credentials{}, errors.New("gitlab: the credentials need a token")
	}
	if c.Redact != nil {
		c.Redact.Register(cr.Token)
		if cr.Webhook != "" {
			c.Redact.Register(cr.Webhook)
		}
	}
	return cr, nil
}

func (c *Connector) get(ctx context.Context, path string, v any) error {
	b, err := c.raw(ctx, path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func (c *Connector) raw(ctx context.Context, path string) ([]byte, error) {
	cr, err := c.Credentials(ctx)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(c.Base, "/")+"/api/v4"+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("PRIVATE-TOKEN", cr.Token)
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gitlab: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		e := &Error{Status: resp.StatusCode}
		if s, err := strconv.Atoi(strings.TrimSpace(resp.Header.Get("Retry-After"))); err == nil && s > 0 {
			e.Wait = time.Duration(s) * time.Second
		}
		return nil, e
	}
	return io.ReadAll(io.LimitReader(resp.Body, 16<<20))
}

func pid(project string) string { return url.PathEscape(project) }

// ref is one item: PROJECT/KIND/KEY, KIND one of blob, wiki, issues, pulls.
func refOf(project, what, key string) string { return project + "/" + what + "/" + key }

func splitRef(id string) (project, what, key string, err error) {
	for _, w := range []string{"/blob/", "/wiki/", "/issues/", "/pulls/"} {
		if i := strings.Index(id, w); i > 0 {
			return id[:i], strings.Trim(w, "/"), id[i+len(w):], nil
		}
	}
	return "", "", "", fmt.Errorf("gitlab: %q isn't a GitLab ref", id)
}

func unix(at string) int {
	t, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return 1
	}
	return int(t.Unix())
}

type cursor struct {
	Versions map[string]int    `json:"versions"`
	Hashes   map[string]string `json:"hashes,omitempty"` // a wiki page's content hash
}

// docPaths are the repository files read: READMEs and anything under docs/.
func docPath(p string) bool {
	low := strings.ToLower(p)
	base := low[strings.LastIndex(low, "/")+1:]
	return strings.HasPrefix(base, "readme") || strings.HasPrefix(low, "docs/") || strings.HasPrefix(low, "doc/")
}

// Changes implements ports.Connector: each project's README and docs files (by their last
// commit), wiki pages (by their content), issues and merge requests (by their last update)
// are listed; a new or newer one is a change and one no longer listed is gone.
func (c *Connector) Changes(ctx context.Context, cur ports.Cursor) (ports.ChangeSet, ports.Cursor, error) {
	var at cursor
	if cur != "" {
		if err := json.Unmarshal([]byte(cur), &at); err != nil {
			return nil, cur, fmt.Errorf("gitlab: a cursor that isn't ours: %w", err)
		}
	}
	next := cursor{Versions: map[string]int{}, Hashes: map[string]string{}}
	var set ports.ChangeSet
	mark := func(id string, v int) {
		next.Versions[id] = v
		if at.Versions[id] != v {
			set = append(set, ports.Change{Ref: ports.SourceRef{Kind: kind, ID: id}})
		}
	}
	stamps := map[string]int{}
	for _, p := range c.Projects {
		var tree []struct {
			Path string `json:"path"`
			Type string `json:"type"`
		}
		if err := c.get(ctx, "/projects/"+pid(p)+"/repository/tree?recursive=true&per_page=100", &tree); err != nil {
			return nil, cur, err
		}
		for _, t := range tree {
			if t.Type != "blob" || !docPath(t.Path) {
				continue
			}
			var commits []struct {
				At string `json:"committed_date"`
			}
			if err := c.get(ctx, "/projects/"+pid(p)+"/repository/commits?per_page=1&path="+url.QueryEscape(t.Path), &commits); err != nil {
				return nil, cur, err
			}
			v := 1
			if len(commits) > 0 {
				v = unix(commits[0].At)
			}
			mark(refOf(p, "blob", t.Path), v)
		}
		var wiki []struct {
			Slug    string `json:"slug"`
			Content string `json:"content"`
		}
		if err := c.get(ctx, "/projects/"+pid(p)+"/wikis?with_content=1", &wiki); err != nil && !isNotFound(err) {
			return nil, cur, err
		}
		for _, w := range wiki {
			id := refOf(p, "wiki", w.Slug)
			sum := sha256.Sum256([]byte(w.Content))
			h := hex.EncodeToString(sum[:8])
			v := at.Versions[id]
			if at.Hashes[id] != h {
				v++ // the wiki says nothing of when a page changed: a new text is a new version
			}
			next.Hashes[id] = h
			stamps[id] = v
			mark(id, v)
		}
		for _, what := range []string{"issues", "merge_requests"} {
			for page := 1; ; page++ {
				var items []struct {
					IID     int    `json:"iid"`
					Updated string `json:"updated_at"`
				}
				if err := c.get(ctx, "/projects/"+pid(p)+"/"+what+"?state=all&per_page=100&page="+strconv.Itoa(page), &items); err != nil {
					return nil, cur, err
				}
				for _, it := range items {
					w := "issues"
					if what == "merge_requests" {
						w = "pulls"
					}
					mark(refOf(p, w, strconv.Itoa(it.IID)), unix(it.Updated))
				}
				if len(items) < 100 {
					break
				}
			}
		}
	}
	c.mu.Lock()
	c.stamp = stamps
	c.mu.Unlock()
	var gone []string
	for id := range at.Versions {
		if _, ok := next.Versions[id]; !ok {
			gone = append(gone, id)
		}
	}
	sort.Strings(gone)
	for _, id := range gone {
		set = append(set, ports.Change{Ref: ports.SourceRef{Kind: kind, ID: id}, Deleted: true})
	}
	b, _ := json.Marshal(next)
	return set, ports.Cursor(b), nil
}

func isNotFound(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.Status == http.StatusNotFound
}

type project struct {
	ID         int    `json:"id"`
	Path       string `json:"path_with_namespace"`
	Visibility string `json:"visibility"`
	WebURL     string `json:"web_url"`
}

// Fetch implements ports.Connector: the item's text, version, location and link; its ACL
// copy is anyone for a public project and any GitLab user otherwise, the live check deciding.
func (c *Connector) Fetch(ctx context.Context, ref ports.SourceRef) (ports.Document, error) {
	p, what, key, err := splitRef(ref.ID)
	if err != nil {
		return ports.Document{}, err
	}
	var pr project
	if err := c.get(ctx, "/projects/"+pid(p), &pr); err != nil {
		return ports.Document{}, err
	}
	doc := ports.Document{Ref: ref, ACLPrefilter: []string{GitLabUsers}}
	if pr.Visibility == "public" {
		doc.ACLPrefilter = []string{"anyone"}
	}
	switch what {
	case "blob":
		b, err := c.raw(ctx, "/projects/"+pid(p)+"/repository/files/"+url.PathEscape(key)+"/raw?ref=HEAD")
		if err != nil {
			return ports.Document{}, err
		}
		var commits []struct {
			At string `json:"committed_date"`
		}
		if err := c.get(ctx, "/projects/"+pid(p)+"/repository/commits?per_page=1&path="+url.QueryEscape(key), &commits); err != nil {
			return ports.Document{}, err
		}
		doc.Version, doc.Title, doc.Text, doc.Location = 1, key[strings.LastIndex(key, "/")+1:], string(b), "/"+p+"/"+key
		if len(commits) > 0 {
			doc.Version = unix(commits[0].At)
		}
	case "wiki":
		var w struct {
			Title   string `json:"title"`
			Content string `json:"content"`
		}
		if err := c.get(ctx, "/projects/"+pid(p)+"/wikis/"+url.PathEscape(key), &w); err != nil {
			return ports.Document{}, err
		}
		c.mu.Lock()
		v := c.stamp[ref.ID]
		c.mu.Unlock()
		if v == 0 {
			v = 1
		}
		doc.Version, doc.Title, doc.Text, doc.Location = v, w.Title, w.Content, "/"+p+"/wiki/"+key
	case "issues", "pulls":
		path := "issues"
		if what == "pulls" {
			path = "merge_requests"
		}
		var it struct {
			Title       string   `json:"title"`
			Description string   `json:"description"`
			State       string   `json:"state"`
			Updated     string   `json:"updated_at"`
			Labels      []string `json:"labels"`
			Author      struct {
				Username string `json:"username"`
			} `json:"author"`
		}
		if err := c.get(ctx, "/projects/"+pid(p)+"/"+path+"/"+url.PathEscape(key), &it); err != nil {
			return ports.Document{}, err
		}
		var notes []struct {
			Body   string `json:"body"`
			System bool   `json:"system"`
		}
		if err := c.get(ctx, "/projects/"+pid(p)+"/"+path+"/"+url.PathEscape(key)+"/notes?per_page=100&sort=asc", &notes); err != nil {
			return ports.Document{}, err
		}
		var b strings.Builder
		b.WriteString("Status: " + it.State + "\n")
		if len(it.Labels) > 0 {
			b.WriteString("Labels: " + strings.Join(it.Labels, ", ") + "\n")
		}
		b.WriteString("\n" + it.Description + "\n")
		for _, n := range notes {
			if !n.System && strings.TrimSpace(n.Body) != "" {
				b.WriteString("\n" + n.Body + "\n")
			}
		}
		doc.Version, doc.Title, doc.Text, doc.Location = unix(it.Updated), it.Title, b.String(), "/"+p+"/"+what+"/"+key
	}
	return doc, nil
}

// ErrNoUser is an email no active GitLab user has.
var ErrNoUser = errors.New("gitlab: no such user")

// UserID is the active GitLab user with this email, cached a minute.
func (c *Connector) UserID(ctx context.Context, email string) (int, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	c.mu.Lock()
	if u, ok := c.users[email]; ok && c.now().Sub(u.at) < time.Minute {
		c.mu.Unlock()
		return u.id, u.err
	}
	c.mu.Unlock()
	var us []struct {
		ID    int    `json:"id"`
		State string `json:"state"`
		Email string `json:"email"`
		Pub   string `json:"public_email"`
	}
	if err := c.get(ctx, "/users?search="+url.QueryEscape(email), &us); err != nil {
		return 0, err
	}
	id, err := 0, ErrNoUser
	n := 0
	for _, u := range us {
		if u.State == "active" && (strings.EqualFold(u.Email, email) || strings.EqualFold(u.Pub, email)) {
			id, n = u.ID, n+1
		}
	}
	if n == 1 {
		err = nil
	} else {
		id = 0
	}
	c.mu.Lock()
	if c.users == nil {
		c.users = map[string]userAt{}
	}
	c.users[email] = userAt{id: id, err: err, at: c.now()}
	c.mu.Unlock()
	return id, err
}

// ACL implements ports.Connector: by project, live: a public or internal project is Allow
// to any active GitLab user, a private one to a member at reporter or above; a project that
// is gone is Deny; anything else that fails, or is late, is Unknown.
func (c *Connector) ACL(ctx context.Context, u ports.UserRef, refs []ports.SourceRef) ([]ports.Verdict, error) {
	out := make([]ports.Verdict, len(refs))
	if u.Email == "" {
		return out, nil
	}
	ctx, cancel := context.WithTimeout(ctx, ACLDeadline)
	defer cancel()
	uid, err := c.UserID(ctx, u.Email)
	if errors.Is(err, ErrNoUser) {
		for i := range out {
			out[i] = ports.VerdictDeny
		}
		return out, nil
	}
	if err != nil {
		return out, nil
	}
	byProject := map[string]ports.Verdict{}
	for i, r := range refs {
		p, _, _, err := splitRef(r.ID)
		if err != nil {
			continue
		}
		v, ok := byProject[p]
		if !ok {
			v = c.projectVerdict(ctx, p, uid)
			byProject[p] = v
		}
		out[i] = v
	}
	if ctx.Err() != nil {
		return make([]ports.Verdict, len(refs)), nil
	}
	return out, nil
}

func (c *Connector) projectVerdict(ctx context.Context, p string, uid int) ports.Verdict {
	var pr project
	if err := c.get(ctx, "/projects/"+pid(p), &pr); err != nil {
		if isNotFound(err) {
			return ports.VerdictDeny
		}
		return ports.VerdictUnknown
	}
	if pr.Visibility == "public" || pr.Visibility == "internal" {
		return ports.VerdictAllow
	}
	var m struct {
		AccessLevel int    `json:"access_level"`
		State       string `json:"state"`
	}
	if err := c.get(ctx, "/projects/"+pid(p)+"/members/all/"+strconv.Itoa(uid), &m); err != nil {
		if isNotFound(err) {
			return ports.VerdictDeny
		}
		return ports.VerdictUnknown
	}
	if m.AccessLevel >= Reporter && (m.State == "" || m.State == "active") {
		return ports.VerdictAllow
	}
	return ports.VerdictDeny
}

// Act implements ports.Connector: GitLab is read-only.
func (c *Connector) Act(context.Context, ports.Action, ports.IdempotencyKey) (ports.Receipt, error) {
	return ports.Receipt{}, errors.New("gitlab: ENOTSUP: GitLab is read-only")
}

// Verify checks a webhook delivery's X-Gitlab-Token against the webhook secret (SB-6503).
func (c *Connector) Verify(ctx context.Context, token string) bool {
	cr, err := c.Credentials(ctx)
	if err != nil || cr.Webhook == "" || token == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(cr.Webhook), []byte(token)) == 1
}

// WriteScopes are token scopes that can write; the setup check refuses a token with any.
var WriteScopes = []string{"api", "write_repository", "write_registry", "sudo", "admin_mode", "write_package_registry", "create_runner"}

// Scopes are the token's scopes (GET /personal_access_tokens/self), for the setup check.
func (c *Connector) Scopes(ctx context.Context) ([]string, error) {
	var t struct {
		Scopes []string `json:"scopes"`
		Active bool     `json:"active"`
	}
	if err := c.get(ctx, "/personal_access_tokens/self", &t); err != nil {
		return nil, err
	}
	if !t.Active {
		return nil, errors.New("gitlab: the token isn't active")
	}
	return t.Scopes, nil
}

// Reachable checks a project answers.
func (c *Connector) Reachable(ctx context.Context, p string) error {
	var pr project
	return c.get(ctx, "/projects/"+pid(p), &pr)
}
