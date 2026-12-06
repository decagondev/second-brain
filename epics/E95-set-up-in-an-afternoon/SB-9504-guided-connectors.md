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
| Status | Done |

## Why

Connecting a source means reading a runbook, typing commands and guessing at failures.

## Acceptance criteria

- [x] A console screen per connector kind: vendor steps, read-only scopes and the vault path
- [x] Check runs `wire.CheckConnector` and shows each failure class with its fix, then first-sync progress
- [x] No secret input anywhere; the steps are held to `docs/runbooks/connectors.md` by a test

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The connector guide screens
- [x] Check and progress
- [x] Web tests and the runbook test
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: server built. `internal/core/connguide` (steps, read-only scopes word for word, vault path, field names, manual and runbook sections), held to sb-connector(3) and the runbook by `TestEveryGuideIsHeldToItsDocumentation`; `GET /v1/admin/connectors/guide`, `POST /v1/admin/connectors/KIND/check` (`wire.CheckConnector`; `ENOTSUP` for a source with no check, whose progress shows in the setup checklist). The screens wait for the restyle.

2026-12-06: console screens built. `ConnectorGuide`: each source's steps, scopes, vault path and field names (never a value), Read the manual, and Check with each line's fix. First-sync progress shows in the setup checklist's connector steps above it. `setup.test.tsx`. No law changes.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
