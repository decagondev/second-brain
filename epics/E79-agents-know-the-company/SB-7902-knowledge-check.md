---
title: "SB-7902: A knowledge check before it starts"
summary: "Hiring checks agreement with past work, not whether the agent can find and use its role's knowledge, and probation ends on the calendar."
---

# SB-7902: A knowledge check before it starts

| Field | Value |
|---|---|
| Epic | [E79 Agents That Know the Company](README.md) |
| Wave / slice | W78 / S78.1 |
| Stories | US-79.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-evals(7)`](../../manual/sb-evals.7.md) |
| Laws | LAW-14, LAW-37 |
| Depends on | SB-7901, SB-6306, SB-7504 |
| Status | Open |

## Why

Hiring checks agreement with past work, not whether the agent can find and use its role's knowledge, and probation ends on the calendar.

## Acceptance criteria

- [ ] Ten questions with expected cites are drafted from the pack, and the holder edits them
- [ ] The hiring checklist needs 8 of 10 answered with an expected cite and a passing citation check
- [ ] Probation ends only on a passed retest and at least the space's median accepted-unedited rate, else 2 more weeks

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Question drafting on the small tier
- [ ] The check in `hireChecks`
- [ ] Probation retest and extension
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
