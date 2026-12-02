package wire

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/api"
	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/canary"
	"example.com/second-brain/internal/core/gateway"
	"example.com/second-brain/internal/core/modelgate"
	"example.com/second-brain/internal/core/providers"
)

// Choose and watch models (sb-models(7); SB-9301 to SB-9306): what the cell says about each
// model, by route, for GET /v1/admin/models and the model settings screen.

// ModelRow is one route's model.
type ModelRow struct {
	Route    string `json:"route"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	// Where is "this machine" or where else it runs, and Data what the provider says it
	// keeps or trains on, as the operator stated it ("not stated" otherwise; SB-9303).
	Where  string `json:"where"`
	Region string `json:"region,omitempty"`
	Data   string `json:"data"`
	Gate   string `json:"gate"`
	// Key is where the key comes from (env, file, vault or none) and how old it is in days
	// where that can be known; never the key (SB-9305).
	Key     string `json:"key"`
	KeyDays int    `json:"key_days,omitempty"`
	Price   string `json:"price"`
}

// FeatureRoute is which tier each kind of work goes to (SB-9301).
type FeatureRoute struct {
	Feature string `json:"feature"`
	Tier    string `json:"tier"`
	// Served is the tier that answers now: the route's, or main while its tier isn't gated.
	Served string `json:"served"`
}

// ModelsView is GET /v1/admin/models.
type ModelsView struct {
	Models    []ModelRow               `json:"models"`
	Routes    []FeatureRoute           `json:"routes"`
	Providers []gateway.ProviderHealth `json:"providers"`
	Month     string                   `json:"month"`
}

// placeOf says where mc's model runs, in words (SB-9303, LAW-49): never "this machine" for
// a model that runs elsewhere.
func placeOf(mc Config) string {
	switch {
	case mc.Model.Provider == "extractive":
		return "this machine (no model)"
	case mc.Model.Provider == "ollama" && providers.CloudModel(mc.Model.ID):
		return "Ollama's servers (through the local Ollama)"
	case providers.OnMachine(mc.Model.Provider, mc.Model.ID, mc.Model.Local):
		return "this machine"
	}
	p, _ := providers.Lookup(mc.Model.Provider)
	where := p.Note
	if where == "" {
		where = mc.Model.Provider
	}
	if mc.Model.ProviderRegion != "" {
		where += ", " + mc.Model.ProviderRegion
	}
	return where
}

// dataOf is what the operator stated the provider keeps or trains on (SB-9303).
func dataOf(mc Config) string {
	if d := strings.TrimSpace(mc.Model.Data); d != "" {
		return d
	}
	if providers.OnMachine(mc.Model.Provider, mc.Model.ID, mc.Model.Local) {
		return "stays on this machine"
	}
	return "not stated"
}

// KeyOf is where mc's key comes from and its age in days, where a file says (SB-9305).
func KeyOf(mc Config) (string, int) {
	spec := mc.Model.Key
	p, _ := providers.Lookup(mc.Model.Provider)
	switch {
	case mc.Model.Provider == "extractive", spec == "" && (mc.Model.Local || p.Keyless):
		return "none", 0
	case strings.HasPrefix(spec, "env:"):
		return "environment " + strings.TrimPrefix(spec, "env:"), 0
	}
	var path string
	source := "vault"
	switch {
	case strings.HasPrefix(spec, "file:"):
		path, source = strings.TrimPrefix(spec, "file:"), "file"
	case spec == "":
		path = filepath.Join(mc.Vault, "vault", "tenants", mc.Tenant, "model")
	default:
		path = filepath.Join(mc.Vault, "vault", strings.TrimPrefix(spec, "vault://"))
	}
	st, err := os.Stat(path)
	if err != nil {
		return source, 0
	}
	return source, int(time.Since(st.ModTime()).Hours() / 24)
}

// ModelsView is the cell's models now.
func (c *Cell) ModelsView(context.Context) (ModelsView, error) {
	v := ModelsView{Routes: []FeatureRoute{}, Models: []ModelRow{}}
	for _, r := range Routes(c.Config) {
		mc := r.Cfg
		row := ModelRow{Route: r.Name, Provider: mc.Model.Provider, Model: mc.Model.ID, Where: placeOf(mc), Region: mc.Model.ProviderRegion, Data: dataOf(mc)}
		ok := modelgate.Passed(c.Config.State, mc.Model.Provider, mc.Model.ID, c.Release)
		if mc.Model.Provider == "extractive" && !strings.HasPrefix(r.Name, "fallback") {
			ok = true
		}
		row.Gate = "not gated"
		if ok {
			row.Gate = "passed for " + c.Release
		}
		row.Key, row.KeyDays = KeyOf(mc)
		switch {
		case mc.Model.Provider == "extractive", mc.Model.Local:
			row.Price = "free"
		default:
			row.Price = fmt.Sprintf("$%g / $%g per million tokens", mc.Model.Price.InPerM, mc.Model.Price.OutPerM)
		}
		v.Models = append(v.Models, row)
	}
	for _, f := range ask.Features {
		tier := c.Config.Model.Routes[f]
		if tier == "" {
			continue
		}
		v.Routes = append(v.Routes, FeatureRoute{Feature: f, Tier: tier, Served: c.routeTier(f)})
	}
	v.Providers = c.stats.Health()
	v.Month, _ = c.stats.Spend()
	return v, nil
}

// routeTier is the tier feature's work goes to now (SB-9301): its route's, unless that tier
// isn't gated, then "" (the usual rules, which fall back to main).
func (c *Cell) routeTier(feature string) string {
	tier := c.Config.Model.Routes[feature]
	if tier == ask.TierSmall && (c.Config.Model.Small.ID == "" || !c.servesGated(tierConfig(c.Config, ask.TierSmall))()) {
		return ""
	}
	return tier
}

// checkRoute is POST /v1/admin/models/check: sb model check for one route, from the cell.
func (c *Cell) checkRoute(ctx context.Context, route string) (any, error) {
	for _, r := range Routes(c.Config) {
		if r.Name == route {
			ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
			defer cancel()
			return CheckModel(ctx, r, &http.Client{Timeout: 90 * time.Second}, c.Release), nil
		}
	}
	return nil, fmt.Errorf("the configuration has no route %q", route)
}

// proposeModel is POST /v1/admin/models/proposals (SB-9306): kept under
// state/models/proposals/, with the configuration line to change and the commands an
// operator runs: the new model is gated before the cell is restarted on it. No key.
func (c *Cell) proposeModel(_ context.Context, by string, p api.ModelProposal) (any, error) {
	if _, ok := providers.Lookup(p.Provider); !ok && p.Provider != "extractive" {
		return nil, fmt.Errorf("%s isn't a provider sb-models(7) names: %s", p.Provider, strings.Join(providers.Names(), ", "))
	}
	known := map[string]bool{}
	for _, r := range Routes(c.Config) {
		known[r.Name] = true
	}
	if !known[p.Route] && p.Route != ask.TierSmall && p.Route != ask.TierDeep {
		return nil, fmt.Errorf("no route %q", p.Route)
	}
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	id := "mp_" + hex.EncodeToString(b)
	field := "model"
	if p.Route != ask.TierMain {
		field = "model." + p.Route
	}
	pr, _ := providers.Lookup(p.Provider)
	line := fmt.Sprintf(`"provider": %q, "id": %q`, p.Provider, p.Model)
	if !pr.Keyless && p.Provider != "extractive" {
		line += fmt.Sprintf(`, "key": "env:%s", "price": { "in_per_m": IN, "out_per_m": OUT }`, pr.KeyEnv)
	}
	out := map[string]any{
		"id": id, "route": p.Route, "provider": p.Provider, "model": p.Model, "by": by, "at": time.Now().UTC(),
		"change": fmt.Sprintf("In the cell's configuration, set %s to { %s }.", field, line),
		"commands": []string{
			"sb model gate --config NEW.json --route " + p.Route,
			"sb model check --config NEW.json --route " + p.Route,
			"restart the cell on NEW.json once both pass",
		},
	}
	if !pr.Keyless && p.Provider != "extractive" {
		out["key"] = "set " + pr.KeyEnv + " in the cell's environment, or a file: or vault key; never in the web"
	}
	dir := filepath.Join(c.Config.State, "models", "proposals")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	data, _ := json.MarshalIndent(out, "", "  ")
	if err := writeAtomic(filepath.Join(dir, id+".json"), append(data, '\n')); err != nil {
		return nil, err
	}
	return out, nil
}

// spendFiles keep each month's spend by provider across restarts (SB-9304).
func spendFiles(state string) (load func(string) (map[string]float64, error), save func(string, map[string]float64) error) {
	path := func(m string) string { return filepath.Join(state, "models", "spend-"+m+".json") }
	load = func(m string) (map[string]float64, error) {
		b, err := os.ReadFile(path(m))
		if err != nil {
			return nil, err
		}
		var out map[string]float64
		return out, json.Unmarshal(b, &out)
	}
	save = func(m string, spend map[string]float64) error {
		if err := os.MkdirAll(filepath.Dir(path(m)), 0o700); err != nil {
			return err
		}
		keys := make([]string, 0, len(spend))
		for k := range spend {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b, _ := json.Marshal(spend)
		return writeAtomic(path(m), b)
	}
	return load, save
}

// Pick is a route of cfg by name, or PROVIDER/MODEL on the main model's settings (sb model
// compare; SB-9302): an Ollama model takes the main model's Ollama address when the main
// model is on Ollama, and a hosted provider's key its usual variable.
func Pick(cfg Config, name string) (Route, bool) {
	for _, r := range Routes(cfg) {
		if r.Name == name {
			return r, true
		}
	}
	provider, id, ok := strings.Cut(name, "/")
	p, known := providers.Lookup(provider)
	if !ok || !known || id == "" {
		return Route{}, false
	}
	src := TierSource{Provider: provider}
	if provider == cfg.Model.Provider {
		src.Base = cfg.Model.Base
	}
	if !p.Keyless && p.KeyEnv != "" {
		src.Key = "env:" + p.KeyEnv
	}
	return Route{Name: name, Cfg: withSource(cfg, src, id, 0, 0, true, "model")}, true
}

// placeOfModel is where provider/model runs, for an answer's How (SB-9303).
func (c *Cell) placeOfModel(name string) string {
	for _, r := range Routes(c.Config) {
		if r.Cfg.Model.Provider+"/"+r.Cfg.Model.ID == name {
			return placeOf(r.Cfg)
		}
	}
	return ""
}

// newStats is the cell's provider stats: caps from model.providers, spend kept in
// state/models, and a notice to the operator when a provider reaches its cap (SB-9304).
func (c *Cell) newStats() *gateway.Stats {
	load, save := spendFiles(c.Config.State)
	caps := map[string]float64{}
	for name, l := range c.Config.Model.Providers {
		caps[name] = l.CapUSD
	}
	return &gateway.Stats{Caps: caps, Now: time.Now, Load: load, Save: save,
		OnCap: func(provider, month string, _, _ float64) {
			if c.Alerter != nil {
				_ = c.Alerter.Alert(context.Background(), canary.Alert{Severity: "sev3", Kind: "provider_cap", Tenant: c.Config.Tenant, Where: provider, Ref: month})
			}
		}}
}
