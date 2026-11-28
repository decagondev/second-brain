---
title: "SB-6603: A scorecard per space"
summary: "There's no one view of a team's numbers against their targets."
---

# SB-6603: A scorecard per space

| Field | Value |
|---|---|
| Epic | [E66 Run the Week](README.md) |
| Wave / slice | W65 / S65.1 |
| Stories | US-66.1 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-01, LAW-24, LAW-35 |
| Depends on | SB-6602, SB-4106, SB-3905 |
| Status | Open |

## Why

There's no one view of a team's numbers against their targets.

## Acceptance criteria

- [ ] `GET /v1/spaces/NAME/scorecard` and the space's home show each metric's last 13 weeks against its target, green or red, with its owner
- [ ] A department lists its teams' metrics; a row whose source the viewer can't open is counted, never shown (LAW-35), and small rows are hidden
- [ ] **Download** gives a CSV of what the viewer sees

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Scorecard endpoint and home section
- [ ] LAW-35 law test
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
