---
title: "SB-9305: Rotate a key without a restart"
summary: "Changing a provider's key means restarting the cell, and providers' rate-limit headers are ignored."
---

# SB-9305: Rotate a key without a restart

| Field | Value |
|---|---|
| Epic | [E93 Choose and Watch Models](README.md) |
| Wave / slice | W92 / S92.2 |
| Stories | US-93.2 |
| Manual | [`sb(1)`](../../manual/sb.1.md), [`sb-models(7)`](../../manual/sb-models.7.md), [`sb-observability(7)`](../../manual/sb-observability.7.md) |
| Laws | LAW-07 |
| Depends on | SB-9102 |
| Status | Open |

## Why

Changing a provider's key means restarting the cell, and providers' rate-limit headers are ignored.

## Acceptance criteria

- [ ] A 401 re-reads the key once; `sb model rotate` re-reads at once; `env:` keys re-read on SIGHUP
- [ ] A rotated-out key that still answers is reported; the key's age, never the key, on health
- [ ] `retry-after` and `x-ratelimit-*` obeyed with backoff

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Key re-reads
- [ ] Rate-limit backoff
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
