// Package wire is a cell's one composition root (sb-cell(5), sb-runtime(7); SB-1501): it
// reads the cell's configuration and builds every part of the running cell from it, once.
package wire

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"example.com/second-brain/internal/adapters/audit/syslogtls"
	"example.com/second-brain/internal/adapters/backup/s3"
	"example.com/second-brain/internal/adapters/smtpmail"
	"example.com/second-brain/internal/api"
	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/manifest"
	"example.com/second-brain/internal/core/offsite"
	"example.com/second-brain/internal/core/providers"
	"example.com/second-brain/internal/core/session"
)

// Config is a cell's configuration file (sb-cell(5)).
type Config struct {
	Tenant   string `json:"tenant"`
	Manifest string `json:"manifest"`
	State    string `json:"state"`
	Vault    string `json:"vault"`
	Policies string `json:"policies"`
	Listen   struct {
		API string `json:"api"`
	} `json:"listen"`
	BaseURL string `json:"base_url"`
	OIDC    struct {
		ClientID string `json:"client_id"`
		Issuer   string `json:"issuer"`
	} `json:"oidc"`
	Web string `json:"web"`
	// MCP serves POST /v1/mcp, the read-only MCP endpoint (sb-api(3), MCP; SB-3801).
	MCP bool `json:"mcp"`
	// Sample loads the sample space at first start (sb-cell(5), sample; SB-9503), until sb
	// space remove-sample.
	Sample bool `json:"sample,omitempty"`
	// MCPGroups are the IdP groups that may use MCP and the tool families each gets
	// (sb-cell(5), mcp_groups; SB-5305); nil is everyone, every family.
	MCPGroups map[string][]string `json:"mcp_groups,omitempty"`
	// MCPClients are the AI tools a token may be made for, and the only ones that may use
	// MCP (sb-cell(5), mcp_clients; SB-6006); empty is any.
	MCPClients []string `json:"mcp_clients,omitempty"`
	// MCPTools are a company's own MCP servers and the tools its agents may use there
	// (sb-cell(5), mcp_tools; SB-7607).
	MCPTools []MCPServer `json:"mcp_tools,omitempty"`
	// WideGroupSize is the group size above which a group grant shares a document too
	// widely (sb-cell(5), wide_group_size; SB-5401); 0 is ask.DefaultWideGroup.
	WideGroupSize int `json:"wide_group_size,omitempty"`
	Model         struct {
		// Provider is a registry provider (internal/core/providers, SB-9101) or extractive;
		// Base defaults from the registry.
		Provider string `json:"provider"`
		Base     string `json:"base"`
		ID       string `json:"id"`
		// Key is where the key is read at each call (SB-9102): env:NAME, file:PATH or
		// vault://tenants/TENANT/PATH; "" is vault://tenants/TENANT/model, or none for a
		// keyless provider on the machine.
		Key string `json:"key,omitempty"`
		// APIVersion is Azure OpenAI's api-version (SB-9101).
		APIVersion string `json:"api_version,omitempty"`
		// Data is what the provider says it keeps or trains on, as the operator confirmed it
		// (SB-9303); empty is "not stated".
		Data string `json:"data,omitempty"`
		// Routes send each kind of work (ask, research, brief, routine, rhythm, consultation)
		// to the main or small tier (SB-9301).
		Routes map[string]string `json:"routes,omitempty"`
		// Providers are each provider's monthly cap in dollars (SB-9304).
		Providers map[string]ProviderLimit `json:"providers,omitempty"`
		Price     struct {
			InPerM  float64 `json:"in_per_m"`
			OutPerM float64 `json:"out_per_m"`
			// CachedInPerM is the price of input tokens the provider read from its prompt
			// cache (SB-5605); 0 is in_per_m.
			CachedInPerM float64 `json:"cached_in_per_m,omitempty"`
			// Stated says an operator stated the price, so a model off the machine may cost
			// 0, as an Ollama cloud model does on its free tier (SB-9103).
			Stated bool `json:"stated,omitempty"`
		} `json:"price"`
		// Local is a model on the cell's own machine (SB-1710): no key, and a price of 0.
		Local bool `json:"local"`
		// Region is where every model call must stay (SB-5705, LAW-33), and ProviderRegion
		// where the main provider (and so its small and deep tiers) runs. Empty Region is
		// anywhere; with it set, a provider of another region or of none is never called.
		Region         string `json:"region,omitempty"`
		ProviderRegion string `json:"provider_region,omitempty"`
		// Batch says an openaicompat provider has OpenAI's file-based Batch API (SB-5702);
		// without it every call runs as before.
		Batch bool `json:"batch,omitempty"`
		// Small is a second, smaller model of the same provider, base and key (SB-4405).
		Small struct {
			// TierSource names another provider for the tier (SB-9105); empty is the main one.
			TierSource
			ID    string `json:"id"`
			Price struct {
				InPerM  float64 `json:"in_per_m"`
				OutPerM float64 `json:"out_per_m"`
				Stated  bool    `json:"stated,omitempty"` // SB-9105
			} `json:"price"`
		} `json:"small"`
		// Deep is a deeper model of the same provider, base and key, or the main model with a
		// higher reasoning effort (SB-5704), used only for the work that needs it and only
		// while the evals job has gated it. Empty is none.
		Deep struct {
			TierSource
			ID     string `json:"id"`
			Effort string `json:"effort"`
			Price  struct {
				InPerM  float64 `json:"in_per_m"`
				OutPerM float64 `json:"out_per_m"`
				Stated  bool    `json:"stated,omitempty"`
			} `json:"price"`
		} `json:"deep"`
		// Vision reads scans and images at ingest (SB-6101): a model of the same provider, base
		// and key that takes pictures, used only while the evals job has gated it. Empty is
		// none: images are skipped and counted.
		Vision struct {
			// TierSource names another provider for the tier (SB-9105); empty is the main one.
			TierSource
			ID    string `json:"id"`
			Price struct {
				InPerM  float64 `json:"in_per_m"`
				OutPerM float64 `json:"out_per_m"`
				Stated  bool    `json:"stated,omitempty"` // SB-9105
			} `json:"price"`
		} `json:"vision"`
		// Transcribe turns recordings into transcripts at ingest (SB-6102): whispercpp (the
		// transcribe profile's server on the box) or openaicompat (/v1/audio/transcriptions),
		// its key at vault://tenants/TENANT/model-transcribe, used only while gated. Empty is
		// none: recordings are skipped and counted.
		Transcribe struct {
			Provider     string  `json:"provider"`
			Base         string  `json:"base"`
			ID           string  `json:"id"`
			Region       string  `json:"region,omitempty"`
			Local        bool    `json:"local,omitempty"`
			PerMinuteUSD float64 `json:"per_minute_usd,omitempty"`
			MaxMinutes   int     `json:"max_minutes,omitempty"`
		} `json:"transcribe"`
		// Rerank scores an answer's allowed passages (SB-6302): a llama.cpp server with
		// --reranking (the rerank profile on a box, local) or a provider's rerank endpoint, its
		// key at vault://tenants/TENANT/model-rerank, used only while gated and only in a space
		// whose retrieval lists rerank. Empty is none.
		Rerank struct {
			Base     string  `json:"base"`
			ID       string  `json:"id"`
			Region   string  `json:"region,omitempty"`
			Local    bool    `json:"local,omitempty"`
			Per1KUSD float64 `json:"per_1k_usd,omitempty"`
		} `json:"rerank"`
		// Fallback are further providers and models for the main tier, tried in order, each
		// only while it passes its gate (sb-cell(5), model.fallback; SB-5601, SB-9106). The
		// first one's key defaults to vault://tenants/TENANT/model-fallback, the Nth's to
		// model-fallback-N. One object is a list of one. Empty is none.
		Fallback FallbackList `json:"fallback"`
	} `json:"model"`
	// Embed is the embedder (sb-ingest(7); SB-1710): "" or hashing, openaicompat, or ollama
	// (SB-9103), whose base defaults to the registry's and whose dim Ollama is asked for.
	Embed struct {
		Provider string `json:"provider"`
		Base     string `json:"base"`
		Model    string `json:"model"`
		Dim      int    `json:"dim"`
		Region   string `json:"region,omitempty"` // SB-5705: a remote embedder's region
		Local    bool   `json:"local,omitempty"`  // SB-5705: an embedder on the cell's own machine
	} `json:"embed"`
	Connectors map[string]ConnectorConfig `json:"connectors"`
	Chat       struct {
		TeamID string `json:"team_id"`
		// SaveReaction is the reaction that offers to save a thread (SB-5806); "" is brain.
		SaveReaction string `json:"save_reaction,omitempty"`
	} `json:"chat"`
	// Mattermost is the Mattermost slash command (SB-2005): the server and the team whose
	// command reaches POST /chat/mattermost. Empty is none.
	Mattermost struct {
		Base   string `json:"base"`
		TeamID string `json:"team_id"`
	} `json:"mattermost"`
	// Email sends notifications by email on a cell with no chat bot (SB-2307). Empty is none.
	Email struct {
		Server string `json:"server"`
		From   string `json:"from"`
	} `json:"email"`
	// Calendar is the read-only calendar for meeting prep (sb-cell(5); SB-4202): kind google,
	// its service account at vault://tenants/TENANT/calendar. Empty is none.
	Calendar struct {
		Kind string `json:"kind"`
		Base string `json:"base"`
	} `json:"calendar"`
	// Microsoft is Microsoft 365 through Graph (sb-cell(5), microsoft; ADR-0023), its app's
	// credentials at vault://tenants/TENANT/msgraph: the drives the sharepoint connector
	// reads, the organizers whose Teams transcripts it reads, and the company's email domain
	// an organization sharing link grants. Base and login are Graph's and Entra's, or a fake's.
	Microsoft struct {
		Base       string   `json:"base,omitempty"`
		Login      string   `json:"login,omitempty"`
		Domain     string   `json:"domain,omitempty"`
		Drives     []string `json:"drives,omitempty"`
		Organizers []string `json:"organizers,omitempty"`
	} `json:"microsoft"`
	// Atlassian is Confluence and Jira Cloud (sb-cell(5), atlassian; ADR-0024), a read-only
	// account's API token at vault://tenants/TENANT/atlassian: the site, the Confluence
	// spaces the confluence connector reads and the Jira projects the jira connector reads.
	Atlassian struct {
		Base     string   `json:"base,omitempty"`
		Spaces   []string `json:"spaces,omitempty"`
		Projects []string `json:"projects,omitempty"`
	} `json:"atlassian"`
	// Labels maps Purview sensitivity label ids to the four levels (SB-5902); an id it
	// doesn't map counts as restricted.
	Labels struct {
		Microsoft map[string]string `json:"microsoft,omitempty"`
	} `json:"labels"`
	// Help is the help page (sb-cell(5), help; SB-8701): the spaces whose knowledge cleared
	// for customers it answers from, its title and its limits a minute. Nil is no help page.
	Help *ask.HelpConfig `json:"help,omitempty"`
	// Teams is the Teams bot (SB-5904): its Microsoft app id, its password at
	// vault://tenants/TENANT/teams, and the Bot Framework's addresses ("" for Microsoft's).
	Teams struct {
		AppID  string `json:"app_id,omitempty"`
		OpenID string `json:"openid,omitempty"`
		Login  string `json:"login,omitempty"`
	} `json:"teams"`
	// Languages are the languages the cell's documents are in, by code (SB-6103): with two
	// or more, a question is also searched in each. Empty or one is none.
	Languages []string `json:"languages,omitempty"`
	// Sync paces every connector's reads (SB-6004): at most MaxPerMinute a minute, 0 for
	// ingest.DefaultPerMinute.
	Sync struct {
		MaxPerMinute int `json:"max_per_minute,omitempty"`
	} `json:"sync"`
	// Ingest says how chunks are indexed (SB-6303): Context "model" adds a line on what each
	// document is about, written once per version by the small tier, to every chunk's
	// header; "" is the header alone. A change rebuilds the index.
	Ingest struct {
		Context string `json:"context,omitempty"`
	} `json:"ingest"`
	Alerts struct {
		Webhook string `json:"webhook"`
		// ReportWebhook is where the weekly report is posted; "" is Webhook (SB-1608).
		ReportWebhook string `json:"report_webhook"`
	} `json:"alerts"`
	Backups []Backup `json:"backups"`
	// Audit.Stream forwards every audit row to the company's SIEM, syslog+tls://HOST:PORT
	// (sb-audit(7), Streaming to a SIEM; SB-2302).
	Audit struct {
		Stream string `json:"stream"`
	} `json:"audit"`
	Custody struct {
		Tenant bool     `json:"tenant"`
		Retain []string `json:"retain"`
	} `json:"custody"`
	Release ReleaseConfig `json:"release"`
	// Database is the cell's Postgres (a DSN, e.g. postgres:///sb_acme?host=/var/run/postgresql):
	// every record store and the audit log live there (SB-1508). Without it they are in memory.
	Database string     `json:"database"`
	Worm     WormConfig `json:"worm"`
	Durable  bool       `json:"durable"`
}

// ReleaseConfig is where the cell's updater pulls releases from and how it deploys them
// (sb-runtime(7), Updates are pulled; SB-1505).
type ReleaseConfig struct {
	Store    string `json:"store"`    // file:///DIR or an https release store
	Registry string `json:"registry"` // where the bundle's images live, e.g. europe-west1-docker.pkg.dev/sb-factory/releases
	// Exactly one of Trusted (the release key, ed25519:BASE64) and CosignIdentity (the
	// release workflow's identity, verified with cosign).
	Trusted        string `json:"trusted"`
	CosignIdentity string `json:"cosign_identity"`
	Deploy         struct {
		Kind     string `json:"kind"` // local or gcp
		Project  string `json:"project"`
		Location string `json:"location"`
	} `json:"deploy"`
}

// ConnectorConfig overrides one connector (sb-cell(5), Fields).
type ConnectorConfig struct {
	Base string `json:"base"` // the vendor API's address, for a sandbox or a recorded fake
	// Folders are the Box folder ids or Dropbox paths read (SB-6501, SB-6502), and Projects
	// the GitLab projects, group/project (SB-6503).
	Folders  []string `json:"folders,omitempty"`
	Projects []string `json:"projects,omitempty"`
}

// Backup is one copy the nightly backup writes (sb-audit(7), Backups): three copies on
// two kinds of media, one of them off-site.
type Backup struct {
	Dir     string `json:"dir"`
	Media   string `json:"media"`
	Offsite bool   `json:"offsite"`
	// Worm, instead of dir and media, is the copy in the write-once store (worm): an
	// object store, off the box when its endpoint is (SB-1603).
	Worm bool `json:"worm"`
	// Seal, on a dir or s3 copy, is the recovery key's public half (sb-recovery-pub:…):
	// every object is sealed to it before it is written there, as NAME.sealed (SB-1901).
	Seal string `json:"seal"`
	// S3, instead of dir and media, is a company bucket with no object lock,
	// s3://BUCKET/PREFIX, its key pair at vault://tenants/TENANT/offsite (SB-2303). It
	// must be sealed: nothing unsealed leaves the box.
	S3 string `json:"s3"`
}

// WormConfig is the write-once store for anchors and a backup copy (sb-audit(7), WORM
// storage; SB-1603): an S3-compatible bucket with compliance-mode object lock of at
// least seven years, its credentials at vault://tenants/TENANT/worm. Without it the
// anchors go to files under state, which is for development only.
type WormConfig struct {
	Endpoint string `json:"endpoint"`
	Bucket   string `json:"bucket"`
	Region   string `json:"region"`
	Offsite  bool   `json:"offsite"`
}

// TierSource is a tier's own provider (sb-cell(5); SB-9105): its address, key, region and
// Azure's api-version. An empty Provider is the main model's provider, base and key.
type TierSource struct {
	Data       string `json:"data,omitempty"` // SB-9303
	Provider   string `json:"provider,omitempty"`
	Base       string `json:"base,omitempty"`
	Key        string `json:"key,omitempty"`
	Region     string `json:"region,omitempty"`
	APIVersion string `json:"api_version,omitempty"`
}

// ProviderLimit is one provider's monthly cap (sb-cell(5), model.providers; SB-9304).
type ProviderLimit struct {
	CapUSD float64 `json:"cap_usd"`
}

// FallbackModel is one fallback provider and model (SB-5601, SB-9106).
type FallbackModel struct {
	Provider   string `json:"provider"`
	Base       string `json:"base"`
	ID         string `json:"id"`
	Key        string `json:"key,omitempty"`
	Region     string `json:"region,omitempty"` // SB-5705
	APIVersion string `json:"api_version,omitempty"`
	Data       string `json:"data,omitempty"` // SB-9303
	Price      struct {
		InPerM  float64 `json:"in_per_m"`
		OutPerM float64 `json:"out_per_m"`
		Stated  bool    `json:"stated,omitempty"`
	} `json:"price"`
}

// FallbackList is model.fallback: one object, or a list tried in order (SB-9106).
type FallbackList []FallbackModel

// UnmarshalJSON reads an object as a list of one, strictly: unknown fields are errors.
func (f *FallbackList) UnmarshalJSON(b []byte) error {
	t := bytes.TrimSpace(b)
	if bytes.Equal(t, []byte("null")) {
		*f = nil
		return nil
	}
	d := json.NewDecoder(bytes.NewReader(t))
	d.DisallowUnknownFields()
	if len(t) > 0 && t[0] == '{' {
		var one FallbackModel
		if err := d.Decode(&one); err != nil {
			return err
		}
		if one.Provider == "" && one.ID == "" && one.Base == "" {
			*f = nil
			return nil
		}
		*f = FallbackList{one}
		return nil
	}
	var many []FallbackModel
	if err := d.Decode(&many); err != nil {
		return err
	}
	*f = many
	return nil
}

// ErrConfig is a configuration a cell can't start with.
var ErrConfig = errors.New("wire: bad cell configuration")

// knownProvider says a model provider is one a cell can run: the registry's (ADR-0019,
// SB-9101), or extractive.
func knownProvider(name string) bool {
	_, ok := providers.Lookup(name)
	return ok || name == "extractive"
}

// applyRegistry fills what the registry knows and the configuration left out (SB-9101,
// SB-9103): a provider's base, whether a model runs on the machine, and an Ollama cloud
// model's region. It refuses an Ollama cloud model marked local.
func (c *Config) applyRegistry() error {
	if c.Embed.Provider == "ollama" {
		if c.Embed.Base == "" {
			c.Embed.Base = p0("ollama").Base
		}
		c.Embed.Local = true // an embedder Ollama runs, never a cloud one
	}
	p, ok := providers.Lookup(c.Model.Provider)
	if !ok {
		return nil
	}
	if c.Model.Base == "" {
		c.Model.Base = p.Base
	}
	if c.Model.Provider == "ollama" && providers.CloudModel(c.Model.ID) {
		if c.Model.Local {
			return fmt.Errorf("%w: model.id %s is an Ollama cloud model: its prompts go to Ollama's servers, so it can't be model.local", ErrConfig, c.Model.ID)
		}
		switch c.Model.ProviderRegion {
		case "":
			c.Model.ProviderRegion = providers.OllamaCloudRegion
		case providers.OllamaCloudRegion:
		default:
			return fmt.Errorf("%w: model.id %s runs on Ollama's servers, region %s, not %s", ErrConfig, c.Model.ID, providers.OllamaCloudRegion, c.Model.ProviderRegion)
		}
	} else if p.Place == providers.PlaceMachine {
		c.Model.Local = true
	}
	if c.Model.Local && !providers.OnMachine(c.Model.Provider, c.Model.ID, true) { // LAW-49 proposed
		return fmt.Errorf("%w: model.provider %s is a hosted API: it can't be model.local", ErrConfig, c.Model.Provider)
	}
	return nil
}

func p0(name string) providers.Provider { p, _ := providers.Lookup(name); return p }

var keyEnvName = regexp.MustCompile(`^[A-Z_][A-Z0-9_]{0,63}$`)

// checkKey checks a key source (SB-9102): env:NAME, file:/ABSOLUTE or this tenant's vault.
func (c Config) checkKey(field, spec string) error {
	switch {
	case spec == "":
		return nil
	case strings.HasPrefix(spec, "env:"):
		if !keyEnvName.MatchString(strings.TrimPrefix(spec, "env:")) {
			return fmt.Errorf("%w: %s %q: env: needs a variable name in capitals", ErrConfig, field, spec)
		}
	case strings.HasPrefix(spec, "file:"):
		if p := strings.TrimPrefix(spec, "file:"); !filepath.IsAbs(p) {
			return fmt.Errorf("%w: %s %q: file: needs an absolute path", ErrConfig, field, spec)
		}
	case strings.HasPrefix(spec, "vault://tenants/"+c.Tenant+"/") && len(spec) > len("vault://tenants/"+c.Tenant+"/"):
	default:
		return fmt.Errorf("%w: %s %q is not env:NAME, file:PATH or vault://tenants/%s/PATH", ErrConfig, field, spec, c.Tenant)
	}
	return nil
}

// Load reads and checks a configuration file strictly: unknown fields, missing required
// fields and bad values are errors.
func Load(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("%w: %v", ErrConfig, err)
	}
	return Parse(b)
}

// Parse checks a configuration.
func Parse(b []byte) (Config, error) {
	var c Config
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&c); err != nil {
		return Config{}, explainDecode(b, d.InputOffset(), err) // SB-9602
	}
	if d.More() {
		return Config{}, fmt.Errorf("%w: more than one JSON value", ErrConfig)
	}
	var missing []string
	for name, v := range map[string]string{"tenant": c.Tenant, "manifest": c.Manifest, "state": c.State, "vault": c.Vault,
		"policies": c.Policies, "listen.api": c.Listen.API, "base_url": c.BaseURL, "oidc.client_id": c.OIDC.ClientID, "model.provider": c.Model.Provider} {
		if strings.TrimSpace(v) == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("%w: missing %s", ErrConfig, strings.Join(sorted(missing), ", "))
	}
	if _, _, err := net.SplitHostPort(c.Listen.API); err != nil {
		return Config{}, fmt.Errorf("%w: listen.api %q must be host:port", ErrConfig, c.Listen.API)
	}
	if err := c.applyRegistry(); err != nil { // SB-9101: defaults before anything is checked
		return Config{}, err
	}
	for name, v := range map[string]string{"base_url": c.BaseURL, "oidc.issuer": c.OIDC.Issuer, "model.base": c.Model.Base} {
		if v == "" {
			continue
		}
		if u, err := url.Parse(v); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			return Config{}, fmt.Errorf("%w: %s %q must be an http(s) URL", ErrConfig, name, v)
		}
	}
	if err := c.checkModel(); err != nil {
		return Config{}, err
	}
	for field, v := range map[string]string{"alerts.webhook": c.Alerts.Webhook, "alerts.report_webhook": c.Alerts.ReportWebhook} {
		if u, err := url.Parse(v); v != "" && (err != nil || u.Scheme != "https" || u.Host == "") {
			return Config{}, fmt.Errorf("%w: %s must be an https URL", ErrConfig, field)
		}
	}
	if c.Audit.Stream != "" {
		if _, err := syslogtls.Parse(c.Audit.Stream); err != nil {
			return Config{}, fmt.Errorf("%w: %v", ErrConfig, err)
		}
	}
	if err := c.checkMattermost(); err != nil {
		return Config{}, err
	}
	for _, l := range c.Languages { // SB-6103
		if !slices.Contains(manifest.WordLanguages, l) {
			return Config{}, fmt.Errorf("%w: languages: %q isn't a language code (%s)", ErrConfig, l, strings.Join(manifest.WordLanguages, ", "))
		}
	}
	if err := c.checkMCPGroups(); err != nil { // SB-5305
		return Config{}, err
	}
	if err := c.checkMCPTools(); err != nil { // SB-7607
		return Config{}, err
	}
	if err := c.Release.check(); err != nil {
		return Config{}, err
	}
	if c.Worm != (WormConfig{}) {
		if u, err := url.Parse(c.Worm.Endpoint); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || c.Worm.Bucket == "" {
			return Config{}, fmt.Errorf("%w: worm needs an http(s) endpoint and a bucket", ErrConfig)
		}
	}
	if err := c.checkBackups(); err != nil {
		return Config{}, err
	}
	return c, nil
}

// checkBackups refuses a backups[] copy that is none of dir, s3 or worm, or is two of them,
// or an s3 copy that isn't sealed (SB-2303).
func (c Config) checkBackups() error {
	for i, b := range c.Backups {
		switch {
		case b.Worm && c.Worm == (WormConfig{}):
			return fmt.Errorf("%w: backups[%d] is the worm copy, but there is no worm store", ErrConfig, i)
		case b.S3 != "" && (b.Worm || b.Dir != "" || b.Media != ""):
			return fmt.Errorf("%w: backups[%d]: s3 is a copy of its own, without dir, media or worm", ErrConfig, i)
		case b.S3 != "" && b.Seal == "":
			return fmt.Errorf("%w: backups[%d]: an s3 copy leaves the box, so it needs seal", ErrConfig, i)
		case b.S3 == "" && !b.Worm && (b.Dir == "" || b.Media == ""):
			return fmt.Errorf("%w: backups[%d] needs dir and media, s3, or worm", ErrConfig, i)
		case b.Seal != "" && b.Worm:
			return fmt.Errorf("%w: backups[%d]: seal is for a dir or s3 copy", ErrConfig, i)
		}
		if b.S3 != "" {
			if _, _, err := s3.URL(b.S3); err != nil {
				return fmt.Errorf("%w: backups[%d].s3: %v", ErrConfig, i, err)
			}
		}
		if b.Seal != "" {
			if _, err := offsite.ParsePublic(b.Seal); err != nil {
				return fmt.Errorf("%w: backups[%d].seal: %v", ErrConfig, i, err)
			}
		}
	}
	return nil
}

func sorted(xs []string) []string {
	for i := 1; i < len(xs); i++ {
		for j := i; j > 0 && xs[j] < xs[j-1]; j-- {
			xs[j], xs[j-1] = xs[j-1], xs[j]
		}
	}
	return xs
}

// ErrInProcess is a service started on its own while the cell's stores are in memory: it
// would share nothing with the api, so it runs inside sb-api instead (sb-cell(5)).
var ErrInProcess = errors.New("wire: this cell's stores are in memory, so ingest and jobs run inside the api: sb-api --config FILE --with ingest,jobs")

// Separate reports whether a service other than the api may run on its own with c: only
// when the stores are shared, which needs durable ones (SB-1508).
func Separate(c Config) error {
	if !c.Durable {
		return ErrInProcess
	}
	return nil
}

// check: a release block is all or nothing.
func (r ReleaseConfig) check() error {
	if r == (ReleaseConfig{}) {
		return nil
	}
	if u, err := url.Parse(r.Store); err != nil || (u.Scheme != "file" && u.Scheme != "https") {
		return fmt.Errorf("%w: release.store must be file:///DIR or https://HOST", ErrConfig)
	}
	if r.Registry == "" {
		return fmt.Errorf("%w: release.registry is required", ErrConfig)
	}
	if (r.Trusted == "") == (r.CosignIdentity == "") {
		return fmt.Errorf("%w: release needs exactly one of trusted and cosign_identity", ErrConfig)
	}
	if r.Trusted != "" && !strings.HasPrefix(r.Trusted, "ed25519:") {
		return fmt.Errorf("%w: release.trusted must be ed25519:BASE64", ErrConfig)
	}
	switch r.Deploy.Kind {
	case "local":
	case "gcp":
		if r.Deploy.Project == "" || r.Deploy.Location == "" {
			return fmt.Errorf("%w: release.deploy gcp needs project and location", ErrConfig)
		}
	default:
		return fmt.Errorf("%w: release.deploy.kind must be local or gcp", ErrConfig)
	}
	return nil
}

// checkModel checks the model and the embedder (sb-cell(5); SB-1710).
// checkMattermost: none, or an https base (http on 127.0.0.1 only) and a team (SB-2005);
// email: none, or a server and one sender address (SB-2307); and the calendar: none, or
// google with an https base (SB-4202).
func (c Config) checkMattermost() error {
	if e := c.Email; e.Server != "" || e.From != "" {
		if smtpmail.Parse(e.Server) != nil {
			return fmt.Errorf("%w: email.server must be HOST:PORT", ErrConfig)
		}
		if _, err := smtpmail.Address(e.From); err != nil {
			return fmt.Errorf("%w: email.from must be one email address", ErrConfig)
		}
	}
	if cal := c.Calendar; cal.Kind != "" || cal.Base != "" {
		u, err := url.Parse(cal.Base)
		local := err == nil && u.Scheme == "http" && strings.HasPrefix(u.Host, "127.0.0.1:")
		if cal.Kind != "google" && cal.Kind != "outlook" {
			return fmt.Errorf("%w: calendar.kind must be google or outlook", ErrConfig)
		}
		if cal.Kind == "outlook" && !c.microsoft() {
			return fmt.Errorf("%w: calendar.kind outlook reads through microsoft, which isn't set", ErrConfig)
		}
		if cal.Base != "" && (err != nil || (u.Scheme != "https" && !local) || u.Host == "" || u.User != nil) {
			return fmt.Errorf("%w: calendar.base must be an https URL", ErrConfig)
		}
	}
	mm := c.Mattermost
	if mm.Base == "" && mm.TeamID == "" {
		return nil
	}
	u, err := url.Parse(mm.Base)
	local := err == nil && u.Scheme == "http" && strings.HasPrefix(u.Host, "127.0.0.1:")
	if err != nil || (u.Scheme != "https" && !local) || u.Host == "" || u.User != nil || mm.TeamID == "" {
		return fmt.Errorf("%w: mattermost needs an https base and a team_id", ErrConfig)
	}
	return nil
}

func (c Config) checkModel() error {
	if err := c.checkProvider(); err != nil {
		return err
	}
	return c.checkModelRest()
}

// checkProvider checks the main model's provider, address, Azure version and key (SB-9101,
// SB-9102).
func (c Config) checkProvider() error {
	if !knownProvider(c.Model.Provider) {
		return fmt.Errorf("%w: model.provider %q is not one of extractive, %s", ErrConfig, c.Model.Provider, strings.Join(providers.Names(), ", "))
	}
	p, _ := providers.Lookup(c.Model.Provider)
	if c.Model.Provider != "extractive" && (c.Model.Base == "" || c.Model.ID == "") {
		return fmt.Errorf("%w: model.provider %s needs model.base and model.id", ErrConfig, c.Model.Provider)
	}
	if p.APIVersion && c.Model.APIVersion == "" {
		return fmt.Errorf("%w: model.provider %s needs model.api_version", ErrConfig, c.Model.Provider)
	}
	return c.checkKey("model.key", c.Model.Key) // SB-9102
}

func (c Config) checkModelRest() error {
	p, _ := providers.Lookup(c.Model.Provider)
	switch c.Embed.Provider {
	case "", "hashing":
	case "openaicompat":
		if c.Embed.Base == "" || c.Embed.Model == "" || c.Embed.Dim < 1 || c.Embed.Dim > 4096 {
			return fmt.Errorf("%w: embed.provider openaicompat needs embed.base, embed.model and embed.dim (1 to 4096)", ErrConfig)
		}
	case "ollama": // SB-9103: the dim is Ollama's to say when left out
		if c.Embed.Model == "" || c.Embed.Dim < 0 || c.Embed.Dim > 4096 {
			return fmt.Errorf("%w: embed.provider ollama needs embed.model, and embed.dim if given 1 to 4096", ErrConfig)
		}
	default:
		return fmt.Errorf("%w: embed.provider %q is not hashing, openaicompat or ollama", ErrConfig, c.Embed.Provider)
	}
	if c.Model.Batch && (p.Wire != providers.WireOpenAI || (!p.Batch && c.Model.Provider != "openaicompat") || c.Model.Local) {
		return fmt.Errorf("%w: model.batch is for an OpenAI-compatible provider with the Batch API, not %s", ErrConfig, c.Model.Provider)
	}
	if c.Model.Local && p.Wire != providers.WireOpenAI {
		return fmt.Errorf("%w: model.local is for an OpenAI-compatible model on the cell's own machine", ErrConfig)
	}
	free := c.Model.Local || c.Model.Price.Stated // SB-9103: an operator may state a price of 0
	if c.Model.Provider != "extractive" && !free && (c.Model.Price.InPerM <= 0 || c.Model.Price.OutPerM <= 0) {
		return fmt.Errorf("%w: model.provider %s needs model.price, or the budget can't be kept", ErrConfig, c.Model.Provider)
	}
	if s := c.Model.Small; s.ID != "" && s.Provider == "" && c.Model.Provider != "extractive" && !free && (s.Price.InPerM <= 0 || s.Price.OutPerM <= 0) {
		return fmt.Errorf("%w: model.small needs model.small.price, or the budget can't be kept", ErrConfig)
	}
	if err := c.checkRegion(); err != nil {
		return err
	}
	if err := c.checkMicrosoft(); err != nil {
		return err
	}
	if err := c.checkReaders(); err != nil {
		return err
	}
	if err := c.checkRerank(); err != nil { // SB-6302
		return err
	}
	if x := c.Ingest.Context; x != "" && x != "model" { // SB-6303
		return fmt.Errorf("%w: ingest.context %q is not model; leave it out for the header alone", ErrConfig, x)
	}
	if c.Ingest.Context == "model" && c.Model.Provider == "extractive" {
		return fmt.Errorf("%w: ingest.context: model needs a gateway provider", ErrConfig)
	}
	if err := c.checkTiers(); err != nil { // SB-9105, SB-9106
		return err
	}
	if err := c.checkRoutes(); err != nil { // SB-9301, SB-9304
		return err
	}
	return c.checkDeep()
}

// checkReaders checks model.vision and model.transcribe (SB-6101, SB-6102): a vision tier
// needs a gateway provider and a price; transcribe a known provider, a base, a price unless
// local, and a region inside model.region (LAW-33).
func (c Config) checkReaders() error {
	if v := c.Model.Vision; v.ID != "" {
		if c.Model.Provider == "extractive" {
			return fmt.Errorf("%w: model.vision needs a gateway provider", ErrConfig)
		}
		if v.Provider == "" && !c.Model.Local && !c.Model.Price.Stated && (v.Price.InPerM <= 0 || v.Price.OutPerM <= 0) {
			return fmt.Errorf("%w: model.vision needs model.vision.price, or the budget can't be kept", ErrConfig)
		}
	}
	t := c.Model.Transcribe
	if t.Provider == "" {
		return nil
	}
	if t.Provider != "whispercpp" && t.Provider != "openaicompat" {
		return fmt.Errorf("%w: model.transcribe.provider %q is not whispercpp or openaicompat", ErrConfig, t.Provider)
	}
	if t.Base == "" || (t.Provider == "openaicompat" && t.ID == "") {
		return fmt.Errorf("%w: model.transcribe needs a base (and an id for openaicompat)", ErrConfig)
	}
	if !t.Local && t.PerMinuteUSD <= 0 {
		return fmt.Errorf("%w: model.transcribe needs per_minute_usd unless local, or the budget can't be kept", ErrConfig)
	}
	if t.MaxMinutes < 0 {
		return fmt.Errorf("%w: model.transcribe.max_minutes can't be negative", ErrConfig)
	}
	if c.Model.Region != "" && !t.Local && t.Region != c.Model.Region {
		return fmt.Errorf("%w: model.transcribe.region %q is outside model.region %q", ErrConfig, t.Region, c.Model.Region)
	}
	return nil
}

// checkRegion refuses a remote embedder outside model.region (SB-5705, LAW-33): ingest
// has no passages to fall back on, so the cell doesn't start rather than send text out.
// Models are refused call by call in the gateway.
func (c Config) checkRegion() error {
	if c.Model.Region == OfflineRegion && !c.Model.Local && c.Model.Provider != "extractive" { // SB-9205
		return fmt.Errorf("%w: model.region %s keeps every call on this machine, but %s %s runs elsewhere", ErrConfig, OfflineRegion, c.Model.Provider, c.Model.ID)
	}
	if c.Model.Region == "" || c.Embed.Provider == "" || c.Embed.Provider == "hashing" || c.Embed.Local {
		return nil
	}
	if c.Embed.Region != c.Model.Region {
		return fmt.Errorf("%w: embed.region %q is outside model.region %q", ErrConfig, c.Embed.Region, c.Model.Region)
	}
	return nil
}

// checkDeep checks model.deep (SB-5704): an id, an effort or both, of a gateway provider; an
// effort only where the provider takes one; and a price, or the budget can't be kept.
func (c Config) checkDeep() error {
	d := c.Model.Deep
	if d.ID == "" && d.Effort == "" {
		return nil
	}
	if c.Model.Provider == "extractive" {
		return fmt.Errorf("%w: model.deep needs a gateway provider", ErrConfig)
	}
	if d.Effort != "" && !DeepEfforts[d.Effort] {
		return fmt.Errorf("%w: model.deep.effort %q is not one of low, medium, high", ErrConfig, d.Effort)
	}
	if d.Effort != "" && c.Model.Provider == "anthropic" {
		return fmt.Errorf("%w: model.deep.effort is for an OpenAI-compatible provider; for anthropic name a deeper model.deep.id", ErrConfig)
	}
	if d.Provider == "" && !c.Model.Local && !c.Model.Price.Stated && (d.Price.InPerM <= 0 || d.Price.OutPerM <= 0) {
		return fmt.Errorf("%w: model.deep needs model.deep.price, or the budget can't be kept", ErrConfig)
	}
	return nil
}

// microsoft says the cell reaches Microsoft 365 (SB-5901 to SB-5907).
func (c Config) microsoft() bool {
	m := c.Microsoft
	return m.Base != "" || m.Login != "" || m.Domain != "" || len(m.Drives) > 0 || len(m.Organizers) > 0 || c.Teams.AppID != "" || c.Calendar.Kind == "outlook"
}

// checkMicrosoft checks the Microsoft 365 settings: https addresses (or a loopback fake),
// a label map onto the four levels, and Teams only with Graph to find its people.
func (c Config) checkMicrosoft() error {
	for name, v := range map[string]string{"microsoft.base": c.Microsoft.Base, "microsoft.login": c.Microsoft.Login, "teams.openid": c.Teams.OpenID, "teams.login": c.Teams.Login} {
		if v == "" {
			continue
		}
		u, err := url.Parse(v)
		local := err == nil && u.Scheme == "http" && strings.HasPrefix(u.Host, "127.0.0.1:")
		if err != nil || (u.Scheme != "https" && !local) || u.Host == "" || u.User != nil {
			return fmt.Errorf("%w: %s must be an https URL", ErrConfig, name)
		}
	}
	for id, l := range c.Labels.Microsoft {
		if id == "" || !contains([]string{"public", "internal", "confidential", "restricted"}, l) {
			return fmt.Errorf("%w: labels.microsoft maps label ids to public, internal, confidential or restricted, not %q", ErrConfig, l)
		}
	}
	return nil
}

// DeepEfforts are the reasoning efforts model.deep.effort may name (SB-5704).
var DeepEfforts = map[string]bool{"low": true, "medium": true, "high": true}

// Secrets are the vault paths (under vault://tenants/TENANT/) the api service reads with
// this configuration (SB-2604): required ones must be there; optional ones are checked
// only when present. Connectors' own secrets depend on the manifest and are left out.
func (c Config) Secrets() (required, optional []string) {
	required = []string{"oidc", "scim", "control-plane", "audit/anchor-seed", "attest-seed"}
	if p, ok := strings.CutPrefix(c.Database, "vault://tenants/"+c.Tenant+"/"); ok {
		required = append(required, p)
	}
	if c.Mattermost.Base != "" {
		required = append(required, "mattermost")
	}
	if c.Worm.Endpoint != "" {
		required = append(required, "worm")
	}
	if c.Calendar.Kind == "google" {
		required = append(required, "calendar")
	}
	if c.microsoft() { // SB-5901 to SB-5907
		required = append(required, "msgraph")
	}
	if c.Teams.AppID != "" {
		required = append(required, "teams")
	}
	if c.Atlassian.Base != "" { // SB-6201 to SB-6207
		required = append(required, "atlassian")
	}
	if p, ok := strings.CutPrefix(c.Model.Key, "vault://tenants/"+c.Tenant+"/"); ok { // SB-9102
		required = append(required, p)
	}
	optional = []string{"email"}
	return required, optional
}

// checkMCPGroups is mcp_groups: only with mcp, each group a name, each family known (SB-5305).
func (c Config) checkMCPGroups() error {
	if len(c.MCPClients) > 0 && !c.MCP {
		return fmt.Errorf("%w: mcp_clients needs mcp: true", ErrConfig)
	}
	for _, n := range c.MCPClients {
		if !session.ValidClient(n) {
			return fmt.Errorf("%w: mcp_clients: %q isn't a short lower-case name such as claude-code", ErrConfig, n)
		}
	}
	if len(c.MCPGroups) == 0 {
		return nil
	}
	if !c.MCP {
		return fmt.Errorf("%w: mcp_groups needs mcp: true", ErrConfig)
	}
	for g, fs := range c.MCPGroups {
		if strings.TrimSpace(g) == "" || len(fs) == 0 {
			return fmt.Errorf("%w: mcp_groups names a group and its tool families", ErrConfig)
		}
		for _, f := range fs {
			if !slices.Contains(api.MCPFamilies, f) {
				return fmt.Errorf("%w: mcp_groups.%s: %q is not a tool family (%s)", ErrConfig, g, f, strings.Join(api.MCPFamilies, ", "))
			}
		}
	}
	return nil
}
