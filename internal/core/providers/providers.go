// Package providers is the registry of model providers a cell can name (sb-models(7);
// SB-9101, ADR-0028 proposed): each one's wire format, default base, usual key variable,
// capabilities and where it runs. A cell's configuration names a provider and a model; the
// base and the key's variable come from here unless the configuration sets them. Prices are
// never defaulted: a hosted provider still needs one, or the budget can't be kept.
package providers

import (
	"sort"
	"strings"
)

// Wires are the request formats the gateway's adapters speak.
const (
	WireOpenAI    = "openaicompat" // POST BASE/chat/completions
	WireAnthropic = "anthropic"    // POST BASE/v1/messages
)

// Places a provider's models run (sb-models(7), Where a model runs).
const (
	PlaceMachine = "machine" // on the cell's own machine or box
	PlaceCloud   = "cloud"   // a hosted API: prompts leave the machine
)

// Provider is one registry entry.
type Provider struct {
	Name string
	Wire string
	// Base is the default API address; "" means the configuration must give one.
	Base string
	// KeyEnv is the environment variable that usually holds the key (SB-9102); "" with
	// Keyless means none is needed.
	KeyEnv  string
	Keyless bool
	// AuthHeader is the header the key goes in, "" for Authorization: Bearer.
	AuthHeader string
	// APIVersion says the provider needs model.api_version as an api-version query (Azure).
	APIVersion bool
	Place      string
	// What it can do.
	JSON, Batch, Vision, Embeddings, Cache bool
	// ThinkingOff are the body fields that turn a thinking model's reasoning off (SB-9104),
	// sent on every call that asks for no effort. Nil means the provider's default, which
	// for its models is no reasoning, or reasoning that can't be turned off.
	ThinkingOff map[string]any
	// Extra are body fields every call carries (OpenRouter's pinned provider).
	Extra map[string]any
	// Headers every call carries.
	Headers map[string]string
	// Note is the one-line data note shown with every model of the provider (SB-9303).
	Note string
}

var noReasoning = map[string]any{"reasoning_effort": "none"}

var all = map[string]Provider{
	"openai":       {Wire: WireOpenAI, Base: "https://api.openai.com/v1", KeyEnv: "OPENAI_API_KEY", Place: PlaceCloud, JSON: true, Batch: true, Vision: true, Embeddings: true, Cache: true, Note: "OpenAI's API"},
	"anthropic":    {Wire: WireAnthropic, Base: "https://api.anthropic.com", KeyEnv: "ANTHROPIC_API_KEY", Place: PlaceCloud, Batch: true, Vision: true, Cache: true, Note: "Anthropic's API"},
	"groq":         {Wire: WireOpenAI, Base: "https://api.groq.com/openai/v1", KeyEnv: "GROQ_API_KEY", Place: PlaceCloud, JSON: true, Note: "Groq's API"},
	"openrouter":   {Wire: WireOpenAI, Base: "https://openrouter.ai/api/v1", KeyEnv: "OPENROUTER_API_KEY", Place: PlaceCloud, JSON: true, Vision: true, Extra: map[string]any{"provider": map[string]any{"allow_fallbacks": false}}, Note: "OpenRouter, routed to the model's own provider"},
	"xai":          {Wire: WireOpenAI, Base: "https://api.x.ai/v1", KeyEnv: "XAI_API_KEY", Place: PlaceCloud, JSON: true, Vision: true, Note: "xAI's API (Grok)"},
	"mistral":      {Wire: WireOpenAI, Base: "https://api.mistral.ai/v1", KeyEnv: "MISTRAL_API_KEY", Place: PlaceCloud, JSON: true, Vision: true, Embeddings: true, Note: "Mistral's API"},
	"deepseek":     {Wire: WireOpenAI, Base: "https://api.deepseek.com/v1", KeyEnv: "DEEPSEEK_API_KEY", Place: PlaceCloud, JSON: true, Cache: true, Note: "DeepSeek's API"},
	"gemini":       {Wire: WireOpenAI, Base: "https://generativelanguage.googleapis.com/v1beta/openai", KeyEnv: "GEMINI_API_KEY", Place: PlaceCloud, JSON: true, Vision: true, Embeddings: true, Note: "Google's Gemini API"},
	"together":     {Wire: WireOpenAI, Base: "https://api.together.xyz/v1", KeyEnv: "TOGETHER_API_KEY", Place: PlaceCloud, JSON: true, Vision: true, Embeddings: true, Note: "Together AI's API"},
	"fireworks":    {Wire: WireOpenAI, Base: "https://api.fireworks.ai/inference/v1", KeyEnv: "FIREWORKS_API_KEY", Place: PlaceCloud, JSON: true, Vision: true, Embeddings: true, Note: "Fireworks AI's API"},
	"cerebras":     {Wire: WireOpenAI, Base: "https://api.cerebras.ai/v1", KeyEnv: "CEREBRAS_API_KEY", Place: PlaceCloud, JSON: true, Note: "Cerebras's API"},
	"azure-openai": {Wire: WireOpenAI, KeyEnv: "AZURE_OPENAI_API_KEY", AuthHeader: "api-key", APIVersion: true, Place: PlaceCloud, JSON: true, Vision: true, Embeddings: true, Note: "Azure OpenAI, in the deployment's region"},
	"ollama":       {Wire: WireOpenAI, Base: "http://127.0.0.1:11434/v1", KeyEnv: "OLLAMA_API_KEY", Keyless: true, Place: PlaceMachine, JSON: true, Vision: true, Embeddings: true, ThinkingOff: noReasoning, Note: "Ollama on this machine"},
	"llamacpp":     {Wire: WireOpenAI, Base: "http://127.0.0.1:8080/v1", Keyless: true, Place: PlaceMachine, JSON: true, Embeddings: true, Note: "llama.cpp's server on this machine"},
	"vllm":         {Wire: WireOpenAI, Base: "http://127.0.0.1:8000/v1", KeyEnv: "VLLM_API_KEY", Keyless: true, Place: PlaceMachine, JSON: true, Embeddings: true, Note: "vLLM on this machine"},
	"lmstudio":     {Wire: WireOpenAI, Base: "http://127.0.0.1:1234/v1", Keyless: true, Place: PlaceMachine, JSON: true, Embeddings: true, Note: "LM Studio on this machine"},
	// openaicompat is any other OpenAI-compatible endpoint: the configuration gives the base,
	// and where it runs is model.local.
	"openaicompat": {Wire: WireOpenAI, KeyEnv: "OPENAI_API_KEY", Place: PlaceCloud, JSON: true, Note: "an OpenAI-compatible API"},
}

func init() {
	for n, p := range all {
		p.Name = n
		all[n] = p
	}
}

// Lookup is the provider called name.
func Lookup(name string) (Provider, bool) {
	p, ok := all[name]
	return p, ok
}

// Names are the registry's providers, sorted.
func Names() []string {
	out := make([]string, 0, len(all))
	for n := range all {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// All are the registry's providers, sorted by name.
func All() []Provider {
	out := make([]Provider, 0, len(all))
	for _, n := range Names() {
		out = append(out, all[n])
	}
	return out
}

// CloudModel says an Ollama model id names a cloud model, one Ollama forwards to its own
// servers (SB-9103): a tag of cloud, or one ending -cloud, such as glm-5.2:cloud or
// gpt-oss:120b-cloud. Its prompts leave the machine even though the cell calls 127.0.0.1.
func CloudModel(id string) bool {
	_, tag, ok := strings.Cut(id, ":")
	return ok && (tag == "cloud" || strings.HasSuffix(tag, "-cloud"))
}

// OllamaCloudRegion is the region an Ollama cloud model runs in, for model.region (LAW-33).
const OllamaCloudRegion = "ollama-cloud"

// OnMachine says a provider's model runs on the cell's own machine (LAW-49 proposed): a
// machine provider's model unless it is an Ollama cloud model; openaicompat only when the
// configuration marks it local; a hosted provider never, whatever it is marked.
func OnMachine(provider, id string, markedLocal bool) bool {
	if provider == "extractive" {
		return true
	}
	p, ok := Lookup(provider)
	switch {
	case !ok:
		return false
	case provider == "ollama" && CloudModel(id):
		return false
	case p.Place == PlaceMachine:
		return true
	case provider == "openaicompat":
		return markedLocal
	}
	return false
}
