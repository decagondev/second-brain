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
| Status | Open |

## Why

An answer is a 7 to 32 second wait with nothing on screen.

## Acceptance criteria

- [ ] `POST /v1/questions` with `Accept: text/event-stream` streams the steps and ends with the checked answer and its cites as one event; without it, today's response
- [ ] The web UI shows the steps; Slack, Mattermost and Teams post one message and edit it in place
- [ ] LAW-34: no event before the citation check carries answer text

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Server-sent events
- [ ] Web UI steps
- [ ] Chat apps edit in place
- [ ] LAW-34
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
