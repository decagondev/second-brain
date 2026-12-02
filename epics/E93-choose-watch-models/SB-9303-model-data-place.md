---
title: "SB-9303: Where each model's data goes"
summary: "Nobody can see at a glance which models run on the machine and which send the company's passages elsewhere."
---

# SB-9303: Where each model's data goes

| Field | Value |
|---|---|
| Epic | [E93 Choose and Watch Models](README.md) |
| Wave / slice | W92 / S92.1 |
| Stories | US-93.1 |
| Manual | [`sb-models(7)`](../../manual/sb-models.7.md), [`sb-admin(3)`](../../manual/sb-admin.3.md) |
| Laws | LAW-33, LAW-49 (proposed) |
| Depends on | SB-9101, SB-9103, SB-5007, SB-5001, SB-4606 |
| Status | Open |

## Why

Nobody can see at a glance which models run on the machine and which send the company's passages elsewhere.

## Acceptance criteria

- [ ] Each model labelled on this machine or the provider's cloud with its region, and what the provider says it keeps, confirmed by the operator
- [ ] Shown on the inventory, the AI usage page and each answer's How
- [ ] An off-machine model is never labelled local; an unconfirmed field reads not stated

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Labels from the registry and probes
- [ ] Inventory, usage page and How
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
