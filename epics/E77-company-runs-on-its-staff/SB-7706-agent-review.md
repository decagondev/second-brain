---
title: "SB-7706: A review for every agent"
summary: "Agents get a value number but no review from the people they work for."
---

# SB-7706: A review for every agent

| Field | Value |
|---|---|
| Epic | [E77 The Company Runs on Its Staff](README.md) |
| Wave / slice | W76 / S76.2 |
| Stories | US-77.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-14, LAW-29 |
| Depends on | SB-4705, SB-4701, SB-7406 |
| Status | Open |

## Why

Agents get a value number but no review from the people they work for.

## Acceptance criteria

- [ ] Each month each agent's owner and the people it stands in for get a review put together by code
- [ ] It offers Keep, Teach, Lower a level and Retire
- [ ] Retire unsets the role's agent, moves its open items and closes its record with a signed line

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Monthly review in the notify job
- [ ] The four choices in the web app
- [ ] Retire and the record's closing line
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
