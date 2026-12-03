package wire

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"example.com/second-brain/internal/adapters/smtpmail"
	"example.com/second-brain/internal/core/notify"
)

const good = `{"tenant": "acme-logistics", "manifest": "/m.yaml", "state": "/s", "vault": "/v", "policies": "/p",
 "listen": {"api": "127.0.0.1:8080"}, "base_url": "https://acme-logistics.sb.localhost",
 "oidc": {"client_id": "sb-acme-logistics"}, "model": {"provider": "extractive"}}`

func TestParseGood(t *testing.T) {
	c, err := Parse([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	if c.Tenant != "acme-logistics" || c.Listen.API != "127.0.0.1:8080" || c.Durable {
		t.Fatalf("%+v", c)
	}
}

func TestParseRefuses(t *testing.T) {
	for name, tc := range map[string]struct{ body, want string }{
		"unknown field":   {strings.Replace(good, `"tenant"`, `"tenantt": "x", "tenant"`, 1), `unknown key "tenantt"; did you mean "tenant"`},
		"missing":         {strings.Replace(good, `"vault": "/v",`, "", 1), "missing vault"},
		"wrong type":      {strings.Replace(good, `"client_id": "sb-acme-logistics"`, `"client_id": 7`, 1), "oidc.client_id is number here, but must be string"},
		"two values":      {good + ` {}`, "more than one"},
		"bad listen":      {strings.Replace(good, `127.0.0.1:8080`, `8080`, 1), "host:port"},
		"bad url":         {strings.Replace(good, `https://acme-logistics.sb.localhost`, `ftp://x`, 1), "http(s) URL"},
		"bad provider":    {strings.Replace(good, `"extractive"`, `"mystery"`, 1), "not one of"},
		"gateway no base": {strings.Replace(good, `"extractive"`, `"anthropic"`, 1), "needs model.base"},
		"not json":        {"tenant: x", ""},
	} {
		_, err := Parse([]byte(tc.body))
		if !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want ErrConfig with %q", name, err, tc.want)
		}
	}
}

func TestDurableRefuses(t *testing.T) {
	c, _ := Parse([]byte(good))
	c.Durable = true
	if _, err := Build(t.Context(), c, Options{}); !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), "in memory only") {
		t.Fatalf("Build: %v", err)
	}
}

// SB-1710: a model on the box is local (no key, price 0); the embedder is checked whole.
func TestParseModelOnTheBox(t *testing.T) {
	local := strings.Replace(good, `"model": {"provider": "extractive"}`,
		`"model": {"provider": "openaicompat", "base": "http://model:8080/v1", "id": "qwen", "local": true},
		 "embed": {"provider": "openaicompat", "base": "http://model-embed:8080/v1", "model": "nomic", "dim": 768}`, 1)
	c, err := Parse([]byte(local))
	if err != nil || !c.Model.Local || embedDim(c) != 768 || embedderFor(c).Model() != "openaicompat:nomic:768" {
		t.Fatalf("%+v %v", c.Model, err)
	}
	for name, body := range map[string]string{
		"priced elsewhere": strings.Replace(local, `"local": true`, `"local": false`, 1),
		"local anthropic":  strings.Replace(local, `"provider": "openaicompat", "base": "http://model:8080/v1"`, `"provider": "anthropic", "base": "http://model:8080/v1"`, 1),
		"no dim":           strings.Replace(local, `, "dim": 768`, ``, 1),
		"bad embedder":     strings.Replace(local, `"provider": "openaicompat", "base": "http://model-embed`, `"provider": "mystery", "base": "http://model-embed`, 1),
	} {
		if _, err := Parse([]byte(body)); !errors.Is(err, ErrConfig) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if c, _ := Parse([]byte(good)); embedDim(c) != 64 || embedderFor(c).Model() != "local-hashing-64" {
		t.Fatal("the default embedder changed")
	}
}

// SB-2005: mattermost is none, or an https base and a team.
func TestMattermostConfig(t *testing.T) {
	for _, mm := range []struct{ base, team string }{{"http://chat.example", "t"}, {"https://chat.example", ""}, {"", "t"}, {"https://u:p@chat.example", "t"}} {
		c := Config{}
		c.Mattermost.Base, c.Mattermost.TeamID = mm.base, mm.team
		if err := c.checkMattermost(); !errors.Is(err, ErrConfig) {
			t.Errorf("%+v: %v", mm, err)
		}
	}
	c := Config{}
	c.Mattermost.Base, c.Mattermost.TeamID = "https://chat.example", "t"
	if err := c.checkMattermost(); err != nil {
		t.Fatal(err)
	}
}

// SB-2303: an s3 copy is its own kind, always sealed, at a well-formed s3:// address.
func TestParseS3Copy(t *testing.T) {
	const seal = "sb-recovery-pub:"
	with := func(b string) string {
		return strings.Replace(good, `"model"`, `"backups": [`+b+`], "model"`, 1)
	}
	if _, err := Parse([]byte(with(`{"s3": "s3://acme-backups/sb", "offsite": true}`))); !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), "needs seal") {
		t.Fatalf("an unsealed s3 copy: %v", err)
	}
	for name, b := range map[string]string{
		"bad address": `{"s3": "https://acme-backups/sb", "offsite": true, "seal": "` + seal + `x"}`,
		"with a dir":  `{"s3": "s3://acme-backups/sb", "dir": "/b", "media": "disk", "seal": "` + seal + `x"}`,
	} {
		if _, err := Parse([]byte(with(b))); !errors.Is(err, ErrConfig) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// SB-2307: email is none, or a server and one sender address; it is the notifier only
// when the cell has no chat bot, and its sign-in is optional.
func TestEmailConfigAndNotifier(t *testing.T) {
	for _, e := range []struct{ server, from string }{{"mail.acme-logistics.example", "brain@acme-logistics.example"},
		{"mail.acme-logistics.example:587", ""}, {"mail.acme-logistics.example:587", "Brain <brain@acme-logistics.example>"}, {"", "brain@acme-logistics.example"}} {
		c := Config{}
		c.Email.Server, c.Email.From = e.server, e.from
		if err := c.checkMattermost(); !errors.Is(err, ErrConfig) {
			t.Errorf("%+v: %v", e, err)
		}
	}
	vault := map[string]string{}
	cell := &Cell{Secret: func(path string) func(context.Context) (string, error) {
		return func(context.Context) (string, error) {
			v, ok := vault[path]
			if !ok {
				return "", fmt.Errorf("vault %s: %w", path, os.ErrNotExist)
			}
			return v, nil
		}
	}}
	if cell.Notifier() != nil {
		t.Fatal("a cell with nothing to send with has a notifier")
	}
	cell.Config.Email.Server, cell.Config.Email.From = "mail.acme-logistics.example:587", "brain@acme-logistics.example"
	if err := cell.Config.checkMattermost(); err != nil {
		t.Fatal(err)
	}
	m, ok := inner(cell.Notifier()).(smtpmail.Mail)
	if !ok || m.Server != "mail.acme-logistics.example:587" {
		t.Fatalf("notifier = %#v", cell.Notifier())
	}
	ctx := context.Background()
	if u, _, err := m.Login(ctx); err != nil || u != "" {
		t.Fatalf("no secret: %q %v", u, err)
	}
	vault["email"] = `{"username": "brain"}`
	if _, _, err := m.Login(ctx); err == nil {
		t.Fatal("a sign-in without a password was used")
	}
	vault["email"] = `{"username": "brain", "password": "pw"}`
	if u, p, err := m.Login(ctx); err != nil || u != "brain" || p != "pw" {
		t.Fatalf("%q %q %v", u, p, err)
	}
	cell.Config.Mattermost.Base = "https://chat.example"
	if _, ok := inner(cell.Notifier()).(smtpmail.Mail); ok {
		t.Fatal("email was chosen over the cell's chat bot")
	}
}

// inner is the sender a notifier masks for (SB-5102).
func inner(s notify.Sender) notify.Sender {
	if m, ok := s.(notify.Masking); ok {
		return m.Next
	}
	return s
}

// SB-6302: a reranker needs a base and an id, a price unless it is on the box, and a region
// inside model.region; none at all is fine.
func TestParseRerank(t *testing.T) {
	with := func(r string) string {
		return strings.Replace(good, `"model": {"provider": "extractive"}`, `"model": {"provider": "extractive", "region": "eu", "rerank": `+r+`}`, 1)
	}
	if c, err := Parse([]byte(with(`{"base": "http://model-rerank:8080/v1", "id": "bge-reranker-v2-m3", "local": true}`))); err != nil || c.Model.Rerank.ID != "bge-reranker-v2-m3" {
		t.Fatalf("local: %v", err)
	}
	if _, err := Parse([]byte(with(`{"base": "https://rerank.example/v1", "id": "r", "per_1k_usd": 2, "region": "eu"}`))); err != nil {
		t.Fatalf("priced in region: %v", err)
	}
	for name, r := range map[string]string{
		"no id":         `{"base": "http://model-rerank:8080/v1", "local": true}`,
		"no price":      `{"base": "https://rerank.example/v1", "id": "r", "region": "eu"}`,
		"out of region": `{"base": "https://rerank.example/v1", "id": "r", "per_1k_usd": 2, "region": "us"}`,
	} {
		if _, err := Parse([]byte(with(r))); !errors.Is(err, ErrConfig) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// SB-9101 to SB-9103: a registry provider needs only an id and a price; its base and
// where it runs come from the registry; keys come from env:, file: or this tenant's vault.
func TestParseRegistryProviders(t *testing.T) {
	with := func(model string) string {
		return strings.Replace(good, `"model": {"provider": "extractive"}`, `"model": `+model, 1)
	}
	c, err := Parse([]byte(with(`{"provider": "xai", "id": "grok-4", "key": "env:XAI_API_KEY", "price": {"in_per_m": 3, "out_per_m": 15}}`)))
	if err != nil || c.Model.Base != "https://api.x.ai/v1" || c.Model.Local {
		t.Fatalf("xai: %+v %v", c.Model, err)
	}
	c, err = Parse([]byte(with(`{"provider": "ollama", "id": "llama3.1:8b"}`)))
	if err != nil || c.Model.Base != "http://127.0.0.1:11434/v1" || !c.Model.Local {
		t.Fatalf("ollama local: %+v %v", c.Model, err)
	}
	c, err = Parse([]byte(with(`{"provider": "ollama", "id": "glm-5.2:cloud", "price": {"in_per_m": 0, "out_per_m": 0, "stated": true}}`)))
	if err != nil || c.Model.Local || c.Model.ProviderRegion != "ollama-cloud" {
		t.Fatalf("ollama cloud: %+v %v", c.Model, err)
	}
	c, err = Parse([]byte(strings.Replace(with(`{"provider": "extractive"}`), `"model"`, `"embed": {"provider": "ollama", "model": "nomic-embed-text"}, "model"`, 1)))
	if err != nil || c.Embed.Base != "http://127.0.0.1:11434/v1" || !c.Embed.Local {
		t.Fatalf("ollama embed: %+v %v", c.Embed, err)
	}
	for name, tc := range map[string]struct{ model, want string }{
		"unknown":          {`{"provider": "mystery", "id": "m"}`, "xai"},
		"no price":         {`{"provider": "xai", "id": "grok-4"}`, "needs model.price"},
		"azure no version": {`{"provider": "azure-openai", "base": "https://r.openai.azure.com/openai/deployments/d", "id": "gpt", "price": {"in_per_m": 1, "out_per_m": 1}}`, "api_version"},
		"cloud unpriced":   {`{"provider": "ollama", "id": "glm-5.2:cloud"}`, "needs model.price"},
		"cloud as local":   {`{"provider": "ollama", "id": "glm-5.2:cloud", "local": true}`, "can't be model.local"},
		"cloud in eu":      {`{"provider": "ollama", "id": "glm-5.2:cloud", "provider_region": "eu", "price": {"stated": true}}`, "ollama-cloud"},
		"key lower case":   {`{"provider": "xai", "id": "g", "key": "env:xai_key", "price": {"in_per_m": 1, "out_per_m": 1}}`, "capitals"},
		"key relative":     {`{"provider": "xai", "id": "g", "key": "file:key.txt", "price": {"in_per_m": 1, "out_per_m": 1}}`, "absolute"},
		"other tenant":     {`{"provider": "xai", "id": "g", "key": "vault://tenants/beta-freight/model", "price": {"in_per_m": 1, "out_per_m": 1}}`, "vault://tenants/acme-logistics"},
		"batch on groq":    {`{"provider": "groq", "id": "g", "batch": true, "price": {"in_per_m": 1, "out_per_m": 1}}`, "Batch API"},
	} {
		if _, err := Parse([]byte(with(tc.model))); !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", name, err, tc.want)
		}
	}
	// A key that can't be read stops the start, by name, never by value.
	c, _ = Parse([]byte(with(`{"provider": "xai", "id": "grok-4", "key": "env:SB_TEST_UNSET_KEY", "price": {"in_per_m": 3, "out_per_m": 15}}`)))
	if p := c.KeyProblems(); len(p) != 1 || !strings.Contains(p[0], "SB_TEST_UNSET_KEY") {
		t.Fatalf("problems %v", p)
	}
	t.Setenv("SB_TEST_UNSET_KEY", "xai-"+"test-value")
	if p := c.KeyProblems(); len(p) != 0 {
		t.Fatalf("problems %v", p)
	}
	dir := t.TempDir()
	f := dir + "/key"
	if err := os.WriteFile(f, []byte("k"), 0o644); err != nil {
		t.Fatal(err)
	}
	c, _ = Parse([]byte(with(`{"provider": "xai", "id": "grok-4", "key": "file:` + f + `", "price": {"in_per_m": 3, "out_per_m": 15}}`)))
	if p := c.KeyProblems(); len(p) != 1 || !strings.Contains(p[0], "chmod 600") {
		t.Fatalf("problems %v", p)
	}
}

// SB-9105, SB-9106: each tier and fallback may name its own provider; a tier left alone is
// the main provider; a key defaults to the tier's own vault path; a tier outside
// model.region is refused (LAW-33).
func TestParseTierProviders(t *testing.T) {
	body := strings.Replace(good, `"model": {"provider": "extractive"}`, `"model": {"provider": "ollama", "id": "glm-5.2:cloud", "price": {"stated": true},
		"small": {"provider": "ollama", "id": "llama3.1:8b"},
		"deep": {"provider": "anthropic", "id": "claude-deep", "price": {"in_per_m": 5, "out_per_m": 25}},
		"fallback": [{"provider": "groq", "id": "g", "price": {"in_per_m": 1, "out_per_m": 1}}, {"provider": "xai", "base": "", "id": "grok-4", "key": "env:XAI_API_KEY", "price": {"in_per_m": 3, "out_per_m": 15}}]}`, 1)
	c, err := Parse([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	small, deep := tierConfig(c, "small"), tierConfig(c, "deep")
	fb0, fb1 := fallbackConfig(c, 0), fallbackConfig(c, 1)
	if !small.Model.Local || small.Model.Key != "" || small.Model.ID != "llama3.1:8b" {
		t.Fatalf("small %+v", small.Model)
	}
	if deep.Model.Provider != "anthropic" || deep.Model.Base != "https://api.anthropic.com" || deep.Model.Key != "vault://tenants/acme-logistics/model-deep" || deep.Model.Local {
		t.Fatalf("deep %+v", deep.Model)
	}
	if fb0.Model.Key != "vault://tenants/acme-logistics/model-fallback" || fb1.Model.Key != "env:XAI_API_KEY" || fb1.Model.Base != "https://api.x.ai/v1" {
		t.Fatalf("fallbacks %+v %+v", fb0.Model, fb1.Model)
	}
	if got := ModelsOf(c); len(got) != 5 {
		t.Fatalf("models %v", got)
	}
	// The single form still reads.
	one := strings.Replace(good, `"model": {"provider": "extractive"}`, `"model": {"provider": "extractive", "fallback": {"provider": "extractive"}}`, 1)
	if c, err := Parse([]byte(one)); err != nil || len(c.Model.Fallback) != 1 {
		t.Fatalf("single fallback: %v", err)
	}
	for name, tc := range map[string]struct{ model, want string }{
		"tier unpriced":   {`{"provider": "extractive", "small": {"provider": "xai", "id": "g"}}`, "model.small needs a price"},
		"fallback field":  {`{"provider": "extractive", "fallback": {"provider": "xai", "idd": "g"}}`, `unknown key "idd"`},
		"tier off region": {`{"provider": "ollama", "id": "llama3.1:8b", "region": "eu", "deep": {"provider": "xai", "id": "g", "region": "us", "price": {"in_per_m": 1, "out_per_m": 1}}}`, "outside model.region"},
	} {
		b := strings.Replace(good, `"model": {"provider": "extractive"}`, `"model": `+tc.model, 1)
		if _, err := Parse([]byte(b)); !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", name, err, tc.want)
		}
	}
}

// SB-9205: offline keeps every model on this machine: a cloud model, or a hosted tier or
// fallback, is refused.
func TestParseOffline(t *testing.T) {
	with := func(model string) string {
		return strings.Replace(good, `"model": {"provider": "extractive"}`, `"model": `+model, 1)
	}
	if c, err := Parse([]byte(with(`{"provider": "ollama", "id": "llama3.1:8b", "region": "this-machine"}`))); err != nil || !c.Model.Local {
		t.Fatalf("local offline: %v", err)
	}
	for name, m := range map[string]string{
		"cloud model":     `{"provider": "ollama", "id": "glm-5.2:cloud", "region": "this-machine", "price": {"stated": true}}`,
		"hosted main":     `{"provider": "xai", "id": "grok-4", "region": "this-machine", "price": {"in_per_m": 1, "out_per_m": 1}}`,
		"hosted fallback": `{"provider": "ollama", "id": "llama3.1:8b", "region": "this-machine", "fallback": {"provider": "xai", "id": "g", "price": {"in_per_m": 1, "out_per_m": 1}}}`,
	} {
		if _, err := Parse([]byte(with(m))); !errors.Is(err, ErrConfig) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
