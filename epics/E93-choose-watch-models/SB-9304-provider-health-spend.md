---
title: "SB-9304: Providers' health and spend"
summary: "Health and spend are for the model as a whole, so a struggling or costly provider hides behind the others."
---

# SB-9304: Providers' health and spend

| Field | Value |
|---|---|
| Epic | [E93 Choose and Watch Models](README.md) |
| Wave / slice | W92 / S92.2 |
| Stories | US-93.2 |
| Manual | [`sb-observability(7)`](../../manual/sb-observability.7.md), [`sb-admin(3)`](../../manual/sb-admin.3.md), [`sb-cell(5)`](../../manual/sb-cell.5.md) |
| Laws | LAW-15, LAW-49 (proposed) |
| Depends on | SB-9105, SB-9106 |
| Status | Done |

## Why

Health and spend are for the model as a whole, so a struggling or costly provider hides behind the others.

## Acceptance criteria

- [x] Health `model.providers`: latency, errors, rate limits, failovers and last success per provider
- [x] `GET /v1/admin/costs/providers`; `model.providers.NAME.cap_usd` stops calls at the cap, fails over and tells the operator

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Per-provider metrics
- [x] Spend and caps
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built. `gateway.Stats`, shared by every gateway of the cell: calls, errors, rate limits, p50 and p95 over the last 200 calls, last success, the month's spend kept in `state/models/spend-MONTH.json`, sb-cell(5) `model.providers.NAME.cap_usd` (unavailable at the cap so the next fallback answers, `provider_cap` alert once); health `model.providers`, `GET /v1/admin/costs/providers`. Tested in TestProviderStatsAndCaps and TestChooseAndWatchModelsThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
