---
title: "SB-9005: Write tools ready for real vendors"
summary: "SB-8203 waits on sandbox accounts, and running it should then take one command."
---

# SB-9005: Write tools ready for real vendors

| Field | Value |
|---|---|
| Epic | [E90 Make It Solid](README.md) |
| Wave / slice | W89 / S89.2 |
| Stories | US-90.1 |
| Manual | [`sb-connector(3)`](../../manual/sb-connector.3.md), [`sb-selfhost(7)`](../../manual/sb-selfhost.7.md) |
| Laws | LAW-39, LAW-42 |
| Depends on | SB-8203, SB-6002, SB-6507 |
| Status | Open |

## Why

SB-8203 waits on sandbox accounts, and running it should then take one command.

## Acceptance criteria

- [ ] A recording of each write tool's calls and `sb prove write --vendor NAME` runners
- [ ] Write scopes in `sb selfhost check-connector`
- [ ] `docs/runbooks/sandboxes.md` lists the free developer accounts and where each secret goes

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Recordings
- [ ] Prove runners
- [ ] check-connector write scopes
- [ ] Sandbox runbook
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-hardening-wave).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
