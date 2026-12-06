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
| Status | Done |

## Why

When something's wrong, members have no way to see whether it's them or the system.

## Acceptance criteria

- [x] `/status` says whether asking, search and each chat app work, and each of the person's sources' freshness in plain words
- [x] Only sources in the person's spaces; no host, version or error text
- [x] Linked from the error component and Help, with the current notice

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The status endpoint
- [x] The page
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: the server side built. `internal/core/status` turns the probe, the model's state, a tenant kill switch, the chat apps the cell has and the person's own sources' sync records into plain words; `GET /v1/status` for anyone signed in (TestTheStatusPage). The `/status` page, and its links from the error component and Help, wait for the restyle.

2026-12-06: the page built. `/status` (`web/src/Status.tsx`, routed in `main.tsx`; the cell already serves index.html there) shows asking, search, each chat app and the person's sources with their state and words, and the notice; linked from every error and from Help. `setup.test.tsx`. No law changes.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
