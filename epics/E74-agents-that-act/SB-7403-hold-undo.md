---
title: "SB-7403: A hold and an undo"
summary: "An act that runs at once leaves no time to stop a mistake, and nothing to reverse it."
---

# SB-7403: A hold and an undo

| Field | Value |
|---|---|
| Epic | [E74 Agents That Act](README.md) |
| Wave / slice | W73 / S73.1 |
| Stories | US-74.1 |
| Manual | [`sb-approvals(7)`](../../manual/sb-approvals.7.md), [`sb-actions(3)`](../../manual/sb-actions.3.md) |
| Laws | LAW-05, LAW-10, LAW-11 |
| Depends on | SB-7401, SB-7405 |
| Status | Open |

## Why

An act that runs at once leaves no time to stop a mistake, and nothing to reverse it.

## Acceptance criteria

- [ ] An act within a grant waits a hold in the fallback's inbox with Stop
- [ ] A tool with an undo has Undo for 7 days
- [ ] The receipt names the head, its person, the grant, the step, the checks and the cites

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `hold_minutes` on grants
- [ ] Declared undo per tool
- [ ] Receipt fields
- [ ] Tests
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
