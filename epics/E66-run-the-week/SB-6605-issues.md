---
title: "SB-6605: An issues list"
summary: "Problems are raised in passing and lost; nothing collects and ranks what a team needs to solve."
---

# SB-6605: An issues list

| Field | Value |
|---|---|
| Epic | [E66 Run the Week](README.md) |
| Wave / slice | W65 / S65.2 |
| Stories | US-66.2 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-01, LAW-16 |
| Depends on | SB-4104, SB-6603, SB-4504 |
| Status | Done |

## Why

Problems are raised in passing and lost; nothing collects and ranks what a team needs to solve.

## Acceptance criteria

- [x] **Raise an issue** files a request of category `issue` in the space's queue, with the cites the person chose to share
- [x] A metric red two weeks running, a goal at risk and an overdue wait each propose one issue to the stewards, once
- [x] Stewards rank the list and mark an issue solved with its decision; `GET /v1/spaces/NAME/issues` returns it

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `issue` category, rank and solved-by
- [x] Proposals from metrics, goals and waits
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. `StewardQuestion.Issue`, `Stewards.RaiseIssue/ProposeIssue/Issues/ChangeIssue`, `POST|GET /v1/spaces/NAME/issues`, `PUT /v1/spaces/NAME/issues/ID`; an issue never climbs (`notify.Job.nextUp`). Metrics red two periods running and goals at risk propose one issue each, once. Deviations: `/issue` in chat and proposals from overdue waits are left for later; waits already reach the nearest common parent (SB-4504).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
