package wire

import (
	"fmt"
	"slices"
	"strings"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/gateway"
	"example.com/second-brain/internal/core/modelgate"
	"example.com/second-brain/internal/core/providers"
)

// Each tier its own provider (sb-cell(5), sb-models(7); SB-9105): the small, deep and vision
// tiers and every fallback may name their own provider, address, key and region. Left out,
// a tier is the main model's provider, base and key with its own id and price, as before.

// withSource is cfg with the model id and price given, and src's provider when it names
// one: its base from the registry unless given, its key (else the vault's vaultName, or none
// for a model on the machine), its region, and whether it runs on the machine.
func withSource(cfg Config, src TierSource, id string, in, out float64, stated bool, vaultName string) Config {
	mc := cfg
	mc.Model.ID, mc.Model.Price.InPerM, mc.Model.Price.OutPerM = id, in, out
	if src.Provider == "" {
		return mc
	}
	if src.Data != "" {
		mc.Model.Data = src.Data // SB-9303
	}
	mc.Model.Provider, mc.Model.Base, mc.Model.Key, mc.Model.APIVersion = src.Provider, src.Base, src.Key, src.APIVersion
	mc.Model.ProviderRegion, mc.Model.Batch, mc.Model.Local = src.Region, false, false
	mc.Model.Price.Stated, mc.Model.Price.CachedInPerM = stated, 0
	_ = mc.applyRegistry() // a cloud model marked local is refused when the configuration is read
	if p, _ := providers.Lookup(mc.Model.Provider); mc.Model.Key == "" && !mc.Model.Local && !p.Keyless && mc.Model.Provider != "extractive" {
		mc.Model.Key = "vault://tenants/" + cfg.Tenant + "/" + vaultName
	}
	return mc
}

// tierConfig is cfg as one tier's model.
func tierConfig(cfg Config, tier string) Config {
	switch tier {
	case ask.TierSmall:
		s := cfg.Model.Small
		return withSource(cfg, s.TierSource, s.ID, s.Price.InPerM, s.Price.OutPerM, s.Price.Stated, "model-small")
	case ask.TierDeep:
		return deepConfig(cfg)
	case ask.TierVision:
		v := cfg.Model.Vision
		return withSource(cfg, v.TierSource, v.ID, v.Price.InPerM, v.Price.OutPerM, v.Price.Stated, "model-vision")
	}
	return cfg
}

// deepConfig is cfg as the deep tier (SB-5704): its id when it names one, else the main
// model asked for a higher effort, and its own price.
func deepConfig(cfg Config) Config {
	d := cfg.Model.Deep
	id := d.ID
	if id == "" {
		id = cfg.Model.ID
	}
	return withSource(cfg, d.TierSource, id, d.Price.InPerM, d.Price.OutPerM, d.Price.Stated, "model-deep")
}

// fallbackConfig is cfg as the i-th fallback (SB-5601, SB-9106): its key defaults to
// vault://tenants/TENANT/model-fallback, then model-fallback-2 and on.
func fallbackConfig(cfg Config, i int) Config {
	fb := cfg.Model.Fallback[i]
	name := "model-fallback"
	if i > 0 {
		name = fmt.Sprintf("model-fallback-%d", i+1)
	}
	mc := withSource(cfg, TierSource{Provider: fb.Provider, Base: fb.Base, Key: fb.Key, Region: fb.Region, APIVersion: fb.APIVersion, Data: fb.Data},
		fb.ID, fb.Price.InPerM, fb.Price.OutPerM, fb.Price.Stated, name)
	return mc
}

// tierSources are every tier and fallback the configuration names, by label, as the models
// they run as.
func (c Config) tierSources() []struct {
	Label string
	Cfg   Config
} {
	type ts = struct {
		Label string
		Cfg   Config
	}
	var out []ts
	if c.Model.Small.ID != "" {
		out = append(out, ts{"model.small", tierConfig(c, ask.TierSmall)})
	}
	if d := c.Model.Deep; d.ID != "" || d.Effort != "" {
		out = append(out, ts{"model.deep", tierConfig(c, ask.TierDeep)})
	}
	if c.Model.Vision.ID != "" {
		out = append(out, ts{"model.vision", tierConfig(c, ask.TierVision)})
	}
	for i := range c.Model.Fallback {
		out = append(out, ts{fmt.Sprintf("model.fallback[%d]", i), fallbackConfig(c, i)})
	}
	return out
}

// checkTiers checks each tier that names its own provider, and every fallback, as the main
// model is checked (SB-9105, SB-9106): a known provider, an address and a model, a key
// source that can be read, a price unless on the machine or stated, Azure's api-version,
// and a region inside model.region (LAW-33).
func (c Config) checkTiers() error {
	for _, t := range c.tierSources() {
		mc := t.Cfg
		own := mc.Model.Provider != c.Model.Provider || mc.Model.Base != c.Model.Base
		if !own && !strings.HasPrefix(t.Label, "model.fallback") {
			continue
		}
		if !knownProvider(mc.Model.Provider) {
			return fmt.Errorf("%w: %s.provider %q is not one of extractive, %v", ErrConfig, t.Label, mc.Model.Provider, providers.Names())
		}
		if mc.Model.Provider == "extractive" {
			continue
		}
		p, _ := providers.Lookup(mc.Model.Provider)
		if mc.Model.Base == "" || mc.Model.ID == "" {
			return fmt.Errorf("%w: %s needs a base and an id", ErrConfig, t.Label)
		}
		if p.APIVersion && mc.Model.APIVersion == "" {
			return fmt.Errorf("%w: %s needs api_version", ErrConfig, t.Label)
		}
		if err := c.checkKey(t.Label+".key", mc.Model.Key); err != nil {
			return err
		}
		if !mc.Model.Local && !mc.Model.Price.Stated && (mc.Model.Price.InPerM <= 0 || mc.Model.Price.OutPerM <= 0) {
			return fmt.Errorf("%w: %s needs a price, or the budget can't be kept", ErrConfig, t.Label)
		}
		if !gateway.InRegion(mc.Model.ProviderRegion, c.Model.Region, mc.Model.Local) {
			return fmt.Errorf("%w: %s runs in %q, outside model.region %q (LAW-33)", ErrConfig, t.Label, mc.Model.ProviderRegion, c.Model.Region)
		}
	}
	return nil
}

// gatedFor is the gate check for one tier's model (LAW-49 proposed; SB-9107): its record
// passes for the release the cell runs. As the main or small model, the extractive model is
// gated by every release's own evals (make evals); as a fallback it waits for the evals
// job's gate like any other (SB-5601).
func (c *Cell) gatedFor(mc Config) func() bool {
	state, provider, id := c.Config.State, mc.Model.Provider, mc.Model.ID
	return func() bool { return modelgate.Passed(state, provider, id, c.Release) }
}

// servesGated is gatedFor for the main and small tiers.
func (c *Cell) servesGated(mc Config) func() bool {
	if mc.Model.Provider == "extractive" {
		return func() bool { return true }
	}
	return c.gatedFor(mc)
}

// ungated are the routes whose model hasn't passed this cell's gate (SB-9107).
func (c *Cell) ungated() []string {
	var out []string
	if !c.servesGated(c.Config)() {
		out = append(out, ask.TierMain)
	}
	if c.Config.Model.Small.ID != "" {
		if mc := tierConfig(c.Config, ask.TierSmall); !c.servesGated(mc)() {
			out = append(out, ask.TierSmall)
		}
	}
	return out
}

// ModelsOf are the provider and model of every model cfg names: main first, then each tier
// and fallback, each once.
func ModelsOf(cfg Config) [][2]string {
	seen := map[[2]string]bool{}
	var out [][2]string
	add := func(mc Config) {
		k := [2]string{mc.Model.Provider, mc.Model.ID}
		if k[0] == "" || seen[k] {
			return
		}
		seen[k] = true
		out = append(out, k)
	}
	add(cfg)
	for _, t := range cfg.tierSources() {
		add(t.Cfg)
	}
	return out
}

// OfflineRegion is the model.region that keeps every model call on this machine (make local
// OFFLINE=1; SB-9205): no provider declares it, so only models on the machine may answer.
const OfflineRegion = "this-machine"

// offline says the cell is offline.
func (c *Cell) offline() bool { return c.Config.Model.Region == OfflineRegion }

// checkRoutes checks model.routes (SB-9301): a known feature to main or small, small only
// with a small tier; and model.providers (SB-9304): a known provider with a cap above 0.
func (c Config) checkRoutes() error {
	for f, tier := range c.Model.Routes {
		if !slices.Contains(ask.Features, f) {
			return fmt.Errorf("%w: model.routes: %q isn't one of %s", ErrConfig, f, strings.Join(ask.Features, ", "))
		}
		if tier != ask.TierMain && tier != ask.TierSmall {
			return fmt.Errorf("%w: model.routes.%s: %q isn't main or small", ErrConfig, f, tier)
		}
		if tier == ask.TierSmall && c.Model.Small.ID == "" {
			return fmt.Errorf("%w: model.routes.%s: small needs model.small", ErrConfig, f)
		}
	}
	for name, l := range c.Model.Providers {
		if !knownProvider(name) || l.CapUSD <= 0 {
			return fmt.Errorf("%w: model.providers.%s: a known provider with cap_usd above 0", ErrConfig, name)
		}
	}
	return nil
}

// statsCounter is a gateway.Counter that also carries the cell's provider stats, so
// buildModel's callers pass both as one (SB-9304).
type statsCounter struct {
	gateway.Counter
	stats *gateway.Stats
}

func statsOf(meter gateway.Counter) *gateway.Stats {
	if s, ok := meter.(statsCounter); ok {
		return s.stats
	}
	return nil
}
