---
title: "sb(1)"
man: "1"
summary: The Second Brain command-line tool.
---

# sb(1)

## NAME

sb — operate Second Brain tenants, kill switches, audit, releases and evals

## SYNOPSIS

```text
sb [--json] [--tenant NAME] [--endpoint URL] COMMAND [ARGS]

sb tenant  check|apply|verify FILE
sb tenant  retention --plan [--days N] (--cell URL | --tenant T)
sb tenant  init|templates ...          (sb-tenant(1), company templates)
sb tenant  setup|ready|live (--cell URL | --tenant T) ...   (sb-tenant(1), going live)
sb space   init FILE --template NAME --members GROUP…   (sb-space(1))
sb space   templates
sb space   add-sample|remove-sample (--cell URL | --tenant T)   (sb-space(1), the sample space)
sb space   diff FILE --idp-snapshot SNAPSHOT [--json]
sb space   scope-report (--cell URL | --tenant T) [--json]
sb tree    move FILE SPACE --to PARENT --plan [--write OUT]   (sb-space(1), tree)
sb tree    merge FILE FROM INTO --plan [--write OUT]
sb index   prune [--dry-run] [--reason TEXT] (--cell URL | --tenant T)   (sb-admin(3), index leftovers)
sb index   refresh CITE --reason TEXT (--cell URL | --tenant T)      (sb-admin(3), index refresh)
sb retrieval compare --space NAME --with rerank|exact (--cell URL | --tenant T) [--json]   (sb-eval(1))
sb kill    agent|connector|space|tenant [NAME] --reason TEXT
sb unkill  agent|connector|space|tenant [NAME] --reason TEXT
sb audit   verify|tail|export
sb release status|promote|rollback|notes   (maintainers; notes: --from DIR --to DIR)
sb agents  lint [--root DIR]             (sb-agents(7), Lint)
sb agents  record NAME [--tenant T | --cell URL] [--out DIR] [--key ed25519:PUB]  (sb-agents(7), An agent's record)
sb inventory export [--tenant T | --cell URL] [--out DIR] [--key ed25519:PUB]  (sb-admin(3), Inventory)
sb evidence export [--framework NAME] [--from YYYY-MM-DD] [--to YYYY-MM-DD] [--tenant T | --cell URL] [--out DIR] [--key ed25519:PUB]  (sb-admin(3), Evidence)
sb evidence verify FILE [--key ed25519:PUB]  (sb-admin(3), Evidence)
sb rollout list|hold|release [FEATURE] [--tenant T | --cell URL]  (sb-release(7), Feature rollouts)
sb factory status|handoff|access|detach|verify-export  (factory operators and tenant owners, sb-factory(1))
sb eval    run|gate|diff
sb selfhost doctor [--facts FILE]        (a self-hosted box, sb-selfhost(7))
sb selfhost verify-bundle DIR --trusted ed25519:KEY|--cosign-identity ID [--channel stable]
sb selfhost check-proxy URL | --file FILE
sb selfhost check-dsn FILE [--service OUT]
sb selfhost preflight --config FILE [--to RELEASE]   (sb-selfhost(7), Before an upgrade)
sb selfhost check-email HOST:PORT [--ca FILE]
sb selfhost check-notify --to EMAIL (--cell URL | --tenant T)
sb selfhost check-chat --slack TOKENFILE [--api URL] | --mattermost URL --token-file FILE [--team ID]
sb selfhost check-microsoft --config FILE [--vault DIR] [--mailbox ADDR]... [--probe ADDR]   (docs/runbooks/microsoft.md)
sb selfhost check-atlassian --config FILE [--vault DIR]   (docs/runbooks/atlassian.md)
sb selfhost check-connector box|dropbox|gitlab|zendesk|sites --config FILE [--vault DIR]   (docs/runbooks/connectors.md)
sb cell check-config FILE [--vault DIR]...
sb config explain KEY   (a key's row from sb-cell(5), sb-tenant(5) or sb-space(5))
sb model check --config FILE [--route NAME]   (sb-models(7))
sb model gate --config FILE [--route NAME] [--all]   (sb-models(7), The gate)
sb model compare --config FILE A B [--all]   (sb-models(7), Comparing models)
sb model rotate --config FILE [--route NAME]   (sb-models(7), Keys and rate limits)
sb local doctor [--ollama URL] [--dsn DSN] [--port N] [--provider P] [--model M] [--embed M] [--offline]   (docs/runbooks/local.md)
sb local seed --cell URL --scim-token-file FILE --people FILE --ids FILE
sb prove   TICKET --config FILE [--vault DIR] [--out DIR] [--person EMAIL] [--mailbox ADDR]... [--probe ADDR] [--facts FILE] [--ca FILE]
sb prove   --verify FILE [--key ed25519:PUB] | --list
sb record  graph --config FILE [--vault DIR] --out FILE [--person EMAIL] [--mailbox ADDR]
sb record  mcp --config FILE --server NAME [--vault DIR] --out FILE
sb selfhost retire-statement --tenant T --export FILE (--anchor-seed FILE --check | --cell-key KEY --host H --destroyed TEXT... [--kept TEXT]... --out FILE)
sb selfhost verify-retirement FILE --key ed25519:KEY
sb secrets scan [--known PATH]... PATH...   (sb-observability(7))
sb backup keygen --public FILE --private FILE   (sb-selfhost(7), Sealed off-box copies)
sb backup seal --to PUBFILE [--out FILE] FILE
sb backup open --key KEYFILE [--out FILE] FILE.sealed
sb backup push --to s3://BUCKET/PREFIX --keys FILE [--as NAME] FILE   (sb-selfhost(7), Off-box copies to S3)
sb backup pull --from s3://BUCKET/PREFIX --keys FILE --out DIR NAME...
sb backup list --from s3://BUCKET/PREFIX --keys FILE [SUB]
sb backup check --to s3://BUCKET/PREFIX --keys FILE
sb recovery split --tenant T --out DIR [--custodian N=NAME]... ARCHIVE   (sb-selfhost(7), The recovery kit)
sb recovery join --kit KIT.sealed --out FILE SHARE...
sb version
```

## DESCRIPTION

`sb` is a single static binary. It's the only tool a company's IT team needs to onboard and operate a tenant, and the same tool maintainers use for releases.

Every command:

- prints human-readable output by default, and one JSON document with `--json`;
- uses the stable exit codes below, so scripts and agents can branch on them;
- writes nothing locally except `~/.config/sb/credentials` (an OIDC device-flow token);
- is audited server-side when it changes anything.

`sb index prune --dry-run` prints the index's leftovers by cite (`GET /v1/admin/index/leftovers`): documents their source no longer lists, and chunks no space holds. Without `--dry-run` it removes the documents their source no longer lists, which needs `--reason` and is audited (`POST /v1/admin/index/prune`; SB-2905). It never touches a document its source still lists, so chunks no space holds are only listed.

`sb index refresh CITE --reason TEXT` re-reads one document from its source now (`POST /v1/admin/index/refresh`; SB-3202) and prints its version and whether it changed, or that it was removed because the source no longer has it. Audited; admins only.

`sb retrieval compare --space NAME --with rerank|exact` runs a space's kept test questions without and with a retrieval setting and prints recall and cost on each side (`POST /v1/admin/retrieval/compare`; SB-6307), so a steward's proposal to turn it on can carry the result (sb-eval(1)). Admins only; nothing in the index changes.

`sb prove TICKET --config FILE` runs that ticket's acceptance criteria against the real system the cell's configuration names, reading only (SB-6001). It covers SB-5901 to SB-5907 (Microsoft 365: `--person` someone to check access, groups and a calendar for, `--mailbox` each shared mailbox, `--probe` a mailbox that must be refused), SB-2603 (the Mattermost bot), SB-2601 (the mail server; `--ca` the company's CA), SB-6201, SB-6202 and SB-6204 (Confluence, Atlassian groups and Jira, with `--person`), SB-6501 to SB-6506 (Box, Dropbox, GitLab, Zendesk, its support views and public sites, with `--person`), SB-8004 (out of office: `--person`'s next 30 days through Graph, counting the events that say they are away and those with an end; SB-8202) and SB-1605 (a self-hosted box: `--facts` from `tools/selfhost/facts.sh`); `sb prove --list` prints them. It writes `state/proofs/TICKET-YYYYMMDD-HHMMSS.json` (or under `--out`), signed with the cell's anchor key as a document of kind `proof`, as an agent's record is (sb-agents(7)): each criterion's fixed name, pass or fail, counts, milliseconds and up to 20 ids hashed with a key made for that proof and never kept. A proof holds no document text, no name and no unhashed id, and one that would is refused before signing. A missing input fails the criteria that need it. It exits 1 when any criterion fails. `sb prove --verify FILE [--key ed25519:PUB]` checks a proof's content rules, hash and signature. A proof doesn't change a ticket: a person moves a ticket from In review by attaching its proof to the Progress section. SB-2005 and SB-2105 post to Mattermost, so a person proves them by hand.

`sb record graph --config FILE --out FILE` runs a fixed script of reads against a real Microsoft 365 sandbox (each drive's delta, the first file and its permissions, `--person`'s groups, manager and next 30 days of calendar, where an out-of-office event says `showAs: oof` (SB-8202), `--mailbox`'s delta) and writes a recording in the recorded fakes' format (SB-6002): every string replaced by one of the same shape and length, the same value always by the same replacement, every address by a person at `acme-logistics`, `beta-freight` or `gamma-parts`, and keys, numbers and the protocol's fixed values kept. The recording is scanned before it is written, against the vault's values and secrets' shapes, and any address that isn't a placeholder person refuses it (`ELAW`, nothing written). `internal/adapters/msgraph/testdata/recording.json` is the recording the Graph fake is tested against: the fake must answer every step with at least the recording's fields, of the same types.

`sb record mcp --config FILE --server NAME --out FILE` lists the tools of the cell config's `mcp_tools` server NAME (sb-cell(5); SB-7607) and writes their names and input schemas only, never a description or annotation: the recording `mcp_tools[].recording` names, which every declared tool, and its undo, must be listed in with exactly its declared schema before the cell starts. It is scanned like `sb record graph`'s.

`sb selfhost check-microsoft --config FILE` checks a cell's Microsoft 365 setup (SB-6003): the app registration gets a token; every application permission it holds only reads (any other is named and fails); with `Mail.Read`, each shared mailbox the manifest names (and `--mailbox`) reads, and the `--probe` mailbox, such as a person's own, is refused (without `--probe` the access policy can't be confirmed, which fails); each drive in `microsoft.drives` answers; and the tenant's sensitivity labels `labels.microsoft` doesn't map are listed by id, with how many. Each failure names its section of `docs/runbooks/microsoft.md`. It reads only and prints no secret.

`sb selfhost check-atlassian --config FILE` checks a cell's Confluence and Jira setup (SB-6203): the API token signs in; its account holds no Jira write permission (creating, editing, deleting, commenting, transitioning, assigning or administering), site-wide or in a named project, since an API token carries its account's permissions (any is named and fails); each Confluence space in `atlassian.spaces` and Jira project in `atlassian.projects` answers; and the account's groups resolve. Each failure names its section of `docs/runbooks/atlassian.md`. It reads only and prints no secret.

`sb selfhost check-connector VENDOR --config FILE` checks a cell's Box, Dropbox, GitLab, Zendesk or public sites setup (SB-6507): the credentials answer; a GitLab token or Zendesk OAuth token with any scope that can write (GitLab's `api`, `write_repository` and the like; anything but `read` on Zendesk) fails and is named; Box and Dropbox, which don't report an app's scopes, get a warning naming the scopes to confirm in the vendor's console; and each Box folder, Dropbox folder, GitLab project, Zendesk view a space names (sb-space(5) `support_view`) and public site a space names (`sites`) answers. Each failure names its section of `docs/runbooks/connectors.md`. It reads only and prints no secret.

`sb config explain KEY` prints a configuration key's row from the manual: the page it is on (sb-cell(5), sb-tenant(5) or sb-space(5)), its type and default where the row gives them, and what it does (SB-9602). A dotted key such as `model.region` is looked up as written; a key no page has gets the nearest keys that do. It reads only the manual built into `sb`. The same rows explain a configuration error: a key the cell or a manifest doesn't know is named with its line and column and, when one is near, `did you mean KEY?`, and a value of the wrong type says what the key is and what it must be, each pointing at `sb config explain`.

`sb model check --config FILE` checks every model the cell's configuration names, by route (`main`, `small`, `deep`, `vision`, `fallback`, `fallback-2` and on; `--route` for one), against its provider (SB-9107): where it runs, its region, whether its key can be read (`none needed`, `set`, or `missing:` and the variable or file), whether the model is there (Ollama says before a call: `no: ollama pull NAME`), a short answer, a JSON answer where the provider takes JSON, its context and whether it thinks (Ollama), its speed in tokens a second, its price, and whether it passed the gate for this release. It prints no key and no answer. It exits 1 when any model has a problem, each named.

`sb model gate --config FILE` runs the eval gate's core suites (permission, citation, injection, refusal, regression, space leaks and red-team; `--all` adds every agent and template suite) on each route's model through the local eval cell, three runs a case, and writes the result under the cell's `state/evals/gates/` for the release `sb` is (SB-9107, LAW-49 proposed). The cell reads that record at every call: a model with no pass for its release doesn't answer (sb-models(7), The gate). It runs from inside the repository, with Python 3 and the harness's packages (`SB_PYTHON` names another interpreter); the model's key goes to the harness's environment only. A model on a hosted provider is asked a few hundred times. It exits 1 when any model fails, printing the failing cases by id.

`sb model compare --config FILE A B` runs the gate's suites on two models, each a route of the configuration or `PROVIDER/MODEL` on the main model's settings, and prints cases, failures by suite and case id, the gate verdict and the time each took, side by side (SB-9302). It keeps the report under `state/models/compare/`, counts and case ids only. `sb model rotate --config FILE` reads each route's key now, checks it with one call and prints its source and age in days, and whether a new key is used from the next call or needs a restart (an environment key; SB-9305). It never prints a key.

`sb local doctor` checks a machine for `make local` (SB-9202): on WSL, whether it reaches Ollama on Windows (which must listen on `0.0.0.0`); whether the model and the embedder are pulled, where the model runs and that it answers with thinking off; for a hosted provider, its key variable; Postgres and pgvector; the api's and the sign-in's ports; Go 1.24, Node 22 and 2 GB of disk. Each failure prints one fix and the section of `docs/runbooks/local.md` that explains it. It exits 1 when any check fails. `--key-variable PROVIDER` prints only the provider's usual key variable.

`sb local seed` provisions the seeded company of `make local` (`examples/local/people.json`; SB-9203) in a cell over SCIM, as a company's IdP would: each person, then each group with its members. The ids it gets are kept in `--ids`, so running it again changes nothing, and the development IdP's sign-in picker reads them.

During the build, every command in the SYNOPSIS exists. A command whose ticket hasn't landed yet exits 2 with `ENOTIMPL` and names the ticket, for example `sb tenant check: not built yet (SB-101)`. It never pretends to succeed.

## OPTIONS

| Option | Default | Meaning |
|---|---|---|
| `--json` | off | Machine output. Errors are `{"error":{"code":…,"message":…}}` on stdout |
| `--tenant NAME` | from manifest or `SB_TENANT` | Tenant to act on |
| `--endpoint URL` | `SB_ENDPOINT` or the control-plane default | Control-plane URL. `file:///DIR` uses a local control plane in a directory instead (development and tests, until SB-105): `DIR/tenants` is the registry, `DIR/accounts` holds the local placement accounts (ADR-0018), and `DIR/journal` the apply journals |
| `-q`, `--quiet` | off | Print only errors |
| `-h`, `--help` | | Help for any command |

## ENVIRONMENT

| Variable | Meaning |
|---|---|
| `SB_TENANT` | Default tenant |
| `SB_ENDPOINT` | Control-plane URL |
| `SB_TOKEN` | Pre-issued token for CI (short-lived, from workload identity); never a long-lived secret |
| `NO_COLOR` | Disable colour |

## EXIT STATUS

| Code | Meaning | Typical error codes |
|---|---|---|
| 0 | Success, or nothing to do | |
| 1 | A check failed: invalid manifest, law failed or unknown, chain broken, eval failed, drift | `EMANIFEST`, `ELAW`, `ECHAIN`, `EEVAL`, `EDRIFT` |
| 2 | Usage error, or command not built yet | `EUSAGE`, `EINVAL`, `ENOTIMPL` |
| 3 | Not signed in or not permitted | `EAUTH`, `EPERM`, `ETENANT` |
| 4 | A kill switch is active | `EKILLED` |
| 5 | Approval missing, expired or mismatched | `ENOAPPROVAL` |
| 6 | Action did not run (no receipt) | `ENORECEIPT` |
| 7 | Dependency unavailable or timed out | `EUNAVAIL` |
| 8 | Budget or rate limit | `EBUDGET` |

The full registry is [sb-errors(7)](sb-errors.7.md).

## EXAMPLES

```sh
sb tenant check acme.yaml && sb tenant apply acme.yaml && sb tenant verify acme.yaml --cell https://api-acme.example
sb --json tenant verify acme.yaml --cell https://api-acme.example | jq '.Results[] | select(.Status != "pass")'
sb kill agent draft-reply --tenant acme-logistics --reason "INC-42 drafts quoting wrong policy"
```

```text
$ sb version
sb 0.0.0-dev (commit unknown)
$ sb --json version
{"version":"0.0.0-dev","commit":"unknown"}
$ sb tenant check acme.yaml
sb tenant check: not built yet (SB-101) [ENOTIMPL]
$ echo $?
2
```

## SEE ALSO

[sb-space(1)](sb-space.1.md), [sb-tenant(1)](sb-tenant.1.md), [sb-kill(1)](sb-kill.1.md), [sb-audit(1)](sb-audit.1.md), [sb-release(1)](sb-release.1.md), [sb-eval(1)](sb-eval.1.md), [sb-factory(1)](sb-factory.1.md), [sb-factory(7)](sb-factory.7.md), [sb-errors(7)](sb-errors.7.md)
