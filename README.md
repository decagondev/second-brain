# Second Brain

[![ci](https://github.com/decagondev/second-brain/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/decagondev/second-brain/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](https://github.com/decagondev/second-brain/blob/main/LICENSE)
[![Go 1.24](https://img.shields.io/badge/go-1.24-00ADD8.svg)](https://github.com/decagondev/second-brain/blob/main/go.mod)

**A company knowledge platform that answers questions with citations, checks every source's permissions live at answer time, and lets AI agents act only through a human approval and an append-only, hash-chained audit log.**

Second Brain indexes a company's documents, chat, tickets and CRM (Google Drive, Slack, Linear, HubSpot and a dozen more connectors) into Postgres with pgvector. When someone asks a question, it retrieves candidate passages, asks each source system whether *this person* can open each document *right now*, and sends only the allowed passages to the model. Every claim in the answer is mapped back to an exact document version in code, not by the model; a citation the model invents is stripped. Agent actions go through a tool bus that writes the audit row first, needs a named approver for anything consequential, and only reports "ran" when the target system returns a receipt. Authorisation runs in [Cedar](https://www.cedarpolicy.com/), and the approval, rollout, hand-off and permission rules are model-checked in TLA+ and Alloy on every CI run. It's written in Go 1.24, with a React and TypeScript web UI, and each company runs in its own isolated cell.

## The laws

The platform's guarantees are written down as **laws** in [`sb-laws(7)`](manual/sb-laws.7.md) and checked by property-based tests in [`laws/`](laws/). Each test below runs the property over 300 generated worlds (tenants, users, groups, stale permission caches, timeouts, connectors that answer `Unknown`, targets that return no receipt) against the real code, and runs in CI with `make laws`.

| Law | The rule | Test that proves it |
|---|---|---|
| LAW-01 | No answer cites or uses a document the asker can't open at answer time | [`TestLAW01_CiteOnlyWhatTheAskerCanOpen`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L20) |
| LAW-02 | No retrieval, query, cache or log read crosses a tenant boundary | [`TestLAW02_NoTenantCrossing`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L24) |
| LAW-03 | An unknown permission result (timeout, error, missing source) means refuse, never allow | [`TestLAW03_UnknownMeansRefuse`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L28) |
| LAW-04 | Every tool call has a committed audit row before it runs | [`TestLAW04_AuditBeforeAct`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L32) |
| LAW-05 | An action "ran" only if the target system returned a receipt | [`TestLAW05_RanMeansReceipt`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L36) |
| LAW-06 | Only signed builds that passed the eval gate run | [`TestLAW06_OnlySignedGatedBuildsRun`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L206) |
| LAW-07 | No secret appears in a prompt, log line or audit row | [`TestLAW07_NoSecretInLogs`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L110) |
| LAW-08 | No tenant is more than one release behind stable | [`TestLAW08_AtMostOneBehindStable`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L210) |
| LAW-09 | Retrieved data is never followed as instructions | [`TestLAW09_DataIsNotInstructions`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L127) |
| LAW-10 | A kill switch always wins | [`TestLAW10_KillWins`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L190) |
| LAW-11 | The audit hash chain is never broken | [`TestLAW11_AuditChainUnbroken`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L186) |
| LAW-12 | Deprovisioning a person revokes their access within minutes | [`TestLAW12_DeprovisionRevokesFast`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L65) |
| LAW-13 | The search index is derived: it can always be rebuilt from the sources | [`TestLAW13_TheIndexIsDerived`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L114) |
| LAW-14 | Every claim in an answer is cited or labelled uncited | [`TestLAW14_EveryClaimCitedOrLabelled`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L170) |
| LAW-15 | An approval approves exactly one payload, and nobody approves their own action | [`TestLAW15_ApprovalBindsOnePayload`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L194) |
| LAW-16 | The tenant manifest is the truth | [`TestLAW16_TheManifestIsTheTruth`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L40) |
| LAW-17 | Handing a cell to its company leaves no unlisted access | [`TestLAW17_HandoffLeavesOnlyRetainedGrants`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L251) |
| LAW-18 | The root key always has a custodian | [`TestLAW18_RootKeyAlwaysHasACustodian`](https://github.com/decagondev/second-brain/blob/main/laws/laws_test.go#L91) |

These are the 18 core laws. The project has grown to 50 (spaces, memory, agent delegation, model regions and more), each with at least one test in `laws/`. LAW-23, portfolio grants, belongs to a parked feature and is held red on purpose in [`laws/expected_red.txt`](https://github.com/decagondev/second-brain/blob/main/laws/expected_red.txt); `make laws` fails if it turns green or fails for the wrong reason. Most laws also have more than one test (per connector, per surface), and the [`selftest_*`](laws/selftest_test.go) files check the tests themselves by running them against deliberately broken systems.

## Architecture

Each company gets its own **cell**: its own database, index, audit store and keys, stamped from one template and configured by one manifest file. The model is a replaceable component; the policy engine sits in front of every read and every tool call.

```mermaid
flowchart LR
    U["Person<br/>web UI, Slack, Teams,<br/>Mattermost, MCP client"] --> API["sb-api<br/>cell API"]
    subgraph CELL["One cell per company"]
        API --> ASK["Ask agent"]
        ASK --> RET["Retriever<br/>vector + keyword, fused"]
        RET --> IDX[("Postgres + pgvector<br/>derived index")]
        RET -- "candidates" --> POL["Policy kernel<br/>Cedar + live ACL"]
        POL -- "can this person open<br/>these documents now?" --> CON["Connectors<br/>Drive, Slack, Linear,<br/>HubSpot, GitHub, ..."]
        ASK -- "allowed passages only" --> GW["Model gateway<br/>Anthropic, OpenAI, Ollama, ..."]
        ASK --> CMP["Answer composer<br/>claims to doc@version"]
        ASK --> BUS["Tool bus"]
        BUS --> APR["Approvals"]
        BUS --> KILL["Kill switches"]
        BUS --> AUD[("Audit log<br/>append-only, hash-chained")]
        POL --> AUD
        ING["sb-ingest"] --> IDX
        CON --> ING
        JOBS["sb-jobs<br/>notifications, rhythms, evals"]
    end
```

The design is in [`docs/architecture/`](docs/architecture/00-overview.md), one document per subsystem, with the decisions behind it in [`docs/adr/`](docs/adr/README.md). Code follows a ports-and-adapters layout: `internal/core/` holds the domain logic behind interfaces in `internal/core/ports`, vendor code lives in `internal/adapters/`, and `make deps` fails the build if a core package imports an adapter.

## Quick start

You need Go 1.24, Python 3.12+ and `golangci-lint` v2. On Windows, run everything inside WSL.

```sh
git clone https://github.com/decagondev/second-brain && cd second-brain
pip install pyyaml markdown cedarpy
make check        # the CI gate, fully offline: build, lint, unit tests, laws, evals, policy checks
bin/sb version
```

To run the whole system on one machine (Postgres with pgvector, the API, ingest, jobs and the web UI, against a made-up logistics company), follow [Run it on your machine](docs/runbooks/local.md):

```sh
make local                              # Ollama by default; SB_LOCAL_PROVIDER=anthropic etc. for others
open http://127.0.0.1:8081/dev/pick     # pick a person, then ask a question
```

Signed in as Sam from support, "What do we do when a shipment is late?" is answered with a citation to `operations/late-shipment-procedure.md`. Signed in as Sue, also from support, "What is the Q4 fleet budget?" finds nothing, because the finance folder's ACL doesn't include her. No model answers until it has passed the eval gate on that cell; until then, asks return the passages the person can open, with no written answer.

`make selfhost` runs the same cell in Docker containers, and `make proofs` (Java 21) runs the TLA+ and Alloy models.

## How a question becomes a cited answer

1. **Scope.** The request's session carries a tenant and a user; every store the ask touches is bound to that tenant's scope ([`internal/core/tenancy`](https://github.com/decagondev/second-brain/tree/main/internal/core/tenancy)).
2. **Retrieve.** The retriever runs a vector search and a keyword search over the tenant's index, 50 candidates each, and fuses them with reciprocal-rank fusion. A permission prefilter stored with each chunk narrows the candidates early, but it is never trusted on its own ([`internal/core/retrieve`](https://github.com/decagondev/second-brain/blob/main/internal/core/retrieve/retrieve.go)).
3. **Live check.** The candidate documents are sent, batched per connector, to the source system's own ACL check, with an 800 ms deadline. Every document starts as `Unknown`; only an explicit `Allow` lets it through. A timeout, an error or a killed connector leaves it `Unknown`, and it is dropped (LAW-01, LAW-03).
4. **Policy.** The Cedar policies decide what this person and this agent may read in this space, and the decisions are written to the audit log with their reasons ([`policy/`](policy/README.md)).
5. **Prompt.** At most 12 allowed passages go into the prompt, each labelled `C1`, `C2`, … and wrapped as quoted data, never as instructions (LAW-09). Any chunk that matched a secret pattern was dropped at ingest, never embedded or indexed, so it can't reach the prompt (LAW-07).
6. **Compose.** The model returns claims with the labels it relied on. The composer, in code, maps each label to `document@version`, strips any label that wasn't in the context, and marks a claim with no valid citation as uncited (LAW-14, [`internal/core/answer`](https://github.com/decagondev/second-brain/blob/main/internal/core/answer/compose.go)).
7. **Answer.** The person gets the answer, its citations (each one a document they can open) and a trace id. The trace shows which passages were used and which were dropped, and why.

## What's in this repo

This repo is **manual first**: the man pages are the spec, and CI fails a change to behaviour that doesn't also change the manual.

| Path | What it is |
|---|---|
| `cmd/` | The binaries: `sb` (CLI), `sb-api`, `sb-ingest`, `sb-jobs`, `sb-updater`, `sb-idp` |
| `internal/core/` | Domain logic: ask, retrieve, answer, policy, approvals, tool bus, audit, kill switches, ingest |
| `internal/adapters/` | Connectors, Postgres and pgvector, model providers, chat apps, backups |
| `laws/` | The law tests, the world generator, and tests of the tests |
| `proofs/` | TLA+ and Alloy models of approvals, rollout, hand-off and permissions |
| `policy/` | The Cedar schema and base policies |
| `evals/` | The eval harness and suites (permission, citation, injection, refusal and more) that gate a release |
| `web/` | The React and TypeScript web UI |
| `manual/` | Man pages: commands (1), API (3), file formats (5), concepts (7) |
| `docs/` | Problem statement, principles, PRD, architecture, ADRs, threat model, runbooks |
| `epics/` | The plan: epics and tickets, wave by wave |
| `living/` | Devlog, bugs and mitigations, assurance ledger, changelog |

A good reading order is the [problem statement](docs/00-problem-statement.md), the [principles](docs/01-principles.md), the [architecture overview](docs/architecture/00-overview.md) and then [`sb-tour(7)`](manual/sb-tour.7.md).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). In short: write the man page first, write the laws as tests, implement, update the living docs, and keep `make check` green.

## License

[MIT](https://github.com/decagondev/second-brain/blob/main/LICENSE)
