---
title: "SB-7103: The evidence pack"
summary: "Evidence for an audit is gathered by hand."
---

# SB-7103: The evidence pack

| Field | Value |
|---|---|
| Epic | [E71 Prove It Runs](README.md) |
| Wave / slice | W70 / S70.1 |
| Stories | US-71.1 |
| Manual | [`sb-admin(3)`](../../manual/sb-admin.3.md), [`sb(1)`](../../manual/sb.1.md) |
| Laws | LAW-07, LAW-15 |
| Depends on | SB-7101, SB-4707 |
| Status | Done |

## Why

Evidence for an audit is gathered by hand.

## Acceptance criteria

- [x] `GET /v1/admin/evidence` and `sb evidence export` make a signed pack for a framework and period
- [x] The pack holds ids, dates, people and counts, no document text, and `sb evidence verify` checks it
- [x] Only an admin can make one

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The pack
- [x] Signing and `sb evidence verify`
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. `Stewards.Evidence`, `EvidencePack`, `SignPack`/`VerifyPack` (`audit.Signer.SignDocument`, canonical JSON), `GET /v1/admin/evidence` (`api.PackSpan`), `GET /v1/cell/evidence`, `sb evidence export|verify` (`internal/cli/evidence.go`). Tested in TestProveItRunsThroughARunningCell: the pack lists the run, holds no document text, verifies, a changed one doesn't, and a member can't make one.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
