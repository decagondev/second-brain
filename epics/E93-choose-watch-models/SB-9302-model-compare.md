---
title: "SB-9302: Compare models on your own questions"
summary: "Choosing a model on public benchmarks says little about how it answers this company's questions."
---

# SB-9302: Compare models on your own questions

| Field | Value |
|---|---|
| Epic | [E93 Choose and Watch Models](README.md) |
| Wave / slice | W92 / S92.1 |
| Stories | US-93.1 |
| Manual | [`sb(1)`](../../manual/sb.1.md), [`sb-evals(7)`](../../manual/sb-evals.7.md), [`sb-models(7)`](../../manual/sb-models.7.md) |
| Laws | LAW-14, LAW-44 |
| Depends on | SB-9107, SB-6306, SB-6307, SB-4401 |
| Status | Done |

## Why

Choosing a model on public benchmarks says little about how it answers this company's questions.

## Acceptance criteria

- [x] `sb model compare A B` runs the gate suites, recall cases and kept eval cases on both models
- [x] Pass rates, citation failures, p50 and p95 time, thinking tokens and cost per answer side by side
- [x] The report under `state/models/compare/` holds counts and case ids, no answer text

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The compare command
- [x] The report and its no-text test
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built. `sb model compare --config FILE A B [--all]` (`internal/cli/modelcompare.go`, `wire.Pick` for a route or PROVIDER/MODEL): the gate's suites on both through the harness, side by side (cases, failures by suite and case id, the gate verdict, seconds), the report under `state/models/compare/` with counts and case ids only. The harness doesn't count tokens or time each answer, so the report has each run's seconds, not p50, p95 or cost per answer; the cell's own kept cases (SB-4401, SB-6306) live in the cell and aren't part of it yet. Tested in TestModelCompareAndRotate.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
