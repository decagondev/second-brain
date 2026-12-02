---
title: "SB-9201: One command on your machine"
summary: "There's no one command that runs the whole system on a machine with a real model and something to ask about."
---

# SB-9201: One command on your machine

| Field | Value |
|---|---|
| Epic | [E92 Run It on Your Machine](README.md) |
| Wave / slice | W91 / S91.1 |
| Stories | US-92.1 |
| Manual | [`sb-selfhost(7)`](../../manual/sb-selfhost.7.md), `sb-models(7)` (new), [`sb-tour(7)`](../../manual/sb-tour.7.md) |
| Laws | LAW-07, LAW-09, LAW-49 (proposed) |
| Depends on | SB-9103, SB-9104, SB-9107, SB-1508 |
| Status | Open |

## Why

There's no one command that runs the whole system on a machine with a real model and something to ask about.

## Acceptance criteria

- [ ] `make local` builds, makes the database, writes `~/.sb-local` with Ollama, `glm-5.2:cloud` and `nomic-embed-text`, gates, seeds and starts every service
- [ ] Ollama is found at loopback, the Windows host from WSL, `host.docker.internal` or `SB_OLLAMA`
- [ ] A second run changes nothing; another provider without its key stops before starting with the variable named
- [ ] `make local-stop` and `make local-reset`

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `tools/local/local.sh` and the make targets
- [ ] Finding Ollama
- [ ] Provider overrides
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
