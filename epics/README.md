---
title: Plan
summary: Epics, waves, slices and tickets.
---

# Plan: epics and tickets

97 epics, 241 user stories and 698 tickets across 96 waves. W8 to W12 add department brains, and W13 hardens everything ([08-department-brains.md](../docs/08-department-brains.md)). The narrative, wave exit gates and slices are in the [PRD](../docs/03-prd.md#waves).

**How to pick up work:** take the lowest open wave and slice, check its dependencies are done, then follow the ticket's subtasks top to bottom. The first subtask is always the manual.

## Progress

| Wave | Done | In review | Open | Notes |
|---|---|---|---|---|
| W0 Manual and Laws | 10 | 6 | 0 | Left: human reviews (SB-004, SB-005, SB-014) and, for SB-011 to SB-013, two reviewers (models and mutations green locally and in CI, 2026-11-19) |
| W1 First Cell | 8 | 5 | 0 | Done: SB-101 to SB-103, SB-105 to SB-108, SB-114. In review: SB-104 (needs a cloud adapter), SB-109 to SB-112 (second reviewer for policy and audit) |
| W2 to W7 | 12 | 55 | 0 | W2 built (4 done, 7 in review); W3 S3.1 to S3.6: SB-301, SB-302, SB-304, SB-305 done; SB-303 (staging p95), SB-306 (audit chain), SB-307 (WCAG audit, connector links), SB-308 (real Slack workspace), SB-309 (tenant verify, staging model) SB-310 (weekly schedule) and SB-311 (the pilot itself, human) in review; W4 S4.1 to S4.3: SB-409 done; SB-401 to SB-408 and SB-410 to SB-412 in review (W4 built); W5 built: SB-501 to SB-510 in review; W6 S6.1 and S6.2: SB-603 done; SB-601, SB-602, SB-604 to SB-609 in review; S6.3b: SB-610 (HubSpot, real sandbox) in review; S6.3c: SB-611 (nightly schedule in a running cell) in review; S6.4a: SB-613 (the game day itself, human) in review; S6.4b: SB-612 (the external pen test, human) in review; **W6 built**; W7 S7.1a: SB-701 (security and tenant review, human) in review; S7.1b: SB-702 done; S7.1c: SB-703 (real GCP project) in review; S7.2a: SB-704 done; S7.2b: SB-705 (CLI and a cloud Target) in review; LAW-17 and LAW-18 hand-off tests green; S7.2c: SB-706 (verify on a deployed cell, monthly schedule) in review; S7.2d: SB-707 (a cell in a real tenant account) in review; S7.3a: SB-708 (detach on a running cell) in review; S7.3b: SB-709 (usage meter in a running cell) in review; S7.3c: SB-710 (the game day with a friendly tenant, human) in review; **W7 built** |
| W8 to W12 | 19 | 17 | 2 | Planned 2026-11-19 (ADR-0020, ADR-0021): department spaces and the GCP runtime. **W12 built.** Open: SB-903, SB-908 (a real GCP project) |
| W13 Hardening | 5 | 0 | 0 | Planned 2026-11-20 with the user (E14): review, fuzz, tidy, manual and code agree, coverage |
| W14 Cell Runtime | 8 | 1 | 0 | Planned 2026-11-20 with the user (E15): the cell's services, apply against a running cell, and a whole cell end to end |
| W15 Self-hosted Cell | 8 | 1 | 0 | Planned 2026-11-21 with the user (E16): a self-hosted cell in containers that mirror GCP, a folder connector, and four easy wins. **W15 built.** Open: SB-1605 (a run on a real VM) |
| W16 Team Knowledge | 10 | 0 | 0 | Planned 2026-11-22 with the user (E17): find, ask a person, capture, onboard, hand over, keep current, a local model ([09-team-knowledge.md](../docs/09-team-knowledge.md)). **W16 built**, SB-1710 run with real weights 2026-11-22 |
| W17 Easy to Run | 8 | 0 | 0 | Planned 2026-11-22 with the user (E18): doctor, host health, restore, offline upgrade, rollback, proxy, external Postgres, support bundle ([10-run-protect-close.md](../docs/10-run-protect-close.md)). **W17 built.** |
| W18 Protect the Data | 7 | 0 | 0 | Planned 2026-11-22 with the user (E19): sealed off-box copies, recovery kit, subject export, personal data flags, retention preview, sign out everywhere, retire |
| W19 Close the Loops | 5 | 0 | 0 | Planned 2026-11-22 with the user (E20): notes with barriers, handover UI, office documents, notes stay narrow, Mattermost |
| W20 Keep People in the Loop | 6 | 0 | 0 | Planned 2026-11-23 with the user (E21): stewards and askers notified, weekly digest, watched questions, Share in Mattermost, handover by name ([11-loop-own-fit.md](../docs/11-loop-own-fit.md)) |
| W21 Keep Knowledge Owned | 7 | 0 | 0 | Planned 2026-11-23 with the user (E22): orphaned documents, duplicates, glossary, citation evals, ask for access, spreadsheets, national IDs |
| W22 Fit the Site | 7 | 0 | 0 | Planned 2026-11-23 with the user (E23): en, de and fr, SIEM stream, S3 off-box copies, sources first, asks per minute, read-only tokens, email |
| W23 Easier to Ask | 6 | 0 | 0 | Planned 2026-11-23 with the user (E24): copy and print answers, keyboard first, search filters, recent questions, no dead ends ([12-ask-steward-operate.md](../docs/12-ask-steward-operate.md)) |
| W24 Easier to Steward | 7 | 0 | 0 | Planned 2026-11-23 with the user (E25): reviewed marks, claims, reply templates, tab counts, review CSV, pause, stewards' digest line |
| W25 Easier to Operate | 5 | 2 | 0 | Planned 2026-11-23 with the user (E26): email in the installer, send me a test, check the chat bot, check the config, doctor fixes, token expiry, notifications in health |
| W26 Fresh Answers | 6 | 0 | 0 | Planned 2026-11-23 with the user (E27): old-source warning, reviewed on the cite, report as outdated, sync lag notice, review-by dates, newer wins a tie ([13-fresh-tidy-focused.md](../docs/13-fresh-tidy-focused.md)) |
| W27 A Tidy Corpus | 7 | 0 | 0 | Planned 2026-11-23 with the user (E28): retire from answers, same name different text, never cited, notes whose sources moved, unused terms, owners' monthly note, freshness in the report |
| W28 A Focused Context | 7 | 0 | 0 | Planned 2026-11-23 with the user (E29): short conversations, a per-document cap, scope report, stale eval cases, index leftovers, prompt growth, stale start here |
| W29 Show the Evidence | 6 | 0 | 0 | Planned 2026-11-24 with the user (E30): show the passage, section on the cite, answers in the asker's language, ask about this document, one-source warning, open at the cited lines ([14-evidence-gaps-surprises.md](../docs/14-evidence-gaps-surprises.md)) |
| W30 Fill the Gaps | 7 | 0 | 0 | Planned 2026-11-24 with the user (E31): questions that found nothing, spaces with no steward, review several at once, feedback for stewards, coming due, owners mark their own, suggest a term |
| W31 Run Without Surprises | 7 | 0 | 0 | Planned 2026-11-24 with the user (E32): why a sync fails, refresh one document, health in Prometheus, audit by person and date, answer time, disk runway, notice to everyone |
| W32 Ask Better | 7 | 0 | 0 | Planned 2026-11-24 with the user (E33): see also, glossary where it's used, short or full answer, sources disagree, download the conversation, their other documents, suggested questions ([15-ask-capture-trust.md](../docs/15-ask-capture-trust.md)) |
| W33 Capture Knowledge | 7 | 0 | 0 | Planned 2026-11-24 with the user (E34): reply to note, spot a repeat, notes come due, nudge old questions, take over a document, your documents helped, terms the documents define |
| W34 Trust and Control | 6 | 0 | 0 | Planned 2026-11-24 with the user (E35): what the brain keeps about me, forget my questions, where I'm signed in, access review, month-end forecast, usage by space |
| W35 Trust Each Answer | 7 | 0 | 0 | Planned 2026-11-24 with the user (E36): verified answers, verified only, review every N days, unhelpful clears the mark, conflicts, report this answer, how sure the answer is ([16-trust-capture-reach.md](../docs/16-trust-capture-reach.md)) |
| W36 Capture Conversations | 7 | 0 | 0 | Planned 2026-11-24 with the user (E37): meeting transcripts, decisions, save a chat thread, question trends, write the missing document, ask the owner, already written? |
| W37 Work Where People Are | 6 | 0 | 0 | Planned 2026-11-24 with the user (E38): use the brain from other AI tools, ask about a file, every token in one place, adoption, daily brief, search from the address bar |
| W38 One Org, Many Levels | 7 | 0 | 0 | Planned 2026-11-24 with the user (E39): parent spaces, settings flow down, ask across a branch, escalate up the tree, roll-ups, who's who, LAW-24 ([17-org-agents-os.md](../docs/17-org-agents-os.md)) |
| W39 An Agent for Every Department | 7 | 0 | 0 | Planned 2026-11-24 with the user (E40): People, Legal, Sales, Support, Marketing, Operations, Design and Executive agents, every agent in one place, on a schedule, when something happens, the right department |
| W40 Run the Company | 6 | 0 | 0 | Planned 2026-11-24 with the user (E41): goals, status updates, policies to read, requests, department budgets, a home for each space |
| W41 Agents That Do the Legwork | 7 | 0 | 0 | Planned 2026-11-24 with the user (E42), W41 built: research reports, meeting prep, action items from meetings, incident brief, voice of the customer, draft the fix, goal check-ins ([18-legwork-inbox-govern.md](../docs/18-legwork-inbox-govern.md)) |
| W42 Work That Comes to You | 7 | 0 | 0 | Planned 2026-11-24 with the user (E43), W42 built: one inbox, my routines, memory I control, collections, what agents did as me, agents over MCP, numbers from tables ([18-legwork-inbox-govern.md](../docs/18-legwork-inbox-govern.md)) |
| W43 Govern Every Agent | 6 | 0 | 0 | Planned 2026-11-24 with the user (E44), W43 built: feedback becomes evals, agent owners and changes, agent lint in the gate, signed events out, model tiers, guardrail insights ([18-legwork-inbox-govern.md](../docs/18-legwork-inbox-govern.md)) |
| W44 Departments Work Together | 7 | 0 | 0 | Planned 2026-11-25 with the user (E45), built: ask each department, hand off to a department, the leader's week, waiting on another department, decisions that replace decisions, catch me up, department service levels ([19-departments-shape-account.md](../docs/19-departments-shape-account.md)) |
| W45 Agents You Can Shape | 6 | 0 | 0 | Planned 2026-11-25 with the user (E46), built: skills, ask for changes, shared routines, post-incident review, account brief, how this was made ([19-departments-shape-account.md](../docs/19-departments-shape-account.md)) |
| W46 Every Agent Accountable | 7 | 0 | 0 | Planned 2026-11-25 with the user (E47), built: agent value, pause from the message, agent spend caps, shadow runs, agent access review, marked as AI, an agent's record ([19-departments-shape-account.md](../docs/19-departments-shape-account.md)) |
| W47 Ways of Working | 7 | 0 | 0 | Planned 2026-11-25 with the user (E48), built: rhythms, a new joiner's first 90 days, project kickoff, project close-out, quarterly planning, reorg dry run, 1:1 prep ([20-rhythms-check-run.md](../docs/20-rhythms-check-run.md)) |
| W48 Agents That Check With You | 6 | 0 | 0 | Planned 2026-11-25 with the user (E49), built: ask before guessing, comments on a section, long research with checkpoints, scenarios before you approve, when a source changes, starter questions ([20-rhythms-check-run.md](../docs/20-rhythms-check-run.md)) |
| W49 Run AI Like a Business | 7 | 0 | 0 | Planned 2026-11-25 with the user (E50), built: AI command centre, routing policies, personal limits, agent goals, did it help?, the admin's week, inventory export ([20-rhythms-check-run.md](../docs/20-rhythms-check-run.md)) |
| W50 Guard What Goes In | 7 | 0 | 0 | Planned 2026-11-25 with the user (E51), built: suspect passages, nothing sensitive goes out, guardrail export, agent history, branch moderators, feature rollouts, pause from the notice ([21-guard-write-act.md](../docs/21-guard-write-act.md)) |
| W51 Write It Down Together | 7 | 0 | 0 | Planned 2026-11-25 with the user (E52), built: suggested edits to the source, edit a draft together, ask an agent in a comment, who made it, cite the page or slide, branch a conversation, `@` and `/` in the ask box ([21-guard-write-act.md](../docs/21-guard-write-act.md)) |
| W52 Agents That Act Carefully | 6 | 0 | 0 | Planned 2026-11-25 with the user (E53), built: start on a work event, try a trigger first, borrow access for one run, draft the next action, managed MCP access, meeting transcripts from Drive ([21-guard-write-act.md](../docs/21-guard-write-act.md)) |
| W53 Know Who Can See | 7 | 0 | 0 | Planned 2026-11-26 with the user (E54), built: shared too widely, hold until the owner confirms, sharing widened, who can see this, labels travel, how far each agent reaches, sensitive map ([22-see-steer-spend.md](../docs/22-see-steer-spend.md)) |
| W54 See and Steer the Context | 7 | 0 | 0 | Planned 2026-11-26 with the user (E55), built: context panel, keep or drop for this conversation, not for me, memory used, shown, memory over MCP, why not this document?, retrieval view for stewards ([22-see-steer-spend.md](../docs/22-see-steer-spend.md)) |
| W55 Keep Answering, Spend Less | 6 | 0 | 0 | Planned 2026-11-26 with the user (E56), built: fall back to a gated model, passages when the model is down, answered before, checked now, batch what can wait, cache the stable part, what it saved ([22-see-steer-spend.md](../docs/22-see-steer-spend.md)) |
| W56 Right Model, Right Place | 6 | 0 | 0 | Planned 2026-11-27 with the user (E57), built: collect batches later, OpenAI batches, people first when the provider is busy, think harder only when it helps, keep model calls in region, cache hits you can see ([23-place-carry-reach.md](../docs/23-place-carry-reach.md)) |
| W57 Carry the Conversation | 7 | 0 | 0 | Planned 2026-11-27 with the user (E58), built: follow up in the thread, continue on the web, your conversations on every device, share a conversation, where you left off, react to save, skills over MCP ([23-place-carry-reach.md](../docs/23-place-carry-reach.md)) |
| W58 Reach Microsoft 365 | 6 | 1 | 0 | Planned 2026-11-27 with the user (E59), built: SharePoint and OneDrive, Purview labels, Entra groups and people, ask in Teams, Outlook calendar for meeting prep, Teams meeting transcripts, start on a new email. In review: SB-5901 (a real tenant) ([23-place-carry-reach.md](../docs/23-place-carry-reach.md)) |
| W59 Proven for Real | 6 | 0 | 0 | Planned 2026-11-27 with the user (E60), built: prove it on the real thing, fakes refreshed from a real sandbox, check the Microsoft 365 setup, a big tenant's first sync, reactions and direct questions in Mattermost, the AI tools that reach the brain ([24-prove-read-reach.md](../docs/24-prove-read-reach.md)) |
| W60 Every Format, Every Language | 7 | 0 | 0 | Planned 2026-11-27 with the user (E61), built: read scans and images, recordings become transcripts, ask in one language, find another, a glossary in every language, translate a cited passage, Spanish, Italian and Dutch, usable by everyone ([24-prove-read-reach.md](../docs/24-prove-read-reach.md)) |
| W61 Reach Confluence and Jira | 5 | 2 | 0 | Planned 2026-11-27 with the user (E62), built: Confluence, Atlassian groups and people, check the Atlassian setup, Jira, Jira as work events, start on a service request, draft a Jira issue. In review: SB-6201, SB-6204 (a real site) ([24-prove-read-reach.md](../docs/24-prove-read-reach.md)) |
| W62 Sharper Answers | 7 | 0 | 0 | Planned 2026-11-28 with the user (E63), built: follow-ups that keep their subject, A reranker, Chunks that know where they sit, Keyword search in each language, Exact names and numbers, Test questions from your own documents, Compare before you turn it on ([25-sharper-faster-wider.md](../docs/25-sharper-faster-wider.md)) |
| W63 Faster to an Answer | 6 | 0 | 0 | Planned 2026-11-28 with the user (E64), built: see it working, Sources first, and Stop, Suggestions as you type, Instant document answers, On your phone, Where the time goes ([25-sharper-faster-wider.md](../docs/25-sharper-faster-wider.md)) |
| W64 Reach Support and Files | 3 | 4 | 0 | Planned 2026-11-28 with the user (E65), built: Box, Dropbox, GitLab, Zendesk Help Center and tickets, Start on a support ticket, The company's public sites, Check and prove the new sources. In review: SB-6501 to SB-6504 (a real account) ([25-sharper-faster-wider.md](../docs/25-sharper-faster-wider.md)) |
| W65 Run the Week | 7 | 0 | 0 | Planned 2026-11-28 with the user (E66), built: metrics, numbers from where they live, a scorecard per space, key results that move themselves, an issues list, the weekly team meeting, the meeting closes its own loop ([26-week-roles-dates.md](../docs/26-week-roles-dates.md)) |
| W66 Who Does What | 7 | 0 | 0 | Planned 2026-11-28 with the user (E67), built: roles and the accountability chart, ask a role, procedures you run, procedures on a schedule, a role changes hands, procedures that drift, empty seats ([26-week-roles-dates.md](../docs/26-week-roles-dates.md)) |
| W67 Dates, Risks and Reports | 6 | 0 | 0 | Planned 2026-11-28 with the user (E68), built: key dates from contracts, an obligations calendar, a vendor register, a risk register, the monthly business review, the update to everyone ([26-week-roles-dates.md](../docs/26-week-roles-dates.md)) |
| W68 Strategy You Can Trace | 7 | 0 | 0 | Planned 2026-11-29 with the user (E69), built: work to a role from anywhere, the meeting in a team's own words, the plan on one page, every goal traces up, numbers that explain themselves, early warnings, the yearly plan ([27-strategy-decide-prove.md](../docs/27-strategy-decide-prove.md)) |
| W69 Decide and Change | 7 | 0 | 0 | Planned 2026-11-29 with the user (E70), built: who decides what, proposals that end in a decision, decide by consent, decisions that come back, tell the people it affects, problem briefs and team agreements, the team health check ([27-strategy-decide-prove.md](../docs/27-strategy-decide-prove.md)) |
| W70 Prove It Runs | 6 | 0 | 0 | Planned 2026-11-29 with the user (E71), built: controls, evidence as you go, the evidence pack, is the system running?, ask the records, set up in an afternoon ([27-strategy-decide-prove.md](../docs/27-strategy-decide-prove.md)) |
| W71 Agents That Follow the Book | 7 | 0 | 0 | Planned 2026-11-29 with the user (E72), built: rules agents can't break, procedures an agent runs, a head for a role, work items, ask a person mid-run, how we did it last time, each procedure passes before an agent runs it ([28-book-orchestrate-act.md](../docs/28-book-orchestrate-act.md)) |
| W72 One Orchestrator, Every Department | 7 | 0 | 0 | Planned 2026-11-29 with the user (E73), built: the orchestrator, a head for every department, talk to it anywhere, heads hand work across, the operator's morning, the control room, rehearse before you hand over ([28-book-orchestrate-act.md](../docs/28-book-orchestrate-act.md)) |
| W73 Agents That Act | 5 | 1 | 0 | Planned 2026-11-29 with the user (E74), built: grants, autonomy you earn, a hold and an undo, a second pair of eyes, the first things agents may do, corrections that teach ([28-book-orchestrate-act.md](../docs/28-book-orchestrate-act.md)); SB-7405's vendor tools wait for real accounts |
| W74 An Agent for Every Job | 7 | 0 | 0 | Planned 2026-11-30 with the user (E75), built: The job catalogue, A job description it works from, Heads route to their team, Hire an agent, Cover an empty seat, The AI staff on the org chart, Workload ([29-jobs-reach-run.md](../docs/29-jobs-reach-run.md)) |
| W75 Act Wherever the Work Is | 3 | 4 | 0 | Planned 2026-11-30 with the user (E76), built: Acts in cells with barriers, Deciders sign, and the record shows it, Act in the CRM, Act in the support desk, Write documents as drafts, Act on the code host, Tools from your own MCP servers ([29-jobs-reach-run.md](../docs/29-jobs-reach-run.md)); SB-7603 to SB-7606 wait for real vendor accounts |
| W76 The Company Runs on Its Staff | 6 | 0 | 0 | Planned 2026-11-30 with the user (E77), built: Standing orders, From the plan to the work, Procedures across departments, Stop and undo everything an agent did, What the AI staff costs and saves, A review for every agent ([29-jobs-reach-run.md](../docs/29-jobs-reach-run.md)) |
| W77 Finish the Staff | 6 | 0 | 0 | Planned 2026-11-30 with the user (E78), built: Hire the heads, Undocumented duties proposed to their holder, Plans for early warnings, Tell the owner when cost per item doubles, Stop opens an incident review, Hire to start, end to end ([30-finish-know-learn.md](../docs/30-finish-know-learn.md)) |
| W78 Agents That Know the Company | 7 | 0 | 0 | Planned 2026-11-30 with the user (E79), built: An induction pack from the brain, A knowledge check before it starts, Every act cites what it relied on, Stale sources slow an agent down, One front door, Ask another department's agent, What the agents learn, written down ([30-finish-know-learn.md](../docs/30-finish-know-learn.md)) |
| W79 The Company Learns | 7 | 0 | 0 | Planned 2026-11-30 with the user (E80), built: Procedures that get better, One job, one lesson, What the staff relies on, Cover while you're away, A new holder's first week, Decisions that bind the staff, Where an agent would help next ([30-finish-know-learn.md](../docs/30-finish-know-learn.md)) |
| W80 Close the Loops | 7 | 0 | 0 | Planned 2026-11-30 with the user (E81), built: Hire and name a delegate from the web, Questions and changes drafted by a model, The front door everywhere, Where to hire, in quarterly planning, The briefing carries the handover, The tier mix in the cost notice, Holders publish their own duties ([31-close-prove-team.md](../docs/31-close-prove-team.md)) |
| W81 Proven, and What's Missing | 5 | 1 | 1 | Planned 2026-11-30 with the user (E82): Hire to start with hired agents, Out of office on a real calendar, Write tools proven on real vendors, The docs site kept current, What the staff had nothing to go on, Capture it before they leave, How ready each role is ([31-close-prove-team.md](../docs/31-close-prove-team.md)) |
| W82 The Staff Works as a Team | 6 | 0 | 0 | Planned 2026-11-30 with the user (E83), built: A stand-up for each department, Promised times for requests, Where work waits, A business case before a hire, Staff a new department, Staff a project ([31-close-prove-team.md](../docs/31-close-prove-team.md)) |
| W83 The Team on One Page | 7 | 0 | 0 | Planned 2026-12-02 with the user (E84), built: The team's day on screen, Growing the staff on screen, The team on the operator's morning, A promise on every request, Staff a department from its template, Where work waits, step by step, Cover and handover, finished ([32-team-customers-drills.md](../docs/32-team-customers-drills.md)) |
| W84 Keep Promises to Customers | 7 | 0 | 0 | Planned 2026-12-02 with the user (E85), built: Commitments found, Commitments kept, The account at a glance, Before a renewal, Cleared for customers, Replies only from what's cleared, What customers keep asking ([32-team-customers-drills.md](../docs/32-team-customers-drills.md)) |
| W85 Drill the Company | 6 | 0 | 0 | Planned 2026-12-02 with the user (E86), built: A drill, Drills from what went wrong, Who covers whom, Replay a change, Demand ahead, A drill rhythm and its scorecard ([32-team-customers-drills.md](../docs/32-team-customers-drills.md)) |
| W86 Serve Customers Directly | 7 | 0 | 0 | Planned 2026-12-02 with the user (E87), built: A help page that answers, A customer's own requests, A person one click away, Every customer language, Replies sent under a grant, Lose it on a slip, How customers are served ([33-customers-money-workforce.md](../docs/33-customers-money-workforce.md)) |
| W87 Run the Money | 6 | 1 | 0 | Planned 2026-12-02 with the user (E88), built: The ledger, read, Close the month, Every variance explained, Cash ahead, Ask to spend, Bills checked before they're approved, No agent moves money, and what each department costs ([33-customers-money-workforce.md](../docs/33-customers-money-workforce.md)) |
| W88 One Workforce | 6 | 0 | 0 | Planned 2026-12-02 with the user (E89), built: Joiners, movers and leavers, Time off moves cover, Knowledge that rests on one person, One workforce plan, Learn the role, Hire a person well ([33-customers-money-workforce.md](../docs/33-customers-money-workforce.md)) |
| W89 Make It Solid | 5 | 2 | 0 | Planned 2026-12-02 with the user (E90), built: No flaky tests, Fresh eyes on W71 to W88, Safe to crash, What W83 to W85 narrowed, finished, Write tools ready for real vendors, Fast at a company's size, The manual and the code agree again ([33-customers-money-workforce.md](../docs/33-customers-money-workforce.md)) |
| W90 Any Model, One Gateway | 7 | 0 | 0 | Planned 2026-12-02 with the user (E91), built: One list of providers, Keys from the environment, Ollama as a provider, Thinking models handled, Each tier its own provider, Fail over across providers, Check a model before you use it ([34-any-model-local.md](../docs/34-any-model-local.md)) |
| W91 Run It on Your Machine | 6 | 1 | 0 | Planned 2026-12-02 with the user (E92), built: One command on your machine, A doctor for the local stack, A company to try it on, The local runbook, run by CI, Fully offline, Change the web, see it, The same stack in containers ([34-any-model-local.md](../docs/34-any-model-local.md)) |
| W92 Choose and Watch Models | 6 | 0 | 0 | Planned 2026-12-02 with the user (E93), built: A model for each job, Compare models on your own questions, Where each model's data goes, Providers' health and spend, Rotate a key without a restart, The model settings screen ([34-any-model-local.md](../docs/34-any-model-local.md)) |
| W93 Learn It in Minutes | 1 | 0 | 6 | Planned 2026-12-03 with the user (E94), server side built (web views after the restyle): A first-run guide, Getting started, by role, What can I ask?, Empty states that teach, Help beside every screen, Ask Second Brain about itself, What's new ([35-learn-setup-sturdy.md](../docs/35-learn-setup-sturdy.md)) |
| W94 Set Up in an Afternoon | 3 | 0 | 4 | Planned 2026-12-03 with the user (E95), server and CLI built (console screens after the restyle): The setup checklist, Start from a company template, Try it before your data arrives, Connect a source, guided, Invite people and announce it, See who got going, Ready to go live ([35-learn-setup-sturdy.md](../docs/35-learn-setup-sturdy.md)) |
| W95 Hard to Break | 3 | 0 | 3 | Planned 2026-12-03 with the user (E96), server, CLI and the box built (the web parts after the restyle; the drill's audit chain and a managed cell's drill left): Check before you upgrade, Configuration that explains itself, Errors people can act on, A question asked every hour, A status page for members, Backups proven every week ([35-learn-setup-sturdy.md](../docs/35-learn-setup-sturdy.md)) |
| Parked | 0 | 0 | 4 | E13 portfolio grants (SB-1301 to SB-1304): Q-01 stays no (2026-11-20) |

Ticket files are now the source of truth; they're edited by hand, and the plan generator isn't re-run over them.

## Epic dependencies

```mermaid
flowchart LR
  E00["E00 Manual, Laws and Proofs"]
  E01["E01 Tenancy and Identity"]
  E02["E02 Policy Kernel"]
  E03["E03 Connectors and Ingestion"]
  E04["E04 Retrieval and Cited Answers"]
  E05["E05 Actions, Approvals, Audit and Kill Switches"]
  E06["E06 Evals, Release and Supply Chain"]
  E07["E07 Roll-out, Admin and Operations"]
  E08["E08 Factory and Hand-off"]
  E00 --> E01
  E00 --> E03
  E00 --> E04
  E00 --> E06
  E01 --> E02
  E01 --> E03
  E01 --> E04
  E01 --> E05
  E01 --> E06
  E01 --> E07
  E01 --> E08
  E02 --> E03
  E02 --> E04
  E02 --> E05
  E03 --> E04
  E03 --> E05
  E03 --> E07
  E04 --> E05
  E04 --> E06
  E04 --> E07
  E05 --> E07
  E05 --> E08
  E06 --> E07
  E06 --> E08
  E07 --> E08
  E09["E09 Cells on GCP"]
  E10["E10 Department Spaces"]
  E11["E11 Department Templates and Connectors"]
  E12["E12 Space Governance"]
  E13["E13 Portfolio Department Grants (parked)"]
  E14["E14 Hardening"]
  E15["E15 Cell Runtime"]
  E16["E16 Self-hosted Cell"]
  E17["E17 Team Knowledge"]
  E01 --> E09
  E08 --> E09
  E02 --> E10
  E04 --> E10
  E09 --> E10
  E03 --> E11
  E10 --> E11
  E05 --> E12
  E10 --> E12
  E10 --> E13
  E12 --> E13
  E12 --> E14
  E14 --> E15
  E15 --> E16
  E09 --> E15
  E16 --> E17
  E18["E18 Easy to Run"]
  E19["E19 Protect the Data"]
  E20["E20 Close the Loops"]
  E16 --> E18
  E18 --> E19
  E17 --> E20
  E21["E21 Keep People in the Loop"]
  E22["E22 Keep Knowledge Owned"]
  E23["E23 Fit the Site"]
  E20 --> E21
  E21 --> E22
  E19 --> E23
  E24["E24 Easier to Ask"]
  E25["E25 Easier to Steward"]
  E26["E26 Easier to Operate"]
  E23 --> E24
  E21 --> E25
  E23 --> E26
  E27["E27 Fresh Answers"]
  E28["E28 A Tidy Corpus"]
  E29["E29 A Focused Context"]
  E25 --> E27
  E25 --> E28
  E26 --> E29
  E30["E30 Show the Evidence"]
  E31["E31 Fill the Gaps"]
  E32["E32 Run Without Surprises"]
  E27 --> E30
  E28 --> E31
  E29 --> E32
  E33["E33 Ask Better"]
  E34["E34 Capture Knowledge"]
  E35["E35 Trust and Control"]
  E30 --> E33
  E31 --> E34
  E32 --> E35
  E36["E36 Trust Each Answer"]
  E37["E37 Capture Conversations"]
  E38["E38 Work Where People Are"]
  E33 --> E36
  E34 --> E37
  E35 --> E38
  E39["E39 One Org, Many Levels"]
  E40["E40 An Agent for Every Department"]
  E41["E41 Run the Company"]
  E36 --> E39
  E39 --> E40
  E40 --> E41
  E42["E42 Agents That Do the Legwork"]
  E43["E43 Work That Comes to You"]
  E44["E44 Govern Every Agent"]
  E41 --> E42
  E42 --> E43
  E43 --> E44
  E45["E45 Departments Work Together"]
  E46["E46 Agents You Can Shape"]
  E47["E47 Every Agent Accountable"]
  E44 --> E45
  E45 --> E46
  E46 --> E47
  E48["E48 Ways of Working"]
  E49["E49 Agents That Check With You"]
  E50["E50 Run AI Like a Business"]
  E47 --> E48
  E48 --> E49
  E49 --> E50
  E51["E51 Guard What Goes In"]
  E52["E52 Write It Down Together"]
  E53["E53 Agents That Act Carefully"]
  E50 --> E51
  E51 --> E52
  E52 --> E53
  E54["E54 Know Who Can See"]
  E55["E55 See and Steer the Context"]
  E56["E56 Keep Answering, Spend Less"]
  E53 --> E54
  E54 --> E55
  E55 --> E56
  E57["E57 Right Model, Right Place"]
  E58["E58 Carry the Conversation"]
  E59["E59 Reach Microsoft 365"]
  E56 --> E57
  E57 --> E58
  E58 --> E59
  E60["E60 Proven for Real"]
  E61["E61 Every Format, Every Language"]
  E62["E62 Reach Confluence and Jira"]
  E59 --> E60
  E60 --> E61
  E61 --> E62
  E63["E63 Sharper Answers"]
  E64["E64 Faster to an Answer"]
  E65["E65 Reach Support and Files"]
  E62 --> E63
  E63 --> E64
  E64 --> E65
  E66["E66 Run the Week"]
  E67["E67 Who Does What"]
  E68["E68 Dates, Risks and Reports"]
  E65 --> E66
  E66 --> E67
  E67 --> E68
  E69["E69 Strategy You Can Trace"]
  E70["E70 Decide and Change"]
  E71["E71 Prove It Runs"]
  E68 --> E69
  E69 --> E70
  E70 --> E71
  E72["E72 Agents That Follow the Book"]
  E73["E73 One Orchestrator, Every Department"]
  E74["E74 Agents That Act"]
  E71 --> E72
  E72 --> E73
  E73 --> E74
  E75["E75 An Agent for Every Job"]
  E76["E76 Act Wherever the Work Is"]
  E77["E77 The Company Runs on Its Staff"]
  E74 --> E75
  E75 --> E76
  E76 --> E77
  E78["E78 Finish the Staff"]
  E79["E79 Agents That Know the Company"]
  E80["E80 The Company Learns"]
  E77 --> E78
  E78 --> E79
  E79 --> E80
  E81["E81 Close the Loops"]
  E82["E82 Proven, and What's Missing"]
  E83["E83 The Staff Works as a Team"]
  E80 --> E81
  E81 --> E82
  E82 --> E83
  E84["E84 The Team on One Page"]
  E85["E85 Keep Promises to Customers"]
  E86["E86 Drill the Company"]
  E83 --> E84
  E84 --> E85
  E85 --> E86
  E87["E87 Serve Customers Directly"]
  E88["E88 Run the Money"]
  E89["E89 One Workforce"]
  E90["E90 Make It Solid"]
  E86 --> E87
  E87 --> E88
  E88 --> E89
  E89 --> E90
  E91["E91 Any Model, One Gateway"]
  E92["E92 Run It on Your Machine"]
  E93["E93 Choose and Watch Models"]
  E90 --> E91
  E91 --> E92
  E92 --> E93
  E94["E94 Learn It in Minutes"]
  E95["E95 Set Up in an Afternoon"]
  E96["E96 Hard to Break"]
  E93 --> E94
  E94 --> E95
  E95 --> E96
```

## Epics

| Epic | Goal | Waves | Tickets |
|---|---|---|---|
| [E00 Manual, Laws and Proofs](E00-foundations/README.md) | The spec, the laws and the first formal models exist before features, and CI enforces the process. | W0, W8 | 22 |
| [E01 Tenancy and Identity](E01-tenancy-identity/README.md) | One manifest and one command make an isolated cell; users sign in with their own SSO and see only their tenant. | W1 | 8 |
| [E02 Policy Kernel](E02-policy/README.md) | Every decision about who may see or do what goes through one small, analysable policy engine that treats unknown as deny. | W1 | 4 |
| [E03 Connectors and Ingestion](E03-connectors-ingestion/README.md) | Sources flow in read-only through a four-call contract, with ACLs, provenance and freshness, and ingested text is treated as untrusted data. | W2, W6 | 12 |
| [E04 Retrieval and Cited Answers](E04-retrieval-answers/README.md) | Users ask in plain language and get answers citing document versions they can open, or a clear `uncited` label. | W3 | 10 |
| [E05 Actions, Approvals, Audit and Kill Switches](E05-actions-approvals-audit/README.md) | Agents draft and propose; humans send and approve; every tool call is audited before it runs; anything can be switched off in seconds. | W4 | 12 |
| [E06 Evals, Release and Supply Chain](E06-evals-release/README.md) | No agent, prompt, policy or model change reaches a tenant without passing evals, and every running build is a signed build that passed the gate. | W0, W3, W5 | 12 |
| [E07 Roll-out, Admin and Operations](E07-rollout-ops/README.md) | A company onboards itself with one file and three commands, and operators can see and control every tenant. | W6 | 12 |
| [E08 Factory and Hand-off](E08-factory-handoff/README.md) | One factory produces and runs every tenant's Second Brain, and can hand custody of one to its company without a rebuild. | W1, W7 | 11 |
| [E09 Cells on GCP](E09-gcp-runtime/README.md) | A real cell runs on Google Cloud in its own project, with its schedules, metrics and verifier, and nothing in the core knows it's GCP. | W9 | 8 |
| [E10 Department Spaces](E10-department-spaces/README.md) | A company's brain holds all its knowledge, split into department spaces that can only narrow what each source allows. | W10 | 8 |
| [E11 Department Templates and Connectors](E11-department-templates/README.md) | Every common department starts from a template with its sources, labels, agents and evals, including code, HR and accounting systems. | W11 | 7 |
| [E12 Space Governance](E12-space-governance/README.md) | Department leads run their own spaces; barriers, segregation of duties, access reviews and reorgs work the way a real organisation needs. | W12 | 8 |
| [E13 Portfolio Department Grants](E13-portfolio-grants/README.md) | If the parent reads company data at all, it gets consented, aggregate-only, revocable grants on named spaces, never a superuser. **Parked: Q-01 stays no (2026-11-20).** | parked | 4 |
| [E14 Hardening](E14-hardening/README.md) | Before calling it feature complete: review, fuzz, tidy, reconcile the manual with the code, and close coverage gaps. | W13 | 5 |
| [E15 Cell Runtime](E15-cell-runtime/README.md) | Every part of a cell runs together as real services, from one configuration to a whole cell end to end. | W14 | 9 |
| [E16 Self-hosted Cell](E16-self-hosted-cell/README.md) | A whole cell on one machine the company owns, in containers that mirror GCP, plus four easy wins. | W15 | 9 |
| [E17 Team Knowledge](E17-team-knowledge/README.md) | Ten small features that let a team hand knowledge to each other and keep it current, on one sovereign machine. | W16 | 10 |
| [E18 Easy to Run](E18-easy-to-run/README.md) | IT runs, upgrades, restores and gets help for a cell with one command each, on one machine or two VMs. | W17 | 8 |
| [E19 Protect the Data](E19-protect-the-data/README.md) | Nothing readable leaves the box, the keys survive the box, and data-protection duties are met from the console. | W18 | 7 |
| [E20 Close the Loops](E20-close-the-loops/README.md) | W16's features work everywhere, and the brain reads Word files and answers in Mattermost. | W19 | 5 |
| [E21 Keep People in the Loop](E21-keep-people-in-the-loop/README.md) | People hear when a question, a reply or a source needs them, and nothing they hear says more than they could open. | W20 | 6 |
| [E22 Keep Knowledge Owned](E22-keep-knowledge-owned/README.md) | Documents keep an owner, copies cite once, the brain learns from wrong citations, and a hidden source can be asked for. | W21 | 7 |
| [E23 Fit the Site](E23-fit-the-site/README.md) | The UI in English, German and French, audit to the SIEM, off-box copies to S3, fair on small boxes, tokens and email. | W22 | 7 |
| [E24 Easier to Ask](E24-easier-to-ask/README.md) | An answer is easy to take away, and no screen leaves the asker without a next step. | W23 | 6 |
| [E25 Easier to Steward](E25-easier-to-steward/README.md) | A steward clears their list in minutes and doesn't repeat work, and nobody is pinged while they are away. | W24 | 7 |
| [E26 Easier to Operate](E26-easier-to-operate/README.md) | Whoever runs the box sets everything from one file, checks each channel first, and is told how to fix what is wrong. | W25 | 7 |
| [E27 Fresh Answers](E27-fresh-answers/README.md) | An asker can tell at a glance when an answer rests on old sources, and the brain prefers the newer of two equal ones. | W26 | 6 |
| [E28 A Tidy Corpus](E28-tidy-corpus/README.md) | Stewards and owners can see what has gone stale or unused, and take it out of answers without waiting on the source. | W27 | 7 |
| [E29 A Focused Context](E29-focused-context/README.md) | What the model reads stays short and on topic, and the operator can see when the index, the scopes, the eval cases or the prompts start to creep. | W28 | 7 |
| [E30 Show the Evidence](E30-show-the-evidence/README.md) | An asker can check an answer without leaving it, and the answer reads in their language. | W29 | 6 |
| [E31 Fill the Gaps](E31-fill-the-gaps/README.md) | Stewards see what people couldn't find, and the upkeep is spread across stewards and owners. | W30 | 7 |
| [E32 Run Without Surprises](E32-run-without-surprises/README.md) | The operator learns about trouble from the cell before users do, and can fix the small things in one command. | W31 | 7 |
| [E33 Ask Better](E33-ask-better/README.md) | An asker gets more out of each answer and knows what to ask. | W32 | 7 |
| [E34 Capture Knowledge](E34-capture-knowledge/README.md) | A good answer, once given, is kept for the next person, and every document keeps someone looking after it. | W33 | 7 |
| [E35 Trust and Control](E35-trust-and-control/README.md) | People can see and remove what the brain keeps about them, and admins see access and spending coming. | W34 | 6 |
| [E36 Trust Each Answer](E36-trust-each-answer/README.md) | An asker knows how far to trust an answer, and a steward can fix one that was wrong. | W35 | 7 |
| [E37 Capture Conversations](E37-capture-conversations/README.md) | What people decide in meetings and chat reaches the brain, after a steward's click. | W36 | 7 |
| [E38 Work Where People Are](E38-work-where-people-are/README.md) | The brain is in reach from wherever people work, and admins see how it's used. | W37 | 6 |
| [E39 One Org, Many Levels](E39-one-org-many-levels/README.md) | Spaces follow the company's shape (company, department, team), and access only narrows down the tree. | W38 | 7 |
| [E40 An Agent for Every Department](E40-agent-for-every-department/README.md) | Every department template has an agent worth asking, agents can run on a schedule or when something happens, and admins see every agent in one place. | W39 | 7 |
| [E41 Run the Company](E41-run-the-company/README.md) | The work around knowledge (goals, updates, policies, requests and budgets) lives where the knowledge is, without becoming a second project tool. | W40 | 6 |
| [E42 Agents That Do the Legwork](E42-agents-do-the-legwork/README.md) | Agents prepare, research and follow up for people, and every result is still a cited draft or a message to the person themselves. | W41 | 7 |
| [E43 Work That Comes to You](E43-work-comes-to-you/README.md) | Each person sees in one place what waits on them, has recurring questions answered for them, and keeps context for their work, all checked as them. | W42 | 7 |
| [E44 Govern Every Agent](E44-govern-every-agent/README.md) | Every agent has an owner, real feedback improves its evals, the gate catches a bad definition, and admins see the cost and the risk. | W43 | 6 |
| [E45 Departments Work Together](E45-departments-work-together/README.md) | A question or a piece of work that spans departments reaches the right ones, as the asker, and leaders see the week across their branch without assembling it. | W44 | 7 |
| [E46 Agents You Can Shape](E46-agents-you-can-shape/README.md) | Stewards and owners shape what agents produce, without building agents in the browser, and anyone can see how an answer or draft was made. | W45 | 6 |
| [E47 Every Agent Accountable](E47-every-agent-accountable/README.md) | Every agent's use is measured, any steward can stop it where it speaks, its cost is capped, its changes are tried before they ship, and its record can be handed to an auditor. | W46 | 7 |
| [E48 Ways of Working](E48-ways-of-working/README.md) | The company's recurring moments (a new joiner, a project, a quarter, a reorg, a 1:1) start the right drafts at the right time, without a steward remembering each step. | W47 | 7 |
| [E49 Agents That Check With You](E49-agents-check-with-you/README.md) | Agents ask before they guess, take comments where they belong, show a plan before a long run, and notice when their sources change. | W48 | 6 |
| [E50 Run AI Like a Business](E50-run-ai-like-a-business/README.md) | An admin sees what AI is used for and what it costs in one place, chooses how much model each task deserves, limits a person as well as an agent, gives agents targets, and learns whether a change actually helped. | W49 | 7 |
| [E51 Guard What Goes In](E51-guard-what-goes-in/README.md) | Nothing a source says can steer an agent or leak through it, a new feature reaches a pilot before everyone, and anyone can see how an agent changed. | W50 | 7 |
| [E52 Write It Down Together](E52-write-it-down-together/README.md) | What the brain learns flows back to the sources, drafts are written together, and every answer points to exactly where it came from. | W51 | 7 |
| [E53 Agents That Act Carefully](E53-agents-act-carefully/README.md) | Agents start on the work events that matter, can be tried before they're turned on, can borrow access for one run with a named lender, and draft the next action for a person to send. | W52 | 6 |
| [E54 Know Who Can See](E54-know-who-can-see/README.md) | A document shared too widely is noticed and held back before the brain spreads it, its label goes wherever its content goes, and everyone can see how far each agent reaches. | W53 | 7 |
| [E55 See and Steer the Context](E55-see-and-steer-context/README.md) | A person sees what each answer was built from, can change it, and can find out why something they expected wasn't used. | W54 | 7 |
| [E56 Keep Answering, Spend Less](E56-keep-answering-spend-less/README.md) | A provider failing doesn't stop the brain, and the same quality costs less. | W55 | 6 |
| [E57 Right Model, Right Place](E57-right-model-right-place/README.md) | Every call goes to the cheapest gated model that fits it, in the region the company allows, people come first when a provider is busy, and work that can wait is batched on every provider without holding a run open. | W56 | 6 |
| [E58 Carry the Conversation](E58-carry-the-conversation/README.md) | A conversation follows a person from a chat thread to the web, to their other devices and to a colleague, and work they left unfinished finds them again. | W57 | 7 |
| [E59 Reach Microsoft 365](E59-reach-microsoft-365/README.md) | A company on Microsoft 365 gets the same brain as one on Google Workspace: documents with their sensitivity labels, groups behind every check, Teams as a place to ask, and calendars, transcripts and shared mailboxes feeding the same agents. | W58 | 7 |
| [E60 Proven for Real](E60-proven-for-real/README.md) | What is built against fakes can be proven on a real system in one run, with evidence a reviewer can trust, and the parts that lag (Mattermost, big tenants, AI tools acting for people) catch up. | W59 | 6 |
| [E61 Every Format, Every Language](E61-every-format-every-language/README.md) | The brain reads what's in scans, images and recordings, finds an answer whatever language it's written in, and is usable by everyone, while text a model read is always marked as such. | W60 | 7 |
| [E62 Reach Confluence and Jira](E62-reach-confluence-and-jira/README.md) | A team on Confluence and Jira gets the same brain as one on Google Drive and Linear, read-only, with Atlassian's own permissions behind every check. | W61 | 7 |
| [E63 Sharper Answers](E63-sharper-answers/README.md) | The right passages reach the model more often, and the brain can show it does, on the company's own documents. | W62 | 7 |
| [E64 Faster to an Answer](E64-faster-to-an-answer/README.md) | Nobody stares at a blank box: something useful shows at once, the answer follows as soon as it is checked, and an operator knows which step is slow. | W63 | 6 |
| [E65 Reach Support and Files](E65-reach-support-and-files/README.md) | A company on Box or Dropbox, an engineering team on GitLab and a support team on Zendesk get the same brain as one on Google Drive and Linear, read-only, with each vendor's own permissions behind every check. | W64 | 7 |
| [E66 Run the Week](E66-run-the-week/README.md) | Every team starts its week from the same few numbers, a ranked list of what's wrong, and an agenda nobody had to write. | W65 | 7 |
| [E67 Who Does What](E67-who-does-what/README.md) | Everyone can see who owns each piece of work, send work to a role rather than a name, and run the company's procedures the same way every time. | W66 | 7 |
| [E68 Dates, Risks and Reports](E68-dates-risks-and-reports/README.md) | No renewal, filing or risk slips by unseen, and the leadership team gets one cited picture of the business each month. | W67 | 6 |
| [E69 Strategy You Can Trace](E69-strategy-you-can-trace/README.md) | Everyone can see the plan, every piece of work shows which part of it it serves, and every number says why it moved and where it's heading. | W68 | 7 |
| [E70 Decide and Change](E70-decide-and-change/README.md) | Everyone knows who decides, a proposal always ends in a decision by a named person, and the people a decision affects know about it. | W69 | 7 |
| [E71 Prove It Runs](E71-prove-it-runs/README.md) | The company can show an auditor its controls work without a scramble, a leader can see where the operating system has stopped running, and a new team gets it running in an afternoon. | W70 | 6 |
| [E72 Agents That Follow the Book](E72-agents-follow-the-book/README.md) | Every agent works from the company's own procedures, keeps its rules by code, stands in for a named person, and asks that person when it should. | W71 | 7 |
| [E73 One Orchestrator, Every Department](E73-one-orchestrator-every-department/README.md) | An operator gives an instruction in plain words and the heads of each department plan, do and report it, with every person who must step in asked and every step visible. | W72 | 7 |
| [E74 Agents That Act](E74-agents-that-act/README.md) | A head does the work, not only drafts it, within limits a named person signed, with time to stop it, a way to undo it and a record of every act. | W73 | 6 |
| [E75 An Agent for Every Job](E75-an-agent-for-every-job/README.md) | Every role in the company can have its own agent, put there by a named person's decision, working as the person it stands in for, visible on the chart with its work. | W74 | 7 |
| [E76 Act Wherever the Work Is](E76-act-wherever-the-work-is/README.md) | Agents can act in every cell and in the systems where each job's work happens, with every act placed, signed for, reversible where it can be and proved against a recording. | W75 | 7 |
| [E77 The Company Runs on Its Staff](E77-company-runs-on-its-staff/README.md) | Work starts from the company's plan, its rhythms and its procedures, not only from someone typing, and the people in charge can see, stop, cost and review their AI staff like any other. | W76 | 6 |
| [E78 Finish the Staff](E78-finish-the-staff/README.md) | Every loose end of W74 to W76 is tied: every agent hired, every gap proposed, every warning planned for, every doubled cost told, every stop reviewed, and a procedure across departments proved in a running cell. | W77 | 6 |
| [E79 Agents That Know the Company](E79-agents-know-the-company/README.md) | Every agent is shown to know its job from the company's own knowledge before it starts, says what it relied on for every act, slows down when that knowledge goes stale, and helps the brain learn what it didn't know. | W78 | 7 |
| [E80 The Company Learns](E80-the-company-learns/README.md) | The company's procedures, jobs and knowledge get better from the work its AI staff does, agents keep working well as people come and go, and the people in charge see where an agent would help next. | W79 | 7 |
| [E81 Close the Loops](E81-close-the-loops/README.md) | Every loose end of W77 to W79 is tied: hiring and cover done from the web, the drafts that matter written by a model and checked by code, the front door reachable from chat with nowhere to fall through, and every notice and briefing saying what it should. | W80 | 7 |
| [E82 Proven, and What's Missing](E82-proven-and-missing/README.md) | What was proved with stand-ins is proved for real, and the staff says what knowledge it's missing, before a holder leaves and role by role. | W81 | 7 |
| [E83 The Staff Works as a Team](E83-staff-works-as-team/README.md) | The AI staff works as a team people can run: a daily picture of each department, a promised time for every request, the places work waits, and whole departments and projects staffed with one decision and the evidence behind it. | W82 | 6 |
| [E84 The Team on One Page](E84-team-on-one-page/README.md) | The team W82 built is where people work: on their screens and the operator's morning, with a promise on every request, staffing from a template, waits by step, and cover and handover finished. | W83 | 7 |
| [E85 Keep Promises to Customers](E85-promises-to-customers/README.md) | The AI staff helps the company keep its word to its customers: it knows what was promised to each one, sees each account whole before a renewal, drafts customer words only from knowledge cleared for customers, and turns what customers keep asking into answers. | W84 | 7 |
| [E86 Drill the Company](E86-drill-the-company/README.md) | The company finds out where its AI staff breaks before it breaks: drills run bad weeks through the staff in a sealed copy, every big change is replayed over last month's work first, and each role's demand is forecast against its hands. | W85 | 6 |
| [E87 Serve Customers Directly](E87-serve-customers-directly/README.md) | Customers get answers straight from the company's cleared knowledge at any hour and in their language, see their own requests, reach a person in one click, and the support agent replies itself only under a signed grant it loses on a slip. | W86 | 7 |
| [E88 Run the Money](E88-run-the-money/README.md) | Finance work runs on the AI staff: the books closed on a checklist code checks, every variance explained with its evidence, cash forecast by arithmetic, spending asked for and decided in one place, bills checked before a person approves them, and no agent ever moving money. | W87 | 7 |
| [E89 One Workforce](E89-one-workforce/README.md) | People and the AI staff are one workforce: changes in the HR system move roles, cover and handovers without retyping, one plan shows every seat, no role's knowledge rests on one person unseen, and a new holder learns the role from the brain. | W88 | 6 |
| [E90 Make It Solid](E90-make-it-solid/README.md) | Before more features, the platform is solid again: no flaky test, the new surfaces reviewed and threat-modelled, every job safe to crash, the narrowings of recent waves finished, the write tools one command from real vendors, fast at a company's size, and the manual and coverage honest. | W89 | 7 |
| [E91 Any Model, One Gateway](E91-any-model/README.md) | Any model provider works behind the one gateway the cell already has by naming it, with keys from the environment or the vault, Ollama and thinking models handled, each tier from its own provider, failover across providers, and no model serving until it has passed this cell's gate. | W90 | 7 |
| [E92 Run It on Your Machine](E92-run-it-locally/README.md) | The whole system runs on one machine in one command, with a real model by default (Ollama with glm-5.2:cloud and nomic-embed-text), a company's worth of documents to ask about, a doctor for what goes wrong, a runbook that CI keeps true, and a fully offline mode. | W91 | 7 |
| [E93 Choose and Watch Models](E93-choose-watch-models/README.md) | An operator picks the right model for each job on the company's own evidence, sees where each model's data goes, watches every provider's health and spend, rotates keys without a restart, and changes models from one screen without typing a key into it. | W92 | 6 |
| [E94 Learn It in Minutes](E94-learn-it-fast/README.md) | A person who has never seen Second Brain asks a good question, checks a cite and saves an answer in their first five minutes, alone, and finds help for any screen without leaving it. | W93 | 7 |
| [E95 Set Up in an Afternoon](E95-set-up-in-an-afternoon/README.md) | A company's IT team goes from an empty manifest to a pilot asking real questions in one afternoon without the platform team, knows at every step what's done and what's next, has something to try before its data arrives, and knows with evidence when it's ready to go live. | W94 | 7 |
| [E96 Hard to Break](E96-hard-to-break/README.md) | An upgrade is checked before it starts, a configuration mistake explains itself, every error tells a person what to do, and the cell notices a broken answer path and an unrestorable backup before anyone else does. | W95 | 6 |

## All tickets by wave

### W0 Manual and Laws

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-001](E00-foundations/SB-001-repo-skeleton-and-toolchain.md) | S0.1 | E00 | Repo skeleton and toolchain | Done |
| [SB-002](E00-foundations/SB-002-manual-layout-man-page-template-and-docs.md) | S0.1 | E00 | Manual layout, man-page template and docs site in CI | Done |
| [SB-003](E00-foundations/SB-003-living-documents-bootstrap.md) | S0.1 | E00 | Living documents bootstrap | Done |
| [SB-004](E00-foundations/SB-004-first-drafts-sb-1-sb-tenant-1-sb-tenant-5.md) | S0.2 | E00 | First drafts: sb(1), sb-tenant(1), sb-tenant(5) | In review |
| [SB-005](E00-foundations/SB-005-first-drafts-sb-connector-3-sb-permissions-7.md) | S0.2 | E00 | First drafts: sb-connector(3), sb-permissions(7), sb-laws(7) | In review |
| [SB-006](E00-foundations/SB-006-api-conventions-and-the-error-registry.md) | S0.2 | E00 | API conventions and the error registry | Done |
| [SB-007](E00-foundations/SB-007-ci-rule-behaviour-change-needs-a-manual-diff.md) | S0.3 | E00 | CI rule: behaviour change needs a manual diff | Done |
| [SB-008](E00-foundations/SB-008-dependency-rule-enforced-in-ci.md) | S0.3 | E00 | Dependency rule enforced in CI | Done |
| [SB-009](E00-foundations/SB-009-link-check-diagram-check-and-manual-example.md) | S0.3 | E00 | Link check, diagram check and manual example extraction | Done |
| [SB-010](E00-foundations/SB-010-law-harness-and-law-01-to-law-05-as-failing.md) | S0.4 | E00 | Law harness and LAW-01 to LAW-05 as failing tests | Done |
| [SB-011](E00-foundations/SB-011-approvals-model-in-tla-checked-in-ci.md) | S0.4 | E00 | Approvals model in TLA+, checked in CI | In review |
| [SB-012](E00-foundations/SB-012-rollout-model-in-tla-checked-in-ci.md) | S0.4 | E00 | Rollout model in TLA+, checked in CI | In review |
| [SB-013](E00-foundations/SB-013-permissions-model-in-alloy-checked-in-ci.md) | S0.4 | E00 | Permissions model in Alloy, checked in CI | In review |
| [SB-014](E00-foundations/SB-014-threat-model-v0-and-adr-sign-off.md) | S0.4 | E00 | Threat model v0 and ADR sign-off | In review |
| [SB-015](E06-evals-release/SB-015-eval-harness-scaffold.md) | S0.4 | E06 | Eval harness scaffold | Done |
| [SB-016](E00-foundations/SB-016-smoke-and-regression-test-conventions.md) | S0.1 | E00 | Smoke and regression test conventions | Done |

### W1 First Cell

| Ticket | Slice | Epic | Title |
|---|---|---|---|
| [SB-101](E01-tenancy-identity/SB-101-manifest-schema-parser-and-sb-tenant-check.md) | S1.1 | E01 | Manifest schema, parser and `sb tenant check` |
| [SB-102](E01-tenancy-identity/SB-102-sb-tenant-apply-plan-dry-run.md) | S1.1 | E01 | `sb tenant apply --plan` dry run |
| [SB-103](E01-tenancy-identity/SB-103-cell-template-infrastructure-as-code.md) | S1.2 | E01 | Cell template (infrastructure as code) |
| [SB-104](E01-tenancy-identity/SB-104-sb-tenant-apply-idempotent-cell-creation.md) | S1.2 | E01 | `sb tenant apply` idempotent cell creation |
| [SB-105](E01-tenancy-identity/SB-105-control-plane-tenant-registry-and-cell.md) | S1.2 | E01 | Control-plane tenant registry and cell routing |
| [SB-106](E01-tenancy-identity/SB-106-oidc-sign-in-per-tenant.md) | S1.3 | E01 | OIDC sign-in per tenant |
| [SB-107](E01-tenancy-identity/SB-107-scim-provisioning-and-fast-deprovisioning.md) | S1.3 | E01 | SCIM provisioning and fast deprovisioning |
| [SB-108](E01-tenancy-identity/SB-108-tenant-scoped-request-context.md) | S1.3 | E01 | Tenant-scoped request context |
| [SB-109](E02-policy/SB-109-policy-engine-v0-authorise-returns-allow.md) | S1.4 | E02 | Policy engine v0: `authorise` returns allow, deny or unknown |
| [SB-110](E02-policy/SB-110-cedar-schema-and-base-policies.md) | S1.4 | E02 | Cedar schema and base policies |
| [SB-111](E02-policy/SB-111-policy-decisions-are-audited.md) | S1.4 | E02 | Policy decisions are audited |
| [SB-112](E02-policy/SB-112-policy-analysis-in-ci.md) | S1.4 | E02 | Policy analysis in CI |
| [SB-114](E08-factory-handoff/SB-114-factory-seams-custody-record-placement-port.md) | S1.2 | E08 | Factory seams: custody record, placement port, key hierarchy |

### W2 Ingestion

| Ticket | Slice | Epic | Title |
|---|---|---|---|
| [SB-201](E03-connectors-ingestion/SB-201-connector-contract-sdk-and-contract-kit.md) | S2.1 | E03 | Connector contract, SDK and contract kit |
| [SB-202](E03-connectors-ingestion/SB-202-fault-injecting-mock-connector.md) | S2.1 | E03 | Fault-injecting mock connector |
| [SB-203](E03-connectors-ingestion/SB-203-docs-connector-first-vendor-read-only.md) | S2.2 | E03 | Docs connector (first vendor, read-only) |
| [SB-204](E03-connectors-ingestion/SB-204-chat-connector-read-only.md) | S2.2 | E03 | Chat connector (read-only) |
| [SB-205](E03-connectors-ingestion/SB-205-connector-credentials-via-vault-references.md) | S2.2 | E03 | Connector credentials via vault references |
| [SB-206](E03-connectors-ingestion/SB-206-ingest-pipeline-chunk-embed-tag-provenance.md) | S2.3 | E03 | Ingest pipeline: chunk, embed, tag provenance |
| [SB-207](E03-connectors-ingestion/SB-207-ingest-sanitiser-and-injection-flags.md) | S2.3 | E03 | Ingest sanitiser and injection flags |
| [SB-208](E03-connectors-ingestion/SB-208-incremental-sync-via-changes-with-freshness.md) | S2.3 | E03 | Incremental sync via `changes` with freshness SLA |
| [SB-209](E03-connectors-ingestion/SB-209-deletion-and-acl-change-propagation.md) | S2.3 | E03 | Deletion and ACL-change propagation |
| [SB-210](E03-connectors-ingestion/SB-210-index-rebuild-from-sources.md) | S2.3 | E03 | Index rebuild from sources |
| [SB-211](E03-connectors-ingestion/SB-211-tickets-connector-read-only.md) | S2.4 | E03 | Tickets connector (read-only) |

### W3 Cited Answers

| Ticket | Slice | Epic | Title |
|---|---|---|---|
| [SB-301](E04-retrieval-answers/SB-301-tenant-scoped-hybrid-retrieval-with-acl.md) | S3.1 | E04 | Tenant-scoped hybrid retrieval with ACL prefilter |
| [SB-302](E04-retrieval-answers/SB-302-live-authorisation-of-every-chunk-before.md) | S3.1 | E04 | Live authorisation of every chunk before context |
| [SB-303](E04-retrieval-answers/SB-303-batched-acl-checks-and-latency-budget.md) | S3.1 | E04 | Batched ACL checks and latency budget |
| [SB-304](E04-retrieval-answers/SB-304-answer-composer-with-doc-version-citations.md) | S3.2 | E04 | Answer composer with `doc@version` citations and `uncited` in code |
| [SB-305](E04-retrieval-answers/SB-305-model-gateway-adapter.md) | S3.2 | E04 | Model gateway adapter |
| [SB-306](E04-retrieval-answers/SB-306-ask-agent-and-post-v1-ask.md) | S3.2 | E04 | `ask` agent and `POST /v1/ask` |
| [SB-307](E04-retrieval-answers/SB-307-web-chat-ui.md) | S3.2 | E04 | Web chat UI |
| [SB-308](E04-retrieval-answers/SB-308-chat-app-entry-point.md) | S3.2 | E04 | Chat-app entry point |
| [SB-309](E06-evals-release/SB-309-citation-faithfulness-eval-set-per-tenant.md) | S3.3 | E06 | Citation-faithfulness eval set per tenant |
| [SB-310](E04-retrieval-answers/SB-310-feedback-capture.md) | S3.3 | E04 | Feedback capture |
| [SB-311](E04-retrieval-answers/SB-311-pilot-with-20-users-in-the-internal-tenant.md) | S3.3 | E04 | Pilot with 20 users in the internal tenant |

### W4 Safe Actions

| Ticket | Slice | Epic | Title |
|---|---|---|---|
| [SB-401](E05-actions-approvals-audit/SB-401-append-only-hash-chained-audit-log-written.md) | S4.1 | E05 | Append-only, hash-chained audit log written before execution |
| [SB-402](E05-actions-approvals-audit/SB-402-sb-audit-verify-tail-and-export.md) | S4.1 | E05 | `sb audit` verify, tail and export |
| [SB-403](E05-actions-approvals-audit/SB-403-kill-switches-per-agent-connector-and-tenant.md) | S4.1 | E05 | Kill switches per agent, connector and tenant |
| [SB-404](E05-actions-approvals-audit/SB-404-kill-drill-every-release.md) | S4.1 | E05 | Kill drill every release |
| [SB-405](E05-actions-approvals-audit/SB-405-tool-bus-policy-audit-then-execute.md) | S4.2 | E05 | Tool bus: policy, audit, then execute |
| [SB-406](E05-actions-approvals-audit/SB-406-approval-flow-with-ids-bound-to-content.md) | S4.2 | E05 | Approval flow with ids bound to content hashes |
| [SB-407](E05-actions-approvals-audit/SB-407-approver-view.md) | S4.2 | E05 | Approver view |
| [SB-408](E05-actions-approvals-audit/SB-408-action-executor-with-receipts.md) | S4.3 | E05 | Action executor with receipts |
| [SB-409](E05-actions-approvals-audit/SB-409-draft-reply-agent-where-a-human-always-sends.md) | S4.3 | E05 | `draft-reply` agent where a human always sends |
| [SB-410](E05-actions-approvals-audit/SB-410-first-approval-gated-workflow-template.md) | S4.3 | E05 | First approval-gated workflow template |
| [SB-411](E05-actions-approvals-audit/SB-411-secret-hygiene-canaries-and-scanner.md) | S4.4 | E05 | Secret hygiene: canaries and scanner |
| [SB-412](E05-actions-approvals-audit/SB-412-audit-and-approval-backups-3-2-1-and-restore.md) | S4.4 | E05 | Audit and approval backups (3-2-1) and restore drill |

### W5 Gated Releases

| Ticket | Slice | Epic | Title |
|---|---|---|---|
| [SB-501](E06-evals-release/SB-501-eval-runner-and-suites.md) | S5.1 | E06 | Eval runner and suites |
| [SB-502](E06-evals-release/SB-502-eval-gate-blocks-regressions.md) | S5.1 | E06 | Eval gate blocks regressions |
| [SB-503](E06-evals-release/SB-503-release-bundle-pins-prompts-tools-policies.md) | S5.1 | E06 | Release bundle pins prompts, tools, policies and model |
| [SB-504](E06-evals-release/SB-504-reproducible-builds-sbom-and-signing.md) | S5.2 | E06 | Reproducible builds, SBOM and signing |
| [SB-505](E06-evals-release/SB-505-lockfile-regeneration-and-cve-rebuild-path.md) | S5.2 | E06 | Lockfile regeneration and CVE rebuild path |
| [SB-506](E06-evals-release/SB-506-deploy-time-signature-verification.md) | S5.2 | E06 | Deploy-time signature verification |
| [SB-507](E06-evals-release/SB-507-release-controller-with-channels-and-rings.md) | S5.3 | E06 | Release controller with channels and rings |
| [SB-508](E06-evals-release/SB-508-one-step-rollback.md) | S5.3 | E06 | One-step rollback |
| [SB-509](E06-evals-release/SB-509-running-build-attestation-per-cell.md) | S5.3 | E06 | Running-build attestation per cell |
| [SB-510](E06-evals-release/SB-510-manifest-drift-detection.md) | S5.3 | E06 | Manifest drift detection |

### W6 Portfolio Roll-out

| Ticket | Slice | Epic | Title |
|---|---|---|---|
| [SB-601](E07-rollout-ops/SB-601-sb-tenant-verify-on-real-data.md) | S6.1 | E07 | `sb tenant verify` on real data |
| [SB-602](E07-rollout-ops/SB-602-admin-console-where-every-action-is-a.md) | S6.1 | E07 | Admin console where every action is a manifest diff |
| [SB-603](E07-rollout-ops/SB-603-roles-in-the-console.md) | S6.1 | E07 | Roles in the console |
| [SB-604](E07-rollout-ops/SB-604-sb-onboarding-7-day-0-to-90-runbook.md) | S6.2 | E07 | `sb-onboarding(7)` day 0 to 90 runbook |
| [SB-605](E07-rollout-ops/SB-605-friendly-tenant-onboarding-unaided.md) | S6.2 | E07 | Friendly-tenant onboarding, unaided |
| [SB-606](E07-rollout-ops/SB-606-weekly-leadership-report.md) | S6.2 | E07 | Weekly leadership report |
| [SB-607](E07-rollout-ops/SB-607-per-tenant-observability.md) | S6.3 | E07 | Per-tenant observability |
| [SB-608](E07-rollout-ops/SB-608-sev-1-alert-for-every-law-violation.md) | S6.3 | E07 | Sev-1 alert for every law violation |
| [SB-609](E07-rollout-ops/SB-609-cost-controls.md) | S6.3 | E07 | Cost controls |
| [SB-610](E03-connectors-ingestion/SB-610-crm-connector-read-only.md) | S6.3 | E03 | CRM connector (read-only) |
| [SB-611](E07-rollout-ops/SB-611-retention-and-deletion.md) | S6.3 | E07 | Retention and deletion |
| [SB-612](E07-rollout-ops/SB-612-external-penetration-test-and-threat-model.md) | S6.4 | E07 | External penetration test and threat model refresh |
| [SB-613](E07-rollout-ops/SB-613-disaster-recovery-game-day.md) | S6.4 | E07 | Disaster-recovery game day |

### W7 Factory Hand-off

| Ticket | Slice | Epic | Title |
|---|---|---|---|
| [SB-701](E08-factory-handoff/SB-701-final-sb-factory-7-and-the-hand-off-runbook.md) | S7.1 | E08 | Final `sb-factory(7)` and the hand-off runbook |
| [SB-702](E08-factory-handoff/SB-702-factory-roles-and-policies.md) | S7.1 | E08 | Factory roles and policies |
| [SB-703](E08-factory-handoff/SB-703-placement-adapter-for-tenant-owned-cloud.md) | S7.1 | E08 | Placement adapter for tenant-owned cloud accounts |
| [SB-704](E08-factory-handoff/SB-704-root-key-re-wrap-and-key-custody-transfer.md) | S7.2 | E08 | Root-key re-wrap and key custody transfer |
| [SB-705](E08-factory-handoff/SB-705-hand-off-workflow-with-dual-approval.md) | S7.2 | E08 | Hand-off workflow with dual approval |
| [SB-706](E08-factory-handoff/SB-706-access-path-enumeration-and-law-17-check.md) | S7.2 | E08 | Access-path enumeration and LAW-17 check |
| [SB-707](E08-factory-handoff/SB-707-releases-after-hand-off.md) | S7.2 | E08 | Releases after hand-off |
| [SB-708](E08-factory-handoff/SB-708-detach-and-export-package.md) | S7.3 | E08 | Detach and export package |
| [SB-709](E08-factory-handoff/SB-709-billing-and-model-provider-hand-off.md) | S7.3 | E08 | Billing and model-provider hand-off |
| [SB-710](E08-factory-handoff/SB-710-hand-off-game-day-with-a-friendly-tenant.md) | S7.3 | E08 | Hand-off game day with a friendly tenant |

### W8 Space Manual and Laws

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-801](E00-foundations/SB-801-sb-spaces-7-and-sb-space-5-first-drafts.md) | S8.1 | E00 | First drafts: `sb-spaces(7)` and `sb-space(5)` | Done |
| [SB-802](E00-foundations/SB-802-permissions-and-policy-pages-for-spaces.md) | S8.1 | E00 | `sb-permissions(7)` and `sb-policy(5)` for spaces, labels and barriers | Done |
| [SB-803](E00-foundations/SB-803-department-catalogue-sb-departments-7.md) | S8.1 | E00 | Department catalogue: `sb-departments(7)` | Done |
| [SB-804](E00-foundations/SB-804-law-19-to-law-23-as-failing-tests.md) | S8.2 | E00 | LAW-19 to LAW-23 as failing tests | Done |
| [SB-805](E00-foundations/SB-805-spaces-model-in-alloy-checked-in-ci.md) | S8.2 | E00 | Spaces model in Alloy, checked in CI | Done |
| [SB-806](E00-foundations/SB-806-threat-model-v1-for-spaces-and-adr-sign-off.md) | S8.2 | E00 | Threat model v1 for spaces and ADR-0020, ADR-0021 sign-off | In review |
| [SB-807](E00-foundations/SB-807-space-leak-eval-scaffold.md) | S8.2 | E00 | Space leak eval scaffold | Done |

### W9 Cells on GCP

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-901](E09-gcp-runtime/SB-901-cloud-run-services-per-cell.md) | S9.1 | E09 | Cloud Run services and jobs per cell | In review |
| [SB-902](E09-gcp-runtime/SB-902-private-cloud-sql-with-cmek-and-a-perimeter.md) | S9.1 | E09 | Private Cloud SQL with CMEK and a VPC Service Controls perimeter | In review |
| [SB-903](E09-gcp-runtime/SB-903-sb-tenant-apply-in-a-real-gcp-project.md) | S9.1 | E09 | `sb tenant apply` in a real GCP project in under 30 minutes | Open |
| [SB-904](E09-gcp-runtime/SB-904-schedules-in-the-cell.md) | S9.2 | E09 | Every schedule running in the cell | In review |
| [SB-905](E09-gcp-runtime/SB-905-metrics-and-the-verifier-endpoint.md) | S9.2 | E09 | `/metrics` and the verifier endpoint | In review |
| [SB-906](E09-gcp-runtime/SB-906-firebase-hosting-for-the-web-ui.md) | S9.3 | E09 | Firebase Hosting for the web UI | In review |
| [SB-907](E09-gcp-runtime/SB-907-identity-platform-adapter-for-companies-without-an-idp.md) | S9.3 | E09 | Identity Platform adapter for companies without an OIDC IdP | In review |
| [SB-908](E09-gcp-runtime/SB-908-staging-cell-closes-the-real-cloud-items.md) | S9.4 | E09 | A staging cell closes the W1 to W7 items waiting for a real cloud | Open |

### W10 Spaces in a Cell

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-1001](E10-department-spaces/SB-1001-spaces-in-the-manifest-and-sb-tenant-check.md) | S10.1 | E10 | Spaces in the manifest and `sb tenant check` | Done |
| [SB-1002](E10-department-spaces/SB-1002-space-registry-and-space-scoped-request-context.md) | S10.1 | E10 | Space registry and space-scoped request context | Done |
| [SB-1003](E10-department-spaces/SB-1003-per-space-data-keys.md) | S10.1 | E10 | Per-space data keys wrapped by the cell root | In review |
| [SB-1004](E10-department-spaces/SB-1004-cedar-schema-v2-spaces-labels-narrowing.md) | S10.2 | E10 | Cedar schema v2: spaces and labels, narrowing only | Done |
| [SB-1005](E10-department-spaces/SB-1005-ingest-routes-and-labels-every-document.md) | S10.2 | E10 | Ingest routes and labels every document | In review |
| [SB-1006](E10-department-spaces/SB-1006-ask-in-a-space-or-company-wide.md) | S10.3 | E10 | Ask in a space or company-wide | Done |
| [SB-1007](E10-department-spaces/SB-1007-spaces-in-the-web-ui-and-chat-app.md) | S10.3 | E10 | Spaces in the web UI and the chat app | In review |
| [SB-1008](E10-department-spaces/SB-1008-audit-and-kill-switch-per-space.md) | S10.3 | E10 | Audit and kill switch per space | Done |

### W11 Department Templates

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-1101](E11-department-templates/SB-1101-template-catalogue-as-data-and-sb-space-init.md) | S11.1 | E11 | Template catalogue as data and `sb space init` | Done |
| [SB-1102](E11-department-templates/SB-1102-department-agents.md) | S11.1 | E11 | Department agents | Done |
| [SB-1103](E11-department-templates/SB-1103-code-connector-read-only.md) | S11.2 | E11 | Code connector (read-only) | In review |
| [SB-1104](E11-department-templates/SB-1104-hris-connector-read-only.md) | S11.3 | E11 | HRIS connector (read-only, restricted) | In review |
| [SB-1105](E11-department-templates/SB-1105-accounting-connector-read-only.md) | S11.3 | E11 | Accounting connector (read-only, restricted) | In review |
| [SB-1106](E11-department-templates/SB-1106-field-level-allow-lists-for-restricted-sources.md) | S11.3 | E11 | Field-level allow-lists for restricted sources | Done |
| [SB-1107](E11-department-templates/SB-1107-per-template-eval-suites-in-the-gate.md) | S11.4 | E11 | Per-template eval suites in the gate | In review |

### W12 Space Governance

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-1201](E12-space-governance/SB-1201-stewards-and-delegated-space-changes.md) | S12.1 | E12 | Stewards and delegated space changes | In review |
| [SB-1202](E12-space-governance/SB-1202-quarterly-access-reviews.md) | S12.1 | E12 | Quarterly access reviews | In review |
| [SB-1203](E12-space-governance/SB-1203-information-barriers.md) | S12.2 | E12 | Information barriers | Done |
| [SB-1204](E12-space-governance/SB-1204-segregation-of-duties.md) | S12.2 | E12 | Segregation of duties for workflows | Done |
| [SB-1205](E12-space-governance/SB-1205-scim-attributes-and-five-minute-moves.md) | S12.3 | E12 | SCIM attributes and five-minute moves | Done |
| [SB-1206](E12-space-governance/SB-1206-reorg-preview.md) | S12.3 | E12 | Reorg preview: who gains and loses before it happens | Done |
| [SB-1207](E12-space-governance/SB-1207-legal-hold-per-space.md) | S12.4 | E12 | Legal hold per space | Done |
| [SB-1208](E12-space-governance/SB-1208-cross-space-red-team-and-game-day.md) | S12.4 | E12 | Cross-space red team and game day | In review |

### Parked: Portfolio Department Grants (Q-01 stays no)

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-1301](E13-portfolio-grants/SB-1301-space-grant-model-and-consent.md) | S13.1 | E13 | Space grant model and consent | Open |
| [SB-1302](E13-portfolio-grants/SB-1302-aggregate-only-grant-delivery.md) | S13.1 | E13 | Aggregate-only grant delivery | Open |
| [SB-1303](E13-portfolio-grants/SB-1303-grant-revocation-and-expiry.md) | S13.1 | E13 | Grant revocation and expiry | Open |
| [SB-1304](E13-portfolio-grants/SB-1304-finance-roll-up-pilot.md) | S13.2 | E13 | Finance roll-up pilot with friendly tenants | Open |

### W13 Hardening

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-1401](E14-hardening/SB-1401-fresh-eyes-review.md) | S13.1 | E14 | Fresh-eyes review of W8 to W12 | Done |
| [SB-1402](E14-hardening/SB-1402-fuzzing-and-races.md) | S13.2 | E14 | Fuzz the parsers and run every test under the race detector | Done |
| [SB-1403](E14-hardening/SB-1403-clean-and-concise.md) | S13.3 | E14 | Clean and concise: stricter lint and tidier big files | Done |
| [SB-1404](E14-hardening/SB-1404-manual-matches-code.md) | S13.4 | E14 | The manual and the code agree | Done |
| [SB-1405](E14-hardening/SB-1405-coverage-gaps.md) | S13.5 | E14 | Close the coverage gaps in the core | Done |

### W14 Cell Runtime

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-1501](E15-cell-runtime/SB-1501-cell-configuration-and-wiring.md) | S14.1 | E15 | Cell configuration and one composition root | Done |
| [SB-1502](E15-cell-runtime/SB-1502-api-service.md) | S14.1 | E15 | The `api` service: every endpoint, mounted | Done |
| [SB-1503](E15-cell-runtime/SB-1503-ingest-service.md) | S14.2 | E15 | The `ingest` service: syncs that run | Done |
| [SB-1504](E15-cell-runtime/SB-1504-jobs-service.md) | S14.2 | E15 | The `jobs` service: every schedule, run | Done |
| [SB-1505](E15-cell-runtime/SB-1505-updater-service.md) | S14.3 | E15 | The `updater` job: releases pulled and admitted | Done |
| [SB-1506](E15-cell-runtime/SB-1506-apply-to-a-running-cell.md) | S14.3 | E15 | `sb tenant apply` against a running cell | Done |
| [SB-1507](E15-cell-runtime/SB-1507-cli-against-running-cells.md) | S14.4 | E15 | The CLI commands that need a running cell | Done |
| [SB-1508](E15-cell-runtime/SB-1508-local-cell-end-to-end.md) | S14.4 | E15 | A whole cell running locally, end to end | In review |
| [SB-1509](E15-cell-runtime/SB-1509-console-screens.md) | S14.5 | E15 | Console screens for stewards and access reviews | Done |

### W15 Self-hosted Cell

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-1601](E16-self-hosted-cell/SB-1601-container-images.md) | S15.1 | E16 | Container images for every service | Done |
| [SB-1602](E16-self-hosted-cell/SB-1602-compose-layout.md) | S15.1 | E16 | A self-hosted cell in containers that mirror GCP | Done |
| [SB-1603](E16-self-hosted-cell/SB-1603-object-locked-worm.md) | S15.2 | E16 | Write-once audit storage on the box | Done |
| [SB-1604](E16-self-hosted-cell/SB-1604-upgrades-without-the-socket.md) | S15.2 | E16 | Upgrades without giving the cell the Docker socket | Done |
| [SB-1605](E16-self-hosted-cell/SB-1605-sovereign-install.md) | S15.3 | E16 | A sovereign install on a VM or an on-prem server | In review |
| [SB-1606](E16-self-hosted-cell/SB-1606-folder-connector.md) | S15.3 | E16 | A folder connector for file shares and demos | Done |
| [SB-1607](E16-self-hosted-cell/SB-1607-health-panel.md) | S15.4 | E16 | Cell health in the console | Done |
| [SB-1608](E16-self-hosted-cell/SB-1608-budget-warning-and-report-delivery.md) | S15.4 | E16 | Budget warning at 80% and the weekly report delivered | Done |
| [SB-1609](E16-self-hosted-cell/SB-1609-unhelpful-answer-queue.md) | S15.4 | E16 | A queue of answers people marked unhelpful | Done |

### W16 Team Knowledge

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-1701](E17-team-knowledge/SB-1701-search-without-the-model.md) | S16.1 | E17 | Search without the model | Done |
| [SB-1702](E17-team-knowledge/SB-1702-who-to-ask.md) | S16.1 | E17 | Who to ask: owners on citations | Done |
| [SB-1703](E17-team-knowledge/SB-1703-save-and-share-a-question.md) | S16.1 | E17 | Save and share a question | Done |
| [SB-1704](E17-team-knowledge/SB-1704-ask-the-stewards.md) | S16.2 | E17 | Ask the stewards when nothing answers | Done |
| [SB-1705](E17-team-knowledge/SB-1705-replies-become-notes.md) | S16.2 | E17 | Answer once: replies become notes | Done |
| [SB-1706](E17-team-knowledge/SB-1706-start-here.md) | S16.3 | E17 | Start here: a reading list per space | Done |
| [SB-1707](E17-team-knowledge/SB-1707-handover-brief.md) | S16.3 | E17 | Handover brief for a successor | Done |
| [SB-1708](E17-team-knowledge/SB-1708-what-changed.md) | S16.4 | E17 | What changed in my spaces | Done |
| [SB-1709](E17-team-knowledge/SB-1709-documents-to-review.md) | S16.4 | E17 | Documents to review for stewards | Done |
| [SB-1710](E17-team-knowledge/SB-1710-local-model-on-the-box.md) | S16.5 | E17 | A local model on the box | Done |

### W17 Easy to Run

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-1801](E18-easy-to-run/SB-1801-doctor.md) | S17.1 | E18 | `install.sh --doctor`: check the running box | Done |
| [SB-1802](E18-easy-to-run/SB-1802-host-health.md) | S17.1 | E18 | Host health in the console | Done |
| [SB-1803](E18-easy-to-run/SB-1803-restore.md) | S17.2 | E18 | One-command restore and a monthly restore drill | Done |
| [SB-1804](E18-easy-to-run/SB-1804-offline-upgrade.md) | S17.2 | E18 | Offline upgrade, verified before it's loaded | Done |
| [SB-1805](E18-easy-to-run/SB-1805-rollback.md) | S17.2 | E18 | Roll back the box in one command | Done |
| [SB-1806](E18-easy-to-run/SB-1806-proxy.md) | S17.3 | E18 | Outbound proxy | Done |
| [SB-1807](E18-easy-to-run/SB-1807-external-postgres.md) | S17.3 | E18 | Use the company's Postgres: two VMs | Done |
| [SB-1808](E18-easy-to-run/SB-1808-support-bundle.md) | S17.3 | E18 | A support bundle with no content | Done |

### W18 Protect the Data

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-1901](E19-protect-the-data/SB-1901-sealed-offsite.md) | S18.1 | E19 | Off-box copies sealed | Done |
| [SB-1902](E19-protect-the-data/SB-1902-recovery-kit.md) | S18.1 | E19 | Recovery kit in shares | Done |
| [SB-1903](E19-protect-the-data/SB-1903-subject-export.md) | S18.2 | E19 | Give a person their data | Done |
| [SB-1904](E19-protect-the-data/SB-1904-pii-flags.md) | S18.2 | E19 | Personal data flags at ingest | Done |
| [SB-1905](E19-protect-the-data/SB-1905-retention-preview.md) | S18.2 | E19 | Retention preview | Done |
| [SB-1906](E19-protect-the-data/SB-1906-sign-out-everywhere.md) | S18.2 | E19 | Sign out everywhere | Done |
| [SB-1907](E19-protect-the-data/SB-1907-retire.md) | S18.3 | E19 | Retire a box with proof | Done |

### W19 Close the Loops

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-2001](E20-close-the-loops/SB-2001-notes-with-barriers.md) | S19.1 | E20 | Notes in cells with information barriers | Done |
| [SB-2002](E20-close-the-loops/SB-2002-handover-ui.md) | S19.1 | E20 | Handover brief in the UI | Done |
| [SB-2003](E20-close-the-loops/SB-2003-office-documents.md) | S19.2 | E20 | Word, OpenDocument and HTML on file shares | Done |
| [SB-2004](E20-close-the-loops/SB-2004-notes-stay-narrow.md) | S19.2 | E20 | Notes stay narrow | Done |
| [SB-2005](E20-close-the-loops/SB-2005-mattermost.md) | S19.3 | E20 | Mattermost entry point | Done |

### W20 Keep People in the Loop

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-2101](E21-keep-people-in-the-loop/SB-2101-stewards-notified.md) | S20.1 | E21 | Stewards hear about new questions | Done |
| [SB-2102](E21-keep-people-in-the-loop/SB-2102-askers-notified.md) | S20.1 | E21 | Askers hear about replies | Done |
| [SB-2103](E21-keep-people-in-the-loop/SB-2103-weekly-digest.md) | S20.2 | E21 | Weekly "what changed" digest | Done |
| [SB-2104](E21-keep-people-in-the-loop/SB-2104-watch-saved.md) | S20.2 | E21 | Watch a saved question | Done |
| [SB-2105](E21-keep-people-in-the-loop/SB-2105-mattermost-share.md) | S20.3 | E21 | Share in Mattermost | Done |
| [SB-2106](E21-keep-people-in-the-loop/SB-2106-handover-by-name.md) | S20.3 | E21 | Handover by name | Done |

### W21 Keep Knowledge Owned

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-2201](E22-keep-knowledge-owned/SB-2201-orphaned-documents.md) | S21.1 | E22 | Orphaned documents | Done |
| [SB-2202](E22-keep-knowledge-owned/SB-2202-duplicates.md) | S21.1 | E22 | Duplicate documents | Done |
| [SB-2203](E22-keep-knowledge-owned/SB-2203-glossary.md) | S21.2 | E22 | Space glossary | Done |
| [SB-2204](E22-keep-knowledge-owned/SB-2204-citation-evals.md) | S21.2 | E22 | Wrong citations become eval cases | Done |
| [SB-2205](E22-keep-knowledge-owned/SB-2205-ask-for-access.md) | S21.3 | E22 | Ask for access | Done |
| [SB-2206](E22-keep-knowledge-owned/SB-2206-spreadsheets.md) | S21.4 | E22 | Spreadsheets and CSV on file shares | Done |
| [SB-2207](E22-keep-knowledge-owned/SB-2207-national-ids.md) | S21.4 | E22 | National ID numbers as personal data | Done |

### W22 Fit the Site

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-2301](E23-fit-the-site/SB-2301-i18n.md) | S22.1 | E23 | The UI in the company's language | Done |
| [SB-2302](E23-fit-the-site/SB-2302-siem-stream.md) | S22.1 | E23 | Audit stream to the SIEM | Done |
| [SB-2303](E23-fit-the-site/SB-2303-offsite-s3.md) | S22.1 | E23 | Off-box copies to S3 | Done |
| [SB-2304](E23-fit-the-site/SB-2304-sources-first.md) | S22.2 | E23 | Search results while the answer is written | Done |
| [SB-2305](E23-fit-the-site/SB-2305-fair-share.md) | S22.2 | E23 | Fair share on a small box | Done |
| [SB-2306](E23-fit-the-site/SB-2306-api-tokens.md) | S22.3 | E23 | Read-only API tokens | Done |
| [SB-2307](E23-fit-the-site/SB-2307-smtp.md) | S22.3 | E23 | Notifications by email | Done |

### W23 Easier to Ask

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-2401](E24-easier-to-ask/SB-2401-copy-answer.md) | S23.1 | E24 | Copy an answer with its cites | Done |
| [SB-2402](E24-easier-to-ask/SB-2402-print-answer.md) | S23.1 | E24 | Print an answer | Done |
| [SB-2403](E24-easier-to-ask/SB-2403-keyboard-first.md) | S23.1 | E24 | Keyboard first | Done |
| [SB-2404](E24-easier-to-ask/SB-2404-search-filters.md) | S23.2 | E24 | Search filters | Done |
| [SB-2405](E24-easier-to-ask/SB-2405-recent-questions.md) | S23.2 | E24 | Recent questions | Done |
| [SB-2406](E24-easier-to-ask/SB-2406-no-dead-ends.md) | S23.2 | E24 | No dead ends | Done |

### W24 Easier to Steward

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-2501](E25-easier-to-steward/SB-2501-reviewed-mark.md) | S24.1 | E25 | Reviewed, still right | Done |
| [SB-2502](E25-easier-to-steward/SB-2502-claim-question.md) | S24.1 | E25 | Claim a question | Done |
| [SB-2503](E25-easier-to-steward/SB-2503-reply-templates.md) | S24.1 | E25 | Reply templates | Done |
| [SB-2504](E25-easier-to-steward/SB-2504-tab-counts.md) | S24.2 | E25 | Counts on the tabs | Done |
| [SB-2505](E25-easier-to-steward/SB-2505-review-csv.md) | S24.2 | E25 | Review list as CSV | Done |
| [SB-2506](E25-easier-to-steward/SB-2506-pause-notifications.md) | S24.2 | E25 | Pause notifications | Done |
| [SB-2507](E25-easier-to-steward/SB-2507-steward-digest.md) | S24.2 | E25 | Stewards' line in the digest | Done |

### W25 Easier to Operate

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-2601](E26-easier-to-operate/SB-2601-install-email.md) | S25.1 | E26 | Email in the installer | In review |
| [SB-2602](E26-easier-to-operate/SB-2602-test-notification.md) | S25.1 | E26 | Send me a test | Done |
| [SB-2603](E26-easier-to-operate/SB-2603-check-chat.md) | S25.1 | E26 | Check the chat bot | In review |
| [SB-2604](E26-easier-to-operate/SB-2604-check-config.md) | S25.1 | E26 | Check the config first | Done |
| [SB-2605](E26-easier-to-operate/SB-2605-doctor-fix.md) | S25.2 | E26 | Doctor says how to fix it | Done |
| [SB-2606](E26-easier-to-operate/SB-2606-token-expiry.md) | S25.2 | E26 | Token expiry warning | Done |
| [SB-2607](E26-easier-to-operate/SB-2607-notify-health.md) | S25.2 | E26 | Notifications in health | Done |

### W26 Fresh Answers

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-2701](E27-fresh-answers/SB-2701-old-source-warning.md) | S26.1 | E27 | Old-source warning | Done |
| [SB-2702](E27-fresh-answers/SB-2702-reviewed-on-cite.md) | S26.1 | E27 | Reviewed shows on the cite | Done |
| [SB-2703](E27-fresh-answers/SB-2703-report-outdated.md) | S26.1 | E27 | Report as outdated | Done |
| [SB-2704](E27-fresh-answers/SB-2704-sync-lag-notice.md) | S26.1 | E27 | Sync lag notice | Done |
| [SB-2705](E27-fresh-answers/SB-2705-review-by-dates.md) | S26.2 | E27 | Review-by dates in the document | Done |
| [SB-2706](E27-fresh-answers/SB-2706-newer-wins-tie.md) | S26.2 | E27 | Newer wins a tie | Done |

### W27 A Tidy Corpus

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-2801](E28-tidy-corpus/SB-2801-retire-from-answers.md) | S27.1 | E28 | Retire from answers | Done |
| [SB-2802](E28-tidy-corpus/SB-2802-same-name-different-text.md) | S27.1 | E28 | Same name, different text | Done |
| [SB-2803](E28-tidy-corpus/SB-2803-never-cited.md) | S27.1 | E28 | Never cited | Done |
| [SB-2804](E28-tidy-corpus/SB-2804-notes-sources-moved.md) | S27.1 | E28 | Notes whose sources moved | Done |
| [SB-2805](E28-tidy-corpus/SB-2805-unused-terms.md) | S27.2 | E28 | Unused glossary terms | Done |
| [SB-2806](E28-tidy-corpus/SB-2806-owner-nudges.md) | S27.2 | E28 | Owners hear about their own old documents | Done |
| [SB-2807](E28-tidy-corpus/SB-2807-freshness-report.md) | S27.2 | E28 | Freshness in the report | Done |

### W28 A Focused Context

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-2901](E29-focused-context/SB-2901-short-conversations.md) | S28.1 | E29 | Conversations stay short | Done |
| [SB-2902](E29-focused-context/SB-2902-per-document-cap.md) | S28.1 | E29 | One document can't crowd out the rest | Done |
| [SB-2903](E29-focused-context/SB-2903-scope-report.md) | S28.1 | E29 | Scope report | Done |
| [SB-2904](E29-focused-context/SB-2904-stale-eval-cases.md) | S28.2 | E29 | Eval cases that went stale | Done |
| [SB-2905](E29-focused-context/SB-2905-index-leftovers.md) | S28.2 | E29 | Index leftovers | Done |
| [SB-2906](E29-focused-context/SB-2906-prompt-growth.md) | S28.2 | E29 | Prompt growth watch | Done |
| [SB-2907](E29-focused-context/SB-2907-start-here-stale.md) | S28.2 | E29 | Start here goes stale | Done |

### W29 Show the Evidence

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-3001](E30-show-the-evidence/SB-3001-show-passage.md) | S29.1 | E30 | Show the passage | Done |
| [SB-3002](E30-show-the-evidence/SB-3002-section-on-cite.md) | S29.1 | E30 | Section on the cite | Done |
| [SB-3003](E30-show-the-evidence/SB-3003-answer-language.md) | S29.1 | E30 | Answers in the asker's language | Done |
| [SB-3004](E30-show-the-evidence/SB-3004-ask-about-document.md) | S29.2 | E30 | Ask about this document | Done |
| [SB-3005](E30-show-the-evidence/SB-3005-one-source-warning.md) | S29.2 | E30 | One-source warning | Done |
| [SB-3006](E30-show-the-evidence/SB-3006-cited-lines.md) | S29.2 | E30 | Open at the cited lines | Done |

### W30 Fill the Gaps

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-3101](E31-fill-the-gaps/SB-3101-found-nothing.md) | S30.1 | E31 | Questions that found nothing | Done |
| [SB-3102](E31-fill-the-gaps/SB-3102-no-steward-left.md) | S30.1 | E31 | Spaces with no steward left | Done |
| [SB-3103](E31-fill-the-gaps/SB-3103-bulk-review.md) | S30.1 | E31 | Review several at once | Done |
| [SB-3104](E31-fill-the-gaps/SB-3104-steward-feedback.md) | S30.1 | E31 | Feedback for the stewards | Done |
| [SB-3105](E31-fill-the-gaps/SB-3105-coming-due.md) | S30.2 | E31 | Coming due | Done |
| [SB-3106](E31-fill-the-gaps/SB-3106-owner-marks.md) | S30.2 | E31 | Owners mark their own reviewed | Done |
| [SB-3107](E31-fill-the-gaps/SB-3107-suggest-term.md) | S30.2 | E31 | Suggest a glossary term | Done |

### W31 Run Without Surprises

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-3201](E32-run-without-surprises/SB-3201-sync-reason.md) | S31.1 | E32 | Why a sync fails | Done |
| [SB-3202](E32-run-without-surprises/SB-3202-refresh-document.md) | S31.1 | E32 | Refresh one document | Done |
| [SB-3203](E32-run-without-surprises/SB-3203-health-metrics.md) | S31.1 | E32 | Health in Prometheus | Done |
| [SB-3204](E32-run-without-surprises/SB-3204-audit-filters.md) | S31.1 | E32 | Audit by person and date | Done |
| [SB-3205](E32-run-without-surprises/SB-3205-answer-time.md) | S31.2 | E32 | Answer time watch | Done |
| [SB-3206](E32-run-without-surprises/SB-3206-disk-runway.md) | S31.2 | E32 | Disk runway | Done |
| [SB-3207](E32-run-without-surprises/SB-3207-notice-to-everyone.md) | S31.2 | E32 | Notice to everyone | Done |

### W32 Ask Better

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-3301](E33-ask-better/SB-3301-see-also.md) | S32.1 | E33 | See also | Done |
| [SB-3302](E33-ask-better/SB-3302-glossary-in-place.md) | S32.1 | E33 | Glossary where it's used | Done |
| [SB-3303](E33-ask-better/SB-3303-short-answer.md) | S32.1 | E33 | Short or full answer | Done |
| [SB-3304](E33-ask-better/SB-3304-sources-disagree.md) | S32.1 | E33 | Sources disagree | Done |
| [SB-3305](E33-ask-better/SB-3305-download-conversation.md) | S32.2 | E33 | Download the conversation | Done |
| [SB-3306](E33-ask-better/SB-3306-owner-documents.md) | S32.2 | E33 | Their other documents | Done |
| [SB-3307](E33-ask-better/SB-3307-suggested-questions.md) | S32.2 | E33 | Suggested questions | Done |

### W33 Capture Knowledge

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-3401](E34-capture-knowledge/SB-3401-reply-to-note.md) | S33.1 | E34 | Reply to note | Done |
| [SB-3402](E34-capture-knowledge/SB-3402-spot-repeat.md) | S33.1 | E34 | Spot a repeat | Done |
| [SB-3403](E34-capture-knowledge/SB-3403-notes-due.md) | S33.1 | E34 | Notes come due | Done |
| [SB-3404](E34-capture-knowledge/SB-3404-nudge-old-questions.md) | S33.1 | E34 | Nudge old questions | Done |
| [SB-3405](E34-capture-knowledge/SB-3405-caretaker.md) | S33.2 | E34 | Take over a document | Done |
| [SB-3406](E34-capture-knowledge/SB-3406-documents-helped.md) | S33.2 | E34 | Your documents helped | Done |
| [SB-3407](E34-capture-knowledge/SB-3407-defined-terms.md) | S33.2 | E34 | Terms the documents define | Done |

### W34 Trust and Control

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-3501](E35-trust-and-control/SB-3501-my-data.md) | S34.1 | E35 | What the brain keeps about me | Done |
| [SB-3502](E35-trust-and-control/SB-3502-forget-my-questions.md) | S34.1 | E35 | Forget my questions | Done |
| [SB-3503](E35-trust-and-control/SB-3503-my-sessions.md) | S34.1 | E35 | Where I'm signed in | Done |
| [SB-3504](E35-trust-and-control/SB-3504-access-review.md) | S34.2 | E35 | Access review | Done |
| [SB-3505](E35-trust-and-control/SB-3505-cost-forecast.md) | S34.2 | E35 | Month-end forecast | Done |
| [SB-3506](E35-trust-and-control/SB-3506-usage-by-space.md) | S34.2 | E35 | Usage by space | Done |

### W35 Trust Each Answer

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-3601](E36-trust-each-answer/SB-3601-verified-answers.md) | S35.1 | E36 | Verified answers | Done |
| [SB-3602](E36-trust-each-answer/SB-3602-verified-only.md) | S35.1 | E36 | Verified only | Done |
| [SB-3603](E36-trust-each-answer/SB-3603-review-interval.md) | S35.1 | E36 | Review every N days | Done |
| [SB-3604](E36-trust-each-answer/SB-3604-unhelpful-clears-mark.md) | S35.1 | E36 | Unhelpful clears the mark | Done |
| [SB-3605](E36-trust-each-answer/SB-3605-conflicts.md) | S35.2 | E36 | Conflicts | Done |
| [SB-3606](E36-trust-each-answer/SB-3606-report-answer.md) | S35.2 | E36 | Report this answer | Done |
| [SB-3607](E36-trust-each-answer/SB-3607-verified-count.md) | S35.2 | E36 | How sure the answer is | Done |

### W36 Capture Conversations

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-3701](E37-capture-conversations/SB-3701-meeting-transcripts.md) | S36.1 | E37 | Meeting transcripts | Done |
| [SB-3702](E37-capture-conversations/SB-3702-decisions.md) | S36.1 | E37 | Decisions | Done |
| [SB-3703](E37-capture-conversations/SB-3703-save-chat-thread.md) | S36.1 | E37 | Save a chat thread | Done |
| [SB-3704](E37-capture-conversations/SB-3704-question-trends.md) | S36.1 | E37 | Question trends | Done |
| [SB-3705](E37-capture-conversations/SB-3705-draft-missing.md) | S36.2 | E37 | Write the missing document | Done |
| [SB-3706](E37-capture-conversations/SB-3706-ask-the-owner.md) | S36.2 | E37 | Ask the owner | Done |
| [SB-3707](E37-capture-conversations/SB-3707-already-written.md) | S36.2 | E37 | Already written? | Done |

### W37 Work Where People Are

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-3801](E38-work-where-people-are/SB-3801-mcp.md) | S37.1 | E38 | Use the brain from other AI tools | Done |
| [SB-3802](E38-work-where-people-are/SB-3802-ask-about-file.md) | S37.1 | E38 | Ask about a file | Done |
| [SB-3803](E38-work-where-people-are/SB-3803-admin-tokens.md) | S37.1 | E38 | Every token in one place | Done |
| [SB-3804](E38-work-where-people-are/SB-3804-adoption.md) | S37.2 | E38 | Adoption | Done |
| [SB-3805](E38-work-where-people-are/SB-3805-daily-brief.md) | S37.2 | E38 | Daily brief | Done |
| [SB-3806](E38-work-where-people-are/SB-3806-opensearch.md) | S37.2 | E38 | Search from the address bar | Done |

### W38 One Org, Many Levels

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-3901](E39-one-org-many-levels/SB-3901-parent-spaces.md) | S38.1 | E39 | Parent spaces | Done |
| [SB-3902](E39-one-org-many-levels/SB-3902-settings-flow-down.md) | S38.1 | E39 | Settings flow down | Done |
| [SB-3903](E39-one-org-many-levels/SB-3903-ask-across-branch.md) | S38.1 | E39 | Ask across a branch | Done |
| [SB-3904](E39-one-org-many-levels/SB-3904-escalate-up-tree.md) | S38.2 | E39 | Escalate up the tree | Done |
| [SB-3905](E39-one-org-many-levels/SB-3905-roll-ups.md) | S38.2 | E39 | Roll-ups for leaders | Done |
| [SB-3906](E39-one-org-many-levels/SB-3906-whos-who.md) | S38.2 | E39 | Who's who in a branch | Done |
| [SB-3907](E39-one-org-many-levels/SB-3907-tree-never-widens.md) | S38.2 | E39 | The tree never widens | Done |

### W39 An Agent for Every Department

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-4001](E40-agent-for-every-department/SB-4001-people-legal-agents.md) | S39.1 | E40 | People and Legal agents | Done |
| [SB-4002](E40-agent-for-every-department/SB-4002-sales-support-marketing-agents.md) | S39.1 | E40 | Sales, Support and Marketing agents | Done |
| [SB-4003](E40-agent-for-every-department/SB-4003-ops-design-exec-agents.md) | S39.1 | E40 | Operations, Design and Executive agents | Done |
| [SB-4004](E40-agent-for-every-department/SB-4004-agent-registry.md) | S39.2 | E40 | Every agent in one place | Done |
| [SB-4005](E40-agent-for-every-department/SB-4005-scheduled-agents.md) | S39.2 | E40 | Agents on a schedule | Done |
| [SB-4006](E40-agent-for-every-department/SB-4006-triggered-agents.md) | S39.2 | E40 | Agents when something happens | Done |
| [SB-4007](E40-agent-for-every-department/SB-4007-right-department.md) | S39.2 | E40 | The right department | Done |

### W40 Run the Company

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-4101](E41-run-the-company/SB-4101-goals.md) | S40.1 | E41 | Goals | Done |
| [SB-4102](E41-run-the-company/SB-4102-status-updates.md) | S40.1 | E41 | Status updates | Done |
| [SB-4103](E41-run-the-company/SB-4103-policies-to-read.md) | S40.1 | E41 | Policies to read | Done |
| [SB-4104](E41-run-the-company/SB-4104-requests.md) | S40.2 | E41 | Requests to a department | Done |
| [SB-4105](E41-run-the-company/SB-4105-department-budgets.md) | S40.2 | E41 | Department budgets | Done |
| [SB-4106](E41-run-the-company/SB-4106-space-home.md) | S40.2 | E41 | A home for each space | Done |

### W41 Agents That Do the Legwork

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-4201](E42-agents-do-the-legwork/SB-4201-research-reports.md) | S41.1 | E42 | Research reports | Done |
| [SB-4202](E42-agents-do-the-legwork/SB-4202-meeting-prep.md) | S41.1 | E42 | Meeting prep | Done |
| [SB-4203](E42-agents-do-the-legwork/SB-4203-action-items.md) | S41.1 | E42 | Action items from meetings | Done |
| [SB-4204](E42-agents-do-the-legwork/SB-4204-incident-brief.md) | S41.2 | E42 | Incident brief | Done |
| [SB-4205](E42-agents-do-the-legwork/SB-4205-voice-of-customer.md) | S41.2 | E42 | Voice of the customer | Done |
| [SB-4206](E42-agents-do-the-legwork/SB-4206-draft-the-fix.md) | S41.2 | E42 | Draft the fix | Done |
| [SB-4207](E42-agents-do-the-legwork/SB-4207-goal-check-ins.md) | S41.2 | E42 | Goal check-ins | Done |

### W42 Work That Comes to You

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-4301](E43-work-comes-to-you/SB-4301-one-inbox.md) | S42.1 | E43 | One inbox | Done |
| [SB-4302](E43-work-comes-to-you/SB-4302-routines.md) | S42.1 | E43 | My routines | Done |
| [SB-4303](E43-work-comes-to-you/SB-4303-memory.md) | S42.1 | E43 | Memory I control | Done |
| [SB-4304](E43-work-comes-to-you/SB-4304-collections.md) | S42.2 | E43 | Collections | Done |
| [SB-4305](E43-work-comes-to-you/SB-4305-agent-runs.md) | S42.2 | E43 | What agents did as me | Done |
| [SB-4306](E43-work-comes-to-you/SB-4306-agents-over-mcp.md) | S42.2 | E43 | Agents over MCP | Done |
| [SB-4307](E43-work-comes-to-you/SB-4307-numbers-from-tables.md) | S42.2 | E43 | Numbers from tables | Done |

### W43 Govern Every Agent

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-4401](E44-govern-every-agent/SB-4401-feedback-to-evals.md) | S43.1 | E44 | Feedback becomes evals | Done |
| [SB-4402](E44-govern-every-agent/SB-4402-agent-owners.md) | S43.1 | E44 | Agent owners and changes | Done |
| [SB-4403](E44-govern-every-agent/SB-4403-agent-lint.md) | S43.1 | E44 | Agent lint in the gate | Done |
| [SB-4404](E44-govern-every-agent/SB-4404-signed-events.md) | S43.2 | E44 | Signed events out | Done |
| [SB-4405](E44-govern-every-agent/SB-4405-model-tiers.md) | S43.2 | E44 | Model tiers | Done |
| [SB-4406](E44-govern-every-agent/SB-4406-guardrail-insights.md) | S43.2 | E44 | Guardrail insights | Done |

### W44 Departments Work Together

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-4501](E45-departments-work-together/SB-4501-ask-each-department.md) | S44.1 | E45 | Ask each department | Done |
| [SB-4502](E45-departments-work-together/SB-4502-hand-off.md) | S44.1 | E45 | Hand off to a department | Done |
| [SB-4503](E45-departments-work-together/SB-4503-leaders-week.md) | S44.1 | E45 | The leader's week | Done |
| [SB-4504](E45-departments-work-together/SB-4504-waiting-on.md) | S44.2 | E45 | Waiting on another department | Done |
| [SB-4505](E45-departments-work-together/SB-4505-superseded-decisions.md) | S44.2 | E45 | Decisions that replace decisions | Done |
| [SB-4506](E45-departments-work-together/SB-4506-catch-me-up.md) | S44.2 | E45 | Catch me up | Done |
| [SB-4507](E45-departments-work-together/SB-4507-service-levels.md) | S44.2 | E45 | Department service levels | Done |

### W45 Agents You Can Shape

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-4601](E46-agents-you-can-shape/SB-4601-skills.md) | S45.1 | E46 | Skills | Done |
| [SB-4602](E46-agents-you-can-shape/SB-4602-ask-for-changes.md) | S45.1 | E46 | Ask for changes | Done |
| [SB-4603](E46-agents-you-can-shape/SB-4603-shared-routines.md) | S45.1 | E46 | Shared routines | Done |
| [SB-4604](E46-agents-you-can-shape/SB-4604-post-incident-review.md) | S45.2 | E46 | Post-incident review | Done |
| [SB-4605](E46-agents-you-can-shape/SB-4605-account-brief.md) | S45.2 | E46 | Account brief | Done |
| [SB-4606](E46-agents-you-can-shape/SB-4606-how-this-was-made.md) | S45.2 | E46 | How this was made | Done |

### W46 Every Agent Accountable

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-4701](E47-every-agent-accountable/SB-4701-agent-value.md) | S46.1 | E47 | Agent value | Done |
| [SB-4702](E47-every-agent-accountable/SB-4702-pause-here.md) | S46.1 | E47 | Pause from the message | Done |
| [SB-4703](E47-every-agent-accountable/SB-4703-agent-spend-caps.md) | S46.1 | E47 | Agent spend caps | Done |
| [SB-4704](E47-every-agent-accountable/SB-4704-shadow-runs.md) | S46.2 | E47 | Shadow runs | Done |
| [SB-4705](E47-every-agent-accountable/SB-4705-agent-access-review.md) | S46.2 | E47 | Agent access review | Done |
| [SB-4706](E47-every-agent-accountable/SB-4706-marked-as-ai.md) | S46.2 | E47 | Marked as AI | Done |
| [SB-4707](E47-every-agent-accountable/SB-4707-agent-record.md) | S46.2 | E47 | An agent's record | Done |

### W47 Ways of Working

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-4801](E48-ways-of-working/SB-4801-rhythms.md) | S47.1 | E48 | Rhythms | Done |
| [SB-4802](E48-ways-of-working/SB-4802-first-90-days.md) | S47.1 | E48 | A new joiner's first 90 days | Done |
| [SB-4803](E48-ways-of-working/SB-4803-project-kickoff.md) | S47.1 | E48 | Project kickoff | Done |
| [SB-4804](E48-ways-of-working/SB-4804-project-close-out.md) | S47.1 | E48 | Project close-out | Done |
| [SB-4805](E48-ways-of-working/SB-4805-quarterly-planning.md) | S47.2 | E48 | Quarterly planning | Done |
| [SB-4806](E48-ways-of-working/SB-4806-reorg-dry-run.md) | S47.2 | E48 | Reorg dry run | Done |
| [SB-4807](E48-ways-of-working/SB-4807-one-on-one-prep.md) | S47.2 | E48 | 1:1 prep | Done |

### W48 Agents That Check With You

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-4901](E49-agents-check-with-you/SB-4901-ask-before-guessing.md) | S48.1 | E49 | Ask before guessing | Done |
| [SB-4902](E49-agents-check-with-you/SB-4902-section-comments.md) | S48.1 | E49 | Comments on a section | Done |
| [SB-4903](E49-agents-check-with-you/SB-4903-long-research.md) | S48.1 | E49 | Long research with checkpoints | Done |
| [SB-4904](E49-agents-check-with-you/SB-4904-scenarios.md) | S48.2 | E49 | Scenarios before you approve | Done |
| [SB-4905](E49-agents-check-with-you/SB-4905-source-changed.md) | S48.2 | E49 | When a source changes | Done |
| [SB-4906](E49-agents-check-with-you/SB-4906-starter-questions.md) | S48.2 | E49 | Starter questions | Done |

### W49 Run AI Like a Business

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-5001](E50-run-ai-like-a-business/SB-5001-ai-command-centre.md) | S49.1 | E50 | AI command centre | Done |
| [SB-5002](E50-run-ai-like-a-business/SB-5002-routing-policies.md) | S49.1 | E50 | Routing policies | Done |
| [SB-5003](E50-run-ai-like-a-business/SB-5003-personal-limits.md) | S49.1 | E50 | Personal limits | Done |
| [SB-5004](E50-run-ai-like-a-business/SB-5004-agent-goals.md) | S49.1 | E50 | Agent goals | Done |
| [SB-5005](E50-run-ai-like-a-business/SB-5005-did-it-help.md) | S49.2 | E50 | Did it help? | Done |
| [SB-5006](E50-run-ai-like-a-business/SB-5006-admins-week.md) | S49.2 | E50 | The admin's week | Done |
| [SB-5007](E50-run-ai-like-a-business/SB-5007-inventory-export.md) | S49.2 | E50 | Inventory export | Done |

### W50 Guard What Goes In

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-5101](E51-guard-what-goes-in/SB-5101-suspect-passages.md) | S50.1 | E51 | Suspect passages | Done |
| [SB-5102](E51-guard-what-goes-in/SB-5102-nothing-sensitive-out.md) | S50.1 | E51 | Nothing sensitive goes out | Done |
| [SB-5103](E51-guard-what-goes-in/SB-5103-guardrail-export.md) | S50.1 | E51 | Guardrail export | Done |
| [SB-5104](E51-guard-what-goes-in/SB-5104-agent-history.md) | S50.2 | E51 | Agent history | Done |
| [SB-5105](E51-guard-what-goes-in/SB-5105-branch-moderators.md) | S50.2 | E51 | Branch moderators | Done |
| [SB-5106](E51-guard-what-goes-in/SB-5106-feature-rollouts.md) | S50.2 | E51 | Feature rollouts | Done |
| [SB-5107](E51-guard-what-goes-in/SB-5107-pause-from-notice.md) | S50.2 | E51 | Pause from the notice | Done |

### W51 Write It Down Together

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-5201](E52-write-it-down-together/SB-5201-suggested-edits.md) | S51.1 | E52 | Suggested edits to the source | Done |
| [SB-5202](E52-write-it-down-together/SB-5202-edit-together.md) | S51.1 | E52 | Edit a draft together | Done |
| [SB-5203](E52-write-it-down-together/SB-5203-agent-in-comment.md) | S51.1 | E52 | Ask an agent in a comment | Done |
| [SB-5204](E52-write-it-down-together/SB-5204-who-made-it.md) | S51.1 | E52 | Who made it | Done |
| [SB-5205](E52-write-it-down-together/SB-5205-page-or-slide.md) | S51.2 | E52 | Cite the page or slide | Done |
| [SB-5206](E52-write-it-down-together/SB-5206-branch-conversation.md) | S51.2 | E52 | Branch a conversation | Done |
| [SB-5207](E52-write-it-down-together/SB-5207-at-and-slash.md) | S51.2 | E52 | `@` and `/` in the ask box | Done |

### W52 Agents That Act Carefully

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-5301](E53-agents-act-carefully/SB-5301-work-events.md) | S52.1 | E53 | Start on a work event | Done |
| [SB-5302](E53-agents-act-carefully/SB-5302-try-a-trigger.md) | S52.1 | E53 | Try a trigger first | Done |
| [SB-5303](E53-agents-act-carefully/SB-5303-borrow-access.md) | S52.1 | E53 | Borrow access for one run | Done |
| [SB-5304](E53-agents-act-carefully/SB-5304-draft-next-action.md) | S52.2 | E53 | Draft the next action | Done |
| [SB-5305](E53-agents-act-carefully/SB-5305-managed-mcp.md) | S52.2 | E53 | Managed MCP access | Done |
| [SB-5306](E53-agents-act-carefully/SB-5306-meet-transcripts.md) | S52.2 | E53 | Meeting transcripts from Drive | Done |

### W53 Know Who Can See

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-5401](E54-know-who-can-see/SB-5401-shared-too-widely.md) | S53.1 | E54 | Shared too widely | Done |
| [SB-5402](E54-know-who-can-see/SB-5402-hold-until-confirmed.md) | S53.1 | E54 | Hold until the owner confirms | Done |
| [SB-5403](E54-know-who-can-see/SB-5403-sharing-widened.md) | S53.1 | E54 | Sharing widened | Done |
| [SB-5404](E54-know-who-can-see/SB-5404-who-can-see.md) | S53.1 | E54 | Who can see this | Done |
| [SB-5405](E54-know-who-can-see/SB-5405-labels-travel.md) | S53.2 | E54 | Labels travel | Done |
| [SB-5406](E54-know-who-can-see/SB-5406-agent-reach.md) | S53.2 | E54 | How far each agent reaches | Done |
| [SB-5407](E54-know-who-can-see/SB-5407-sensitive-map.md) | S53.2 | E54 | Sensitive map | Done |

### W54 See and Steer the Context

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-5501](E55-see-and-steer-context/SB-5501-context-panel.md) | S54.1 | E55 | Context panel | Done |
| [SB-5502](E55-see-and-steer-context/SB-5502-keep-or-drop.md) | S54.1 | E55 | Keep or drop for this conversation | Done |
| [SB-5503](E55-see-and-steer-context/SB-5503-not-for-me.md) | S54.1 | E55 | Not for me | Done |
| [SB-5504](E55-see-and-steer-context/SB-5504-memory-used.md) | S54.1 | E55 | Memory used, shown | Done |
| [SB-5505](E55-see-and-steer-context/SB-5505-memory-over-mcp.md) | S54.2 | E55 | Memory over MCP | Done |
| [SB-5506](E55-see-and-steer-context/SB-5506-why-not.md) | S54.2 | E55 | Why not this document? | Done |
| [SB-5507](E55-see-and-steer-context/SB-5507-retrieval-view.md) | S54.2 | E55 | Retrieval view for stewards | Done |

### W55 Keep Answering, Spend Less

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-5601](E56-keep-answering-spend-less/SB-5601-gated-fallback.md) | S55.1 | E56 | Fall back to a gated model | Done |
| [SB-5602](E56-keep-answering-spend-less/SB-5602-passages-when-down.md) | S55.1 | E56 | Passages when the model is down | Done |
| [SB-5603](E56-keep-answering-spend-less/SB-5603-answer-reuse.md) | S55.1 | E56 | Answered before, checked now | Done |
| [SB-5604](E56-keep-answering-spend-less/SB-5604-batch-what-can-wait.md) | S55.2 | E56 | Batch what can wait | Done |
| [SB-5605](E56-keep-answering-spend-less/SB-5605-prompt-caching.md) | S55.2 | E56 | Cache the stable part | Done |
| [SB-5606](E56-keep-answering-spend-less/SB-5606-what-it-saved.md) | S55.2 | E56 | What it saved | Done |

### W56 Right Model, Right Place

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-5701](E57-right-model-right-place/SB-5701-collect-batches-later.md) | S56.1 | E57 | Collect batches later | Done |
| [SB-5702](E57-right-model-right-place/SB-5702-openai-batches.md) | S56.1 | E57 | OpenAI batches | Done |
| [SB-5703](E57-right-model-right-place/SB-5703-people-first-when-busy.md) | S56.1 | E57 | People first when the provider is busy | Done |
| [SB-5704](E57-right-model-right-place/SB-5704-think-harder.md) | S56.2 | E57 | Think harder only when it helps | Done |
| [SB-5705](E57-right-model-right-place/SB-5705-keep-calls-in-region.md) | S56.2 | E57 | Keep model calls in region | Done |
| [SB-5706](E57-right-model-right-place/SB-5706-cache-hits.md) | S56.2 | E57 | Cache hits you can see | Done |

### W57 Carry the Conversation

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-5801](E58-carry-the-conversation/SB-5801-follow-up-in-thread.md) | S57.1 | E58 | Follow up in the thread | Done |
| [SB-5802](E58-carry-the-conversation/SB-5802-continue-on-the-web.md) | S57.1 | E58 | Continue on the web | Done |
| [SB-5803](E58-carry-the-conversation/SB-5803-every-device.md) | S57.1 | E58 | Your conversations on every device | Done |
| [SB-5804](E58-carry-the-conversation/SB-5804-share-a-conversation.md) | S57.1 | E58 | Share a conversation | Done |
| [SB-5805](E58-carry-the-conversation/SB-5805-where-you-left-off.md) | S57.2 | E58 | Where you left off | Done |
| [SB-5806](E58-carry-the-conversation/SB-5806-react-to-save.md) | S57.2 | E58 | React to save | Done |
| [SB-5807](E58-carry-the-conversation/SB-5807-skills-over-mcp.md) | S57.2 | E58 | Skills over MCP | Done |

### W58 Reach Microsoft 365

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-5901](E59-reach-microsoft-365/SB-5901-sharepoint-onedrive.md) | S58.1 | E59 | SharePoint and OneDrive | In review |
| [SB-5902](E59-reach-microsoft-365/SB-5902-purview-labels.md) | S58.1 | E59 | Purview labels | Done |
| [SB-5903](E59-reach-microsoft-365/SB-5903-entra.md) | S58.1 | E59 | Entra groups and people | Done |
| [SB-5904](E59-reach-microsoft-365/SB-5904-ask-in-teams.md) | S58.2 | E59 | Ask in Teams | Done |
| [SB-5905](E59-reach-microsoft-365/SB-5905-outlook-calendar.md) | S58.2 | E59 | Outlook calendar for meeting prep | Done |
| [SB-5906](E59-reach-microsoft-365/SB-5906-teams-transcripts.md) | S58.2 | E59 | Teams meeting transcripts | Done |
| [SB-5907](E59-reach-microsoft-365/SB-5907-start-on-email.md) | S58.2 | E59 | Start on a new email | Done |

### W59 Proven for Real

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-6001](E60-proven-for-real/SB-6001-prove-it.md) | S59.1 | E60 | Prove it on the real thing | Done |
| [SB-6002](E60-proven-for-real/SB-6002-fakes-from-sandbox.md) | S59.1 | E60 | Fakes refreshed from a real sandbox | Done |
| [SB-6003](E60-proven-for-real/SB-6003-check-microsoft.md) | S59.1 | E60 | Check the Microsoft 365 setup | Done |
| [SB-6004](E60-proven-for-real/SB-6004-big-first-sync.md) | S59.2 | E60 | A big tenant's first sync | Done |
| [SB-6005](E60-proven-for-real/SB-6005-mattermost-websocket.md) | S59.2 | E60 | Reactions and direct questions in Mattermost | Done |
| [SB-6006](E60-proven-for-real/SB-6006-ai-tools.md) | S59.2 | E60 | The AI tools that reach the brain | Done |

### W60 Every Format, Every Language

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-6101](E61-every-format-every-language/SB-6101-scans-and-images.md) | S60.1 | E61 | Read scans and images | Done |
| [SB-6102](E61-every-format-every-language/SB-6102-recordings.md) | S60.1 | E61 | Recordings become transcripts | Done |
| [SB-6103](E61-every-format-every-language/SB-6103-cross-language.md) | S60.2 | E61 | Ask in one language, find another | Done |
| [SB-6104](E61-every-format-every-language/SB-6104-glossary-languages.md) | S60.2 | E61 | A glossary in every language | Done |
| [SB-6105](E61-every-format-every-language/SB-6105-translate-passage.md) | S60.2 | E61 | Translate a cited passage | Done |
| [SB-6106](E61-every-format-every-language/SB-6106-more-languages.md) | S60.2 | E61 | Spanish, Italian and Dutch | Done |
| [SB-6107](E61-every-format-every-language/SB-6107-accessible.md) | S60.2 | E61 | Usable by everyone | Done |

### W61 Reach Confluence and Jira

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-6201](E62-reach-confluence-and-jira/SB-6201-confluence.md) | S61.1 | E62 | Confluence | In review |
| [SB-6202](E62-reach-confluence-and-jira/SB-6202-atlassian-groups.md) | S61.1 | E62 | Atlassian groups and people | Done |
| [SB-6203](E62-reach-confluence-and-jira/SB-6203-check-atlassian.md) | S61.1 | E62 | Check the Atlassian setup | Done |
| [SB-6204](E62-reach-confluence-and-jira/SB-6204-jira.md) | S61.2 | E62 | Jira | In review |
| [SB-6205](E62-reach-confluence-and-jira/SB-6205-jira-events.md) | S61.2 | E62 | Jira as work events | Done |
| [SB-6206](E62-reach-confluence-and-jira/SB-6206-service-requests.md) | S61.2 | E62 | Start on a service request | Done |
| [SB-6207](E62-reach-confluence-and-jira/SB-6207-draft-jira-issue.md) | S61.2 | E62 | Draft a Jira issue | Done |

### W62 Sharper Answers

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-6301](E63-sharper-answers/SB-6301-follow-ups.md) | S62.1 | E63 | Follow-ups that keep their subject | Done |
| [SB-6302](E63-sharper-answers/SB-6302-reranker.md) | S62.1 | E63 | A reranker | Done |
| [SB-6303](E63-sharper-answers/SB-6303-chunk-context.md) | S62.1 | E63 | Chunks that know where they sit | Done |
| [SB-6304](E63-sharper-answers/SB-6304-language-stemming.md) | S62.1 | E63 | Keyword search in each language | Done |
| [SB-6305](E63-sharper-answers/SB-6305-exact-match.md) | S62.1 | E63 | Exact names and numbers | Done |
| [SB-6306](E63-sharper-answers/SB-6306-test-questions.md) | S62.2 | E63 | Test questions from your own documents | Done |
| [SB-6307](E63-sharper-answers/SB-6307-compare.md) | S62.2 | E63 | Compare before you turn it on | Done |

### W63 Faster to an Answer

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-6401](E64-faster-to-an-answer/SB-6401-see-it-working.md) | S63.1 | E64 | See it working | Done |
| [SB-6402](E64-faster-to-an-answer/SB-6402-sources-first.md) | S63.1 | E64 | Sources first, and Stop | Done |
| [SB-6403](E64-faster-to-an-answer/SB-6403-typeahead.md) | S63.1 | E64 | Suggestions as you type | Done |
| [SB-6404](E64-faster-to-an-answer/SB-6404-instant-documents.md) | S63.2 | E64 | Instant document answers | Done |
| [SB-6405](E64-faster-to-an-answer/SB-6405-on-your-phone.md) | S63.2 | E64 | On your phone | Done |
| [SB-6406](E64-faster-to-an-answer/SB-6406-where-time-goes.md) | S63.2 | E64 | Where the time goes | Done |

### W64 Reach Support and Files

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-6501](E65-reach-support-and-files/SB-6501-box.md) | S64.1 | E65 | Box | In review |
| [SB-6502](E65-reach-support-and-files/SB-6502-dropbox.md) | S64.1 | E65 | Dropbox | In review |
| [SB-6503](E65-reach-support-and-files/SB-6503-gitlab.md) | S64.1 | E65 | GitLab | In review |
| [SB-6504](E65-reach-support-and-files/SB-6504-zendesk.md) | S64.2 | E65 | Zendesk Help Center and tickets | In review |
| [SB-6505](E65-reach-support-and-files/SB-6505-support-tickets.md) | S64.2 | E65 | Start on a support ticket | Done |
| [SB-6506](E65-reach-support-and-files/SB-6506-public-sites.md) | S64.2 | E65 | The company's public sites | Done |
| [SB-6507](E65-reach-support-and-files/SB-6507-check-connector.md) | S64.2 | E65 | Check and prove the new sources | Done |

### W65 Run the Week

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-6601](E66-run-the-week/SB-6601-metrics.md) | S65.1 | E66 | Metrics | Done |
| [SB-6602](E66-run-the-week/SB-6602-metric-sources.md) | S65.1 | E66 | Numbers from where they live | Done |
| [SB-6603](E66-run-the-week/SB-6603-scorecard.md) | S65.1 | E66 | A scorecard per space | Done |
| [SB-6604](E66-run-the-week/SB-6604-key-results.md) | S65.1 | E66 | Key results that move themselves | Done |
| [SB-6605](E66-run-the-week/SB-6605-issues.md) | S65.2 | E66 | An issues list | Done |
| [SB-6606](E66-run-the-week/SB-6606-team-meeting.md) | S65.2 | E66 | The weekly team meeting | Done |
| [SB-6607](E66-run-the-week/SB-6607-meeting-loop.md) | S65.2 | E66 | The meeting closes its own loop | Done |

### W66 Who Does What

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-6701](E67-who-does-what/SB-6701-roles.md) | S66.1 | E67 | Roles and the accountability chart | Done |
| [SB-6702](E67-who-does-what/SB-6702-ask-a-role.md) | S66.1 | E67 | Ask a role | Done |
| [SB-6703](E67-who-does-what/SB-6703-procedure-runs.md) | S66.2 | E67 | Procedures you run | Done |
| [SB-6704](E67-who-does-what/SB-6704-scheduled-procedures.md) | S66.2 | E67 | Procedures on a schedule | Done |
| [SB-6705](E67-who-does-what/SB-6705-role-handover.md) | S66.2 | E67 | A role changes hands | Done |
| [SB-6706](E67-who-does-what/SB-6706-procedure-drift.md) | S66.2 | E67 | Procedures that drift | Done |
| [SB-6707](E67-who-does-what/SB-6707-empty-seats.md) | S66.2 | E67 | Empty seats | Done |

### W67 Dates, Risks and Reports

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-6801](E68-dates-risks-and-reports/SB-6801-contract-dates.md) | S67.1 | E68 | Key dates from contracts | Done |
| [SB-6802](E68-dates-risks-and-reports/SB-6802-obligations.md) | S67.1 | E68 | An obligations calendar | Done |
| [SB-6803](E68-dates-risks-and-reports/SB-6803-vendors.md) | S67.1 | E68 | A vendor register | Done |
| [SB-6804](E68-dates-risks-and-reports/SB-6804-risks.md) | S67.2 | E68 | A risk register | Done |
| [SB-6805](E68-dates-risks-and-reports/SB-6805-business-review.md) | S67.2 | E68 | The monthly business review | Done |
| [SB-6806](E68-dates-risks-and-reports/SB-6806-company-update.md) | S67.2 | E68 | The update to everyone | Done |

### W68 Strategy You Can Trace

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-6901](E69-strategy-you-can-trace/SB-6901-work-to-a-role.md) | S68.1 | E69 | Work to a role from anywhere | Done |
| [SB-6902](E69-strategy-you-can-trace/SB-6902-meeting-own-words.md) | S68.1 | E69 | The meeting in a team's own words | Done |
| [SB-6903](E69-strategy-you-can-trace/SB-6903-strategy.md) | S68.2 | E69 | The plan on one page | Done |
| [SB-6904](E69-strategy-you-can-trace/SB-6904-supports.md) | S68.2 | E69 | Every goal traces up | Done |
| [SB-6905](E69-strategy-you-can-trace/SB-6905-driver-trees.md) | S68.3 | E69 | Numbers that explain themselves | Done |
| [SB-6906](E69-strategy-you-can-trace/SB-6906-early-warnings.md) | S68.3 | E69 | Early warnings | Done |
| [SB-6907](E69-strategy-you-can-trace/SB-6907-yearly-plan.md) | S68.3 | E69 | The yearly plan | Done |

### W69 Decide and Change

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-7001](E70-decide-and-change/SB-7001-decision-rights.md) | S69.1 | E70 | Who decides what | Done |
| [SB-7002](E70-decide-and-change/SB-7002-proposals.md) | S69.1 | E70 | Proposals that end in a decision | Done |
| [SB-7003](E70-decide-and-change/SB-7003-consent.md) | S69.1 | E70 | Decide by consent | Done |
| [SB-7004](E70-decide-and-change/SB-7004-revisit.md) | S69.1 | E70 | Decisions that come back | Done |
| [SB-7005](E70-decide-and-change/SB-7005-informs.md) | S69.2 | E70 | Tell the people it affects | Done |
| [SB-7006](E70-decide-and-change/SB-7006-briefs-agreements.md) | S69.2 | E70 | Problem briefs and team agreements | Done |
| [SB-7007](E70-decide-and-change/SB-7007-health-check.md) | S69.2 | E70 | The team health check | Done |

### W70 Prove It Runs

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-7101](E71-prove-it-runs/SB-7101-controls.md) | S70.1 | E71 | Controls | Done |
| [SB-7102](E71-prove-it-runs/SB-7102-evidence-reminders.md) | S70.1 | E71 | Evidence as you go | Done |
| [SB-7103](E71-prove-it-runs/SB-7103-evidence-pack.md) | S70.1 | E71 | The evidence pack | Done |
| [SB-7104](E71-prove-it-runs/SB-7104-operating.md) | S70.2 | E71 | Is the system running? | Done |
| [SB-7105](E71-prove-it-runs/SB-7105-ask-records.md) | S70.2 | E71 | Ask the records | Done |
| [SB-7106](E71-prove-it-runs/SB-7106-setup.md) | S70.2 | E71 | Set up in an afternoon | Done |

### W71 Agents That Follow the Book

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-7201](E72-agents-follow-the-book/SB-7201-rules.md) | S71.1 | E72 | Rules agents can't break | Done |
| [SB-7202](E72-agents-follow-the-book/SB-7202-agent-steps.md) | S71.1 | E72 | Procedures an agent runs | Done |
| [SB-7203](E72-agents-follow-the-book/SB-7203-stand-in.md) | S71.2 | E72 | A head for a role | Done |
| [SB-7204](E72-agents-follow-the-book/SB-7204-work-items.md) | S71.2 | E72 | Work items | Done |
| [SB-7205](E72-agents-follow-the-book/SB-7205-ask-mid-run.md) | S71.2 | E72 | Ask a person mid-run | Done |
| [SB-7206](E72-agents-follow-the-book/SB-7206-precedents.md) | S71.3 | E72 | How we did it last time | Done |
| [SB-7207](E72-agents-follow-the-book/SB-7207-procedure-gate.md) | S71.3 | E72 | Each procedure passes before an agent runs it | Done |
### W72 One Orchestrator, Every Department

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-7301](E73-one-orchestrator-every-department/SB-7301-orchestrator.md) | S72.1 | E73 | The orchestrator | Done |
| [SB-7302](E73-one-orchestrator-every-department/SB-7302-heads.md) | S72.1 | E73 | A head for every department | Done |
| [SB-7303](E73-one-orchestrator-every-department/SB-7303-talk-anywhere.md) | S72.1 | E73 | Talk to it anywhere | Done |
| [SB-7304](E73-one-orchestrator-every-department/SB-7304-head-handoff.md) | S72.1 | E73 | Heads hand work across | Done |
| [SB-7305](E73-one-orchestrator-every-department/SB-7305-operator-morning.md) | S72.2 | E73 | The operator's morning | Done |
| [SB-7306](E73-one-orchestrator-every-department/SB-7306-control-room.md) | S72.2 | E73 | The control room | Done |
| [SB-7307](E73-one-orchestrator-every-department/SB-7307-rehearse.md) | S72.2 | E73 | Rehearse before you hand over | Done |
### W73 Agents That Act

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-7401](E74-agents-that-act/SB-7401-grants.md) | S73.1 | E74 | Grants | Done |
| [SB-7402](E74-agents-that-act/SB-7402-autonomy.md) | S73.1 | E74 | Autonomy you earn | Done |
| [SB-7403](E74-agents-that-act/SB-7403-hold-undo.md) | S73.1 | E74 | A hold and an undo | Done |
| [SB-7404](E74-agents-that-act/SB-7404-checker.md) | S73.2 | E74 | A second pair of eyes | Done |
| [SB-7405](E74-agents-that-act/SB-7405-write-tools.md) | S73.2 | E74 | The first things agents may do | In review |
| [SB-7406](E74-agents-that-act/SB-7406-corrections.md) | S73.2 | E74 | Corrections that teach | Done |

### W74 An Agent for Every Job

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-7501](E75-an-agent-for-every-job/SB-7501-job-catalogue.md) | S74.1 | E75 | The job catalogue | Done |
| [SB-7502](E75-an-agent-for-every-job/SB-7502-job-description.md) | S74.1 | E75 | A job description it works from | Done |
| [SB-7503](E75-an-agent-for-every-job/SB-7503-heads-route.md) | S74.1 | E75 | Heads route to their team | Done |
| [SB-7504](E75-an-agent-for-every-job/SB-7504-hire-an-agent.md) | S74.2 | E75 | Hire an agent | Done |
| [SB-7505](E75-an-agent-for-every-job/SB-7505-cover-a-seat.md) | S74.2 | E75 | Cover an empty seat | Done |
| [SB-7506](E75-an-agent-for-every-job/SB-7506-staff-on-chart.md) | S74.3 | E75 | The AI staff on the org chart | Done |
| [SB-7507](E75-an-agent-for-every-job/SB-7507-workload.md) | S74.3 | E75 | Workload | Done |

### W75 Act Wherever the Work Is

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-7601](E76-act-wherever-the-work-is/SB-7601-barrier-acts.md) | S75.1 | E76 | Acts in cells with barriers | Done |
| [SB-7602](E76-act-wherever-the-work-is/SB-7602-decider-signs.md) | S75.1 | E76 | Deciders sign, and the record shows it | Done |
| [SB-7603](E76-act-wherever-the-work-is/SB-7603-crm-acts.md) | S75.2 | E76 | Act in the CRM | In review |
| [SB-7604](E76-act-wherever-the-work-is/SB-7604-support-acts.md) | S75.2 | E76 | Act in the support desk | In review |
| [SB-7605](E76-act-wherever-the-work-is/SB-7605-doc-drafts.md) | S75.2 | E76 | Write documents as drafts | In review |
| [SB-7606](E76-act-wherever-the-work-is/SB-7606-code-host-acts.md) | S75.2 | E76 | Act on the code host | In review |
| [SB-7607](E76-act-wherever-the-work-is/SB-7607-own-mcp-tools.md) | S75.3 | E76 | Tools from your own MCP servers | Done |

### W76 The Company Runs on Its Staff

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-7701](E77-company-runs-on-its-staff/SB-7701-standing-orders.md) | S76.1 | E77 | Standing orders | Done |
| [SB-7702](E77-company-runs-on-its-staff/SB-7702-plan-to-work.md) | S76.1 | E77 | From the plan to the work | Done |
| [SB-7703](E77-company-runs-on-its-staff/SB-7703-cross-procedures.md) | S76.1 | E77 | Procedures across departments | Done |
| [SB-7704](E77-company-runs-on-its-staff/SB-7704-stop-and-undo.md) | S76.2 | E77 | Stop and undo everything an agent did | Done |
| [SB-7705](E77-company-runs-on-its-staff/SB-7705-staff-costs.md) | S76.2 | E77 | What the AI staff costs and saves | Done |
| [SB-7706](E77-company-runs-on-its-staff/SB-7706-agent-review.md) | S76.2 | E77 | A review for every agent | Done |

### W77 Finish the Staff

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-7801](E78-finish-the-staff/SB-7801-hire-the-heads.md) | S77.1 | E78 | Hire the heads | Done |
| [SB-7802](E78-finish-the-staff/SB-7802-duties-proposed.md) | S77.1 | E78 | Undocumented duties proposed to their holder | Done |
| [SB-7803](E78-finish-the-staff/SB-7803-warning-plans.md) | S77.1 | E78 | Plans for early warnings | Done |
| [SB-7804](E78-finish-the-staff/SB-7804-cost-doubled-notice.md) | S77.2 | E78 | Tell the owner when cost per item doubles | Done |
| [SB-7805](E78-finish-the-staff/SB-7805-stop-incident-review.md) | S77.2 | E78 | Stop opens an incident review | Done |
| [SB-7806](E78-finish-the-staff/SB-7806-hire-to-start.md) | S77.2 | E78 | Hire to start, end to end | Done |

### W78 Agents That Know the Company

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-7901](E79-agents-know-the-company/SB-7901-induction-pack.md) | S78.1 | E79 | An induction pack from the brain | Done |
| [SB-7902](E79-agents-know-the-company/SB-7902-knowledge-check.md) | S78.1 | E79 | A knowledge check before it starts | Done |
| [SB-7903](E79-agents-know-the-company/SB-7903-acts-cite.md) | S78.1 | E79 | Every act cites what it relied on | Done |
| [SB-7904](E79-agents-know-the-company/SB-7904-stale-slows.md) | S78.2 | E79 | Stale sources slow an agent down | Done |
| [SB-7905](E79-agents-know-the-company/SB-7905-front-door.md) | S78.2 | E79 | One front door | Done |
| [SB-7906](E79-agents-know-the-company/SB-7906-consult-departments.md) | S78.2 | E79 | Ask another department's agent | Done |
| [SB-7907](E79-agents-know-the-company/SB-7907-learned-notes.md) | S78.2 | E79 | What the agents learn, written down | Done |

### W79 The Company Learns

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-8001](E80-the-company-learns/SB-8001-procedures-improve.md) | S79.1 | E80 | Procedures that get better | Done |
| [SB-8002](E80-the-company-learns/SB-8002-one-lesson.md) | S79.1 | E80 | One job, one lesson | Done |
| [SB-8003](E80-the-company-learns/SB-8003-relied-on.md) | S79.1 | E80 | What the staff relies on | Done |
| [SB-8004](E80-the-company-learns/SB-8004-cover-away.md) | S79.2 | E80 | Cover while you're away | Done |
| [SB-8005](E80-the-company-learns/SB-8005-first-week.md) | S79.2 | E80 | A new holder's first week | Done |
| [SB-8006](E80-the-company-learns/SB-8006-binding-decisions.md) | S79.3 | E80 | Decisions that bind the staff | Done |
| [SB-8007](E80-the-company-learns/SB-8007-where-to-hire.md) | S79.3 | E80 | Where an agent would help next | Done |

### W80 Close the Loops

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-8101](E81-close-the-loops/SB-8101-hire-delegate-web.md) | S80.1 | E81 | Hire and name a delegate from the web | Done |
| [SB-8102](E81-close-the-loops/SB-8102-model-drafts.md) | S80.1 | E81 | Questions and changes drafted by a model | Done |
| [SB-8103](E81-close-the-loops/SB-8103-front-door-everywhere.md) | S80.1 | E81 | The front door everywhere | Done |
| [SB-8104](E81-close-the-loops/SB-8104-hiring-in-planning.md) | S80.2 | E81 | Where to hire, in quarterly planning | Done |
| [SB-8105](E81-close-the-loops/SB-8105-briefing-handover.md) | S80.2 | E81 | The briefing carries the handover | Done |
| [SB-8106](E81-close-the-loops/SB-8106-tier-mix.md) | S80.2 | E81 | The tier mix in the cost notice | Done |
| [SB-8107](E81-close-the-loops/SB-8107-holders-publish.md) | S80.2 | E81 | Holders publish their own duties | Done |

### W81 Proven, and What's Missing

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-8201](E82-proven-and-missing/SB-8201-hire-to-start-hired.md) | S81.1 | E82 | Hire to start with hired agents | Done |
| [SB-8202](E82-proven-and-missing/SB-8202-calendar-proof.md) | S81.1 | E82 | Out of office on a real calendar | In review |
| [SB-8203](E82-proven-and-missing/SB-8203-vendor-proofs.md) | S81.1 | E82 | Write tools proven on real vendors | Open |
| [SB-8204](E82-proven-and-missing/SB-8204-site-current.md) | S81.1 | E82 | The docs site kept current | Done |
| [SB-8205](E82-proven-and-missing/SB-8205-nothing-to-go-on.md) | S81.2 | E82 | What the staff had nothing to go on | Done |
| [SB-8206](E82-proven-and-missing/SB-8206-capture-before-leave.md) | S81.2 | E82 | Capture it before they leave | Done |
| [SB-8207](E82-proven-and-missing/SB-8207-role-readiness.md) | S81.2 | E82 | How ready each role is | Done |

### W82 The Staff Works as a Team

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-8301](E83-staff-works-as-team/SB-8301-standup.md) | S82.1 | E83 | A stand-up for each department | Done |
| [SB-8302](E83-staff-works-as-team/SB-8302-promised-times.md) | S82.1 | E83 | Promised times for requests | Done |
| [SB-8303](E83-staff-works-as-team/SB-8303-where-work-waits.md) | S82.1 | E83 | Where work waits | Done |
| [SB-8304](E83-staff-works-as-team/SB-8304-business-case.md) | S82.2 | E83 | A business case before a hire | Done |
| [SB-8305](E83-staff-works-as-team/SB-8305-staff-department.md) | S82.2 | E83 | Staff a new department | Done |
| [SB-8306](E83-staff-works-as-team/SB-8306-staff-project.md) | S82.2 | E83 | Staff a project | Done |

### W83 The Team on One Page

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-8401](E84-team-on-one-page/SB-8401-team-day-screens.md) | S83.1 | E84 | The team's day on screen | Done |
| [SB-8402](E84-team-on-one-page/SB-8402-growing-staff-screens.md) | S83.1 | E84 | Growing the staff on screen | Done |
| [SB-8403](E84-team-on-one-page/SB-8403-team-on-morning.md) | S83.1 | E84 | The team on the operator's morning | Done |
| [SB-8404](E84-team-on-one-page/SB-8404-promise-every-request.md) | S83.2 | E84 | A promise on every request | Done |
| [SB-8405](E84-team-on-one-page/SB-8405-staff-from-template.md) | S83.2 | E84 | Staff a department from its template | Done |
| [SB-8406](E84-team-on-one-page/SB-8406-waits-by-step.md) | S83.2 | E84 | Where work waits, step by step | Done |
| [SB-8407](E84-team-on-one-page/SB-8407-cover-handover-finished.md) | S83.2 | E84 | Cover and handover, finished | Done |

### W84 Keep Promises to Customers

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-8501](E85-promises-to-customers/SB-8501-commitments-found.md) | S84.1 | E85 | Commitments found | Done |
| [SB-8502](E85-promises-to-customers/SB-8502-commitments-kept.md) | S84.1 | E85 | Commitments kept | Done |
| [SB-8503](E85-promises-to-customers/SB-8503-account-glance.md) | S84.1 | E85 | The account at a glance | Done |
| [SB-8504](E85-promises-to-customers/SB-8504-before-renewal.md) | S84.1 | E85 | Before a renewal | Done |
| [SB-8505](E85-promises-to-customers/SB-8505-cleared-for-customers.md) | S84.2 | E85 | Cleared for customers | Done |
| [SB-8506](E85-promises-to-customers/SB-8506-replies-from-cleared.md) | S84.2 | E85 | Replies only from what's cleared | Done |
| [SB-8507](E85-promises-to-customers/SB-8507-customers-keep-asking.md) | S84.2 | E85 | What customers keep asking | Done |

### W85 Drill the Company

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-8601](E86-drill-the-company/SB-8601-drill.md) | S85.1 | E86 | A drill | Done |
| [SB-8602](E86-drill-the-company/SB-8602-drills-from-wrong.md) | S85.1 | E86 | Drills from what went wrong | Done |
| [SB-8603](E86-drill-the-company/SB-8603-who-covers.md) | S85.1 | E86 | Who covers whom | Done |
| [SB-8604](E86-drill-the-company/SB-8604-replay-change.md) | S85.2 | E86 | Replay a change | Done |
| [SB-8605](E86-drill-the-company/SB-8605-demand-ahead.md) | S85.2 | E86 | Demand ahead | Done |
| [SB-8606](E86-drill-the-company/SB-8606-drill-rhythm.md) | S85.2 | E86 | A drill rhythm and its scorecard | Done |

### W86 Serve Customers Directly

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-8701](E87-serve-customers-directly/SB-8701-help-page.md) | S86.1 | E87 | A help page that answers | Done |
| [SB-8702](E87-serve-customers-directly/SB-8702-customer-link.md) | S86.1 | E87 | A customer's own requests | Done |
| [SB-8703](E87-serve-customers-directly/SB-8703-person-one-click.md) | S86.1 | E87 | A person one click away | Done |
| [SB-8704](E87-serve-customers-directly/SB-8704-customer-languages.md) | S86.1 | E87 | Every customer language | Done |
| [SB-8705](E87-serve-customers-directly/SB-8705-replies-under-grant.md) | S86.2 | E87 | Replies sent under a grant | Done |
| [SB-8706](E87-serve-customers-directly/SB-8706-lose-on-slip.md) | S86.2 | E87 | Lose it on a slip | Done |
| [SB-8707](E87-serve-customers-directly/SB-8707-customers-served.md) | S86.2 | E87 | How customers are served | Done |

### W87 Run the Money

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-8801](E88-run-the-money/SB-8801-ledger-read.md) | S87.1 | E88 | The ledger, read | In review |
| [SB-8802](E88-run-the-money/SB-8802-close-month.md) | S87.1 | E88 | Close the month | Done |
| [SB-8803](E88-run-the-money/SB-8803-variance-explained.md) | S87.1 | E88 | Every variance explained | Done |
| [SB-8804](E88-run-the-money/SB-8804-cash-ahead.md) | S87.1 | E88 | Cash ahead | Done |
| [SB-8805](E88-run-the-money/SB-8805-ask-to-spend.md) | S87.2 | E88 | Ask to spend | Done |
| [SB-8806](E88-run-the-money/SB-8806-bills-checked.md) | S87.2 | E88 | Bills checked before they're approved | Done |
| [SB-8807](E88-run-the-money/SB-8807-no-agent-moves-money.md) | S87.2 | E88 | No agent moves money, and what each department costs | Done |

### W88 One Workforce

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-8901](E89-one-workforce/SB-8901-joiners-movers-leavers.md) | S88.1 | E89 | Joiners, movers and leavers | Done |
| [SB-8902](E89-one-workforce/SB-8902-time-off-cover.md) | S88.1 | E89 | Time off moves cover | Done |
| [SB-8903](E89-one-workforce/SB-8903-rests-on-one.md) | S88.1 | E89 | Knowledge that rests on one person | Done |
| [SB-8904](E89-one-workforce/SB-8904-workforce-plan.md) | S88.2 | E89 | One workforce plan | Done |
| [SB-8905](E89-one-workforce/SB-8905-learn-role.md) | S88.2 | E89 | Learn the role | Done |
| [SB-8906](E89-one-workforce/SB-8906-hiring-kit.md) | S88.2 | E89 | Hire a person well | Done |

### W89 Make It Solid

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-9001](E90-make-it-solid/SB-9001-no-flaky-tests.md) | S89.1 | E90 | No flaky tests | Done |
| [SB-9002](E90-make-it-solid/SB-9002-fresh-eyes-w71-w88.md) | S89.1 | E90 | Fresh eyes on W71 to W88 | Done |
| [SB-9003](E90-make-it-solid/SB-9003-safe-to-crash.md) | S89.1 | E90 | Safe to crash | Done |
| [SB-9004](E90-make-it-solid/SB-9004-narrowings-finished.md) | S89.2 | E90 | What W83 to W85 narrowed, finished | Done |
| [SB-9005](E90-make-it-solid/SB-9005-write-tools-ready.md) | S89.2 | E90 | Write tools ready for real vendors | In review |
| [SB-9006](E90-make-it-solid/SB-9006-fast-at-size.md) | S89.3 | E90 | Fast at a company's size | In review |
| [SB-9007](E90-make-it-solid/SB-9007-manual-agrees-again.md) | S89.3 | E90 | The manual and the code agree again | Done |

### W90 Any Model, One Gateway

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-9101](E91-any-model/SB-9101-provider-list.md) | S90.1 | E91 | One list of providers | Done |
| [SB-9102](E91-any-model/SB-9102-env-keys.md) | S90.1 | E91 | Keys from the environment | Done |
| [SB-9103](E91-any-model/SB-9103-ollama-provider.md) | S90.1 | E91 | Ollama as a provider | Done |
| [SB-9104](E91-any-model/SB-9104-thinking-models.md) | S90.1 | E91 | Thinking models handled | Done |
| [SB-9105](E91-any-model/SB-9105-tier-providers.md) | S90.2 | E91 | Each tier its own provider | Done |
| [SB-9106](E91-any-model/SB-9106-failover.md) | S90.2 | E91 | Fail over across providers | Done |
| [SB-9107](E91-any-model/SB-9107-model-check-gate.md) | S90.2 | E91 | Check a model before you use it | Done |

### W91 Run It on Your Machine

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-9201](E92-run-it-locally/SB-9201-make-local.md) | S91.1 | E92 | One command on your machine | Done |
| [SB-9202](E92-run-it-locally/SB-9202-local-doctor.md) | S91.1 | E92 | A doctor for the local stack | Done |
| [SB-9203](E92-run-it-locally/SB-9203-local-seed.md) | S91.1 | E92 | A company to try it on | Done |
| [SB-9204](E92-run-it-locally/SB-9204-local-runbook.md) | S91.1 | E92 | The local runbook, run by CI | Done |
| [SB-9205](E92-run-it-locally/SB-9205-offline.md) | S91.2 | E92 | Fully offline | Done |
| [SB-9206](E92-run-it-locally/SB-9206-web-dev-loop.md) | S91.2 | E92 | Change the web, see it | Done |
| [SB-9207](E92-run-it-locally/SB-9207-selfhost-ollama.md) | S91.2 | E92 | The same stack in containers | In review |

### W92 Choose and Watch Models

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-9301](E93-choose-watch-models/SB-9301-model-routes.md) | S92.1 | E93 | A model for each job | Done |
| [SB-9302](E93-choose-watch-models/SB-9302-model-compare.md) | S92.1 | E93 | Compare models on your own questions | Done |
| [SB-9303](E93-choose-watch-models/SB-9303-model-data-place.md) | S92.1 | E93 | Where each model's data goes | Done |
| [SB-9304](E93-choose-watch-models/SB-9304-provider-health-spend.md) | S92.2 | E93 | Providers' health and spend | Done |
| [SB-9305](E93-choose-watch-models/SB-9305-key-rotation.md) | S92.2 | E93 | Rotate a key without a restart | Done |
| [SB-9306](E93-choose-watch-models/SB-9306-models-screen.md) | S92.2 | E93 | The model settings screen | Done |

### W93 Learn It in Minutes

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-9401](E94-learn-it-fast/SB-9401-first-run-guide.md) | S93.1 | E94 | A first-run guide | Open |
| [SB-9402](E94-learn-it-fast/SB-9402-getting-started.md) | S93.1 | E94 | Getting started, by role | Open |
| [SB-9403](E94-learn-it-fast/SB-9403-what-can-i-ask.md) | S93.1 | E94 | What can I ask? | Open |
| [SB-9404](E94-learn-it-fast/SB-9404-empty-states.md) | S93.1 | E94 | Empty states that teach | Open |
| [SB-9405](E94-learn-it-fast/SB-9405-help-panel.md) | S93.2 | E94 | Help beside every screen | Open |
| [SB-9406](E94-learn-it-fast/SB-9406-help-space.md) | S93.2 | E94 | Ask Second Brain about itself | Done |
| [SB-9407](E94-learn-it-fast/SB-9407-whats-new.md) | S93.2 | E94 | What's new | Open |

### W94 Set Up in an Afternoon

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-9501](E95-set-up-in-an-afternoon/SB-9501-setup-checklist.md) | S94.1 | E95 | The setup checklist | Open |
| [SB-9502](E95-set-up-in-an-afternoon/SB-9502-company-templates.md) | S94.1 | E95 | Start from a company template | Done |
| [SB-9503](E95-set-up-in-an-afternoon/SB-9503-sample-space.md) | S94.1 | E95 | Try it before your data arrives | Done |
| [SB-9504](E95-set-up-in-an-afternoon/SB-9504-guided-connectors.md) | S94.1 | E95 | Connect a source, guided | Open |
| [SB-9505](E95-set-up-in-an-afternoon/SB-9505-invite-announce.md) | S94.2 | E95 | Invite people and announce it | Done |
| [SB-9506](E95-set-up-in-an-afternoon/SB-9506-who-got-going.md) | S94.2 | E95 | See who got going | Open |
| [SB-9507](E95-set-up-in-an-afternoon/SB-9507-ready-to-go-live.md) | S94.2 | E95 | Ready to go live | Open |

### W95 Hard to Break

| Ticket | Slice | Epic | Title | Status |
|---|---|---|---|---|
| [SB-9601](E96-hard-to-break/SB-9601-upgrade-preflight.md) | S95.1 | E96 | Check before you upgrade | Done |
| [SB-9602](E96-hard-to-break/SB-9602-config-explains.md) | S95.1 | E96 | Configuration that explains itself | Done |
| [SB-9603](E96-hard-to-break/SB-9603-actionable-errors.md) | S95.1 | E96 | Errors people can act on | Open |
| [SB-9604](E96-hard-to-break/SB-9604-hourly-probe.md) | S95.2 | E96 | A question asked every hour | Done |
| [SB-9605](E96-hard-to-break/SB-9605-status-page.md) | S95.2 | E96 | A status page for members | Open |
| [SB-9606](E96-hard-to-break/SB-9606-weekly-drill.md) | S95.2 | E96 | Backups proven every week | Open |
