---
title: "SB-9104: Thinking models handled"
summary: "A thinking model such as glm-5.2 spends its whole budget reasoning and returns an empty answer, and reasoning text could reach a trace or a log."
---

# SB-9104: Thinking models handled

| Field | Value |
|---|---|
| Epic | [E91 Any Model, One Gateway](README.md) |
| Wave / slice | W90 / S90.1 |
| Stories | US-91.1 |
| Manual | `sb-models(7)` (new), [`sb-citations(7)`](../../manual/sb-citations.7.md), [`sb-observability(7)`](../../manual/sb-observability.7.md) |
| Laws | LAW-07, LAW-14, LAW-34 |
| Depends on | SB-9101, SB-5704 |
| Status | Open |

## Why

A thinking model such as glm-5.2 spends its whole budget reasoning and returns an empty answer, and reasoning text could reach a trace or a log.

## Acceptance criteria

- [ ] Thinking is off on every route except the deep tier, in each provider's own form
- [ ] Reasoning output in every form is dropped in the adapter and never reaches an answer, a trace or a log; its tokens are costed
- [ ] An answer lost to thinking is retried once with thinking off and twice the budget

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Recorded fakes for a reasoning field, reasoning_content, think blocks and Anthropic thinking
- [ ] Drop reasoning in each adapter
- [ ] The retry
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
