// Package sites is the web: sites connector (SB-6506; sb-connector(3)): the company's public
// help and docs sites the spaces name (sb-space(5) sites), read from each site's sitemap,
// obeying robots.txt, only under the named host and path, never following a redirect off
// it, at most a page a second by default. The pages are public, so they are open to everyone
// in the tenant; the live check allows any person with an account. Read-only, standard
// library only (ADR-0025).
package sites

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/ports"
)

// Everyone is the prefilter entry for a public page: every person in the tenant.
const Everyone = "sites:everyone"

const kind = "web"

// MaxPages is the most pages read from one site, and MaxPageBytes the largest page.
const (
	MaxPages     = 5000
	MaxPageBytes = 4 << 20
)

// Agent is the user agent the connector reads as, and robots.txt is matched for.
const Agent = "SecondBrain"

// Connector reads the sites.
type Connector struct {
	// Sites are the sites to read, https://host/path.
	Sites func() []string
	HTTP  *http.Client
	// Text reads a page's HTML as text.
	Text func(name string, b []byte) (string, bool)
}

var _ ports.Connector = (*Connector)(nil)

// Error is a site's refusal by status.
type Error struct{ Status int }

func (e *Error) Error() string { return fmt.Sprintf("sites: HTTP %d", e.Status) }

// HTTPStatus implements ports.StatusError.
func (e *Error) HTTPStatus() int { return e.Status }

// APIVersion implements ports.Connector.
func (c *Connector) APIVersion() int { return ports.ConnectorAPIVersion }

// ErrOffSite is a redirect off a named site, never followed.
var ErrOffSite = errors.New("sites: a redirect off the named site")

// site is one named site: its scheme and host, and the path every page must be under.
type site struct {
	base *url.URL
}

func parse(raw string) (site, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Host == "" || u.User != nil {
		return site{}, false
	}
	if !strings.HasSuffix(u.Path, "/") {
		u.Path += "/"
	}
	u.RawQuery, u.Fragment = "", ""
	return site{base: u}, true
}

// under says page is on the site's host and under its path.
func (s site) under(page *url.URL) bool {
	return page.Scheme == s.base.Scheme && strings.EqualFold(page.Host, s.base.Host) && strings.HasPrefix(page.Path+"/", s.base.Path) &&
		(page.Path+"/" == s.base.Path || strings.HasPrefix(page.Path, s.base.Path))
}

func (c *Connector) client(s site) *http.Client {
	hc := http.Client{Timeout: 30 * time.Second}
	if c.HTTP != nil {
		hc = *c.HTTP
	}
	hc.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 || !s.under(req.URL) {
			return ErrOffSite
		}
		return nil
	}
	return &hc
}

func (c *Connector) get(ctx context.Context, s site, u string) ([]byte, http.Header, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("User-Agent", Agent)
	resp, err := c.client(s).Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, nil, &Error{Status: resp.StatusCode}
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, MaxPageBytes+1))
	if err != nil {
		return nil, nil, err
	}
	if len(b) > MaxPageBytes {
		return nil, nil, errors.New("sites: page too large")
	}
	return b, resp.Header, nil
}

// disallowed are robots.txt's Disallow paths for us or for every agent.
func disallowed(robots string) []string {
	var out []string
	applies := false
	for _, line := range strings.Split(robots, "\n") {
		line = strings.TrimSpace(strings.SplitN(line, "#", 2)[0])
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		switch k {
		case "user-agent":
			applies = v == "*" || strings.EqualFold(v, Agent)
		case "disallow":
			if applies && v != "" {
				out = append(out, v)
			}
		}
	}
	return out
}

func blocked(path string, rules []string) bool {
	for _, r := range rules {
		if strings.HasPrefix(path, r) {
			return true
		}
	}
	return false
}

type urlset struct {
	URLs []struct {
		Loc     string `xml:"loc"`
		LastMod string `xml:"lastmod"`
	} `xml:"url"`
	Sitemaps []struct {
		Loc string `xml:"loc"`
	} `xml:"sitemap"`
}

func lastmod(s string) int {
	for _, layout := range []string{time.RFC3339, "2006-01-02"} {
		if t, err := time.Parse(layout, strings.TrimSpace(s)); err == nil {
			return int(t.Unix())
		}
	}
	return 1 // a page with no lastmod is read once, and again by sb index refresh
}

type cursor struct {
	Versions map[string]int `json:"versions"`
}

// pages are a site's pages from its sitemap (and the sitemaps it lists, one level), those
// robots.txt allows, under the site.
func (c *Connector) pages(ctx context.Context, s site) (map[string]int, error) {
	root := *s.base
	root.Path = "/"
	robots := ""
	if b, _, err := c.get(ctx, s, root.ResolveReference(&url.URL{Path: "/robots.txt"}).String()); err == nil {
		robots = string(b)
	}
	rules := disallowed(robots)
	out := map[string]int{}
	var read func(u string, depth int) error
	read = func(u string, depth int) error {
		b, _, err := c.get(ctx, s, u)
		if err != nil {
			return err
		}
		var us urlset
		if err := xml.Unmarshal(b, &us); err != nil {
			return fmt.Errorf("sites: %s isn't a sitemap: %w", u, err)
		}
		for _, x := range us.URLs {
			p, err := url.Parse(strings.TrimSpace(x.Loc))
			if err != nil || !s.under(p) || blocked(p.Path, rules) || len(out) >= MaxPages {
				continue
			}
			p.Fragment = ""
			out[p.String()] = lastmod(x.LastMod)
		}
		if depth == 0 {
			for _, sm := range us.Sitemaps {
				if p, err := url.Parse(strings.TrimSpace(sm.Loc)); err == nil && strings.EqualFold(p.Host, s.base.Host) {
					if err := read(p.String(), 1); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}
	if err := read(root.ResolveReference(&url.URL{Path: "/sitemap.xml"}).String(), 0); err != nil {
		return nil, err
	}
	return out, nil
}

// Changes implements ports.Connector: every allowed page of every named site, with its
// sitemap lastmod; a new or newer page is a change and one no longer listed is gone.
func (c *Connector) Changes(ctx context.Context, cur ports.Cursor) (ports.ChangeSet, ports.Cursor, error) {
	var at cursor
	if cur != "" {
		if err := json.Unmarshal([]byte(cur), &at); err != nil {
			return nil, cur, fmt.Errorf("sites: a cursor that isn't ours: %w", err)
		}
	}
	next := cursor{Versions: map[string]int{}}
	var set ports.ChangeSet
	var names []string
	if c.Sites != nil {
		names = c.Sites()
	}
	sort.Strings(names)
	for _, raw := range names {
		s, ok := parse(raw)
		if !ok {
			continue
		}
		ps, err := c.pages(ctx, s)
		if err != nil {
			return nil, cur, err
		}
		keys := make([]string, 0, len(ps))
		for k := range ps {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			next.Versions[k] = ps[k]
			if at.Versions[k] != ps[k] {
				set = append(set, ports.Change{Ref: ports.SourceRef{Kind: kind, ID: k}})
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

// siteOf is the named site a page is under, if any.
func (c *Connector) siteOf(p *url.URL) (site, bool) {
	if c.Sites == nil {
		return site{}, false
	}
	for _, raw := range c.Sites() {
		if s, ok := parse(raw); ok && s.under(p) {
			return s, true
		}
	}
	return site{}, false
}

// Fetch implements ports.Connector: the page's text, cited by its URL, open to everyone in
// the tenant. A page no named site holds any more, or that redirects off its site, fails.
func (c *Connector) Fetch(ctx context.Context, ref ports.SourceRef) (ports.Document, error) {
	p, err := url.Parse(ref.ID)
	if err != nil {
		return ports.Document{}, err
	}
	s, ok := c.siteOf(p)
	if !ok {
		return ports.Document{}, &Error{Status: http.StatusNotFound}
	}
	b, hd, err := c.get(ctx, s, p.String())
	if err != nil {
		return ports.Document{}, err
	}
	v := 1
	if t, err := http.ParseTime(hd.Get("Last-Modified")); err == nil {
		v = int(t.Unix())
	}
	name := strings.TrimSuffix(p.Host+p.Path, "/")
	doc := ports.Document{Ref: ref, Version: v, Title: name, ACLPrefilter: []string{Everyone}, Location: "/" + name}
	if c.Text != nil {
		doc.Text, _ = c.Text("page.html", b)
	}
	return doc, nil
}

// ACL implements ports.Connector: a public page is open to every person with an account.
func (c *Connector) ACL(_ context.Context, u ports.UserRef, refs []ports.SourceRef) ([]ports.Verdict, error) {
	out := make([]ports.Verdict, len(refs))
	for i, r := range refs {
		p, err := url.Parse(r.ID)
		if _, ok := c.siteOf(p); err == nil && ok && u.ID != "" {
			out[i] = ports.VerdictAllow
		} else {
			out[i] = ports.VerdictDeny // no longer under a named site
		}
	}
	return out, nil
}

// Act implements ports.Connector: the sites are read-only.
func (c *Connector) Act(context.Context, ports.Action, ports.IdempotencyKey) (ports.Receipt, error) {
	return ports.Receipt{}, errors.New("sites: ENOTSUP: the sites are read-only")
}

// Reachable checks a site's sitemap answers, for the setup check.
func (c *Connector) Reachable(ctx context.Context, raw string) error {
	s, ok := parse(raw)
	if !ok {
		return fmt.Errorf("sites: %q isn't an http(s) site", raw)
	}
	_, err := c.pages(ctx, s)
	return err
}
