---
title: "SB-6901: Work to a role from anywhere"
summary: "W66 left `@role:` in the ask box, `to_role` on requests and `role` on waits out, and the reorg dry run doesn't list scheduled procedures."
---

# SB-6901: Work to a role from anywhere

| Field | Value |
|---|---|
| Epic | [E69 Strategy You Can Trace](README.md) |
| Wave / slice | W68 / S68.1 |
| Stories | US-69.1 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-01, LAW-12 |
| Depends on | SB-6702, SB-4806 |
| Status | Done |

## Why

W66 left `@role:` in the ask box, `to_role` on requests and `role` on waits out, and the reorg dry run doesn't list scheduled procedures.

## Acceptance criteria

- [x] `@role:NAME` in the ask box sends the question to the role's holders
- [x] A request's `to_role` and a wait's `role` resolve when needed and follow the role when its holders change
- [x] `sb tree move|merge --plan` lists scheduled procedures and the roles that move

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The ask box's role hint
- [x] `to_role` and `role` resolution
- [x] Scheduled procedures and roles in the reorg plan
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. `@role:` in the ask box (web `AtHint` `onRole`, `roleNames`) sends the question to the role; a request's `to_role` (`Stewards.RequestTo`, `StewardQuestion.Role`) shows in the holders' `GET /v1/me/roles`; a wait's `role` (`Wait.Role`, `WaitMark.Role`, a goal's `waiting_role`) tells the role's active holders past its date (`OverdueWait.People`, `Stewards.roleUsers`); `reorg.InFlight.Scheduled` and `Roles` in the tree plan (`Cell.inFlight`). Tested in TestStrategyYouCanTraceThroughARunningCell and athint.test.tsx.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
