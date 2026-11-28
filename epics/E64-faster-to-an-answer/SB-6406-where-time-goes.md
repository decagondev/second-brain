---
title: "SB-6406: Where the time goes"
summary: "Health shows how slow answers are but not which step is slow."
---

# SB-6406: Where the time goes

| Field | Value |
|---|---|
| Epic | [E64 Faster to an Answer](README.md) |
| Wave / slice | W63 / S63.2 |
| Stories | US-64.2 |
| Manual | [`sb-observability(7)`](../../manual/sb-observability.7.md), [`sb-admin(3)`](../../manual/sb-admin.3.md) |
| Laws | LAW-07 |
| Depends on | SB-3205, SB-6401 |
| Status | Done |

## Why

Health shows how slow answers are but not which step is slow.

## Acceptance criteria

- [x] Each trace records milliseconds per step (rewrite, search, permission check, rerank, model, cite check, compose)
- [x] Health and the weekly report show the 95th percentile per step this week and last, and name the step that grew most when answer time warns
- [x] `GET /v1/admin/answer-time` returns the same, counts only

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Per-step timing in the trace
- [x] Health, report and admin endpoint
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: built. `Trace.Times` by `ask.TimeParts`, `health.AnswerPartsFrom`, health and report `answer_parts`, `GET /v1/admin/answer-time`, the context view's `times`. Tested in TestAnswerParts, TestStepsSourcesAndStop and TestStreamingSuggestAndTimeThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
