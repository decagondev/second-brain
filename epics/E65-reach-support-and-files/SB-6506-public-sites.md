---
title: "SB-6506: The company's public sites"
summary: "The company's own help and docs sites are invisible to the brain."
---

# SB-6506: The company's public sites

| Field | Value |
|---|---|
| Epic | [E65 Reach Support and Files](README.md) |
| Wave / slice | W64 / S64.2 |
| Stories | US-65.2 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-connector(3)`](../../manual/sb-connector.3.md), [`sb-ingest(7)`](../../manual/sb-ingest.7.md) |
| Laws | LAW-09, LAW-13 |
| Depends on | SB-6004 |
| Status | Open |

## Why

The company's own help and docs sites are invisible to the brain.

## Acceptance criteria

- [ ] A space may name public sites (sb-space(5) `sites`); pages in the sitemap are read under the named host and path, paced as first syncs are
- [ ] robots.txt is obeyed, and a page that redirects off the named host is skipped
- [ ] Pages are open to everyone in the tenant and cited by URL

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Sitemap crawler
- [ ] robots.txt and host checks
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
