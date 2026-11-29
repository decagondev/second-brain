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
| Status | Open |

## Why

Questions across records ("vendors renewing before March over $10k") can't be answered exactly.

## Acceptance criteria

- [ ] The small tier turns a question into a filter the person sees
- [ ] Code runs it over records the person can open, answering with a cited table; others are counted
- [ ] A filter the code can't run is said, never guessed; `GET /v1/records` takes it directly

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The filter and its parser
- [ ] `GET /v1/records`
- [ ] The ask's records answer
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
