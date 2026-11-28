package zendesk

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/second-brain/internal/core/ports"
)

// fake is a recorded Zendesk: a public article, one for the Staff segment, one for a tag
// segment, and a ticket in group 5; ann is an agent in group 5, bo an agent elsewhere, and
// cy an end user.
type fake struct{}

func (fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer zd" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	j := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	seg := func(id int64) *int64 { return &id }
	arts := map[string]map[string]any{
		"1": {"id": 1, "title": "Returns", "body": "<p>Return within 30 days.</p>", "updated_at": "2026-11-01T00:00:00Z"},
		"2": {"id": 2, "title": "Refund overrides", "body": "<p>Leads may override.</p>", "updated_at": "2026-11-02T00:00:00Z", "user_segment_id": seg(10)},
		"3": {"id": 3, "title": "VIP desk", "body": "<p>Call the VIP line.</p>", "updated_at": "2026-11-03T00:00:00Z", "user_segment_id": seg(11)},
	}
	switch p := r.URL.Path; {
	case p == "/api/v2/help_center/articles.json":
		j(map[string]any{"articles": []map[string]any{arts["1"], arts["2"], arts["3"]}})
	case strings.HasPrefix(p, "/api/v2/help_center/articles/"):
		id := strings.TrimSuffix(strings.TrimPrefix(p, "/api/v2/help_center/articles/"), ".json")
		if a, ok := arts[id]; ok {
			j(map[string]any{"article": a})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	case p == "/api/v2/help_center/user_segments/10.json":
		j(map[string]any{"user_segment": map[string]any{"user_type": "staff"}})
	case p == "/api/v2/help_center/user_segments/11.json":
		j(map[string]any{"user_segment": map[string]any{"user_type": "signed_in_users", "tags": []string{"vip"}}})
	case p == "/api/v2/tickets.json":
		j(map[string]any{"tickets": []map[string]any{{"id": 77, "updated_at": "2026-11-05T00:00:00Z", "status": "open"}}})
	case p == "/api/v2/tickets/77.json":
		j(map[string]any{"ticket": map[string]any{"id": 77, "subject": "Late delivery", "description": "Box arrived late.", "status": "open", "updated_at": "2026-11-05T00:00:00Z", "group_id": 5, "tags": []string{"late"}}})
	case p == "/api/v2/tickets/77/comments.json":
		j(map[string]any{"comments": []map[string]any{{"body": "Box arrived late.", "public": true}, {"body": "Carrier at fault.", "public": false}}})
	case p == "/api/v2/users/search.json":
		users := map[string]map[string]any{
			"email:ann@acme-logistics.example": {"id": 1, "email": "ann@acme-logistics.example", "role": "agent", "active": true},
			"email:bo@acme-logistics.example":  {"id": 2, "email": "bo@acme-logistics.example", "role": "agent", "active": true},
			"email:cy@acme-logistics.example":  {"id": 3, "email": "cy@acme-logistics.example", "role": "end-user", "active": true},
		}
		if u, ok := users[r.URL.Query().Get("query")]; ok {
			j(map[string]any{"users": []any{u}})
			return
		}
		j(map[string]any{"users": []any{}})
	case p == "/api/v2/users/1/group_memberships.json":
		j(map[string]any{"group_memberships": []map[string]any{{"group_id": 5}}})
	case p == "/api/v2/users/2/group_memberships.json":
		j(map[string]any{"group_memberships": []map[string]any{{"group_id": 6}}})
	case p == "/api/v2/oauth/tokens/current.json":
		j(map[string]any{"token": map[string]any{"scopes": []string{"read"}}})
	case p == "/api/v2/views/900/tickets.json":
		j(map[string]any{"tickets": []map[string]any{{"id": 77, "subject": "Late delivery", "description": "Box arrived late.", "created_at": "2026-11-05T00:00:00Z"}}})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// SB-6504, SB-6505: articles and tickets sync; a public article is anyone's, a Staff article
// only agents', a tag segment refuses; a ticket goes only to agents in its group, never to
// an end user; internal notes are kept for those agents; a view lists its tickets.
func TestZendesk(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewServer(fake{})
	defer srv.Close()
	c := &Connector{Base: srv.URL, Creds: func(context.Context) (string, error) { return `{"oauth_token":"zd"}`, nil }}
	set, _, err := c.Changes(ctx, "")
	if err != nil || len(set) != 4 {
		t.Fatalf("%+v %v", set, err)
	}
	a1, err := c.Fetch(ctx, ports.SourceRef{Kind: "tickets", ID: "articles/1"})
	if err != nil || a1.ACLPrefilter[0] != "anyone" {
		t.Fatalf("%+v %v", a1, err)
	}
	tk, err := c.Fetch(ctx, ports.SourceRef{Kind: "tickets", ID: "tickets/77"})
	if err != nil || !strings.Contains(tk.Text, "Internal note: Carrier at fault.") || strings.Count(tk.Text, "Box arrived late.") != 1 || !strings.Contains(tk.Text, "Labels: late") {
		t.Fatalf("%+v %v", tk, err)
	}
	refs := []ports.SourceRef{{ID: "articles/1"}, {ID: "articles/2"}, {ID: "articles/3"}, {ID: "tickets/77"}}
	A, D, U := ports.VerdictAllow, ports.VerdictDeny, ports.VerdictUnknown
	for email, want := range map[string][]ports.Verdict{
		"ann@acme-logistics.example": {A, A, U, A},
		"bo@acme-logistics.example":  {A, A, U, D},
		"cy@acme-logistics.example":  {A, D, U, D},
		"zed@acme-logistics.example": {A, D, D, D},
	} {
		got, err := c.ACL(ctx, ports.UserRef{ID: "x", Email: email}, refs)
		if err != nil {
			t.Fatal(err)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s %s: %v, want %v", email, refs[i].ID, got[i], want[i])
			}
		}
	}
	if s, err := c.Scopes(ctx); err != nil || strings.Join(s, ",") != "read" {
		t.Fatalf("%v %v", s, err)
	}
	if v, err := c.View(ctx, "900"); err != nil || len(v) != 1 || v[0].ID != 77 {
		t.Fatalf("%+v %v", v, err)
	}
}
