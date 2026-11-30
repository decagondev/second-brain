---
title: "SB-8002: One job, one lesson"
summary: "Every seat of the same job learns alone from its corrections."
---

# SB-8002: One job, one lesson

| Field | Value |
|---|---|
| Epic | [E80 The Company Learns](README.md) |
| Wave / slice | W79 / S79.1 |
| Stories | US-80.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-evals(7)`](../../manual/sb-evals.7.md) |
| Laws | LAW-06, LAW-35 |
| Depends on | SB-7406, SB-7501 |
| Status | Open |

## Why

Every seat of the same job learns alone from its corrections.

## Acceptance criteria

- [ ] Corrections of the same job are counted together across spaces each month by kind
- [ ] A kind seen in 3 seats is proposed to the job's owner group as a prompt line or eval case
- [ ] Text is quoted only from spaces the reader can open; nothing changes until a release ships it

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Monthly roll-up by job
- [ ] Proposal to `group:TEMPLATE-jobs`
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
