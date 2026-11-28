---
title: "SB-6403: Suggestions as you type"
summary: "The ask box suggests nothing, so people retype questions and miss documents they could open at once."
---

# SB-6403: Suggestions as you type

| Field | Value |
|---|---|
| Epic | [E64 Faster to an Answer](README.md) |
| Wave / slice | W63 / S63.1 |
| Stories | US-64.1 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-01 |
| Depends on | SB-1701, SB-2405, SB-3307, SB-6107 |
| Status | Open |

## Why

The ask box suggests nothing, so people retype questions and miss documents they could open at once.

## Acceptance criteria

- [ ] After three characters the ask box suggests up to eight titles the person can open, their recent and saved questions, and the space's suggested questions
- [ ] Keyboard-only and screen reader names as in SB-6107
- [ ] No model call, and nothing typed is kept or traced

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Suggest endpoint
- [ ] Ask box
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
