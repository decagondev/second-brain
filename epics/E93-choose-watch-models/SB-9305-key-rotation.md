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
| Status | Done |

## Why

Changing a provider's key means restarting the cell, and providers' rate-limit headers are ignored.

## Acceptance criteria

- [ ] A 401 re-reads the key once; `sb model rotate` re-reads at once; `env:` keys re-read on SIGHUP
- [ ] A rotated-out key that still answers is reported; the key's age, never the key, on health
- [x] `retry-after` and `x-ratelimit-*` obeyed with backoff

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Key re-reads
- [x] Rate-limit backoff
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built. Keys were already read at every call (SB-9102), so a file or vault key is used from the next call; a 401 or 403 (`ports.ErrKeyRefused`) gets one more try with the key read again; `sb model rotate` reads each key, checks it with one call and prints its source and age (`wire.KeyOf`), and the models view shows the same, never the key; `Retry-After` and `x-ratelimit-reset-*` are waited for (`ports.RateLimitError`, at most a minute). An environment key needs the processes restarted, which rotate says; a SIGHUP can't change a running process's environment, so none is handled. A rotated-out key that still answers isn't detected: the cell keeps no old key to try. Tested in TestRetryAfterIsWaited and TestModelCompareAndRotate.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
