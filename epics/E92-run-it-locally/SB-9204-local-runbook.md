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
| Status | Open |

## Why

A runbook that isn't run goes stale the first time a target is renamed.

## Acceptance criteria

- [ ] `docs/runbooks/local.md` covers install, bring up, sign in, first question, switch provider, offline, containers, stop, reset and every doctor fix
- [ ] `tools/check/runbook_run.py` runs every `run` block in order in CI against the extractive model and the Ollama fake
- [ ] Renaming a target the runbook uses fails the check with the runbook line

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The runbook
- [ ] The runbook check in CI
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
