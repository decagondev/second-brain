---
title: Any Model, One Gateway; Run It on Your Machine; Choose and Watch Models
summary: Concept for W90 to W92 (accepted 2026-12-02). Twenty features. First any model provider behind the one gateway the cell already has (one list of providers with their defaults, keys from the environment or the vault, Ollama as a provider, thinking models handled, each tier from its own provider, failover across providers, and every model checked and gated before it serves, LAW-49 proposed). Then the whole system on one machine (make local, a doctor, a company to try it on, a runbook that CI runs, fully offline, a web dev loop, and the same defaults in containers), defaulting to Ollama with glm-5.2:cloud and nomic-embed-text. Then choosing and watching models (a model for each job, comparing models on the company's own questions, where each model's data goes, providers' health and spend, keys rotated without a restart, and a model settings screen). No new service, store or Go module.
---

# Any model, one gateway; run it on your machine; choose and watch models

| Version | Date | Owner | Status | Related |
|---|---|---|---|---|
| 0.2 | 2026-12-02 | Platform lead | Accepted by the user 2026-12-02, with every recommended decision | [Principles](01-principles.md) · [ADR-0019](adr/ADR-0019-provider-neutral-model-gateway.md) · [09-team-knowledge.md](09-team-knowledge.md) · [23-place-carry-reach.md](23-place-carry-reach.md) · [33-customers-money-workforce.md](33-customers-money-workforce.md) · [PRD waves](03-prd.md#waves) |

## Summary

W86 to W89 are built and pushed (`b8f2a238`, `7a3839e8`, `8c09b29f`, `77775d74`; site `e86acf4a`). Customers are served from cleared knowledge, the staff runs the money without ever moving it, people and agents are one workforce, and W89 made the platform solid again.

The user asked for two things this round: a pluggable model-provider layer covering local models through Ollama, Anthropic, OpenAI, Groq, xAI Grok, OpenRouter and the like, configured by key or environment; and the whole system running on his own machine, defaulting to Ollama with `glm-5.2:cloud`, with a runbook to bring it up.

### What already exists

The cell already has one model gateway (ADR-0019, `internal/core/gateway`) and adapters behind it in `internal/adapters/model`: `openaicompat` (any OpenAI-compatible endpoint, with OpenAI's Batch API), `anthropic` (with batches), `groq` and `openrouter` (both thin wrappers over `openaicompat`), and `extractive` (no model at all). sb-cell(5) `model:` picks one `provider` with a `base`, an `id` and a price; the small, deep and vision tiers must use the same provider, base and key; a fallback model is gated (SB-5601); `model.region` keeps every call in a region (LAW-33); `model.local` marks an OpenAI-compatible server on the box as free and keyless. The key is always read from the vault (`vault://tenants/TENANT/model`). `make cell` (SB-1508) runs a whole cell in WSL against local Postgres with the extractive model, and `make selfhost-model` (SB-1710) runs llama.cpp in Docker Desktop.

So the abstraction exists, but it falls short of what the user asked for in six ways:

1. **Each provider beyond the four is hand-configured.** xAI, Mistral, DeepSeek, Gemini, Together, Fireworks, Cerebras, Azure OpenAI, vLLM and LM Studio all work today only as `openaicompat` with a base URL typed by hand, and the cell knows nothing of what each can do (JSON mode, batches, vision, embeddings, prompt caching, reasoning).
2. **Keys only come from the vault.** There's no way to point the cell at `XAI_API_KEY` in the environment, which is how every local tool works.
3. **Ollama isn't a provider.** It works through `openaicompat`, but nothing knows whether a model is pulled, how long its context is, or that a `:cloud` model runs on Ollama's servers rather than this machine.
4. **Thinking models break answers.** Checked 2026-12-02 on this machine: `glm-5.2:cloud` through Ollama's OpenAI endpoint spends its whole token budget in a `reasoning` field and returns empty `content`; with `reasoning_effort: "none"` it answers "ok" at once. The `openaicompat` adapter sends `reasoning_effort` only for the deep tier and never reads `reasoning`.
5. **Every tier must share one provider.** A main model on Ollama's cloud, a small model on the machine and a deep model at Anthropic can't be configured together.
6. **There's no one command for the whole system on one machine** with a real model, a company's worth of documents to ask about, and a runbook that's kept true.

### What's on this machine (checked 2026-12-02)

- Ollama 0.40.17 on Windows, listening on `0.0.0.0:11434` (`OLLAMA_HOST` is set for the user), so WSL reaches it at the Windows host's address (`172.20.128.1` today, the default route in WSL); `localhost` from WSL doesn't reach it, because WSL runs with NAT networking.
- `glm-5.2:cloud` is listed (a 756B GLM model, 1M context, thinking on by default with levels `high` and `max`, tools). It's a **cloud model**: Ollama forwards each request to ollama.com, so prompts and the passages in them leave the machine. It answers through `POST /v1/chat/completions`.
- `nomic-embed-text` (274 MB) is pulled and answers `POST /v1/embeddings` on the machine; `llama3.1:8b` and `gemma2:9b` are pulled for offline use.

Three feature waves, twenty tickets: **W90 Any Model, One Gateway**, then **W91 Run It on Your Machine**, then **W92 Choose and Watch Models**.

## What others do, December 2026

| Product | What it does that matters here |
|---|---|
| **LiteLLM** | One OpenAI-shaped interface over a hundred providers, keys from the environment, fallbacks between providers, and spend and limits per provider and per key. |
| **OpenRouter** | One key for many providers' models, with provider routing and fallbacks, and a per-model statement of where data goes. |
| **Ollama** | Local models pulled by name, an OpenAI-compatible endpoint, and cloud models (`:cloud`) behind the same API for models too big for the machine. |
| **Open WebUI, AnythingLLM, LM Studio** | A whole local AI stack in one command against Ollama, with the model picked per chat and offline use as a first-class mode. |
| **Vercel AI SDK, Portkey** | A provider registry with each model's capabilities, reasoning handled the same way across providers, and per-provider latency, errors and cost on one screen. |

**What they agree on:** name a provider and a model and let the defaults do the rest; take keys from the environment; treat thinking output as separate from the answer; mix providers per job and fall back between them; and make running it locally one command.

**Where we differ, on purpose:**

- **No model serves until it passed this cell's gate** (LAW-49 proposed). Every provider and model pair, on every route, runs the gate suites (citation, permission, injection, refusal) on this cell before it answers anyone; a model that hasn't is skipped, and with no gated model the cell answers with passages only (SB-5602).
- **A model off the machine is never treated as local.** `glm-5.2:cloud` is free to call and served through `127.0.0.1`, but its prompts go to ollama.com: it's priced, region-checked and shown as off the machine, and offline mode refuses it.
- **Thinking stays out of the answer.** Reasoning text is dropped before the composer and never shown, kept, logged or cited, so the citation check (LAW-14) only ever sees the answer.
- **No proxy service.** The registry is code in the cell on the standard library, not LiteLLM or a gateway service the cell must run.

## Keeping it small

Rules 1 to 33 from earlier waves still apply. One more:

34. **A model serves only what it passed, and off the machine is never local** (LAW-49 proposed). A provider and model pair answers on a route only after passing this cell's gate for that route, recorded under `state/evals/gates/`. A model whose probe says it runs anywhere but this machine (a hosted API, an Ollama `:cloud` model) is never priced at zero without an operator's statement, never shown as offline, and is checked against `model.region` like any other.

No new service the cell must run, no new store, and no new third-party Go module: every provider is spoken to with the standard library (ADR-0028 proposed). Keys stay out of configuration files, traces, logs, health, inventory and support bundles (LAW-07).

## The twenty features

| # | Ticket | Wave | Feature | For | What it does | Seen in |
|---|---|---|---|---|---|---|
| 1 | SB-9101 | W90 | One list of providers | Operator | Name a provider and a model, and the base URL, key name, capabilities and data note come from one registry: OpenAI, Anthropic, Groq, OpenRouter, xAI, Mistral, DeepSeek, Gemini, Together, Fireworks, Cerebras, Azure OpenAI, Ollama, llama.cpp, vLLM and LM Studio | LiteLLM, AI SDK |
| 2 | SB-9102 | W90 | Keys from the environment | Operator | A key from `env:NAME`, `file:PATH` or the vault, each provider defaulting to its usual variable, read at call time and never written anywhere | LiteLLM |
| 3 | SB-9103 | W90 | Ollama as a provider | Operator | Ollama spoken to directly: whether a model is pulled, its context and abilities, embeddings, and `:cloud` models known to run off the machine | Ollama |
| 4 | SB-9104 | W90 | Thinking models handled | Everyone | Thinking off unless a route asks for it, reasoning text dropped before the answer and never kept, and an answer lost to thinking retried once | AI SDK |
| 5 | SB-9105 | W90 | Each tier its own provider | Operator | The small, deep, vision, embedding, rerank and fallback models may each name their own provider and key, each region-checked and priced | OpenRouter |
| 6 | SB-9106 | W90 | Fail over across providers | Operator, everyone | An ordered list of gated fallbacks across providers, tried on outage, overload or rate limit, never on a refusal or failed cite | LiteLLM, OpenRouter |
| 7 | SB-9107 | W90 | Check a model before you use it | Operator | `sb model check` and `sb model gate`: reachable, key, model, JSON, context, speed, price, region, and the gate recorded (LAW-49 proposed) | Portkey |
| 8 | SB-9201 | W91 | One command on your machine | Developer, evaluator | `make local` brings up the whole system in WSL, Linux or macOS against Ollama with `glm-5.2:cloud` and `nomic-embed-text` by default, finding Ollama wherever it runs | Open WebUI |
| 9 | SB-9202 | W91 | A doctor for the local stack | Developer | `sb local doctor` checks Ollama's address and binding, models, Postgres, pgvector, ports and tools, each failure with its fix | AnythingLLM |
| 10 | SB-9203 | W91 | A company to try it on | Evaluator | A seeded synthetic company: a department tree, forty documents, people, agents and starter questions, so the first question has something to answer from | Demo workspaces |
| 11 | SB-9204 | W91 | The local runbook, run by CI | Developer | `docs/runbooks/local.md` from install to reset, every command in it run in order by CI so it can't go stale | Docs as tests |
| 12 | SB-9205 | W91 | Fully offline | Evaluator, privacy-minded | `OFFLINE=1`: only models on this machine, every remote call refused, a banner saying nothing leaves | LM Studio |
| 13 | SB-9206 | W91 | Change the web, see it | Developer | The web UI on Vite with hot reload against the local cell, and a sign-in picker for the seeded people on loopback only | Dev loops |
| 14 | SB-9207 | W91 | The same stack in containers | Operator | `make selfhost` with Ollama on the host as its model, the same defaults and seed as `make local` | Docker Desktop |
| 15 | SB-9301 | W92 | A model for each job | Operator | Ask, research, drafts, ingest context, translation, tables and consultations each routed to a tier or a named model, each gated | LiteLLM routing |
| 16 | SB-9302 | W92 | Compare models on your own questions | Operator, decider | `sb model compare A B`: the gate suites and the cell's own questions side by side, with cites, time and cost | Eval harnesses |
| 17 | SB-9303 | W92 | Where each model's data goes | Admin, everyone | On this machine, the provider's cloud and region, and what the provider says it keeps, on the inventory, the AI usage page and each answer's How | OpenRouter |
| 18 | SB-9304 | W92 | Providers' health and spend | Operator | Latency, errors, rate limits and failovers per provider on health, spend per provider, and a monthly cap per provider | Portkey |
| 19 | SB-9305 | W92 | Rotate a key without a restart | Operator | Keys re-read on a 401 or `sb model rotate`, key age shown, and providers' rate-limit headers obeyed | LiteLLM |
| 20 | SB-9306 | W92 | The model settings screen | Admin | Every route's model, gate, region, data note, health and spend on one screen; a change proposed, gated and applied, never a key typed in | Open WebUI |

## W90 Any model, one gateway (epic E91, SB-9101 to SB-9107)

The goal is that any model provider works behind the one gateway the cell already has by naming it, with keys from the environment or the vault, Ollama and thinking models handled, each tier from its own provider, failover across providers, and no model serving until it has passed this cell's gate.

### S90.1 Providers

**SB-9101 One list of providers.** `internal/core/providers` holds one registry entry per provider: its wire (`openaicompat`, `anthropic` or `ollama`), default base URL, the usual key variable, capabilities (JSON mode, the Batch API, vision, embeddings, prompt caching, how it takes a reasoning effort, tools) and a data note (on this machine or the provider's cloud). The first entries: `openai`, `anthropic`, `groq`, `openrouter`, `xai`, `mistral`, `deepseek`, `gemini` (its OpenAI-compatible endpoint), `together`, `fireworks`, `cerebras`, `azure-openai` (a deployment URL and an `api_version`), `ollama`, `llamacpp`, `vllm` and `lmstudio`. sb-cell(5) `model.provider: xai` with `model.id: grok-4` is enough; `base` defaults from the registry and may still be set. `openaicompat` stays for anything else. The `groq` and `openrouter` packages become registry entries over `openaicompat`; `model.batch` and `model.local` are read from the registry unless set. Prices are never defaulted: a hosted provider still needs `model.price` (rule 7).
*Laws:* LAW-07, LAW-09, LAW-33. *Acceptance:* a configuration naming each registry provider with only an id and a price validates and calls the documented base; each passes `internal/adapters/model/contract_test.go` against its recorded fake. Every configuration in `examples/` and `tenants/` validates unchanged. An unknown provider names the registry's list.

**SB-9102 Keys from the environment.** sb-cell(5) `model.key` (and each tier's) takes `env:NAME`, `file:PATH` or `vault://…`. A hosted provider defaults to `vault://tenants/TENANT/model` as today, and under `make local` to the registry's variable (`OPENAI_API_KEY`, `ANTHROPIC_API_KEY`, `GROQ_API_KEY`, `XAI_API_KEY`, `OPENROUTER_API_KEY`, `MISTRAL_API_KEY`, `DEEPSEEK_API_KEY`, `GEMINI_API_KEY`, …). Keys are read at call time, held in no struct that's logged, added to the redactor (`obs.Redactor`), and never in a trace, health, the inventory, the support bundle (`install.sh --support`) or `sb cell check-config`, which says only `set` or `missing` and the variable's name. A `file:` key must be readable by its owner only, as the vault's are.
*Laws:* LAW-07, LAW-09. *Acceptance:* with `XAI_API_KEY` set, calls carry it; unset, `sb cell check-config` names `XAI_API_KEY` as missing and the cell refuses to start. A law test greps every trace, log line, health body, inventory and support bundle from the fixture run and finds no key.

**SB-9103 Ollama as a provider.** `provider: ollama` (base `http://127.0.0.1:11434` by default) chats and embeds through Ollama's OpenAI-compatible `/v1` endpoints and reads its own API to probe: `/api/tags` (is the model pulled?), `/api/show` (context length, capabilities such as thinking, vision and embedding, and whether the model is remote) and `/api/version`. A model whose `/api/show` names a remote host, or whose tag ends in `cloud`, is off the machine: never `local`, priced only by an operator's statement (`price: {in_per_m: 0, out_per_m: 0, stated: true}`), and checked against `model.region` with the region `ollama-cloud`. `embed.provider: ollama` takes its dimension from `/api/show`. A missing model fails with `ollama pull NAME` in the message. `keep_alive` is optional.
*Laws:* LAW-07, LAW-33, LAW-49 (proposed). *Acceptance:* against a recorded Ollama fake, `llama3.1:8b` is local and free, `glm-5.2:cloud` is off the machine and refused under `model.region: eu`, `nomic-embed-text` embeds at 768 dimensions, and a model that isn't pulled names the pull command.

**SB-9104 Thinking models handled.** Every adapter turns thinking off unless the route asks for it: `reasoning_effort: "none"` on OpenAI-compatible providers that take it, Ollama's `think: false` and Anthropic's request with no thinking block; the deep tier's `effort` (SB-5704) turns it on. Reasoning output in any form (a `reasoning` or `reasoning_content` field, `<think>` blocks, Anthropic thinking blocks) is dropped in the adapter before the composer, so it's never shown, kept in a trace, logged, cited or citation-checked. Its tokens are counted in the call's cost. An empty answer that stopped on length after reasoning is retried once with thinking off and twice the budget, then fails as today.
*Laws:* LAW-07, LAW-14, LAW-34. *Acceptance:* recorded fakes of `glm-5.2:cloud` (a `reasoning` field), a DeepSeek reasoner (`reasoning_content`), a model emitting `<think>` and Anthropic with thinking each give an answer with no reasoning text in it, the trace or the logs; the fixture that spends its budget thinking is retried and answers.

### S90.2 Mix and fail over

**SB-9105 Each tier its own provider.** `model.small`, `model.deep`, `model.vision`, `model.fallback`, `embed` and `model.rerank` may each name a `provider`, `base`, `key` and price; left out, they inherit the main model's as today. Each is region-checked (LAW-33), priced in the budget (SB-4405) and gated on its own; the trace names the provider of every call (`Trace.Provider`). The fixture: main `glm-5.2:cloud` on Ollama, small `llama3.1:8b` on the machine, embeddings `nomic-embed-text`, deep at Anthropic.
*Laws:* LAW-09, LAW-33, LAW-49 (proposed). *Acceptance:* that configuration validates and each route reaches its own fake (calls counted per fake). With `model.region: eu`, a tier at a provider outside it fails validation naming the tier.

**SB-9106 Fail over across providers.** `model.fallback` becomes an ordered list of provider and model pairs (the single form still reads). Each must have passed the gate (`state/evals/gates/`), be inside `model.region` and be under its budget. The gateway tries the next on `ErrBusy` (SB-5703), a 5xx, a timeout or a rate limit, never on a refusal, a policy denial or a failed citation check. Each switch is in the trace (`Trace.FailedOver` with the reason) and on health (`model.failovers`). With every entry down, the answer is passages only (SB-5602).
*Laws:* LAW-14, LAW-33, LAW-49 (proposed). *Acceptance:* the main fake returning 503 is answered by the second entry with the reason traced; an ungated entry is skipped; a citation failure isn't retried elsewhere; with all down, passages only with `notice: model_unavailable`.

**SB-9107 Check a model before you use it.** `sb model check [--provider P --id M]` reports, for the configured routes or the one named: reachable, key accepted, model present, JSON mode, context length, tokens per second on a fixed prompt, whether thinking is on, price known, region and data note. `sb model gate [--route R]` runs the gate suites (citation, permission, injection, refusal and the agent suites the route serves) against it and records the result under `state/evals/gates/PROVIDER/MODEL.json` with the suite versions. The cell reads that at start and on every config change: a route whose model has no current pass falls back to its next gated model, else passages only, with a health notice and the fix (`sb model gate`). LAW-49 proposed, with a law test over every route and provider.
*Laws:* LAW-14, LAW-17, LAW-49 (proposed). *Acceptance:* `sb model check` against the fakes prints every item; the misattributing fake fails `sb model gate` on the citation suite; a cell started with an ungated main model answers with passages only and health names `sb model gate`.

## W91 Run it on your machine (epic E92, SB-9201 to SB-9207)

The goal is that the whole system runs on one machine in one command, with a real model by default (Ollama with `glm-5.2:cloud` and `nomic-embed-text`), a company's worth of documents to ask about, a doctor for what goes wrong, a runbook that CI keeps true, and a fully offline mode.

### S91.1 One command

**SB-9201 One command on your machine.** `make local` (in WSL on Windows, or on Linux or macOS) builds the services and the web UI, makes the Postgres database with pgvector (as `make cell` does, SB-1508), writes a configuration under `~/.sb-local` with `model.provider: ollama`, `model.id: glm-5.2:cloud` (thinking off), `embed: {provider: ollama, model: nomic-embed-text}` and the small tier on the main model, runs `sb model gate` the first time, seeds the company (SB-9203), and starts the development IdP, `sb-api`, `sb-ingest` and `sb-jobs`. It finds Ollama at `127.0.0.1:11434`, else at the Windows host from WSL's default route, else at `host.docker.internal`, or at `SB_OLLAMA`. It prints the URL, the people to sign in as, and that `glm-5.2:cloud` runs off the machine. `SB_LOCAL_PROVIDER`, `SB_LOCAL_MODEL` and the provider's key variable pick anything else in the registry. `make local-stop` stops it; `make local-reset` removes `~/.sb-local` and the database.
*Laws:* LAW-07, LAW-09, LAW-49 (proposed). *Acceptance:* on a WSL with Windows Ollama, `make local` reaches `ready` and the seeded "how do we handle a late shipment?" answers with a cite; a second run changes nothing; `SB_LOCAL_PROVIDER=anthropic` without `ANTHROPIC_API_KEY` stops before starting with the variable named.

**SB-9202 A doctor for the local stack.** `sb local doctor` (run first by `make local`) checks: WSL or not, and its networking mode; Ollama reachable at the chosen address; on WSL with NAT, that Ollama listens beyond loopback (`OLLAMA_HOST=0.0.0.0`) and the Windows firewall lets WSL in; the model and the embedder are pulled; the model answers a fixed question with thinking off; the Postgres socket, pgvector, free ports, Go 1.24, Node 22 and disk. Each failure prints one fix line naming `docs/runbooks/local.md#…`, held by a test like SB-2605's.
*Laws:* LAW-07. *Acceptance:* each failure fixture (Ollama on loopback only, model not pulled, no pgvector, port taken) prints its fix with an anchor that exists in the runbook.

**SB-9203 A company to try it on.** `make local-seed` (run by `make local`) loads `examples/local/`: the synthetic `acme-logistics` with a company, operations, support and finance tree, about forty documents through the folder connector (policies, runbooks, a glossary, decisions, cleared help articles, a meeting transcript), people in the development IdP (an admin, a steward per space, a holder, a new joiner), a few agents hired from the catalogue, and starter questions. No real names (the Don'ts). Seeding twice changes nothing.
*Laws:* LAW-01, LAW-02, LAW-14. *Acceptance:* after seeding, the start page lists the spaces, and ten seeded questions pass the citation suite on the extractive model; the support steward can't see finance's documents (a permission eval case).

**SB-9204 The local runbook, run by CI.** `docs/runbooks/local.md`: what you need (WSL 2, Go 1.24, Postgres 17 with pgvector, Node 22, Ollama), bring it up, sign in, the first question, switch provider (each registry entry with its key variable), go offline, use containers instead, stop, reset, and one section per doctor fix. `tools/check/runbook_run.py` reads its fenced blocks marked `run` and runs them in order in CI against the extractive model and the recorded Ollama fake, so a renamed target or a changed flag fails the build.
*Laws:* none new. *Acceptance:* CI runs every `run` block; renaming `make local-seed` fails the check with the runbook line.

### S91.2 Your way

**SB-9205 Fully offline.** `make local OFFLINE=1` (or `local.offline: true`) uses only models whose probe says they run on this machine (`llama3.1:8b` by default, `gemma2:9b` or any pulled model), sets `model.region: this-machine` so LAW-33 refuses every remote call (`:cloud` models and fallbacks included), keeps connectors to the folder connector, and runs the gate first: a model that fails it leaves the cell on passages only with a notice. The web shows "Offline: nothing leaves this machine".
*Laws:* LAW-33, LAW-49 (proposed). *Acceptance:* offline with `glm-5.2:cloud` named fails validation; a run through a deny-all dialer makes no connection beyond loopback and the Ollama host; the banner shows.

**SB-9206 Change the web, see it.** `make local-web` runs the web UI on Vite with hot reload, proxied to the local `sb-api`, and the development IdP shows a picker of the seeded people. The picker exists only on the development IdP and refuses any request not from loopback.
*Laws:* LAW-09. *Acceptance:* editing a component reloads the page; the picker answers 404 on a non-development IdP and 403 from a non-loopback address.

**SB-9207 The same stack in containers.** `make selfhost` takes `SB_MODEL_PROVIDER=ollama` and reaches Ollama on the host at `host.docker.internal`, with the same defaults and seed as `make local`, so the local and box paths agree. The `model` profile (llama.cpp, SB-1710) stays for boxes with no Ollama.
*Laws:* LAW-07, LAW-33. *Acceptance:* `make selfhost-smoke` passes with the Ollama provider on Docker Desktop.

## W92 Choose and watch models (epic E93, SB-9301 to SB-9306)

The goal is that an operator picks the right model for each job on the company's own evidence, sees where each model's data goes, watches every provider's health and spend, rotates keys without a restart, and changes models from one screen without typing a key into it.

### S92.1 Choose

**SB-9301 A model for each job.** sb-cell(5) `model.routes` maps `ask`, `research`, `drafts`, `ingest_context`, `translation`, `tables` and `consult` to a tier or a named provider and model. Each route is gated on its own (LAW-49 proposed) and falls back to the main model with a health notice when it isn't. The trace names the route (`Trace.Route`); `GET /v1/admin/models` lists each route's model, gate and provider.
*Laws:* LAW-09, LAW-33, LAW-49 (proposed). *Acceptance:* the fixture routes research to the deep provider and translation to the small one, each reaching its fake; an ungated route uses the main model and health says so.

**SB-9302 Compare models on your own questions.** `sb model compare A B` runs the gate suites, the cell's recall cases (SB-6306) and the eval cases its stewards kept (SB-4401) against two models side by side: pass rates, citation failures, p50 and p95 time, tokens spent thinking and cost per answer. The report is kept under `state/models/compare/` with no answer text, only counts and case ids. It builds on `sb retrieval compare` (SB-6307).
*Laws:* LAW-14, LAW-44. *Acceptance:* comparing the extractive model with the misattributing fake shows the citation failures by case id and no answer text in the report.

**SB-9303 Where each model's data goes.** Each route's model is labelled from the registry and its probe: on this machine, or the provider's cloud with its region, and what the provider says it keeps or trains on from API traffic, a field the operator confirms (never assumed by us). It's shown on the inventory (SB-5007), the AI usage page (SB-5001) and each answer's How (SB-4606). A model off the machine is never labelled local (LAW-49 proposed).
*Laws:* LAW-33, LAW-49 (proposed). *Acceptance:* the inventory lists `glm-5.2:cloud` as "Ollama cloud: off this machine" and `llama3.1:8b` as "this machine"; an unconfirmed retention field reads "not stated".

### S92.2 Watch

**SB-9304 Providers' health and spend.** Health `model.providers` shows, per provider, p50 and p95 latency, errors, rate limits, failovers and the last success; `GET /v1/admin/costs/providers` gives spend per provider; `model.providers.NAME.cap_usd` is a monthly cap that, when reached, stops calls to that provider (the next fallback answers) and tells the operator.
*Laws:* LAW-15, LAW-49 (proposed). *Acceptance:* five 429s from a fake show on health; a reached cap moves calls to the second provider and sends the operator a notice.

**SB-9305 Rotate a key without a restart.** A 401 re-reads the key once before failing; `sb model rotate --provider P` re-reads it at once; `env:` keys re-read on `SIGHUP`. A rotated-out key that still answers is reported (it should have been revoked). The key's age, never the key, is on health. Providers' `retry-after` and `x-ratelimit-*` headers are obeyed with backoff.
*Laws:* LAW-07. *Acceptance:* rotating mid-run, the next call carries the new key with no restart; a 429 with `retry-after: 2` waits two seconds on the fake clock.

**SB-9306 The model settings screen.** An admin screen (`web/src/Models.tsx`) shows every route's provider, model, gate result, region, data note, health and spend this month. **Check** runs `sb model check`; **Change** proposes a new provider or model for a route, runs `sb model gate` against it, and applies it through the updater (`wire.Cell.Apply`, SB-1505) once an admin confirms. A key is never typed into the web: the screen names the variable or vault path to set.
*Laws:* LAW-07, LAW-09, LAW-49 (proposed). *Acceptance:* the screen shows the fixture's routes; proposing `llama3.1:8b` for the small tier runs the gate first and applies on confirm; there's no key field anywhere in the screen.

## What we leave out

- **Amazon Bedrock and Google Vertex AI spoken to natively.** Both need signed requests and their own SDKs or long signing code; Gemini is reached through its OpenAI-compatible endpoint, and Bedrock through a gateway such as OpenRouter or LiteLLM run by the customer.
- **A proxy service such as LiteLLM in front of the cell.** The registry is code in the cell; a customer who runs LiteLLM points `openaicompat` at it.
- **Fine-tuning and hosting model servers ourselves** beyond the llama.cpp profiles that exist.
- **Provider-native tool calling.** The cell's tool bus stays the one place tools are called.

## Decisions for the user

Decided by the user 2026-12-02: every recommended option. On decision 2 the user confirmed that `glm-5.2:cloud` running on Ollama's servers is intended: "local" here means served through the local Ollama port, not run on the machine; offline mode is for when nothing may leave it.

1. **Scope and order.** *Recommended:* all twenty features in the order W90 (providers), W91 (your machine), W92 (choose and watch). *Other:* W91 first with only Ollama, then the rest.
2. **The local default model (SB-9201).** *Recommended:* Ollama with `glm-5.2:cloud` as you asked, with `nomic-embed-text` on the machine for embeddings, labelled "off this machine" because Ollama sends its prompts to ollama.com, and `make local OFFLINE=1` switching to `llama3.1:8b`. *Other:* default to `llama3.1:8b` fully offline and make `glm-5.2:cloud` the opt-in.
3. **Thinking (SB-9104).** *Recommended:* off for every route except the deep tier; reasoning text never shown, kept or logged. *Other:* on everywhere (slower answers and more of Ollama's cloud quota).
4. **Keys (SB-9102).** *Recommended:* `env:NAME` and `file:PATH` allowed for every cell beside the vault, with `make local` defaulting to each provider's usual variable. *Other:* environment keys only for `make local`; every other cell keeps the vault.
5. **Providers in the first cut (SB-9101).** *Recommended:* the sixteen named above; Bedrock and Vertex native left out. *Other:* add Bedrock with request signing on the standard library (a bigger ticket).
6. **Mixing providers (SB-9105).** *Recommended:* each tier may name its own provider, each gated and region-checked. *Other:* keep one provider per cell.
7. **Failover across providers (SB-9106).** *Recommended:* off until listed; only gated models inside the region; never on a refusal or failed cite. *Other:* on by default to the registry's next provider.
8. **Where `make local` runs (SB-9201).** *Recommended:* the services in WSL, reaching Windows Ollama at the host's address (works today because `OLLAMA_HOST` is `0.0.0.0`), with Docker Desktop as the second path (SB-9207). *Other:* containers only.
9. **The model settings screen (SB-9306).** *Recommended:* view, check, and propose a change that's gated and applied on an admin's confirm; keys never typed in. *Other:* view and check only; changes through `sb` alone.
10. **LAW-49.** *Recommended:* propose it, with a law test over every route and every registry provider. *Other:* a rule only, no law.
11. **Hardening after.** *Recommended:* no separate hardening wave this round: each ticket carries its tests, and W89's checks (the 20-run shuffle, the wall-clock ratchet, the speed budgets) run on everything new. *Other:* a short hardening wave W93 after W92.

## Still open from earlier waves

- **SB-8203** (vendor write tools) and **SB-7603 to SB-7606** need sandbox accounts (`docs/runbooks/sandboxes.md`); **SB-8202**'s real run needs a Google or Outlook calendar; **SB-7405**'s vendor tools need real accounts; **SB-9005** and **SB-9006** are In review.
- **SB-8801**, **SB-1104** and **SB-1105** need real accounting and HR accounts.
- **SB-6501 to SB-6504** need real Box, Dropbox, GitLab and Zendesk accounts.
- **SB-5901** needs a real Microsoft 365 tenant, and **SB-6201** and **SB-6204** a real Atlassian site.
- **SB-1605** and **SB-2601** need a run on a real Linux VM.
- **SB-903** and **SB-908** need a real GCP project.
- **Mattermost (SB-2005, SB-2105, SB-2603)** has been tested against a fake server only.
- **LAW-23** stays red while E13 portfolio grants are parked (Q-01).

## Sources

- [LiteLLM](https://docs.litellm.ai/)
- [OpenRouter](https://openrouter.ai/docs)
- [Ollama API](https://github.com/ollama/ollama/blob/main/docs/api.md)
- [Ollama OpenAI compatibility](https://github.com/ollama/ollama/blob/main/docs/openai.md)
- [Ollama cloud models](https://ollama.com/cloud)
- [Open WebUI](https://docs.openwebui.com/)
- [LM Studio](https://lmstudio.ai/docs)
- [Vercel AI SDK providers](https://ai-sdk.dev/providers)
- [Portkey AI gateway](https://portkey.ai/docs)
- [xAI API](https://docs.x.ai/)
- [Gemini OpenAI compatibility](https://ai.google.dev/gemini-api/docs/openai)
