---
title: "SB-9501: The setup checklist"
summary: "An admin can't see which of sb-onboarding(7)'s gates pass without running five commands."
---

# SB-9501: The setup checklist

| Field | Value |
|---|---|
| Epic | [E95 Set Up in an Afternoon](README.md) |
| Wave / slice | W94 / S94.1 |
| Stories | US-95.1 |
| Manual | [`sb-onboarding(7)`](../../manual/sb-onboarding.7.md), [`sb-admin(3)`](../../manual/sb-admin.3.md), [`sb-tenant(1)`](../../manual/sb-tenant.1.md) |
| Laws | LAW-09 |
| Depends on | SB-6004, SB-3102, SB-9107, SB-1803 |
| Status | Done |

## Why

An admin can't see which of sb-onboarding(7)'s gates pass without running five commands.

## Acceptance criteria

- [x] The console opens on sb-onboarding(7)'s steps as live checks until the cell is live
- [x] Each step's state, evidence and fix with a manual anchor, read from health, checks and audit, never ticked by hand
- [x] `GET /v1/admin/setup` and `sb tenant setup` (non-zero while anything fails)

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The setup service
- [x] The console screen and the CLI
- [x] The anchor test
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: server and CLI built. `internal/core/golive` (`Setup`, steps model, each connector, pilot, asked, feedback, verify, live, each with evidence and a fix anchor held to the manual and runbooks by `TestEveryFixPointsSomewhereReal`); the verifier records each run (`api.Verifier.Verified`, `state/setup/verify.json`); `GET /v1/admin/setup`, `GET /v1/cell/setup`, `sb tenant setup` (exit 1 while a step is left). Tested by `TestSetUpInAnAfternoonThroughARunningCell`. The console screen waits for the restyle to merge.

2026-12-06: console screen built. `web/src/Setup.tsx` `SetupChecklist`: each step's state, evidence and fix (a manual section opens in Help; a runbook path is shown), gone once the cell is live. `setup.test.tsx`. No law changes.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
