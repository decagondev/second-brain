---
title: "SB-7401: Grants"
summary: "Every agent only drafts, so a person still reads, edits and sends every piece of work by hand."
---

# SB-7401: Grants

| Field | Value |
|---|---|
| Epic | [E74 Agents That Act](README.md) |
| Wave / slice | W73 / S73.1 |
| Stories | US-74.1 |
| Manual | [`sb-approvals(7)`](../../manual/sb-approvals.7.md), [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-04, LAW-05, LAW-15, LAW-39 (proposed) |
| Depends on | SB-7001, SB-7203, SB-4401 |
| Status | Open |

## Why

Every agent only drafts, so a person still reads, edits and sends every piece of work by hand.

## Acceptance criteria

- [ ] A signed grant lets one head take one action within limits for at most 90 days, each act audited with the grant's id
- [ ] Anything outside a grant takes the one-payload approval; money, people decisions, legal commitments and confidential posts are never grantable
- [ ] Withdrawing a grant stops its acts within 10 seconds

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `cell_docs` kind `grant`, signed in the web app
- [ ] Tool bus path for granted acts
- [ ] Never-grantable checks in code
- [ ] LAW-39 law test `laws/law39.go`; `make proofs` (approvals model)
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
