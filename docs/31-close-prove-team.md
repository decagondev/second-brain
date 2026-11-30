---
title: Close the Loops; Proven, and What's Missing; The Staff Works as a Team
summary: Concept for W80 to W82 (accepted 2026-11-30): twenty features. First the loose ends of W77 to W79 (hiring and naming a delegate from the web, knowledge questions and procedure changes drafted by a model, a front door that routes to the asker's own stewards and answers in chat, where to hire in quarterly planning, the last holder's handover in the new holder's briefing, the model tier mix in the cost notice, and role holders publishing their own duty drafts). Then the proofs that are still owed (hire to start with hired job agents, out of office against a real calendar, the write tools against recordings of real vendors, and the docs site kept current) and the knowledge the staff is missing (what it had nothing to go on, capture before a holder leaves, and how ready each role is). Then a staff that works as a team (a stand-up for each department, promised times for requests, where work waits, a business case before a hire, staffing a new department and staffing a project). No new service, store or Go module.
---

# Close the loops; proven, and what's missing; the staff works as a team

| Version | Date | Owner | Status | Related |
|---|---|---|---|---|
| 0.2 | 2026-11-30 | Platform lead | Accepted by the user 2026-11-30, with every recommended decision | [Principles](01-principles.md) · [28-book-orchestrate-act.md](28-book-orchestrate-act.md) · [29-jobs-reach-run.md](29-jobs-reach-run.md) · [30-finish-know-learn.md](30-finish-know-learn.md) · [PRD waves](03-prd.md#waves) |

## Summary

W77 to W79 are built and pushed (`4bfb517`, `a662c08`, `7e268d9`). Heads are hired like job agents, every agent passes a knowledge check from its role's induction pack, every act cites what it relied on (LAW-43), stale sources hold acts, one front door takes requests, procedures and jobs learn from their runs, a holder can name a delegate while away, a new holder gets a briefing, decisions bind the staff, and a steward can see where an agent would help next.

The user's goal is still an automated company operating system with an AI agent for every job: a full AI staff, built on the second brain's knowledge. This round checked what W77 to W79 left, against each ticket's Progress section and the code:

| Left open by the build | Where it was noted |
|---|---|
| No web button to propose a hire (the stewards' notice and the staffing list name an endpoint) or to name a delegate | SB-7801's, SB-8004's and SB-8007's progress |
| Knowledge questions are drafted by code (a question per document), and procedure changes and duty drafts name the step but don't write the change | SB-7902's, SB-8001's and SB-7802's progress |
| A request nothing matches asks the person to ask a space directly, not their own stewards; no small-tier second pass; the chat apps don't call the front door | SB-7905's progress |
| Where an agent would help next isn't in quarterly planning, nor across spaces for operators | SB-8007's progress |
| The new holder's briefing doesn't attach the last holder's handover brief | SB-8005's progress |
| Out of office was tested on a copy of the stewards, not against a calendar's events | SB-8004's progress |
| Hire to start runs with heads, not with job agents hired through a proposal | SB-7806's progress |
| The doubled-cost notice has no model tier mix: work items don't keep their tiers | SB-7804's progress |
| A role holder who isn't a steward can see a duty draft but can't publish it | SB-7802's progress |
| The write tools for HubSpot, the support desks, documents and the code hosts run against test stand-ins only | SB-7603 to SB-7606 |
| The docs site hasn't been rebuilt since W73 | `site/` |

Smaller notes stay with their tickets: drafts don't yet cite a binding decision (SB-8006), the control room doesn't count acts held by stale sources (SB-7904), and the agent's prompt doesn't carry its induction pack's cites (SB-7901). Each is folded into the ticket below that touches the same code.

Beyond the loose ends, two gaps stand out against the goal:

1. **The staff doesn't say what knowledge it's missing.** An act with nothing to go on waits for a tap (LAW-43), but nobody is told which duties keep hitting that wall. When a holder leaves, what only they knew leaves with them. Nothing shows, role by role, whether the knowledge is there for an agent to do the job.
2. **The staff works as individuals, not as a team.** Each agent has its queue, but a department has no daily stand-up, a request has no promised time, nobody sees where work waits between roles, a hire has no business case to check against, and a new department or a project has to be staffed one agent at a time.

Three waves, twenty tickets: **W80 Close the Loops** first (the loose ends, so the next two build on a whole floor), then **W81 Proven, and What's Missing**, then **W82 The Staff Works as a Team**.

## What others do, November 2026

| Product | What it does that matters here |
|---|---|
| **Workday Agent System of Record** | Agents are hired, given a manager and a cost centre, and their value is tracked against what they cost. |
| **ServiceNow AI Agents and Employee Center** | One portal for every request, routed by category, with service levels and an escalation path when a request waits. |
| **Microsoft 365 Copilot (agents and Viva)** | Agents in Teams and Outlook; Viva Insights shows how work flows without ranking a person. |
| **Atlassian Rovo and Jira Service Management** | Agents that triage a queue and draft knowledge from resolved requests; queues carry service-level targets. |
| **Glean** | Shows the questions nobody's documents could answer, so a team knows what to write down. |
| **Knowledge-capture tools (Tettra, Guru)** | Ask experts the questions people keep asking, and capture an expert's knowledge before they move on. |

**What they agree on:** one place to ask, with a promised time; agents grounded in the company's own knowledge; the gaps in that knowledge made visible; and the cost and value of an agent tracked like a hire's.

**Where we differ, on purpose:**

- **A gap is a question to a person, never a guess.** What the staff had nothing to go on becomes a request to the role's holder to write it down; an agent never fills the gap itself.
- **A leaver's knowledge is theirs to give.** Questions are drafted for them; their answers become notes only after they confirm them and a steward publishes them (LAW-30).
- **The staff's numbers count roles and agents, never a person** (LAW-44 proposed). A stand-up, the flow of work and a role's readiness never rank the people who hold the roles.
- **Staffing in bulk is one decision, not one trust.** A department or project is proposed and decided once, but each agent still passes its own knowledge check and probation.
- **An agent still stands in for one person** (LAW-37) and reads nothing they couldn't.

## Keeping it small

Rules 1 to 28 from earlier waves still apply. One more:

29. **The staff's numbers count roles and agents, never a person** (LAW-44 proposed). A stand-up, the flow of work, readiness, promised times, business cases and what the staff had nothing to go on are computed by code per role, per agent and per department. No view, export or notice ranks, scores or compares the people who hold the roles, and a count that would identify one person's work outside their own view shows to them and their manager only.

## The twenty features

| # | Ticket | Wave | Feature | For | What it does | Seen in |
|---|---|---|---|---|---|---|
| 1 | SB-8101 | W80 | Hire and name a delegate from the web | Steward, role holder | **Propose the hire** on the heads' notice, the staffing list and the org chart, prefilled; a holder names or clears their delegate on the role's page | Workday ASOR |
| 2 | SB-8102 | W80 | Questions and changes drafted by a model | Role holder, procedure owner | The small tier drafts the knowledge check's questions; the `sop-steps` agent writes procedure changes and duty drafts; code checks every cite, and falls back to today's drafts when the model isn't available | Copilot Studio |
| 3 | SB-8103 | W80 | The front door everywhere | Everyone | A small-tier second pass when words don't match, no match goes to the asker's own stewards, and Slack, Mattermost and Teams take requests through it | Employee Center |
| 4 | SB-8104 | W80 | Where to hire, in quarterly planning | Steward, operator | The staffing list is a section of quarterly planning, and operators see it across every space they may count | Workforce planning |
| 5 | SB-8105 | W80 | The briefing carries the handover | New role holder | The new holder's briefing attaches the last holder's handover brief, and drafts cite any decision that binds them | Handover |
| 6 | SB-8106 | W80 | The tier mix in the cost notice | Agent owner | Work items keep the model tiers their runs used, and the doubled-cost notice shows the mix for both months | Control Tower |
| 7 | SB-8107 | W80 | Holders publish their own duties | Role holder | A role's holder may publish a procedure draft for their own role in its space; the gate still runs and the stewards are told | Jira Service Management |
| 8 | SB-8201 | W81 | Hire to start with hired agents | Owner | The hire-to-start cell test hires its three job agents through proposals, induction packs and knowledge checks, then runs | Hire to start |
| 9 | SB-8202 | W81 | Out of office on a real calendar | Role holder | Recordings of Google and Outlook out-of-office events drive the delegate test, and `sb prove` runs it against a real calendar | Out of office |
| 10 | SB-8203 | W81 | Write tools proven on real vendors | Operator | HubSpot, Zendesk, Jira Service Management, Drive, SharePoint, Confluence, GitHub and GitLab write tools recorded with `sb record` and proved with `sb prove`; HubSpot's write scopes in an ADR | Proven for real |
| 11 | SB-8204 | W81 | The docs site kept current | Everyone | The site is rebuilt now and with the last commit of every wave; a check flags a site older than the newest built wave | Docs |
| 12 | SB-8205 | W81 | What the staff had nothing to go on | Steward, role holder | Acts and steps held for want of a cite are counted per duty, and a duty that hits it 3 times in a month asks its holder to write it down | Glean |
| 13 | SB-8206 | W81 | Capture it before they leave | Leaving holder, steward | When a holder leaves a role, the role's agent drafts up to ten questions from its gaps; the leaver's confirmed answers become notes a steward publishes | Guru, Tettra |
| 14 | SB-8207 | W81 | How ready each role is | Steward, operator | Each role shows, by code, its covered duties, gated procedures, fresh sources and knowledge check, on the org chart and in the staffing list | Readiness |
| 15 | SB-8301 | W82 | A stand-up for each department | Department head's holder | Each working morning code drafts the department's stand-up from its agents' items: done, waiting and stuck; it only drafts | Stand-ups |
| 16 | SB-8302 | W82 | Promised times for requests | Requester, role holder | A responsibility may promise `answer_within:` working hours; the requester sees it, a request close to it goes to the holder or delegate, and a missed one climbs to the head | Service levels |
| 17 | SB-8303 | W82 | Where work waits | Operator, head | For procedures across roles and front-door requests, code shows the time spent in each role and step, and where work waits longest | Process mining |
| 18 | SB-8304 | W82 | A business case before a hire | Decider | The hiring proposal shows the forecast cost and minutes saved from the rehearsal and the staffing evidence, checked against the actuals when probation ends | Workday ASOR |
| 19 | SB-8305 | W82 | Staff a new department | Steward, decider | From a department template, its roles and job agents are proposed together and decided once; each agent still has its own pack, check and probation | Set up in an afternoon |
| 20 | SB-8306 | W82 | Staff a project | Project lead | A project names the roles and agents from each department it needs, with a lead; its items are tagged, shown together and released when it ends | Project staffing |

## W80 Close the loops (epic E81, SB-8101 to SB-8107)

The goal is that every loose end of W77 to W79 is tied: hiring and cover done from the web, the drafts that matter written by a model and checked by code, the front door reachable from chat with nowhere to fall through, and every notice and briefing saying what it should.

### S80.1 Buttons and words

**SB-8101 Hire and name a delegate from the web.** The heads' notice (SB-7801), each line of the staffing list (SB-8007) and an empty or uncovered seat on the org chart (SB-7506) get a **Propose the hire** button that opens the hiring proposal (SB-7504) prefilled with the role, its space and the matching job agent from the catalogue (SB-7501). On the role's page, its holder names or clears a delegate (SB-8004's `PUT /v1/me/agents/SPACE/ROLE/delegate`), choosing only from people who may open what they can for the space, and sees taps answered for them while away (`GET /v1/me/acts/delegated`). No new endpoint; the buttons call what's built.
*Laws:* LAW-37, LAW-39. *Acceptance:* a steward proposes the fixture recruiting hire from its staffing line in two clicks, with the job prefilled. A holder names a delegate from a list that leaves out a person who can't open the space. The accessibility suite passes for both.

**SB-8102 Questions and changes drafted by a model.** The knowledge check's ten questions (SB-7902) are drafted by the small tier from the confirmed induction pack, each with its expected cites; code keeps only questions whose expected cites are in the pack and fills up from today's code-drafted questions. Procedure changes (SB-8001) and duty drafts (SB-7802) are written by the `sop-steps` agent, citing the runs or precedents behind them, checked like any answer, with the AI mark (LAW-28). When the model is unavailable or its tier isn't gated (SB-5601), the drafts are code-drafted as now and say so. The agent's prompt gets its pack's list of cites (SB-7901's note).
*Laws:* LAW-14, LAW-28, LAW-29. *Acceptance:* the fixture pack gets ten model-drafted questions; one citing a document outside the pack is replaced by a code-drafted one. The fixture procedure change reads as a rewritten step citing its 4 runs. With the model off, both fall back and say so.

**SB-8103 The front door everywhere.** When code's word stems don't match (SB-7905), the small tier picks from the roles that take requests in the spaces the asker may request from, with its reason; two equally good still ask the asker. A request nothing matches becomes a question to the asker's own space's stewards (SB-1704), not a dead end. Slack, Mattermost and Teams (SB-2005, SB-5904) send a direct-message request through `POST /v1/requests` and show the role and space that took it, or the choice as buttons.
*Laws:* LAW-31, LAW-35, LAW-37. *Acceptance:* "my screen is flickering" reaches IT's helpdesk role through the small tier. A request nothing matches lands in the asker's own stewards' queue. A Slack direct message "please pay INV-17" reaches accounts payable and replies with the role.

### S80.2 Every note closed

**SB-8104 Where to hire, in quarterly planning.** The staffing list (SB-8007) is a section of quarterly planning (SB-4805) for each space, and `GET /v1/admin/staffing` ranks it across every space for operators, with only the counts each may see (LAW-35).
*Laws:* LAW-14, LAW-35. *Acceptance:* the fixture quarter's planning view lists recruiting first. An operator sees the company-wide list; a space they can't count shows as counts only.

**SB-8105 The briefing carries the handover.** The new holder's briefing (SB-8005) attaches the last holder's handover brief (SB-1707) when one exists, and drafts it if the last holder is still in the company and agrees (`POST /v1/handover`). Drafts that touch a binding decision's subjects cite it (SB-8006's note), and the control room counts acts held by stale sources (SB-7904's note).
*Laws:* LAW-12, LAW-14, LAW-30, LAW-37. *Acceptance:* naming a new accounts-payable holder attaches the last holder's brief. A draft about beta-freight cites the decision that binds it. The control room shows one act held by a stale procedure.

**SB-8106 The tier mix in the cost notice.** A work item keeps the model tiers its runs used (from `Trace.Tier`, SB-4405, SB-5704), and the doubled-cost notice (SB-7804) and the monthly review (SB-7706) show the mix (economy, standard, deep) for both months.
*Laws:* LAW-35. *Acceptance:* the fixture agent whose deep share went from 5% to 40% says so in its notice.

**SB-8107 Holders publish their own duties.** A role's active holder may publish a procedure draft that names only their own role (`owner:` the role, `type: procedure`) in its space, as a steward would (SB-1705). The gate still runs before any agent uses it (SB-7207); the space's stewards are told once and may retire it (SB-2801). Every other note stays a steward's to publish.
*Laws:* LAW-05, LAW-29. *Acceptance:* the fixture accounts-payable holder publishes their duty draft and its gate runs. The same holder can't publish a procedure for another role, or any other note.

## W81 Proven, and what's missing (epic E82, SB-8201 to SB-8207)

The goal is that what was proved with stand-ins is proved for real, and that the staff says what knowledge it's missing, before a holder leaves and role by role.

### S81.1 Proven for real

**SB-8201 Hire to start with hired agents.** The hire-to-start cell test (SB-7806) hires `job-onboarding`, `job-helpdesk` and `job-accounts-payable` through their proposals: induction pack confirmed, knowledge check passed, decided, on probation at level 0. Then it runs the procedure across People, IT and Finance as each agent's person. A fixture calendar replaces the copied stewards in SB-8004's test.
*Laws:* LAW-31, LAW-37, LAW-38, LAW-39. *Acceptance:* the cell test hires three job agents and runs the procedure through three departments; removing a hire turns its step into an action item.

**SB-8202 Out of office on a real calendar.** `sb record` captures a Google Calendar and an Outlook calendar holding an out-of-office event (SB-6002's recorder), the recordings drive the delegate test, and `sb prove calendar` runs it against a real calendar, signing a proof (SB-6001). The real run stays In review until the user's calendars are connected.
*Laws:* LAW-12, LAW-37. *Acceptance:* both recordings replay in `make check` and the delegate answers the tap. `sb prove calendar` passes against the fake and says which calendar it would read.

**SB-8203 Write tools proven on real vendors.** Each write tool from SB-7603 to SB-7606 (HubSpot tasks and notes, Zendesk and Jira Service Management replies and fields, Drive, SharePoint and Confluence drafts, GitHub and GitLab issues and comments) is recorded with `sb record` against a sandbox and replayed in `make check`, and `sb prove` gets a runner for each. HubSpot's write scopes get ADR-0026. SB-7603 to SB-7606 leave In review when their proofs are attached.
*Laws:* LAW-15, LAW-39, LAW-42. *Acceptance:* every write tool has a recording that replays, and its runner refuses a scope it wasn't declared with. ADR-0026 names HubSpot's scopes.

**SB-8204 The docs site kept current.** The site is rebuilt from a commit outside the checkout and link-checked, then only `site/` is committed. From now on, every wave's last commit rebuilds it, and a check in `make docs` fails when the site's built commit is older than the newest wave marked built in `docs/03-prd.md`.
*Laws:* none. *Acceptance:* the site shows W80 to W82. Marking a wave built without a rebuild fails the check.

### S81.2 What's missing

**SB-8205 What the staff had nothing to go on.** An act held for **Nothing to go on** (SB-7903), a step held for a stale source (SB-7904) and a question asked mid-run (SB-7205) are counted per duty and month. A duty with 3 or more asks its holder once to write it down, with the questions agents asked; the review list gets `?section=missing`, ranked by count; and the staffing list counts it against the role.
*Laws:* LAW-14, LAW-35, LAW-44 (proposed). *Acceptance:* the fixture duty held 4 times asks its holder once, listing the questions. The review list ranks it first. No count names a person.

**SB-8206 Capture it before they leave.** When a holder leaves a role (SCIM leave or move, SB-107, SB-1205; a holder replaced, SB-6701), the role's agent drafts up to ten questions for them from the role's gaps (SB-7802), missing duties (SB-8205) and questions only they answered (SB-7907). The leaver answers in the web app before their access ends (LAW-12 unchanged); each answer becomes a note only after they confirm its text, and a steward publishes it with `asked_by` (SB-5204). Declining sends nothing.
*Laws:* LAW-12, LAW-14, LAW-29, LAW-30. *Acceptance:* the fixture leaving holder gets eight questions, confirms five answers, and five drafts reach the steward. Their access still ends on time. A declined capture drafts nothing.

**SB-8207 How ready each role is.** Code shows each role's readiness: its duties covered (SB-7502), procedures that passed their gate (SB-7207), sources fresh (SB-7904), what the staff had nothing to go on (SB-8205) and, with an agent, its last knowledge check (SB-7902). Each line has its evidence. It's on the org chart (SB-7506) and in the staffing list, at `GET /v1/spaces/NAME/roles/ROLE/readiness`; it measures the role, never its holder (LAW-44).
*Laws:* LAW-14, LAW-35, LAW-44 (proposed). *Acceptance:* the fixture recruiting role shows 3 of 4 duties covered, one stale source and its evidence. A reader who can't open a procedure sees it counted.

## W82 The staff works as a team (epic E83, SB-8301 to SB-8306)

The goal is that the AI staff works as a team people can run: a daily picture of each department, a promised time for every request, the places work waits, and whole departments and projects staffed with one decision and the evidence behind it.

### S82.1 The team's day

**SB-8301 A stand-up for each department.** Each working morning, code drafts the department's stand-up from its agents' and roles' items since the last one (SB-7507): done, waiting on whom, stuck past a promised time, and acts held. It goes to the department head's holder as a draft (LAW-29), with each line citing its item; they may post it to the department's channel, never if it holds a confidential label (LAW-32). sb-space(5) `standup: false` turns it off.
*Laws:* LAW-29, LAW-32, LAW-35, LAW-44 (proposed). *Acceptance:* the fixture finance stand-up lists 3 done, 2 waiting and 1 stuck, each cited. A confidential item keeps it out of the channel. It ranks no one.

**SB-8302 Promised times for requests.** A responsibility may promise `answer_within:` in working hours (SB-3404's `WorkingDays`), building on department service levels (SB-4507). The front door shows the promise to the requester; at 75% of it the item goes to the holder or their delegate, and when it's missed it climbs to the head's holder (SB-7302), never reassigned. The monthly review shows each role's share kept.
*Laws:* LAW-35, LAW-38, LAW-44 (proposed). *Acceptance:* the fixture laptop request promised in 8 hours reaches the IT holder at 6 and climbs at 8. The review shows 9 of 10 kept for the role.

**SB-8303 Where work waits.** For procedures across roles (SB-7703) and front-door requests, code computes over 30 days the median and 90th-percentile time each item spent in each role and step, waiting on a person, a tap or another department, and shows where work waits longest, at `GET /v1/admin/flow` and on the operator's morning (SB-7305). Each line opens the items behind it, as their reader can.
*Laws:* LAW-14, LAW-35, LAW-44 (proposed). *Acceptance:* the fixture hire-to-start shows the IT step's taps as the longest wait. A reader who can't open Finance sees its step as counts only.

### S82.2 Growing the staff

**SB-8304 A business case before a hire.** The hiring proposal (SB-7504) shows, by code, the forecast monthly cost (from the rehearsal's runs and the tier mix, SB-8106), the minutes saved (declared `minutes:` times the role's workload, SB-7507) and the evidence behind them. At the end of probation the actuals from the books (SB-7705) are set against the forecast, and a shortfall of more than half is told to the decider.
*Laws:* LAW-14, LAW-35. *Acceptance:* the fixture accounts-payable proposal forecasts $42 and 600 minutes a month. An agent that saved under half the forecast tells its decider at the end of probation.

**SB-8305 Staff a new department.** From a department template (SB-7106) and the job catalogue (SB-7501), a steward proposes its roles and their job agents together: one proposal, one decision by the space's `agents` decider. Each agent still gets its own induction pack, knowledge check and probation, and one that fails its check is left out without holding the rest.
*Laws:* LAW-37, LAW-39. *Acceptance:* the fixture support department's five roles are proposed and decided once. The one agent failing its check isn't hired; the other four start on probation.

**SB-8306 Staff a project.** A project (SB-4801's `ask/projects.go`) names the roles from each department it needs, its lead (a person) and an end date. Items for it are tagged and shown together for the lead, as each reader can open them; each role's agent still works as its own person (LAW-37), and nothing widens what anyone sees. When the project ends, its tags drop and its rhythms stop (LAW-29).
*Laws:* LAW-29, LAW-35, LAW-37. *Acceptance:* the fixture launch project with marketing, support and finance roles shows its 9 items to its lead. A support item stays counts-only for a lead who can't open support. Ending it stops its stand-up.

## What we leave out

- **Agents filling knowledge gaps themselves.** A gap is a question to a person; their answer is a draft a person publishes.
- **Ranking people.** The staff's numbers count roles and agents (LAW-44 proposed).
- **Automatic reassignment.** A missed promise climbs to a person; nothing moves work by itself.
- **New vendors.** This round proves the write tools that are built.
- **Agents with their own identity.** Unchanged.

## Decisions for the user

Decided by the user 2026-11-30: every recommended option.

1. **Scope and order.** *Recommended:* all three waves, all twenty tickets, in the order W80 (loose ends), W81 (proofs and missing knowledge), W82 (team). *Other:* W80 and W81 only; or W82 before W81.
2. **Drafting by a model (SB-8102).** *Recommended:* the small tier drafts the knowledge questions and the `sop-steps` agent writes procedure changes and duty drafts; code keeps only cites from the pack and falls back to today's drafts. *Other:* keep code-drafted questions and changes.
3. **The front door's fallback (SB-8103).** *Recommended:* a small-tier second pass, then the asker's own stewards; Slack, Mattermost and Teams take requests. *Other:* no model pass, stewards only; or Slack only.
4. **Holders publish their duties (SB-8107).** *Recommended:* a role's holder may publish a procedure for their own role only; the gate still runs and stewards are told and may retire it. *Other:* stewards only, the holder proposes.
5. **Real accounts (SB-8202, SB-8203).** *Recommended:* build against recordings now and keep the real runs In review until you connect sandbox accounts for HubSpot, Zendesk, Jira Service Management, Drive, SharePoint, Confluence, GitHub, GitLab and a Google and an Outlook calendar; ADR-0026 for HubSpot's write scopes. *Other:* drop the vendors you won't use.
6. **The docs site (SB-8204).** *Recommended:* rebuild now and with every wave's last commit, with a check that fails on a stale site. *Other:* rebuild only on request.
7. **Capture before they leave (SB-8206).** *Recommended:* up to ten questions to the leaver, notes only from answers they confirm and a steward publishes; declining sends nothing. *Other:* ask the role's manager instead of the leaver.
8. **LAW-44 (rule 29).** *Recommended:* propose LAW-44, "the staff's numbers count roles and agents, never a person", with a law test over every staff view and export. *Other:* keep it as a rule without a law test.
9. **Promised times (SB-8302).** *Recommended:* per responsibility in working hours; at 75% to the holder or delegate, missed climbs to the head's holder, never reassigned. *Other:* show the promise and report misses only.
10. **Staffing in bulk (SB-8305, SB-8306).** *Recommended:* one decision for a department's set, each agent still checked and on probation on its own; projects tag work and widen nothing. *Other:* each agent decided separately.

## Still open from earlier waves

- **SB-7603 to SB-7606** need real vendor accounts (SB-8203 makes them provable), and **SB-7405** vendor tools (Linear, Jira, chat, calendar) need real accounts.
- **SB-6501 to SB-6504** need real Box, Dropbox, GitLab and Zendesk accounts.
- **SB-5901** needs a real Microsoft 365 tenant, and **SB-6201** and **SB-6204** a real Atlassian site.
- **SB-1605** and **SB-2601** need a run on a real Linux VM.
- **SB-903** and **SB-908** need a real GCP project.
- **Mattermost (SB-2005, SB-2105, SB-2603)** has been tested against a fake server only.
- **LAW-23** stays red while E13 portfolio grants are parked (Q-01).

## Sources

- [Workday Agent System of Record](https://www.workday.com/en-gb/ai-platform/agent-system-of-record.html)
- [ServiceNow AI Agents](https://www.servicenow.com/products/ai-agents.html)
- [Microsoft Viva Insights](https://www.microsoft.com/en-us/microsoft-viva/insights)
- [Atlassian Rovo](https://www.atlassian.com/software/rovo)
- [Glean](https://www.glean.com/product/ai-agents)
- [Guru](https://www.getguru.com/)
