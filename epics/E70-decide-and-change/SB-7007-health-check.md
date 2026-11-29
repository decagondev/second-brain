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
| Status | Done |

## Why

Nothing tells a team how it's doing as a team.

## Acceptance criteria

- [x] sb-space(5) `health_check: quarterly` asks members eight statements to rate
- [x] Totals show only from 5 answers or more, never per person, and a mostly red statement proposes an issue
- [x] Only "answered this quarter" is kept per person (LAW-36)

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The setting and the questions
- [x] Totals and the trend
- [x] LAW-36 `laws/law36.go`
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. sb-space(5) `health_check: quarterly`, `ask.HealthStatements`, `RecordHealth` (counts and who answered only), `TotalsOf` (from `MinHealthAnswers`), `Stewards.AnswerHealth/HealthOf/ProposeHealthIssues`, `state/health/spc_NAME.json` (`wire.healthFiles`), `GET|POST /v1/spaces/NAME/health-check`, `ScorecardResponse.Health`; web `HealthCheckCard`; LAW-36 `laws/law36.go`. Tested in TestLAW36_ATeamsOwnAnswersAreOnlyCounted, TestSelfAHealthCheckThatKeepsWhoAnsweredWhatIsCaught, TestRecordHealthKeepsOnlyCounts and TestDecideAndChangeThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
