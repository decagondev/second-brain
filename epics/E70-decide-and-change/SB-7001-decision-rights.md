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
| Status | Open |

## Why

Nothing says who decides what: every decision framework starts by naming the decider.

## Acceptance criteria

- [ ] A document with `type: decision-rights` lists per kind the role that decides, those who agree, are consulted and are informed
- [ ] "Who decides discounts?" cites the row and names the holders; a team inherits its department's rows
- [ ] A kind with no decider or a vacant decider role is listed for the steward

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `ask.ParseDecisionRights`
- [ ] `GET /v1/spaces/NAME/decision-rights`
- [ ] Inheritance and the review list
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
