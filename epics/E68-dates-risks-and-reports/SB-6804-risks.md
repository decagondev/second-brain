---
title: "SB-6804: A risk register"
summary: "Risks are discussed and forgotten; nothing lists them with owners and review dates."
---

# SB-6804: A risk register

| Field | Value |
|---|---|
| Epic | [E68 Dates, Risks and Reports](README.md) |
| Wave / slice | W67 / S67.2 |
| Stories | US-68.2 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-24, LAW-29 |
| Depends on | SB-4604, SB-6605, SB-3105 |
| Status | Open |

## Why

Risks are discussed and forgotten; nothing lists them with owners and review dates.

## Acceptance criteria

- [ ] A document with `type: risk` (likelihood, impact, owner, mitigation, review_by) joins `GET /v1/spaces/NAME/risks`, sorted by score and rolled up as counts
- [ ] An incident review, an issue open 4 weeks and a metric red 4 weeks propose a risk to the stewards as a draft
- [ ] A risk past its review date notifies its owner once

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `ask.ParseRisk` and the register
- [ ] Proposed risks
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
