// Package zendesk is the tickets: zendesk connector (SB-6504, SB-6505; sb-connector(3)):
// Help Center articles with their user segments, and tickets with their comments for the
// agents who can see them, read with a read-only OAuth token. The live check evaluates each
// article's segment and each ticket's group for the person as Zendesk does: a segment by
// group or organisation, or for staff or signed-in users, is evaluated; a segment by tag,
// which can't be, refuses (LAW-03). End users and customers are never people in the brain:
// only Zendesk agents and admins are allowed a ticket. Read-only, standard library only
// (ADR-0025).
package zendesk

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

// Credentials are vault://tenants/TENANT/connectors/tickets: an OAuth access token with the
// read scope only.
type Credentials struct {
	OAuthToken string `json:"oauth_token"`
}

// Registrar is the log redactor, told each secret.
type Registrar interface{ Register(secret string) }

// Connector is one Zendesk, https://acme.zendesk.com.
type Connector struct {
	Base   string
	Creds  func(ctx context.Context) (string, error)
	HTTP   *http.Client
	Redact Registrar
	Text   func(name string, b []byte) (string, bool) // an article's HTML as text
	Now    func() time.Time

	mu    sync.Mutex
	users map[string]userAt
}

// ZendeskUsers is the prefilter entry for an item some Zendesk users may see; the live
// check decides.
const ZendeskUsers = "zendesk:users"

const kind = "tickets"

// ACLDeadline bounds one ACL batch.
const ACLDeadline = 800 * time.Millisecond

var _ ports.Connector = (*Connector)(nil)

// Error is Zendesk's refusal by status, with its Retry-After.
type Error struct {
	Status int
	Wait   time.Duration
}

func (e *Error) Error() string { return fmt.Sprintf("zendesk: HTTP %d", e.Status) }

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
	if json.Unmarshal([]byte(raw), &cr) != nil || cr.OAuthToken == "" {
		return Credentials{}, errors.New("zendesk: the credentials need an oauth_token (an API token can write)")
	}
	if c.Redact != nil {
		c.Redact.Register(cr.OAuthToken)
	}
	return cr, nil
}

func (c *Connector) get(ctx context.Context, path string, v any) error {
	cr, err := c.creds(ctx)
	if err != nil {
		return err
	}
	u := path
	if !strings.HasPrefix(u, "http") {
		u = strings.TrimSuffix(c.Base, "/") + path
	} else if !strings.HasPrefix(u, strings.TrimSuffix(c.Base, "/")+"/") {
		return errors.New("zendesk: a link that isn't the site's")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+cr.OAuthToken)
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return fmt.Errorf("zendesk: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		e := &Error{Status: resp.StatusCode}
		if s, err := strconv.Atoi(strings.TrimSpace(resp.Header.Get("Retry-After"))); err == nil && s > 0 {
			e.Wait = time.Duration(s) * time.Second
		}
		return e
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(v)
}

func unix(at string) int {
	t, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return 1
	}
	return int(t.Unix())
}

type article struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	Updated   string `json:"updated_at"`
	SegmentID *int64 `json:"user_segment_id"`
	Draft     bool   `json:"draft"`
	HTMLURL   string `json:"html_url"`
}

type ticket struct {
	ID          int64    `json:"id"`
	Subject     string   `json:"subject"`
	Description string   `json:"description"`
	Status      string   `json:"status"`
	Updated     string   `json:"updated_at"`
	Created     string   `json:"created_at"` // SB-9004
	GroupID     *int64   `json:"group_id"`
	Tags        []string `json:"tags"`
}

type cursor struct {
	Versions map[string]int `json:"versions"`
}

// Changes implements ports.Connector: every published article and every ticket are listed
// with their last update; a new or newer one is a change and one no longer listed is gone.
func (c *Connector) Changes(ctx context.Context, cur ports.Cursor) (ports.ChangeSet, ports.Cursor, error) {
	var at cursor
	if cur != "" {
		if err := json.Unmarshal([]byte(cur), &at); err != nil {
			return nil, cur, fmt.Errorf("zendesk: a cursor that isn't ours: %w", err)
		}
	}
	next := cursor{Versions: map[string]int{}}
	var set ports.ChangeSet
	mark := func(id string, v int) {
		next.Versions[id] = v
		if at.Versions[id] != v {
			set = append(set, ports.Change{Ref: ports.SourceRef{Kind: kind, ID: id}})
		}
	}
	for u := "/api/v2/help_center/articles.json?per_page=100"; u != ""; {
		var p struct {
			Articles []article `json:"articles"`
			Next     *string   `json:"next_page"`
		}
		if err := c.get(ctx, u, &p); err != nil {
			return nil, cur, err
		}
		for _, a := range p.Articles {
			if !a.Draft {
				mark("articles/"+strconv.FormatInt(a.ID, 10), unix(a.Updated))
			}
		}
		u = ""
		if p.Next != nil {
			u = *p.Next
		}
	}
	for u := "/api/v2/tickets.json?per_page=100"; u != ""; {
		var p struct {
			Tickets []ticket `json:"tickets"`
			Next    *string  `json:"next_page"`
		}
		if err := c.get(ctx, u, &p); err != nil {
			return nil, cur, err
		}
		for _, t := range p.Tickets {
			if t.Status != "deleted" {
				mark("tickets/"+strconv.FormatInt(t.ID, 10), unix(t.Updated))
			}
		}
		u = ""
		if p.Next != nil {
			u = *p.Next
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

// Fetch implements ports.Connector: an article's text, or a ticket's subject, status, tags,
// description and comments (internal notes too: only agents are ever allowed a ticket). An
// article with no segment is anyone's; everything else is for some Zendesk users, the live
// check deciding.
func (c *Connector) Fetch(ctx context.Context, ref ports.SourceRef) (ports.Document, error) {
	what, id, ok := strings.Cut(ref.ID, "/")
	if !ok {
		return ports.Document{}, fmt.Errorf("zendesk: %q isn't a Zendesk ref", ref.ID)
	}
	switch what {
	case "articles":
		var p struct {
			Article article `json:"article"`
		}
		if err := c.get(ctx, "/api/v2/help_center/articles/"+url.PathEscape(id)+".json", &p); err != nil {
			return ports.Document{}, err
		}
		a := p.Article
		doc := ports.Document{Ref: ref, Version: unix(a.Updated), Title: a.Title, ACLPrefilter: []string{ZendeskUsers}, Location: "/help-center/" + a.Title}
		if a.SegmentID == nil {
			doc.ACLPrefilter = []string{"anyone"} // the public Help Center: wide (SB-5401)
		}
		if c.Text != nil {
			doc.Text, _ = c.Text(a.Title+".html", []byte(a.Body))
		} else {
			doc.Text = a.Body
		}
		return doc, nil
	case "tickets":
		var p struct {
			Ticket ticket `json:"ticket"`
		}
		if err := c.get(ctx, "/api/v2/tickets/"+url.PathEscape(id)+".json", &p); err != nil {
			return ports.Document{}, err
		}
		var cs struct {
			Comments []struct {
				Body   string `json:"body"`
				Public bool   `json:"public"`
			} `json:"comments"`
		}
		if err := c.get(ctx, "/api/v2/tickets/"+url.PathEscape(id)+"/comments.json", &cs); err != nil {
			return ports.Document{}, err
		}
		t := p.Ticket
		var b strings.Builder
		b.WriteString("Status: " + t.Status + "\n")
		if len(t.Created) >= 10 { // SB-9004: when it was opened
			b.WriteString("Opened: " + t.Created[:10] + "\n")
		}
		if len(t.Tags) > 0 {
			b.WriteString("Labels: " + strings.Join(t.Tags, ", ") + "\n")
		}
		b.WriteString("\n" + t.Description + "\n")
		for _, x := range cs.Comments {
			if strings.TrimSpace(x.Body) == "" || strings.TrimSpace(x.Body) == strings.TrimSpace(t.Description) {
				continue
			}
			if x.Public {
				b.WriteString("\n" + x.Body + "\n")
			} else {
				b.WriteString("\nInternal note: " + x.Body + "\n")
			}
		}
		return ports.Document{Ref: ref, Version: unix(t.Updated), Title: t.Subject, Text: b.String(), ACLPrefilter: []string{ZendeskUsers},
			Location: "/tickets/" + id}, nil
	}
	return ports.Document{}, fmt.Errorf("zendesk: %q isn't a Zendesk ref", ref.ID)
}

// User is one Zendesk user as the live check needs them.
type User struct {
	ID     int64
	Role   string // end-user, agent, admin
	Org    int64
	Groups map[int64]bool
}

type userAt struct {
	u   User
	err error
	at  time.Time
}

// ErrNoUser is an email no active Zendesk user has.
var ErrNoUser = errors.New("zendesk: no such user")

// UserOf is the Zendesk user with this email and their groups, cached a minute.
func (c *Connector) UserOf(ctx context.Context, email string) (User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	c.mu.Lock()
	if u, ok := c.users[email]; ok && c.now().Sub(u.at) < time.Minute {
		c.mu.Unlock()
		return u.u, u.err
	}
	c.mu.Unlock()
	var p struct {
		Users []struct {
			ID     int64  `json:"id"`
			Email  string `json:"email"`
			Role   string `json:"role"`
			Org    *int64 `json:"organization_id"`
			Active bool   `json:"active"`
		} `json:"users"`
	}
	if err := c.get(ctx, "/api/v2/users/search.json?query="+url.QueryEscape("email:"+email), &p); err != nil {
		return User{}, err
	}
	var u User
	err := ErrNoUser
	n := 0
	for _, x := range p.Users {
		if x.Active && strings.EqualFold(x.Email, email) {
			u, n = User{ID: x.ID, Role: x.Role, Groups: map[int64]bool{}}, n+1
			if x.Org != nil {
				u.Org = *x.Org
			}
		}
	}
	if n == 1 {
		err = nil
		var gm struct {
			Memberships []struct {
				GroupID int64 `json:"group_id"`
			} `json:"group_memberships"`
		}
		if u.Role == "agent" || u.Role == "admin" {
			if gerr := c.get(ctx, "/api/v2/users/"+strconv.FormatInt(u.ID, 10)+"/group_memberships.json", &gm); gerr != nil {
				return User{}, gerr
			}
			for _, m := range gm.Memberships {
				u.Groups[m.GroupID] = true
			}
		}
	} else {
		u = User{}
	}
	c.mu.Lock()
	if c.users == nil {
		c.users = map[string]userAt{}
	}
	c.users[email] = userAt{u: u, err: err, at: c.now()}
	c.mu.Unlock()
	return u, err
}

type segment struct {
	UserType string   `json:"user_type"` // signed_in_users or staff
	GroupIDs []int64  `json:"group_ids"`
	OrgIDs   []int64  `json:"organization_ids"`
	Tags     []string `json:"tags"`
	OrTags   []string `json:"or_tags"`
}

// segmentVerdict is a user segment's answer for u, as Zendesk evaluates it: every condition
// it names must hold; a tag condition can't be evaluated here, so it refuses (Unknown).
func segmentVerdict(s segment, u User) ports.Verdict {
	if len(s.Tags) > 0 || len(s.OrTags) > 0 {
		return ports.VerdictUnknown
	}
	staff := u.Role == "agent" || u.Role == "admin"
	if s.UserType == "staff" && !staff {
		return ports.VerdictDeny
	}
	if len(s.GroupIDs) > 0 {
		in := false
		for _, g := range s.GroupIDs {
			in = in || u.Groups[g]
		}
		if !in {
			return ports.VerdictDeny
		}
	}
	if len(s.OrgIDs) > 0 {
		in := false
		for _, o := range s.OrgIDs {
			in = in || (u.Org != 0 && u.Org == o)
		}
		if !in {
			return ports.VerdictDeny
		}
	}
	return ports.VerdictAllow
}

// ACL implements ports.Connector: each article's segment evaluated for the person, live, and
// each ticket allowed to an admin, or to an agent in its group (any agent for a ticket with
// no group); end users are never allowed a ticket. No Zendesk user is Deny; anything that
// fails, or is late, is Unknown.
func (c *Connector) ACL(ctx context.Context, ur ports.UserRef, refs []ports.SourceRef) ([]ports.Verdict, error) {
	out := make([]ports.Verdict, len(refs))
	if ur.Email == "" {
		return out, nil
	}
	ctx, cancel := context.WithTimeout(ctx, ACLDeadline)
	defer cancel()
	u, err := c.UserOf(ctx, ur.Email)
	if errors.Is(err, ErrNoUser) {
		for i, r := range refs {
			out[i] = ports.VerdictDeny
			if strings.HasPrefix(r.ID, "articles/") && c.public(ctx, r.ID) {
				out[i] = ports.VerdictAllow // the public Help Center is anyone's
			}
		}
		return out, nil
	}
	if err != nil {
		return out, nil
	}
	segs := map[int64]*segment{}
	for i, r := range refs {
		what, id, _ := strings.Cut(r.ID, "/")
		switch what {
		case "articles":
			var p struct {
				Article article `json:"article"`
			}
			if err := c.get(ctx, "/api/v2/help_center/articles/"+url.PathEscape(id)+".json", &p); err != nil {
				if notFound(err) {
					out[i] = ports.VerdictDeny
				}
				continue
			}
			if p.Article.SegmentID == nil {
				out[i] = ports.VerdictAllow
				continue
			}
			sid := *p.Article.SegmentID
			s, ok := segs[sid]
			if !ok {
				var sp struct {
					Segment segment `json:"user_segment"`
				}
				if err := c.get(ctx, "/api/v2/help_center/user_segments/"+strconv.FormatInt(sid, 10)+".json", &sp); err != nil {
					continue
				}
				s = &sp.Segment
				segs[sid] = s
			}
			out[i] = segmentVerdict(*s, u)
		case "tickets":
			if u.Role != "agent" && u.Role != "admin" {
				out[i] = ports.VerdictDeny
				continue
			}
			if u.Role == "admin" {
				out[i] = ports.VerdictAllow
				continue
			}
			var p struct {
				Ticket ticket `json:"ticket"`
			}
			if err := c.get(ctx, "/api/v2/tickets/"+url.PathEscape(id)+".json", &p); err != nil {
				if notFound(err) {
					out[i] = ports.VerdictDeny
				}
				continue
			}
			if p.Ticket.GroupID == nil || u.Groups[*p.Ticket.GroupID] {
				out[i] = ports.VerdictAllow
			} else {
				out[i] = ports.VerdictDeny
			}
		}
	}
	if ctx.Err() != nil {
		return make([]ports.Verdict, len(refs)), nil
	}
	return out, nil
}

func (c *Connector) public(ctx context.Context, ref string) bool {
	_, id, _ := strings.Cut(ref, "/")
	var p struct {
		Article article `json:"article"`
	}
	return c.get(ctx, "/api/v2/help_center/articles/"+url.PathEscape(id)+".json", &p) == nil && p.Article.SegmentID == nil
}

func notFound(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.Status == http.StatusNotFound
}

// Act implements ports.Connector: Zendesk is read-only; a reply is a draft a person sends.
func (c *Connector) Act(context.Context, ports.Action, ports.IdempotencyKey) (ports.Receipt, error) {
	return ports.Receipt{}, errors.New("zendesk: ENOTSUP: Zendesk is read-only")
}

// ViewTicket is one ticket of a view, for a space's support_view (SB-6505).
type ViewTicket struct {
	ID          int64
	Subject     string
	Description string
	Created     time.Time
}

// View is the tickets of view id, newest first, at most 100.
func (c *Connector) View(ctx context.Context, id string) ([]ViewTicket, error) {
	var p struct {
		Tickets []struct {
			ID          int64  `json:"id"`
			Subject     string `json:"subject"`
			Description string `json:"description"`
			Created     string `json:"created_at"`
		} `json:"tickets"`
	}
	if err := c.get(ctx, "/api/v2/views/"+url.PathEscape(id)+"/tickets.json?sort_by=created_at&sort_order=desc&per_page=100", &p); err != nil {
		return nil, err
	}
	out := make([]ViewTicket, 0, len(p.Tickets))
	for _, t := range p.Tickets {
		at, _ := time.Parse(time.RFC3339, t.Created)
		out = append(out, ViewTicket{ID: t.ID, Subject: t.Subject, Description: t.Description, Created: at})
	}
	return out, nil
}

// Scopes are the OAuth token's scopes (GET /api/v2/oauth/tokens/current.json), for the setup
// check: anything but read can write.
func (c *Connector) Scopes(ctx context.Context) ([]string, error) {
	var p struct {
		Token struct {
			Scopes []string `json:"scopes"`
		} `json:"token"`
	}
	if err := c.get(ctx, "/api/v2/oauth/tokens/current.json", &p); err != nil {
		return nil, err
	}
	return p.Token.Scopes, nil
}
