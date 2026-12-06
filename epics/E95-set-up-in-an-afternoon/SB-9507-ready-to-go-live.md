---
title: "SB-9507: Ready to go live"
summary: "Going live is a judgement call, when sb-onboarding(7) already defines the evidence it should rest on."
---

# SB-9507: Ready to go live

| Field | Value |
|---|---|
| Epic | [E95 Set Up in an Afternoon](README.md) |
| Wave / slice | W94 / S94.2 |
| Stories | US-95.2 |
| Manual | [`sb-onboarding(7)`](../../manual/sb-onboarding.7.md), [`sb-tenant(1)`](../../manual/sb-tenant.1.md) |
| Laws | LAW-14, LAW-17 |
| Depends on | SB-9501, SB-9606, SB-9107 |
| Status | Done |

## Why

Going live is a judgement call, when sb-onboarding(7) already defines the evidence it should rest on.

## Acceptance criteria

- [x] `sb tenant ready` and a console card: go or no-go from verify, the eval gate, Gate 1's numbers, freshness, a drill, a gated model, findings and the sample space
- [x] Each blocker with its fix; non-zero on no-go
- [x] `sb tenant live` needs a go, ends the setup checklist and is audited

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The readiness check
- [x] The ready and live commands and the card
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: server and CLI built. `golive.Ready` (verify, model, gate1, fresh, drill on a box, sample), `GET /v1/admin/ready`, `GET /v1/cell/ready`, `sb tenant ready [--findings FILE]` (the findings register is read by the command, since the cell doesn't hold it), `sb tenant live --reason` (`POST /v1/cell/go-live`, `ENOTREADY` on no-go, one audit row, ends the checklist). The console card waits for the restyle.

2026-12-06: console card built: `GoLive` shows go or no-go, every check with its fix, and `sb tenant live` once they pass. `setup.test.tsx`. No law changes.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
