package sites

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/second-brain/internal/core/ports"
)

// SB-6506: a site's sitemap pages under the named path sync, a path robots.txt disallows
// and a page on another host are skipped, a redirect off the site isn't followed, pages are
// cited by URL and open to everyone, and a page gone from the sitemap is gone.
func TestSites(t *testing.T) {
	ctx := context.Background()
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("elsewhere")) }))
	defer other.Close()
	listed := true
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != Agent {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /help/private\n"))
		case "/sitemap.xml":
			s := `<urlset><url><loc>` + srv.URL + `/help/returns</loc><lastmod>2026-11-01</lastmod></url>` +
				`<url><loc>` + srv.URL + `/help/private/x</loc></url>` +
				`<url><loc>` + srv.URL + `/blog/news</loc></url>` +
				`<url><loc>` + other.URL + `/help/returns</loc></url>`
			if listed {
				s += `<url><loc>` + srv.URL + `/help/moved</loc></url>`
			}
			_, _ = w.Write([]byte(s + `</urlset>`))
		case "/help/returns":
			w.Header().Set("Last-Modified", "Sat, 01 Nov 2026 00:00:00 GMT")
			_, _ = w.Write([]byte("<h1>Returns</h1><p>Within 30 days.</p>"))
		case "/help/moved":
			http.Redirect(w, r, other.URL+"/help/moved", http.StatusFound)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	c := &Connector{Sites: func() []string { return []string{srv.URL + "/help"} }, Text: func(_ string, b []byte) (string, bool) { return string(b), true }}
	set, cur, err := c.Changes(ctx, "")
	if err != nil || len(set) != 2 {
		t.Fatalf("%+v %v", set, err)
	}
	d, err := c.Fetch(ctx, ports.SourceRef{Kind: "web", ID: srv.URL + "/help/returns"})
	if err != nil || !strings.Contains(d.Text, "Within 30 days") || d.ACLPrefilter[0] != Everyone || d.Version == 1 {
		t.Fatalf("%+v %v", d, err)
	}
	if _, err := c.Fetch(ctx, ports.SourceRef{Kind: "web", ID: srv.URL + "/help/moved"}); err == nil || !strings.Contains(err.Error(), "redirect off") {
		t.Fatalf("followed a redirect off the site: %v", err)
	}
	v, _ := c.ACL(ctx, ports.UserRef{ID: "u1"}, []ports.SourceRef{{ID: srv.URL + "/help/returns"}, {ID: other.URL + "/help/returns"}})
	if v[0] != ports.VerdictAllow || v[1] != ports.VerdictDeny {
		t.Fatalf("%v", v)
	}
	listed = false
	set, _, err = c.Changes(ctx, cur)
	if err != nil || len(set) != 1 || !set[0].Deleted {
		t.Fatalf("%+v %v", set, err)
	}
}
