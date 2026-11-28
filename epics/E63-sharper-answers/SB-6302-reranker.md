---
title: "SB-6302: A reranker"
summary: "Ranking is fusion of two ranks with no reranker, the one add-on research finds reliably helps."
---

# SB-6302: A reranker

| Field | Value |
|---|---|
| Epic | [E63 Sharper Answers](README.md) |
| Wave / slice | W62 / S62.1 |
| Stories | US-63.1 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-evals(7)`](../../manual/sb-evals.7.md) |
| Laws | LAW-01, LAW-06, LAW-33 |
| Depends on | SB-305, SB-1710, SB-6307 |
| Status | Open |

## Why

Ranking is fusion of two ranks with no reranker, the one add-on research finds reliably helps.

## Acceptance criteria

- [ ] sb-cell(5) `model.rerank` names a gated reranker in region: the `model` profile's llama.cpp server with pinned weights, or a provider's rerank endpoint
- [ ] Only the top 50 authorised candidates are reranked, after the live check, and the context is cut from the new order; cost and time are tallied
- [ ] A reranker that errors or is over budget leaves fused order and the trace says so; off until a space's proposal carries a comparison

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Rerank port and adapters
- [ ] Rerank step after the permission check
- [ ] Compose profile weights pinned
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
