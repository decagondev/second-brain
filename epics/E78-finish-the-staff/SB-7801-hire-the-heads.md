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
| Status | Open |

## Why

The twelve heads work without being hired, so the department agents with the widest reach are the only ones no one decided on.

## Acceptance criteria

- [ ] A head on a role is hired through the same proposal, checklist and probation as a job agent
- [ ] Heads working when this ships keep working 30 days; stewards are told once with a prefilled proposal
- [ ] On day 31 an unhired head stops at its next step and its items move to its holder; the window is on its signed record

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Hiring for `head-NAME` in `ask.ProposeHire` and `headOf`
- [ ] Grandfather window and the stewards' notice in the business tick
- [ ] Stop on day 31 and move the open items
- [ ] Record lines for the window
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
