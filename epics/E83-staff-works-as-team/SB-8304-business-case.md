---
title: "SB-8304: A business case before a hire"
summary: "A hire is decided without a forecast to check it against."
---

# SB-8304: A business case before a hire

| Field | Value |
|---|---|
| Epic | [E83 The Staff Works as a Team](README.md) |
| Wave / slice | W82 / S82.2 |
| Stories | US-83.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-35 |
| Depends on | SB-7504, SB-7705, SB-8106 |
| Status | Done |

## Why

A hire is decided without a forecast to check it against.

## Acceptance criteria

- [x] The hiring proposal shows forecast cost and minutes saved with their evidence
- [x] At the end of probation the actuals are set against the forecast
- [x] A shortfall of more than half is told to the decider

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Forecast
- [x] Actuals at probation end
- [x] Notice
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-12-01: built. `ask.BusinessCase`, `businessCase` on `ProposeHire` (`Hire.Case`), `caseAtProbationEnd` in `EndProbations` with a notice to who decided when the saving is under half. Tested in TestTheStaffWorksAsATeamThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
