---
title: "SB-9306: The model settings screen"
summary: "Changing a model means editing configuration by hand, with nothing checking the new model first."
---

# SB-9306: The model settings screen

| Field | Value |
|---|---|
| Epic | [E93 Choose and Watch Models](README.md) |
| Wave / slice | W92 / S92.2 |
| Stories | US-93.2 |
| Manual | [`sb-admin(3)`](../../manual/sb-admin.3.md), [`sb-models(7)`](../../manual/sb-models.7.md) |
| Laws | LAW-07, LAW-09, LAW-49 (proposed) |
| Depends on | SB-9301, SB-9303, SB-9304, SB-1505 |
| Status | Done |

## Why

Changing a model means editing configuration by hand, with nothing checking the new model first.

## Acceptance criteria

- [x] `web/src/Models.tsx` shows every route's provider, model, gate, region, data note, health and spend
- [ ] Check runs `sb model check`; Change proposes, gates and applies through the updater on an admin's confirm
- [x] No key field anywhere; the screen names the variable or vault path to set

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The screen
- [ ] Propose, gate and apply
- [x] Web tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built. `web/src/Models.tsx` in the admin console: every route's provider, model, place, data note, gate, key source and age, price, and each provider's calls, errors, rate limits, times and spend; Check (`POST /v1/admin/models/check`) and Propose another model (`POST /v1/admin/models/proposals`, audited, kept under `state/models/proposals/`), which answers the configuration line and the commands that gate and check it. The cell's configuration isn't a manifest the updater applies (SB-1505), so a proposal is applied by an operator with the commands it gives, gated first (LAW-49). No key field. Tested in TestChooseAndWatchModelsThroughARunningCell and the web's Models test.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
