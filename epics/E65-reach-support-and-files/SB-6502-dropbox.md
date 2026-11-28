---
title: "SB-6502: Dropbox"
summary: "Many teams keep their files in Dropbox, and the brain can't read it."
---

# SB-6502: Dropbox

| Field | Value |
|---|---|
| Epic | [E65 Reach Support and Files](README.md) |
| Wave / slice | W64 / S64.1 |
| Stories | US-65.1 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-connector(3)`](../../manual/sb-connector.3.md), [`sb-ingest(7)`](../../manual/sb-ingest.7.md) |
| Laws | LAW-01, LAW-03, LAW-13 |
| Depends on | SB-6001, SB-5401 |
| Status | In review |

## Why

Many teams keep their files in Dropbox, and the brain can't read it.

## Acceptance criteria

- [x] A Dropbox Business connector reads the team and member folders an admin names, from a stored cursor, through the existing readers
- [x] Folder and file members resolve to Dropbox groups, and shared links count as wide
- [x] A member the API won't resolve is counted and denies; a deleted file is gone at the next sync

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Dropbox adapter and recorded fake
- [x] Members to ACLs
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: built against a recorded fake (`internal/adapters/connectors/dropbox`, `docs: dropbox`): team and member folders from `list_folder`, file members and groups (inherited too) as the ACL copy, team or public links as wide, and `get_file_metadata` as the member as the live check; an unknown member is Deny. Tested in TestDropbox. In review until `sb prove SB-6502` passes on a real team.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
