---
title: "SB-6401: See it working"
summary: "An answer is a 7 to 32 second wait with nothing on screen."
---

# SB-6401: See it working

| Field | Value |
|---|---|
| Epic | [E64 Faster to an Answer](README.md) |
| Wave / slice | W63 / S63.1 |
| Stories | US-64.1 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-01, LAW-14, LAW-34 |
| Depends on | SB-6301, SB-6302 |
| Status | Done |

## Why

An answer is a 7 to 32 second wait with nothing on screen.

## Acceptance criteria

- [x] `POST /v1/ask` with `Accept: text/event-stream` streams the steps and ends with the checked answer and its cites as one event; without it, today's response
- [x] The web UI shows the steps; Slack, Mattermost and Teams post one message and edit it in place
- [x] LAW-34: no event before the citation check carries answer text

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Server-sent events
- [x] Web UI steps
- [x] Chat apps edit in place
- [x] LAW-34
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: built. `ask/progress.go` (`Step`, `WithProgress`, `ReportStep`, the stepper), `retrieve.WithMark`, steps from the rewrite, search, live check, reranker and compose; `POST /v1/ask` with `Accept: text/event-stream` in `api/stream.go`, events masked one by one by `api.MaskOut`'s `streamMasker`; the web UI's `StepsView`; Slack edits its reply once (`MsgWriting`). LAW-34 law test `TestLAW34_NothingShowsBeforeItsChecked` with `TestSelfSourcesBeforeTheCheckAreCaught`. Deviations: the endpoint is `POST /v1/ask` (the plan said `/v1/questions`, which is the stewards' queue); Mattermost and Teams keep *Looking that up…* until the answer, since their replies can't be edited through the response URL. Tested in TestStepsSourcesAndStop, TestMaskOutStreams, TestProgressEditsOnceInPlace, TestStreamingSuggestAndTimeThroughARunningCell and faster.test.tsx.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
