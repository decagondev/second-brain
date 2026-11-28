package box

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/second-brain/internal/core/ports"
)

// fake is a recorded Box enterprise: one folder with a shared contract and a private memo,
// two users, and the collaborations between them.
type fake struct {
	seq     map[string]string // file id -> sequence id
	collabs map[string][]string
	memo    bool // the memo is still there
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	auth := r.Header.Get("Authorization")
	if r.URL.Path != "/oauth2/token" && auth != "Bearer tok" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	j := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	as := r.Header.Get("As-User")
	switch {
	case r.URL.Path == "/oauth2/token":
		_ = r.ParseForm()
		if r.Form.Get("client_secret") != "s3cr3t" || r.Form.Get("box_subject_id") != "42" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		j(map[string]any{"access_token": "tok", "expires_in": 3600})
	case r.URL.Path == "/2.0/folders/100/items":
		es := []map[string]string{{"type": "file", "id": "1", "name": "contract.md", "sequence_id": f.seq["1"]}, {"type": "folder", "id": "200", "name": "Legal"}}
		j(map[string]any{"entries": es, "total_count": len(es)})
	case r.URL.Path == "/2.0/folders/200/items":
		var es []map[string]string
		if f.memo {
			es = append(es, map[string]string{"type": "file", "id": "2", "name": "memo.md", "sequence_id": f.seq["2"]})
		}
		j(map[string]any{"entries": es, "total_count": len(es)})
	case strings.HasSuffix(r.URL.Path, "/collaborations"):
		var es []map[string]any
		for _, who := range f.collabs[r.URL.Path] {
			if strings.HasPrefix(who, "group:") {
				es = append(es, map[string]any{"status": "accepted", "accessible_by": map[string]string{"type": "group", "name": strings.TrimPrefix(who, "group:")}})
			} else {
				es = append(es, map[string]any{"status": "accepted", "accessible_by": map[string]string{"type": "user", "login": who}})
			}
		}
		j(map[string]any{"entries": es})
	case r.URL.Path == "/2.0/users":
		var es []map[string]string
		for id, login := range map[string]string{"u1": "ann@acme-logistics.example", "u2": "bo@acme-logistics.example"} {
			if r.URL.Query().Get("filter_term") == login {
				es = append(es, map[string]string{"id": id, "login": login, "status": "active"})
			}
		}
		j(map[string]any{"entries": es})
	case strings.HasSuffix(r.URL.Path, "/content"):
		_, _ = w.Write([]byte("# " + strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/2.0/files/"), "/content") + "\n\nThe text of the file."))
	case strings.HasPrefix(r.URL.Path, "/2.0/files/"):
		id := strings.TrimPrefix(r.URL.Path, "/2.0/files/")
		if id == "2" && (!f.memo || as == "u2") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		out := map[string]any{"id": id, "name": map[string]string{"1": "contract.md", "2": "memo.md"}[id], "sequence_id": f.seq[id],
			"owned_by": map[string]string{"login": "ann@acme-logistics.example"}}
		if id == "1" {
			out["path_collection"] = map[string]any{"entries": []map[string]string{{"id": "0", "name": "All Files"}, {"id": "100", "name": "Ops"}}}
			out["shared_link"] = map[string]string{"effective_access": "company"}
		} else {
			out["path_collection"] = map[string]any{"entries": []map[string]string{{"id": "100", "name": "Ops"}, {"id": "200", "name": "Legal"}}}
		}
		j(out)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func connector(t *testing.T, f *fake) *Connector {
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return &Connector{Base: srv.URL, Folders: []string{"100"},
		Creds: func(context.Context) (string, error) {
			return `{"client_id":"cid","client_secret":"s3cr3t","enterprise_id":"42"}`, nil
		},
		Text: func(_ string, b []byte) (string, bool) { return string(b), true }}
}

// SB-6501: the folders' files sync with their versions; a file's ACL copy is its owner and
// its own and its folders' collaborators, and a company shared link makes it wide; the live
// check asks Box as the person; a removed file is gone at the next sync; an unknown person is
// Deny.
func TestBox(t *testing.T) {
	ctx := context.Background()
	f := &fake{seq: map[string]string{"1": "0", "2": "3"}, memo: true,
		collabs: map[string][]string{"/2.0/folders/200/collaborations": {"group:legal"}, "/2.0/files/2/collaborations": {"ann@acme-logistics.example"}}}
	c := connector(t, f)
	set, cur, err := c.Changes(ctx, "")
	if err != nil || len(set) != 2 {
		t.Fatalf("%v %v", set, err)
	}
	d, err := c.Fetch(ctx, ports.SourceRef{Kind: "docs", ID: "1"})
	if err != nil || d.Version != 1 || !strings.Contains(strings.Join(d.ACLPrefilter, ","), "anyone") || d.Location != "/Ops/contract.md" || !strings.Contains(d.Text, "text of the file") {
		t.Fatalf("%+v %v", d, err)
	}
	m, err := c.Fetch(ctx, ports.SourceRef{Kind: "docs", ID: "2"})
	if err != nil || strings.Join(m.ACLPrefilter, ",") != "ann@acme-logistics.example,group:legal" || m.Version != 4 {
		t.Fatalf("%+v %v", m, err)
	}
	refs := []ports.SourceRef{{Kind: "docs", ID: "1"}, {Kind: "docs", ID: "2"}}
	for email, want := range map[string][]ports.Verdict{
		"ann@acme-logistics.example": {ports.VerdictAllow, ports.VerdictAllow},
		"bo@acme-logistics.example":  {ports.VerdictAllow, ports.VerdictDeny},
		"zed@acme-logistics.example": {ports.VerdictDeny, ports.VerdictDeny},
	} {
		got, err := c.ACL(ctx, ports.UserRef{ID: "x", Email: email}, refs)
		if err != nil || got[0] != want[0] || got[1] != want[1] {
			t.Fatalf("%s: %v %v", email, got, err)
		}
	}
	f.memo, f.seq["1"] = false, "1"
	set, _, err = c.Changes(ctx, cur)
	if err != nil || len(set) != 2 || set[0].Ref.ID != "1" || set[0].Deleted || set[1].Ref.ID != "2" || !set[1].Deleted {
		t.Fatalf("second sync: %+v %v", set, err)
	}
}
