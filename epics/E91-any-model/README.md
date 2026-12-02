---
title: "E91 Any Model, One Gateway"
summary: "Any model provider works behind the one gateway the cell already has by naming it, with keys from the environment or the vault, Ollama and thinking models handled, each tier from its own provider, failover across providers, and no model serving until it has passed this cell's gate."
---

# E91: Any Model, One Gateway

> Any model provider works behind the one gateway the cell already has by naming it, with keys from the environment or the vault, Ollama and thinking models handled, each tier from its own provider, failover across providers, and no model serving until it has passed this cell's gate.

**Waves:** W90 · **Tickets:** 7 · **Stories:** 2

Planned 2026-12-02 after W89, with the user. The concept is in [34-any-model-local.md](../../docs/34-any-model-local.md). Every ticket keeps to the rules there and in earlier waves: no new service the cell must run, no new store, no new third-party Go module (every provider on the standard library, ADR-0028 proposed), keys never written to a configuration file, trace, log, health, inventory or support bundle, and no model serving a route it hasn't passed on this cell (LAW-49 proposed).

## User stories

- **US-91.1**: As an *operator*, I want to name any provider and model and give its key from the environment or the vault, with Ollama and thinking models handled, so that the cell can use whichever model fits the company. Delivered by SB-9101, SB-9102, SB-9103, SB-9104.
- **US-91.2**: As an *operator*, I want each tier from its own provider, failover across providers and every model checked and gated before it serves, so that a model change never surprises the people asking. Delivered by SB-9105, SB-9106, SB-9107.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S90.1 | Providers | One list of providers, Keys from the environment, Ollama as a provider, Thinking models handled | SB-9101, SB-9102, SB-9103, SB-9104 |
| S90.2 | Mix and fail over | Each tier its own provider, Fail over across providers, Check a model before you use it | SB-9105, SB-9106, SB-9107 |

## Exit gate

- [ ] Every registry provider passes the model contract test against its recorded fake, and every existing configuration validates unchanged
- [ ] No key appears in any trace, log, health body, inventory or support bundle (a LAW-07 law test)
- [ ] No reasoning text reaches an answer, a trace or a log; thinking is off except on the deep tier
- [ ] LAW-49 (proposed) green over every route and every registry provider; no new store, service or Go module

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-9101](SB-9101-provider-list.md) | W90 / S90.1 | One list of providers | LAW-07, LAW-09, LAW-33 |
| [SB-9102](SB-9102-env-keys.md) | W90 / S90.1 | Keys from the environment | LAW-07, LAW-09 |
| [SB-9103](SB-9103-ollama-provider.md) | W90 / S90.1 | Ollama as a provider | LAW-07, LAW-33, LAW-49 (proposed) |
| [SB-9104](SB-9104-thinking-models.md) | W90 / S90.1 | Thinking models handled | LAW-07, LAW-14, LAW-34 |
| [SB-9105](SB-9105-tier-providers.md) | W90 / S90.2 | Each tier its own provider | LAW-09, LAW-33, LAW-49 (proposed) |
| [SB-9106](SB-9106-failover.md) | W90 / S90.2 | Fail over across providers | LAW-14, LAW-33, LAW-49 (proposed) |
| [SB-9107](SB-9107-model-check-gate.md) | W90 / S90.2 | Check a model before you use it | LAW-14, LAW-17, LAW-49 (proposed) |

## Decisions for the user

Approved by the user on 2026-12-02 ([34-any-model-local.md](../../docs/34-any-model-local.md#decisions-for-the-user)), every recommended decision.
