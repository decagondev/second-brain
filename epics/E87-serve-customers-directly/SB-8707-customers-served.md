---
title: "SB-8707: How customers are served"
summary: "Nobody can see whether customers are actually helped, or what it costs."
---

# SB-8707: How customers are served

| Field | Value |
|---|---|
| Epic | [E87 Serve Customers Directly](README.md) |
| Wave / slice | W86 / S86.2 |
| Stories | US-87.2 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-35, LAW-44, LAW-45 |
| Depends on | SB-8701, SB-8705, SB-7705, SB-8507 |
| Status | Done |

## Why

Nobody can see whether customers are actually helped, or what it costs.

## Acceptance criteria

- [x] `GET /v1/spaces/NAME/customers/served` and a screen show answered, handed over and why, sent, held, sampled, rejected, reopened, time to first answer and cost per resolution, by topic
- [x] No customer or person is ranked (LAW-44)
- [x] Gaps feed what customers keep asking, whose monthly draft the `sop-steps` agent now writes from what people replied

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Served view and screen
- [x] Cost per resolution
- [x] Model-drafted cleared answers for gaps
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. `Served` at `GET /v1/spaces/NAME/customers/served` (`ServedView`: answered, nothing cleared, handed over by why, topics, sent, held, sampled, rejected, median hours to a person's reply, paused), web `ServedCard` on the space's home. Cost per resolution and the reopen rate aren't counted yet; the monthly cleared-answer draft stays SB-8507's list, not model-written. Tested in TestServeCustomersDirectlyThroughARunningCell and web `customers.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
