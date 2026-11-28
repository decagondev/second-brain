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
| Status | Done |

## Why

Contracts are searchable, but their renewal dates and notice deadlines aren't pulled out, so an auto-renewal slips by.

## Acceptance criteria

- [x] Contracts (front matter `type: contract` or a folder the space names in `contracts:`) are read by the batch tier for start, end, renewal, notice deadline and auto-renewal, each with its passage, marked machine-read
- [x] The contract's owner confirms or corrects each date in their inbox, and only confirmed dates remind anyone
- [x] A new version of the contract proposes the dates again

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] sb-space(5) `contracts`
- [x] Date extraction and confirm
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. sb-space(5) `contracts: [KIND:/Folder/]` and `type: contract`; `ask.ReadContractDates` reads start, end, renewal, the notice deadline and auto-renewal with their sentences; `Stewards.ProposeContractDates` puts them in the owner's own queue once a version (`StewardQuestion.Dates`, `read_by: code`), an older version superseded; `POST /v1/me/dates/ID/confirm`; only confirmed dates remind. Deviation: the dates are read by code, not by the batch tier: deterministic, free, nothing a model wrote, and the owner confirms either way.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
