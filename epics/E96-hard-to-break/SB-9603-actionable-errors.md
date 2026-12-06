---
title: "SB-9603: Errors people can act on"
summary: "The web shows some errors as bare messages, with no remedy, link or trace to quote."
---

# SB-9603: Errors people can act on

| Field | Value |
|---|---|
| Epic | [E96 Hard to Break](README.md) |
| Wave / slice | W95 / S95.1 |
| Stories | US-96.1 |
| Manual | [`sb-errors(7)`](../../manual/sb-errors.7.md), [`sb-ask(3)`](../../manual/sb-ask.3.md) |
| Laws | LAW-07 |
| Depends on | SB-006, SB-2301 |
| Status | Done |

## Why

The web shows some errors as bare messages, with no remedy, link or trace to quote.

## Acceptance criteria

- [x] One error component: the registry's remedy in the person's language, the manual link and the trace id with Copy
- [x] Every registry code has a remedy in every catalogue language
- [x] `web/src/errors.test.tsx` renders every code; an unexpected 500 shows the generic remedy, never its body

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Remedies in every catalogue
- [x] The error component everywhere
- [x] The test over the registry
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: waits for the restyle, as decided: the error component and the catalogue's remedies are web work. The registry is ready for it: `EPREFLIGHT` and `ENOTREADY` are in sb-errors(7) with remedies.

2026-12-06: built. `web/src/ErrorBox.tsx`: the code's message and remedy in the person's language, the trace with Copy, What this error means (sb-errors(7) in Help) and Is it me or the system? (`/status`). `i18n/index.ts` has every registry code; an unknown code or an answer with no code shows the generic remedy, never its body. Documents uses it too. `errors.test.tsx` reads every code from sb-errors(7). LAW-07 unchanged (no body is shown).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
