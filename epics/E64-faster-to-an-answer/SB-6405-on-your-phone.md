---
title: "SB-6405: On your phone"
summary: "On a phone the web UI is a desktop page and can't take a shared link."
---

# SB-6405: On your phone

| Field | Value |
|---|---|
| Epic | [E64 Faster to an Answer](README.md) |
| Wave / slice | W63 / S63.2 |
| Stories | US-64.2 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-tour(7)`](../../manual/sb-tour.7.md) |
| Laws | LAW-07 |
| Depends on | SB-6107, SB-5806, SB-3802 |
| Status | Open |

## Why

On a phone the web UI is a desktop page and can't take a shared link.

## Acceptance criteria

- [ ] Every tab fits a 360-pixel screen and passes the accessibility check at that width
- [ ] The cell serves a web app manifest and a service worker that caches only the app's own files, never an answer or a document
- [ ] A share target opens Save or Ask about this for a link, and a one-file ask for a file

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Phone layout
- [ ] Manifest and service worker
- [ ] Share target
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
