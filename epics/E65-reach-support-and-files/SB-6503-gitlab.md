---
title: "SB-6503: GitLab"
summary: "Engineering teams on GitLab get none of what GitHub teams get."
---

# SB-6503: GitLab

| Field | Value |
|---|---|
| Epic | [E65 Reach Support and Files](README.md) |
| Wave / slice | W64 / S64.1 |
| Stories | US-65.1 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-connector(3)`](../../manual/sb-connector.3.md), [`sb-space(5)`](../../manual/sb-space.5.md) |
| Laws | LAW-01, LAW-09, LAW-13 |
| Depends on | SB-5301, SB-4206 |
| Status | Open |

## Why

Engineering teams on GitLab get none of what GitHub teams get.

## Acceptance criteria

- [ ] A GitLab connector (gitlab.com or self-managed) reads the named projects' wikis, READMEs, docs, issues and merge requests with comments
- [ ] Access follows project and group membership (reporters and above on private projects; internal projects to everyone signed in)
- [ ] `on: [pr-opened, ticket-filed]` and fix drafts work on GitLab, from the next sync or a webhook verified with its secret token

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] GitLab adapter and recorded fake
- [ ] Membership to ACLs
- [ ] Work events and webhook
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
