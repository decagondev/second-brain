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
| Status | Open |

## Why

Health and spend are for the model as a whole, so a struggling or costly provider hides behind the others.

## Acceptance criteria

- [ ] Health `model.providers`: latency, errors, rate limits, failovers and last success per provider
- [ ] `GET /v1/admin/costs/providers`; `model.providers.NAME.cap_usd` stops calls at the cap, fails over and tells the operator

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Per-provider metrics
- [ ] Spend and caps
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
