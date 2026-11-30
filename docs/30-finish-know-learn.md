---
title: Finish the Staff; Agents That Know the Company; The Company Learns
summary: Concept for W77 to W79 (proposed 2026-11-30, waiting on the user's decisions): twenty features that take the AI staff from hired to knowledgeable. First the loose ends of W74 to W76 (heads hired like every other agent, undocumented duties proposed to their holder, plans for early warnings, a notice when an agent's cost per item doubles, Stop opening an incident review, hire to start run end to end). Then agents that work from the second brain's knowledge (an induction pack, a knowledge check before hiring and at the end of probation, every act citing what it relied on, stale sources slowing an agent down, one front door for requests, asking another department's agent, and what agents learn written down). Then a company that learns (procedures that get better from their runs, one lesson for every seat of a job, what the staff relies on kept fresh, cover while a holder is away, a new holder's first week, decisions that bind the staff, and where an agent would help next). No new service, store or Go module.
---

# Finish the staff; agents that know the company; the company learns

| Version | Date | Owner | Status | Related |
|---|---|---|---|---|
| 0.1 | 2026-11-30 | Platform lead | Proposed, waiting on the user's decisions | [Principles](01-principles.md) · [17-org-agents-os.md](17-org-agents-os.md) · [28-book-orchestrate-act.md](28-book-orchestrate-act.md) · [29-jobs-reach-run.md](29-jobs-reach-run.md) · [PRD waves](03-prd.md#waves) |

## Summary

W74 to W76 are built and pushed (`e4f921d`, `7cefaec`, `823951c`). Every role can have a job agent (36 in the catalogue and a generic one), hired through a decided proposal with probation, covering an empty seat, routed work by its head (LAW-38 at three levels), acting in barrier cells, in the CRM, the support desk, document drafts, the code host and declared MCP tools (LAW-42), on standing orders, stoppable with **Undo all** (LAW-41), costed and reviewed each month.

The user's goal is an automated company operating system with an AI agent for every job: a full AI staff, built on the second brain's knowledge. This round checked what W74 to W76 left, against each ticket's Progress section and the code:

| Left open by the build | Where it was noted |
|---|---|
| The twelve heads keep working without being hired; only job agents go through a decision | SB-7504's progress |
| A responsibility with nothing written down shows as `gap`, but isn't proposed to the holder as a procedure draft | SB-7502's progress |
| Plans are drafted only for a key result whose metric is off target, not for early warnings | SB-7702's progress |
| The doubled cost per accepted item is flagged on the books, but nobody is told | SB-7705's progress |
| **Stop this agent** leaves a review note in the caller's queue, not an incident-review draft | SB-7704's progress |
| No cell test runs a procedure across departments end to end; it waits for a fixture with gate cases in two spaces | SB-7703's progress |
| The epic pages for E76 and E77 were emptied by the build commits | `epics/E76-*/README.md`, `epics/E77-*/README.md` (restored with this plan) |

The hiring decision is already on the agent's signed record (SB-7504's progress, through SB-7602's `hires`), so it isn't a ticket here.

Beyond the loose ends, three gaps stand out against the goal:

1. **An agent starts work without being shown it knows the job.** Hiring checks a rehearsal's agreement rate (SB-7504), not whether the agent can find and use the role's procedures, policies, precedents and terms. Probation ends on the calendar, not on evidence.
2. **An agent's acts don't say what they relied on.** Answers carry cites (LAW-14), but a receipt for an act names the tool and the payload, not the procedure step, rule, precedent or decision behind it. A procedure past its review date or superseded still drives acts at full autonomy.
3. **The staff doesn't make the brain better, and the brain doesn't learn from the staff.** What a person tells an agent mid-run, or corrects, stays in one item. Steps people always edit stay in the procedure. Every seat of the same job learns alone. Nothing tells a steward which documents the AI staff depends on most, or where an agent would help next.

Three waves, twenty tickets: **W77 Finish the Staff** first (the loose ends, so the next two build on a whole floor), then **W78 Agents That Know the Company**, then **W79 The Company Learns**.

## What others do, November 2026

| Product | What it does that matters here |
|---|---|
| **Workday Agent System of Record** | Agents are onboarded like employees, with a role, an owner and access set up before they start. |
| **ServiceNow AI Agents** | Agents work from the company's knowledge base and its workflows; one front door (the employee portal) routes a request to the right team or agent. |
| **Glean Agents** | Agents grounded in the company's own documents and people, with the permissions of the person asking. |
| **Atlassian Rovo** | Agents that read a team's pages and tickets, answer within permissions, and draft knowledge articles from resolved work. |
| **Microsoft Copilot Studio** | Agents' knowledge sources are declared; analytics show which sources answered and which questions went unanswered. |
| **Process-mining tools (Celonis, SAP Signavio)** | Find where a process's real runs differ from the written procedure, and propose a change. |

**What they agree on:** agents grounded in the company's own knowledge, one place to ask, knowledge drafted from work that's been done, and processes improved from their real runs.

**Where we differ, on purpose:**

- **Knowledge is checked before trust.** An agent passes a knowledge check drawn from its role's own documents before it is hired and again before probation ends.
- **Every act says why, with cites.** Not only answers: an act's receipt cites the step, rule, precedent or decision it relied on, checked again when read. An act with no cite waits for a tap.
- **Stale knowledge slows an agent down.** A source past its review date, superseded or retired drops what depends on it to drafts.
- **Agents never publish to the brain.** What they learn is drafted as a note a steward publishes; a procedure change is drafted for its owner.
- **An agent still stands in for one person** (LAW-37) and reads nothing they couldn't, including when it consults another department or takes a request from the front door.

## Keeping it small

Rules 1 to 27 from earlier waves still apply. One more:

28. **Every act shows what it relied on** (LAW-43 proposed). An agent's act carries the cites it relied on: a procedure step, a rule, a precedent or a decision. They are on its receipt, and checked again when read (LAW-26): a cite the reader can't open is counted, not shown. An act with no such cite, or whose cites are stale, superseded or retired, never runs within a grant; it waits for a person's tap.

## The twenty features

| # | Ticket | Wave | Feature | For | What it does | Seen in |
|---|---|---|---|---|---|---|
| 1 | SB-7801 | W77 | Hire the heads | Steward, decider | The twelve heads go through the same hiring proposal as job agents; heads working today keep working for 30 days, with the stewards told, then stop until hired | Workday ASOR |
| 2 | SB-7802 | W77 | Undocumented duties proposed to their holder | Role holder | A responsibility with nothing written down is proposed once to its holder as a procedure draft by the `sop-steps` agent; nothing changes until they publish it | Job descriptions |
| 3 | SB-7803 | W77 | Plans for early warnings | Goal owner | Each Monday, an early warning no open work serves gets a drafted plan citing it, like an off-track key result | WorkBoard |
| 4 | SB-7804 | W77 | Tell the owner when cost per item doubles | Agent owner | A doubled cost per accepted item is told to the agent's owner once a month, with the numbers and what changed | Control Tower |
| 5 | SB-7805 | W77 | Stop opens an incident review | Operator, owner | **Stop this agent** opens an incident-review draft with its act list, receipts and what couldn't be undone | Incident response |
| 6 | SB-7806 | W77 | Hire to start, end to end | Owner | A fixture procedure across People, IT and Finance with its gate cases in each space, run end to end in a cell test | Hire to start |
| 7 | SB-7901 | W78 | An induction pack from the brain | Role holder, steward | Before an agent starts, code builds its role's pack: responsibilities, procedures, rules, precedents, decisions, terms and whom to ask, each cited; the holder confirms it | Onboarding |
| 8 | SB-7902 | W78 | A knowledge check before it starts | Decider, role holder | Ten questions drafted from the pack with expected cites; the holder edits them; the agent must answer 8 with the right cites to be hired, and again to leave probation | Certification |
| 9 | SB-7903 | W78 | Every act cites what it relied on | Everyone | An act's receipt cites its procedure step, rule, precedent or decision, checked again when read; an act with none waits for a tap (LAW-43 proposed) | Grounding |
| 10 | SB-7904 | W78 | Stale sources slow an agent down | Owner, role holder | A source past its review date, superseded or retired drops the steps relying on it to drafts and tells its owner once; reviewing it restores them | Knowledge freshness |
| 11 | SB-7905 | W78 | One front door | Everyone | A request in chat or the web is matched to the role whose responsibility takes it, anywhere the asker may request from, and becomes that role's work item; the asker sees which role has it | Employee portal |
| 12 | SB-7906 | W78 | Ask another department's agent | Job agent's person | A job agent may ask another department's head or job agent a read-only question as its own person, one level deep, with cites; never an act or a handoff | Consult |
| 13 | SB-7907 | W78 | What the agents learn, written down | Steward | An answer a person gave an agent mid-run, or a correction, that repeats is drafted as a note for the space's steward to publish | Knowledge from work |
| 14 | SB-8001 | W79 | Procedures that get better | Procedure owner | Code finds the steps people edit, skip or override most across runs; the `sop-steps` agent drafts a change citing those runs; the owner publishes it and the gate runs again | Process mining |
| 15 | SB-8002 | W79 | One job, one lesson | Job owner | Corrections from every seat of the same job are counted together and proposed to the job's owner as a prompt or eval-case change; text crosses spaces only where the owner can open it | Shared learning |
| 16 | SB-8003 | W79 | What the staff relies on | Steward | A review-list section ranks the documents agents cite most in acts, with their review dates, so the ones the staff depends on are kept fresh first | Source analytics |
| 17 | SB-8004 | W79 | Cover while you're away | Role holder | When the calendar shows the holder out of office, the agent's taps go to the delegate they named in advance; with none, it drafts only until they're back | Out of office |
| 18 | SB-8005 | W79 | A new holder's first week | New role holder | When a holder is named, the role's agent drafts a briefing from the brain: open items, procedures, precedents, decisions, people and its own record, with the last holder's handover | Handover |
| 19 | SB-8006 | W79 | Decisions that bind the staff | Decider | A decision may name `subjects:`; an act or draft touching one shows the decision and waits for a tap, and a conflicting draft cites it | Precedent |
| 20 | SB-8007 | W79 | Where an agent would help next | Steward, operator | Code ranks roles without an agent by the evidence: covered responsibilities, gated procedures, workload and wait; each line can start a hiring proposal | Workforce planning |

## W77 Finish the staff (epic E78, SB-7801 to SB-7806)

The goal is that every loose end of W74 to W76 is tied: every agent hired, every gap proposed, every warning planned for, every doubled cost told, every stop reviewed, and a procedure across departments proved in a running cell.

### S77.1 Every agent hired, every duty written

**SB-7801 Hire the heads.** A head (`head-NAME`) on a role is hired through the same proposal as a job agent (SB-7504): rehearsal, gated procedures, consent and an owner, decided by the space's `agents` decider, then probation at level 0. Heads working when this ships keep working for 30 days; each space's stewards are told once with a **Propose the hire** button prefilled from the head's current role, and on day 31 an unhired head stops at its next step, like a paused agent, with its open items moved to its holder. The grandfathered window and its end are on the head's signed record.
*Laws:* LAW-37, LAW-39. *Acceptance:* the fixture finance head, unhired, works until day 30 and stops on day 31 with its items moved. A hired head starts on probation at level 0. The stewards' notice is sent once.

**SB-7802 Undocumented duties proposed to their holder.** A responsibility whose coverage is `gap` (SB-7502) is proposed once to the role's holder as a procedure draft by the `sop-steps` agent (SB-4003), citing the responsibility and the role's precedents for it (SB-7206). Nothing changes until the holder publishes it; a dismissed proposal isn't made again for 90 days.
*Laws:* LAW-14, LAW-29. *Acceptance:* the fixture role with one gap gets one draft. Publishing it moves the responsibility to draft coverage once its gate passes. A dismissed gap stays quiet for 90 days.

**SB-7803 Plans for early warnings.** `Legwork.DraftFromPlan` (SB-7702) also takes the early warnings on the plan on one page (SB-6906) that no open work item serves, and drafts a plan citing the warning for its owner, as for an off-track key result: run, edit or dismiss, quiet for 4 weeks after a dismissal.
*Laws:* LAW-14, LAW-26, LAW-38. *Acceptance:* the fixture plan with one served and one unserved warning drafts one plan. Nothing runs before its owner presses Run.

### S77.2 Watch, stop, prove

**SB-7804 Tell the owner when cost per item doubles.** When SB-7705's `DoubledRows` flags an agent, its owner gets one notice that month (notify kind `agent`, SB-4701) with the two months' cost per accepted item, items done, the model tier mix and the change to the agent's definition or grants in between, if any. The notice links the monthly review (SB-7706).
*Laws:* LAW-14, LAW-35. *Acceptance:* the fixture agent whose cost per accepted item doubles tells its owner once. A second business tick that month sends nothing.

**SB-7805 Stop opens an incident review.** **Stop this agent** (SB-7704) opens an incident-review draft (SB-4604's `review` kind) in the agent's space, owned by the person who stopped it: the act list with receipts, what was undone, what couldn't be undone with whom to tell, the agent's level changes and its last corrections. The note in the caller's queue links the draft.
*Laws:* LAW-05, LAW-41. *Acceptance:* stopping the fixture agent with 6 acts opens one draft listing all 6 with their receipts and the one not undoable.

**SB-7806 Hire to start, end to end.** A fixture procedure, `hire-to-start`, in `evals/fixtures/branch` with steps in People (`job-onboarding`), IT (`job-helpdesk`) and Finance (`job-accounts-payable`), each with its five gate cases (SB-7207), and a cell test that runs it end to end: each step as its role's person, each seeing only the cites they can open, one step with no working agent becoming an action item. This closes SB-7703's open acceptance.
*Laws:* LAW-31, LAW-37, LAW-38. *Acceptance:* the cell test runs the procedure through three departments. The Finance step's trace has no People cite. Removing IT's agent turns its step into an action item.

## W78 Agents that know the company (epic E79, SB-7901 to SB-7907)

The goal is that every agent is shown to know its job from the company's own knowledge before it starts, says what it relied on for every act, slows down when that knowledge goes stale, and helps the brain learn what it didn't know.

### S78.1 Ready for the job

**SB-7901 An induction pack from the brain.** When a hiring proposal is opened (SB-7504, SB-7801), code builds the role's **induction pack**: its responsibilities and coverage (SB-7502), the procedures they name, the rules that apply to it (SB-7201's `applies_to`), the department's precedents (SB-7206), the space's recorded decisions (`type: decision`), glossary terms (SB-2203) and the people it asks (its holder, the deciders, the stewards), each as a cite. Code marks a cite that is stale (past review), superseded or one the holder can't open (counted, not shown). The holder confirms the pack on the proposal; a pack with stale or missing procedures can't be confirmed. It's shown at `GET /v1/spaces/NAME/roles/ROLE/induction`, and the agent's prompt gets the pack's list of cites, not its text.
*Laws:* LAW-14, LAW-26, LAW-37. *Acceptance:* the fixture accounts-payable pack cites its two procedures, one rule, three precedents and a term. A procedure past review blocks confirmation until it is reviewed.

**SB-7902 A knowledge check before it starts.** From the confirmed pack, the small tier drafts ten questions, each with the cites a right answer must use (as SB-6306's `rq_` cases). The holder edits, removes or adds questions, then the check runs as the agent's person: an answer counts when it cites at least one of its expected sources and passes the citation check. The hiring checklist (SB-7504) adds **passes 8 of 10**. Probation (4 weeks) ends only if the check is passed again on the pack as it stands then, and the agent's accepted-unedited rate (SB-7705) is at least the space's median for agents; otherwise probation runs 2 weeks more, and the owner is told.
*Laws:* LAW-14, LAW-37. *Acceptance:* the fixture agent answering 7 of 10 can't be hired. One answering 9 is hired; at 4 weeks, a changed procedure makes it fail the retest and probation extends by 2 weeks.

**SB-7903 Every act cites what it relied on.** An agent's act (SB-7403) carries `relied_on`: the procedure step, rule, precedent or decision it acted from, filled by code from the run (the step running, the rule checked, the precedent used) and by the agent's draft (cites checked like an answer's). The receipt shows them, checked again as the reader when read (LAW-26); a cite the reader can't open is counted. An act with no such cite never runs within a grant, at any level, and waits for a tap with **Nothing to go on** shown. LAW-43 is proposed with a law test and a self-test that an act without cites slipping through a grant is caught.
*Laws:* LAW-14, LAW-26, LAW-39, LAW-43 (proposed). *Acceptance:* the fixture support head's tag act cites its procedure step and runs within its grant. The same act with no cite waits for a tap. A reader without access to the procedure sees "1 source you can't open".

### S78.2 Knowledge at work

**SB-7904 Stale sources slow an agent down.** Before an act or a procedure step, code checks what it relies on (SB-7903): a source past its `review_by` or review mark (SB-2705, SB-3603), superseded (SB-4505) or retired (SB-2801) drops that step or act to a draft for its person, whatever the grant says, and tells the source's owner once with the agent and step that wait on it. Reviewing, replacing or republishing the source restores the step at the next run. The control room shows each agent's steps held by stale sources.
*Laws:* LAW-26, LAW-39. *Acceptance:* the fixture procedure past its review date turns its agent step into a draft and tells its owner once. Marking it reviewed lets the next run act within its grant.

**SB-7905 One front door.** A request in the web app, Slack, Mattermost or Teams ("I need a laptop", "please pay this invoice") is matched by code first (each role's responsibility `triggers:`, SB-7502) and then by the small tier, across every space the asker may send requests to (SB-4104's `Space.Requests`). It becomes a work item for that role, with the asker as its requester; the asker sees the role and its space, never the agent's person (SB-7506). No match, or two equally good, asks the asker to choose from at most three roles; nothing matches sends it to the asker's own space's stewards. The request is the asker's data, and the item reads only what its role's person can open.
*Laws:* LAW-31, LAW-35, LAW-37. *Acceptance:* the fixture "pay invoice INV-17" reaches finance's accounts-payable role as a work item. A request two roles match asks the asker. A space the asker can't request from is never offered.

**SB-7906 Ask another department's agent.** A job agent, while working, may ask another department's head or job agent one read-only question (`Request.Consult`, SB-4501), as its own person (LAW-27): the answer has cites, is checked like any answer, and joins the item's trace. It is never an act, a handoff or delegation (LAW-38 unchanged), and the consulted agent can't consult further. At most 2 consults an item. Each department may turn consults off for its own agents (sb-space(5) `consult: false`).
*Laws:* LAW-27, LAW-37, LAW-38. *Acceptance:* the fixture accounts-payable agent asks the legal contract-intake agent about a vendor's payment terms and gets a cited answer. The legal agent's attempt to consult a third is refused. A third consult on one item is refused.

**SB-7907 What the agents learn, written down.** When a person answers an agent's question mid-run (SB-7205) or corrects its work (SB-7406), and the same question or correction comes up twice in 30 days in one space (by `Stewards.similar`, SB-3707), code drafts a note with the answer, citing both items, for the space's steward to publish (SB-1705's path, with `asked_by` and `edited_by`, SB-5204). Once published it's in the brain for people and agents alike, and the agent stops asking. Nothing is published by an agent.
*Laws:* LAW-14, LAW-28, LAW-29. *Acceptance:* the fixture question asked twice drafts one note. Publishing it makes the third run cite it instead of asking. An unpublished draft is never retrieved.

## W79 The company learns (epic E80, SB-8001 to SB-8007)

The goal is that the company's procedures, jobs and knowledge get better from the work its AI staff does, that agents keep working well as people come and go, and that the people in charge see where an agent would help next.

### S79.1 Better every month

**SB-8001 Procedures that get better.** Each month, code reads a procedure's runs (SB-7202): steps a person edited before accepting, skipped, overrode or added a step after, and steps whose `[check:]` failed. A step with at least 3 such runs in the month gets a change drafted by the `sop-steps` agent, citing those runs, for the procedure's owner. Publishing it reruns the procedure's gate (SB-7207); until the gate passes, the changed step runs as a draft.
*Laws:* LAW-14, LAW-29. *Acceptance:* the fixture procedure whose step 3 was edited in 4 runs gets one drafted change citing them. Publishing it holds step 3 at draft until its gate passes.

**SB-8002 One job, one lesson.** Corrections (SB-7406) from every seat of the same job agent, in any space, are counted together each month by kind (a rule block, a word removed, a step redone). A kind seen in at least 3 seats is proposed to the job's owner group (`group:TEMPLATE-jobs`, SB-7501) as a prompt line or eval case for the release bundle. The proposal shows counts per space and quotes text only from spaces its reader can open (LAW-35). Nothing changes until a release ships it.
*Laws:* LAW-06, LAW-35. *Acceptance:* the fixture `job-triage` corrected the same way in 3 spaces proposes one change to its owners. A reader who can open one of the spaces sees one quote and two counts.

**SB-8003 What the staff relies on.** A review-list section, `?section=relied`, ranks the documents in a space cited most in the agents' acts and steps over 30 days (SB-7903), with their owner, review date and the agents and procedures that use them. Those coming due in the next 14 days are marked first (SB-3105). The monthly business review (SB-6805) lists the top five across the company, with only what its reader can open.
*Laws:* LAW-14, LAW-35. *Acceptance:* the fixture space ranks its procedure first with two agents using it. One coming due in 10 days is marked.

### S79.2 People come and go

**SB-8004 Cover while you're away.** A role's holder may name a **delegate** for their agent's taps (another person who may open what they can for the role's space). When the holder's calendar (SB-4202 Google, SB-5905 Outlook) shows them out of office, their agent's waiting taps and new ones go to the delegate, who sees them as the holder's; grants stay as signed. With no delegate named, the agent drafts only until the holder is back. The delegate's taps are on the agent's signed record. The calendar adapters read the out-of-office event kind; a calendar that can't say keeps today's behaviour.
*Laws:* LAW-12, LAW-37, LAW-39. *Acceptance:* the fixture holder out of office has their agent's tap answered by the delegate. With no delegate, the agent drafts and its acts wait. The holder's return sends the next tap to them.

**SB-8005 A new holder's first week.** When a holder is named on a role, or replaced (SB-6701), the role's agent drafts a briefing for the new holder from the brain: the role's open items and waits, its procedures and coverage, its precedents and recent decisions, the people it works with, its grants (to be signed again by them) and the agent's own record for the role, with the last holder's handover brief if one exists (SB-1707). It reads only what the new holder can open. Grants signed by the last holder stop when they leave the role (LAW-12); the briefing lists them to sign again.
*Laws:* LAW-12, LAW-14, LAW-37. *Acceptance:* naming a new accounts-payable holder drafts a briefing citing the role's two procedures and 3 open items. The last holder's grants are listed as stopped.

### S79.3 Steering the staff

**SB-8006 Decisions that bind the staff.** A recorded decision (`type: decision`, SB-3702, or a decided proposal, SB-7002) may name `subjects:` (a customer, vendor, product, ticket label or document). Code matches an act's or draft's targets and cites against open decisions' subjects; a match shows the decision on the act and waits for a tap whatever the grant says, and a draft that touches the subject cites the decision. A decision superseded (SB-4505) stops binding.
*Laws:* LAW-14, LAW-39, LAW-43 (proposed). *Acceptance:* the fixture decision "no new terms for beta-freight until Q1" makes a CRM task on beta-freight wait for a tap with the decision shown. Superseding it lets the next act run within its grant.

**SB-8007 Where an agent would help next.** Each quarter, code ranks the roles without an agent, per space and across the company for operators: responsibilities with procedures that passed their gate (SB-7207), the holder's open and overdue items, waits, and the minutes procedures declare (`minutes:`). Each line shows its evidence and a **Propose the hire** button for the job agent whose responsibilities match (SB-7501). It's a section of the quarterly planning view (SB-4805) and `GET /v1/spaces/NAME/staffing`, computed by code (LAW-35).
*Laws:* LAW-14, LAW-35. *Acceptance:* the fixture space ranks its recruiting role first with two gated procedures and 6 overdue items. A role with no gated procedure isn't ranked.

## What we leave out

- **Agents publishing to the brain.** Notes and procedure changes are drafts a person publishes.
- **An agent with its own identity, or one that reads more than its person.** Unchanged.
- **Automatic reassignment.** A request with two matches asks; a queue that falls behind tells a person.
- **Learning from text across spaces a reader can't open.** Counts cross; quotes don't.
- **Changing a job agent's definition at runtime.** Lessons are proposals that ship in a release.
- **More write tools or vendors.** This round makes the staff better at the places it already acts.

## Decisions for the user

Waiting on the user. The tickets assume every recommended option.

1. **Scope and order.** *Recommended:* all three waves, all twenty tickets, in the order W77 (loose ends), W78, W79. *Other:* W78 first and fold the loose ends into W79; or W77 and W78 only.
2. **Hiring the heads (SB-7801).** *Recommended:* heads are hired like job agents; heads working today keep working for 30 days, stewards are told once, and an unhired head stops on day 31. *Other:* hire them from now with no grace period; or keep heads exempt from hiring.
3. **The knowledge check (SB-7902).** *Recommended:* ten questions drafted from the induction pack and edited by the holder, passed at 8 of 10 with the right cites before hiring and again to end probation, which also needs at least the space's median accepted-unedited rate; otherwise 2 more weeks. *Other:* before hiring only; or no check, the rehearsal is enough.
4. **Every act cites what it relied on (SB-7903, LAW-43).** *Recommended:* yes, and an act with no cite waits for a tap, whatever its grant. *Other:* show the cites on receipts but don't hold acts without them.
5. **Stale sources (SB-7904).** *Recommended:* a source past review, superseded or retired drops what relies on it to drafts until it is reviewed. *Other:* warn the owner only, and keep acting.
6. **The front door (SB-7905).** *Recommended:* one front door across every space the asker may send requests to, matched by code first and the small tier second, asking the asker when two roles match. *Other:* within the asker's own department only.
7. **Consulting another department (SB-7906).** *Recommended:* a job agent may ask another department's agent read-only questions as its own person, one level deep, at most 2 per item, and a department may turn this off. *Other:* job agents don't consult; only heads do.
8. **Cover while you're away (SB-8004).** *Recommended:* the holder names a delegate in advance; out of office comes from the calendar; with no delegate the agent drafts only. *Other:* the agent pauses while its holder is away.
9. **Decisions that bind (SB-8006).** *Recommended:* decisions may name `subjects:`, and an act touching one waits for a tap. *Other:* show the decision on the act but don't hold it.

## Still open from earlier waves

- **SB-7603 to SB-7606** need real HubSpot, Zendesk, Jira Service Management, Drive, SharePoint, Confluence, GitHub and GitLab accounts, and SB-7603 the ADR for HubSpot's write scopes.
- **SB-7405** vendor tools (Linear, Jira, chat, calendar) need real accounts; `sb prove` makes each one run.
- **SB-6501 to SB-6504** need real Box, Dropbox, GitLab and Zendesk accounts.
- **SB-5901** needs a real Microsoft 365 tenant, and **SB-6201** and **SB-6204** a real Atlassian site.
- **SB-1605** and **SB-2601** need a run on a real Linux VM.
- **SB-903** and **SB-908** need a real GCP project.
- **Mattermost (SB-2005, SB-2105, SB-2603)** has been tested against a fake server only.
- **LAW-23** stays red while E13 portfolio grants are parked (Q-01).

## Sources

- [Workday Agent System of Record](https://www.workday.com/en-gb/ai-platform/agent-system-of-record.html)
- [ServiceNow AI Agents](https://www.servicenow.com/products/ai-agents.html)
- [Glean Agents](https://www.glean.com/product/ai-agents)
- [Atlassian Rovo](https://www.atlassian.com/software/rovo)
- [Microsoft Copilot Studio: knowledge sources](https://learn.microsoft.com/en-us/microsoft-copilot-studio/knowledge-copilot-studio)
- [Celonis process mining](https://www.celonis.com/process-mining/)
