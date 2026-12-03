---
title: "sb-tenant(1)"
man: "1"
summary: Check, apply and verify a tenant manifest.
---

# sb-tenant(1)

## NAME

sb-tenant — validate a manifest, make a cell match it, and prove the laws hold on real data

## SYNOPSIS

```text
sb tenant check  FILE
sb tenant apply  FILE [--plan] [--cell URL]
sb tenant verify FILE [--law LAW-nn]... [--sample N] [--cell URL] [--foreign FILE]
sb tenant retention --plan [--days N] (--cell URL | --tenant T)
sb tenant init FILE --template small|services|regulated
sb tenant templates
sb tenant setup (--cell URL | --tenant T)
sb tenant ready (--cell URL | --tenant T) [--findings FILE]
sb tenant live  (--cell URL | --tenant T) --reason TEXT [--findings FILE]
```

## DESCRIPTION

These three verbs are the whole onboarding story.

**check** parses and validates `FILE` against [sb-tenant(5)](sb-tenant.5.md). It needs no network and changes nothing. A valid file prints `FILE: ok` and exits 0. Otherwise errors go to standard output in compiler format, `file:line:col: field: message`, one per line and sorted by position, so editors and agents can jump to them. A count line (`N errors`) follows, and the command exits 1 with `EMANIFEST` on standard error. With `--json` it prints `{"file": …, "errors": [{"line", "col", "field", "message"}]}` and the same exit status. An unreadable `FILE` is a usage error (exit 2).

**apply** makes the tenant's cell match `FILE`. It creates the cell if it doesn't exist (database, index, vault namespace, KMS key, queue, region pin), enables connectors and agents, and loads approval rules. Apply is **idempotent**: running it twice with the same file changes nothing the second time. It is **resumable**: if interrupted, run it again. `--plan` prints what would change and exits.

**Against a running cell** (SB-1506): with `--cell URL`, after the control plane's apply, `sb tenant apply` sends the checked manifest to the cell, `POST /v1/cell/manifest` with the control plane's identity (`SB_TOKEN`). The cell checks it again, builds every part from it (connectors, agents, workflows and duties, spaces and barriers, retention, budget) and swaps them in whole, so a request sees one manifest or the other, never a mix. It syncs its spaces registry, and refuses with `EHOLD`, changing nothing, if a space a legal hold covers would go; it applies an Identity Platform cell's `groups`; it rewrites the manifest file its configuration names, so a restart runs the same one; and it writes a `config` audit row with the manifest's SHA-256. The same manifest twice changes nothing the second time. A change of `idp` needs the cell restarted with the new manifest (`EMANIFEST`). `--plan` and `--cell` don't go together.

Immutable fields (`tenant`, `region`) can't be changed by apply; changing them is a new tenant. A plan that would change `region` fails with `EMANIFEST`.

**How apply works.** Apply computes the plan, then enacts it one change at a time, in plan order. For a new cell, it first stamps the cell from the template into the account named by the cell's custody record (`placement`, [sb-factory(7)](sb-factory.7.md)); the cell is recorded in the registry only after every resource exists. Each later change is recorded in the registry as soon as it is enacted. Before and after each step, apply writes a journal entry (tenant, apply id, step, change, `start` or `done`), never content or secrets. If apply stops at any point, running it again plans only what is left and finishes the job. When there is nothing to do, apply prints `apply: no changes` and writes nothing: no resources, no registry record, no journal entry.

Apply prints each change as it is enacted, in the plan format, and ends with `apply: A added, C changed, R removed`. With `--json` it prints the plan it enacted. **Workflows wait for their evals.** A plan that adds or changes a workflow is refused as a whole, before any step runs, unless that workflow's eval record says it passed. The record is `evals/<tenant>/<workflow>.json` in the control plane, written by `python3 -m evals run --tenant-dir tenants/<tenant> --model … --record FILE` (sb-eval(1)), and it must be at most 30 days old. A missing, failed, stale or unreadable record is `EEVAL` (exit 1) and names the workflow (SB-410). Errors from the registry or the placement are `EUNAVAIL` (exit 7). The changes enacted before the error stay recorded, so a rerun resumes.

**The plan.** `--plan` checks `FILE` as `check` does, reads the tenant's applied state from the control-plane registry, and prints the difference resource by resource. It changes nothing and exits 0, whether or not there are changes. If the registry can't be reached, or its answer can't be read, the plan fails with `EUNAVAIL` (exit 7). It never assumes the tenant has no cell, because that would plan a second one.

| Resource | Name | Shown as |
|---|---|---|
| `cell` | tenant | `cell acme-logistics (region eu)` |
| `setting` | `channel`, `idp`, `retention_days`, `budget_usd_month`, `pilot_group` | `setting channel = stable` |
| `connector` | kind | `connector docs (sharepoint, read-only)`; `read-write` if a workflow writes to it |
| `exclude` | kind | `exclude chat (#hr-*, #legal-*)` |
| `agent` | name | `agent ask` |
| `workflow` | name | `workflow ticket-update (approval group:it-leads)` |
| `space` | name | `space finance (template finance, label restricted, members group:finance, stewards group:finance-leads, agents ask, retention 365, scope docs /Finance/**)` ([sb-space(5)](sb-space.5.md)); every field after the template's defaults are filled in |
| `barrier` | the two groups, sorted | `barrier group:deal-team-orion / group:everyone` |

Lines start with `+` (add), `~` (change, showing the old value after `was`) or `-` (remove), in the order of the table, then by name. The last line is `plan: A to add, C to change, R to remove`, or `plan: no changes`. With `--json` the plan is `{"tenant": …, "changes": [{"op", "kind", "name", "attrs", "was"}], "add": A, "change": C, "remove": R}`, with `op` one of `add`, `change`, `remove`. The same manifest and the same applied state always give the same plan, byte for byte.

**verify** runs law checks against the tenant's real data and users, without printing any content:

| Check | What it does |
|---|---|
| LAW-01 | Samples users and questions; asserts every citation is openable by the asker **and that the source was asked** |
| LAW-02 | Issues adversarial queries using another tenant's known document ids; expects `ETENANT` or no results |
| LAW-03 | Injects a timeout on one connector; expects every chunk from it to be dropped |
| LAW-14 | Asserts every claim is cited or labelled `uncited` |
| Evals | Runs the tenant's golden questions (`sb-eval(5)`) |

Any check that returns *unknown* counts as a **fail**.

`--law LAW-17` runs the access-path check in sb-factory(7), Access paths, exactly. It is the same check as `sb factory access`.

How verify decides the other laws, exactly (SB-601):

- **Sampling.** Users are drawn from the directory and questions from the titles of indexed documents, `--sample` of each pairing (default 50), with a seed printed in the report so a run can be repeated. Nothing about a document but its id and version is ever printed.
- **LAW-01.** For every citation in every sampled answer, verify asks the source **again, live**, whether the asker may open that document now. It also checks that the answer's own decision list shows the source was asked. A citation the source doesn't allow, or one with no recorded live check, fails.
- **LAW-02.** Verify takes document ids that belong to **other** tenants (from the control plane's registry, ids only) and asks for them by id and by text. Any result that cites one fails.
- **LAW-03.** Verify makes one connector time out and asks again. Any citation from that connector fails.
- **LAW-14.** Every claim of every sampled answer must have a citation or be labelled `uncited`.
- **Report.** One line per law: `pass`, `fail` or `unknown`, with counts only. The exit status is 0 only if every law passes. `unknown` (for example, no users to sample) is a failure.

- **Start here (SB-1706).** For every space with `start_here`, verify checks each item live as each sampled member of the space. An item no member can open, or one whose document isn't indexed, is reported as `START` `fail` with the space and the item's position, never its title or text.

Verify runs against a cell through the same `verify.Target` interface whether the cell is local or deployed. Against a deployed cell, `sb tenant verify FILE --cell URL` posts the request to the cell's **verifier endpoint** (sb-runtime(7), Endpoints), which runs the checks inside the cell and returns only the report. Inside the cell the checks sample the directory's active users and the opening words of indexed documents, ask through the cell's own ask path, check every citation live at the source, and inject LAW-03's timeout into a copy of the agent's connectors only, so no other answer is affected (SB-1508). The caller authenticates with the control plane's identity (`SB_TOKEN`). The local cell (`tools/evalcell --verify`) runs the same checks over a fixture world.

**retention --plan** (SB-1905) prints what the cell's nightly retention job would delete, by kind, with the records kept by a legal hold counted apart: `GET /v1/admin/retention/plan` (sb-admin(3)), which deletes nothing. `--days N` is the run `N` days from now (default 0, tonight's). It needs an operator's token in `SB_TOKEN`. With `--json` it prints the cell's answer. Without `--plan` it is a usage error: the job itself runs only in the cell, on its schedule.

```text
$ sb tenant retention --plan --days 30 --cell https://cell.acme.example
The retention job in 30 days deletes records from before 2026-01-22T03:00:00Z:
  conversations      40
  feedback           11
  traces             120
  total              171
Kept by a legal hold: 7
```

## OPTIONS

| Option | Meaning |
|---|---|
| `--plan` | (apply) Show the diff only |
| `--law LAW-nn` | (verify) Run only the given law; repeatable |
| `--sample N` | (verify) Users × questions sampled (default 50) |
| `--foreign FILE` | (verify) A JSON list of other tenants' document ids for LAW-02, until the control-plane client reads them from the registry (SB-105); without it LAW-02 is `unknown` |
| `--cell URL` | (apply, verify) The running cell's base URL, e.g. `https://api-gamma-prod-7731.a.run.app`; its verifier endpoint answers |
| `--json` | Machine output |

### Starting and going live (SB-9501, SB-9502, SB-9507)

`init` writes a company template's commented manifest to FILE (sb-onboarding(7), Company templates), and never over a file that exists; `templates` lists the templates. Each passes `check` as written.

`setup` prints the setup checklist of a running cell, one step a line with its evidence and fix, and exits 1 while any step is left. `ready` prints the go or no-go and exits 1 on no-go; `--findings FILE` (by default `security/findings.yaml` when it is there) adds a check that no critical or high finding is open. `live` runs the same check, refuses with `ENOTREADY` on a no-go, and otherwise marks the cell live with `--reason` in one audit row. All three talk to the cell as the control plane (`SB_TOKEN`), like `retention`.

## EXIT STATUS

0 success · 1 invalid manifest, apply failed, or any law failed or unknown · 2 usage · 3 not permitted · 7 unavailable. See [sb(1)](sb.1.md).

## LAWS

[LAW-01](sb-laws.7.md#law-01), [LAW-02](sb-laws.7.md#law-02), [LAW-03](sb-laws.7.md#law-03), [LAW-14](sb-laws.7.md#law-14), [LAW-16](sb-laws.7.md#law-16).

## EXAMPLES

```text
$ sb tenant check acme.yaml
acme.yaml:2:1: version: field not allowed; pick a channel (stable|testing) instead
acme.yaml:9:3: workflows[0]: "ticket-update" needs an approval rule; add approval: { ticket-update: group:<name> }
2 errors

$ sb tenant apply acme.yaml --plan
+ cell acme-logistics (region eu)
+ setting budget_usd_month = 1000
+ setting channel = stable
+ setting idp = oidc://login.acme.example
+ setting retention_days = 365
+ connector chat (slack, read-only)
+ connector docs (sharepoint, read-only)
+ agent ask
plan: 8 to add, 0 to change, 0 to remove

$ sb tenant apply acme.yaml --plan     # later: tickets, drafts and one workflow added
~ setting budget_usd_month = 1500 (was 1000)
+ connector tickets (jira, read-write)
+ agent draft-reply
+ workflow ticket-update (approval group:it-leads)
plan: 3 to add, 1 to change, 0 to remove

$ sb tenant verify acme.yaml
LAW-01  pass   50/50 sampled answers, 212 citations, source asked for all
LAW-02  pass   40 adversarial queries, 0 cross-tenant results
LAW-03  pass   chat timeout injected, 0 chat chunks used
LAW-14  pass   612 claims: 571 cited, 41 labelled uncited, 0 unlabelled
evals   pass   golden 38/40 (threshold 36)
verify: 5 passed, 0 failed
```

## SEE ALSO

[sb-tenant(5)](sb-tenant.5.md), [sb-onboarding(7)](sb-onboarding.7.md), [sb-laws(7)](sb-laws.7.md)
