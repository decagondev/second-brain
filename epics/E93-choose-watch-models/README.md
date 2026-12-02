---
title: "E93 Choose and Watch Models"
summary: "An operator picks the right model for each job on the company's own evidence, sees where each model's data goes, watches every provider's health and spend, rotates keys without a restart, and changes models from one screen without typing a key into it."
---

# E93: Choose and Watch Models

> An operator picks the right model for each job on the company's own evidence, sees where each model's data goes, watches every provider's health and spend, rotates keys without a restart, and changes models from one screen without typing a key into it.

**Waves:** W92 · **Tickets:** 6 · **Stories:** 2

Planned 2026-12-02 after W89, with the user. The concept is in [34-any-model-local.md](../../docs/34-any-model-local.md). Every ticket keeps to the rules there and in earlier waves: no new service the cell must run, no new store, no new Go module, compare reports with counts and case ids only, a provider's data practices stated by the operator and never assumed, and no key field anywhere in the web.

## User stories

- **US-93.1**: As an *operator* or a *decider*, I want a model for each job chosen on our own questions, and where each model's data goes, so that the company spends on the models that earn it and knows what leaves the building. Delivered by SB-9301, SB-9302, SB-9303.
- **US-93.2**: As an *operator* or an *admin*, I want each provider's health and spend, keys rotated without a restart and one screen to change models, so that running models is routine. Delivered by SB-9304, SB-9305, SB-9306.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S92.1 | Choose | A model for each job, Compare models on your own questions, Where each model's data goes | SB-9301, SB-9302, SB-9303 |
| S92.2 | Watch | Providers' health and spend, Rotate a key without a restart, The model settings screen | SB-9304, SB-9305, SB-9306 |

## Exit gate

- [x] Every route's model is gated on its own and named in the trace
- [x] A compare report holds no answer text; the inventory labels every model's place and never calls an off-machine model local
- [ ] A reached provider cap and a rotated key each work without a restart
- [x] Every law test still green; no new store, service or Go module

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-9301](SB-9301-model-routes.md) | W92 / S92.1 | A model for each job | LAW-09, LAW-33, LAW-49 (proposed) |
| [SB-9302](SB-9302-model-compare.md) | W92 / S92.1 | Compare models on your own questions | LAW-14, LAW-44 |
| [SB-9303](SB-9303-model-data-place.md) | W92 / S92.1 | Where each model's data goes | LAW-33, LAW-49 (proposed) |
| [SB-9304](SB-9304-provider-health-spend.md) | W92 / S92.2 | Providers' health and spend | LAW-15, LAW-49 (proposed) |
| [SB-9305](SB-9305-key-rotation.md) | W92 / S92.2 | Rotate a key without a restart | LAW-07 |
| [SB-9306](SB-9306-models-screen.md) | W92 / S92.2 | The model settings screen | LAW-07, LAW-09, LAW-49 (proposed) |

## Decisions for the user

Approved by the user on 2026-12-02 ([34-any-model-local.md](../../docs/34-any-model-local.md#decisions-for-the-user)), every recommended decision.
