---
title: "SB-7003: Decide by consent"
summary: "Teams that decide by consent have no way to run it in the brain."
---

# SB-7003: Decide by consent

| Field | Value |
|---|---|
| Epic | [E70 Decide and Change](README.md) |
| Wave / slice | W69 / S69.1 |
| Stories | US-70.1 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-29 |
| Depends on | SB-7002 |
| Status | Done |

## Why

Teams that decide by consent have no way to run it in the brain.

## Acceptance criteria

- [x] A proposal with `mode: consent`, allowed only where its row says so, passes on its date with no reasoned objection
- [x] An objection goes to the author to Answer or Amend, at most 3 rounds, then to the decider
- [x] The decision note says it passed by consent and how many were asked

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Consent mode
- [x] Objection rounds
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. `mode: consent` only where the chart's row allows it; objections to the author's own queue (`Stewards.toAuthor`), `AnswerObjections` (answer or amend, at most `MaxConsentRounds`), withdraw on input, `passByConsent`. Deviation: objections are named to the author and the decider, since they must be answered; LAW-36 covers the health check only. Tested in TestDecideAndChangeThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
