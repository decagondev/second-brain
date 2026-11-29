---
title: "SB-7206: How we did it last time"
summary: "Every new piece of work starts from nothing, even when the department solved the same thing last week."
---

# SB-7206: How we did it last time

| Field | Value |
|---|---|
| Epic | [E72 Agents That Follow the Book](README.md) |
| Wave / slice | W71 / S71.3 |
| Stories | US-72.3 |
| Manual | [`sb-spaces(7)`](../../manual/sb-spaces.7.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-01, LAW-14, LAW-28 |
| Depends on | SB-7204, SB-4905 |
| Status | Open |

## Why

Every new piece of work starts from nothing, even when the department solved the same thing last week.

## Acceptance criteria

- [ ] An accepted work item drafts a `type: precedent` note the person publishes, marked as AI-written
- [ ] A new item of the same kind searches its precedents first and cites the one it followed
- [ ] A precedent whose sources changed is marked stale and not followed

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Precedent drafts on accept
- [ ] A precedent retrieval pass
- [ ] Stale marks through source-changed
- [ ] Tests
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
