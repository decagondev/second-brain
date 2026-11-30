---
title: "SB-8206: Capture it before they leave"
summary: "When a holder leaves, what only they knew leaves with them."
---

# SB-8206: Capture it before they leave

| Field | Value |
|---|---|
| Epic | [E82 Proven, and What's Missing](README.md) |
| Wave / slice | W81 / S81.2 |
| Stories | US-82.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-identity(7)`](../../manual/sb-identity.7.md) |
| Laws | LAW-12, LAW-14, LAW-29, LAW-30 |
| Depends on | SB-107, SB-1205, SB-6701, SB-7907 |
| Status | Done |

## Why

When a holder leaves, what only they knew leaves with them.

## Acceptance criteria

- [x] A leaving holder gets up to ten questions drafted from the role's gaps
- [x] An answer becomes a draft note only after they confirm it; a steward publishes it
- [x] Their access still ends on time; declining drafts nothing

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Questions on leave or move
- [x] Confirm and draft
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-11-30: built. `ask.Capture`, `captureQuestions`, `draftCapture` from `HandOver` for each leaver still active, `MyCaptures`, `AnswerCapture` (kind `captured`, asked by the leaver), `StewardQuestion.Capture`; `GET /v1/me/capture`, `POST /v1/me/capture/ID`; web `CaptureCard`. A role changing hands (SB-6705) is the trigger; a leaver the directory no longer has gets nothing, as their access has ended. Tested in TestProvenAndMissingThroughARunningCell and web `leaving.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
