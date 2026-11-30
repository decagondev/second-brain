---
title: "SB-7605: Write documents as drafts"
summary: "An agent's document can only be pasted by hand into the place it belongs."
---

# SB-7605: Write documents as drafts

| Field | Value |
|---|---|
| Epic | [E76 Act Wherever the Work Is](README.md) |
| Wave / slice | W75 / S75.2 |
| Stories | US-76.2 |
| Manual | [`sb-connector(3)`](../../manual/sb-connector.3.md), [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-ask(3)`](../../manual/sb-ask.3.md) |
| Laws | LAW-04, LAW-28, LAW-39 |
| Depends on | SB-7405, SB-4706, SB-5901, SB-6201 |
| Status | Open |

## Why

An agent's document can only be pasted by hand into the place it belongs.

## Acceptance criteria

- [ ] `doc-draft` creates a document in a space's `drafts_folder` on Drive, SharePoint or Confluence, with the AI mark
- [ ] The drafts folder isn't retrieved until a person moves a document out of it, and the mark stays
- [ ] Undo trashes the draft, and writing outside the drafts folder is `EPERM`

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] sb-space(5) `drafts_folder`
- [ ] Drive, Graph and Confluence draft adapters and fakes
- [ ] Retrieval excludes the drafts folder
- [ ] Undo to the trash
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
