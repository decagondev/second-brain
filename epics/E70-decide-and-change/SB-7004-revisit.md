---
title: "SB-7004: Decisions that come back"
summary: "A decision is never looked at again, even when the facts behind it change."
---

# SB-7004: Decisions that come back

| Field | Value |
|---|---|
| Epic | [E70 Decide and Change](README.md) |
| Wave / slice | W69 / S69.1 |
| Stories | US-70.1 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-14, LAW-26 |
| Depends on | SB-7002, SB-6601 |
| Status | Open |

## Why

A decision is never looked at again, even when the facts behind it change.

## Acceptance criteria

- [ ] `revisit_by:` or `revisit_if:` asks the decider to Keep, Change or Retire
- [ ] `revisit_if:` is checked by code at each metric computation
- [ ] Decisions with no decider or past their date are on the review list

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The revisit fields
- [ ] The decider's item
- [ ] The review list
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
