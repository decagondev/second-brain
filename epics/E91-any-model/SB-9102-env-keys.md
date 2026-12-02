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
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), `sb-models(7)` (new), [`sb-observability(7)`](../../manual/sb-observability.7.md) |
| Laws | LAW-07, LAW-09 |
| Depends on | SB-9101 |
| Status | Open |

## Why

Keys only come from the vault, while every local tool takes them from the environment.

## Acceptance criteria

- [ ] `model.key` takes `env:NAME`, `file:PATH` or `vault://`; `make local` defaults to each provider's usual variable
- [ ] `sb cell check-config` says only set or missing and the variable's name; a missing key stops the cell starting
- [ ] No key appears in any trace, log, health body, inventory or support bundle (a LAW-07 law test)

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Key sources and the redactor
- [ ] check-config and the support bundle
- [ ] The LAW-07 grep test
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
