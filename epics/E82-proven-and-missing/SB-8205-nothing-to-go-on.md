---
title: "SB-8205: What the staff had nothing to go on"
summary: "Acts held for Nothing to go on wait one by one; nobody is told which duties keep hitting that wall."
---

# SB-8205: What the staff had nothing to go on

| Field | Value |
|---|---|
| Epic | [E82 Proven, and What's Missing](README.md) |
| Wave / slice | W81 / S81.2 |
| Stories | US-82.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-spaces(7)`](../../manual/sb-spaces.7.md) |
| Laws | LAW-14, LAW-35, LAW-44 (proposed) |
| Depends on | SB-7903, SB-7904, SB-7205 |
| Status | Done |

## Why

Acts held for Nothing to go on wait one by one; nobody is told which duties keep hitting that wall.

## Acceptance criteria

- [x] Held acts, stale-held steps and mid-run questions are counted per duty and month
- [x] A duty at 3 or more asks its holder once to write it down, with the questions asked
- [x] `?section=missing` ranks them; no count names a person (LAW-44 proposed, with its law test)

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Counts per duty
- [x] Ask the holder
- [x] Review section
- [x] LAW-44 law test
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-11-30: built. `ask.MissingEvent`, `MissingLines` (pure), `Stewards.Missing/missing`, `MissingNotices` in the business tick (key `missing/MONTH/SPACE/ROLE/…`), `StaffingLine.Missing`; `GET /v1/spaces/NAME/missing` rather than a review-list section, as `relied` is. LAW-44 `laws/law44.go`. Tested in TestLAW44_TheStaffsNumbersCountRolesNeverAPerson, TestSelfStaffNumbersByPersonAreCaught and TestProvenAndMissingThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
