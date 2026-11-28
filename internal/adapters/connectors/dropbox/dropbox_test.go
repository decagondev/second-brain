package dropbox

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/second-brain/internal/core/ports"
)

// fake is a recorded Dropbox team: a team folder with a plan shared with one group, and a
// price list behind a team link.
type fake struct{ plan bool }

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer dbx" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	var body map[string]any
	if b, _ := io.ReadAll(r.Body); len(b) > 0 {
		_ = json.Unmarshal(b, &body)
	}
	j := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	conflict := func(tag string) {
		w.WriteHeader(http.StatusConflict)
		j(map[string]string{"error_summary": tag + "/..."})
	}
	file := func(id string) map[string]string {
		return map[string]string{".tag": "file", "id": id, "name": map[string]string{"id:p": "plan.md", "id:q": "prices.md"}[id],
			"path_display": map[string]string{"id:p": "/Sales/plan.md", "id:q": "/Sales/prices.md"}[id], "server_modified": "2026-11-20T10:00:00Z"}
	}
	switch r.URL.Path {
	case "/2/files/list_folder":
		es := []map[string]string{{".tag": "folder", "id": "id:f", "name": "Sales"}, file("id:q")}
		if f.plan {
			es = append(es, file("id:p"))
		}
		j(map[string]any{"entries": es, "has_more": false})
	case "/2/files/get_metadata":
		j(file(body["path"].(string)))
	case "/2/sharing/list_file_members":
		if body["file"] == "id:p" {
			j(map[string]any{"groups": []map[string]any{{"group": map[string]string{"group_name": "Sales Leads"}}}})
			return
		}
		j(map[string]any{})
	case "/2/sharing/list_shared_links":
		if body["path"] == "id:q" {
			j(map[string]any{"links": []map[string]any{{"link_permissions": map[string]any{"resolved_visibility": map[string]string{".tag": "team_only"}}}}})
			return
		}
		j(map[string]any{"links": []any{}})
	case "/2/files/download":
		_, _ = w.Write([]byte("The file's own text."))
	case "/2/team/members/get_info_v2":
		email := body["members"].([]any)[0].(map[string]any)["email"].(string)
		ids := map[string]string{"ann@acme-logistics.example": "dbmid:ann", "bo@acme-logistics.example": "dbmid:bo"}
		if id, ok := ids[email]; ok {
			j(map[string]any{"members_info": []map[string]any{{".tag": "member_info", "profile": map[string]any{"team_member_id": id, "email": email, "status": map[string]string{".tag": "active"}}}}})
			return
		}
		j(map[string]any{"members_info": []map[string]any{{".tag": "id_not_found"}}})
	case "/2/sharing/get_file_metadata":
		if body["file"] == "id:p" && r.Header.Get("Dropbox-API-Select-User") == "dbmid:bo" {
			conflict("access_error")
			return
		}
		j(map[string]string{"id": body["file"].(string)})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// SB-6502: the folder's files sync; a group share is the ACL copy and a team link makes a
// file wide; the live check asks Dropbox as the member; a member Dropbox doesn't know is
// Deny; a removed file is gone at the next sync.
func TestDropbox(t *testing.T) {
	ctx := context.Background()
	f := &fake{plan: true}
	srv := httptest.NewServer(f)
	defer srv.Close()
	c := &Connector{Base: srv.URL, Folders: []string{"/Sales"},
		Creds: func(context.Context) (string, error) {
			return `{"access_token":"dbx","admin_member_id":"dbmid:admin"}`, nil
		},
		Text: func(_ string, b []byte) (string, bool) { return string(b), true }}
	set, cur, err := c.Changes(ctx, "")
	if err != nil || len(set) != 2 {
		t.Fatalf("%v %v", set, err)
	}
	p, err := c.Fetch(ctx, ports.SourceRef{Kind: "docs", ID: "id:p"})
	if err != nil || strings.Join(p.ACLPrefilter, ",") != "group:sales leads" || p.Location != "/Sales/plan.md" || p.Text != "The file's own text." {
		t.Fatalf("%+v %v", p, err)
	}
	q, err := c.Fetch(ctx, ports.SourceRef{Kind: "docs", ID: "id:q"})
	if err != nil || strings.Join(q.ACLPrefilter, ",") != "anyone" {
		t.Fatalf("%+v %v", q, err)
	}
	refs := []ports.SourceRef{{Kind: "docs", ID: "id:p"}, {Kind: "docs", ID: "id:q"}}
	for email, want := range map[string][]ports.Verdict{
		"ann@acme-logistics.example": {ports.VerdictAllow, ports.VerdictAllow},
		"bo@acme-logistics.example":  {ports.VerdictDeny, ports.VerdictAllow},
		"zed@acme-logistics.example": {ports.VerdictDeny, ports.VerdictDeny},
	} {
		got, err := c.ACL(ctx, ports.UserRef{ID: "x", Email: email}, refs)
		if err != nil || got[0] != want[0] || got[1] != want[1] {
			t.Fatalf("%s: %v %v", email, got, err)
		}
	}
	f.plan = false
	set, _, err = c.Changes(ctx, cur)
	if err != nil || len(set) != 1 || set[0].Ref.ID != "id:p" || !set[0].Deleted {
		t.Fatalf("%+v %v", set, err)
	}
}
