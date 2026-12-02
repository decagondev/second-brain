---
title: "SB-9207: The same stack in containers"
summary: "The container path and the local path pick models differently, so what works on one may not on the other."
---

# SB-9207: The same stack in containers

| Field | Value |
|---|---|
| Epic | [E92 Run It on Your Machine](README.md) |
| Wave / slice | W91 / S91.2 |
| Stories | US-92.2 |
| Manual | [`sb-selfhost(7)`](../../manual/sb-selfhost.7.md), [`sb-cell(5)`](../../manual/sb-cell.5.md) |
| Laws | LAW-07, LAW-33 |
| Depends on | SB-9201, SB-1602, SB-1710 |
| Status | Open |

## Why

The container path and the local path pick models differently, so what works on one may not on the other.

## Acceptance criteria

- [ ] `make selfhost` takes `SB_MODEL_PROVIDER=ollama` and reaches Ollama at `host.docker.internal` with `make local`'s defaults and seed
- [ ] `make selfhost-smoke` passes with the Ollama provider on Docker Desktop; the llama.cpp `model` profile stays

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Compose and the model choice
- [ ] Smoke with Ollama
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
