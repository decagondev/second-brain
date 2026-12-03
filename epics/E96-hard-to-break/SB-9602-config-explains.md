---
title: "SB-9602: Configuration that explains itself"
summary: "An unknown key says unknown field, without the right one or where it's documented."
---

# SB-9602: Configuration that explains itself

| Field | Value |
|---|---|
| Epic | [E96 Hard to Break](README.md) |
| Wave / slice | W95 / S95.1 |
| Stories | US-96.1 |
| Manual | [`sb-tenant(1)`](../../manual/sb-tenant.1.md), [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb(1)`](../../manual/sb.1.md) |
| Laws | none new |
| Depends on | SB-101, SB-2604 |
| Status | Done |

## Why

An unknown key says unknown field, without the right one or where it's documented.

## Acceptance criteria

- [x] Every configuration error with file, line and column, what's wrong, a did-you-mean and the key's manual anchor
- [x] `sb config explain PATH` prints the key's manual text, default and an example
- [x] A test fails on any schema key with no manual anchor

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Did-you-mean and anchors in the checkers
- [x] `sb config explain`
- [x] The schema-to-manual test
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: built. `internal/core/explain` reads the field tables of sb-cell(5), sb-tenant(5) and sb-space(5) from the manual built into the release, with did-you-mean. The cell's configuration errors give line and column, `did you mean KEY?` and `sb config explain KEY`, and a wrong type says what the key is and must be; a manifest's unknown top-level or space field says what was meant. `sb config explain KEY` prints the key's page, type, default, meaning and an example line. TestEveryConfigKeyHasAManualRow fails on a configuration key with no manual row. Laws: none new (LAW-07: explain reads only the manual).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
