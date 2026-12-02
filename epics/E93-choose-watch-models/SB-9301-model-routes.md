---
title: "SB-9301: A model for each job"
summary: "Every job uses the main model or a fixed tier, whether or not it's the right model for that job."
---

# SB-9301: A model for each job

| Field | Value |
|---|---|
| Epic | [E93 Choose and Watch Models](README.md) |
| Wave / slice | W92 / S92.1 |
| Stories | US-93.1 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-models(7)`](../../manual/sb-models.7.md), [`sb-admin(3)`](../../manual/sb-admin.3.md) |
| Laws | LAW-09, LAW-33, LAW-49 (proposed) |
| Depends on | SB-9105, SB-9107 |
| Status | Open |

## Why

Every job uses the main model or a fixed tier, whether or not it's the right model for that job.

## Acceptance criteria

- [ ] `model.routes` maps ask, research, drafts, ingest context, translation, tables and consult to a tier or a named model
- [ ] Each route is gated on its own, falling back to the main model with a health notice
- [ ] `Trace.Route`; `GET /v1/admin/models` lists each route's model, gate and provider

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Routes config and the gateway
- [ ] The admin endpoint
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
