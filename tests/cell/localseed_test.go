package cell

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/second-brain/internal/adapters/oidc/oidctest"
	"example.com/second-brain/internal/cell/ingestsvc"
	"example.com/second-brain/internal/cell/wire"
	"example.com/second-brain/internal/cell/wire/celltest"
)

type localPerson struct {
	User, Email string
	Groups      []string
}

// seedLocal provisions examples/local/people.json over SCIM, as make local-seed does, and
// returns each person's id.
func (r running) seedLocal(t *testing.T, people []localPerson) map[string]string {
	t.Helper()
	ids := map[string]string{}
	groups := map[string][]string{}
	for _, p := range people {
		code, body := r.do(t, "POST", "/scim/v2/Users", `{"userName":"`+p.User+`","emails":[{"value":"`+p.Email+`"}]}`,
			"Authorization", "Bearer scim-token", "Content-Type", "application/scim+json")
		var u struct{ ID string }
		if err := json.Unmarshal([]byte(body), &u); code != http.StatusCreated || err != nil {
			t.Fatalf("SCIM user %s: %d %s", p.User, code, body)
		}
		ids[p.User] = u.ID
		for _, g := range p.Groups {
			groups[g] = append(groups[g], `{"value":"`+u.ID+`"}`)
		}
	}
	for g, members := range groups {
		if code, body := r.do(t, "POST", "/scim/v2/Groups", `{"displayName":"`+g+`","members":[`+strings.Join(members, ",")+`]}`,
			"Authorization", "Bearer scim-token", "Content-Type", "application/scim+json"); code != http.StatusCreated {
			t.Fatalf("SCIM group %s: %d %s", g, code, body)
		}
	}
	return ids
}

// SB-9203 (LAW-01, LAW-02, LAW-14): the company make local seeds, through a running cell.
// Every starter question is answered citing the document it names, as the person who would
// ask it; the support lead asking finance's question never gets a finance document.
func TestSeededCompanyThroughARunningCell(t *testing.T) {
	root := filepath.Join("..", "..", "examples", "local")
	manifest, err := os.ReadFile(filepath.Join(root, "tenant.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var people []localPerson
	var qs struct {
		Questions []struct{ As, Ask, Cites string }
		Barrier   struct{ As, Ask, Never string }
	}
	for name, v := range map[string]any{"people.json": &people, "questions.json": &qs} {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || json.Unmarshal(b, v) != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	share, _ := filepath.Abs(filepath.Join(root, "share"))
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, string(manifest), nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		return cfg
	})
	ids := r.seedLocal(t, people)
	if fails := (&ingestsvc.Service{Cell: r.cell, Alert: &alerts{}}).SyncAll(context.Background()); len(fails) > 0 {
		t.Fatal(fails)
	}
	if len(qs.Questions) < 10 {
		t.Fatalf("%d starter questions", len(qs.Questions))
	}
	for _, q := range qs.Questions {
		r.switchTo(t, ids[q.As])
		code, out := r.do(t, "POST", "/v1/ask", `{"question":`+jsonString(q.Ask)+`,"fresh":true}`)
		if code != 200 || !strings.Contains(out, "docs:"+strings.TrimSuffix(q.Cites, ".md")) && !strings.Contains(out, "docs:"+q.Cites) {
			t.Errorf("%s asking %q: %d, want a cite of %s: %s", q.As, q.Ask, code, q.Cites, out)
		}
	}
	r.switchTo(t, ids[qs.Barrier.As])
	_, out := r.do(t, "POST", "/v1/ask", `{"question":`+jsonString(qs.Barrier.Ask)+`,"fresh":true}`)
	if strings.Contains(out, "docs:"+qs.Barrier.Never) {
		t.Fatalf("%s got a finance document: %s", qs.Barrier.As, out)
	}
}

// SB-9205 (LAW-33): offline, the cell answers with the model on this machine and the web's
// notice says nothing leaves it.
func TestOfflineThroughARunningCell(t *testing.T) {
	f := ollamatestNew(t)
	share := dockShare(t)
	r := startWith(t, func(idp *oidctest.IdP, base string) wire.Config {
		cfg := celltest.FixtureFor(t, idp, base, anyModelManifest, nil)
		cfg.Connectors = map[string]wire.ConnectorConfig{"docs": {Base: "file://" + share}}
		cfg.Model.Provider, cfg.Model.Base, cfg.Model.ID, cfg.Model.Local, cfg.Model.Region = "ollama", f.URL+"/v1", "llama3.1:8b", true, wire.OfflineRegion
		cfg.Embed.Provider, cfg.Embed.Base, cfg.Embed.Model, cfg.Embed.Local = "ollama", f.URL+"/v1", "nomic-embed-text", true
		celltest.Gate(t, cfg)
		return cfg
	})
	r.signIn(t, "sam")
	if fails := (&ingestsvc.Service{Cell: r.cell, Alert: &alerts{}}).SyncAll(context.Background()); len(fails) > 0 {
		t.Fatal(fails)
	}
	if _, n := r.do(t, "GET", "/v1/notice", ""); !strings.Contains(n, `"offline":true`) {
		t.Fatalf("notice: %s", n)
	}
	a, out := r.askDock(t)
	if len(a.Answer.Claims) != 1 {
		t.Fatalf("offline answer: %s", out)
	}
	b := f.Chat.Bodies()
	if len(b) == 0 || !strings.Contains(b[len(b)-1], `"llama3.1:8b"`) {
		t.Fatalf("the local model wasn't asked: %v", b)
	}
}
