---
title: "sb-departments(7)"
man: "7"
summary: The department catalogue - twelve space templates plus custom, and the four access practices they follow (W8 draft).
---

# sb-departments(7)

## NAME

sb-departments — the department templates a company starts its spaces from, and the access practices behind them

## SYNOPSIS

```text
engineering · product · design · sales · marketing · support · people
finance · legal · it-security · operations · executive · custom
```

## DESCRIPTION

A **template** is data: a label default, default sources, default agents, retention and an eval suite. A space names one ([sb-space(5)](sb-space.5.md)), and every field it sets itself wins. Companies rename, merge or drop templates, and add their own spaces from `custom`. Every template field is an ordinary manifest field, for everyone, never per-company code (P3). The catalogue is data: `internal/core/manifest/catalogue.json`, which `sb tenant check` reads and every release bundle pins by hash (sb-release(7), Bundles; SB-1101). A test holds the file and the table below to each other, so neither can change alone. `sb space init` starts a space from a template (sb-space(1)), and `sb space templates` prints the catalogue.

### The catalogue

| Template | Label default | Default sources | Default agents | Retention | Who else usually reads it |
|---|---|---|---|---|---|
| `engineering` | internal | code, tickets, docs, chat | `ask`, `incident-summary` | tenant's | Product, Design, Support (read), IT/Security |
| `product` | internal | docs, tickets | `ask`, `spec-digest` | tenant's | Engineering, Design, Sales and Marketing leads |
| `design` | internal | docs | `ask`, `design-rationale` | tenant's | Product, Engineering, Marketing |
| `sales` | confidential | crm, docs | `ask`, `draft-reply`, `account-brief` | tenant's | Finance, Support, Executive |
| `marketing` | internal | docs, chat | `ask`, `draft-reply`, `brand-check` | tenant's | Sales, Product |
| `support` | internal | tickets, docs | `ask`, `draft-reply`, `case-brief` | tenant's | Engineering, Product, Sales |
| `people` | restricted | hris, docs | `ask`, `policy-answer` | 365 days | Managers for their own reports only; Legal for cases |
| `finance` | restricted | accounting, docs | `ask`, `close-checklist` | tenant's | Executive, budget owners for their own lines |
| `legal` | restricted | docs | `ask`, `clause-finder` | tenant's; a legal hold overrides it | Executive; deal teams by matter |
| `it-security` | confidential | docs, tickets | `ask`, `runbook-answer` | tenant's | Engineering |
| `operations` | internal | docs | `ask`, `sop-steps` | tenant's | Finance, Sales |
| `executive` | restricted | docs | `ask`, `exec-brief` | tenant's | Board, named deal teams |
| `custom` | internal | any | `ask` | tenant's | whoever its members are |

Some content needs more than the template's default:

- **Engineering:** secrets and security findings are `restricted` wherever they appear.
- **Sales:** deal terms and forecasts are `confidential`.
- **Support:** customer personal data is `confidential`.
- **People:** compensation, performance reviews and case files are **never ingested by default**. Policies and the handbook are `internal`, so everyone can ask about them.
- **Finance:** every workflow needs a different approver than its requester (segregation of duties). Unreleased results and payroll are `restricted`.
- **Legal:** privileged matters are `restricted`; approved policies are `internal`.
- **Executive:** board packs and M&A work sit behind barriers, not only labels.

### The four practices

The templates follow four practices that almost every company with a mature access model uses. Each one is built into the platform.

1. **Roles from the directory, refined by attributes.** Most access comes from group membership: you're in the Finance group, so you can use the Finance brain. Attributes from HR refine it: department, level, location, cost centre and manager, read from SCIM's enterprise extension the same way the cell already reads groups. For example, a manager may see their own reports' People records, and nobody else's.
2. **Classification.** Every document has one of four labels, `public`, `internal`, `confidential` or `restricted`, with a default per source and per department. A label set at the source wins.
3. **Need to know, and barriers.** HR cases, legal matters, unreleased results and M&A work are visible only to a named group. Some groups must not see each other's work at all, which is an information barrier (an ethical wall). Labels and barriers are separate controls: a label says how sensitive something is, and a barrier says who must never meet.
4. **Joiner, mover, leaver, and access reviews.** Access changes the moment someone joins, changes team or leaves, within 5 minutes (LAW-21). Each quarter, every space's stewards re-certify who has access, a standard SOX and SOC 2 control (W12).

### Account brief (SB-4605)

In a `sales` space that runs `account-brief`, or a `support` space that runs `case-brief`, **Account brief** on a CRM account the person can open (sb-ask(3), Account brief) gathers, by code and checked as them: the account's own record, its open tickets, the notes and documents of the last 90 days that name it, and the contracts and proposals that name it, with its renewal date when the CRM record has a `Renewal:` line and the owners among the cited documents. The space's agent writes one cited section of each, as the person. With `prep: true`, a meeting whose attendees share the account's domain gets the brief 30 minutes before. `personal_data` fields stay masked as ingest masked them (sb-ingest(7)), and nothing is written to the CRM.

### Rhythms (SB-4801)

A **rhythm** is a named playbook for a recurring moment: a few dated steps started for a person, a collection or the space, each one a part already built (a draft from an agent, a routine, a goal check-in or a request) offered on its day to one named approver. Five come built in: `onboarding` (SB-4802, sb-onboarding(7)), `kickoff` and `close-out` (SB-4803, SB-4804, sb-spaces(7), Projects), `quarterly-planning` (SB-4805, Quarterly planning below) and `one-on-one` (SB-4807, sb-agents(7), 1:1 prep); a space adds its own, or replaces a built-in one, under `rhythms` in its manifest (sb-space(5)), proposed by a steward and linted like skills: at most 12 steps over at most 120 days, each with an approver.

A steward starts one with `POST /v1/spaces/NAME/rhythms` (`{ rhythm, subject }`, the subject a person's email or a collection id) or from the space's home. A rhythm with a `plan` waits as **proposed** until its plan's approver (the subject's manager from SCIM, or with none the space's stewards) presses **Approve** (`POST /v1/rhythms/ID/approve`); its days count from then. Each step whose day has come lands, as its approver's own draft or prompt, in their queue and their inbox (sb-ask(3), One inbox), drafted as them from what they can open now; a step for the stewards lands in the space's queue. A step is done once its approver answers or discards it. Nothing a step holds is published, sent or created without its approver doing it (LAW-29).

`GET /v1/spaces/NAME/rhythms` lists the space's rhythms with each step's day, approver, due date and state: a steward sees every one, anyone else the ones they started, are the subject of or approve a step of. Each read checks the subject first: a person who has left the space, or a project that has closed, stops the rhythm at once, its waiting steps skipped. Its starter, its subject or a steward stops it with `POST /v1/rhythms/ID/stop`. Every start, approval, step, stop and finish is in the audit log, by id. The jobs service runs the rhythms with the notify job: it starts onboarding for people SCIM added since its last run and offers the steps whose day has come.

### Quarterly planning (SB-4805)

Fourteen days before a quarter ends, the jobs service starts each space's `quarterly-planning` rhythm once, unless the space's manifest replaces or drops it. Its day-0 step is a `goal-plan` draft in the space's steward queue, drafted as the space's first active steward: next quarter's proposed goals, one line for each of this quarter's goals of the space that isn't done (at most 10), marked **carry over**, or **at risk** when its last check-in said at risk or off track, each cited to the goal's document, then the space's requests this quarter counted by category. It is put together by code from the goals and queue the steward can open, not written by a model. The steward edits it and publishes each goal as usual (sb-spaces(7), Goals); a proposed goal starts nothing (LAW-16). A space with no goal to carry over gets no draft.

`GET /v1/spaces/NAME/planning`, for the space's stewards, rolls up the latest planning draft of the space and each of its teams: `{ "space", "quarter", "teams": [{ "space", "proposed": [{ "title", "cite", "why" }], "hidden" }], "overlaps": [{ "teams", "goals", "term" }] }`. A proposed goal is listed only when the steward can open its cite; the rest are counted in `hidden` (LAW-01). Two teams' proposed goals are flagged as a possible overlap when their titles share a glossary term of the space, or two words of four letters or more. An overlap is a flag for the stewards to talk about, never a merge.

### Run the week (SB-6601 to SB-6607)

A team runs its week on a few numbers, a ranked list of what's wrong and one meeting. Each of them is a document the team already keeps, or an item in its stewards' queue: the brain never keeps a record of its own, and no model writes a number.

**Metrics** (SB-6601). A document whose front matter (sb-ingest(7)) says `type: metric` is a metric:

| Key | Value | Default |
|---|---|---|
| `owner` | the email of the person it is computed as | required |
| `target` | a number | required |
| `unit` | `count`, `percent`, `currency` or `days` | `count` |
| `direction` | `up` (on target at or above it) or `down` (at or below it) | `up` |
| `cadence` | `weekly` or `monthly` | `weekly` |
| `source` | where the number lives, below | required |

A metric with a missing or bad key is shown to nobody with a value: its owner sees it under `problems` on the scorecard, with each reason.

**Numbers from where they live** (SB-6602). Each Monday, on the notify job's first run of the ISO week, the brain computes each metric of a space **as its owner** (the one active person with its `owner` email; a metric with none keeps its old values), by code:

| `source` | Keys | Value |
|---|---|---|
| `sheet` | `sheet` (the sheet's path, or `KIND:PATH`), `column`, `op` (`sum`, `count`, `average`, `min`, `max`, `last`; default `sum`), `date_column`, `where` (`Column=value`), `sheet_name` | The table tool's operation (sb-ask(3), Numbers from tables) over the sheet's rows, which the owner must be able to open whole. With `date_column`, one value for each of the last 13 weeks (or months) from the rows dated in it, `YYYY-MM-DD`; without, one value for this week |
| `quickbooks` | `line` (a report line, such as `Total Income`), `report` (default `ProfitAndLoss`), `connector` (default `accounting`) | The line's value in each month's report the owner can open; always monthly |
| `hubspot` | `object` (`deals` or `companies`), `op` (`count` or `sum`), `field` (a record line, such as `Amount`), `where` (`Stage=closedwon`), `connector` (default `crm`) | Over the CRM records the metric's space holds that the owner can open |
| `tickets` | `connector`, `label`, `status` (`open` or `closed`; default `open`) | The count of the space's tickets with that label and status (the `Labels:` and `Status:` lines, sb-connector(3)) the owner can open |
| `brain` | `measure`: `requests_overdue`, `questions_open`, `goals_at_risk`, `first_reply_days`, `policy_read_share` or `found_nothing` | The space's own counts: open requests past due, open questions, goals at risk or off track, the median working days to a first reply over the last 28 days, the share (percent) of the branch's members who read the current version of the space's policies they can open (SB-6902), and the asks in the space over the last 7 days that found nothing (SB-6902) |
| `formula` | `formula`: an expression over other metrics of the space, by name (a metric's `name:`, else its file's name), with `+ - * /`, numbers and parentheses, such as `revenue = customers * price` (the left side is a label) | (SB-6905) Computed after the space's other metrics, as the owner, for each period every metric it names has a value; a metric it names that the owner can't open gives no value |

The values are kept under `state/metrics/spc_NAME.json`: for each metric its last 13 periods and the documents (`KIND:ID`) its value was counted from. Numbers and ids only; never a document's words. An answer that cites a metric carries its newest value as a passage, "computed by code", and a claim citing a metric that states a number neither passage holds is dropped (LAW-14).

**A scorecard per space** (SB-6603). `GET /v1/spaces/NAME/scorecard`, for a member of the space, returns `{ "space", "metrics": [{ "cite", "title", "url"?, "space", "owner", "unit", "direction", "cadence", "target", "points": [{ "period", "value" }], "latest"?, "green"?, "red_twice"? }], "hidden", "problems": [{ "cite", "title", "reasons" }] }`: the space's metrics and those of its teams the member belongs to, the space's own first. A metric shows with its values only to someone the source allows, now, to open the metric **and every document its value was counted from**; anyone else gets it counted in `hidden`, never named or valued (LAW-35). `?format=csv` downloads what the person sees, one row a metric and period. The space's home (Answer tab) shows the scorecard, red where a metric is off target.

**Key results** (SB-6604). A goal may name up to 5 metrics as its key results: `key_results: Shipments=500, Open bugs=3`, each a metric's title (or the end of its source id) and its quarter target. The goals list shows each one's newest value and whether it meets the quarter target, as the person sees the metric (one they can't see is named as written, with `hidden: true` and no value). A goal whose key result has been red two periods running is `at_risk: true`, its owner is told once a week while it stays so (notify kind `goal`, sb-ask(3), Notifications), and its weekly check-in (SB-4207) quotes its key results.

**`/issue` in chat** (SB-6902). In a space's channel, `/issue TEXT` (its own slash command in Slack and Mattermost; in Teams, a message that starts with `/issue`) raises an issue on that space's list as the person, as `POST …/issues` does; outside a space's channel it says where issues go. Only the issue's text is kept. A wait (sb-ask(3), Work across departments) 5 working days past its date proposes one issue to the waiting space's stewards, naming the space waited on, the date and the kind of item, never its text.

**The issues list** (SB-6605). `POST /v1/spaces/NAME/issues { "text", "cites"? }`, by any member, puts an issue in the space's steward queue (with the cites they chose to share, each one they can open); `GET /v1/spaces/NAME/issues`, for its stewards, lists `{ "open": [...], "solved": [...] }`, ranked ones first, then newest, and the solved ones of the last 28 days; `PUT /v1/spaces/NAME/issues/ID { "rank": N }` ranks one (0 to 99), and `{ "solved": true, "decision": "KIND:ID or CITE" }` marks it solved with a decision the steward can open. A metric red two periods running and a goal at risk each propose one issue, once (again only 28 days after it was solved). An issue never climbs the tree and isn't nudged: it is the team's to work. Every change is audited.

**The weekly team meeting** (SB-6606). A space that names its meeting day (sb-space(5), `meeting`) gets an agenda the working day before, on the notify job's first run after 08:00 in the `digest` time zone, drafted by code as its first active steward, in their queue: **Still open from last week** (issues a transcript said were solved, to confirm), **Metrics off target**, **Goals at risk**, **Headlines** (decisions and published updates first seen since the last agenda), **Issues** (ranked) and **Action items due** by the meeting. Each line names its document or is counted ("and 2 metrics you can't open"), at most 7 a section. No model writes it, and nothing is sent: the steward edits it, replies and publishes it as a note under `notes/NAME/meetings/`. A space's skill named `team-meeting` (sb-space(5), `skills`) renames and reorders the sections: its instruction lists them, separated by new lines or semicolons, as `Section` or `Section = New name`, in the order the agenda puts them; a section it leaves out keeps its name and follows, in the usual order. It may never drop one: a section given no name, one it doesn't know or one listed twice is refused when the manifest is applied and by `sb agents lint --manifest` (SB-6902). The skill shapes only the agenda: it is never offered as a way to write an answer and needs no `cases`.

**The meeting closes its own loop** (SB-6607). From the meeting day on, each transcript the space first saw in the week before the meeting or the two days after (a document of type `transcript`, or with "transcript" in its path) is read once, as the steward, against the open issues: an issue it seems to solve (a sentence that says decided, agreed, solved, fixed, resolved, closed or done and holds three in five of the issue's words) is marked `proposed`, with the transcript, for a steward to confirm with `PUT …/issues/ID`. Its decisions and action items are drafted as for any new transcript (SB-4006, SB-4203). The next agenda starts with what is proposed and unconfirmed.

### Who does what (SB-6701 to SB-6707)

Work belongs to roles, not names, so it survives a person moving on. A role and a procedure are documents the team keeps; the brain reads them, routes work by them and never writes to them.

**Roles and the accountability chart** (SB-6701). A document whose front matter says `type: role` is a role of the spaces that hold it: `name` (1 to 40 lower case letters, digits and dashes; else the document's file name), `holders` (a comma separated list of emails) and `reports_to` (another role's name). The body's list items are what it is responsible for. `GET /v1/spaces/NAME/roles`, for a member, returns `{ "space", "roles": [{ "cite", "name", "title", "space", "reports_to"?, "holders", "unknown"?, "vacant"?, "responsibilities"?, "under"? }], "hidden", "vacant" }`: the space's roles and its teams' the member belongs to, each the member can open, nested under the role it reports to (at most 4 deep). `holders` are the ones who are one active person now; a holder the directory doesn't know is counted in `unknown`, never named (LAW-12). Responsibilities show only to someone who can open the whole role. An answer to "who owns payroll?" cites the role like any document.

**Ask a role** (SB-6702). `POST /v1/spaces/NAME/roles/ROLE/questions { "text", "cites"? }`, by a member who can open the role, puts the question in the space's queue, marked with the role, where its stewards see it. `GET /v1/me/roles` lists the roles the person holds now, in every space they are a member of, with the open questions sent to each, and `POST /v1/spaces/NAME/roles/ROLE/questions/ID/reply { "text", "cites"? }` answers one: only someone who holds the role now may, and only cites they can open are kept. Because holders are read when they are needed, a question follows the role when its holders change. A metric's `owner` may be `role:NAME` too: it is computed as the role's first active holder. Work reaches a role from anywhere (SB-6901): `@role:NAME` in the ask box offers the space's roles the person can open, and picking one sends the question there; a request's `to_role` (sb-ask(3), Requests) puts it in the holders' own list as well as the stewards' queue; and a wait's `role` (or a goal's `waiting_role`) tells the role's active holders, as well as the stewards, when it is past its date. Each is resolved when it is needed, so it follows the role.

**Procedures you run** (SB-6703). A document whose front matter says `type: procedure` and whose body numbers its steps (`1. Export the ledger [role:payroll-owner]`, `2. Check the totals (after: 1)`, at most 30) can be started by any member who can open all of it: `GET /v1/spaces/NAME/procedures` lists them, and `POST /v1/spaces/NAME/runs { "doc": "KIND:ID" }` starts one. Each step becomes an action item (sb-ask(3), Action items) for the first active holder of the role it names, or for the person who started it, or, for a vacant role, for the space's first steward; the run keeps the procedure's version. `POST /v1/me/actions/ID/done` takes an optional `{ "note", "skipped" }`, and a step marked `(after: N)` can't be ended before step N (`EINVAL`). `GET /v1/spaces/NAME/runs/ID` shows who has each step and how it ended, to a member who can open the procedure.

**Procedures on a schedule** (SB-6704). A procedure with `schedule: weekly`, `monthly` or `quarterly` is offered to the space's stewards, in their queue, on the first working day of each week, month or quarter in the `digest` time zone, once a period. Nothing starts until a steward starts it: `POST /v1/spaces/NAME/runs { "offer": "qs_…" }` (LAW-29).

**A role changes hands** (SB-6705). The business tick keeps each role's active holders. When they change, each new holder gets a handover brief in their own queue (`/v1/spaces/me/questions`), drafted by code as them from what they can open: the role, the procedures with its steps, its open steps and questions, and the metrics it owns. Nothing of the old holder's own questions, inbox or memory is read (LAW-30). When someone also left the role, the stewards get an offer, and `POST /v1/spaces/NAME/handovers/ID/move` moves the role's open steps from the old holders to the first new one; audited.

**Procedures that drift** (SB-6706). A step skipped or ended with a note in 3 of a procedure's last 5 finished runs puts a suggested edit in the procedure's owner's queue (sb-ask(3), Suggested edits), once a version and step, with the counts and the last notes as evidence. Nothing is written to the procedure.

**Empty seats** (SB-6707). A role with no active holder (including one whose last holder was deprovisioned, at once, LAW-12) is `vacant` on the chart; its stewards are told once (notify kind `business`), its steps go to the space's first steward, questions to it wait in the stewards' queue as they always do, and the admin's week counts vacant roles.

### Strategy you can trace (SB-6903 to SB-6907)

Every piece of work should say which part of the plan it serves, and every number should say why it moved. The plan is a document the team writes; the brain reads it, links work to it and works out its numbers, and never writes a target.

**The plan on one page** (SB-6903). A document whose front matter says `type: strategy` (with `owner` and optionally `review_by`) is a space's plan. Its body's headings name its five sections, in any order and case: **Purpose**, **Values** (a list), **Long-range target**, **This year's targets** and **This quarter's priorities** (each a list, at most 12; an item is named by the text before its first colon, and `[metric: NAME]` names the metric it is measured by). A section left out is a problem shown to the owner only. A space has one plan: the newest one the brain first saw; older ones are listed for the owner and the stewards (`older`). `GET /v1/spaces/NAME/plan`, for a member, returns `{ "space", "plan"?: { "cite", "title", "url"?, "space", "owner", "review_by"?, "purpose", "values", "long_range", "items": [{ "name", "text", "metric"?, "section": "year"|"quarter", "under", "nothing"?, "metric_on_target"? }], "problems"? }, "above": [...], "hidden", "unlinked"?, "older"? }`: the space's plan and, in `above`, the newest plan of each space above it that the member can open. The space's home shows it first; an answer to "what's our strategy?" cites it like any document.

**Every goal traces up** (SB-6904). A goal or a metric names the target or priority it serves in front matter, `supports: NAME` (a target of its space's plan or a plan above it, by name or the start of its text, case and space blind), and a project names one with `supports` when it is started (sb-ask(3), Projects). Each item of each plan lists what supports it (`under`: `{ "kind": "goal"|"metric"|"project", "cite"?, "title", "space", "status"? }`) from the space and its teams, each the member can open; the rest are counted in `hidden` (LAW-35). An item nothing supports is `nothing: true`. For the space's stewards, `unlinked` lists its goals (and its teams') that support nothing in any plan they can see.

**Numbers that explain themselves** (SB-6905). A metric with `source: formula` (above) makes a driver tree. When it has two values, the scorecard ranks the metrics it names by their share of its latest change, **by substitution**: each driver alone moved from the period before to the latest, the others held, as a share of the whole change. Its row carries `formula`, `drivers: [{ "name", "cite"?, "from", "to", "share" }]` (the top three), or `drivers_hidden` when the reader can't see a driver: then no share is worked out at all. When any metric is off target or out of its usual range, the scorecard adds `that_week: { "note", "items": [{ "title", "cite" }], "hidden" }`: the decisions and published updates the space first saw in the last 7 days that the reader can open, with the note "Happened at the same time; not shown to cause it." The brain never says what caused a move.

**Early warnings** (SB-6906). Each row also carries `pace` (a straight line, by least squares, through this quarter's values, carried to the quarter's last period) and `off_pace` (that value misses the target), once it has 4 values this quarter; and `usual` (`[low, high]`: the 10th to 90th percentile of up to 13 values before the latest) and `out_of_range` (the latest is outside it), once it has 4 before it. `methods` on the scorecard says how each is worked out (rule 22). A metric off pace tells its owner once a quarter, and one out of range once a period (notify kind `goal`); the notice names no metric and no number, only the space: the scorecard shows both.

**The yearly plan** (SB-6907). A space with `yearly_plan: MM-DD` (sb-space(5)) gets, on that day after 08:00 in the `digest` time zone, once a year, next year's plan drafted by code as its first active steward across the company: **This year's targets** (each with how its metric moved, first to latest, and how much supports it), **Business reviews** (how many were drafted), **Open risks** (the top 5), **Decisions this year**, **Lessons** (from projects closed this year, each one the steward can open) and **Next year's plan, to edit** (the current plan's purpose, values and long-range target). Each line names its document; the highest label goes first (LAW-32). It waits in the stewards' queue (kind `yearly-plan`); nothing replaces the plan until a steward publishes a new `type: strategy` document (LAW-29).

### Decide and change (SB-7001 to SB-7007)

Everyone should know who decides, every proposal should end in a decision by a named person, and the people a decision affects should know about it. The brain asks, sums up and drafts; it never decides.

**Who decides what** (SB-7001). A document whose front matter says `type: decision-rights` is a chart: each list item of its body is one kind of decision, `Name | decides: ROLE | agree: ROLES | consulted: ROLES | informed: ROLES | consent: yes` (at most 40; a role by name or `role:NAME`, or a person by email; `consent` defaults to no). `GET /v1/spaces/NAME/decision-rights`, for a member, returns `{ "space", "rows": [{ "kind", "name", "decides", "agree"?, "consulted"?, "informed"?, "consent"?, "space", "cite", "inherited"?, "holders", "vacant"? }], "hidden", "problems"?, "due"? }`: the space's own rows, then those of the spaces above it that it doesn't set (`inherited`), each from a chart the member can open. `holders` are the decider's active people now; a role is looked up in the space, then up the tree. For stewards, `problems` names rows with no decider or a vacant one, and `due` the decisions past their revisit or with none to ask (SB-7004). "Who decides discounts over 20%?" cites the chart like any document.

**Proposals that end in a decision** (SB-7002). A document whose front matter says `type: proposal`, with `decider` (a role or email), `consulted` (roles or emails), `decide_by` (a date; 5 working days after it was first seen if left out), `kind` (a chart's row by name, which fills the decider, the consulted and who it informs where it leaves them out) and `informs`, is opened once by the business tick: each consulted person who can open it gets **Your input on …** in their own queue (`/v1/spaces/me/questions`, at most 20 asked), and `POST /v1/me/proposals/ID/input { "comment" }`, `{ "none": true }` or (by consent) `{ "objection" }` gives it, audited. Once `decide_by` has passed, the decider's active people get **Decide** in their own queue, with the input summed up by code: who said what, who said nothing. `POST /v1/me/proposals/ID/decide { "decision": "agree"|"decline"|"rework", "reason" }`, by someone who holds the decider now: agree or decline drafts the decision in the space's stewards' queue, by code (kind `decisions`), which a steward publishes as a note with `type: decision`, its `decider`, the `proposal` and who it `informs`; rework gives the author another window. `GET /v1/spaces/NAME/open-proposals` lists the space's proposals of the last 90 days that the member can open, the input's words only for the decider, the author and the stewards.

**Decide by consent** (SB-7003). A proposal with `mode: consent` whose row says `consent: yes` (else it is decided by its decider) passes on its day when no objection stands: its decision is drafted for the stewards, saying it passed by consent and how many were asked. An objection goes to the proposal's author (its owner at the source) in their own queue; `POST /v1/me/proposals/ID/answer { "answer" }` records an answer on the standing objections, which stand until their objector withdraws them (`{ "withdraw": true }` on input), and `{ "amend": true }` closes them and starts a new window of 5 working days. After 3 rounds, the proposal goes to its decider. Objections are named to the author and the decider, because they must be answered; they are not health check answers (LAW-36).

**Decisions that come back** (SB-7004). A decision's front matter may say `revisit_by: DATE` or `revisit_if: METRIC > N` (a metric of the space by name, `>`, `>=`, `<` or `<=`, checked by code against its newest value), with its `decider`. When it comes due, each of the decider's active people gets **Look again at …** in their own queue, once per version and reason, with what the space published since that they can open; `POST /v1/me/proposals/ID/revisit { "action": "keep"|"change"|"retire" }`: change drafts a proposal from it in their own queue, and retire asks the space's stewards, who retire documents (SB-2801).

**Tell the people it affects** (SB-7005). A decision or policy with `informs:` (roles, `space:NAME` or emails) tells each of those people who can open it, once a version, in their own queue: **For you to know: …**, and `POST /v1/me/proposals/ID/got-it` records it as a read of that version, as a policy's I've read it is (SB-4103), so the policy's read share counts it. `GET /v1/spaces/NAME/informed?doc=KIND:ID`, for its decider or a steward who can open it, is `{ "doc", "informed", "confirmed", "not_confirmed"?, "waiting", "cant_open" }`, naming who hasn't only for at most 20 people.

**Problem briefs and team agreements** (SB-7006). `POST /v1/spaces/NAME/issues/ID/brief`, by a steward, drafts a one-page brief by code in the queue: **What's wrong**, **The numbers** (the metrics it names or that proposed it, computed by code), **Possible causes** (the top 3 documents a search for it finds as the steward, each marked "found by a search, not checked"), **Options** and **Open questions** to fill in. A document with `type: agreement`, `from` and `to` (two spaces), `category` and `first_reply_days` is measured by code: of the requests of that category from a member of `from` to `to` in the last 28 days, how many got a first reply or claim within those working days. It shows on both spaces' scorecards as `agreements: [{ "cite", "title", "from", "to", "category"?, "days", "met", "total", "green" }]`, green at 90% or more.

**The team health check** (SB-7007). A space with `health_check: quarterly` (sb-space(5)) opens a check on the first working day of each quarter, after 08:00, telling its members once (notify kind `business`). `GET /v1/spaces/NAME/health-check`, for a member, gives the eight statements, whether they have answered this quarter, and each quarter's `{ "quarter", "answers", "counts"?, "comments"?, "enough" }`; `POST` with `{ "ratings": [8 × "green"|"amber"|"red"], "comment"? }` answers, once a quarter. **Only each statement's counts and who has answered are kept** (`state/health/spc_NAME.json`), never who rated what, and a comment is only counted; counts show from 5 answers (LAW-36). The space's scorecard carries the latest quarter as `health`. A statement more than half of 5 or more answers rated red proposes one issue.

### Prove it runs (SB-7101 to SB-7106)

The company should be able to show an auditor its controls work without a scramble, a leader should see where the operating system has stopped running, and a new team should get it running in an afternoon.

**Controls** (SB-7101). A document whose front matter says `type: control`, with `owner` (a role or email), `every` (`month`, `quarter` or `year`), `frameworks` (free text, such as `SOC 2 CC6.1`; the brain ships no catalogue) and `evidence` (a comma separated list of `procedure:KIND:PATH`, `policy:KIND:PATH>=90`, `access_review` and `review:KIND:PATH`), is a control. Each period its status is computed by code from the brain's own records: a procedure's runs whose every step ended in the period (SB-6703), a policy's read share now among the members who can open it against the level (SB-4103), a people review of the space completed in the period (SB-1202), a review mark on the document in the period (SB-2501). All met is `met`, some `partial`, none `missing`. `GET /v1/spaces/NAME/controls`, for a member, is `{ "space", "controls": [{ "doc", "cite", "title", "space", "owner", "every", "frameworks"?, "period", "status", "evidence": [{ "kind", "doc"?, "ref"?, "at"?, "by"?, "count", "of"?, "met" }], "why"? }], "hidden", "problems"? }`: `why` and `problems` for the control's owner and the stewards only.

**Evidence as you go** (SB-7102). In a control's last 14 days of a period, while it isn't met, its owner (the role's active holders, or with none the space's stewards) is told once (notify kind `due`), naming the space and the period's last day. A period that ended without it met proposes an issue once; two in a row propose a risk (SB-6804) once.

**The evidence pack** (SB-7103). `GET /v1/admin/evidence?framework=NAME&from=YYYY-MM-DD&to=YYYY-MM-DD`, for an admin (the last year by default, at most two), is `{ "pack": { "tenant", "framework", "from", "to", "made", "controls": [...] }, "sha256", "signed_at", "sig", "key" }`: every control naming the framework (case blind; all with none), across every space, with its status and evidence for each period that overlaps the span, at most 24 a control: ids, dates, the people the records name by email, and counts, never a document's words. It is signed with the cell's audit anchor key over the canonical pack, as an agent's record is (SB-4707). `sb evidence export` reads the same through `GET /v1/cell/evidence`, checks it and writes `evidence.json`; `sb evidence verify FILE` checks a pack with no cell (sb(1)).

**Is the system running?** (SB-7104). `GET /v1/spaces/NAME/operating`, for a member, is `{ "space", "from", "rows": [{ "space", "parts": [{ "part", "count", "total", "share" }] }] }` for the space and each team under it the member belongs to, over the last 91 days, computed by code: metrics with an owner and a target, goals with key results, goals that trace to the plan, meeting agendas published, issues solved, scheduled procedures started, roles filled, risks reviewed on time, controls met and, where it runs, the health check answered. A part with nothing to count is left out; nothing names a person. The admin's week counts the spaces with a part below half.

**Ask the records** (SB-7105). sb-ask(3), Ask the records.

**Set up in an afternoon** (SB-7106). `GET /v1/spaces/NAME/setup`, for its stewards, lists `plan`, `metrics`, `meeting`, `roles`, `procedures`, `obligations` and `decision-rights`, each with `has` (the plan and decision rights count when a space above it has them). `POST /v1/spaces/NAME/setup/PART` drafts a starter by code from what the steward can open, in the space's queue (kind `setup`, marked as the brain's, LAW-28): the plan with its goals as this quarter's priorities; a metric from the first column of numbers in its sheets; the meeting day its transcripts fall on (a setting for an admin); a lead role and who owns its documents; a procedure from a document that numbers three or more steps; an obligation from a contract's renewal or notice date; and a decision-rights chart for its first role. Nothing is set up until a steward edits and publishes it (LAW-29).

### Dates, risks and reports (SB-6801 to SB-6806)

What costs money when it's missed has a date, an owner and a reminder; and once a month the leadership team gets one cited picture of the business. Every record is a document; every number is the code's; every draft waits for a person.

**Key dates from contracts** (SB-6801). A contract is a document with `type: contract`, or any document under a folder the space names in `contracts` (sb-space(5)). Once per version, the business tick reads it **by code**, as its owner (its owner at the source, one active person): the start, end and renewal dates (`YYYY-MM-DD`, `31 January 2027` or `January 31, 2027` after words such as effective, expires or renews), the notice deadline (its "N days' notice" before the renewal, else the end) and whether it renews automatically, each with the sentence it came from. No model reads it, and a date it can't read is left out. The dates wait in the owner's own queue (`/v1/spaces/me/questions`, marked `read_by: code`), the owner is told (notify kind `due`), and `POST /v1/me/dates/ID/confirm { "dates"?: { FIELD: "YYYY-MM-DD" or "" }, "auto_renew"? }` confirms them, correcting or dropping any; audited. **Only confirmed dates remind anyone.** A new version of the contract proposes again and marks the older proposal superseded.

**An obligations calendar** (SB-6802). A document with `type: obligation`, `due: YYYY-MM-DD`, `recurs` (`monthly`, `quarterly` or `yearly`, or none) and `owner` (an email or `role:NAME`) is an obligation. `GET /v1/spaces/NAME/calendar` (`?format=ics` for an iCalendar file), for a member, lists the space's obligations and confirmed contract dates in the next 90 days and the obligations overdue, each the member can open, the rest counted. `POST /v1/spaces/NAME/calendar/done { "doc": "KIND:ID" }` marks an obligation's current due date done (kept under `state/business`, dates only); a recurring one's next date follows. Owners are reminded 60, 30 and 7 days before each date, once each (notify kind `due`; an owner gone or a role vacant reminds the stewards); an obligation 5 working days overdue is told to the parent space's stewards (its own, with no parent).

**A vendor register** (SB-6803). A document with `type: vendor`, `owner`, `annual_cost`, `contract` (the contract's path, or `KIND:PATH`) and `data` (what it holds, such as `personal`) is a vendor. `GET /v1/spaces/NAME/vendors`, for a member, lists each the member can open with its owner, cost, its contract's confirmed dates (when they can open the contract) and, with a QuickBooks connector, the last 12 months of the profit and loss lines that name it, summed by code from the reports they can open. A vendor that holds personal data and names no contract is flagged, and its owner told once (notify kind `business`).

**A risk register** (SB-6804). A document with `type: risk`, `likelihood` and `impact` (each 1 to 5), `owner`, `mitigation` and `review_by` is a risk. `GET /v1/spaces/NAME/risks`, for a member, lists the space's risks and its teams' the member belongs to, highest likelihood times impact first, with counts by team; one they can't open is counted. A risk past `review_by` is told to its owner once. An incident review drafted in the space (SB-4604), an issue open 4 weeks and a metric off target 4 periods running each propose a risk to the stewards, once: a draft note with the risk's front matter to fill in, published under `notes/NAME/risks/`.

**The monthly business review** (SB-6805). A space with `business_review: true` (sb-space(5)) gets, on the first working day of each month after 08:00 in the `digest` time zone, a review of the month before, drafted by code as its first active steward across the company (so it covers the teams under it the steward belongs to): the scorecard, goals and key results, budget against actual (last month's profit and loss lines that a QuickBooks budget names, and the totals), the top 5 risks, the dates in the next 90 days, the month's decisions and the top open issues. Each line names its document; the highest label among them goes first (LAW-32); every number is the code's (LAW-14, LAW-35). It waits in the stewards' queue: a steward edits it, replies and publishes it under `notes/NAME/reviews/`, or downloads and prints it.

**The update to everyone** (SB-6806). `POST /v1/spaces/NAME/questions/ID/update`, by a steward, on a business review already published, drafts an update for the space's whole audience: each line kept only when **every** member (at most 1000) can open every document it came from now, checked as each of them; the rest, and lines that came from no document (issues), are left out and counted (`left_out`). It waits in the queue like the review, published under `notes/NAME/updates/`, and a confidential label still never goes to a chat channel (LAW-32): the steward posts it themselves (SB-5304). Nothing is sent by the brain.

## LAWS

LAW-29 A rhythm only drafts, and stops with its subject ([sb-laws(7)](sb-laws.7.md#law-29)).


LAW-20 Restricted stays home: the `restricted` default on `people`, `finance`, `legal` and `executive` is what keeps their content out of everyone else's company-wide answers ([sb-spaces(7)](sb-spaces.7.md)).

## EXAMPLES

Starting from a template and narrowing it:

```yaml run
spaces:
  support:
    template: support
    members: [group:support, group:eng-oncall]
    scope:
      tickets: [SUP]
      docs: ["/Support/**"]
```

## SEE ALSO

[sb-spaces(7)](sb-spaces.7.md), [sb-space(5)](sb-space.5.md), [sb-onboarding(7)](sb-onboarding.7.md), [08 Department brains](../docs/08-department-brains.md)
