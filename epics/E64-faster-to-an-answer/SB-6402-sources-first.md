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
| Status | Open |

## Why

People can't read anything while the answer is written, and can't stop one they no longer need.

## Acceptance criteria

- [ ] As soon as the permission check passes, the stream sends the authorised passages (title, owner, first lines) and the web UI shows them
- [ ] **Stop**, or closing the stream, cancels the model call; the tally records what was spent and the trace is marked stopped
- [ ] A stopped answer is never reused or saved

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Sources event
- [ ] Cancel through the context
- [ ] Web UI Stop
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
