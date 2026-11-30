---
title: "SB-7802: Undocumented duties proposed to their holder"
summary: "A responsibility with nothing written down shows as a gap, and nobody is asked to write it down."
---

# SB-7802: Undocumented duties proposed to their holder

| Field | Value |
|---|---|
| Epic | [E78 Finish the Staff](README.md) |
| Wave / slice | W77 / S77.1 |
| Stories | US-78.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-space(5)`](../../manual/sb-space.5.md) |
| Laws | LAW-14, LAW-29 |
| Depends on | SB-7502, SB-4003, SB-7206 |
| Status | Open |

## Why

A responsibility with nothing written down shows as a gap, and nobody is asked to write it down.

## Acceptance criteria

- [ ] A `gap` responsibility is proposed once to its holder as a procedure draft by `sop-steps`, citing its precedents
- [ ] Nothing changes until the holder publishes it; publishing moves coverage once the gate passes
- [ ] A dismissed proposal isn't made again for 90 days

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Gap sweep in the business tick
- [ ] `sop-steps` draft with the responsibility and precedents
- [ ] Dismiss and quiet period
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
