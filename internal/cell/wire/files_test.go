package wire

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/second-brain/internal/adapters/connectors/box"
	"example.com/second-brain/internal/adapters/connectors/gitlab"
	"example.com/second-brain/internal/adapters/connectors/zendesk"
	"example.com/second-brain/internal/core/manifest"
)

// SB-6507: a GitLab token with a write scope fails and names it; a read-only one and its
// project pass; a Zendesk token with more than read fails; a project or view that doesn't
// answer fails with its runbook section; Box's read-only line warns; every fix is a section
// of the connectors runbook.
func TestCheckConnector(t *testing.T) {
	ctx := context.Background()
	scopes := []string{"read_api", "api"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		j := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		switch r.URL.EscapedPath() {
		case "/api/v4/personal_access_tokens/self":
			j(map[string]any{"scopes": scopes, "active": true})
		case "/api/v4/projects/ops%2Fdepot":
			j(map[string]any{"id": 1, "visibility": "private"})
		case "/api/v2/oauth/tokens/current.json":
			j(map[string]any{"token": map[string]any{"scopes": []string{"read", "tickets:write"}}})
		case "/oauth2/token":
			w.WriteHeader(http.StatusBadRequest)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	creds := func(s string) func(context.Context) (string, error) {
		return func(context.Context) (string, error) { return s, nil }
	}
	gl := &gitlab.Connector{Base: srv.URL, Projects: []string{"ops/depot", "ops/gone"}, Creds: creds(`{"token":"t"}`)}
	lines, err := CheckConnector(ctx, gl, manifest.Tenant{})
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]Check{}
	for _, l := range lines {
		by[l.Check] = l
		if !l.OK && !strings.HasPrefix(l.Fix, ConnectorRunbook+"#") {
			t.Fatalf("a fix that isn't a runbook section: %+v", l)
		}
	}
	if !by["token"].OK || by["read-only"].OK || by["read-only"].What != "api" || !by["project ops/depot"].OK || by["project ops/gone"].OK {
		t.Fatalf("%+v", lines)
	}
	scopes = []string{"read_api", "read_repository"}
	lines, _ = CheckConnector(ctx, gl, manifest.Tenant{})
	for _, l := range lines {
		if l.Check == "read-only" && !l.OK {
			t.Fatal("a read-only token failed")
		}
	}
	zd := &zendesk.Connector{Base: srv.URL, Creds: creds(`{"oauth_token":"z"}`)}
	m := manifest.Tenant{Spaces: map[string]manifest.Space{"support": {SupportView: "900"}}}
	lines, _ = CheckConnector(ctx, zd, m)
	if len(lines) != 3 || lines[1].OK || !strings.Contains(lines[1].What, "tickets:write") || lines[2].OK || lines[2].Fix != ConnectorRunbook+"#zendesk-views" {
		t.Fatalf("%+v", lines)
	}
	bx := &box.Connector{Base: srv.URL, Folders: []string{"1"}, Creds: creds(`{"client_id":"a","client_secret":"b","enterprise_id":"c"}`)}
	lines, _ = CheckConnector(ctx, bx, manifest.Tenant{})
	if lines[0].OK || !lines[len(lines)-1].Warn || !lines[len(lines)-1].OK {
		t.Fatalf("%+v", lines)
	}
}
