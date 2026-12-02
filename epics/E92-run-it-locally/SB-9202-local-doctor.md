---
title: "SB-9202: A doctor for the local stack"
summary: "When the local stack fails, the cause (Ollama on loopback only, a model not pulled, no pgvector) is hard to see."
---

# SB-9202: A doctor for the local stack

| Field | Value |
|---|---|
| Epic | [E92 Run It on Your Machine](README.md) |
| Wave / slice | W91 / S91.1 |
| Stories | US-92.1 |
| Manual | [`sb(1)`](../../manual/sb.1.md), [`sb-selfhost(7)`](../../manual/sb-selfhost.7.md) |
| Laws | LAW-07 |
| Depends on | SB-9201, SB-2605 |
| Status | Done |

## Why

When the local stack fails, the cause (Ollama on loopback only, a model not pulled, no pgvector) is hard to see.

## Acceptance criteria

- [x] `sb local doctor` checks networking, Ollama's address and binding, models, Postgres, pgvector, ports, Go, Node and disk
- [x] Each failure prints one fix naming an anchor in `docs/runbooks/local.md`
- [x] A test holds every fix's anchor to the runbook

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The checks
- [x] Fix lines and the anchor test
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built. `sb local doctor` (`internal/cli/local.go`, `Doctor`): WSL and Ollama's address and binding, the model pulled, where it runs and that it answers with thinking off, the embedder, a hosted provider's key variable, Postgres, pgvector, both ports, Go 1.24, Node 22 and 2 GB of disk; each failure one fix and a `docs/runbooks/local.md` anchor. Tested in TestDoctor (each failure fixture) and TestEveryLocalFixIsInTheRunbook; run for real (it caught port 8080 in use).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
