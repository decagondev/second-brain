---
title: "SB-7006: Problem briefs and team agreements"
summary: "An issue goes to the meeting with no one-page view of it, and service levels between teams aren't written or measured."
---

# SB-7006: Problem briefs and team agreements

| Field | Value |
|---|---|
| Epic | [E70 Decide and Change](README.md) |
| Wave / slice | W69 / S69.2 |
| Stories | US-70.2 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-14, LAW-28, LAW-29 |
| Depends on | SB-6605, SB-4507 |
| Status | Done |

## Why

An issue goes to the meeting with no one-page view of it, and service levels between teams aren't written or measured.

## Acceptance criteria

- [x] An issue drafts a one-page brief with computed numbers and cited causes marked as suggestions
- [x] A `type: agreement` between two spaces is measured by code from the requests between them
- [x] It shows on both spaces' scorecards

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The brief
- [x] `ask.ParseAgreement`
- [x] Both scorecards
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. `Stewards.BriefIssue` by code (kind `brief`), `POST /v1/spaces/NAME/issues/ID/brief`; `type: agreement` (`ask.ParseAgreement`), `Stewards.agreements`/`measureAgreement`, `ScorecardResponse.Agreements`. Fixes BUG-0034: a steward who isn't a member no longer stops the business tick. Tested in TestDecideAndChangeThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
