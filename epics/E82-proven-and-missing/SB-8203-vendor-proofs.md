---
title: "SB-8203: Write tools proven on real vendors"
summary: "The write tools for HubSpot, the support desks, documents and the code hosts run against test stand-ins only."
---

# SB-8203: Write tools proven on real vendors

| Field | Value |
|---|---|
| Epic | [E82 Proven, and What's Missing](README.md) |
| Wave / slice | W81 / S81.1 |
| Stories | US-82.1 |
| Manual | [`sb-connector(3)`](../../manual/sb-connector.3.md), [`sb-actions(3)`](../../manual/sb-actions.3.md) |
| Laws | LAW-15, LAW-39, LAW-42 |
| Depends on | SB-7603, SB-7604, SB-7605, SB-7606, SB-6001, SB-6002 |
| Status | Open |

## Why

The write tools for HubSpot, the support desks, documents and the code hosts run against test stand-ins only.

## Acceptance criteria

- [ ] Every write tool has a recording from a sandbox that replays in `make check`
- [ ] `sb prove` has a runner for each, refusing an undeclared scope
- [ ] ADR-0026 names HubSpot's write scopes

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Recordings for each vendor
- [ ] Prove runners
- [ ] ADR-0026
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-11-30: ADR-0026 proposed: each write tool's narrowest scope, a write credential apart from the read connector's, one standard-library adapter per vendor, recorded on a sandbox and proved with `sb prove`. The rest waits: the cell runs every vendor write tool as one recorded tool (`wire.VendorTools`), so there is nothing yet to record against a sandbox; each adapter is built when its sandbox account exists.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
