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
| Manual | [`sb-selfhost(7)`](../../manual/sb-selfhost.7.md), [`sb-models(7)`](../../manual/sb-models.7.md), [`sb-tour(7)`](../../manual/sb-tour.7.md) |
| Laws | LAW-07, LAW-09, LAW-49 (proposed) |
| Depends on | SB-9103, SB-9104, SB-9107, SB-1508 |
| Status | Done |

## Why

There's no one command that runs the whole system on a machine with a real model and something to ask about.

## Acceptance criteria

- [x] `make local` builds, makes the database, writes `~/.sb-local` with Ollama, `glm-5.2:cloud` and `nomic-embed-text`, gates, seeds and starts every service
- [x] Ollama is found at loopback, the Windows host from WSL, `host.docker.internal` or `SB_OLLAMA`
- [x] A second run changes nothing; another provider without its key stops before starting with the variable named
- [x] `make local-stop` and `make local-reset`

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `tools/local/local.sh` and the make targets
- [x] Finding Ollama
- [x] Provider overrides
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built and run for real on the user's machine (WSL Ubuntu, Windows Ollama 0.40.17 at the host's address 172.20.128.1, found by `find_ollama`): `tools/local/local.sh` and `make local`, `local-stop`, `local-reset`, `local-seed`; `~/.sb-local/cell.json` with `ollama`, `glm-5.2:cloud` (price stated 0) and `nomic-embed-text`; the doctor first, the gate once, the seed, the services. It came up on port 8090 (8080 was taken, which the doctor caught), the picker signed Sam in, ingest embedded the share through Ollama, and Sam's late-shipment question returned the procedure as the first passage. `glm-5.2:cloud` failed the gate (perm-003 and cite-005 cite nothing for a document that names no amounts; cite-008 marks no disagreement; after BUG-0041 was fixed), so under LAW-49 asks give passages until a model passes. `SB_LOCAL_PROVIDER`, `SB_LOCAL_MODEL`, `SB_LOCAL_PRICE`, `SB_LOCAL_GATE=later`, `SB_OLLAMA`, `SB_LOCAL_PORT`. Postgres is reached with `psql` on the maintenance database, so a TCP DSN with a password works as well as the socket.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
