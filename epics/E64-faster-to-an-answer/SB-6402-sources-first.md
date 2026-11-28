---
title: "SB-6402: Sources first, and Stop"
summary: "People can't read anything while the answer is written, and can't stop one they no longer need."
---

# SB-6402: Sources first, and Stop

| Field | Value |
|---|---|
| Epic | [E64 Faster to an Answer](README.md) |
| Wave / slice | W63 / S63.1 |
| Stories | US-64.1 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-ask(3)`](../../manual/sb-ask.3.md) |
| Laws | LAW-01, LAW-26 |
| Depends on | SB-6401, SB-5603 |
| Status | Done |

## Why

People can't read anything while the answer is written, and can't stop one they no longer need.

## Acceptance criteria

- [x] As soon as the permission check passes, the stream sends the authorised passages (title, owner, first lines) and the web UI shows them
- [x] **Stop**, or closing the stream, cancels the model call; the tally records what was spent and the trace is marked stopped
- [x] A stopped answer is never reused or saved

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Sources event
- [x] Cancel through the context
- [x] Web UI Stop
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: built. The `sources` step carries the allowed passages as `SourceCard`s; **Stop** aborts the stream (`AskStopped`), `composeOrPassages` returns `ErrStopped` when the asker's context ended, and the trace is kept with `Stopped` and no claims, outside the conversation and reuse. Tested in TestStepsSourcesAndStop and faster.test.tsx.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
