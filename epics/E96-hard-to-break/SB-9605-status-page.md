---
title: "SB-9605: A status page for members"
summary: "When something's wrong, members have no way to see whether it's them or the system."
---

# SB-9605: A status page for members

| Field | Value |
|---|---|
| Epic | [E96 Hard to Break](README.md) |
| Wave / slice | W95 / S95.2 |
| Stories | US-96.2 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-observability(7)`](../../manual/sb-observability.7.md) |
| Laws | LAW-01, LAW-09 |
| Depends on | SB-3207, SB-9603 |
| Status | Open |

## Why

When something's wrong, members have no way to see whether it's them or the system.

## Acceptance criteria

- [ ] `/status` says whether asking, search and each chat app work, and each of the person's sources' freshness in plain words
- [ ] Only sources in the person's spaces; no host, version or error text
- [ ] Linked from the error component and Help, with the current notice

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The status endpoint
- [ ] The page
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
