---
title: "SB-7705: What the AI staff costs and saves"
summary: "Nobody can say what the AI staff costs against what it saves."
---

# SB-7705: What the AI staff costs and saves

| Field | Value |
|---|---|
| Epic | [E77 The Company Runs on Its Staff](README.md) |
| Wave / slice | W76 / S76.2 |
| Stories | US-77.2 |
| Manual | [`sb-admin(3)`](../../manual/sb-admin.3.md), [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-observability(7)`](../../manual/sb-observability.7.md) |
| Laws | LAW-14, LAW-35 |
| Depends on | SB-6805, SB-7306, SB-3505 |
| Status | Open |

## Why

Nobody can say what the AI staff costs against what it saves.

## Acceptance criteria

- [ ] Cost, tool calls, items done, accepted unedited, minutes saved and cost per accepted item, by department and agent, each month
- [ ] A section of the business review and `GET /v1/admin/staff/costs`, computed by code, with the savings method shown
- [ ] An agent whose cost per accepted item doubles is flagged to its owner once

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Monthly rollup by department and agent
- [ ] `GET /v1/admin/staff/costs`
- [ ] Business review section
- [ ] Doubling flag
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
