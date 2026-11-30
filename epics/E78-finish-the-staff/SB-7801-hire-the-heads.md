---
title: "SB-7801: Hire the heads"
summary: "The twelve heads work without being hired, so the department agents with the widest reach are the only ones no one decided on."
---

# SB-7801: Hire the heads

| Field | Value |
|---|---|
| Epic | [E78 Finish the Staff](README.md) |
| Wave / slice | W77 / S77.1 |
| Stories | US-78.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-approvals(7)`](../../manual/sb-approvals.7.md) |
| Laws | LAW-37, LAW-39 |
| Depends on | SB-7504, SB-7302 |
| Status | Done |

## Why

The twelve heads work without being hired, so the department agents with the widest reach are the only ones no one decided on.

## Acceptance criteria

- [x] A head on a role is hired through the same proposal, checklist and probation as a job agent
- [x] Heads working when this ships keep working 30 days; stewards are told once with a prefilled proposal
- [x] On day 31 an unhired head stops at its next step and its items move to its holder; the window is on its signed record

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Hiring for `head-NAME` in `ask.ProposeHire` and `headOf`
- [x] Grandfather window and the stewards' notice in the business tick
- [x] Stop on day 31 and move the open items
- [x] Record lines for the window
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

2026-11-30: built. `ask.HireHeads` in the business tick (one window, `HeadGraceID`, state `grace`, `HeadGraceDays` 30, audited `head_grace`; a notice to the stewards once for each unhired head, and once when it stopped), `headGraceOver` in `headOf` for heads, `handToHolder` in `SweepWork` for an unhired head's items, `ProposeHire` taking `IsStaff`, the window on every head's record (`recordActing`). Tested in TestTheHeadsWindowIsOnEveryHeadsRecord and TestFinishTheStaffThroughARunningCell. The web app has no Propose the hire button yet: the notice names the endpoint.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
