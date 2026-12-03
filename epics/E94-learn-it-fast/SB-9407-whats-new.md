---
title: "SB-9407: What's new"
summary: "After an update nobody learns what changed for them, so new features go unused."
---

# SB-9407: What's new

| Field | Value |
|---|---|
| Epic | [E94 Learn It in Minutes](README.md) |
| Wave / slice | W93 / S93.2 |
| Stories | US-94.2 |
| Manual | [`sb-release(7)`](../../manual/sb-release.7.md), [`sb-ask(3)`](../../manual/sb-ask.3.md) |
| Laws | LAW-09 |
| Depends on | SB-5106, SB-9405 |
| Status | Open |

## Why

After an update nobody learns what changed for them, so new features go unused.

## Acceptance criteria

- [ ] Changelog lines carry an `audience:`; `GET /v1/whats-new` gives a person the lines for their roles
- [ ] Features behind a rollout show only to people it's on for
- [ ] Shown once per person, in Help and on the Answer tab

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The changelog's audience field and its check
- [ ] The endpoint and seen state
- [ ] Web tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
