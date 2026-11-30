---
title: "SB-8303: Where work waits"
summary: "Nobody sees where work waits between roles and departments."
---

# SB-8303: Where work waits

| Field | Value |
|---|---|
| Epic | [E83 The Staff Works as a Team](README.md) |
| Wave / slice | W82 / S82.1 |
| Stories | US-83.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-14, LAW-35, LAW-44 (proposed) |
| Depends on | SB-7703, SB-7905, SB-7305 |
| Status | Open |

## Why

Nobody sees where work waits between roles and departments.

## Acceptance criteria

- [ ] Code computes median and 90th-percentile time per role and step over 30 days
- [ ] `GET /v1/admin/flow` and the operator's morning show where work waits longest
- [ ] Each line opens its items as the reader can; a space they can't open is counts only

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Flow by code
- [ ] Endpoint and morning line
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
