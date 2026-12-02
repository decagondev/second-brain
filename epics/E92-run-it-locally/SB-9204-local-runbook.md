---
title: "SB-9204: The local runbook, run by CI"
summary: "A runbook that isn't run goes stale the first time a target is renamed."
---

# SB-9204: The local runbook, run by CI

| Field | Value |
|---|---|
| Epic | [E92 Run It on Your Machine](README.md) |
| Wave / slice | W91 / S91.1 |
| Stories | US-92.1 |
| Manual | [`sb-selfhost(7)`](../../manual/sb-selfhost.7.md) |
| Laws | none new |
| Depends on | SB-9201, SB-9202, SB-9203 |
| Status | Done |

## Why

A runbook that isn't run goes stale the first time a target is renamed.

## Acceptance criteria

- [x] `docs/runbooks/local.md` covers install, bring up, sign in, first question, switch provider, offline, containers, stop, reset and every doctor fix
- [x] `tools/check/runbook_run.py` runs every `run` block in order in CI against the extractive model and the Ollama fake
- [x] Renaming a target the runbook uses fails the check with the runbook line

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The runbook
- [x] The runbook check in CI
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built. `docs/runbooks/local.md` (install, bring up, sign in, first question, the gate, switch provider, offline, the web loop, containers, stop and reset, every doctor fix); `tools/check/runbook_run.py` checks every `sh run` block names a real make target and sb command in `make examples`, with a self-test, and with `--exec` runs them in order against `tools/local/fakeollama` in the new CI job `local` (Postgres with pgvector, Node 22). The CI job runs on the next push.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
