---
title: "SB-6801: Key dates from contracts"
summary: "Contracts are searchable, but their renewal dates and notice deadlines aren't pulled out, so an auto-renewal slips by."
---

# SB-6801: Key dates from contracts

| Field | Value |
|---|---|
| Epic | [E68 Dates, Risks and Reports](README.md) |
| Wave / slice | W67 / S67.1 |
| Stories | US-68.1 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-ingest(7)`](../../manual/sb-ingest.7.md) |
| Laws | LAW-06, LAW-26, LAW-28 |
| Depends on | SB-5604, SB-4905, SB-4301 |
| Status | Open |

## Why

Contracts are searchable, but their renewal dates and notice deadlines aren't pulled out, so an auto-renewal slips by.

## Acceptance criteria

- [ ] Contracts (front matter `type: contract` or a folder the space names in `contracts:`) are read by the batch tier for start, end, renewal, notice deadline and auto-renewal, each with its passage, marked machine-read
- [ ] The contract's owner confirms or corrects each date in their inbox, and only confirmed dates remind anyone
- [ ] A new version of the contract proposes the dates again

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] sb-space(5) `contracts`
- [ ] Date extraction and confirm
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
