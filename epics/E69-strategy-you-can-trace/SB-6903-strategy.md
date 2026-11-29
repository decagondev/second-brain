---
title: "SB-6903: The plan on one page"
summary: "Goals have parents but no plan above them: 'what's our strategy?' has no cited answer."
---

# SB-6903: The plan on one page

| Field | Value |
|---|---|
| Epic | [E69 Strategy You Can Trace](README.md) |
| Wave / slice | W68 / S68.2 |
| Stories | US-69.2 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-01, LAW-24 |
| Depends on | SB-4101, SB-4106 |
| Status | Done |

## Why

Goals have parents but no plan above them: "what's our strategy?" has no cited answer.

## Acceptance criteria

- [x] A document with `type: strategy` becomes a space's plan with its five sections, parsed like a goal
- [x] The space's home shows it first, with the department's plan above a team's
- [x] A second plan in one space is listed for its owner, not shown twice

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `ask.ParseStrategy`
- [x] `GET /v1/spaces/NAME/plan` and the home
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. `ask.ParseStrategy`, `PlanSections`, `Stewards.Plan`, `GET /v1/spaces/NAME/plan`, plans above from `Stewards.Parent`, older plans for the owner; web `Strategy.tsx` `PlanCard` first on the space's home. Tested in TestParseStrategy, TestStrategyYouCanTraceThroughARunningCell and strategy.test.tsx.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
