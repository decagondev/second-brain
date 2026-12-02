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
| Manual | [`sb-models(7)`](../../manual/sb-models.7.md), [`sb-citations(7)`](../../manual/sb-citations.7.md), [`sb-observability(7)`](../../manual/sb-observability.7.md) |
| Laws | LAW-07, LAW-14, LAW-34 |
| Depends on | SB-9101, SB-5704 |
| Status | Done |

## Why

A thinking model such as glm-5.2 spends its whole budget reasoning and returns an empty answer, and reasoning text could reach a trace or a log.

## Acceptance criteria

- [x] Thinking is off on every route except the deep tier, in each provider's own form
- [x] Reasoning output in every form is dropped in the adapter and never reaches an answer, a trace or a log; its tokens are costed
- [x] An answer lost to thinking is retried once with thinking off and twice the budget

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Recorded fakes for a reasoning field, reasoning_content, think blocks and Anthropic thinking
- [x] Drop reasoning in each adapter
- [x] The retry
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built. The registry's `ThinkingOff` (`reasoning_effort: none` for Ollama) on every call without an effort; `reasoning` and `reasoning_content` fields, `<think>` blocks (`openaicompat.StripThinking`) and Anthropic thinking blocks dropped in the adapter; a reply that stopped on length having thought is asked once more with thinking off and twice the budget, both calls costed. `modeltest.Fake.Think`. Tested in TestThinkingIsDropped, TestStarvedAnswerIsRetried, TestStripThinking, TestAnthropicThinkingDropped and TestOllamaThroughARunningCell (the reasoning is in no answer, trace or state file).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
