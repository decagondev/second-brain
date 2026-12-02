---
title: "SB-9206: Change the web, see it"
summary: "Changing the web UI against a running cell means rebuilding and signing in by hand each time."
---

# SB-9206: Change the web, see it

| Field | Value |
|---|---|
| Epic | [E92 Run It on Your Machine](README.md) |
| Wave / slice | W91 / S91.2 |
| Stories | US-92.2 |
| Manual | [`sb-idp(1)`](../../manual/sb-idp.1.md), [`sb-tour(7)`](../../manual/sb-tour.7.md) |
| Laws | LAW-09 |
| Depends on | SB-9201, SB-9203 |
| Status | Done |

## Why

Changing the web UI against a running cell means rebuilding and signing in by hand each time.

## Acceptance criteria

- [x] `make local-web` runs Vite with hot reload proxied to the local api
- [x] The development IdP shows a picker of seeded people; 404 on any other IdP and 403 from a non-loopback address

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `make local-web`
- [x] The sign-in picker
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built. `make local-web` (Vite on 127.0.0.1:5173, `/v1`, `/login` and `/logout` proxied to the local cell); the development IdP's picker at `/dev/pick` (`tools/devidp/pick.go`), with `--people`, `--ids` and `--cell`, loopback only and never in demo mode. Tested in TestPicker and used for real.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
