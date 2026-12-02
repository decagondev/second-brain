---
title: "sb-models(7)"
man: "7"
summary: The models a cell can use - the provider registry, keys from the environment or the vault, Ollama, thinking models, and where each model runs (W90).
---

# sb-models(7)

## NAME

sb-models — which model providers a cell can name, where their keys come from, and how thinking models and Ollama are handled

## SYNOPSIS

```json
"model": { "provider": "xai", "id": "grok-4", "key": "env:XAI_API_KEY",
           "price": { "in_per_m": 3, "out_per_m": 15 } }

"model": { "provider": "ollama", "id": "glm-5.2:cloud", "price": { "stated": true } },
"embed": { "provider": "ollama", "model": "nomic-embed-text" }
```

## DESCRIPTION

Every model call goes through the cell's one gateway (ADR-0019): it checks the budget, the region (LAW-33) and the kill switches, counts the tokens, and keeps the key out of every log and trace (LAW-07). Behind it, a cell names a provider from the registry and a model. The registry (`internal/core/providers`, SB-9101) knows each provider's request format, default address, the environment variable that usually holds its key, what it can do, and where its models run, so naming the provider is enough. `model.base` still overrides the address, for a proxy, a recorded fake or a server on another port.

Prices are never defaulted. A hosted provider needs `model.price`, or the budget can't be kept; a model on the machine costs nothing; a model off the machine that is free to call, such as an Ollama cloud model on its free tier, needs `price.stated: true` so that zero is the operator's statement, not an assumption.

### The providers

| Provider | Format | Default base | Key variable | Runs |
|---|---|---|---|---|
| `openai` | OpenAI | `https://api.openai.com/v1` | `OPENAI_API_KEY` | provider's cloud |
| `anthropic` | Anthropic | `https://api.anthropic.com` | `ANTHROPIC_API_KEY` | provider's cloud |
| `groq` | OpenAI | `https://api.groq.com/openai/v1` | `GROQ_API_KEY` | provider's cloud |
| `openrouter` | OpenAI | `https://openrouter.ai/api/v1` | `OPENROUTER_API_KEY` | provider's cloud; its own fallback routing is turned off, so a model is never swapped silently |
| `xai` | OpenAI | `https://api.x.ai/v1` | `XAI_API_KEY` | provider's cloud (Grok) |
| `mistral` | OpenAI | `https://api.mistral.ai/v1` | `MISTRAL_API_KEY` | provider's cloud |
| `deepseek` | OpenAI | `https://api.deepseek.com/v1` | `DEEPSEEK_API_KEY` | provider's cloud |
| `gemini` | OpenAI | `https://generativelanguage.googleapis.com/v1beta/openai` | `GEMINI_API_KEY` | provider's cloud |
| `together` | OpenAI | `https://api.together.xyz/v1` | `TOGETHER_API_KEY` | provider's cloud |
| `fireworks` | OpenAI | `https://api.fireworks.ai/inference/v1` | `FIREWORKS_API_KEY` | provider's cloud |
| `cerebras` | OpenAI | `https://api.cerebras.ai/v1` | `CEREBRAS_API_KEY` | provider's cloud |
| `azure-openai` | OpenAI, key in `api-key` | none: the deployment's URL, `https://RESOURCE.openai.azure.com/openai/deployments/DEPLOYMENT`, with `model.api_version` | `AZURE_OPENAI_API_KEY` | the deployment's region |
| `ollama` | OpenAI | `http://127.0.0.1:11434/v1` | none needed | this machine, or Ollama's servers for a cloud model (below) |
| `llamacpp` | OpenAI | `http://127.0.0.1:8080/v1` | none | this machine |
| `vllm` | OpenAI | `http://127.0.0.1:8000/v1` | none (`VLLM_API_KEY` if the server wants one) | this machine |
| `lmstudio` | OpenAI | `http://127.0.0.1:1234/v1` | none | this machine |
| `openaicompat` | OpenAI | none: give `model.base` | `OPENAI_API_KEY` | wherever `model.base` is; `model.local: true` says this machine |
| `extractive` | none | none | none | this machine: no model at all, it quotes its sources (development and tests) |

Bedrock and Vertex AI aren't in the registry: Gemini is reached through its OpenAI-compatible endpoint, and Bedrock through a gateway such as OpenRouter or a company's own LiteLLM, named as `openaicompat`.

`model.batch` is for a provider with OpenAI's Batch API (`openai`, or `openaicompat` that says it has one); a local model never batches.

### Keys

`model.key` says where the key is read, at every call, so a changed key is used from the next call with no restart (SB-9102):

| `model.key` | Read from |
|---|---|
| `env:NAME` | the environment variable `NAME` of the cell's processes, such as `env:XAI_API_KEY` |
| `file:/ABSOLUTE/PATH` | a file readable by its owner only (`chmod 600`), as the vault's are; one readable by others is refused |
| `vault://tenants/TENANT/PATH` | the cell's vault, this tenant only |
| left out | `vault://tenants/TENANT/model`, as before W90; for a provider on this machine, no key at all |

A key that can't be read stops the cell from starting, naming the variable or file, never its value. `sb cell check-config` (sb(1)) reports the same, and a vault key among the secrets it checks. Every key read is registered with the redactor, so no log line, trace, error, health report, inventory or support bundle can carry it (LAW-07).

### Ollama

`provider: ollama` speaks to an Ollama server through its OpenAI-compatible `/v1` endpoints for chat and embeddings, and reads Ollama's own API at start (SB-9103): `/api/tags` and `/api/show` say whether the model is pulled, its context length and abilities, its embedding size, and where it runs.

- A model that isn't pulled stops the start with `ollama pull NAME` in the message. A server that can't be reached is logged; asks give passages until it answers (sb-ask(3), When the model is down).
- **A cloud model runs off the machine.** An id tagged `cloud` or `-cloud` (such as `glm-5.2:cloud`), or one whose tag names a `remote_host`, is forwarded by Ollama to its own servers: the cell calls `127.0.0.1`, but the prompt and the passages in it leave the machine. Such a model is never `model.local`, needs a price or `price.stated: true`, and runs in the region `ollama-cloud`, so a cell with `model.region` set elsewhere refuses it (LAW-33).
- `embed.provider: ollama` with `embed.model` embeds on the machine; with no `embed.dim`, the size is Ollama's.
- On Windows with the cell in WSL, Ollama runs on Windows: start it with `OLLAMA_HOST=0.0.0.0` and give `model.base` the Windows host's address as WSL sees it (the default route), because WSL's `localhost` isn't Windows's.

### Thinking models

Models that reason before answering (GLM, DeepSeek's reasoner, o-series, Grok, Qwen3 and others) can spend their whole token budget thinking and answer nothing. The cell turns thinking off on every call unless a tier asks for an effort (SB-9104): Ollama gets `reasoning_effort: "none"`; the deep tier's `effort` (sb-cell(5), `model.deep.effort`) turns it on. Whatever reasoning a model sends anyway, as a `reasoning` or `reasoning_content` field, `<think>` tags or Anthropic thinking blocks, is dropped inside the adapter: it never reaches the composer, the citation check, an answer, a trace or a log. Its tokens are still counted in the call's cost. A reply that stopped on length having thought and answered nothing is asked once more with thinking off and twice the budget.

### Each tier its own provider

The small, deep and vision tiers and every fallback may name their own `provider`, `base`, `key`, `region` and `api_version` (SB-9105). Left out, a tier is the main model's provider, base and key with its own id and price, as before W90. So a cell can ask Ollama's cloud GLM for answers, send short plain asks to Llama on the machine, and keep a deep model at Anthropic:

```json
"model": { "provider": "ollama", "id": "glm-5.2:cloud", "price": { "stated": true },
  "small": { "provider": "ollama", "id": "llama3.1:8b" },
  "deep":  { "provider": "anthropic", "id": "claude-opus-5-5", "price": { "in_per_m": 15, "out_per_m": 75 } } }
```

Each tier is priced in the budget, checked against `model.region` and gated on its own. Every answer's How (`GET /v1/traces/ID/how`) names the provider and model of each call it made (`models`).

### Failing over across providers

`model.fallback` is a list tried in order (SB-9106). When the main model fails, is rate limited, busy, times out or isn't gated, the call goes to the first fallback that is gated and inside `model.region` and under the budget; when that one fails, to the next. A refusal, a policy denial or a failed citation check is never retried elsewhere: another model wouldn't make it right. Each move is named on the answer's How (`failed_over`: `unavailable`, `rate limited`, `busy`, `timeout`, `not gated`) and counted on health (`model.failovers`, one for each hop). With no gated model left, the ask shows passages.

### The gate

No model answers until it has passed this cell's gate (LAW-49 proposed; SB-9107). `sb model gate --config FILE` (sb(1)) runs the core suites, permission, citation, injection, refusal, regression, space leaks and red-team, on each model the configuration names, through the local eval cell, and writes `state/evals/gates/PROVIDER/MODEL.json`: provider, model, release, passed, when, the suites and how many cases ran and failed. Nothing else: no question, answer or key. The cell reads it at every call, so a gate run while the cell runs counts from the next call. A model with no pass for the release the cell runs is unavailable: its calls fall back, or the ask shows passages, and health's `model.ungated` names it with the fix. The extractive model is gated by every release's own evals (`make evals`). The deep and vision tiers, the reranker and the transcriber keep their own gates from the evals job.

`sb model check --config FILE` checks each model before you rely on it: where it runs, its key, whether it's there, a short and a JSON answer, its context, whether it thinks, its speed, price, region and gate.

### Run it on your machine

`make local` runs the whole system on one machine against a real model, by default Ollama's `glm-5.2:cloud` with `nomic-embed-text` on the machine, with a made-up company to ask about (SB-9201 to SB-9207). `docs/runbooks/local.md` is the playbook, from install to reset; CI runs every command it marks. In short:

- `sb local doctor` checks the machine first and names the fix for anything that would break (sb(1)).
- The company is `examples/local`: operations with a night-shift team, support and finance, thirty-two documents whose readers are in their folders' `.acl` files, six people and starter questions. `sb local seed` provisions the people over SCIM; the development IdP's picker at `/dev/pick` (loopback only, no passwords) signs in as any of them.
- The model is gated the first time (`SB_LOCAL_GATE=later` skips it; answers then give passages).
- `SB_LOCAL_PROVIDER`, `SB_LOCAL_MODEL` and the provider's key variable pick any other provider; `SB_LOCAL_PRICE=IN,OUT` its price.
- `make local OFFLINE=1` sets `model.region: this-machine`: only models on the machine (`llama3.1:8b` by default), a cloud model or hosted provider refused before the cell starts, and the web says "Offline: nothing leaves this machine" (`GET /v1/notice` carries `offline: true`).
- `make local-web` runs the web UI on Vite with hot reload against the local cell; `SB_MODEL_PROVIDER=ollama make selfhost` is the same model in containers (sb-selfhost(7)).

### A model for each job

`model.routes` sends each kind of work to the main or the small tier (SB-9301): `ask`, `research`, `brief` (drafts a steward reviews), `routine`, `rhythm` and `consultation`, the features the AI usage page counts (sb-admin(3)). Since each tier can be its own provider (above), any model can serve any of them. A space's routing policy (`frontier`, `economy`) comes first; a route to the small tier while the small model isn't gated falls back to the usual rules, which use main. Every answer's trace names its feature, and `GET /v1/admin/models` lists each route and the tier that serves it now.

### Comparing models on your own questions

`sb model compare --config FILE A B` runs the gate's suites on two models, each a route of the configuration or `PROVIDER/MODEL` (SB-9302), and prints them side by side: cases, failures by suite and case id, whether each passes the gate, and how long each took. The report is kept under `state/models/compare/` with counts and case ids only, never a question's answer.

### Where each model's data goes

Every model is shown with where it runs, from the registry and the configuration: this machine; Ollama's servers for an Ollama cloud model; or the provider's API and region (SB-9303). A model off the machine is never shown as on it (LAW-49). `model.data` (and each tier's and fallback's `data`) is what the provider says it keeps or trains on from API traffic, in the operator's words once they have checked the provider's terms; left out, it reads "not stated", and a model on the machine "stays on this machine". It is on the inventory (`GET /v1/admin/inventory`, each model's `where` and `data`), the model settings screen and each answer's How (`places`).

### Watching providers

Health's `model.providers` shows, for each provider, its calls, errors, rate limits, p50 and p95 call time over its last 200 calls, when it last answered, and what it cost this month against its cap (SB-9304). `GET /v1/admin/costs/providers` is the month's spend by provider, kept in `state/models/spend-MONTH.json` across restarts. `model.providers.NAME.cap_usd` caps a provider's month: once reached, its calls are unavailable until the month ends, so the next fallback answers (or the ask shows passages), and the operator gets a `provider_cap` alert once.

### Keys and rate limits

A key from a file or the vault is read at every call, so a new one is used from the next call with no restart; a key from the environment is read from the cell's processes, which must be restarted to see a new one (SB-9305). A provider refusing a key (401 or 403) gets one more try with the key read again, so a rotation mid-call doesn't fail the ask. `sb model rotate --config FILE --route R` reads the key now, checks it with one call, and prints its source and age; the model settings screen shows the same, never the key. A rate limit that says how long to wait (`Retry-After`, or OpenAI's `x-ratelimit-reset-*`, at most a minute) is waited for, within the ask's deadline.

### The model settings screen

The admin console's Models section (`web/src/Models.tsx`; SB-9306) lists every route's provider, model, where it runs, its data note, gate, key source and age, and price, and each provider's health and spend this month. **Check** asks the route's model now, as `sb model check` does. **Propose another model** takes a route, a provider and a model, never a key, and answers with the configuration line to change and the commands that gate and check it (`POST /v1/admin/models/proposals`, kept under `state/models/proposals/` and audited); the cell runs a new model only once its gate passed (LAW-49).

## FIELDS

See sb-cell(5) for every `model.*` and `embed.*` field.

## LAWS

[LAW-07](sb-laws.7.md#law-07): no key in a log, trace or report. [LAW-14](sb-laws.7.md#law-14): only the answer is cited and checked, never a model's reasoning. [LAW-33](sb-laws.7.md#law-33): a model off the machine is checked against `model.region`.

## EXAMPLES

xAI's Grok with the key in the environment:

```json
"model": { "provider": "xai", "id": "grok-4", "key": "env:XAI_API_KEY", "price": { "in_per_m": 3, "out_per_m": 15 } }
```

Ollama's cloud GLM through the local Ollama, with a local embedder:

```json
"model": { "provider": "ollama", "id": "glm-5.2:cloud", "price": { "stated": true } },
"embed": { "provider": "ollama", "model": "nomic-embed-text" }
```

Fully on the machine:

```json
"model": { "provider": "ollama", "id": "llama3.1:8b" }
```

## SEE ALSO

[sb-cell(5)](sb-cell.5.md), [sb-runtime(7)](sb-runtime.7.md), [sb-evals(7)](sb-evals.7.md), [sb-observability(7)](sb-observability.7.md)
