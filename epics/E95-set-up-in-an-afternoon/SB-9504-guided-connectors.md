---
title: "SB-9504: Connect a source, guided"
summary: "Connecting a source means reading a runbook, typing commands and guessing at failures."
---

# SB-9504: Connect a source, guided

| Field | Value |
|---|---|
| Epic | [E95 Set Up in an Afternoon](README.md) |
| Wave / slice | W94 / S94.1 |
| Stories | US-95.1 |
| Manual | [`sb-admin(3)`](../../manual/sb-admin.3.md), [`sb-connector(3)`](../../manual/sb-connector.3.md) |
| Laws | LAW-07 |
| Depends on | SB-6507, SB-3201, SB-6004 |
| Status | Open |

## Why

Connecting a source means reading a runbook, typing commands and guessing at failures.

## Acceptance criteria

- [ ] A console screen per connector kind: vendor steps, read-only scopes and the vault path
- [ ] Check runs `wire.CheckConnector` and shows each failure class with its fix, then first-sync progress
- [ ] No secret input anywhere; the steps are held to `docs/runbooks/connectors.md` by a test

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The connector guide screens
- [ ] Check and progress
- [ ] Web tests and the runbook test
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
