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
| Status | Open |

## Why

Evidence for an audit is gathered by hand.

## Acceptance criteria

- [ ] `GET /v1/admin/evidence` and `sb evidence export` make a signed pack for a framework and period
- [ ] The pack holds ids, dates, people and counts, no document text, and `sb evidence verify` checks it
- [ ] Only an admin can make one

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The pack
- [ ] Signing and `sb evidence verify`
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
