// Package box is the docs: box connector (SB-6501; sb-connector(3)): the files under the
// Box folders sb-cell(5) connectors.docs.folders names, read through the cell's readers,
// with each file's collaborations, its folders' and its owner as the ACL copy, and Box's own
// answer, as the person, as the live check. A shared link open to the company or to anyone
// makes a file wide (SB-5401). Read-only, standard library only (ADR-0025).
package box

import (
	"context"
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

// Credentials are vault://tenants/TENANT/connectors/docs for a Box app with client
// credentials, read-only scopes, acting in one enterprise.
type Credentials struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	EnterpriseID string `json:"enterprise_id"`
}

// Registrar is the log redactor, told each secret.
type Registrar interface{ Register(secret string) }

// Connector is one Box enterprise.
type Connector struct {
	Base    string // https://api.box.com
	Folders []string
	Creds   func(ctx context.Context) (string, error)
	HTTP    *http.Client
	Redact  Registrar
	// Text reads a file's bytes as text by its name; false skips the file.
	Text func(name string, b []byte) (string, bool)
	Now  func() time.Time

	mu    sync.Mutex
	token string
	until time.Time
	users map[string]userAt
}

type userAt struct {
	id  string
	err error
	at  time.Time
}

// BoxUsers is the prefilter entry for a file any user of the enterprise may open; the live
// check decides.
const BoxUsers = "box:users"

const kind = "docs"

// ACLDeadline bounds one ACL batch; a late answer is Unknown.
const ACLDeadline = 800 * time.Millisecond

// MaxFileBytes is the largest file read.
const MaxFileBytes = 20 << 20

var _ ports.Connector = (*Connector)(nil)

// Error is Box's refusal by status, and the Retry-After it sent.
type Error struct {
	Status int
	Wait   time.Duration
}

func (e *Error) Error() string { return fmt.Sprintf("box: HTTP %d", e.Status) }

// HTTPStatus implements ports.StatusError.
func (e *Error) HTTPStatus() int { return e.Status }

// RetryAfter implements ingest.RetryAfter (SB-6004).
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
	if json.Unmarshal([]byte(raw), &cr) != nil || cr.ClientID == "" || cr.ClientSecret == "" || cr.EnterpriseID == "" {
		return Credentials{}, errors.New("box: the credentials need client_id, client_secret and enterprise_id")
	}
	if c.Redact != nil {
		c.Redact.Register(cr.ClientSecret)
	}
	return cr, nil
}

// Token is the app's access token, from the client-credentials grant, kept until it ends.
func (c *Connector) Token(ctx context.Context) (string, error) {
	c.mu.Lock()
	if c.token != "" && c.now().Before(c.until) {
		t := c.token
		c.mu.Unlock()
		return t, nil
	}
	c.mu.Unlock()
	cr, err := c.Credentials(ctx)
	if err != nil {
		return "", err
	}
	form := url.Values{"grant_type": {"client_credentials"}, "client_id": {cr.ClientID}, "client_secret": {cr.ClientSecret},
		"box_subject_type": {"enterprise"}, "box_subject_id": {cr.EnterpriseID}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(c.Base, "/")+"/oauth2/token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.client().Do(req)
	if err != nil {
		return "", fmt.Errorf("box: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", &Error{Status: resp.StatusCode}
	}
	var tok struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		Scope       string `json:"scope"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&tok); err != nil || tok.AccessToken == "" {
		return "", errors.New("box: no access token")
	}
	if c.Redact != nil {
		c.Redact.Register(tok.AccessToken)
	}
	c.mu.Lock()
	c.token, c.until = tok.AccessToken, c.now().Add(time.Duration(max(tok.ExpiresIn-60, 30))*time.Second)
	c.mu.Unlock()
	return tok.AccessToken, nil
}

func (c *Connector) client() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 30 * time.Second}
}

// do calls the API, as asUser when it isn't "" (Box's As-User header).
func (c *Connector) do(ctx context.Context, path, asUser string, v any) error {
	b, err := c.raw(ctx, path, asUser, 32<<20)
	if err != nil {
		return err
	}
	if v == nil {
		return nil
	}
	return json.Unmarshal(b, v)
}

func (c *Connector) raw(ctx context.Context, path, asUser string, limit int64) ([]byte, error) {
	tok, err := c.Token(ctx)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(c.Base, "/")+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	if asUser != "" {
		req.Header.Set("As-User", asUser)
	}
	resp, err := c.client().Do(req)
	if err != nil {
		return nil, fmt.Errorf("box: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		e := &Error{Status: resp.StatusCode}
		if s, err := strconv.Atoi(strings.TrimSpace(resp.Header.Get("Retry-After"))); err == nil && s > 0 {
			e.Wait = time.Duration(s) * time.Second
		}
		return nil, e
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, errors.New("box: too large")
	}
	return b, nil
}

type item struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Name       string `json:"name"`
	SequenceID string `json:"sequence_id"`
}

// list is every file under folder, depth first, following the offsets.
func (c *Connector) list(ctx context.Context, folder string, seen map[string]bool, out *[]item) error {
	if seen[folder] {
		return nil
	}
	seen[folder] = true
	for offset := 0; ; {
		var p struct {
			Entries    []item `json:"entries"`
			TotalCount int    `json:"total_count"`
		}
		if err := c.do(ctx, "/2.0/folders/"+url.PathEscape(folder)+"/items?fields=id,type,name,sequence_id&limit=1000&offset="+strconv.Itoa(offset), "", &p); err != nil {
			return err
		}
		for _, e := range p.Entries {
			switch e.Type {
			case "file":
				*out = append(*out, e)
			case "folder":
				if err := c.list(ctx, e.ID, seen, out); err != nil {
					return err
				}
			}
		}
		offset += len(p.Entries)
		if len(p.Entries) == 0 || offset >= p.TotalCount {
			return nil
		}
	}
}

type cursor struct {
	Versions map[string]int `json:"versions"`
}

func version(seq string) int {
	n, err := strconv.Atoi(seq)
	if err != nil {
		return 1
	}
	return n + 1
}

// Changes implements ports.Connector: every file under the named folders is listed with its
// sequence; a new or newer one is a change and one no longer listed is gone, so a removed
// file leaves the index at the next sync.
func (c *Connector) Changes(ctx context.Context, cur ports.Cursor) (ports.ChangeSet, ports.Cursor, error) {
	var at cursor
	if cur != "" {
		if err := json.Unmarshal([]byte(cur), &at); err != nil {
			return nil, cur, fmt.Errorf("box: a cursor that isn't ours: %w", err)
		}
	}
	var files []item
	seen := map[string]bool{}
	for _, f := range c.Folders {
		if err := c.list(ctx, f, seen, &files); err != nil {
			return nil, cur, err
		}
	}
	next := cursor{Versions: map[string]int{}}
	var set ports.ChangeSet
	for _, f := range files {
		v := version(f.SequenceID)
		next.Versions[f.ID] = v
		if at.Versions[f.ID] != v {
			set = append(set, ports.Change{Ref: ports.SourceRef{Kind: kind, ID: f.ID}})
		}
	}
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

type file struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	SequenceID string `json:"sequence_id"`
	OwnedBy    struct {
		Login string `json:"login"`
	} `json:"owned_by"`
	PathCollection struct {
		Entries []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"entries"`
	} `json:"path_collection"`
	SharedLink *struct {
		EffectiveAccess string `json:"effective_access"` // open, company, collaborators
	} `json:"shared_link"`
}

type collabs struct {
	Entries []struct {
		Status       string `json:"status"`
		AccessibleBy struct {
			Type  string `json:"type"`
			Login string `json:"login"`
			Name  string `json:"name"`
		} `json:"accessible_by"`
	} `json:"entries"`
}

// Fetch implements ports.Connector: the file's text through the readers, its version, its
// location, and its ACL copy: its owner, the collaborators of the file and of every folder
// above it (people by email, groups by name), and anyone for a shared link open to the
// company or to anyone.
func (c *Connector) Fetch(ctx context.Context, ref ports.SourceRef) (ports.Document, error) {
	var f file
	if err := c.do(ctx, "/2.0/files/"+url.PathEscape(ref.ID)+"?fields=id,name,sequence_id,owned_by,path_collection,shared_link", "", &f); err != nil {
		return ports.Document{}, err
	}
	pre := map[string]bool{}
	if f.OwnedBy.Login != "" {
		pre[strings.ToLower(f.OwnedBy.Login)] = true
	}
	add := func(path string) error {
		var cs collabs
		if err := c.do(ctx, path, "", &cs); err != nil {
			if e := (*Error)(nil); errors.As(err, &e) && e.Status == http.StatusNotFound {
				return nil
			}
			return err
		}
		for _, x := range cs.Entries {
			if x.Status != "" && x.Status != "accepted" {
				continue
			}
			switch x.AccessibleBy.Type {
			case "user":
				if x.AccessibleBy.Login != "" {
					pre[strings.ToLower(x.AccessibleBy.Login)] = true
				}
			case "group":
				pre["group:"+strings.ToLower(x.AccessibleBy.Name)] = true
			}
		}
		return nil
	}
	if err := add("/2.0/files/" + url.PathEscape(f.ID) + "/collaborations"); err != nil {
		return ports.Document{}, err
	}
	var names []string
	for _, p := range f.PathCollection.Entries {
		if p.ID != "0" {
			names = append(names, p.Name)
			if err := add("/2.0/folders/" + url.PathEscape(p.ID) + "/collaborations"); err != nil {
				return ports.Document{}, err
			}
		}
	}
	if f.SharedLink != nil && (f.SharedLink.EffectiveAccess == "open" || f.SharedLink.EffectiveAccess == "company") {
		pre["anyone"] = true // wide (SB-5401)
	}
	if len(pre) == 0 {
		pre[BoxUsers] = true
	}
	acl := make([]string, 0, len(pre))
	for k := range pre {
		acl = append(acl, k)
	}
	sort.Strings(acl)
	doc := ports.Document{Ref: ref, Version: version(f.SequenceID), Title: f.Name, ACLPrefilter: acl, Owner: f.OwnedBy.Login,
		Location: "/" + strings.Join(append(names, f.Name), "/")}
	b, err := c.raw(ctx, "/2.0/files/"+url.PathEscape(f.ID)+"/content", "", MaxFileBytes)
	if err != nil {
		return ports.Document{}, err
	}
	if c.Text != nil {
		if t, ok := c.Text(f.Name, b); ok {
			doc.Text = t
		}
	}
	return doc, nil
}

// ErrNoUser is an email no active Box user has.
var ErrNoUser = errors.New("box: no such user")

// UserID is the Box user with exactly this login, cached a minute.
func (c *Connector) UserID(ctx context.Context, email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	c.mu.Lock()
	if u, ok := c.users[email]; ok && c.now().Sub(u.at) < time.Minute {
		c.mu.Unlock()
		return u.id, u.err
	}
	c.mu.Unlock()
	var p struct {
		Entries []struct {
			ID     string `json:"id"`
			Login  string `json:"login"`
			Status string `json:"status"`
		} `json:"entries"`
	}
	if err := c.do(ctx, "/2.0/users?user_type=all&filter_term="+url.QueryEscape(email), "", &p); err != nil {
		return "", err
	}
	id, err := "", ErrNoUser
	n := 0
	for _, e := range p.Entries {
		if strings.EqualFold(e.Login, email) && e.Status == "active" {
			id, n = e.ID, n+1
		}
	}
	if n == 1 {
		err = nil
	} else {
		id = ""
	}
	c.mu.Lock()
	if c.users == nil {
		c.users = map[string]userAt{}
	}
	c.users[email] = userAt{id: id, err: err, at: c.now()}
	c.mu.Unlock()
	return id, err
}

// ACL implements ports.Connector: Box's own answer for the person, file by file, live,
// asked as them. No Box user is Deny; anything else that fails, or is late, is Unknown.
func (c *Connector) ACL(ctx context.Context, u ports.UserRef, refs []ports.SourceRef) ([]ports.Verdict, error) {
	out := make([]ports.Verdict, len(refs))
	if u.Email == "" {
		return out, nil
	}
	ctx, cancel := context.WithTimeout(ctx, ACLDeadline)
	defer cancel()
	id, err := c.UserID(ctx, u.Email)
	if errors.Is(err, ErrNoUser) {
		for i := range out {
			out[i] = ports.VerdictDeny
		}
		return out, nil
	}
	if err != nil {
		return out, nil
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	sem := make(chan struct{}, 8)
	for i, r := range refs {
		wg.Add(1)
		go func(i int, fid string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			err := c.do(ctx, "/2.0/files/"+url.PathEscape(fid)+"?fields=id", id, nil)
			v := ports.VerdictUnknown
			var e *Error
			switch {
			case err == nil:
				v = ports.VerdictAllow
			case errors.As(err, &e) && (e.Status == http.StatusNotFound || e.Status == http.StatusForbidden):
				v = ports.VerdictDeny
			}
			mu.Lock()
			out[i] = v
			mu.Unlock()
		}(i, r.ID)
	}
	wg.Wait()
	if ctx.Err() != nil {
		return make([]ports.Verdict, len(refs)), nil
	}
	return out, nil
}

// Act implements ports.Connector: Box is read-only.
func (c *Connector) Act(context.Context, ports.Action, ports.IdempotencyKey) (ports.Receipt, error) {
	return ports.Receipt{}, errors.New("box: ENOTSUP: Box is read-only")
}
