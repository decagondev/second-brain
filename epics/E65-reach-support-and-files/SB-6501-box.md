---
title: "SB-6501: Box"
summary: "Many companies keep their files in Box, and the brain can't read it."
---

# SB-6501: Box

| Field | Value |
|---|---|
| Epic | [E65 Reach Support and Files](README.md) |
| Wave / slice | W64 / S64.1 |
| Stories | US-65.1 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-connector(3)`](../../manual/sb-connector.3.md), [`sb-ingest(7)`](../../manual/sb-ingest.7.md) |
| Laws | LAW-01, LAW-03, LAW-13 |
| Depends on | SB-6001, SB-5401, SB-6101 |
| Status | Open |

## Why

Many companies keep their files in Box, and the brain can't read it.

## Acceptance criteria

- [ ] A Box connector reads the folders sb-cell(5) names through the existing readers, with collaborations resolved to Box groups and users mapped by email
- [ ] Deletes and permission changes come from the enterprise event stream; a company-wide or open shared link counts as wide
- [ ] Built against a recorded fake with the standard library; a real run stays In review until `sb prove`

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Box adapter and recorded fake
- [ ] Collaborations to ACLs
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
