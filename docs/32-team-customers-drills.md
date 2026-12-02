---
title: The Team on One Page; Keep Promises to Customers; Drill the Company
summary: Concept for W83 to W85 (accepted 2026-12-02): twenty features. First the team that W82 built, put where people work (the stand-up, promised times, where work waits, the business case, staffing a department and a project in the web app and on the operator's morning), with its gaps closed (a promise on every request, staffing from a department template, where work waits by procedure step, readiness on the org chart, a delegate chosen from a list and a handover brief for a successor). Then the company's customers (what was promised to each one found and kept, each account at a glance, a brief before every renewal, customer replies drafted only from knowledge cleared for customers, and what customers keep asking turned into answers). Then drills (a scenario run through the AI staff in a sealed copy, drills drawn from what went wrong, who covers whom, a change replayed over last month's work before it's made, the demand ahead for each role, and a drill rhythm with its scorecard). No new service, store or Go module.
---

# The team on one page; keep promises to customers; drill the company

| Version | Date | Owner | Status | Related |
|---|---|---|---|---|
| 0.2 | 2026-12-02 | Platform lead | Accepted by the user 2026-12-02, with every recommended decision | [Principles](01-principles.md) · [29-jobs-reach-run.md](29-jobs-reach-run.md) · [30-finish-know-learn.md](30-finish-know-learn.md) · [31-close-prove-team.md](31-close-prove-team.md) · [PRD waves](03-prd.md#waves) |

## Summary

W80 to W82 are built and pushed (`eb910fe`, `e347282`, `16f8103`, `31013c5`; site `c6a01bd`). Hiring and cover work from the web, drafts that matter are written by a model and checked by code, the front door answers in chat, the staff says what knowledge it's missing, a leaver's knowledge is captured with their consent, each department has a stand-up, requests carry promised times, operators see where work waits, a hire has a business case, and a department or a project is staffed with one decision. The staff's numbers count roles and agents, never a person (LAW-44).

The user's goal is still an automated company operating system with an AI agent for every job: a full AI staff, built on the second brain's knowledge. This round checked what W80 to W82 left, against each ticket's Progress section and the code:

| Left open by the build | Where it was noted |
|---|---|
| The stand-up, promised times, where work waits, the business case, staffing in bulk and a project's work have endpoints but no screens | SB-8301 to SB-8306 (no `web/` change in `31013c5`) |
| The stand-up and where work waits aren't on the operator's morning | SB-8301's and SB-8303's progress |
| A promise is kept on work items only; a request to a role with no working agent stays a question with the space's service levels | SB-8302's progress |
| Staffing a department takes the roles a steward names, not a department template | SB-8305's progress |
| Where work waits is grouped by role and source, not by procedure step | SB-8303's progress |
| Readiness isn't drawn on the org chart, and what's missing has its own endpoint rather than a section of the review list | SB-8207's and SB-8205's progress |
| A delegate is typed as an email the cell checks, because no endpoint lists who a holder may choose; a successor can't get a model-written handover brief (`brief_handover` covers the manager, a steward or the person only) | SB-8101's and SB-8105's progress |

Vendor write tools (SB-8203) and the other real-account runs stay where they are: they wait on the user's sandbox accounts, not on code.

Beyond the loose ends, two gaps stand out against the goal:

1. **The staff doesn't know the company's customers.** It reads tickets, CRM deals, mail and contracts, but nobody tracks what someone promised a customer, nobody sees an account whole before its renewal, and a reply drafted for a customer may lean on internal knowledge that should never reach them. A company run by its staff has to keep its word to the people who pay it.
2. **Nobody finds out where the staff breaks until it breaks.** Rehearsals (SB-7307) replay one department's work through its head. Nothing runs a bad week through the whole staff (a holder away, a rush of requests, a source gone stale, a customer escalating), nothing replays last month through a reorg or a new procedure before it's made, and nothing says which roles will run out of hands next month.

Three waves, twenty tickets: **W83 The Team on One Page** first (so the team W82 built is where people work), then **W84 Keep Promises to Customers**, then **W85 Drill the Company**.

## What others do, December 2026

| Product | What it does that matters here |
|---|---|
| **Salesforce Agentforce for Service** | Service agents answer cases from a curated knowledge base and hand over to a person, with the case history in view. |
| **Zendesk AI agents** | Replies drafted from the help centre, with gaps in the help centre surfaced as articles to write. |
| **Gainsight and other customer-success tools** | Each account at a glance, renewal playbooks that start months ahead, and early warnings when an account goes quiet or noisy. |
| **ServiceNow** | Service levels on every request, and process mining that shows where work waits step by step. |
| **Gremlin and chaos-engineering game days** | Planned failures run on purpose, in a safe blast radius, so a team finds what breaks before customers do. |
| **Workday and workforce-planning tools** | Demand forecast against capacity, feeding the hiring plan. |

**What they agree on:** keep the customer's history and promises in one place; answer customers from approved knowledge only; start renewals early; test the operation on purpose; and plan capacity ahead of demand.

**Where we differ, on purpose:**

- **A commitment is a person's to confirm.** The staff finds sentences that look like promises; only the ones the owning role's holder confirms are tracked.
- **Customer words come only from knowledge cleared for customers** (LAW-45 proposed). Internal knowledge may help the person who sends, shown beside the draft and marked, but never goes into the customer's text.
- **An account is shown as evidence, not a score.** Lines with their cites and code's early warnings, never a health number that ranks a customer's people or ours (LAW-44).
- **A drill never touches the real world** (LAW-46 proposed). Drills and replays are sealed shadow runs: no write tool, message, queue item or note leaves them.
- **Forecasts are arithmetic you can check.** Demand ahead is computed by code from past weeks and known dates, shown with its inputs; no model guesses it.
- **An agent still stands in for one person** (LAW-37) and reads nothing they couldn't.

## Keeping it small

Rules 1 to 29 from earlier waves still apply. Two more:

30. **Customer words come only from knowledge cleared for customers** (LAW-45 proposed). A document is cleared when its front matter says `audience: customers`, its label is `public` (SB-5405) and a steward published it (SB-1705), or when it is a Help Center article with no user segment (SB-6504). Any text drafted for a customer (a support reply, a mail draft, a help-centre draft, a renewal note meant to be sent) may cite cleared documents and the customer's own tickets and mail only. Code checks every cite before the draft is shown; one that fails is dropped and its claim held, never sent.
31. **A drill never leaves its sandbox** (LAW-46 proposed). A drill and a replay run as shadow runs (SB-4704) over copies of the cell's records: the tool bus refuses every write tool, no message, notice, queue item, note or audit row other than the drill's own record is made, and the record holds counts, ids and code's findings, with text only where its reader can open every cite.

## The twenty features

| # | Ticket | Wave | Feature | For | What it does | Seen in |
|---|---|---|---|---|---|---|
| 1 | SB-8401 | W83 | The team's day on screen | Head's holder, requester, project lead, operator | The stand-up to edit and post, a request's promised time, where work waits and a project's work, in the web app, on built endpoints | ServiceNow |
| 2 | SB-8402 | W83 | Growing the staff on screen | Steward, decider | The business case on the hiring proposal, a department's hires proposed and decided together, and forecast against actuals at probation's end | Workday ASOR |
| 3 | SB-8403 | W83 | The team on the operator's morning | Operator | The operator's morning carries each department's stand-up counts, promises near and missed, the three longest waits and roles missing knowledge | Daily brief |
| 4 | SB-8404 | W83 | A promise on every request | Requester, role holder | A request to a role with no working agent gets the same promise, nudge and climb, on one clock with the space's service levels | Service levels |
| 5 | SB-8405 | W83 | Staff a department from its template | Steward | The batch hire starts from a department template and the job catalogue, prefilled, and the steward takes out what they don't want | Set up in an afternoon |
| 6 | SB-8406 | W83 | Where work waits, step by step | Operator, head, steward | Where work waits by procedure step, readiness on the org chart, and what's missing as a section of the review list | Process mining |
| 7 | SB-8407 | W83 | Cover and handover, finished | Role holder, new holder | A holder picks a delegate from those who may open what the role's agent can, and a successor may ask for the last holder's handover brief with their consent | Handover |
| 8 | SB-8501 | W84 | Commitments found | Role holder | Sentences where someone promised a customer something, found in tickets, CRM deals, a named mailbox and contracts, proposed to the owning role's holder; only confirmed ones are tracked | Customer success |
| 9 | SB-8502 | W84 | Commitments kept | Role holder, head | A confirmed commitment is a work item with its date: nudged at 75%, climbing when missed, kept or missed with evidence, and each role's share kept in the monthly review | Service levels |
| 10 | SB-8503 | W84 | The account at a glance | Account owner, support | For each customer account, by code: open commitments, open tickets and their age, key dates, last contact and what the brain had nothing to go on, each line cited | Gainsight |
| 11 | SB-8504 | W84 | Before a renewal | Account owner | Ninety days before a renewal date, the account's owning role gets a draft brief: commitments kept and missed, tickets, themes and risks; code raises an early warning when the account goes quiet or noisy | Renewal playbooks |
| 12 | SB-8505 | W84 | Cleared for customers | Steward, everyone | A note is cleared with `audience: customers` on a `public` label; anything drafted for a customer cites only cleared documents and the customer's own threads (LAW-45 proposed) | Agentforce |
| 13 | SB-8506 | W84 | Replies only from what's cleared | Support, account owner | Support and mail replies are drafted from cleared knowledge and the customer's own history, with internal context beside the draft and marked; a person sends | Zendesk AI agents |
| 14 | SB-8507 | W84 | What customers keep asking | Steward, role holder | Each month, the questions customers keep asking with nothing cleared to answer them become cleared-note drafts for the role's holder, and a rising theme goes on the issues list | Zendesk content cues |
| 15 | SB-8601 | W85 | A drill | Operator, head's holder | A scenario of timed events (a holder away, an agent paused, a rush, a stale source, a vendor down, an escalation) run through the staff as sealed shadow runs, with code's report of what broke (LAW-46 proposed) | Game days |
| 16 | SB-8602 | W85 | Drills from what went wrong | Steward, operator | Drill scenarios drafted from incident reviews, early warnings and capture gaps, plus five built-in drills | Gremlin scenarios |
| 17 | SB-8603 | W85 | Who covers whom | Steward, operator | Each role's cover by code (holder, delegate, agent, head) and the roles where one absence stops work, checked by drills | Continuity planning |
| 18 | SB-8604 | W85 | Replay a change | Decider, steward | Before a reorg, a procedure change, a grant or a staffing batch, the last 30 days are replayed through the changed staff and what would differ is attached to the proposal | Change rehearsal |
| 19 | SB-8605 | W85 | Demand ahead | Steward, operator | Each role's requests for the next four weeks forecast by code from the last 13 weeks and known dates, against its capacity, feeding where to hire | Workforce planning |
| 20 | SB-8606 | W85 | A drill rhythm and its scorecard | Head's holder, operator | A quarterly drill per department, results over time by role, and each finding an issue with its proposed fix | Game days |

## W83 The team on one page (epic E84, SB-8401 to SB-8407)

The goal is that the team W82 built is where people work: on their screens and the operator's morning, with a promise on every request, staffing from a template, waits by step, and cover and handover finished.

### S83.1 On the screen

**SB-8401 The team's day on screen.** The head's holder sees the morning's stand-up (SB-8301) in their queue, edits it and posts it through the messages tool, with the post refused for a confidential label (LAW-32). A requester sees the promised time on the front door's answer and on their request (SB-8302); a role's page shows its promises open, near and missed. Operators get a **Where work waits** screen over `GET /v1/admin/flow` (SB-8303), each line opening its items as they can. A project's lead gets the project's work (`GET /v1/projects/ID/work`, SB-8306). No new endpoint.
*Laws:* LAW-29, LAW-32, LAW-35, LAW-44 (proposed). *Acceptance:* the fixture finance holder edits and posts the stand-up; a confidential one has no post button. A requester sees "answer within 8 working hours". The accessibility suite passes for each screen.

**SB-8402 Growing the staff on screen.** The hiring proposal (SB-7504) shows its business case (SB-8304): forecast monthly cost, minutes saved and the evidence behind them, and at probation's end the actuals beside the forecast. A steward proposes a department's hires together and the decider decides them on one screen (`POST /v1/spaces/NAME/hires/batch`, SB-8305), seeing each agent's knowledge check, with one that failed shown as left out.
*Laws:* LAW-14, LAW-35, LAW-39. *Acceptance:* the fixture accounts-payable proposal shows $42 and 600 minutes with their evidence. The fixture support batch is decided in one screen, the failed agent shown as left out.

**SB-8403 The team on the operator's morning.** The operator's morning (SB-7305, `Legwork.MorningBrief`) gains a **Team** part: each department's stand-up as counts (done, waiting, stuck), promises near and missed by role, the three longest waits from the flow (SB-8303), and roles with missing knowledge this month (SB-8205). A department the operator can't count shows as counts only (LAW-35); nothing names a person (LAW-44).
*Laws:* LAW-35, LAW-44 (proposed). *Acceptance:* the fixture morning shows finance's 3 done, 2 waiting and 1 stuck, IT's missed promise, and hire to start's IT step as the longest wait.

### S83.2 Gaps closed

**SB-8404 A promise on every request.** A request to a role whose agent isn't working (or has none) becomes a question to its holder as today, and now carries the responsibility's `answer_within:` (SB-8302) too: shown to the requester, nudged to the holder or delegate at 75%, climbing to the head's holder when missed, never reassigned. Where a space also has service levels (SB-4507), the shorter of the two is the one clock, and the monthly review counts both kinds of request together per role.
*Laws:* LAW-35, LAW-38, LAW-44 (proposed). *Acceptance:* the fixture legal request to a role with no agent, promised in 16 hours, reaches the holder at 12 and climbs at 16. The review counts it with the agent's items.

**SB-8405 Staff a department from its template.** The batch hire (SB-8305) can start from a department template (SB-7106): its roles, each with its jobs from the catalogue (SB-7501), prefilled. The steward takes out what they don't want before proposing; one decision still decides the set, and each agent still passes its own pack, check and probation.
*Laws:* LAW-37, LAW-39. *Acceptance:* the support template proposes its roles and three job agents prefilled; the steward removes one and the rest are decided once.

**SB-8406 Where work waits, step by step.** The flow (SB-8303) groups a procedure across departments (SB-7703) by its steps as well as by role, so the longest wait is named as a step. A role's readiness (SB-8207) is drawn on the org chart (SB-7506) with its evidence, and the review list gets `?section=missing` (SB-8205), ranked by count.
*Laws:* LAW-14, LAW-35, LAW-44 (proposed). *Acceptance:* the fixture hire to start names "IT: issue a laptop" as its longest wait. The recruiting seat on the chart shows 3 of 4 duties covered. The review list ranks the fixture missing duty first.

**SB-8407 Cover and handover, finished.** A holder picks a delegate (SB-8004) from a list of the space's people who may open everything the role's agent can (`GET /v1/me/agents/SPACE/ROLE/delegates`, names only, in that space only). A new holder may ask the last holder for a handover brief (SB-1707): the last holder is asked once and, if they agree, `brief_handover` covers the successor for that one brief, with only documents the successor can open.
*Laws:* LAW-12, LAW-30, LAW-35, LAW-37. *Acceptance:* the fixture holder's list leaves out a person who can't open the space. The last accounts-payable holder agrees and the new holder gets a brief; one who declines sends nothing.

## W84 Keep promises to customers (epic E85, SB-8501 to SB-8507)

The goal is that the AI staff helps the company keep its word to its customers: it knows what was promised to each one, sees each account whole before a renewal, drafts customer words only from knowledge cleared for customers, and turns what customers keep asking into answers.

### S84.1 What we promised

**SB-8501 Commitments found.** In tickets (SB-6504, SB-6206), CRM deal records (SB-610), a space's named shared mailbox (SB-5907) and contracts (SB-6801), code finds candidate sentences where someone at the company promised a customer something with a date ("we'll send the fix by Friday"), and the small tier confirms each is a commitment and names the customer account, the date and the owning role from the space's responsibilities. Each is proposed to that role's holder with its cite; only the ones they confirm are tracked, and a declined one isn't proposed again. Nothing is read that the holder couldn't open.
*Laws:* LAW-09, LAW-14, LAW-35, LAW-37. *Acceptance:* the fixture ticket "we'll have the export fixed by 4 December" for beta-freight is proposed to support's holder; confirmed, it's tracked. A sentence in an internal note the holder can't open is never proposed.

**SB-8502 Commitments kept.** A confirmed commitment is a work item with its date (SB-7204): nudged to the holder or delegate at 75% of the time left, climbing to the head's holder when missed, never reassigned (as SB-8302). It's marked kept with evidence (the ticket solved, the mail sent, the note published) or missed, by code, and the monthly review (SB-7706) shows each role's commitments kept. The customer's account (SB-8503) carries it.
*Laws:* LAW-14, LAW-35, LAW-38, LAW-44 (proposed). *Acceptance:* the fixture export commitment is nudged on 3 December and marked kept when the ticket is solved. A missed one climbs to support's head. The review shows 4 of 5 kept for support.

**SB-8503 The account at a glance.** For each customer account (a CRM company, SB-610, or a Zendesk organisation), code builds a page at `GET /v1/accounts/ID`: open commitments, open tickets and their age, key dates (SB-6801), the last contact, the account brief (SB-4605) and what the brain had nothing to go on for it. Each line is cited and shown as its reader can open it; there is no score.
*Laws:* LAW-14, LAW-35, LAW-44 (proposed). *Acceptance:* beta-freight's page shows one open commitment, 3 tickets (the oldest 9 days), a renewal on 1 March and its last contact, each cited. A reader who can't open tickets sees them counted.

**SB-8504 Before a renewal.** Ninety days before a renewal key date (sb-space(5) `renewal_days`), the account's owning role gets a draft renewal brief (LAW-29): commitments kept and missed, ticket volume and themes, open risks (SB-6804) and decisions that bind the account (SB-8006). Code raises an early warning (SB-6906) when more than one commitment was missed in the quarter, tickets doubled or no contact in 45 days.
*Laws:* LAW-14, LAW-29, LAW-35. *Acceptance:* beta-freight's brief is drafted on 1 December, cited. The fixture account with no contact in 50 days raises an early warning.

### S84.2 Speaking to customers

**SB-8505 Cleared for customers.** A document is cleared for customers when its front matter says `audience: customers`, its label is `public` and a steward published it, or when it's a Help Center article with no user segment. Any draft meant for a customer (a support reply, a mail draft, a help-centre draft, a renewal note to send) has kind `customer` and may cite only cleared documents and that customer's own tickets and mail. Code checks every cite before the draft is shown; a claim on an uncleared cite is dropped and held for the person (LAW-45 proposed, with a law test over every customer-kind draft).
*Laws:* LAW-14, LAW-32, LAW-45 (proposed). *Acceptance:* a fixture reply citing an internal runbook has that claim dropped and held. Clearing a note without a `public` label is refused.

**SB-8506 Replies only from what's cleared.** The support-ticket agent (SB-6505) and the mailbox agent (SB-5907) draft customer replies from cleared knowledge and the customer's own history. Internal context that would help the person (an internal runbook, a binding decision) is shown beside the draft and marked **Internal: don't send**, never in it. When nothing cleared covers the question, the draft says so and the role's holder is asked to write a cleared answer (counted as missing, SB-8205). A person sends, and no grant may cover a customer reply in this round.
*Laws:* LAW-15, LAW-39, LAW-45 (proposed). *Acceptance:* the fixture export question gets a reply citing the cleared help article, with the internal runbook beside it. A question nothing cleared covers asks support's holder.

**SB-8507 What customers keep asking.** Each month, code groups the questions customers asked in tickets and mail (SB-4205's themes) that had nothing cleared to answer them. For each with 3 or more, the `sop-steps` agent drafts a cleared note from what the company's people answered, for the role's holder to edit and a steward to publish (SB-8107's rule). A theme that rises by half goes on the issues list (SB-6605) with its tickets.
*Laws:* LAW-14, LAW-29, LAW-30, LAW-45 (proposed). *Acceptance:* the fixture "how do I export to CSV" asked 5 times gets a draft from the answers people gave. A theme from 4 to 8 tickets is on the issues list.

## W85 Drill the company (epic E86, SB-8601 to SB-8606)

The goal is that the company finds out where its AI staff breaks before it breaks: drills run bad weeks through the staff in a sealed copy, every big change is replayed over last month's work first, and each role's demand is forecast against its hands.

### S85.1 Drills

**SB-8601 A drill.** A drill is a scenario file (sb-space(5) `drills:`, its format in sb-agents(7)) of timed events: a holder away, an agent paused, a role's requests tripled, a source gone stale, a vendor connector down, a customer escalating. `POST /v1/spaces/NAME/drills/ID/run` (stewards and operators) runs the last 30 days' requests, items and procedure runs, with the events applied, as sealed shadow runs (SB-4704, SB-7307). Code reports promises missed, work stuck and where, acts held, knowledge missing and who would be climbed to, as roles. LAW-46 proposed: the tool bus refuses every write tool in a drill, and nothing but the drill's record is kept.
*Laws:* LAW-29, LAW-35, LAW-44 (proposed), LAW-46 (proposed). *Acceptance:* the fixture "accounts-payable holder away for a week" drill shows 6 items stuck and 2 promises missed. A write tool called inside the drill is refused and audited as refused.

**SB-8602 Drills from what went wrong.** Five built-in drills (a holder leaves, a month-end rush, a source vendor down, a department head away, a key customer escalating) come with every cell. The drill library also drafts scenarios from the company's incident reviews (SB-7805, SB-4604), early warnings (SB-6906) and capture gaps (SB-8206); a steward confirms one before it runs.
*Laws:* LAW-14, LAW-29. *Acceptance:* the fixture incident "Drive sync failed for 2 days" drafts a vendor-down drill a steward confirms and runs.

**SB-8603 Who covers whom.** For each role, code shows its cover in order: holder, delegate (SB-8004), agent and its level, head (SB-7302). A role where one absence stops work (no delegate and no working agent) is flagged, on the org chart and in the staffing list, and a drill checks the flags. It counts roles, never people (LAW-44).
*Laws:* LAW-35, LAW-44 (proposed). *Acceptance:* the fixture legal role with no delegate and no agent is flagged; the "holder away" drill confirms its items stall.

### S85.2 Plan ahead

**SB-8604 Replay a change.** Before a reorg move or merge (SB-4806), a procedure change (SB-8001), a grant or autonomy level (SB-7401, SB-7402) or a staffing batch (SB-8305) is decided, the last 30 days are replayed through the staff as it would be after the change (sealed, LAW-46). The proposal gets what would differ, by code: where requests route, who'd be asked, promises kept, acts held and cost. It's required evidence for a reorg and a staffing batch, and optional for the rest.
*Laws:* LAW-14, LAW-35, LAW-46 (proposed). *Acceptance:* moving the fixture helpdesk team under operations shows 14 requests rerouted and one promise that would have been missed. A staffing batch without its replay can't be decided.

**SB-8605 Demand ahead.** For each role, code forecasts the next four weeks' requests and items: the same weeks' average over the last 13 weeks, plus known dates (key dates, rhythms, projects' ends), shown with its inputs. A role whose forecast passes its capacity (workload, SB-7507) is flagged and added to where to hire (SB-8007) and quarterly planning (SB-8104).
*Laws:* LAW-14, LAW-35, LAW-44 (proposed). *Acceptance:* the fixture accounts-payable role's month-end forecast passes its capacity and joins the staffing list with its inputs.

**SB-8606 A drill rhythm and its scorecard.** Each department runs a drill each quarter by default (rhythm `drill`, SB-4801; sb-space(5) `drills: off` stops it), chosen by code from its flags (SB-8603) and the library. Results go to the head's holder and operators as a draft (LAW-29), kept by drill and role over time. Each finding becomes an issue (SB-6605) with a proposed fix (a delegate, a hire, a procedure change), replayed (SB-8604) before it's decided.
*Laws:* LAW-29, LAW-35, LAW-44 (proposed), LAW-46 (proposed). *Acceptance:* finance's quarterly drill runs, its finding "no delegate for accounts payable" is an issue with a proposed delegate, and the second quarter shows it fixed.

## What we leave out

- **Agents that send to customers.** Every customer reply is sent by a person this round; a grant can't cover one.
- **Health scores.** Accounts and roles are shown as evidence lines, never one number.
- **Drills against the live system.** Drills and replays are sealed (LAW-46 proposed); failures are injected only into the copy.
- **Model-made forecasts.** Demand ahead is arithmetic with its inputs.
- **New vendors.** Customers are read through the connectors already built.

## Decisions for the user

Decided by the user 2026-12-02: every recommended option.

1. **Scope and order.** *Recommended:* all three waves, all twenty tickets, in the order W83 (the team on one page), W84 (customers), W85 (drills). *Other:* W83 and W85 only; or W84 first.
2. **Finding commitments (SB-8501).** *Recommended:* code finds candidates, the small tier confirms and names the account, date and role, and the owning role's holder confirms before anything is tracked; from tickets, CRM deals, a named shared mailbox and contracts. *Other:* only commitments a person types in; or code patterns with no model.
3. **Cleared for customers (SB-8505, LAW-45).** *Recommended:* `audience: customers` on a `public`-label note a steward publishes, plus Help Center articles with no segment; propose LAW-45 with a law test. *Other:* any `public`-label document counts as cleared.
4. **Customer replies (SB-8506).** *Recommended:* drafts only, a person sends, and no grant covers a customer reply this round. *Other:* allow a signed grant for replies whose every cite is cleared.
5. **Renewal brief (SB-8504).** *Recommended:* 90 days ahead by default (`renewal_days`), early warning on two missed commitments in a quarter, doubled tickets or 45 days without contact. *Other:* 60 days, warnings off.
6. **Drills (SB-8601, LAW-46).** *Recommended:* sealed shadow runs over the last 30 days with injected events, every write tool refused; propose LAW-46 with a law test. *Other:* drills on a synthetic week only.
7. **Drill rhythm (SB-8606).** *Recommended:* one drill per department each quarter by default, off per space. *Other:* drills on request only.
8. **Replay a change (SB-8604).** *Recommended:* required evidence for a reorg and a staffing batch, optional for procedure changes and grants. *Other:* optional everywhere; or required everywhere.
9. **Demand ahead (SB-8605).** *Recommended:* code's arithmetic from the last 13 weeks and known dates. *Other:* a model's forecast checked against code's.
10. **Delegates from a list (SB-8407).** *Recommended:* a holder sees the names of the space's people who may open everything the role's agent can, in that space only. *Other:* keep typing an email.

## Still open from earlier waves

- **SB-8203** (vendor write tools) and **SB-7603 to SB-7606** need sandbox accounts for HubSpot, Zendesk, Jira Service Management, Drive, SharePoint, Confluence, GitHub and GitLab; **SB-8202**'s real run needs a Google or Outlook calendar; **SB-7405**'s vendor tools need real accounts.
- **SB-6501 to SB-6504** need real Box, Dropbox, GitLab and Zendesk accounts.
- **SB-5901** needs a real Microsoft 365 tenant, and **SB-6201** and **SB-6204** a real Atlassian site.
- **SB-1605** and **SB-2601** need a run on a real Linux VM.
- **SB-903** and **SB-908** need a real GCP project.
- **Mattermost (SB-2005, SB-2105, SB-2603)** has been tested against a fake server only.
- **LAW-23** stays red while E13 portfolio grants are parked (Q-01).

## Sources

- [Salesforce Agentforce for Service](https://www.salesforce.com/service/ai/)
- [Zendesk AI agents](https://www.zendesk.com/service/ai/ai-agents/)
- [Gainsight Customer Success](https://www.gainsight.com/customer-success/)
- [ServiceNow Process Mining](https://www.servicenow.com/products/process-mining.html)
- [Gremlin](https://www.gremlin.com/)
- [Workday Adaptive Planning](https://www.workday.com/en-us/products/adaptive-planning/overview.html)
