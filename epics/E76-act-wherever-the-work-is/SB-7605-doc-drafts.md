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
| Status | In review |

## Why

An agent's document can only be pasted by hand into the place it belongs.

## Acceptance criteria

- [x] `doc-draft` creates a document in a space's `drafts_folder` on Drive, SharePoint or Confluence, with the AI mark
- [x] The drafts folder isn't retrieved until a person moves a document out of it, and the mark stays
- [x] Undo trashes the draft, and writing outside the drafts folder is `EPERM`

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] sb-space(5) `drafts_folder`
- [x] Drive, Graph and Confluence draft adapters and fakes
- [x] Retrieval excludes the drafts folder
- [x] Undo to the trash
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

2026-11-30: built against a recorded fake. `doc-draft`, sb-space(5) `drafts_folder` (`manifest.draftsChecks` refuses one inside the space's scope, so nothing there is retrieved), `toolChecks` refusing a target outside the folder. In review: real Drive, SharePoint and Confluence accounts.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
