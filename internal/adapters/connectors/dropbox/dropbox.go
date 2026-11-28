// Package dropbox is the docs: dropbox connector (SB-6502; sb-connector(3)): the files of the
// Dropbox Business team folders and member folders sb-cell(5) connectors.docs.folders names,
// read through the cell's readers, with each file's members and groups as its ACL copy and
// Dropbox's own answer, as the person, as the live check. A shared link anyone or the team
// can open makes a file wide (SB-5401). A member Dropbox won't resolve grants nothing.
// Read-only, standard library only (ADR-0025).
package dropbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"example.com/second-brain/internal/core/ports"
)

// Credentials are vault://tenants/TENANT/connectors/docs: a team access token of an app with
// read-only scopes, and the team admin it reads team folders as.
type Credentials struct {
	AccessToken string `json:"access_token"`
	AdminID     string `json:"admin_member_id"`
}

// Registrar is the log redactor, told each secret.
type Registrar interface{ Register(secret string) }

// Connector is one Dropbox team.
type Connector struct {
	Base        string // https://api.dropboxapi.com
	ContentBase string // https://content.dropboxapi.com; "" is Base
	Folders     []string
	Creds       func(ctx context.Context) (string, error)
	HTTP        *http.Client
	Redact      Registrar
	Text        func(name string, b []byte) (string, bool)
	Now         func() time.Time

	mu      sync.Mutex
	members map[string]memberAt
}

type memberAt struct {
	id  string
	err error
	at  time.Time
}

// TeamMembers is the prefilter entry for a file any member of the team may open; the live
// check decides.
const TeamMembers = "dropbox:members"

const kind = "docs"

// ACLDeadline bounds one ACL batch.
const ACLDeadline = 800 * time.Millisecond

// MaxFileBytes is the largest file read.
const MaxFileBytes = 20 << 20

var _ ports.Connector = (*Connector)(nil)

// Error is Dropbox's refusal by status, with its error summary's tag and Retry-After.
type Error struct {
	Status int
	Tag    string
	Wait   time.Duration
}

func (e *Error) Error() string { return fmt.Sprintf("dropbox: HTTP %d %s", e.Status, e.Tag) }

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

func (c *Connector) creds(ctx context.Context) (Credentials, error) {
	raw, err := c.Creds(ctx)
	if err != nil {
		return Credentials{}, err
	}
	var cr Credentials
	if json.Unmarshal([]byte(raw), &cr) != nil || cr.AccessToken == "" || cr.AdminID == "" {
		return Credentials{}, errors.New("dropbox: the credentials need access_token and admin_member_id")
	}
	if c.Redact != nil {
		c.Redact.Register(cr.AccessToken)
	}
	return cr, nil
}

// call is an RPC: POST base+path with a JSON body, as the admin, as a member when user isn't
// "", or as the app alone when app is true.
func (c *Connector) call(ctx context.Context, path string, body any, user string, app bool, v any) error {
	b, err := c.post(ctx, strings.TrimSuffix(c.Base, "/")+path, body, user, app, "")
	if err != nil {
		return err
	}
	if v == nil {
		return nil
	}
	return json.Unmarshal(b, v)
}

func (c *Connector) post(ctx context.Context, u string, body any, user string, app bool, arg string) ([]byte, error) {
	cr, err := c.creds(ctx)
	if err != nil {
		return nil, err
	}
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, rd)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+cr.AccessToken)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if arg != "" {
		req.Header.Set("Dropbox-API-Arg", arg)
	}
	switch {
	case user != "":
		req.Header.Set("Dropbox-API-Select-User", user)
	case !app:
		req.Header.Set("Dropbox-API-Select-Admin", cr.AdminID)
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("dropbox: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(resp.Body, MaxFileBytes+1))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		e := &Error{Status: resp.StatusCode}
		var sum struct {
			Summary string `json:"error_summary"`
		}
		if json.Unmarshal(b, &sum) == nil {
			e.Tag = strings.SplitN(sum.Summary, "/", 2)[0]
		}
		if s, err := strconv.Atoi(strings.TrimSpace(resp.Header.Get("Retry-After"))); err == nil && s > 0 {
			e.Wait = time.Duration(s) * time.Second
		}
		return nil, e
	}
	if len(b) > MaxFileBytes {
		return nil, errors.New("dropbox: too large")
	}
	return b, nil
}

type entry struct {
	Tag            string `json:".tag"`
	ID             string `json:"id"`
	Name           string `json:"name"`
	PathDisplay    string `json:"path_display"`
	ServerModified string `json:"server_modified"`
}

type cursor struct {
	Versions map[string]int `json:"versions"`
}

func version(at string) int {
	t, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return 1
	}
	return int(t.Unix())
}

// Changes implements ports.Connector: every file under the named folders is listed with the
// time Dropbox last changed it; a new or newer one is a change and one no longer listed is
// gone.
func (c *Connector) Changes(ctx context.Context, cur ports.Cursor) (ports.ChangeSet, ports.Cursor, error) {
	var at cursor
	if cur != "" {
		if err := json.Unmarshal([]byte(cur), &at); err != nil {
			return nil, cur, fmt.Errorf("dropbox: a cursor that isn't ours: %w", err)
		}
	}
	next := cursor{Versions: map[string]int{}}
	var set ports.ChangeSet
	for _, folder := range c.Folders {
		var p struct {
			Entries []entry `json:"entries"`
			Cursor  string  `json:"cursor"`
			HasMore bool    `json:"has_more"`
		}
		if err := c.call(ctx, "/2/files/list_folder", map[string]any{"path": folder, "recursive": true}, "", false, &p); err != nil {
			return nil, cur, err
		}
		for {
			for _, e := range p.Entries {
				if e.Tag != "file" {
					continue
				}
				v := version(e.ServerModified)
				next.Versions[e.ID] = v
				if at.Versions[e.ID] != v {
					set = append(set, ports.Change{Ref: ports.SourceRef{Kind: kind, ID: e.ID}})
				}
			}
			if !p.HasMore {
				break
			}
			c2 := p.Cursor
			p.Entries, p.HasMore = nil, false
			if err := c.call(ctx, "/2/files/list_folder/continue", map[string]any{"cursor": c2}, "", false, &p); err != nil {
				return nil, cur, err
			}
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

type members struct {
	Users []struct {
		User struct {
			Email string `json:"email"`
		} `json:"user"`
	} `json:"users"`
	Groups []struct {
		Group struct {
			Name string `json:"group_name"`
		} `json:"group"`
	} `json:"groups"`
}

// Fetch implements ports.Connector: the file's text, its version and location, and its ACL
// copy: the people (by email) and groups (by name) it is shared with, anyone for a shared
// link the team or anyone may open, else every member of the team.
func (c *Connector) Fetch(ctx context.Context, ref ports.SourceRef) (ports.Document, error) {
	var md entry
	if err := c.call(ctx, "/2/files/get_metadata", map[string]any{"path": ref.ID}, "", false, &md); err != nil {
		return ports.Document{}, err
	}
	pre := map[string]bool{}
	var ms members
	if err := c.call(ctx, "/2/sharing/list_file_members", map[string]any{"file": ref.ID, "include_inherited": true}, "", false, &ms); err != nil {
		return ports.Document{}, err
	}
	for _, u := range ms.Users {
		if u.User.Email != "" {
			pre[strings.ToLower(u.User.Email)] = true
		}
	}
	for _, g := range ms.Groups {
		pre["group:"+strings.ToLower(g.Group.Name)] = true
	}
	var links struct {
		Links []struct {
			Permissions struct {
				Visibility struct {
					Tag string `json:".tag"`
				} `json:"resolved_visibility"`
			} `json:"link_permissions"`
		} `json:"links"`
	}
	if err := c.call(ctx, "/2/sharing/list_shared_links", map[string]any{"path": ref.ID}, "", false, &links); err != nil {
		return ports.Document{}, err
	}
	for _, l := range links.Links {
		if v := l.Permissions.Visibility.Tag; v == "public" || v == "team_only" {
			pre["anyone"] = true // wide (SB-5401)
		}
	}
	if len(pre) == 0 {
		pre[TeamMembers] = true
	}
	acl := make([]string, 0, len(pre))
	for k := range pre {
		acl = append(acl, k)
	}
	sort.Strings(acl)
	doc := ports.Document{Ref: ref, Version: version(md.ServerModified), Title: md.Name, ACLPrefilter: acl, Location: md.PathDisplay}
	cb := c.ContentBase
	if cb == "" {
		cb = c.Base
	}
	arg, _ := json.Marshal(map[string]string{"path": ref.ID})
	b, err := c.post(ctx, strings.TrimSuffix(cb, "/")+"/2/files/download", nil, "", false, string(arg))
	if err != nil {
		return ports.Document{}, err
	}
	if c.Text != nil {
		if t, ok := c.Text(md.Name, b); ok {
			doc.Text = t
		}
	}
	return doc, nil
}

// ErrNoMember is an email no active member of the team has.
var ErrNoMember = errors.New("dropbox: no such member")

// MemberID is the team member with this email, cached a minute.
func (c *Connector) MemberID(ctx context.Context, email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	c.mu.Lock()
	if m, ok := c.members[email]; ok && c.now().Sub(m.at) < time.Minute {
		c.mu.Unlock()
		return m.id, m.err
	}
	c.mu.Unlock()
	var p []struct {
		Tag     string `json:".tag"`
		Profile struct {
			ID     string `json:"team_member_id"`
			Email  string `json:"email"`
			Status struct {
				Tag string `json:".tag"`
			} `json:"status"`
		} `json:"profile"`
	}
	body := map[string]any{"members": []map[string]string{{".tag": "email", "email": email}}}
	var wrap struct {
		Results json.RawMessage `json:"members_info"`
	}
	if err := c.call(ctx, "/2/team/members/get_info_v2", body, "", true, &wrap); err != nil {
		return "", err
	}
	_ = json.Unmarshal(wrap.Results, &p)
	id, err := "", ErrNoMember
	if len(p) == 1 && p[0].Tag == "member_info" && strings.EqualFold(p[0].Profile.Email, email) && p[0].Profile.Status.Tag == "active" {
		id, err = p[0].Profile.ID, nil
	}
	c.mu.Lock()
	if c.members == nil {
		c.members = map[string]memberAt{}
	}
	c.members[email] = memberAt{id: id, err: err, at: c.now()}
	c.mu.Unlock()
	return id, err
}

// ACL implements ports.Connector: Dropbox's own answer, as the member, file by file, live.
// No member is Deny; an access error is Deny; anything else, or late, is Unknown.
func (c *Connector) ACL(ctx context.Context, u ports.UserRef, refs []ports.SourceRef) ([]ports.Verdict, error) {
	out := make([]ports.Verdict, len(refs))
	if u.Email == "" {
		return out, nil
	}
	ctx, cancel := context.WithTimeout(ctx, ACLDeadline)
	defer cancel()
	id, err := c.MemberID(ctx, u.Email)
	if errors.Is(err, ErrNoMember) {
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
			err := c.call(ctx, "/2/sharing/get_file_metadata", map[string]any{"file": fid}, id, false, nil)
			v := ports.VerdictUnknown
			var e *Error
			switch {
			case err == nil:
				v = ports.VerdictAllow
			case errors.As(err, &e) && e.Status == http.StatusConflict && (e.Tag == "access_error" || e.Tag == "user_error"):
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

// Act implements ports.Connector: Dropbox is read-only.
func (c *Connector) Act(context.Context, ports.Action, ports.IdempotencyKey) (ports.Receipt, error) {
	return ports.Receipt{}, errors.New("dropbox: ENOTSUP: Dropbox is read-only")
}
