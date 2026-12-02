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
| Status | Open |

## Why

A promotion, a move or a leaver is retyped as a holder change, a handover and a delegate, or forgotten.

## Acceptance criteria

- [ ] The HR system is read daily for title, department, manager, start and end dates only
- [ ] Each change becomes proposals a steward confirms: a joiner's holder and first week, a mover's handover and new role, a leaver's capture and their delegations and grants ended on the last day
- [ ] Pay, reasons and personal fields are never read

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Change detection
- [ ] Proposals
- [ ] Leaver's end of delegations and grants (LAW-12)
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
