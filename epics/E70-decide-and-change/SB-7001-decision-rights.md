---
title: "SB-7001: Who decides what"
summary: "Nothing says who decides what: every decision framework starts by naming the decider."
---

# SB-7001: Who decides what

| Field | Value |
|---|---|
| Epic | [E70 Decide and Change](README.md) |
| Wave / slice | W69 / S69.1 |
| Stories | US-70.1 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-01, LAW-24 |
| Depends on | SB-6701, SB-3902 |
| Status | Done |

## Why

Nothing says who decides what: every decision framework starts by naming the decider.

## Acceptance criteria

- [x] A document with `type: decision-rights` lists per kind the role that decides, those who agree, are consulted and are informed
- [x] "Who decides discounts?" cites the row and names the holders; a team inherits its department's rows
- [x] A kind with no decider or a vacant decider role is listed for the steward

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `ask.ParseDecisionRights`
- [x] `GET /v1/spaces/NAME/decision-rights`
- [x] Inheritance and the review list
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. `ask.ParseDecisionRights` (`Name | decides: … | agree: … | consulted: … | informed: … | consent: yes`), `RightsRow`, `Stewards.rightsOf` (own rows, then the tree's), `Stewards.holdersOf` (a role looked up in the space, then up the tree), `Stewards.DecisionRights`, `GET /v1/spaces/NAME/decision-rights`; web `Decide.tsx` `DecideCard`. Tested in TestParseDecisionRightsAndProposal and TestDecideAndChangeThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
