---
title: "SB-7904: Stale sources slow an agent down"
summary: "A procedure past its review date or superseded still drives an agent's acts at full autonomy."
---

# SB-7904: Stale sources slow an agent down

| Field | Value |
|---|---|
| Epic | [E79 Agents That Know the Company](README.md) |
| Wave / slice | W78 / S78.2 |
| Stories | US-79.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-ingest(7)`](../../manual/sb-ingest.7.md) |
| Laws | LAW-26, LAW-39 |
| Depends on | SB-7903, SB-2705, SB-4505, SB-2801 |
| Status | Open |

## Why

A procedure past its review date or superseded still drives an agent's acts at full autonomy.

## Acceptance criteria

- [ ] A step or act relying on a stale, superseded or retired source becomes a draft whatever the grant
- [ ] The source's owner is told once with the agent and step waiting on it
- [ ] Reviewing, replacing or republishing restores the step at the next run; the control room shows held steps

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Freshness check before an act or step
- [ ] Owner notice
- [ ] Control room line
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
