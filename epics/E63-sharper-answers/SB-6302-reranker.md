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
| Status | Done |

## Why

Ranking is fusion of two ranks with no reranker, the one add-on research finds reliably helps.

## Acceptance criteria

- [x] sb-cell(5) `model.rerank` names a gated reranker in region: the `model` profile's llama.cpp server with pinned weights, or a provider's rerank endpoint
- [x] Only the top 50 authorised candidates are reranked, after the live check, and the context is cut from the new order; cost and time are tallied
- [x] A reranker that errors or is over budget leaves fused order and the trace says so; off until a space's proposal carries a comparison

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Rerank port and adapters
- [x] Rerank step after the permission check
- [x] Compose profile weights pinned
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: built. `ports.Reranker`, `internal/adapters/model/rerank` (llama.cpp's `/rerank` and providers' `results` or `data` shapes, standard library), `retrieve.WithReorder` after the live check (a reorder that adds or drops a chunk is ignored), `ask/rerank.go` on the space's `retrieval: [rerank]`, `Trace.Reranked`, sb-cell(5) `model.rerank` with `per_1k_usd` and region checks, the evals job's probe gate `state/evals/rerank-gated`, and the `rerank` compose profile with `make selfhost-rerank`. Deviation: the reranker has its own compose profile beside `model`, like `transcribe`, and its weights aren't in the offline bundle. LAW-01 law test TestLAW01_TheRerankerReadsOnlyWhatTheAskerCanOpen with a self-test; TestTheRerankerOrdersOnlyWhatWasAllowed, TestRerank, TestParseRerank, TestRerankerGateThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
