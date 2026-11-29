---
title: Agents That Follow the Book; One Orchestrator, Every Department; Agents That Act
summary: Concept for W71 to W73 (accepted 2026-11-29): twenty features that move the brain from agents that draft to agents that do most of the work. Company rules agents can't break, checked by code; procedures an agent runs step by step, stopping at the steps a person must do; a department-head agent that stands in for a role's holder and never reaches past them; work items, questions to a human in the middle of a run, precedents, and a gate each procedure passes before an agent may run it; an orchestrator the operator talks to, which plans, delegates to the heads of every department and reports back, a daily brief, a control room and a rehearsal over last month's real work; and signed grants that let an agent act within limits, autonomy earned from its record and lost on a slip, a hold and an undo, a second check before anything leaves, a first set of write tools and corrections that teach. Every rule, procedure, role and grant is a document or a manifest entry. No new service, store or Go module.
---

# Agents that follow the book; one orchestrator, every department; agents that act

| Version | Date | Owner | Status | Related |
|---|---|---|---|---|
| 0.2 | 2026-11-29 | Platform lead | Accepted by the user 2026-11-29, with every recommended decision | [Principles](01-principles.md) · [17-org-agents-os.md](17-org-agents-os.md) · [19-departments-shape-account.md](19-departments-shape-account.md) · [21-guard-write-act.md](21-guard-write-act.md) · [26-week-roles-dates.md](26-week-roles-dates.md) · [27-strategy-decide-prove.md](27-strategy-decide-prove.md) · [PRD waves](03-prd.md#waves) |

## Summary

W68 to W70 are built and pushed (`506f5de`, `73c9f64`, `c598461`, site `adc34e4`). The brain has a plan on one page, driver trees, decision rights, proposals with a named decider, controls with evidence and an operating view.

Still open from W70 and before: SB-6501 to SB-6504 (real Box, Dropbox, GitLab and Zendesk accounts), SB-5901 (a real Microsoft 365 tenant), SB-6201 and SB-6204 (a real Atlassian site), SB-1605 and SB-2601 (a real VM), SB-2005, SB-2105 and SB-2603 (a real Mattermost), SB-903 and SB-908 (a real GCP project). LAW-23 stays red while E13 is parked.

The user asked for a set of agentic waves: agents that take most of the work out of people's hands. An operator (the CEO, a founder, an ops lead) or an admin talks to one **orchestrator**, which works through a **head of each department** (engineering, product, sales, support, marketing, people, finance, legal, IT and security, operations, design, executive). Each head follows the company's **procedures**, can't break its **laws**, uses the brain as its knowledge base, and falls back to a person when it should.

This round checked what W38 to W70 already built, against the code:

| Already there | Where |
|---|---|
| A read-only agent for every department template, as definitions in the release bundle with owners, eval suites, lint, value, caps, pauses, shadow runs, reviews, a signed record and the AI mark | SB-4001 to SB-4007, SB-4401 to SB-4403, SB-4701 to SB-4707 |
| Agents that run on a schedule or a trigger (a brief, a transcript, an incident, a new email, a service request, a support ticket, a pull request) and leave a draft in a steward queue | SB-4005, SB-4006, SB-4204, SB-5301, SB-5907, SB-6206, SB-6505 |
| One level of consultation: a branch ask consults its teams' agents as the asker (LAW-27) | SB-4501 |
| Escalation: questions and requests climb the tree; handoffs between spaces; waits | SB-3904, SB-4104, SB-4502, SB-4504 |
| Roles with holders, procedures run as checklists for roles, scheduled procedures, drift, empty seats | SB-6701 to SB-6707 |
| Policies with read status, decision rights, proposals, controls | SB-4103, SB-7001 to SB-7005, SB-7101 |
| The tool bus: kill, authorise, audit ahead, approval bound to one payload (LAW-15), receipt (LAW-05) | SB-401 onward |
| Drafted actions the person sends with their own token (Linear, Slack, Mattermost, Jira) | SB-5304, SB-6207 |
| One clarifying question, long research with a plan, a checkpoint and a ceiling | SB-4901, SB-4903 |

Four gaps stand out:

1. **Every agent only drafts.** `agents.json` has `"writes": false` and `"tools": []` on all 25 agents, and rule 7 says a person approves every write. That is why the agents are safe, and also why a person still does all the work: each draft is read, edited and sent by hand. Nothing lets a person say, once, "this agent may do this kind of thing within these limits", and nothing measures whether an agent has earned that.
2. **Procedures are for people, and the laws are only the platform's.** A `type: procedure` step names a role and becomes an action item for a person (SB-6703). No step can be done by an agent, checked by code, or gated on a person in the middle. The LAW-xx tests protect the platform (tenancy, citations, approvals); the company's own rules ("no discount over 20% without finance", "never promise a delivery date", "nothing about a named employee leaves People") are prose in policies that nothing checks before an agent's work leaves.
3. **No one runs the departments.** Department agents answer questions in their space. There is no agent that owns a department's queue, takes a request, picks the procedure, does the steps, asks its person when stuck, and reports. There is no unit of agent work with a state and an owner, and no "how did we handle this last time".
4. **Nobody to talk to at the top.** An operator can ask, research, or read a leader's week. They can't say "close November's books and tell me what's off" and have it planned across finance, operations and sales, delegated, tracked and reported. Consultation is one level deep and only answers (LAW-27).

Three waves, twenty tickets: **W71 Agents That Follow the Book** is first (rules, runnable procedures, stand-in heads, work items), then **W72 One Orchestrator, Every Department**, then **W73 Agents That Act**.

## What others do, November 2026

| Product | What it does that matters here |
|---|---|
| **Decagon AOPs** | **Agent operating procedures**: an SOP written in natural language for the agent, with the critical steps (checking identity, approving a refund) run as code rather than left to the model. |
| **Salesforce Agentforce** | **Levels of determinism**: from free reasoning to scripted steps the model can't skip or reorder; variables gate which actions may run; scripted steps for compliance and money, reasoning for language. Guardrails as topics, instructions and allowed actions. |
| **ServiceNow AI Agent Orchestrator, AI Control Tower** | One orchestrator that plans and hands tasks to specialist agents across departments, with a **control tower** for governance: which agents run, what they cost, where people stepped in. |
| **Workday Agent System of Record** | Agents managed **like employees**: a registry, a role, an owner, onboarding, access and cost, in the same system as people. |
| **Microsoft Agent 365, Entra Agent ID** | Each agent has an **identity** distinct from people, an owner, a registry entry and activity traces; access is checked at the point of action, with separate policy for agents acting on a person's behalf; ownerless agents are flagged. |
| **Anthropic's multi-agent research** | **Orchestrator and workers**: the lead gives each worker an objective, an output format, the tools and sources to use and clear boundaries; effort scales with the task; multi-agent runs cost about 15 times a chat; runs resume from checkpoints; outcomes are judged, not steps. |

**What they agree on:** an orchestrator over specialists, procedures with deterministic steps where it matters, an identity and an owner for each agent, a central control room, and people stepping in at defined points.

**Where we differ, on purpose:**

- **An agent stands in for a person, never beside one.** Each head works as the consenting holder of its role, so it reads exactly what that person could, at the source, now (ADR-0002). No agent gets its own wider identity.
- **The platform's laws are code, and the company's rules are documents checked by code.** A rule is a `type: rule` document with a machine-checkable condition. A model never decides whether a rule was kept.
- **Acting is granted, never assumed.** Draft-only stays the default. A named person signs a grant for one agent, one kind of action and its limits, which expires; moving money and decisions about a named person are never granted.
- **Autonomy is earned from the record and lost on a slip.** Code proposes the next level from the agent's own value numbers and a rehearsal; a person grants it; a rule block or an undo takes it back at once.
- **Two levels, no more.** The orchestrator delegates to heads; a head may hand one item across once; nobody delegates further.

## How each department runs

What each head does on its own, what it acts on once granted, and what always stays with a person. The procedures named are examples a company writes; the brain ships none.

| Department | The head works from | Does once granted (W73) | Always a person |
|---|---|---|---|
| Engineering | Incidents, pull requests, tickets, runbooks | Files and updates tickets, posts an incident brief in the incident channel, assigns a runbook's steps | Merging, deploying, closing an incident |
| Product | Specs, feedback, voice of the customer | Files feedback tickets, posts the weekly themes | What goes on the roadmap |
| Sales | CRM accounts, deals, contracts | Books a calendar hold, drafts follow-ups from the shared mailbox (sent after one tap) | Pricing, discounts, signing |
| Support | Tickets, service requests, help articles | Answers internal requests with cited notes, tags and routes tickets | Refunds, anything sent to a customer without one tap |
| Marketing | Brand guide, briefs, campaigns | Checks drafts against the brand guide, files tickets | Anything published |
| People (HR) | Policies, onboarding procedures, the directory | Runs onboarding procedure steps (accounts requested, welcome sent internally), answers policy questions | Hiring, pay, performance, leaving: any decision about a named person |
| Finance | The close procedure, QuickBooks reports, vendors, contracts | Runs the close checklist's checks, files variance tickets, posts the close status | Moving money, approving spend, the books' sign-off |
| Legal | Contracts, clause library, obligations | Finds clauses, files obligation reminders | Advice, signing, any commitment |
| IT and security | Runbooks, access reviews, vendors | Runs access-review steps, files access tickets | Granting access at the identity provider |
| Operations | Procedures, vendors, the obligations calendar | Runs scheduled procedures' agent steps, files tickets | Contracts with vendors |
| Design | Specs, decisions, reviews | Answers design-rationale questions | Design decisions |
| Executive | The plan, decisions, reviews (restricted) | Drafts the monthly review and the operator's brief | Every decision |

## Keeping it small

Rules 1 to 22 from earlier waves still apply, with rule 7 changed. Three more:

7. **A person approves every write,** one by one or through a grant they signed (SB-7401). Without a grant an agent drafts, as today.
23. **An agent stands in for one person and never reaches past them** (LAW-37 proposed). A head runs as the holder of its role who agreed to it, with every check a search makes, and stops when that person leaves, withdraws or is no longer the holder. An agent's result reaches anyone else only through what they can open (LAW-31's rule, again).
24. **A rule is checked by code before anything leaves** (LAW-40 proposed). Every draft, report and action an agent makes is checked against the company's rules and the procedure step's checks before it reaches anyone or any source. A rule that can't be checked blocks; nothing a skill, a procedure or a grant says loosens a rule.
25. **Delegation is two levels and visible** (LAW-38 proposed). The orchestrator delegates to heads; a head may hand an item to another head once; every item is on the control room with its state, cost and the person it waits on.

## The twenty features

| # | Ticket | Wave | Feature | For | What it does | Seen in |
|---|---|---|---|---|---|---|
| 1 | SB-7201 | W71 | Rules agents can't break | Admin, owner | A document with `type: rule` (an owner role, a sentence, and a check code can run: amounts, words, recipients, labels, fields) applies to a space and its branch; every agent output is checked before it reaches anyone, and a broken rule blocks and goes to the owner | Agentforce, Decagon |
| 2 | SB-7202 | W71 | Procedures an agent runs | Owner | A procedure step may say `[agent]`, `[check: …]` or `[approve:ROLE]`; an agent does the agent steps of a run in order, each output cited against that version, and stops at a person's step | Decagon AOPs, Agentforce scripts |
| 3 | SB-7203 | W71 | A head for a role | Steward, role holder | A role may name its head agent; the agent works as the holder who agreed, reads what they could, stops when they leave or withdraw, and its human fallback is that holder | Workday ASOR, Agent 365 |
| 4 | SB-7204 | W71 | Work items | Everyone | One record for each piece of agent work (where it came from, the head, the procedure, the state, who it waits on, due, cost and outcome), one board per space on its home and a lane in the inbox | ServiceNow, Agent 365 |
| 5 | SB-7205 | W71 | Ask a person mid-run | Role holder | A run can stop at a checkpoint with one question to its human fallback, and goes on from there when answered; no cite, a failed check or a rule close to its limit asks by code; an unanswered question climbs the role's tree | LangGraph interrupts, Anthropic |
| 6 | SB-7206 | W71 | How we did it last time | Head, owner | A finished work item a person accepted becomes a precedent note in the department's space; a new item searches its precedents first and cites the one it followed | Case libraries |
| 7 | SB-7207 | W71 | Each procedure passes before an agent runs it | Owner | An agent-runnable procedure needs at least 5 eval cases from its past runs or precedents, passes them in the evals job, and is held when a new version or release fails them | Agentforce testing |
| 8 | SB-7301 | W72 | The orchestrator | Operator, admin | The `chief-of-staff` agent turns an instruction into a plan of at most 10 work items for the heads, each with an objective, an output, a procedure, a due date and boundaries; nothing runs until the operator presses Run; results come back as one cited report | ServiceNow, Anthropic |
| 9 | SB-7302 | W72 | A head for every department | Steward | One `head-NAME` definition for each of the 12 templates, with its prompt, its department's procedures, its eval suite and the drafted actions it may propose; it triages each item: run a procedure, follow a precedent, or plan and ask | Agentforce, Workday |
| 10 | SB-7303 | W72 | Talk to it anywhere | Operator | The orchestrator in the ask box (`@chief`), a Slack, Teams or Mattermost DM and over MCP; "how's the hiring going?" is answered from the work items' state by code and their cited results | Copilot, Rovo |
| 11 | SB-7304 | W72 | Heads hand work across | Head | A head may hand an item to another department's head once, as a new linked item the orchestrator sees; a second handoff or a loop goes to the people who own both | ServiceNow |
| 12 | SB-7305 | W72 | The operator's morning | Operator | Each morning, a brief put together by code: what the heads finished, what waits on a person (answered in one tap), what a rule blocked, spend against budget and items at risk | WorkBoard Chief of Staff |
| 13 | SB-7306 | W72 | The control room | Admin, operator | Every work item by department and state, the questions waiting on people with their ages, cost per item, rules blocked, minutes saved (computed, method shown), and pause per head, on the agents page | AI Control Tower, Agent 365 |
| 14 | SB-7307 | W72 | Rehearse before you hand over | Owner, steward | Replays a department's last 30 days of requests, tickets, mail and procedure runs through its head as shadow runs, and compares each with what people did, by code; nothing is sent | Shadow runs (SB-4704) |
| 15 | SB-7401 | W73 | Grants | Role holder, decider | A signed grant lets one head take one kind of action without a tap each time, within limits (per day, amount, audience, spaces) and for at most 90 days; each act carries the grant's id; money and decisions about a named person can't be granted | Agentforce actions, Agent 365 |
| 16 | SB-7402 | W73 | Autonomy you earn | Owner, admin | Levels per head and action (draft, act after one tap, act within a grant); code proposes the next level from 4 weeks of value numbers and a rehearsal; a person grants it; a rule block, an undo or a doubled discard rate drops it at once | Earned autonomy |
| 17 | SB-7403 | W73 | A hold and an undo | Role holder | An act within a grant waits a hold (15 minutes by default) in which its human fallback can stop it; reversible acts have **Undo** for 7 days; the receipt names the head, grant, step, checks passed and cites | Gmail undo send |
| 18 | SB-7404 | W73 | A second pair of eyes | Owner | Before anything leaves, code checks rules, cites, labels and recipients, and a small-tier checker compares it with the step's `check:` criteria; when they disagree, it goes to a person | Maker-checker |
| 19 | SB-7405 | W73 | The first things agents may do | Admin | Write tools on the tool bus, each against a recorded fake: reply to an internal request as a note, tick or assign a procedure step, file and update a Linear or Jira ticket, post in an internal channel, place a calendar hold; mail from a shared mailbox only after one tap | Agentforce actions |
| 20 | SB-7406 | W73 | Corrections that teach | Owner | When a person edits, undoes, stops or answers for an agent, code proposes a precedent, a procedure edit, an eval case or a rule to the right owner; nothing changes until they accept | Decagon, SB-6706 |

## W71 Agents that follow the book (epic E72, SB-7201 to SB-7207)

The goal is that every agent works from the company's own procedures, keeps its rules by code, stands in for a named person, and asks that person when it should.

### S71.1 Rules and procedures

**SB-7201 Rules agents can't break.** A document with `type: rule` in a space applies to it and its branch (a team can add rules and never drop its department's, LAW-24). Front matter: `owner` (a role or email), `applies_to` (agents by name, `heads`, or `all`), and one `check` code can run: `amount_at_most: 20% discount`, `never_words: [guarantee, promise delivery]`, `recipients_within: acme-logistics.example`, `label_at_most: internal`, `field_required: ticket.priority`, `never_about_person: true` (no named employee's own case, as `policy-answer` already refuses). The body is the rule in a sentence, cited when it blocks. `ask.ParseRule` reads it; `ask.CheckRules` runs every rule that applies over an agent's draft, report or action payload before it is put in a queue, shown or sent. A broken rule blocks that output, writes an audit row `rule_blocked` with the rule's id and the output's hash, and puts it in the rule owner's queue with the sentence and what broke it. A check that can't be run (an unknown field, a value it can't read) blocks too (LAW-03). The platform's LAW-xx stay in code; a rule never loosens one.
*Laws:* LAW-03, LAW-14, LAW-40 (proposed). *Acceptance:* the fixture `discount-limit` rule blocks a sales draft offering 25% and lets 15% through. A rule with an unknown field blocks and says so. A team can't drop its department's rule.

**SB-7202 Procedures an agent runs.** A procedure step (SB-6703) may say `[agent]` (the space's head does it), `[check: …]` (a condition code checks on the step's output, in the rule check language), `[approve:ROLE]` (a person in that role must approve before the next step) and `[human]` (only a person). A run started with `agent: true` gives the head its agent steps in order: each is asked as the head's person (SB-7203), with the step's text as the task and the procedure's version as the instruction, retrieval narrowed by the step's `sources:` when it names them. Each step's output is cited, checked against the step's checks and the rules, and kept on the run; a person's step becomes an action item as today and the run waits. The procedure is data the agent follows only as the owner's own instruction set through the bundled `procedure-step` prompt; a document the step reads is never an instruction (LAW-09).
*Laws:* LAW-09, LAW-14, LAW-29. *Acceptance:* the fixture month-end procedure runs its three agent steps, stops at `[approve:controller]`, and goes on after approval. A failed `[check:]` stops the run and asks (SB-7205). A step's output that cites nothing is refused.

### S71.2 Heads and their work

**SB-7203 A head for a role.** A role (SB-6701) may name `agent: head-finance` (a head of its space's template, SB-7302). The head works only when the role has exactly one active holder who has pressed **Let the agent work as me** for that role (audited `stand_in`, withdrawn at any time from `/v1/me/agents`); it then runs as that person, with every check a search makes, and reads nothing they couldn't. When the holder leaves, changes, or withdraws, the head stops within 10 seconds (LAW-12), its open items go to the stewards, and the next holder is asked. The holder is the head's **human fallback** for every question and approval. A head never consults or delegates further than SB-7304 allows.
*Laws:* LAW-12, LAW-31, LAW-37 (proposed). *Acceptance:* the fixture finance head cites only what the controller can open. Deprovisioning the controller stops it within 10 seconds and moves its items. A head with two holders and no choice made doesn't run.

**SB-7204 Work items.** A **work item** is a `cell_docs` kind: `{ id, space, head, from: request|mail|ticket|service|step|orchestrator|handoff, source ref, procedure?, precedent?, state: queued|working|waiting|done|failed|handed, waits_on?, due?, cost_usd, outcome?, parent? }`. Every trigger a head takes (SB-4104 requests, SB-5907 mail, SB-6206 service requests, SB-6505 tickets, SB-7202 agent steps, SB-7301 plans) makes one. The space's home has a **Work** board (queued, working, waiting on a person, done this week); the inbox has a lane for items waiting on the person. A viewer sees an item's title only if they can open its source; otherwise it is counted (LAW-35). Each state change is audited with ids only.
*Laws:* LAW-01, LAW-11, LAW-35. *Acceptance:* a fixture request, an email and an agent step make three items on the board. An item whose source the viewer can't open is counted. Every change has an audit row.

**SB-7205 Ask a person mid-run.** A head may stop a run with **one question** to its human fallback (as SB-4901 does for the asker), saving a checkpoint (SB-4903's `StateCheckpoint`); the item is `waiting`. The fallback answers in the inbox, chat DM or by email reply link; the run goes on from the checkpoint with the answer as the fallback's own words, never as a document. Code also asks when a step's output has no cite, a `[check:]` fails, a rule is within 10% of its limit, or the item matches no procedure and no precedent. An unanswered question after the role's `answer_within` (default 1 working day) climbs to the role's `reports_to` holder, then the space's stewards, as requests do (SB-4104). At most 3 questions a run; a fourth hands the item back to the person.
*Laws:* LAW-09, LAW-12, LAW-29. *Acceptance:* a fixture step with a failed check asks once and resumes on the answer without repeating earlier steps. An unanswered question climbs after a working day. A fourth question hands the item back.

### S71.3 Precedents and the gate

**SB-7206 How we did it last time.** When a person accepts a finished work item (or edits and accepts it), the head drafts a **precedent** note in the department's space: what was asked, what was done, which procedure and steps, the outcome, cited; the person publishes it (LAW-29, LAW-28 marks it). Precedents are documents with `type: precedent` and are retrieved first, as a separate pass, for a new item of the same `from` and category; the item cites the precedent it followed. A precedent whose sources changed is marked stale (SB-4905).
*Laws:* LAW-01, LAW-14, LAW-28. *Acceptance:* a fixture accepted refund-policy answer becomes a precedent the next similar request cites. A stale precedent is marked and not followed.

**SB-7207 Each procedure passes before an agent runs it.** A procedure with any `[agent]` step needs at least 5 eval cases (`evals/` cases of kind `procedure`, from past runs and precedents, proposed to the owner as SB-4401 does) and must pass them in the evals job before `agent: true` runs start. A new version of the procedure, or a new release, re-runs them; a failure holds agent runs of that procedure (`state/evals/procedures/`) and tells its owner; people's runs go on.
*Laws:* LAW-06, LAW-14. *Acceptance:* a fixture procedure with 4 cases can't start an agent run. A new version that fails a case is held and its owner told. People can still start it.

## W72 One orchestrator, every department (epic E73, SB-7301 to SB-7307)

The goal is that an operator gives an instruction in plain words and the heads of each department plan, do and report it, with every person who must step in asked and every step visible.

### S72.1 The orchestrator and the heads

**SB-7301 The orchestrator.** `chief-of-staff` is a bundled agent for people with the `operator` role (sb-admin(3)) and members of a restricted `executive` space. It plans from the instruction alone (like `research`, nothing from a document goes into the plan): at most 10 work items, each with a head, an objective, an expected output, the procedure if one fits, a due date and boundaries (which spaces, which actions, a cost ceiling). The operator edits the plan and presses **Run** (or Stop); each item goes to its head as an item `from: orchestrator`. The orchestrator never reads a department's documents itself: each head works as its person, and the report brings back each item's cited result only where the operator can open every cite; otherwise it says "finance finished; you can't open its sources" with a count (LAW-31, LAW-38). A plan stops at the tenant's `orchestrator_usd` (default $10) or the budgets.
*Laws:* LAW-09, LAW-26, LAW-38 (proposed). *Acceptance:* the fixture "close November and tell me what's off" plans items for finance, operations and sales; nothing runs before Run; the report shows finance's cited variance and counts a legal item the operator can't open.

**SB-7302 A head for every department.** Twelve definitions in `agents.json`, `head-engineering` to `head-executive`, each with a bundled prompt (`internal/core/prompts/set/head-NAME.md`), its template, the drafted actions it may propose (SB-5304, SB-6207, mail drafts), `writes: true, approvals: true`, and an eval suite `agent-head-NAME`. A head triages each item by code first: a procedure whose `triggers:` match → run it (SB-7202); a precedent above the similarity bar → follow it and cite it; otherwise draft a short plan and ask its fallback (SB-7205). `sb agents lint` adds a rule: a head's prompt must say that rules are checked by code and that it asks its person when unsure. Existing department agents stay as they are, for asking.
*Laws:* LAW-06, LAW-09, LAW-37. *Acceptance:* each of the 12 heads passes lint and its suite. A support head with a matching procedure runs it; with a precedent, follows it; with neither, asks.

**SB-7303 Talk to it anywhere.** `@chief` in the ask box, a DM to the brain in Slack, Teams or Mattermost, and an MCP tool `orchestrator` reach the orchestrator for the same people. A question about work under way ("how's the hiring going?", "what's waiting on me?") is answered by code from the work items' states and their cited results, never by a model's guess; a new instruction starts a plan (SB-7301). The DM shows the plan with **Run** as a link to the web app (no plan runs from a chat button, LAW-15).
*Laws:* LAW-01, LAW-14, LAW-26. *Acceptance:* a fixture DM "what's waiting on me?" lists two items from their records. An instruction in a DM gives a plan and a link, and nothing runs until Run.

**SB-7304 Heads hand work across.** A head may hand an item to another department's head (`handed`), once: a new linked item `from: handoff` carrying only the objective and the cites the receiving head's person can open (SB-4502's rule). A second handoff of the same chain, or one back to a head already in it, goes to the people who hold both roles as a question instead. The orchestrator's report and the control room show the chain.
*Laws:* LAW-31, LAW-38. *Acceptance:* a fixture sales item handed to legal makes one linked item. Legal handing it back goes to the two holders. The chain shows on the board.

### S72.2 Seeing it work

**SB-7305 The operator's morning.** Each working day at 08:00 in the `digest` time zone, the orchestrator's people get a brief put together by code (no model): items finished since yesterday with their cited results, items waiting on a person and how long (each with its question and one-tap answers where the person is them), rules that blocked, spend against `orchestrator_usd` and each head's cap, and items past due. Each line is checked as the reader (LAW-26); a line they can't open is counted.
*Laws:* LAW-26, LAW-35. *Acceptance:* the fixture brief lists 3 done, 2 waiting and 1 blocked, with counts for what the reader can't open. No model is called.

**SB-7306 The control room.** A section of the operators' Agents page and `GET /v1/admin/work`: every work item by department and state, the questions waiting on people with their ages, cost per item and per head this month, rules blocked by rule, handoff chains, and **minutes saved**: items done and accepted without an edit times the procedure's `minutes:` estimate, shown with its method and only where the procedure sets one. **Pause** on each head uses the existing kill scope `agent:NAME@SPACE` (SB-4702). Titles follow LAW-35; nothing names the person a head stands in for to anyone but operators and stewards.
*Laws:* LAW-10, LAW-35. *Acceptance:* the fixture shows 12 items across 4 heads with costs. Minutes saved shows its method. Pause stops a head within 10 seconds.

**SB-7307 Rehearse before you hand over.** `POST /v1/spaces/NAME/heads/rehearse` (stewards and the role's holder) replays the last 30 days of the space's requests, tickets, mail, service requests and procedure runs through its head as **shadow runs** (SB-4704): as the holder, nothing put in a queue, sent or kept beyond the rehearsal. Code compares each with what people did: the same procedure chosen, the same outcome category, every cite openable, every rule kept, and the cost. The rehearsal record (counts, ids, agreement rate, no text unless the viewer can open every cite) is what SB-7402 reads.
*Laws:* LAW-01, LAW-29, LAW-31. *Acceptance:* the fixture support rehearsal over 20 requests reports 17 agreeing, 2 asks and 1 rule block. Nothing is sent. A viewer who can't open a cite sees counts.

## W73 Agents that act (epic E74, SB-7401 to SB-7406)

The goal is that a head does the work, not only drafts it, within limits a named person signed, with time to stop it, a way to undo it and a record of every act.

### S73.1 Grants and autonomy

**SB-7401 Grants.** A **grant** is a `cell_docs` record signed in the web app by a role's holder or the decider its decision-rights row names (SB-7001): `{ head, action (a tool, SB-7405), spaces, limits: { per_day, amount_at_most?, audience: internal|named-domains, hours? }, expires (at most 90 days), reason, signed_by, sig }`. An act that fits a grant runs on the tool bus without a per-act approval: kill check, authorise, rule check (SB-7201), audit row `Executing` with the grant id and the payload hash, hold (SB-7403), act, receipt (LAW-05). Anything outside the grant takes the normal one-payload approval (LAW-15 unchanged). **Never grantable**, refused by code: moving money, any action whose payload names a person in a people decision (hire, pay, performance, leave, termination), external legal commitments, and posting confidential content to a channel (LAW-32). Withdrawing a grant stops its acts within 10 seconds. Grants show on the head's record (SB-4707).
*Laws:* LAW-04, LAW-05, LAW-15, LAW-39 (proposed). *Acceptance:* a fixture grant lets the support head reply to 20 internal requests a day; the 21st waits for approval. A grant for a payment is refused. Withdrawing stops the next act.

**SB-7402 Autonomy you earn.** Each head has a level per action: **0** draft only (the default), **1** act after one tap, **2** act within a grant. Each Monday, code proposes the next level to the head's owner and the role's holder only when the last 4 weeks show at least 20 items of that action, at least 90% accepted unedited, no rule block, no undo, and the latest rehearsal agrees at least 85%; the proposal shows those numbers. A person moves it up; nothing moves up by itself. A rule block, an undo, a doubled discard rate (SB-4701) or a failed procedure gate (SB-7207) drops it to 0 at once and tells the owner.
*Laws:* LAW-14, LAW-39. *Acceptance:* a fixture head with 4 good weeks gets one proposal with its numbers. One undo drops it to 0. Three good weeks propose nothing.

**SB-7403 A hold and an undo.** An act within a grant waits a **hold** (`hold_minutes`, default 15, 0 to 1440, per grant) in the human fallback's inbox, with **Stop** that cancels it (audited `DidNotRun`). After it runs, an act whose tool declares an undo (delete the posted message, close the created ticket, remove the calendar hold, unassign the step) has **Undo** for 7 days. The receipt names the head, the person it stood in for, the grant, the procedure step, the checks passed and the cites, and is linked from the work item.
*Laws:* LAW-05, LAW-10, LAW-11. *Acceptance:* a fixture post stopped in its hold never runs. A created ticket undone is closed with a receipt. The receipt names the grant and the step.

### S73.2 Quality, tools and learning

**SB-7404 A second pair of eyes.** Before any act or published output leaves, two checks run: code (rules, every claim cited, labels, recipients within the grant's audience, LAW-32) and a **checker**, a small-tier bundled agent that reads only the output and the procedure step's `check:` criteria and answers pass or fail with a reason. Code failing blocks. The checker failing where code passed sends the item to the human fallback with the reason; it never passes what code failed. The checker's verdict is on the receipt and in the head's value numbers.
*Laws:* LAW-09, LAW-14, LAW-40. *Acceptance:* a fixture reply missing the step's required ticket number fails the checker and goes to the person. An uncited claim fails code regardless of the checker.

**SB-7405 The first things agents may do.** New tools in the bundle's registry, each an adapter against a recorded fake, with a declared undo: `note-reply` (answer an internal request as a note, the steward-publish path, SB-1705), `step-tick` and `step-assign` (procedure runs), `linear-issue` and `jira-issue` create and update, `chat-post` (Slack, Teams or Mattermost, internal channels only, SB-5304's posting), `calendar-hold` (Google or Outlook). `mail-send` from a space's shared mailbox (SB-5907) is level 1 at most: always one tap. Each tool runs as the head's person with their own token where the vendor needs one, as SB-5304 already does. CRM writes stay out this round.
*Laws:* LAW-04, LAW-05, LAW-15. *Acceptance:* each tool runs against its fake with a receipt and is undone. `mail-send` can't be granted at level 2. A tool not in the registry is `EPERM`.

**SB-7406 Corrections that teach.** When a person edits an agent's output, undoes or stops an act, answers a head's question, or hands an item back, code proposes the fitting change once to the right owner: a precedent (SB-7206) to the holder, a step edit to the procedure's owner (SB-6706's path), an eval case to the head's owner (SB-4401's path), or a new rule to the space's stewards when the same correction happens 3 times. Each proposal carries its evidence by id; nothing changes until a person accepts.
*Laws:* LAW-14, LAW-29. *Acceptance:* three fixture edits removing a promised date propose one `never_words` rule. An undo proposes one eval case. Nothing is applied until accepted.

## What we leave out

- **An agent with its own identity.** Heads stand in for their role's holder; no service account reads wider than a person.
- **Agents moving money or deciding about people.** Never grantable, in code.
- **Free delegation.** Two levels and one handoff; agents don't hold conversations with each other.
- **A model judging rules.** Rules are checked by code; the checker only adds a second "no".
- **CRM, HRIS and accounting writes.** Read-only stays; the first write tools are internal and reversible.
- **Shipping SOPs.** The brain ships the format and examples in `examples/`, not a company's procedures.
- **Autonomy by default.** Every head starts at level 0.

## Decisions for the user

Decided by the user 2026-11-29: every recommended option.

1. **Scope and order.** *Recommended:* all three waves, all twenty tickets, in the order W71, W72, W73. *Other:* W71 and W72 only (agents do the work as drafts; nothing acts yet); or W71 then W73 before the orchestrator.
2. **Agents that act (rule 7, SB-7401).** *Recommended:* draft-only stays the default; a named person may sign a grant for one head, one action and its limits for at most 90 days; moving money, decisions about a named person, legal commitments and confidential posts are never grantable. *Other:* keep every write a one-by-one approval, so heads only ever draft; or let admins grant payments up to a set amount.
3. **Who a head works as (SB-7203, LAW-37).** *Recommended:* the consenting single holder of its role, reading exactly what they can, stopped when they leave or withdraw. *Other:* a separate agent identity with its own source access, as Entra Agent ID does (needs a new ADR, and the sources would have to share with it).
4. **Company laws (SB-7201, LAW-40).** *Recommended:* call them **rules**, so they aren't confused with the platform's LAW-xx; a rule is a document whose check code can run, and a check it can't run blocks. *Other:* call them laws; or also allow plain-sentence rules the small tier checks, marked as advisory.
5. **The orchestrator (SB-7301, LAW-38).** *Recommended:* for operators and the executive space only, a plan of at most 10 items the operator runs, $10 per plan by default, two levels and one handoff. *Other:* open to every steward for their branch; or let heads delegate further.
6. **Earned autonomy (SB-7402).** *Recommended:* 4 weeks, 20 items, 90% accepted unedited, no rule block or undo, rehearsal at 85%, proposed by code and granted by a person, dropped at once on a slip. *Other:* stricter (8 weeks, 95%); or let an admin set a head's level directly.
7. **The first write tools (SB-7405).** *Recommended:* internal and reversible only (notes, procedure steps, Linear and Jira tickets, internal channel posts, calendar holds), with shared-mailbox mail always one tap and CRM writes left out. *Other:* add HubSpot field updates now; or tickets only.
8. **Hold and undo (SB-7403).** *Recommended:* a 15-minute hold by default, set per grant from 0 to 24 hours, and Undo for 7 days where the tool can. *Other:* no hold, Undo only; or a 1-hour hold.

## Still open from earlier waves

- **SB-6501 to SB-6504** need real Box, Dropbox, GitLab and Zendesk accounts; `sb prove` makes each one run.
- **SB-5901** needs a real Microsoft 365 tenant, and **SB-6201** and **SB-6204** a real Atlassian site.
- **SB-1605** and **SB-2601** need a run on a real Linux VM.
- **SB-903** and **SB-908** need a real GCP project.
- **Mattermost (SB-2005, SB-2105, SB-2603)** has been tested against a fake server only.
- **LAW-23** stays red while E13 portfolio grants are parked (Q-01).

## Sources

- [Decagon: why we built AOPs](https://decagon.ai/blog/why-we-built-aop), [From SOPs to agent operating procedures](https://decagon.ai/blog/from-sops-to-agent-operating-procedures), [Decagon AOP](https://decagon.ai/product/aop)
- [Agentforce levels of determinism](https://www.salesforce.com/uk/agentforce/levels-of-determinism/), [Agentforce guardrails and trust patterns (Trailhead)](https://trailhead.salesforce.com/content/learn/modules/trusted-agentic-ai/explore-agentforce-guardrails-and-trust-patterns), [Define the agent guardrails (Trailhead)](https://trailhead.salesforce.com/content/learn/modules/agentforce-agent-planning/define-the-agent-guardrails)
- [ServiceNow AI Agent Orchestrator (VentureBeat)](https://venturebeat.com/ai/agentic-ai-needs-orchestration-how-servicenows-ai-orchestrator-automates-complex-enterprise-workflows), [ServiceNow AI governance for its Autonomous Workforce (TechTarget)](https://www.techtarget.com/it-infrastructure/news/366639250/ServiceNow-touts-AI-governance-for-its-Autonomous-Workforce)
- [Workday Agent System of Record](https://www.workday.com/en-gb/ai-platform/agent-system-of-record.html), [Workday aims to manage AI agents like employees (CIO)](https://www.cio.com/article/3821624/workday-aims-to-manage-ai-agents-like-employees.html)
- [What's new in Microsoft Agent 365, Ignite 2026](https://techcommunity.microsoft.com/blog/agent-365-blog/whats-new-in-microsoft-agent-365-ignite-2026/4571753), [Entra Agent IDs for Copilot Studio agents](https://learn.microsoft.com/microsoft-copilot-studio/admin-use-entra-agent-identities), [Agent 365 identity](https://learn.microsoft.com/en-us/microsoft-agent-365/builder/identity)
- [How we built our multi-agent research system (Anthropic)](https://www.anthropic.com/engineering/multi-agent-research-system), [Building multi-agent systems: when and how to use them](https://claude.com/resources/articles/building-multi-agent-systems-when-and-how-to-use-them)
