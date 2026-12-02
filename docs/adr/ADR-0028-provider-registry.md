---
title: "ADR-0028: Model providers come from one registry in the cell, spoken to with the standard library, keys read at call time from the environment, a file or the vault"
summary: "Any model provider is named in a cell's configuration and found in one registry (format, default base, key variable, capabilities, where it runs), behind the existing gateway (ADR-0019). Ollama is a provider, its cloud models known to run off the machine; thinking is off unless a tier asks; no proxy service and no new Go module."
---

# ADR-0028: Model providers come from one registry in the cell, spoken to with the standard library, keys read at call time from the environment, a file or the vault

| Status | Date | Deciders |
|---|---|---|
| Accepted (plan, W90) | 2026-12-02 | Platform lead (the user) |

## Context

The user asked for any model provider (local models through Ollama, Anthropic, OpenAI, Groq, xAI's Grok, OpenRouter and the like) configured by key or environment, and for the whole system to run on his machine through the local Ollama ([34-any-model-local.md](../34-any-model-local.md)). The gateway of ADR-0019 already puts every call behind one place that checks the budget, the region and the kill switches. Behind it were four adapters and one hand-typed `openaicompat`, a key only from the vault, nothing that knew Ollama, and no handling of thinking models: `glm-5.2:cloud` through Ollama answered empty unless thinking was turned off.

## Decision

- **One registry in the cell** (`internal/core/providers`): per provider its request format (OpenAI's or Anthropic's), default base, usual key variable, the header the key goes in, capabilities (JSON, batches, vision, embeddings, prompt caching), the body fields that turn thinking off, and where its models run. Sixteen at first, plus `openaicompat` for anything else. Naming a provider is enough; `model.base` still overrides.
- **Standard library only.** Every provider in the registry speaks one of the two formats the existing adapters speak; Azure's `api-key` header and `api-version` query are fields of the OpenAI adapter. No SDK, no new Go module (ADR-0017's allow-list doesn't change).
- **No proxy service.** The registry is code the cell runs; a company that runs LiteLLM or another gateway names it as `openaicompat`.
- **Keys at call time** from `env:NAME`, `file:PATH` (owner-only) or the vault, the vault being the default. A key that can't be read stops the start by name; every key read is registered with the redactor (LAW-07).
- **Ollama is a provider.** Chat and embeddings through its `/v1` endpoints; its own `/api/tags` and `/api/show` read at start for whether a model is pulled, its size and abilities, and whether Ollama forwards it to its own servers. A cloud model is never local, needs a stated price and runs in the region `ollama-cloud`.
- **Thinking off unless a tier asks,** and whatever reasoning a model sends dropped inside the adapter, before the composer and the citation check.
- **Prices are never defaulted.** A hosted model needs a price, or an operator's statement that it costs nothing.

## Alternatives rejected

- **LiteLLM or another proxy as a service of the cell.** A new service to run, patch and trust with every key, when the cell already has a gateway.
- **Provider SDKs.** New modules for formats two adapters already speak.
- **Bedrock and Vertex AI natively.** Request signing and their own formats for two providers reachable through Gemini's OpenAI endpoint or a gateway; left for a later ADR if a company needs them.
- **Treating an Ollama cloud model as local** because it is called at `127.0.0.1`. Its prompts leave the machine; offline mode and `model.region` must see that.
