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
| Status | Done |

## Why

The company's own help and docs sites are invisible to the brain.

## Acceptance criteria

- [x] A space may name public sites (sb-space(5) `sites`); pages in the sitemap are read under the named host and path, paced as first syncs are
- [x] robots.txt is obeyed, and a page that redirects off the named host is skipped
- [x] Pages are open to everyone in the tenant and cited by URL

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Sitemap crawler
- [x] robots.txt and host checks
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: built. A new connector kind `web` (`ask.Kinds`, `manifest.ConnectorKinds`), `web: sites` (`internal/adapters/connectors/sites`) reading every space's sb-space(5) `sites` from their sitemaps, robots.txt obeyed, only under the named host and path, no redirect off the site; pages open to everyone (`sites:everyone`), cited by URL. Deviation: which space holds the pages is its `scope` for `web`, as for any kind; a page with no sitemap `lastmod` is read once. Tested in TestSites and TestReachSupportAndSitesThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
