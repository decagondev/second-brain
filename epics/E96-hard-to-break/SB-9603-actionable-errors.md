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
| Status | Open |

## Why

The web shows some errors as bare messages, with no remedy, link or trace to quote.

## Acceptance criteria

- [ ] One error component: the registry's remedy in the person's language, the manual link and the trace id with Copy
- [ ] Every registry code has a remedy in every catalogue language
- [ ] `web/src/errors.test.tsx` renders every code; an unexpected 500 shows the generic remedy, never its body

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [ ] Remedies in every catalogue
- [ ] The error component everywhere
- [ ] The test over the registry
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: waits for the restyle, as decided: the error component and the catalogue's remedies are web work. The registry is ready for it: `EPREFLIGHT` and `ENOTREADY` are in sb-errors(7) with remedies.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
