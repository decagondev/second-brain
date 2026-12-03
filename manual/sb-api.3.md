---
title: "sb-api(3)"
man: "3"
summary: API conventions shared by every endpoint.
---

# sb-api(3)

## NAME

sb-api — authentication, versioning, errors, idempotency and pagination for the cell API

## SYNOPSIS

```text
https://<tenant>.<platform-domain>/v1/<resource>
Authorization: Bearer <session token>
Content-Type: application/json
Idempotency-Key: <client-chosen ULID>        (on POSTs that create actions)
```

## DESCRIPTION

Each tenant's cell serves its own API at its own hostname. There is no shared, multi-tenant API endpoint for content. The same host serves the web UI (SB-307) on `GET /` and every path outside `/v1`, so the browser app can route; an API path is never answered by the UI. `GET /healthz` and `GET /readyz` answer the platform's health checks with no content (sb-runtime(7)); `GET /login` and `GET /callback` are the sign-in (sb-identity(7)). Three routes answer the control plane only, by its identity (a bearer token equal to `vault://tenants/TENANT/control-plane`): the verifier's, `POST /v1/cell/manifest` (apply against a running cell, sb-tenant(1)) and `GET /v1/cell/live` (the running configuration in the plan's terms, for the drift check, sb-tenant(5)), and, for sb-audit(1) and detach (sb-factory(1)), `GET /v1/cell/audit?from=SEQ` (up to 1,000 rows and the next `seq`), `GET /v1/cell/audit/export?since=TIME&until=TIME` (the signed export), `GET /v1/cell/package` (the detach package's files) and, for `sb agents record` (sb-agents(7)), `GET /v1/cell/agents/NAME/record` (one agent's signed record), and, for `sb inventory export` (sb-admin(3)), `GET /v1/cell/inventory` (the signed inventory), and, for `sb evidence export` (sb-admin(3)), `GET /v1/cell/evidence` (the signed evidence pack, SB-7103), and, for sb-tenant(1)'s setup commands (SB-9501 to SB-9507), `GET /v1/cell/setup` (the setup checklist), `GET /v1/cell/ready` (the go or no-go), `POST /v1/cell/go-live` (`{"reason"}`, refused with `ENOTREADY` on a no-go) `POST /v1/cell/sample` (sb space add-sample) and `DELETE /v1/cell/sample` (sb space remove-sample). Without the header they answer `EAUTH`, with another token `EPERM`. `sb-api` serves all of it from one configuration (sb-cell(5)).

### Authentication

Session tokens come from the tenant's OIDC sign-in. The token's `tenant` claim must equal the cell's tenant, or the request fails with `ETENANT`. Sessions are re-validated against the directory every 60 seconds, so SCIM deactivation takes effect within 5 minutes (LAW-12). Service integrations (the chat-app bot) use workload identity, never static API keys. A person's script uses a read-only API token (below), which acts as that person and only asks and searches.

**Read-only API tokens** (SB-2306). A script asks and searches as the person who made its token: `Authorization: Bearer sbt_…` on `POST /v1/ask`, `GET /v1/search` and, with `mcp: true`, `POST /v1/mcp` (MCP, below), and nothing else; any other path with a token is `EPERM`, so a token can't approve, act, administer, manage tokens or reach another cell. The person makes one in the web UI (**API tokens**, under the conversation) or with:

- **`POST /v1/tokens`** `{ "name": "nightly report", "days": 30, "client": "claude-code" }` (1 to 90; default 30) answers `{ "id": "tok_…", "token": "sbt_…", "name", "client", "created", "expires" }`. `client` (SB-6006) is the AI tool the token is for, a short lower-case name; with sb-cell(5) `mcp_clients` it is required and must be one of them (`EPERM`), and only such a token may use MCP. The token is shown **once**: the cell keeps only its SHA-256, as the key it looks the token up by, never the token.
- **`GET /v1/tokens`** lists the caller's tokens, `{ "items": [{ "id", "name", "created", "expires" }] }`, never a token. The web UI shows each one's days left, and seven days before a token expires the notify job tells its owner once, by the token's name (`tokens`, sb-ask(3), Notifications; SB-2606).
- **`DELETE /v1/tokens/{id}`** revokes one of the caller's tokens at once.
- **`GET /v1/me/ai-tools`** (SB-6006), **AI tools**: `{ "items": [{ "id", "name", "client", "created", "expires", "last_used" }], "families": [ … ] }`, the caller's own tokens made for an AI tool, each with the day it was last used, and the MCP tool families the caller's groups grant (sb-cell(5) `mcp_groups`). My data lists them with **Revoke** (`DELETE /v1/tokens/{id}`); a revoked tool's next call is refused. Nobody else can list them: an admin sees counts only (sb-admin(3), `GET /v1/admin/ai/clients`).

These three take a browser session only. A token is a session of its own kind: every request reads it from the store, checks the directory every 60 seconds and the person's groups and attributes at every use, exactly as a browser session does, and ends at its expiry, which is never extended. Signing out everywhere (below) and a SCIM deactivate end every token with the sessions (LAW-12). Making, using and revoking a token each write a `kind: access` audit row (subject `token:tok_…`, states `token_created`, `token_used` with the method and path, `token_revoked`); a use whose row can't be written is refused with `EUNAVAIL`. A use is still an ask or a search like any other: the same permission checks (LAW-01), the same `asks_per_minute` (sb-tenant(5)) and the same traces.

**MCP** (SB-3801). With sb-cell(5) `mcp: true`, `POST /v1/mcp` speaks the Model Context Protocol (JSON-RPC 2.0 over streamable HTTP, one JSON response per request, no event stream), so an AI tool the person uses can search and ask the brain **as them**. It takes the same `Authorization: Bearer sbt_…` token (or a browser session), and `?space=NAME` picks the space as on every other path. The methods are `initialize`, `ping`, `tools/list` and `tools/call`, with `prompts/list`, `prompts/get`, `resources/list`, `resources/read`, `skills/list` and `skills/get` below; a notification gets `202` and no body; a batch, or any other method, is a JSON-RPC error. There are three fixed tools, each marked read-only: `search` `{ "query" }` (the results of `GET /v1/search`), `ask` `{ "question" }` (the answer of `POST /v1/ask`, with its cites and trace) and `passage` `{ "trace", "cite" }` (the cited text, as `GET /v1/traces/ID/passage` gives it). Each runs the same code as its path, so every result is checked live as the token's person, an ask counts toward `asks_per_minute`, and a refusal is the tool's error text (`isError: true`); none writes anything but the trace any ask or search writes. The token's use is audited as on the other paths (`token_used`, `POST /v1/mcp`), and a revoked or expired token, or a deactivated person, is refused at once (LAW-12). **Agents over MCP** (SB-4306): `tools/list` also lists, as read-only tools, each department agent the token's person may use now in a space they are a member of (sb-agents(7), Department agents), named `agent_` and the agent with `-` as `_` (`agent_close_checklist`), with `{ "space", "question" }` and `space` one of those spaces, and `research_plan` `{ "question" }`, in the request's space (`?space=`), and `research_report` `{ "id" }` (sb-ask(3), Research), and, for operators and the executive space, `orchestrator` `{ "text" }` (sb-ask(3), The orchestrator), which answers a status by code and keeps a plan for them to Run in the web UI, never running one. An agent tool runs exactly as `ask` with that `agent` does, as the person in that space. `research_plan` keeps a plan for them to read and **Run** in the web UI, and never runs it; `research_report` reads one of their own reports, checked again as them (LAW-26). Nothing else writes. The list is made at each `tools/list`, so a killed agent (sb-agents(7), The registry), or one no longer listed for that space, disappears at once, and a call to it is the tool's error. **Skills over MCP** (SB-4601): `prompts/list` lists the skills of the spaces the person is a member of (sb-agents(7), Skills), each named `SPACE/NAME` with one argument, `question`; `prompts/get` returns one user message that asks the client to use the `ask` tool for the question in that space and to write the answer the skill's way, keeping every cite. Nothing runs until the client calls a tool, as the person. Without `mcp: true` the path isn't served. **Managed MCP access** (SB-5305): with sb-cell(5) `mcp_groups`, only members of a listed group may use the endpoint (anyone else is `EPERM` on every method), and `tools/list`, `tools/call`, `prompts/list` and `prompts/get` offer only the families their groups grant: `search`, `ask` (and `passage`), `agents` (`agent_…`), `research` (`research_plan`, `research_report`) and `skills` (the prompts). A call to a tool not granted is `no such tool`. Every ask records where it came from (`web`, `chat`, `mcp` or `token`), and the AI command centre counts uses and spend by it (sb-admin(3)).

**`POST /v1/sessions/revoke`** (SB-1906) ends every session of the caller, the one making the request included, and clears the session cookie: `{ "revoked": 2, "audit": ["aud_…", "aud_…"] }`. It takes no body. The next request on any of those sessions is `EAUTH` (sb-identity(7), Signing out everywhere). If the audit row can't be written first, nothing is revoked and the answer is `EUNAVAIL`.

### Versioning

The version is in the path (`/v1`). Within a version, changes are **additive only**: new fields and new endpoints. Clients must ignore fields they don't know. Removing or renaming anything is `/v2`.

### Errors

Every error has the same shape, and the `code` comes from [sb-errors(7)](sb-errors.7.md):

```json
{
  "error": {
    "code": "EPERM",
    "message": "You don't have access to the sources needed for this.",
    "trace": "tr_01JD3QB4…",
    "remedy": "Ask the document owner for access."
  }
}
```

Messages are safe to show to the user. They never include the titles or content of refused documents.

### Spaces

Every request is in one space or company-wide (sb-spaces(7)). A request names its space with the query parameter `space`, for example `POST /v1/ask?space=finance`. Without it, or with `space=company`, the request is company-wide. A space the cell doesn't hold, or one the asker isn't a member of, is `ESPACE` (403), never a company-wide request instead. `GET /v1/search` takes `space` the same way, and a saved question or share keeps the space it was made in. A space name is never read from a body or a header, so one request can't name two spaces.

`branch=true` with a department's `space` (SB-3903) adds the teams under it that the asker is a member of, each checked as its own space (sb-spaces(7), The tree). `GET /v1/spaces` lists the asker's spaces, `{ "spaces": [{ "name", "label", "parent"?, "teams"? }] }`: `parent` only when the asker is a member of the parent too, and `teams: true` on a space with at least one team the asker is in.

Under a space (SB-4101 to SB-4104): `GET /v1/spaces/NAME/goals`, `GET /v1/spaces/NAME/updates`, `GET|POST /v1/spaces/NAME/requests` (`cites` to share, SB-4502), `POST /v1/spaces/NAME/handoff` (SB-4502), and `POST|GET /v1/spaces/NAME/policies`, `POST /v1/spaces/NAME/policies/read` and `GET /v1/spaces/NAME/policies/status` (sb-ask(3), Goals, updates and policies). Each is `EPERM` (403) for someone who isn't a member of the space, and `POST …/policies` and `GET …/policies/status` for someone who isn't its steward.

Run the week (SB-6603, SB-6605): `GET /v1/spaces/NAME/scorecard` (`?format=csv`), for a member, and `POST /v1/spaces/NAME/issues`, by a member; `GET /v1/spaces/NAME/issues` and `PUT /v1/spaces/NAME/issues/ID`, for a steward (sb-departments(7), Run the week).

The staff works as a team (SB-8301 to SB-8306): `GET /v1/spaces/NAME/promises`, for its stewards; `GET /v1/admin/flow`, for operators; `POST /v1/spaces/NAME/hires/batch`, for a steward, and `POST /v1/spaces/NAME/hires/batch/ID/decide`, for the space's decider; `GET /v1/projects/ID/work`, for a project's lead; a hiring gains `case` and `batch`, a work item `promised_by`, the front door's answer `promised_hours`, a project `roles` and `ends` (sb-agents(7), The staff works as a team).

Drill the company (SB-8601 to SB-8606): `GET /v1/spaces/NAME/drills` and `POST /v1/spaces/NAME/drills`, `POST /v1/spaces/NAME/drills/DRILL/run`, `POST /v1/spaces/NAME/replay`, for a steward or an operator; `GET /v1/spaces/NAME/cover` and `GET /v1/spaces/NAME/demand`, for a member; a hire gains `replay`, a tree plan `replay` (sb-agents(7), Drill the company).

Keep promises to customers (SB-8501 to SB-8507): `GET /v1/spaces/NAME/commitments`, for a member; `POST /v1/spaces/NAME/commitments/ID`, by a holder of its role or a steward; `GET /v1/accounts/ID?space=NAME`, for a member who can open the record; promises gain `commitments`, a draft `customer` and `nothing_cleared` (sb-agents(7), Keep promises to customers).

One workforce (SB-8901 to SB-8906): `POST /v1/spaces/NAME/people-changes/ID` (`{confirm}`), by a steward; `GET /v1/spaces/NAME/knowledge-risk` and `GET /v1/spaces/NAME/workforce`, for a member; `GET /v1/spaces/NAME/roles/ROLE/learn`, `POST /v1/spaces/NAME/roles/ROLE/learn/check` (`{question, answer}`) and `POST /v1/spaces/NAME/roles/ROLE/learn/finished`, for a holder of the role or a steward; `POST /v1/spaces/NAME/roles/ROLE/hiring-kit`, by a steward or a holder of the role it reports to (sb-agents(7), One workforce).

Run the money (SB-8802 to SB-8807): for a member who can open the whole ledger, `GET /v1/spaces/NAME/close?month=YYYY-MM` (default last month), `POST /v1/spaces/NAME/close/MONTH/steps/STEP` (STEP `bank-reconciled`, the one person's step; `{evidence}`), `GET /v1/spaces/NAME/variances?month=YYYY-MM` and `GET /v1/spaces/NAME/cash`; `GET /v1/spaces/NAME/spend`, a department's spend this quarter, for a member of it who can open the ledger; `POST /v1/spaces/NAME/spend` (`{what, vendor?, amount, per?}`), for a member, and `POST /v1/spaces/NAME/spend/ID` (`{agree, note?}`), by its decider. `EPERM` for anyone who can't open the whole ledger. The operator's morning gains `cash` (sb-agents(7), Run the money).

Serve customers directly (SB-8701 to SB-8707): with sb-cell(5) `help`, the help page needs no sign-in: `GET /help`, `GET /help/help.js` (its script) and `GET /help/widget.js` (a frame for the company's own site), `POST /v1/help/ask` (`{question, language?, earlier?, link?}`: claims citing only knowledge cleared for customers, `nothing`, and `person: {first, why}`), `POST /v1/help/person` (`{question, earlier?, email | link}`: the handover's `promised` time) and `GET /v1/help/requests?k=TOKEN` (the linked account's open tickets, the commitments a holder said to tell it, and its handovers); each `429 ERATE` past `help.per_address` or `help.per_cell` a minute, `EPERM` for a link that ended. For a member who can open the account, `POST /v1/spaces/NAME/customer-links` (`{account, days?}`, 1 to 30, default 7) and `DELETE /v1/spaces/NAME/customer-links/ID` (its giver or a steward); `GET /v1/spaces/NAME/customers/served`, for a member; `POST /v1/spaces/NAME/customers/samples/ID` (`{ok, reason?}`) and `POST /v1/spaces/NAME/customers/slips` (`{grant, kind}`: complaint, edited, retracted or reopened), by the grant's signer or a steward. A commitment's decision takes `tell`; a grant's `limits` take `customer` (`topics`, `from_hour`, `to_hour`, `probation_days`, `sample_every`) with audience `customers` (sb-agents(7), Serve customers directly).

The team on one page (SB-8401 to SB-8407): `GET /v1/spaces/NAME/hires/template`, for its stewards; `GET /v1/me/agents/SPACE/ROLE/delegates`, for the holder; `POST /v1/spaces/NAME/roles/ROLE/handover`, by a holder, and `POST /v1/me/handover/ID`, by the last holder asked; `GET /v1/spaces/NAME/review?section=missing`; the operator's morning gains `team`, the flow `steps`, a request `promised_by` whether or not an agent takes it, a stand-up thread `dept` and `label`, and a queue item `handover_ask` (sb-agents(7), The team on one page).

Proven, and what's missing (SB-8202 to SB-8207): `GET /v1/spaces/NAME/missing`, for its stewards; `GET /v1/spaces/NAME/roles/ROLE/readiness`, for a member; `GET /v1/me/capture` and `POST /v1/me/capture/ID`, as the caller; staffing lines gain `missing_this_month` (sb-agents(7), Proven, and what's missing).

Close the loops (SB-8101 to SB-8107): `GET /v1/admin/staffing`, for operators; roles on the chart gain `hirable`, for stewards; `GET /v1/me/agents` gains `delegate`, `GET /v1/me/roles` gains `duties`, `GET /v1/spaces/NAME/planning` gains `staffing`; `POST /v1/requests` answers with `by`, `stewards` and `question`; a holder may reply to and publish their own duty's procedure draft (sb-agents(7), Close the loops).

The company learns (SB-8001 to SB-8007): `GET /v1/spaces/NAME/relied` and `GET /v1/spaces/NAME/staffing`, for its stewards; `PUT /v1/me/agents/SPACE/ROLE/delegate` and `GET /v1/me/acts/delegated`, as the caller; `GET /v1/spaces/NAME/roles/ROLE/briefing`, for the role's holders; acts gain `bound` and `delegate` (sb-agents(7), The company learns).

Agents that know the company (SB-7901 to SB-7907): `GET /v1/spaces/NAME/roles/ROLE/induction`, for a member; `POST /v1/spaces/NAME/hires/ID/induction` and `PUT /v1/spaces/NAME/hires/ID/knowledge`, for the role's holder; `POST /v1/spaces/NAME/hires/ID/knowledge/run`, for the holder or a steward; `POST /v1/requests`, for anyone signed in; `POST /v1/me/work/ID/consult`, for the person a job agent's item waits on; acts gain `relied_on` and `relied_hidden` (sb-agents(7), Agents that know the company).

Finish the staff (SB-7801 to SB-7806): `POST /v1/spaces/NAME/roles/ROLE/hire` takes a head as well as a job agent; `POST /v1/agents/stop/AGENT` answers with the incident review it drafted, `review` and `review_space`; a plan item has `early_warning` (sb-agents(7), Finish the staff).

The company runs on its staff (SB-7701 to SB-7706): `PUT|DELETE /v1/orchestrator/plans/ID/standing` and `POST /v1/orchestrator/plans/ID/dismiss`, for the plan's owner; `POST /v1/agents/stop/AGENT` and `POST /v1/agents/undo-all/AGENT`, for an operator, the agent's owner or a person it stands in for; `GET /v1/admin/staff/costs`, for operators; `GET|POST /v1/spaces/NAME/roles/ROLE/review`, for the agent's owner and the person it stands in for (sb-agents(7), The company runs on its staff).

Act wherever the work is (SB-7601 to SB-7607): `POST /v1/me/grants/ID/cosign`, by the decider a grant needs (sb-agents(7), Agents that act); the new write tools and `mcp:SERVER/TOOL` through `POST /v1/me/work/ID/act` with `payload.arguments`.

An agent for every job (SB-7501 to SB-7507): `GET /v1/spaces/NAME/roles/ROLE/coverage` and `GET /v1/spaces/NAME/hires`, for a member; `POST /v1/spaces/NAME/roles/ROLE/hire`, for a steward; `POST /v1/spaces/NAME/hires/ID/decide`, for who decides `agents`; `PUT|DELETE /v1/me/agents/SPACE/ROLE/cover`, as the caller (sb-agents(7), Job agents; sb-departments(7), A job description).

Agents that act (SB-7401 to SB-7406): `POST /v1/me/agents/SPACE/ROLE/grants`, `PUT /v1/me/agents/SPACE/ROLE/level`, `DELETE /v1/me/grants/ID`, `GET /v1/me/acts`, `POST /v1/me/work/ID/act` and `POST /v1/me/acts/ID/do|stop|undo`, as the caller; `GET /v1/spaces/NAME/grants`, for a member (sb-ask(3), Your agents; sb-agents(7), Agents that act).

One orchestrator, every department (SB-7301 to SB-7307): `POST /v1/orchestrator`, `POST|GET /v1/orchestrator/plans`, `GET|PUT /v1/orchestrator/plans/ID`, `POST /v1/orchestrator/plans/ID/run|stop` and `GET /v1/orchestrator/brief`, for operators and the executive space (sb-ask(3), The orchestrator); `POST /v1/me/work/ID/hand`; `POST /v1/spaces/NAME/heads/rehearse` and `GET /v1/spaces/NAME/heads/rehearsals` (sb-agents(7), Rehearsals); `GET /v1/admin/work` (sb-admin(3), The control room); the MCP tool `orchestrator`, in the `research` family.

Agents that follow the book (SB-7201 to SB-7207): `GET /v1/spaces/NAME/rules` and `GET /v1/spaces/NAME/work`, for a member; `POST /v1/spaces/NAME/runs` with `"agent": true`; `GET /v1/me/agents`, `PUT|DELETE /v1/me/agents/SPACE/ROLE`, `GET /v1/me/work` and `POST /v1/me/work/ID/answer|accept|discard`, as the caller (sb-ask(3), Your agents; sb-departments(7), Agents that follow the book).

Prove it runs (SB-7101 to SB-7106): `GET /v1/spaces/NAME/controls` and `GET /v1/spaces/NAME/operating`, for a member; `GET /v1/spaces/NAME/setup` and `POST /v1/spaces/NAME/setup/PART`, for a steward; `GET /v1/records` and `POST /v1/records/ask`, as the caller (sb-ask(3), Ask the records); `GET /v1/admin/evidence`, for an admin, and `GET /v1/cell/evidence`, for the control plane (sb-departments(7), Prove it runs).

Decide and change (SB-7001 to SB-7007): `GET /v1/spaces/NAME/decision-rights`, `GET /v1/spaces/NAME/open-proposals` and `GET|POST /v1/spaces/NAME/health-check`, for a member; `GET /v1/spaces/NAME/informed`, for a decision's decider or a steward; `POST /v1/spaces/NAME/issues/ID/brief`, for a steward; `POST /v1/me/proposals/ID/input|answer|decide|revisit|got-it`, on an item of the caller's own queue (sb-departments(7), Decide and change).

Strategy you can trace (SB-6903 to SB-6906): `GET /v1/spaces/NAME/plan`, for a member, with what supports each target checked as them and the rest counted; the scorecard's `drivers`, `pace`, `usual`, `that_week` and `methods` (sb-departments(7), Strategy you can trace).

Who does what (SB-6701 to SB-6705): `GET /v1/spaces/NAME/roles`, `POST /v1/spaces/NAME/roles/ROLE/questions` and `GET /v1/spaces/NAME/procedures`, for a member; `GET /v1/me/roles` and `POST /v1/spaces/NAME/roles/ROLE/questions/ID/reply`, for the role's holders; `POST /v1/spaces/NAME/runs` and `GET /v1/spaces/NAME/runs/ID`, for a member (a steward starts an offered run); and `POST /v1/spaces/NAME/handovers/ID/move`, for a steward (sb-departments(7), Who does what).

Dates, risks and reports (SB-6801 to SB-6806): `POST /v1/me/dates/ID/confirm`, for a contract's owner; `GET /v1/spaces/NAME/calendar` (`?format=ics`), `POST /v1/spaces/NAME/calendar/done`, `GET /v1/spaces/NAME/vendors` and `GET /v1/spaces/NAME/risks`, for a member; and `POST /v1/spaces/NAME/questions/ID/update`, for a steward (sb-departments(7), Dates, risks and reports).

The legwork agents (SB-4201 to SB-4203): `POST|GET /v1/research`, `GET /v1/research/{id}`, `POST /v1/research/{id}/run`, `POST /v1/research/{id}/steer`, `POST /v1/research/{id}/stop` and `POST /v1/research/{id}/go-on` (SB-4903, Long research), `POST /v1/prepare`, `GET /v1/me/events`, `GET /v1/me/actions`, `POST /v1/me/actions/{id}/done`, and `POST|GET /v1/spaces/NAME/actions` (sb-ask(3), Research, meeting prep and action items), and `POST /v1/spaces/NAME/review/fix` (SB-4206; sb-ask(3), Follow-ups). Each is for the signed-in person only, and a stored result is checked again as them when it is read (LAW-26).

Work across departments (SB-4504 to SB-4507): `PUT /v1/spaces/NAME/waits`, `DELETE /v1/spaces/NAME/waits` and `GET /v1/spaces/NAME/waits`, `GET /v1/spaces/NAME/decisions` (the trail), `POST /v1/catch-up` and `GET /v1/spaces/NAME/service` (sb-ask(3), Work across departments). Waits and the trail are for members of the space, with each item checked as the caller and the rest counted; catch-up is an ask as the caller; service levels are for its stewards, counts only.

Agents that go further (SB-4604 to SB-4606): `POST /v1/account-brief` (sb-ask(3), Account brief), `GET /v1/traces/{id}/how` and `GET /v1/research/{id}/how` (sb-ask(3), How this was made), each as the caller and checked as them when read; the post-incident review is a draft in the steward queue and has no path of its own.

Shape the work (SB-4601 to SB-4603): `GET /v1/spaces/NAME/skills` (a member's skills there), `POST /v1/spaces/NAME/questions/{id}/changes` (Ask for changes, for the steward a draft ran as; sb-agents(7)), `POST /v1/spaces/NAME/questions/{id}/comments` (SB-4902, Comments on a section; sb-agents(7)), `GET /v1/spaces/NAME/routines`, `PUT /v1/spaces/NAME/routines/{id}`, `DELETE /v1/spaces/NAME/routines/{id}`, `POST /v1/spaces/NAME/routines/{id}/join` and `DELETE /v1/spaces/NAME/routines/{id}/join` (sb-ask(3), Shared routines). Sharing is for the space's stewards and opting in for its members; nothing returns another person's answer. The MCP endpoint (above) also answers `prompts/list` and `prompts/get` with the skills of the caller's spaces, and with their starter questions as prompts named `SPACE/start-N` that take no arguments (SB-4906): a prompt runs nothing, and the client asks it with the ask tool, as the caller. Check with you (SB-4904 to SB-4906): `POST /v1/spaces/NAME/proposals/{id}/scenarios` (Scenarios before you approve, for the space's stewards; sb-agents(7)) and `GET /v1/spaces/NAME/suggested/candidates` (starter-question candidates, for the space's stewards; sb-ask(3)). Skills over MCP (SB-5807): `skills/list` and `skills/get` on `POST /v1/mcp` answer with the same skills as `prompts/list`, each `{ "name": "SPACE/SKILL", "description", "instructions" }`, the instruction text of the release bundle; only the skills of spaces the token's person is a member of now, and only for groups whose `mcp_groups` grant `skills` (sb-agents(7), Skills).

Carry the conversation (SB-5802 to SB-5805): `GET /v1/me/conversations`, `GET /v1/me/conversations/{id}`, `PUT /v1/me/conversations/sync`, `POST /v1/me/conversations/{id}/share`, `GET|DELETE /v1/conversation-shares/{id}` and `GET /v1/me/left-off` (sb-ask(3), Your conversations, Where you left off): each for the signed-in person only, every stored answer checked again as the reader (LAW-26). A shared conversation's link is `/c/sh_…`, which the web UI serves. The chat apps' follow-ups arrive at `POST /connectors/slack/events` and `POST /chat/mattermost/events` (SB-5801).

Work that comes to you (SB-4301 to SB-4303): `GET /v1/me/inbox`, `PUT /v1/saved/{id}/routine`, `GET|POST|DELETE /v1/me/memory` and `DELETE /v1/me/memory/{id}` (sb-ask(3), Work that comes to you). Each is for the signed-in person only; the inbox lists and never acts, and each item is checked as them when it is listed (LAW-26). A memory is never sent with anyone else's ask (LAW-25).

Context for the work (SB-4304 to SB-4307): `GET|POST /v1/collections`, `PUT|DELETE /v1/collections/{id}`, the ask's `collection` and `table`, and `GET /v1/me/agent-runs` (sb-ask(3), Context for the work). A collection keeps ids only and shows each reader only what they can open; agent runs keep no record of their own.

Ways of working (SB-4801 to SB-4804): `GET /v1/spaces/{name}/rhythms`, `POST /v1/spaces/{name}/rhythms`, `POST /v1/rhythms/{id}/approve`, `POST /v1/rhythms/{id}/stop` and `POST /v1/rhythms/{id}/consent` (sb-departments(7), Rhythms); `GET /v1/spaces/{name}/planning` (SB-4805, sb-departments(7), Quarterly planning) and `POST /v1/rhythms/{id}/line` (SB-4807, sb-agents(7), 1:1 prep); `GET /v1/spaces/{name}/projects`, `POST /v1/spaces/{name}/projects`, `GET /v1/projects/{id}`, `POST /v1/projects/{id}/decisions`, `POST /v1/projects/{id}/members` and `POST /v1/projects/{id}/close` (sb-spaces(7), Projects). A rhythm's step is a draft or a prompt in its approver's queue; nothing here publishes or sends (LAW-29), and a project shows each reader only the decisions whose cite they can open (LAW-01).

Governing agents (SB-4401, SB-4402): `GET /v1/agents/cases` and `POST /v1/agents/cases/{id}` (sb-evals(7), Cases from feedback), for an agent's owners only; the registry's `owner` (sb-admin(3)).

Know who can see (SB-5401 to SB-5404): `GET /v1/spaces/NAME/review?section=wide` (the space's documents shared too widely, for its stewards), `POST /v1/documents/sharing/confirm` (`{ "cite", "reason" }`, the owner's Shared on purpose), `GET /v1/documents/{id}/audience` and `GET /v1/audience?doc=KIND:ID` (sb-permissions(7), Who can see this). The inbox lists the caller's own documents shared too widely (kind `wide`), and a widening at the source is told to the owner once (notify kind `widened`).

Labels, reach and the sensitive map (SB-5405 to SB-5407): an answer's `label` (sb-ask(3)); `GET /v1/admin/agents/NAME/reach` (sb-agents(7), How far each agent reaches); `GET /v1/spaces/NAME/review?section=sensitive` for a space's stewards and `GET /v1/admin/sensitive` for operators (sb-spaces(7), Sensitive map). `POST /v1/spaces/NAME/messages` takes the draft's `cites` and refuses one that cites `confidential` or `restricted` documents (LAW-32).

See and steer the context (SB-5501 to SB-5504): `GET /v1/traces/{id}/context`, the ask's `keep` and `drop`, the answer's `memory`, and `GET|POST|DELETE /v1/me/exclusions` (sb-ask(3), The context of an answer). Each is the caller's own; nothing names what they can't open.

Ask why (SB-5505 to SB-5507): `POST /v1/traces/{id}/why-not`, `GET /v1/spaces/NAME/review/retrieval?trace=ID`, `POST /v1/me/memory/proposals/{id}/confirm` and `DELETE /v1/me/memory/proposals/{id}` (web sessions only), and on MCP `resources/list`, `resources/read` (`memory://me`) and the `memory_propose` tool (sb-ask(3), Ask why).

Cache hits (SB-5706): `GET /v1/admin/costs/cache?month=YYYY-MM`, for operators (sb-admin(3)).

Spend less (SB-5604 to SB-5606): `GET /v1/admin/costs/saved?month=YYYY-MM`, for operators, `{ "month", "reuse_usd", "batch_usd", "cache_usd", "tier_usd", "total_usd", "note"? }`, and the same as `saved` on `GET /v1/admin/costs` (sb-runtime(7), Spending less).

### Idempotency

POSTs that create drafts or actions accept `Idempotency-Key`. Repeating a request with the same key within 24 hours returns the original response and creates nothing new.

### Links for people

A share link is `/q/sh_…` on the cell's own hostname (sb-ask(3), Saved and shared questions). The web UI serves it, never `/v1`, and it holds no answer: the UI reads the share with `GET /v1/shares/{id}`, and the recipient asks it under their own access. A share id is 128 random bits, so one link can't be guessed from another.

### Events out (SB-4404)

With sb-tenant(5) `events: { url, kinds }` set, the cell tells another system that something happened, and nothing more. The `notify` job (sb-runtime(7)) looks for new events of the chosen kinds at each run and posts each one once:

| Kind | When | `id` |
|---|---|---|
| `decision` | a decision passage (sb-ask(3), Search, exactly, `type=decision`) the index first saw in the last 7 days | the document, `KIND:ID` |
| `goal_at_risk` | a goal (sb-ingest(7), Goals) whose status is `at risk` or `off track`, once per version | the goal, `KIND:ID` |
| `request_overdue` | a request to a space (sb-ask(3), Requests to a department) past its due time and not answered | the request, `qs_…` |
| `policy_published` | a document marked as a policy (sb-ask(3), Goals, updates and policies) in the last 7 days | the policy, `KIND:ID` |
| `action_due` | a confirmed action item (sb-ask(3), Research, meeting prep and action items) past its due day and not done | the item, `ac_…` |

The body is `{ "kind", "space", "id", "at" }`, with `space` the space's name or `company` and `at` the time in RFC 3339 UTC. **No title, text or name leaves the cell** (LAW-07). The request is `POST` with `Content-Type: application/json`, `X-SB-Timestamp` (Unix seconds) and `X-SB-Signature: sha256=HEX`, the HMAC-SHA256 of the timestamp, a `.` and the body, keyed with `vault://tenants/TENANT/events`; a receiver checks it and refuses a timestamp more than 5 minutes off. A delivery that fails (no answer in 10 seconds, or a status other than 2xx) is tried twice more in the run, 2 and then 8 seconds later, and the next run tries it again; each event is delivered at most once for each space that holds its item. Every attempt's result is audited (`access`, `event_sent` or `event_failed`, the event's id, its kind as the reason), and nothing else of the event is logged. The receiver fetches anything more with its own read-only token (sb-api(3), Authentication; SB-2306), so the cell checks every read as that token's person (LAW-01). A key that can't be read sends nothing and fails the run.

### Pagination

List endpoints return `{ "items": [...], "next": "<cursor>" }`. Pass `?cursor=` to continue. Cursors are opaque and expire after 1 hour.

### Rate limits and budgets

`429` with `EBUDGET` when the tenant's `budget_usd_month` or the per-user rate limit is reached. `Retry-After` is set for rate limits, but not for budget exhaustion.

### Tracing

Every response carries `X-SB-Trace: tr_…` and `X-SB-Release: rel_…`.

### Streams (SB-6401)

`POST /v1/ask` with `Accept: text/event-stream` answers with server-sent events (sb-ask(3), Streaming): `event: step` for each step, then one `event: answer` with the usual body, or one `event: error`. Each event's data is one JSON object on one line. Closing the stream stops the answer. No other endpoint streams.

## ERRORS

See [sb-errors(7)](sb-errors.7.md).

## LAWS

[LAW-02](sb-laws.7.md#law-02), [LAW-12](sb-laws.7.md#law-12).


## SEE ALSO

[sb-ask(3)](sb-ask.3.md), [sb-actions(3)](sb-actions.3.md), [sb-admin(3)](sb-admin.3.md), [sb-errors(7)](sb-errors.7.md)
