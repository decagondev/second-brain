package wire

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"example.com/second-brain/internal/adapters/model/ollama"
	"example.com/second-brain/internal/adapters/secrets/localvault"
	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/modelgate"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/providers"
	"example.com/second-brain/internal/obs"
)

func localVault(root string) localvault.Dir { return localvault.Dir{Root: root} }

// Route is one model a cell's configuration names, by route (sb-models(7); SB-9107):
// main, small, deep, vision, or fallback, fallback-2 and on.
type Route struct {
	Name string
	Cfg  Config
}

// Routes are every model cfg names, main first.
func Routes(cfg Config) []Route {
	out := []Route{{ask.TierMain, cfg}}
	for _, t := range cfg.tierSources() {
		name := strings.TrimPrefix(t.Label, "model.")
		if strings.HasPrefix(name, "fallback[") {
			n := strings.TrimSuffix(strings.TrimPrefix(name, "fallback["), "]")
			name = "fallback"
			if n != "0" {
				var i int
				_, _ = fmt.Sscan(n, &i)
				name = fmt.Sprintf("fallback-%d", i+1)
			}
		}
		out = append(out, Route{name, t.Cfg})
	}
	return out
}

// ModelCheck is what sb model check found about one route's model (SB-9107). It holds no
// key and no answer text: whether things work, and numbers.
type ModelCheck struct {
	Route    string `json:"route"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	// Where is "this machine" or the provider's cloud, with the provider's data note.
	Where  string `json:"where"`
	Region string `json:"region,omitempty"`
	Note   string `json:"note"`
	// Key is "none needed", "set" or "missing: WHY" (never the key).
	Key       string `json:"key"`
	Reachable bool   `json:"reachable"`
	// Present is "yes", "no: FIX" or "not checked" (only Ollama says before a call).
	Present      string  `json:"present"`
	Answers      bool    `json:"answers"`
	JSON         string  `json:"json"`
	Context      int     `json:"context,omitempty"`
	Thinking     string  `json:"thinking"`
	TokensPerSec float64 `json:"tokens_per_sec,omitempty"`
	Price        string  `json:"price"`
	// Gate is "passed for RELEASE" or "not gated: run sb model gate".
	Gate     string   `json:"gate"`
	Problems []string `json:"problems,omitempty"`
}

// OK says every check passed.
func (m ModelCheck) OK() bool { return len(m.Problems) == 0 }

// CheckModel checks one route's model against the provider (SB-9107): its key, whether
// the model is there, a short answer and a JSON answer, its context and thinking where the
// provider says, its speed, price, region and gate. client is the HTTP client; release is the
// release the cell runs, for the gate.
func CheckModel(ctx context.Context, r Route, client *http.Client, release string) ModelCheck {
	mc := r.Cfg
	p, _ := providers.Lookup(mc.Model.Provider)
	out := ModelCheck{Route: r.Name, Provider: mc.Model.Provider, Model: mc.Model.ID, Region: mc.Model.ProviderRegion, Note: p.Note,
		Present: "not checked", JSON: "not checked", Thinking: "not checked"}
	problem := func(s string) { out.Problems = append(out.Problems, s) }
	out.Where = "the provider's cloud"
	if mc.Model.Local || mc.Model.Provider == "extractive" {
		out.Where = "this machine"
	} else if mc.Model.Provider == "ollama" {
		out.Where, out.Note = "Ollama's servers (a cloud model: prompts leave this machine)", "Ollama cloud, through the local Ollama"
	}
	switch {
	case mc.Model.Provider == "extractive":
		out.Price = "free (no model)"
	case mc.Model.Local:
		out.Price = "free (this machine)"
	case mc.Model.Price.Stated && mc.Model.Price.InPerM == 0 && mc.Model.Price.OutPerM == 0:
		out.Price = "0, as the operator stated"
	default:
		out.Price = fmt.Sprintf("$%g in, $%g out per million tokens", mc.Model.Price.InPerM, mc.Model.Price.OutPerM)
	}
	if modelgate.Passed(mc.State, mc.Model.Provider, mc.Model.ID, release) || (mc.Model.Provider == "extractive" && r.Name != "fallback") {
		out.Gate = "passed for " + release
	} else {
		out.Gate = "not gated: run sb model gate --route " + r.Name
		problem("not gated for " + release + ": sb model gate --route " + r.Name)
	}
	if mc.Model.Provider == "extractive" {
		out.Key, out.Reachable, out.Present, out.Answers, out.JSON, out.Thinking = "none needed", true, "yes", true, "yes", "no"
		return out
	}
	out.Key = "set"
	if spec := mc.Model.Key; spec == "" && (mc.Model.Local || p.Keyless) {
		out.Key = "none needed"
	} else if probs := (Config{Tenant: mc.Tenant, Model: mc.Model}).KeyProblems(); len(probs) > 0 {
		out.Key = "missing: " + strings.Join(probs, "; ")
		problem(out.Key)
	}
	if mc.Model.Provider == "ollama" {
		m, err := ollama.Probe{Base: mc.Model.Base, HTTP: client}.Show(ctx, mc.Model.ID)
		switch {
		case errors.Is(err, ollama.ErrNotPulled):
			out.Reachable, out.Present = true, "no: ollama pull "+mc.Model.ID
			problem(out.Present)
			return out
		case err != nil:
			problem("Ollama can't be reached at " + ollama.Root(mc.Model.Base) + ": sb local doctor")
			return out
		}
		out.Reachable, out.Present, out.Context = true, "yes", m.Context
		out.Thinking = "no"
		if m.Can("thinking") {
			out.Thinking = "yes, turned off unless a tier asks"
		}
		if m.Remote && mc.Model.Local {
			problem("a cloud model marked local")
		}
	}
	if strings.HasPrefix(out.Key, "missing") {
		return out
	}
	model, err := buildModel(mc, mc.Tenant, vaultSecret(mc), obs.NewRedactor(), nil, nil)
	if err != nil {
		problem(err.Error())
		return out
	}
	start := time.Now()
	resp, err := model.Complete(ctx, ports.ModelRequest{Model: mc.Model.ID, MaxTokens: 64,
		Messages: []ports.Message{{Role: "user", Content: "Reply with the single word: ok"}}})
	took := time.Since(start)
	if err != nil {
		problem("no answer: " + modelError(err))
		return out
	}
	out.Reachable, out.Answers = true, strings.TrimSpace(resp.Text) != ""
	if !out.Answers {
		problem("the model answered nothing (a thinking model whose reasoning can't be turned off?)")
	}
	if out.Present == "not checked" {
		out.Present = "yes"
	}
	if resp.Usage.Output > 0 && took > 0 {
		out.TokensPerSec = float64(int(float64(resp.Usage.Output)/took.Seconds()*10)) / 10
	}
	if p.JSON || p.Wire == providers.WireAnthropic {
		jr, err := model.Complete(ctx, ports.ModelRequest{Model: mc.Model.ID, MaxTokens: 64, JSON: true,
			Messages: []ports.Message{{Role: "user", Content: `Reply with exactly this JSON and nothing else: {"ok":true}`}}})
		var v struct{ OK bool }
		switch {
		case err != nil:
			out.JSON = "no: " + modelError(err)
			problem("JSON answer: " + modelError(err))
		case json.Unmarshal([]byte(strings.TrimSpace(jr.Text)), &v) != nil || !v.OK:
			out.JSON = "no: the answer wasn't the JSON asked for"
			problem(out.JSON)
		default:
			out.JSON = "yes"
		}
	}
	return out
}

// vaultSecret reads the cell's vault for the check, as the cell does.
func vaultSecret(cfg Config) func(string) func(context.Context) (string, error) {
	return func(path string) func(context.Context) (string, error) {
		return func(ctx context.Context) (string, error) {
			return localVault(cfg.Vault).Get(ctx, "vault://tenants/"+cfg.Tenant+"/"+path)
		}
	}
}

// modelError is a model error in a few words, never with the request in it.
func modelError(err error) string {
	switch {
	case errors.Is(err, ports.ErrRateLimited):
		return "rate limited"
	case strings.Contains(err.Error(), "HTTP 401"), strings.Contains(err.Error(), "HTTP 403"):
		return "the key was refused"
	case strings.Contains(err.Error(), "HTTP 404"):
		return "the model or address wasn't found"
	case strings.Contains(err.Error(), "model key"):
		return "the key can't be read"
	default:
		return "unavailable"
	}
}

// GateSpec is how the eval harness names r's model for sb model gate (SB-9107):
// provider=NAME@BASE#MODEL (with ?api-version=V for Azure), and its key, read now, for the
// harness's environment only. extractive is the harness's own model.
func GateSpec(ctx context.Context, r Route) (spec string, key string, err error) {
	mc := r.Cfg
	if mc.Model.Provider == "extractive" {
		return "extractive", "", nil
	}
	spec = "provider=" + mc.Model.Provider + "@" + mc.Model.Base + "#" + mc.Model.ID
	if mc.Model.APIVersion != "" {
		spec += "?api-version=" + url.QueryEscape(mc.Model.APIVersion)
	}
	p, _ := providers.Lookup(mc.Model.Provider)
	if mc.Model.Key == "" && (mc.Model.Local || p.Keyless) {
		return spec, "", nil
	}
	key, err = modelKey(mc, mc.Tenant, "model", vaultSecret(mc), nil)(ctx)
	if err != nil {
		return "", "", fmt.Errorf("%s's key: %v", r.Name, err)
	}
	return spec, key, nil
}
