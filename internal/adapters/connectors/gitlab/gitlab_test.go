package gitlab

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/second-brain/internal/core/ports"
)

// fake is a recorded GitLab: a private project with a README, a wiki page, an issue and a
// merge request; ann is a developer in it and bo a guest.
type fake struct {
	wiki   string
	scopes []string
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("PRIVATE-TOKEN") != "glpat" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	j := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	p := strings.TrimPrefix(r.URL.EscapedPath(), "/api/v4")
	const proj = "/projects/ops%2Fdepot"
	switch p {
	case proj:
		j(map[string]any{"id": 7, "path_with_namespace": "ops/depot", "visibility": "private"})
	case proj + "/repository/tree":
		j([]map[string]string{{"path": "README.md", "type": "blob"}, {"path": "main.go", "type": "blob"}})
	case proj + "/repository/commits":
		j([]map[string]string{{"committed_date": "2026-11-20T10:00:00Z"}})
	case proj + "/repository/files/README.md/raw":
		_, _ = w.Write([]byte("# Depot\n\nHow the depot runs."))
	case proj + "/wikis":
		j([]map[string]string{{"slug": "shifts", "content": f.wiki}})
	case proj + "/wikis/shifts":
		j(map[string]string{"title": "Shifts", "content": f.wiki})
	case proj + "/issues":
		if r.URL.Query().Get("page") == "1" {
			j([]map[string]any{{"iid": 3, "updated_at": "2026-11-21T10:00:00Z"}})
			return
		}
		j([]any{})
	case proj + "/merge_requests":
		if r.URL.Query().Get("page") == "1" {
			j([]map[string]any{{"iid": 9, "updated_at": "2026-11-22T10:00:00Z"}})
			return
		}
		j([]any{})
	case proj + "/merge_requests/9":
		j(map[string]any{"title": "Fix the rota export", "description": "Exports the rota.", "state": "opened", "updated_at": "2026-11-22T10:00:00Z", "labels": []string{"incident"}})
	case proj + "/merge_requests/9/notes":
		j([]map[string]any{{"body": "Looks right.", "system": false}, {"body": "added 1 commit", "system": true}})
	case "/users":
		ids := map[string]int{"ann@acme-logistics.example": 1, "bo@acme-logistics.example": 2}
		e := r.URL.Query().Get("search")
		if id, ok := ids[e]; ok {
			j([]map[string]any{{"id": id, "state": "active", "email": e}})
			return
		}
		j([]any{})
	case proj + "/members/all/1":
		j(map[string]any{"access_level": 30, "state": "active"})
	case proj + "/members/all/2":
		j(map[string]any{"access_level": 10, "state": "active"})
	case "/personal_access_tokens/self":
		j(map[string]any{"scopes": f.scopes, "active": true})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// SB-6503: the project's README, wiki page, issue and merge request sync; a merge request is
// a pull request to work events; a private project is open to members at reporter or above,
// and an unknown person is Deny; an edited wiki page is a new version; a token's scopes are
// read for the setup check; a webhook needs its secret token.
func TestGitLab(t *testing.T) {
	ctx := context.Background()
	f := &fake{wiki: "Night shift starts at ten.", scopes: []string{"read_api", "read_repository"}}
	srv := httptest.NewServer(f)
	defer srv.Close()
	c := &Connector{Base: srv.URL, Projects: []string{"ops/depot"},
		Creds: func(context.Context) (string, error) { return `{"token":"glpat","webhook_secret":"hook"}`, nil }}
	set, cur, err := c.Changes(ctx, "")
	if err != nil || len(set) != 4 {
		t.Fatalf("%+v %v", set, err)
	}
	ids := map[string]bool{}
	for _, ch := range set {
		ids[ch.Ref.ID] = true
	}
	for _, want := range []string{"ops/depot/blob/README.md", "ops/depot/wiki/shifts", "ops/depot/issues/3", "ops/depot/pulls/9"} {
		if !ids[want] {
			t.Fatalf("no %s in %v", want, ids)
		}
	}
	mr, err := c.Fetch(ctx, ports.SourceRef{Kind: "code", ID: "ops/depot/pulls/9"})
	if err != nil || mr.Title != "Fix the rota export" || !strings.Contains(mr.Text, "Labels: incident") || strings.Contains(mr.Text, "added 1 commit") || mr.ACLPrefilter[0] != GitLabUsers {
		t.Fatalf("%+v %v", mr, err)
	}
	refs := []ports.SourceRef{{Kind: "code", ID: "ops/depot/pulls/9"}}
	for email, want := range map[string]ports.Verdict{"ann@acme-logistics.example": ports.VerdictAllow, "bo@acme-logistics.example": ports.VerdictDeny, "zed@acme-logistics.example": ports.VerdictDeny} {
		got, err := c.ACL(ctx, ports.UserRef{ID: "x", Email: email}, refs)
		if err != nil || got[0] != want {
			t.Fatalf("%s: %v %v", email, got, err)
		}
	}
	f.wiki = "Night shift starts at eleven."
	set, _, err = c.Changes(ctx, cur)
	if err != nil || len(set) != 1 || set[0].Ref.ID != "ops/depot/wiki/shifts" {
		t.Fatalf("an edited wiki page: %+v %v", set, err)
	}
	if d, _ := c.Fetch(ctx, ports.SourceRef{Kind: "code", ID: "ops/depot/wiki/shifts"}); d.Version != 2 {
		t.Fatalf("wiki version %d", d.Version)
	}
	if s, err := c.Scopes(ctx); err != nil || strings.Join(s, ",") != "read_api,read_repository" {
		t.Fatalf("%v %v", s, err)
	}
	if !c.Verify(ctx, "hook") || c.Verify(ctx, "nope") || c.Verify(ctx, "") {
		t.Fatal("webhook token")
	}
}
