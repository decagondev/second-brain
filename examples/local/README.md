# The local company

The synthetic company `make local` seeds (sb-models(7); SB-9203, `docs/runbooks/local.md`).
Every name, number and place in it is made up.

- `tenant.yaml`: the manifest: operations (with a night-shift team), support and finance.
- `share/`: about forty documents read by the folder connector, each folder's readers in its
  `.acl`: the company handbook and operations for everyone, support for the support team,
  the night shift for its team, finance for finance only, and help articles cleared for
  customers.
- `people.json`: who signs in, their groups and what they do.
- `questions.json`: starter questions and the document each one cites, and one the support
  lead must never get finance's answer to. `tests/cell` asks them all through a running cell.
