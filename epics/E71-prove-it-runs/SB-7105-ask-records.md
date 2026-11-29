---
title: "SB-7105: Ask the records"
summary: "Questions across records ('vendors renewing before March over $10k') can't be answered exactly."
---

# SB-7105: Ask the records

| Field | Value |
|---|---|
| Epic | [E71 Prove It Runs](README.md) |
| Wave / slice | W70 / S70.2 |
| Stories | US-71.2 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-01, LAW-14, LAW-35 |
| Depends on | SB-4307, SB-4405 |
| Status | Done |

## Why

Questions across records ("vendors renewing before March over $10k") can't be answered exactly.

## Acceptance criteria

- [x] The small tier turns a question into a filter the person sees
- [x] Code runs it over records the person can open, answering with a cited table; others are counted
- [x] A filter the code can't run is said, never guessed; `GET /v1/records` takes it directly

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The filter and its parser
- [x] `GET /v1/records`
- [x] The ask's records answer
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. the bundled `records` prompt, `Stewards.AskRecords` (the small tier writes only the filter), `RecordFilter`, `ParseWhere`, `Condition.holds` (numbers, dates, words), `Stewards.Records` over every space the person is a member of, `GET /v1/records`, `POST /v1/records/ask`; the offline model's `recordsFilter`; web `AskRecords`. Deviation: fields are the records' front matter; a vendor's renewal comes from its own front matter, not yet from its contract's confirmed dates. Tested in TestRecordConditions, TestRecordsFilterFromTheWords and TestProveItRunsThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
