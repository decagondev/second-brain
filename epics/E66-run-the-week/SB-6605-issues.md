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
| Status | Open |

## Why

Problems are raised in passing and lost; nothing collects and ranks what a team needs to solve.

## Acceptance criteria

- [ ] **Raise an issue** files a request of category `issue` in the space's queue, with the cites the person chose to share
- [ ] A metric red two weeks running, a goal at risk and an overdue wait each propose one issue to the stewards, once
- [ ] Stewards rank the list and mark an issue solved with its decision; `GET /v1/spaces/NAME/issues` returns it

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `issue` category, rank and solved-by
- [ ] Proposals from metrics, goals and waits
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
