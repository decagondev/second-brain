---
title: "SB-6507: Check and prove the new sources"
summary: "Nothing checks a Box, Dropbox, GitLab or Zendesk setup before the first sync."
---

# SB-6507: Check and prove the new sources

| Field | Value |
|---|---|
| Epic | [E65 Reach Support and Files](README.md) |
| Wave / slice | W64 / S64.2 |
| Stories | US-65.2 |
| Manual | [`sb-selfhost(7)`](../../manual/sb-selfhost.7.md), [`sb(1)`](../../manual/sb.1.md) |
| Laws | LAW-03, LAW-16 |
| Depends on | SB-6001, SB-6501, SB-6502, SB-6503, SB-6504, SB-6506 |
| Status | Open |

## Why

Nothing checks a Box, Dropbox, GitLab or Zendesk setup before the first sync.

## Acceptance criteria

- [ ] `sb selfhost check-connector box|dropbox|gitlab|zendesk|sites` refuses write scopes and names them
- [ ] Each named folder, project, view and site must answer and groups must resolve; each fix is in `docs/runbooks/connectors.md`
- [ ] `sb prove` gains runners for SB-6501 to SB-6506

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] check-connector
- [ ] Runbook sections
- [ ] Prove runners
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
