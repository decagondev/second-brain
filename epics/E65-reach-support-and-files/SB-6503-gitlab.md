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
| Status | In review |

## Why

Engineering teams on GitLab get none of what GitHub teams get.

## Acceptance criteria

- [x] A GitLab connector (gitlab.com or self-managed) reads the named projects' wikis, READMEs, docs, issues and merge requests with comments
- [x] Access follows project and group membership (reporters and above on private projects; internal projects to everyone signed in)
- [x] `on: [pr-opened, ticket-filed]` and fix drafts work on GitLab, from the next sync or a webhook verified with its secret token

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] GitLab adapter and recorded fake
- [x] Membership to ACLs
- [x] Work events and webhook
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: built against a recorded fake (`internal/adapters/connectors/gitlab`, `code: gitlab`, `connectors.code.projects`): READMEs and docs files by last commit, wiki pages by their text, issues and merge requests with comments and `Status:`/`Labels:` lines; public projects open to anyone, internal to any user, private to reporters and above; merge requests are `PROJECT/pulls/N`, so `on: [pr-opened]` works as on GitHub; `POST /hooks/gitlab` with `X-Gitlab-Token`. Deviation: fix drafts (SB-4206) stay with the review list as before; GitLab issues are `code`, like GitHub's, so `ticket-filed` stays with the tickets kind. Tested in TestGitLab. In review until `sb prove SB-6503` passes on a real GitLab.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
