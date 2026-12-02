---
title: "SB-8901: Joiners, movers and leavers"
summary: "A promotion, a move or a leaver is retyped as a holder change, a handover and a delegate, or forgotten."
---

# SB-8901: Joiners, movers and leavers

| Field | Value |
|---|---|
| Epic | [E89 One Workforce](README.md) |
| Wave / slice | W88 / S88.1 |
| Stories | US-89.1 |
| Manual | [`sb-connector(3)`](../../manual/sb-connector.3.md), [`sb-space(5)`](../../manual/sb-space.5.md) |
| Laws | LAW-12, LAW-30, LAW-37, LAW-44 |
| Depends on | SB-1104, SB-8005, SB-8407, SB-8206 |
| Status | Done |

## Why

A promotion, a move or a leaver is retyped as a holder change, a handover and a delegate, or forgotten.

## Acceptance criteria

- [x] The HR system is read daily for title, department, manager, start and end dates only
- [x] Each change becomes proposals a steward confirms: a joiner's holder and first week, a mover's handover and new role, a leaver's capture and their delegations and grants ended on the last day
- [x] Pay, reasons and personal fields are never read

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Change detection
- [x] Proposals
- [x] Leaver's end of delegations and grants (LAW-12)
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. `ask/workforce.go`: BambooHR declares `hireDate` and `terminationDate`; `ParsePerson`, `DetectChanges` (pure), `PeopleChanges` in the business tick over `PeopleSeen` (`state/people/seen.json`; the first read only records), `proposeChange` (`StewardQuestion.PeopleChange` in each space touched), `DecideChange` at `POST /v1/spaces/NAME/people-changes/ID` (a leaver's capture at once), `endLeavers` and `endFor` on the last day (grants withdrawn, delegations cleared). A holder change is made in the role's own document, which the cell only reads, so it is a proposal the steward carries out; a joiner's role is matched by the words of their title. Tested in TestOneWorkforceThroughARunningCell and `TestDatesAndWhoIsAway`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
