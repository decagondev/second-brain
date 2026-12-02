---
title: "SB-9102: Keys from the environment"
summary: "Keys only come from the vault, while every local tool takes them from the environment."
---

# SB-9102: Keys from the environment

| Field | Value |
|---|---|
| Epic | [E91 Any Model, One Gateway](README.md) |
| Wave / slice | W90 / S90.1 |
| Stories | US-91.1 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-models(7)`](../../manual/sb-models.7.md), [`sb-observability(7)`](../../manual/sb-observability.7.md) |
| Laws | LAW-07, LAW-09 |
| Depends on | SB-9101 |
| Status | Done |

## Why

Keys only come from the vault, while every local tool takes them from the environment.

## Acceptance criteria

- [x] `model.key` takes `env:NAME`, `file:PATH` or `vault://`; `make local` defaults to each provider's usual variable
- [x] `sb cell check-config` says only set or missing and the variable's name; a missing key stops the cell starting
- [x] No key appears in any trace, log, health body, inventory or support bundle (a LAW-07 law test)

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Key sources and the redactor
- [x] check-config and the support bundle
- [x] The LAW-07 grep test
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built. sb-cell(5) `model.key`: `env:NAME`, `file:PATH` (owner-only) or this tenant's vault, read at every call (`wire.modelKey`, `keyReader`) and registered with the redactor; `Config.KeyProblems` stops the start and feeds `sb cell check-config` by variable or file name; a vault `model.key` is among the secrets check-config checks. Tested in TestParseRegistryProviders and TestRegistryProviderWithAnEnvironmentKey (the key reaches xAI's fake and nowhere else: the answer, the trace, health, the inventory in JSON and CSV, and every file under the cell's state are grepped). The support bundle is a shell script that copies state; the state grep covers what it copies.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
