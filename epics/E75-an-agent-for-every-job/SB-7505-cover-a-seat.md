---
title: "SB-7505: Cover an empty seat"
summary: "When a seat is vacant its agent stops, exactly when the work most needs doing."
---

# SB-7505: Cover an empty seat

| Field | Value |
|---|---|
| Epic | [E75 An Agent for Every Job](README.md) |
| Wave / slice | W74 / S74.2 |
| Stories | US-75.2 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-12, LAW-37, LAW-39 |
| Depends on | SB-6707, SB-7203, SB-7401 |
| Status | Done |

## Why

When a seat is vacant its agent stops, exactly when the work most needs doing.

## Acceptance criteria

- [x] The `reports_to` holder may press **Cover this seat** for up to 30 days, audited `cover`
- [x] A covering agent stands in for that manager at level 1 at most, and a grant on a covered seat is refused
- [x] Cover stops within 10 seconds when a holder is named, it ends or the manager withdraws or leaves, and its items move

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] **Cover this seat** and audit kind `cover`
- [x] Stand-in as the covering manager, checked at every step
- [x] Level cap and grant refusal for covered seats
- [x] Stop and move items on holder change
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

2026-11-30: built. `StandIn.Cover/Until`, `CoverSeat`, `Uncover`, `managerOf`, `coverFor` in `headOf` for a vacant seat, `Head.Covering` capping the act level at 1 and refusing `SignGrant`; `PUT|DELETE /v1/me/agents/SPACE/ROLE/cover`, audit `cover` and `cover_withdrawn`; web **Cover this seat** on the chart. The cover is checked at every step, so naming a holder stops it at the next one. Tested in TestAnAgentForEveryJobThroughARunningCell and web/src/whodoes.test.tsx.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
