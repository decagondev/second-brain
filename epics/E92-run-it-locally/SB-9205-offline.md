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
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), `sb-models(7)` (new), [`sb-selfhost(7)`](../../manual/sb-selfhost.7.md) |
| Laws | LAW-33, LAW-49 (proposed) |
| Depends on | SB-9201, SB-9103, SB-5705 |
| Status | Open |

## Why

Some people want to try the system with nothing leaving the machine, and today nothing enforces that.

## Acceptance criteria

- [ ] `OFFLINE=1` uses only models whose probe says they run on this machine and sets `model.region: this-machine`
- [ ] A `:cloud` model or remote fallback fails validation offline; a deny-all dialer run makes no connection beyond loopback and the Ollama host
- [ ] A model that fails the gate leaves passages only with a notice; the web shows the offline banner

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Offline configuration
- [ ] The deny-all dialer test
- [ ] The banner
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
