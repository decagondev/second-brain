package auth

import (
	"context"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/second-brain/internal/adapters/oidc"
	"example.com/second-brain/internal/adapters/oidc/oidctest"
	"example.com/second-brain/internal/adapters/sessions/memory"
	"example.com/second-brain/internal/core/ports"
)

type dir map[string]bool // user -> active

func (d dir) Active(_ context.Context, _, user string) (bool, bool, error) {
	a, ok := d[user]
	return a, ok, nil
}

type cellUnderTest struct {
	cell   *Cell
	server *httptest.Server
	idp    *oidctest.IdP
}

// newCell stands up one tenant's IdP and cell: the two-IdP fixture is two of these.
func newCell(t *testing.T, tenant string, clock *time.Time) cellUnderTest {
	t.Helper()
	idp := oidctest.New(tenant, "cell-"+tenant, "secret-"+tenant)
	t.Cleanup(idp.Server.Close)
	now := func() time.Time { return *clock }
	p, err := oidc.Discover(context.Background(), idp.Issuer(), idp.ClientID, tenant, idp.Server.Client(), now)
	if err != nil {
		t.Fatal(err)
	}
	c := &Cell{Tenant: tenant, Provider: p, Sessions: memory.New(), Directory: dir{"usr_1": true}, Now: now,
		Secret: func(context.Context) (string, error) { return "secret-" + tenant, nil }}
	mux := http.NewServeMux()
	mux.HandleFunc("/login", c.Login)
	mux.HandleFunc("/callback", c.Callback)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		s, err := c.Authenticate(r)
		if err != nil {
			refuse(w, errsEAUTH())
			return
		}
		_, _ = w.Write([]byte("hello " + s.User + "@" + s.Tenant))
	})
	srv := httptest.NewTLSServer(mux)
	t.Cleanup(srv.Close)
	c.Redirect = srv.URL + "/callback"
	return cellUnderTest{c, srv, idp}
}

// browser follows redirects across both TLS test servers and keeps cookies.
func browser(t *testing.T, a, b *httptest.Server) *http.Client {
	jar, _ := cookiejar.New(nil)
	pool := a.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	tr := a.Client().Transport.(*http.Transport).Clone()
	tr.TLSClientConfig.RootCAs = pool
	pool.AddCert(b.Certificate())
	return &http.Client{Jar: jar, Transport: tr}
}

func TestLoginWithTestIdP(t *testing.T) {
	clock := time.Now()
	acme := newCell(t, "acme-logistics", &clock)
	br := browser(t, acme.server, acme.idp.Server)
	resp, err := br.Get(acme.server.URL + "/login")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body := readAll(t, resp)
	if resp.StatusCode != 200 || body != "hello usr_1@acme-logistics" {
		t.Fatalf("after sign-in: %d %q", resp.StatusCode, body)
	}
	// 61 seconds later the session is re-validated; 12 hours later it is over.
	clock = clock.Add(61 * time.Second)
	if code := status(br, acme.server.URL+"/"); code != 200 {
		t.Fatalf("after re-validation: %d", code)
	}
	clock = clock.Add(12 * time.Hour)
	if code := status(br, acme.server.URL+"/"); code != 401 {
		t.Fatalf("after 12h: %d, want 401", code)
	}
}

// A user the directory doesn't know never gets a session (users come only from SCIM).
func TestUnknownUserRefused(t *testing.T) {
	clock := time.Now()
	acme := newCell(t, "acme-logistics", &clock)
	acme.cell.Directory = dir{}
	br := browser(t, acme.server, acme.idp.Server)
	resp, err := br.Get(acme.server.URL + "/login")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 401 || !strings.Contains(readAll(t, resp), `"EAUTH"`) {
		t.Fatalf("got %d", resp.StatusCode)
	}
}

// Two IdPs, two cells: a session from acme's cell means nothing in beta's cell, and an
// acme ID token never verifies at beta.
func TestTwoIdPs(t *testing.T) {
	clock := time.Now()
	acme := newCell(t, "acme-logistics", &clock)
	beta := newCell(t, "beta-freight", &clock)
	br := browser(t, acme.server, acme.idp.Server)
	if code := status(br, acme.server.URL+"/login"); code != 200 {
		t.Fatalf("acme sign-in: %d", code)
	}
	var sid string
	for _, c := range br.Jar.Cookies(mustURL(acme.server.URL)) {
		if c.Name == Cookie {
			sid = c.Value
		}
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(&http.Cookie{Name: Cookie, Value: sid})
	if _, err := beta.cell.Authenticate(r); err == nil {
		t.Fatal("acme's session was accepted by beta's cell")
	}
	tok := acme.idp.Mint(map[string]any{"iss": acme.idp.Issuer(), "aud": beta.idp.ClientID, "sub": "usr_1",
		"tenant": "beta-freight", "nonce": "n"}, acme.idp.Key, acme.idp.KID)
	if _, err := beta.cell.Provider.Verify(context.Background(), tok, "n"); err == nil {
		t.Fatal("a token from acme's IdP verified at beta's cell")
	}
	_ = ports.Session{}
}

// status is the status of a GET, with its body closed; 0 for a failed request.
func status(c *http.Client, url string) int {
	resp, err := c.Get(url)
	if err != nil {
		return 0
	}
	defer func() { _ = resp.Body.Close() }()
	return resp.StatusCode
}

// BUG-0043: while the manifest names a pilot_group, only its members sign in, and a session
// from before the pilot group was set stops working for anyone outside it.
func TestOnlyThePilotGroupSignsIn(t *testing.T) {
	clock := time.Now()
	acme := newCell(t, "acme-logistics", &clock)
	groups := map[string][]string{"usr_1": {"everyone"}}
	acme.cell.GroupsOf = func(_ context.Context, _, user string) ([]string, error) { return groups[user], nil }
	pilot := "sb-pilot"
	acme.cell.PilotGroup = func() string { return pilot }
	br := browser(t, acme.server, acme.idp.Server)
	if code := status(br, acme.server.URL+"/login"); code != 401 {
		t.Fatalf("someone outside the pilot group signed in: %d", code)
	}
	groups["usr_1"] = []string{"everyone", "sb-pilot"}
	if code := status(br, acme.server.URL+"/login"); code != 200 {
		t.Fatalf("a pilot member: %d", code)
	}
	groups["usr_1"] = []string{"everyone"}
	h := acme.cell.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("in")) }))
	req := httptest.NewRequest("GET", "/", nil)
	for _, ck := range br.Jar.Cookies(mustURL(acme.server.URL)) {
		req.AddCookie(ck)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 403 || !strings.Contains(rec.Body.String(), "EPERM") {
		t.Fatalf("a session outside the pilot group: %d %s", rec.Code, rec.Body.String())
	}
	pilot = ""
	if !acme.cell.inPilot(context.Background(), "usr_1", nil) {
		t.Fatal("with no pilot group everyone signs in")
	}
	acme.cell.PilotGroup = func() string { return "sb-pilot" }
	acme.cell.GroupsOf = func(context.Context, string, string) ([]string, error) { return nil, context.Canceled }
	if acme.cell.inPilot(context.Background(), "usr_1", nil) {
		t.Fatal("a directory error let someone in")
	}
}
