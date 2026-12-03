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
| Status | Open |

## Why

An unknown key says unknown field, without the right one or where it's documented.

## Acceptance criteria

- [ ] Every configuration error with file, line and column, what's wrong, a did-you-mean and the key's manual anchor
- [ ] `sb config explain PATH` prints the key's manual text, default and an example
- [ ] A test fails on any schema key with no manual anchor

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Did-you-mean and anchors in the checkers
- [ ] `sb config explain`
- [ ] The schema-to-manual test
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
