---
title: An Agent for Every Job; Act Wherever the Work Is; The Company Runs on Its Staff
summary: Concept for W74 to W76 (proposed 2026-11-30): twenty features that take the brain from a head for each department to an agent for every job. A catalogue of job agents and a generic one that works from a role's own documents, coverage of each job description, heads that route work to their team, hiring an agent through a decision with probation, cover for an empty seat, the AI staff on the org chart and its workload; acts in cells with barriers, grants a decider signs and the signed record, and write tools for the CRM, the support desk, documents, the code host and a company's own MCP servers; standing orders, work drawn from the plan, procedures that cross departments, one button that stops and undoes everything an agent did, what the AI staff costs and saves, and a monthly review for every agent. No new service, store or Go module.
---

# An agent for every job; act wherever the work is; the company runs on its staff

| Version | Date | Owner | Status | Related |
|---|---|---|---|---|
| 0.1 | 2026-11-30 | Platform lead | Proposed; waiting on the user's decisions below | [Principles](01-principles.md) · [17-org-agents-os.md](17-org-agents-os.md) · [26-week-roles-dates.md](26-week-roles-dates.md) · [27-strategy-decide-prove.md](27-strategy-decide-prove.md) · [28-book-orchestrate-act.md](28-book-orchestrate-act.md) · [PRD waves](03-prd.md#waves) |

## Summary

W71 to W73 are built and pushed (`8254521`, `391dd3a`, `bd8046f`, `6089c95`). Company rules are checked by code (LAW-40), agents run the marked steps of a procedure, a head of each department stands in for its role's consenting holder (LAW-37), an orchestrator plans across the heads (LAW-38), and a head acts within a grant its person signed, with a hold, an undo and a receipt, every act through the tool bus (LAW-39).

Still open from W73 and before: SB-7405's vendor tools need real accounts; SB-6501 to SB-6504 (real Box, Dropbox, GitLab and Zendesk accounts), SB-5901 (a real Microsoft 365 tenant), SB-6201 and SB-6204 (a real Atlassian site), SB-1605 and SB-2601 (a real VM), SB-2005, SB-2105 and SB-2603 (a real Mattermost), SB-903 and SB-908 (a real GCP project). LAW-23 stays red while E13 is parked.

The user's goal is an automated company operating system with an AI agent for every job in the company: a full AI staff, run by people who stay in charge. This round checked what W71 to W73 left, against the code and the devlog:

| Already there | Where |
|---|---|
| Rules checked by code before anything leaves; a check that can't run blocks | SB-7201 (LAW-40) |
| Procedures with `[agent]`, `[human]`, `[approve:ROLE]`, `[check:]` steps, each gated on five eval cases | SB-7202, SB-7207 |
| Twelve heads, one for each department template, each standing in for its role's one consenting holder | SB-7203, SB-7302 (LAW-37) |
| Work items, a Work board, questions to a person mid-run, precedents | SB-7204 to SB-7206 |
| The orchestrator, talk to it anywhere, one handoff between heads, the operator's morning, the control room, rehearsals | SB-7301 to SB-7307 (LAW-38) |
| Grants, earned autonomy, a hold and an undo, the checker, the first write tools, corrections that teach, every act on the tool bus | SB-7401 to SB-7406 (LAW-39) |
| Roles with holders, responsibilities and `reports_to`, procedures as checklists, vacant seats flagged | SB-6701 to SB-6707 |
| Decision rights, proposals that end in a named person's decision | SB-7001, SB-7002 |
| Agent owners, value, caps, pauses, shadow runs, reviews, the signed record | SB-4402, SB-4701 to SB-4707 |

Four gaps stand out:

1. **One agent a department is not an agent for every job.** A role can name only a head (`agent: head-finance`), and there are twelve heads. The accounts-payable clerk, the recruiting coordinator, the tier-1 support triager and the sales-ops analyst each have their own procedures, sources and limits, and today one generalist head does all of them or none. A role that isn't a department's head has no agent at all.
2. **A seat without a person stops its agent.** A head runs only as its role's single consenting holder. When the seat is vacant (SB-6707), which is exactly when a company most needs the work done, nothing runs. And putting an agent on a role is a setting, not a decision anyone is accountable for.
3. **Agents act in only a few places, and not at all in some cells.** W73's tools are notes, procedure steps, Linear and Jira tickets, internal channel posts, calendar holds and shared-mailbox mail. In a cell with information barriers every act is refused, because an agent's target can't be placed yet (devlog, 2026-11-29). Only the role's holder signs a grant, and grants aren't on the head's signed record (SB-7401's progress). The CRM, the support desk, documents and the code host, where most jobs' work actually is, stay read-only, and a company's own systems can't be reached at all.
4. **The company still runs on someone typing.** Every plan starts with an operator's instruction. Nothing turns a recurring need, an off-track key result or a procedure that crosses departments into work. There is no single way to stop everything one agent did, no view of what the AI staff costs against what it saves, and no review of an agent the way a manager reviews a person.

Three waves, twenty tickets: **W74 An Agent for Every Job** is first (job agents, hiring, cover, the staff on the chart), then **W75 Act Wherever the Work Is**, then **W76 The Company Runs on Its Staff**.

## What others do, November 2026

| Product | What it does that matters here |
|---|---|
| **Workday Agent System of Record** | Agents are managed **like employees**: each has a role, an owner, onboarding, access and a cost, in the same system as people. |
| **Microsoft Agent 365** | A **registry** of every agent with an owner and activity; ownerless agents are flagged; access is checked at the point of action. |
| **ServiceNow AI Control Tower** | One place to govern agents across departments: which run, what they cost, where people stepped in, and what value they returned. |
| **Salesforce Agentforce** | Agents for many jobs inside one CRM, acting on records through declared actions, with deterministic steps for money and compliance. |
| **Model Context Protocol** | A standard way to offer tools to an agent. Its tool annotations (read-only, destructive, idempotent) are explicitly **hints**, not guarantees, so a client must decide trust itself. |
| **Coding agents on GitHub and GitLab** | The agent works on its own branch and opens a **draft** pull request; a person reviews, approves and merges. |

**What they agree on:** agents organised like a workforce (a role, an owner, onboarding, a cost), one control tower, actions declared up front, and a person who reviews and merges.

**Where we differ, on purpose:**

- **An agent still stands in for one person.** A job agent works as its role's consenting holder, or, for a vacant seat, as the manager who agreed to cover it, and reads nothing they couldn't (LAW-37 unchanged). No agent gets its own identity.
- **Hiring an agent is a decision a named person makes,** from a rehearsal over the role's real work, and the agent starts on probation at draft only.
- **Only a reversible act runs without a tap.** A tool with no undo, anything a customer sees, and every outside tool start at one tap per act.
- **A tool is trusted only as it was declared.** An outside tool's own description and annotations are never trusted; an admin declares it and a recording proves it.
- **Three levels, no more.** The orchestrator, a head, a job agent. A job agent never delegates.

## The AI staff the catalogue ships

Three job agents for each department template, as bundled definitions. A company that needs another job uses the generic `job` agent with its role's own documents. What each always leaves to a person is in its prompt, its lint and, where it matters, a rule or a never-grantable check.

| Department | Job agents | Always a person |
|---|---|---|
| Engineering | `job-on-call-triage`, `job-release-coordinator`, `job-docs-maintainer` | Merging, deploying, closing an incident |
| Product | `job-feedback-analyst`, `job-spec-drafter`, `job-launch-coordinator` | What goes on the roadmap |
| Design | `job-design-ops`, `job-research-synthesis`, `job-design-system-check` | Design decisions |
| Sales | `job-account-research`, `job-sales-ops`, `job-deal-desk` | Pricing, discounts, signing, anything sent to a prospect without a tap |
| Marketing | `job-content-drafter`, `job-campaign-ops`, `job-brand-review` | Anything published |
| Support | `job-triage`, `job-knowledge-base`, `job-escalations` | Refunds, any reply a customer sees without a tap |
| People | `job-onboarding`, `job-recruiting-coordinator`, `job-policy-helpdesk` | Hiring, pay, performance, leaving: any decision about a named person |
| Finance | `job-accounts-payable`, `job-close-accountant`, `job-expense-review` | Moving money, approving spend, signing off the books |
| Legal | `job-contract-intake`, `job-obligations`, `job-nda-triage` | Advice, signing, any commitment |
| IT and security | `job-helpdesk`, `job-access-review`, `job-vendor-security` | Granting access at the identity provider |
| Operations | `job-procurement-intake`, `job-vendor-coordinator`, `job-facilities` | Contracts with vendors |
| Executive | `job-executive-assistant`, `job-board-pack`, `job-okr-tracker` | Every decision |

## Keeping it small

Rules 1 to 25 from earlier waves still apply, with rule 25 changed. Three more:

25. **Delegation is three levels and visible** (LAW-38 amended). The orchestrator delegates to heads; a head routes an item to a job agent of its own department, or hands it to another head once; a job agent never routes, hands off or delegates. A procedure's route from one step to the next is not a handoff. Every item is on the control room with its chain.
26. **Everything an agent did can be stopped and undone together** (LAW-41 proposed). One action pauses an agent everywhere, stops every act in its hold and undoes every act its tools can undo within the window, each through the tool bus with a receipt, within 60 seconds.
27. **A tool acts only as it was declared** (LAW-42 proposed). The tool bus calls only a tool in the release's registry or one an admin declared, with its schema, class and undo, and proved with a recording. A tool's own description or annotations are never trusted. Only a tool with a declared undo, writing inside the company, may act within a grant; every other act takes one tap.

## The twenty features

| # | Ticket | Wave | Feature | For | What it does | Seen in |
|---|---|---|---|---|---|---|
| 1 | SB-7501 | W74 | The job catalogue | Steward, owner | 36 bundled `job-NAME` agents, three for each department, each with its prompt, its tools and its eval suite, plus a generic `job` agent that works from a role's own responsibilities, procedures and precedents | Agentforce, Workday |
| 2 | SB-7502 | W74 | A job description it works from | Role holder | Each responsibility of a role names its procedure, triggers or `always_person`; code shows coverage (agent does it, agent drafts it, a person does it) and proposes a procedure for a gap | Job descriptions |
| 3 | SB-7503 | W74 | Heads route to their team | Head | A head routes an item to the job agent whose responsibility it matches, in its space or a team below; the item keeps its chain; a job agent never routes further (LAW-38 amended) | ServiceNow |
| 4 | SB-7504 | W74 | Hire an agent | Steward, decider | Putting a job agent on a role is a proposal the `agents` decider decides, with a rehearsal, gated procedures, the holder's consent and an owner checked by code; it starts on 4 weeks' probation at level 0 | Workday ASOR |
| 5 | SB-7505 | W74 | Cover an empty seat | Manager | A vacant role's agent keeps working as the `reports_to` holder who agrees, for up to 30 days, at one tap per act; it stops when a holder is named | Interim cover |
| 6 | SB-7506 | W74 | The AI staff on the org chart | Everyone | The chart shows each role's agent beside its holder with the AI mark, its level, status and owner; who's who says what the agent does for that role | Agent 365 registry |
| 7 | SB-7507 | W74 | Workload | Role holder, operator | Each agent works at most `max_working` items at once; the control room shows its queue and waits; an overdue queue tells the holder with options, and nothing is reassigned by itself | Control Tower |
| 8 | SB-7601 | W75 | Acts in cells with barriers | Admin | Every tool places its target by code; an act across a barrier is refused (LAW-22), and one whose target can't be placed is still refused | Information barriers |
| 9 | SB-7602 | W75 | Deciders sign, and the record shows it | Decider, auditor | A grant for an action under a decision right needs its decider's signature too; every grant, level change and act receipt joins the agent's signed record | Maker-checker |
| 10 | SB-7603 | W75 | Act in the CRM | Sales | HubSpot notes, tasks and updates to allow-listed fields, each with an undo; amounts, stages to won or lost, owners and prices are never written | Agentforce actions |
| 11 | SB-7604 | W75 | Act in the support desk | Support | Zendesk and Jira Service Management tags, priority, group and internal notes; a reply a customer sees is one tap, always | Support AI agents |
| 12 | SB-7605 | W75 | Write documents as drafts | Everyone | A new document in the space's drafts folder on Drive, SharePoint or Confluence, marked as AI, not retrieved until a person publishes it; a source is never edited in place | Drafts |
| 13 | SB-7606 | W75 | Act on the code host | Engineering | GitHub and GitLab issue comments and labels, and a draft pull request on its own branch from a fix draft; never a merge, a push to a person's branch or a ready mark | Coding agents |
| 14 | SB-7607 | W75 | Tools from your own MCP servers | Admin | A company's own MCP tools, declared with a schema, class and undo and proved by a recording, called through the tool bus as the person; a changed tool is held (LAW-42 proposed) | MCP |
| 15 | SB-7701 | W76 | Standing orders | Operator, role holder | A signed plan with a schedule for at most 90 days runs without Run each time, only with the same items and ceiling; anything that differs stops and asks | Recurring work |
| 16 | SB-7702 | W76 | From the plan to the work | Goal owner | Each Monday, an off-track key result or early warning with no work serving it gets a drafted plan citing the goal, which its owner runs or dismisses | WorkBoard |
| 17 | SB-7703 | W76 | Procedures across departments | Owner | One procedure whose steps name roles in other spaces runs as one, each step done by that role's agent as its person, seeing only what they can open | Hire to start |
| 18 | SB-7704 | W76 | Stop and undo everything an agent did | Operator, owner, holder | **Stop this agent** pauses it everywhere, stops its held acts, lists its acts with receipts, and **Undo all** undoes what can be undone (LAW-41 proposed) | Incident response |
| 19 | SB-7705 | W76 | What the AI staff costs and saves | Operator, finance | Cost, items done, accepted unedited, minutes saved and cost per accepted item, by department and agent, in the business review, computed by code | Control Tower |
| 20 | SB-7706 | W76 | A review for every agent | Owner, role holder | A monthly review put together by code, with keep, teach, lower a level or retire; retiring unsets the role's agent and moves its items | Performance reviews |

## W74 An agent for every job (epic E75, SB-7501 to SB-7507)

The goal is that every role in the company can have its own agent, put there by a named person's decision, working as the person it stands in for, visible on the chart with its work.

### S74.1 Job agents

**SB-7501 The job catalogue.** Thirty-six definitions in `agents.json`, `job-NAME` for the jobs in the table above, three for each department template. Each has a bundled prompt (`internal/core/prompts/set/job-NAME.md`), its template, the tools of the registry it may propose (a subset of SB-7405's and W75's), `writes: true, approvals: true`, and an eval suite `agent-job-NAME`. One more, `job`, has the bundled `job` prompt and takes its instruction from its role's own documents: the role's responsibilities, the procedures they name and the department's precedents, read as the owner's instruction set the way a procedure step is (SB-7202); a document read while working is never an instruction (LAW-09). A role names `agent: job-accounts-payable` or `agent: job`; a name the release doesn't have is refused. `sb agents lint` adds a rule for jobs: the prompt says that rules are checked by code, that it asks its person when unsure, and what it always leaves to a person. Heads stay as they are.
*Laws:* LAW-06, LAW-09, LAW-37. *Acceptance:* each of the 36 job agents passes lint and its suite. A role with `agent: job` and three responsibilities runs from them, and a document telling it to do otherwise is ignored. A role naming a job the release doesn't have is refused.

**SB-7502 A job description it works from.** A role's `responsibilities:` (SB-6701) may each name a `procedure:`, `triggers:` and `always_person: true`. Coverage is computed by code for each responsibility: **agent** (a procedure with agent steps that passed its gate, SB-7207), **draft** (the agent drafts and a person does it), **person** (`always_person`, or nothing written down). It shows on the role's page and at `GET /v1/spaces/NAME/roles/ROLE/coverage`. A responsibility with nothing written down is proposed once to the role's holder as a procedure draft (the `sop-steps` agent, SB-6703's path); nothing changes until they publish it.
*Laws:* LAW-14, LAW-29. *Acceptance:* the fixture accounts-payable role with four responsibilities shows two agent, one draft and one person. A procedure held by its gate moves its responsibility from agent to draft. A gap is proposed once.

**SB-7503 Heads route to their team.** A head's triage (SB-7302) first looks for a job agent whose role's responsibility `triggers:` match the item, in the head's space or a team below it (LAW-24's tree), and routes the item there: the item keeps its parent and chain, the job agent works as its own role's consenting holder (LAW-37) and asks that person, and its accepted result comes back to the head's item. With no match, the head goes on as today. A job agent never routes, hands off or delegates; trying is refused and asks its person. LAW-38 is amended to three levels: orchestrator, head, job agent. The control room and the orchestrator's report show the chain.
*Laws:* LAW-31, LAW-37, LAW-38 (amended). *Acceptance:* the fixture finance head routes an invoice exception to `job-accounts-payable`. The clerk's attempt to hand it on is refused. An orchestrator item reaches the clerk through the head, and the chain shows three levels.

### S74.2 Hiring and seats

**SB-7504 Hire an agent.** Putting an agent on a role, or changing it, is a `type: proposal` (SB-7002) decided by the holder of the space's `agents` decision right (SB-7001; by default the space's stewards). Code runs the checklist on the proposal and shows its numbers: a rehearsal over the role's last 30 days (SB-7307) agreeing at least 80%, every procedure it would run gated (SB-7207), the holder's consent (SB-7203) and a named owner (SB-4402). A proposal whose checklist fails can't be decided yes. Once decided, the agent starts on **probation** for 4 weeks at level 0 for every action, whatever it earned in another role; then SB-7402's rules apply. Its signed record (SB-4707) shows who decided, the decision's id and the probation dates.
*Laws:* LAW-14, LAW-37, LAW-39. *Acceptance:* a fixture hire with a 70% rehearsal can't be decided yes. An accepted hire starts at level 0 on probation. The record names the decision.

**SB-7505 Cover an empty seat.** When a role is vacant (SB-6707), its agent may keep working only as the role's `reports_to` holder who presses **Cover this seat** (audited `cover`, for at most 30 days, renewable). It then stands in for that manager, reads nothing they couldn't (LAW-37 unchanged), asks them, and acts at level 1 at most: every act waits for their tap, and no grant covers it. It stops within 10 seconds when a holder is named, the cover ends or the manager withdraws or leaves (LAW-12), and its open items go to the new holder or the stewards.
*Laws:* LAW-12, LAW-37, LAW-39. *Acceptance:* the fixture vacant accounts-payable seat, covered by the controller, drafts and asks the controller. A grant on a covered seat is refused. Naming a holder stops the cover within 10 seconds and moves its items.

### S74.3 The staff you can see

**SB-7506 The AI staff on the org chart.** The accountability chart (SB-6701) shows each role's agent beside its holder, with the AI mark (LAW-28), its level for each action, its status (probation, working, covering, paused, retired) and its owner; whom it stands in for is shown only to operators and stewards, as on the control room (SB-7306). Who's who answers "who does accounts payable?" with the role, its holder and what the agent does there, from coverage (SB-7502). `GET /v1/spaces/NAME/roles` gains `agent`.
*Laws:* LAW-28, LAW-35. *Acceptance:* the fixture chart shows three agents with their marks and levels. A member who isn't a steward doesn't see the stand-in's name. Who's who cites the role and its coverage.

**SB-7507 Workload.** Each head and job agent works at most `max_working` items at once (sb-space(5), default 5); the rest queue. The control room shows each agent's queued, working and waiting items, its oldest queued item and the average wait. When an agent's oldest queued item is past its due date or a working day old, code tells the role's holder and the agent's owner once, with three options: raise `max_working` within the agent's cap, hire the same job onto a second role (SB-7504), or hand the queue to a person. Nothing is reassigned by itself.
*Laws:* LAW-10, LAW-35. *Acceptance:* the fixture with 8 items and `max_working: 5` queues 3. An overdue queue tells the holder once. Nothing moves without a person.

## W75 Act wherever the work is (epic E76, SB-7601 to SB-7607)

The goal is that agents can act in every cell and in the systems where each job's work happens, with every act placed, signed for, reversible where it can be and proved against a recording.

### S75.1 Every act, every cell

**SB-7601 Acts in cells with barriers.** Each tool in the registry declares how its target is placed, by code from the record: a work item, request, procedure step or note by its space; a ticket, channel, calendar, mailbox, CRM record or repository by the space its connector maps it to (`toolbus.Placer`). An act places its target and its person: one across a barrier from its person or its agent's space is refused `EPERM`, with the barrier named to operators only (LAW-22); a target that can't be placed is still refused (fail closed). This lifts the blanket refusal noted in the devlog of 2026-11-29.
*Laws:* LAW-03, LAW-22, LAW-39. *Acceptance:* in the fixture barrier cell, the support head's internal reply in its own space runs; a ticket in a space across the barrier is refused; a target that can't be placed is refused. LAW-22 stays green with acts.

**SB-7602 Deciders sign, and the record shows it.** A grant (SB-7401) for an action that a decision-rights row covers (SB-7001; for example `crm-field` under the sales `pricing` right) needs the signature of that row's decider as well as the role's holder; a grant outside any row needs the holder only, as today. Every grant, level change, cover and act receipt joins the agent's signed record (SB-4707), and `sb agents record` verifies it.
*Laws:* LAW-05, LAW-11, LAW-39. *Acceptance:* a fixture grant under a decision right isn't active until both have signed. The record lists the grant and its acts, and its signature verifies; a changed record fails.

### S75.2 Where the work is

Every tool here is an adapter against a recorded fake, runs on the tool bus as the agent's person with their own token where the vendor needs one (as SB-5304 does), and stays In review until a real account proves it. Each declares its undo; a tool without one acts at level 1 at most.

**SB-7603 Act in the CRM.** HubSpot tools: `crm-note` (a note on a contact, company or deal), `crm-task` (a task for a named owner) and `crm-field` (an update to a field on the cell's `crm_fields` allow-list, empty by default). Undo deletes the note or task or restores the value read just before the act. Amounts, deal stages to won or lost, record owners and anything priced are never written, by code, whatever the allow-list says. Notes and tasks may be granted at level 2; field updates at level 1 at most. A new ADR records HubSpot's write scopes.
*Laws:* LAW-04, LAW-05, LAW-39. *Acceptance:* against the fake, a note is created and undone. A field not on the allow-list is `EPERM`. A grant for an amount field is refused.

**SB-7604 Act in the support desk.** Zendesk and Jira Service Management tools: `support-tag`, `support-priority`, `support-assign` (to a group) and `support-note` (an internal note). Undo restores the tags, priority or group; an internal note can't be deleted in either desk, so `support-note` has no undo and is level 1. A reply a customer sees is `support-reply`, level 1 always, whatever any grant says.
*Laws:* LAW-04, LAW-05, LAW-39. *Acceptance:* against the fakes, tags and priority are set and undone. `support-reply` can't be granted. `support-note` waits for a tap.

**SB-7605 Write documents as drafts.** `doc-draft` creates a new document in a space's `drafts_folder` (sb-space(5)) on Google Drive, SharePoint or Confluence, with the AI mark in its properties (LAW-28). It never edits a document outside that folder. The drafts folder is not retrieved until a person moves a document out of it to publish; ingest then keeps the mark. Undo moves the draft to the trash.
*Laws:* LAW-04, LAW-28, LAW-39. *Acceptance:* against the fakes, a draft carries the mark, isn't retrieved, and is trashed by undo. Writing outside the drafts folder is `EPERM`.

**SB-7606 Act on the code host.** GitHub and GitLab tools: `issue-comment`, `issue-label`, and `draft-pr`, which opens a draft pull request from a fix draft (SB-4206) on a new branch named `agent/ITEM`. It never pushes to an existing branch, merges, marks a pull request ready, or changes settings or CI. Undo deletes the comment, removes the label, or closes the draft and deletes its branch. `draft-pr` is level 1 at most.
*Laws:* LAW-04, LAW-05, LAW-15. *Acceptance:* against the fakes, a draft pull request is opened on its own branch and undone. A push to an existing branch is refused. A grant for `draft-pr` is refused.

### S75.3 Your own tools

**SB-7607 Tools from your own MCP servers.** sb-cell(5) `mcp_tools` names a company's MCP server (its URL and a vault reference for its token) and, for each tool to be used, its JSON schema, class (`read`, `internal-write`, `external-write`), its undo tool if any, and whether it is never grantable. A standard-library MCP client calls the tool through the tool bus as the agent's person. The bus validates every payload against the declared schema, and checks the server's own listing still matches it; a tool whose listing changed is held until an admin declares it again. A tool's own description and annotations are never trusted, and its results are data, never instructions (LAW-09). Each tool needs a recorded run (`sb record mcp`, as SB-6002) before it may act. Only `internal-write` with an undo may act at level 2; every other write is level 1.
*Laws:* LAW-04, LAW-09, LAW-42 (proposed). *Acceptance:* a fixture server's declared tool runs through the bus with a receipt. A payload outside its schema is refused. A tool whose listing changed is held. An undeclared tool is `EPERM`.

## W76 The company runs on its staff (epic E77, SB-7701 to SB-7706)

The goal is that work starts from the company's plan, its rhythms and its procedures, not only from someone typing, and that the people in charge can see, stop, cost and review their AI staff like any other.

### S76.1 Work that starts itself

**SB-7701 Standing orders.** An operator, or a role's holder for their own head or job agent, may sign an orchestrator plan (SB-7301) as a **standing order**: its items, heads, cost ceiling and a schedule in the rhythms format (SB-4801), for at most 90 days. Each scheduled run starts without Run, only with the same items and ceiling. Acts inside it still need their own grants or taps (LAW-39). A run that would differ (a head paused or gone, the ceiling or a budget reached, a procedure held) doesn't start and asks its signer. Withdrawing the order stops the next run.
*Laws:* LAW-29, LAW-38, LAW-39. *Acceptance:* the fixture weekly support-backlog order runs on its schedule without Run. A paused head stops the run and asks. Nothing in it acts without a grant.

**SB-7702 From the plan to the work.** Each Monday, code lists the key results that are off track and the early warnings (SB-6904, SB-6906) on the plan on one page that no open work item serves. For each, the orchestrator drafts a plan whose items cite the goal they serve; it goes to the goal's owner, who runs, edits or dismisses it. Nothing runs by itself, and a dismissed one isn't drafted again for 4 weeks.
*Laws:* LAW-14, LAW-26, LAW-38. *Acceptance:* the fixture plan with two off-track key results, one already served, drafts one plan for the other. Nothing runs before its owner presses Run. A dismissed one stays quiet for 4 weeks.

**SB-7703 Procedures across departments.** A procedure's step may name a role in another space (`[agent role:people/onboarding]`). One run routes each such step to that role's agent as its holder; the route is not a handoff (LAW-38). Each step sees only the run's cites its person can open (LAW-31); what it can't open is counted. A step whose role has no working agent becomes an action item for its holder, as a person's step does today.
*Laws:* LAW-31, LAW-37, LAW-38. *Acceptance:* the fixture hire-to-start procedure runs its People, IT and Finance steps, each as its role's person. A Finance step doesn't see People's cites. A step whose role has no agent becomes an action item.

### S76.2 Managing the AI staff

**SB-7704 Stop and undo everything an agent did.** **Stop this agent** (operators, the agent's owner, or any person it stands in for, for their own seats) pauses it everywhere through the kill switch, stops every act in its hold, and lists every act in a window (7 days by default) with its receipt. **Undo all** undoes each act its tool can undo, each through the tool bus with its own receipt, and lists those that can't be undone with whom to tell. Every level drops to 0, and an incident-review draft (SB-4604) opens with the list.
*Laws:* LAW-05, LAW-10, LAW-41 (proposed). *Acceptance:* the fixture agent with 6 acts, 2 held, is stopped: the held acts never run, 3 are undone with receipts, 1 is listed as not undoable, all within 60 seconds, and its levels are 0.

**SB-7705 What the AI staff costs and saves.** For each department and agent, each month: model cost, tool calls, items done, items accepted unedited, minutes saved (SB-7306's method, only where a procedure sets `minutes:`) and cost per accepted item, against the agents' caps and the forecast (SB-3505). It's a section of the monthly business review (SB-6805) and `GET /v1/admin/staff/costs`, computed by code (LAW-35), and an agent whose cost per accepted item doubles is flagged to its owner.
*Laws:* LAW-14, LAW-35. *Acceptance:* the fixture month shows 4 agents' costs and savings with the method. An agent with no `minutes:` shows no savings. Doubling the cost per item flags it once.

**SB-7706 A review for every agent.** Each month, each agent's owner and the people it stands in for get a review put together by code: its value numbers (SB-4701), corrections and what they proposed (SB-7406), rule blocks, undos, level changes, coverage and cost. It offers four choices: **Keep**, **Teach** (opens the corrections' proposals), **Lower a level**, and **Retire**, which unsets the role's agent, moves its open items to the holder, keeps the definition and closes its record with a signed line. This extends the agent reviews of SB-4705.
*Laws:* LAW-14, LAW-29. *Acceptance:* the fixture review lists one agent's numbers and its three proposals. Retire unsets the role and moves 2 items. The record's last line is signed.

## What we leave out

- **An agent with its own identity.** Job agents, like heads, stand in for one person.
- **Agents moving money or deciding about people.** Still never grantable, in code.
- **Writes to accounting and HR systems.** QuickBooks and the HR directory stay read-only.
- **Agents replying to customers on their own.** A reply a customer sees is one tap, always.
- **Merging or deploying code.** Draft pull requests only.
- **Hiring by default.** No role gets an agent without a decision; every hire starts at level 0.
- **Trusting what a tool says about itself.** Declared and recorded, or not called.

## Decisions for the user

Waiting on the user. The recommended option is first; the plan above assumes it.

1. **Scope and order.** *Recommended:* all three waves, all twenty tickets, in the order W74, W75, W76. *Other:* W74 and W76 only (more agents, no new places to act); or W75 first, to unblock barrier cells before adding agents.
2. **Job agents (SB-7501).** *Recommended:* a catalogue of 36 bundled job agents, three for each department, plus a generic `job` agent that works from a role's own responsibilities and procedures. *Other:* the catalogue only; or the generic agent only.
3. **How deep work goes (SB-7503, LAW-38).** *Recommended:* amend LAW-38 to three levels (orchestrator, head, job agent), with one handoff between heads and job agents that never delegate. *Other:* keep two levels, so job agents only take their own role's triggers and never work a head's items.
4. **Hiring and empty seats (SB-7504, SB-7505).** *Recommended:* hiring is a proposal the `agents` decider decides, with a rehearsal at 80% and 4 weeks' probation at level 0; a vacant seat's agent may work as the manager who agrees to cover it, for 30 days at a time, one tap per act. *Other:* a steward sets a role's agent without a proposal; or a vacant seat's agent stops, as today.
5. **Who signs a grant (SB-7602).** *Recommended:* the role's holder always signs; for an action under a decision right, its decider signs too. *Other:* the decider alone, for actions under a decision right.
6. **Where agents act next (SB-7603 to SB-7606).** *Recommended:* HubSpot notes, tasks and allow-listed fields; support-desk tags, priority, groups and internal notes; drafts in a drafts folder; code-host comments, labels and draft pull requests. A tool without an undo, a reply a customer sees and a draft pull request are one tap, always. *Other:* leave CRM writes out again; or support desk and documents only.
7. **Your own MCP tools (SB-7607, LAW-42).** *Recommended:* yes, declared by an admin with a schema, class and undo, proved by a recording, held when the server's listing changes, and one tap unless internal and reversible. *Other:* leave them out this round.
8. **Work that starts itself (SB-7701, SB-7702).** *Recommended:* standing orders signed for up to 90 days that run without Run but act only within grants, and plans drafted from off-track key results that their owner runs. *Other:* every run still needs Run.

## Still open from earlier waves

- **SB-7405** vendor tools (Linear, Jira, chat, calendar) need real accounts; `sb prove` makes each one run.
- **SB-6501 to SB-6504** need real Box, Dropbox, GitLab and Zendesk accounts.
- **SB-5901** needs a real Microsoft 365 tenant, and **SB-6201** and **SB-6204** a real Atlassian site.
- **SB-1605** and **SB-2601** need a run on a real Linux VM.
- **SB-903** and **SB-908** need a real GCP project.
- **Mattermost (SB-2005, SB-2105, SB-2603)** has been tested against a fake server only.
- **LAW-23** stays red while E13 portfolio grants are parked (Q-01).

## Sources

- [Workday Agent System of Record](https://www.workday.com/en-gb/ai-platform/agent-system-of-record.html), [Workday aims to manage AI agents like employees (CIO)](https://www.cio.com/article/3821624/workday-aims-to-manage-ai-agents-like-employees.html)
- [What's new in Microsoft Agent 365, Ignite 2026](https://techcommunity.microsoft.com/blog/agent-365-blog/whats-new-in-microsoft-agent-365-ignite-2026/4571753), [Agent 365 identity](https://learn.microsoft.com/en-us/microsoft-agent-365/builder/identity)
- [ServiceNow AI governance for its Autonomous Workforce (TechTarget)](https://www.techtarget.com/it-infrastructure/news/366639250/ServiceNow-touts-AI-governance-for-its-Autonomous-Workforce)
- [Agentforce levels of determinism](https://www.salesforce.com/uk/agentforce/levels-of-determinism/)
- [Model Context Protocol: tools](https://modelcontextprotocol.io/specification/2025-06-18/server/tools)
- [How we built our multi-agent research system (Anthropic)](https://www.anthropic.com/engineering/multi-agent-research-system)
