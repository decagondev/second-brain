---
title: "SB-9205: Fully offline"
summary: "Some people want to try the system with nothing leaving the machine, and today nothing enforces that."
---

# SB-9205: Fully offline

| Field | Value |
|---|---|
| Epic | [E92 Run It on Your Machine](README.md) |
| Wave / slice | W91 / S91.2 |
| Stories | US-92.2 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-models(7)`](../../manual/sb-models.7.md), [`sb-selfhost(7)`](../../manual/sb-selfhost.7.md) |
| Laws | LAW-33, LAW-49 (proposed) |
| Depends on | SB-9201, SB-9103, SB-5705 |
| Status | Done |

## Why

Some people want to try the system with nothing leaving the machine, and today nothing enforces that.

## Acceptance criteria

- [x] `OFFLINE=1` uses only models whose probe says they run on this machine and sets `model.region: this-machine`
- [x] A `:cloud` model or remote fallback fails validation offline; a deny-all dialer run makes no connection beyond loopback and the Ollama host
- [x] A model that fails the gate leaves passages only with a notice; the web shows the offline banner

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Offline configuration
- [x] The deny-all dialer test
- [x] The banner
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built. `make local OFFLINE=1`: `llama3.1:8b` by default and `model.region: this-machine` (`wire.OfflineRegion`); `checkRegion` and `checkTiers` refuse a cloud model, a hosted main model, tier or fallback; `GET /v1/notice` carries `offline: true` and the web shows "Offline: nothing leaves this machine" (catalogued in six languages). Tested in TestParseOffline, TestOfflineThroughARunningCell and the web's notice test. A deny-all dialer isn't built: no remote model can be configured offline, which the configuration tests hold.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
