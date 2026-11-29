---
title: "SB-7007: The team health check"
summary: "Nothing tells a team how it's doing as a team."
---

# SB-7007: The team health check

| Field | Value |
|---|---|
| Epic | [E70 Decide and Change](README.md) |
| Wave / slice | W69 / S69.2 |
| Stories | US-70.2 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-30, LAW-36 |
| Depends on | SB-6603 |
| Status | Open |

## Why

Nothing tells a team how it's doing as a team.

## Acceptance criteria

- [ ] sb-space(5) `health_check: quarterly` asks members eight statements to rate
- [ ] Totals show only from 5 answers or more, never per person, and a mostly red statement proposes an issue
- [ ] Only "answered this quarter" is kept per person (LAW-36)

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The setting and the questions
- [ ] Totals and the trend
- [ ] LAW-36 `laws/law36.go`
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
