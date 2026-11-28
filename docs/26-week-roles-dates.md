---
title: Run the Week; Who Does What; Dates, Risks and Reports
summary: Concept for W65 to W67 (accepted 2026-11-28): twenty features that close the cheapest gaps between the second brain and a business operating system. Metrics computed from the company's own sheets and reports, a scorecard per space, an issues list and a weekly team meeting that drafts its own agenda and closes its own loop; roles, an accountability chart, questions sent to a role, and procedures people run as checklists; key dates read from contracts, an obligations calendar, a vendor register, a risk register and a monthly business review. Every record is a document with front matter. No new service, store or Go module.
---

# Run the week; who does what; dates, risks and reports

| Version | Date | Owner | Status | Related |
|---|---|---|---|---|
| 0.2 | 2026-11-28 | Platform lead | Accepted by the user 2026-11-28, with every recommended decision | [Principles](01-principles.md) · [17-org-agents-os.md](17-org-agents-os.md) · [20-rhythms-check-run.md](20-rhythms-check-run.md) · [25-sharper-faster-wider.md](25-sharper-faster-wider.md) · [PRD waves](03-prd.md#waves) |

## Summary

W62 to W64 are built and pushed (`4d75dad`, `6bd0c74`, `b9a4017`, site `943cb59`). Retrieval is measured and sharper, answers stream their steps, and Box, Dropbox, GitLab, Zendesk and public sites are reached read-only.

Still open from W64 and before: SB-6501 to SB-6504 (real Box, Dropbox, GitLab and Zendesk accounts), SB-5901 (a real Microsoft 365 tenant), SB-6201 and SB-6204 (a real Atlassian site), SB-1605 and SB-2601 (a real VM), SB-2005, SB-2105 and SB-2603 (a real Mattermost), SB-903 and SB-908 (a real GCP project). LAW-23 stays red while E13 is parked.

W38 onward made the brain a company OS for knowledge: a tree of company, departments and teams, an agent per department, goals, updates, policies, requests, budgets, rhythms, planning, 1:1 prep and the leader's week. This round asked what a business operating system has that we still don't. It looked at EOS-style tools (Ninety, Strety, Rockpilot), work platforms (monday.com's AI Work Platform, Notion agents, ClickUp 4.0), strategy and OKR tools (Cascade, Lattice), process tools (Process Street, Trainual, Scribe), meeting tools (Fellow), renewal and vendor trackers (Spendflo, Renewly), board and investor reporting tools (Diligent, Delos, Town, Briefer), RAID logs that read meetings and tickets, and the McKinsey, Bain, IBM and OpenAI pieces on running a company on AI.

Three gaps stand out, each checked against the code:

1. **The brain has goals but no numbers.** There is no `metric` or scorecard anywhere (`grep` finds none in `docs/` or `internal/core`). Every business OS starts the week from a scorecard: a few weekly numbers per team, each with an owner and a target, red or green. The pieces are already here: `ask/table.go` computes sums and counts from sheets by code (SB-4307), QuickBooks and HubSpot are indexed (SB-1105, SB-610), and the brain counts its own requests, service levels and goals (SB-4507). Nothing names a number and tracks it. There is also no issues list and no weekly team meeting: meeting prep (SB-4202) briefs any meeting, but nothing drafts a standing team meeting's agenda from what's off track and closes what the meeting decided.
2. **The brain knows who owns documents, not who owns work.** Who's who (SB-3906) lists stewards, caretakers and owners of cited documents. There are no roles: no "finance lead" or "payroll owner" that survives a person leaving, nothing to send a question to when you don't know the name, and no accountability chart. Procedures are answered by `sop-steps` (SB-4003), but nobody can run one as a checklist with steps ticked by the people who do them, which is what Process Street and Trainual are bought for.
3. **The brain doesn't watch the dates and risks that cost money.** Contracts are indexed and searchable (`clause-finder`, SB-4001), but their renewal dates and notice deadlines aren't pulled out, so an auto-renewal still slips by. There is no obligations calendar (filings, audits, certifications, licences), no vendor register, no risk register, and no monthly business review that puts the numbers, goals, risks and dates in one cited pack for the leadership team.

Three waves, twenty tickets: **W65 Run the Week** is first, then **W66 Who Does What**, then **W67 Dates, Risks and Reports**.

## What others do, November 2026

| Product | What it does that matters here |
|---|---|
| **EOS tools (Ninety, Strety, Rockpilot)** | A weekly **scorecard** of measurables with owners and targets, quarterly priorities, an **issues list** worked by identify, discuss, solve, and a weekly leadership meeting in a fixed order (scorecard, priorities, headlines, issues, to-dos). AI drafts the agenda, fills the scorecard and flags priorities at risk (Ninety's Ask Maz). |
| **monday.com AI Work Platform, Notion agents, ClickUp 4.0** | Agents over the company's work data; dashboards of numbers per team; recurring checklists and automations. All three ship MCP. |
| **Cascade, Lattice** | Key results wired to **live metrics** from BI, CRM and finance systems, rolled up a metric tree into company KPIs. |
| **Process Street, Trainual, Scribe** | Procedures as **checklists people run**, with assignees, approvals and an audit trail of each run; recurring runs; AI drafts procedures from existing content. |
| **Fellow** | Recurring meeting templates that fill themselves; decisions and action items captured, and the next agenda starts from what's still open. |
| **Spendflo, Renewly, RenewalWatch** | Contracts uploaded, **renewal date, notice deadline and auto-renewal** extracted, reminders before the notice window. |
| **Diligent, Delos, Town, Briefer** | A **monthly board pack or investor update** drafted from KPIs, shipped work and finance, approved by a person before anything goes out. |
| **RAID logs (RAID AI, Servantium)** | **Risks, issues and dependencies** proposed from meetings and tickets, each with a source, owner and mitigation. |
| **Analysts (McKinsey, Bain, IBM, OpenAI)** | An AI operating system keeps the company's context current and reasons across functions; every programme ties to KPIs; teach an agent a stable process and keep it current. |

**What they agree on:** a business runs on a few numbers, a weekly meeting, clear owners and procedures, and dates nobody can miss.

**Where we differ, on purpose:**

- **A record is a document.** A metric, role, procedure, risk, obligation or vendor is a document with front matter in a connected source, or a note a steward publishes, as goals have been since W40. The brain reads them, checks them as the person and never becomes the system of record.
- **Numbers are computed, never written by a model.** A metric's value comes from code over a sheet, a connected report or the brain's own counts (LAW-14 for tables). A person changes a number by changing its source.
- **Nothing scores a person.** Scorecards measure work and roles, not people (LAW-30). An overloaded role is flagged; a person is never ranked.
- **Nothing leaves without a person.** The business review is a draft a steward edits and downloads; nothing is sent to a board or investors by the brain.
- **No trademarked method.** The meeting follows the familiar order under plain names, and a space can rename its sections with a skill.

## Keeping it small

Rules 1 to 20 from earlier waves still apply (no new service, store or Go module; at most one setting per feature; no new page; nothing widens what anyone sees; a person approves every write; the tree only narrows; agents are definitions in the bundle; stored results are checked when read; every long run has a ceiling; one level of consultation; the AI label never comes off; a rhythm only drafts; a brief about a person draws only on what they published; lent access lasts one run; a label never drops; a model call stays in its region, and a new vendor is an adapter against a recorded fake; text the brain didn't read from the source carries the AI mark; a retrieval change is measured before it's on). One more:

21. **A business record is a document, and its number is code.** Every new record type is front matter on a document (or a queue item that already exists), parsed like `type: goal` (SB-4101). Every value shown on a scorecard, chart or review is computed by code from a source the viewer can open; a viewer who can't open the source sees the row counted, never its value (LAW-35 proposed).

## The twenty features

| # | Ticket | Wave | Feature | For | What it does | Seen in |
|---|---|---|---|---|---|---|
| 1 | SB-6601 | W65 | Metrics | Everyone | A document with `type: metric` (owner, unit, target, direction, cadence and a source) becomes a metric; its value each week is computed by code | Ninety, Cascade |
| 2 | SB-6602 | W65 | Numbers from where they live | Owner | A metric's source is a sheet column (SB-4307), a QuickBooks report line, a HubSpot field, a ticket count, or one of the brain's own counts (requests, service levels, goals at risk, policy read share) | Cascade, monday.com |
| 3 | SB-6603 | W65 | A scorecard per space | Everyone | 13 weeks of each metric against its target, red or green, on the space's home; a department sees its teams' scorecards rolled up, small rows hidden | EOS tools |
| 4 | SB-6604 | W65 | Key results that move themselves | Owner | A goal names metrics as its key results; its progress and check-in (SB-4207) come from them, and a goal whose key results are red two weeks running is flagged at risk | Cascade, Lattice |
| 5 | SB-6605 | W65 | An issues list | Everyone, steward | **Raise an issue** puts one in the space's queue as a request of category `issue`; a metric red two weeks running or a goal at risk proposes one; the steward ranks the list | EOS tools, RAID logs |
| 6 | SB-6606 | W65 | The weekly team meeting | Steward | A built-in `team-meeting` rhythm drafts each week's agenda: red metrics, goals at risk, headlines (published updates and decisions), the top issues and action items due | Ninety, Fellow |
| 7 | SB-6607 | W65 | The meeting closes its own loop | Steward | The meeting's transcript or notes propose which issues were solved, the decisions made and the action items (SB-4203); the steward confirms, and next week's agenda starts from what's still open | Fellow |
| 8 | SB-6701 | W66 | Roles and the accountability chart | Everyone | A document with `type: role` (name, holders, reports to, responsibilities) becomes a role; a space and its branch show the chart, and "who owns payroll?" cites the role | EOS tools, Trainual |
| 9 | SB-6702 | W66 | Ask a role | Everyone | A question, request, wait or obligation can be sent to `@role:payroll-owner`; it goes to the role's current holders and follows the role when they change | Rovo, ServiceNow |
| 10 | SB-6703 | W66 | Procedures you run | Everyone | A document with `type: procedure` and a numbered checklist can be **started**: each step becomes an action item for its role's holder, against that version, ticked as done, with the run's record | Process Street |
| 11 | SB-6704 | W66 | Procedures on a schedule | Steward | A rhythm step of kind `procedure` starts a run monthly, quarterly or on a date (month-end close, quarterly access review), assigned to the role, as a draft the steward starts | Process Street, Trainual |
| 12 | SB-6705 | W66 | A role changes hands | Steward | When a role's holder changes, the new holder gets a drafted handover brief (SB-1707) for the role, and the role's open runs, requests and obligations move to them once the steward confirms | Trainual |
| 13 | SB-6706 | W66 | Procedures that drift | Owner | A step skipped or done differently in three runs out of five proposes an edit to the procedure's owner (SB-5201), with the runs as evidence | Process Street, OpenAI |
| 14 | SB-6707 | W66 | Empty seats | Steward, admin | A role with no holder (including a leaver's, at deprovisioning) is flagged on the chart and the review list, and its procedures, obligations and questions go to the space's stewards | EOS tools |
| 15 | SB-6801 | W67 | Key dates from contracts | Owner, finance | The batch tier reads each contract for its start, end, renewal date, notice deadline and auto-renewal, marked as machine-read; the contract's owner confirms the dates before any reminder | Renewly, Spendflo |
| 16 | SB-6802 | W67 | An obligations calendar | Steward | A document with `type: obligation` (a filing, audit, certification or licence, its due date, recurrence and owner role) and every confirmed contract date join one calendar per space; reminders at 60, 30 and 7 days, and an overdue one climbs the tree | GRC tools |
| 17 | SB-6803 | W67 | A vendor register | Finance, IT | A document with `type: vendor` (owner role, annual cost, contract, the data it holds, its label) becomes a vendor; the register shows each with its contract dates and its QuickBooks spend, and "who owns Zoom?" cites it | Spendflo |
| 18 | SB-6804 | W67 | A risk register | Leader, steward | A document with `type: risk` (likelihood, impact, owner role, mitigation, review date) joins the space's register, rolled up the tree; incidents, issues and red metrics propose new risks, and a risk past its review date goes to its owner | RAID logs |
| 19 | SB-6805 | W67 | The monthly business review | Leader | On the first working day of the month, a parent space's stewards get a drafted review: the scorecard, goals, budget against actual from QuickBooks, top risks, dates in the next 90 days, decisions and open issues, every line cited or counted | Diligent, Delos, Town |
| 20 | SB-6806 | W67 | The update to everyone | Leader | From a published business review, a drafted update for the whole company, holding only what everyone in it can open (each line checked as the audience), with the label it carries | Town, Briefer |

## W65 Run the week (epic E66, SB-6601 to SB-6607)

The goal is that every team starts its week from the same few numbers, a ranked list of what's wrong, and an agenda nobody had to write.

### S65.1 Numbers

**SB-6601 Metrics.** A document whose front matter has `type: metric` becomes a metric: `owner` (a person or, with SB-6702, a role), `unit` (count, percent, currency, days), `target`, `direction` (up or down), `cadence` (weekly or monthly) and `source` (SB-6602). `ask.ParseMetric` reads it as `ParseGoal` does; a metric with a missing or bad field is listed for its owner with the reason and never shown with a guessed value. A metric is cited like any document, and answers about it quote its latest computed value with the week it's for.
*Laws:* LAW-01, LAW-14. *Acceptance:* a fixture metric with a sheet source shows its value for each week. A metric with no target is listed for its owner with the reason. An answer about it quotes the computed value, never one the model wrote.

**SB-6602 Numbers from where they live.** A metric's `source` is one of: `sheet: PATH#COLUMN` with a `sum`, `count`, `average` or `last` over rows in the week (the code of SB-4307); `quickbooks: REPORT/LINE` (SB-1105, monthly); `hubspot: OBJECT/FIELD` with a count or sum (SB-610); `tickets: QUERY` (a count of Linear, Jira or Zendesk issues with a label or status); or `brain: NAME` for the brain's own counts (`requests_overdue`, `first_reply_days`, `questions_open`, `goals_at_risk`, `policy_read_share`, `found_nothing`). Values are computed in the notify job each week and kept in `state/metrics/`, numbers only.
*Laws:* LAW-01, LAW-07, LAW-14. *Acceptance:* each kind of source computes its fixture value. A sheet the metric's viewer can't open gives them no value. `state/metrics/` holds no text from any document.

**SB-6603 A scorecard per space.** The space's home (SB-4106) and `GET /v1/spaces/NAME/scorecard` show each metric's last 13 weeks against its target, green when on target, red otherwise, with its owner. A department's scorecard lists its teams' metrics under each team; a row whose source the viewer can't open is counted, never shown (LAW-35), and rows of fewer than 5 people's data are hidden as in SB-3905. **Download** gives a CSV of what the viewer sees.
*Laws:* LAW-01, LAW-24, LAW-35. *Acceptance:* the fixture space shows two green and one red metric. A viewer who can't open one source sees "1 more metric you can't open". The department view never shows more than each team member could.

**SB-6604 Key results that move themselves.** A goal's front matter may list `key_results:` naming up to 5 metrics, each with its quarter target. The goals tree (SB-4101) shows each key result's progress, the goal check-in (SB-4207) quotes them, and a goal whose key results are red two weeks running is marked at risk and its owner told (notify kind `goal`). A goal with no key results behaves as today.
*Laws:* LAW-14, LAW-35. *Acceptance:* a goal with two key results shows their progress. Two red weeks mark it at risk and notify its owner once. A goal without key results is unchanged.

### S65.2 The weekly meeting

**SB-6605 An issues list.** **Raise an issue** on a space's home (and `/issue` in chat) files a request of category `issue` in the space's queue (SB-4104), with its text and any cites the person chose to share. A metric red two weeks running, a goal at risk and an overdue wait (SB-4504) each propose an issue to the stewards, once. Stewards rank the list (a `rank` on the queue item) and mark an issue solved with the decision that solved it. `GET /v1/spaces/NAME/issues` returns the ranked list.
*Laws:* LAW-01, LAW-16. *Acceptance:* a raised issue shows on the list. A red metric proposes one issue, not one a week. Solving an issue links its decision.

**SB-6606 The weekly team meeting.** A built-in rhythm `team-meeting` (SB-4801) for a space drafts, the working day before the space's chosen meeting day, an agenda in five sections: the scorecard's red metrics, goals at risk, headlines (updates and decisions published since the last meeting), the top issues by rank, and action items due or overdue. Each line is cited or counted. The steward edits and publishes it to the space; a skill (SB-4601) may rename or reorder the sections. sb-space(5) `meeting: {day: tuesday}` turns it on.
*Laws:* LAW-14, LAW-29. *Acceptance:* the fixture space drafts an agenda with all five sections. Nothing is sent until the steward publishes. A space with no `meeting` gets nothing.

**SB-6607 The meeting closes its own loop.** When a transcript or notes document is linked to a published agenda (by the calendar event, SB-4202, or by naming the agenda), the brain proposes to the steward: which issues were solved and by what decision, the decisions made (type `decision`, SB-3702), and action items with owners and due dates (SB-4203). The steward confirms each. Next week's agenda starts with last week's unconfirmed and unfinished items.
*Laws:* LAW-09, LAW-29. *Acceptance:* a fixture transcript proposes one solved issue, one decision and two action items. Nothing changes until the steward confirms. An unfinished action item appears on next week's agenda.

## W66 Who does what (epic E67, SB-6701 to SB-6707)

The goal is that everyone can see who owns each piece of work, send work to a role rather than a name, and run the company's procedures the same way every time.

### S66.1 Roles

**SB-6701 Roles and the accountability chart.** A document with `type: role` front matter becomes a role: `name` (`payroll-owner`), `holders` (people, by email), `reports_to` (another role), `space`, and the body's list of responsibilities. `GET /v1/spaces/NAME/roles` and the space's home show the chart for the space and, in a department, its teams. Who's who (SB-3906) lists roles first, and an answer to "who owns payroll?" cites the role and names its holders. A role's holders are checked against the directory at each sync.
*Laws:* LAW-01, LAW-12, LAW-24. *Acceptance:* the fixture's three roles show as a chart. "Who owns payroll?" cites the role. A holder not in the directory is flagged, not shown.

**SB-6702 Ask a role.** `@role:NAME` in the ask box (SB-5207), a request's `to_role`, a wait's `role`, a metric's or obligation's `owner: role:NAME` all resolve to the role's current holders at the moment they're needed, not when written. A question sent to a role goes to its holders' queue; a role with several holders gets one shared item, claimed as in SB-2502.
*Laws:* LAW-01, LAW-12. *Acceptance:* a request to `role:payroll-owner` reaches its holder. After the holder changes, an open item shows for the new holder. A role the asker's space can't see can't be addressed.

### S66.2 Procedures

**SB-6703 Procedures you run.** A document with `type: procedure` and a numbered list of steps (each optionally tagged with a role, `[role:finance-lead]`) can be **started** from its card or the ask box. A run makes one action item per step (SB-4203's `ActionStore`), for the step's role holders or the starter, pinned to the procedure's version; people tick their steps, may add a note, and a step can't be ticked before the ones it depends on (steps marked `after: N`). The run's page lists who did what and when. `GET /v1/runs/ID`.
*Laws:* LAW-01, LAW-26. *Acceptance:* starting the fixture procedure makes four action items for the right people. A run stays on the version it started with when the procedure changes. A step after another can't be ticked first.

**SB-6704 Procedures on a schedule.** A rhythm step of the new kind `procedure` names a procedure and a cadence (`monthly: 1` for the first working day, `quarterly`, or a date). On its day it offers the steward a run to start (LAW-29: a rhythm only drafts), and once started its steps go to the role holders. sb-space(5) gains the kind; the reorg dry run (SB-4806) lists scheduled procedures.
*Laws:* LAW-29. *Acceptance:* a monthly procedure is offered on the first working day of the fixture month. Nothing starts until the steward starts it. A move in `sb tree move --plan` lists it.

**SB-6705 A role changes hands.** When a role's holders change (in the document or by deprovisioning), the new holders get a drafted handover brief for the role (SB-1707: its procedures, open runs, requests, obligations, metrics and the documents most cited about it), and the steward is offered **Move open items**, which reassigns them once confirmed. The old holder's own asks and memory never appear (LAW-30).
*Laws:* LAW-12, LAW-30. *Acceptance:* changing the fixture role's holder drafts one brief for the new holder. Open items move only after the steward confirms. The brief holds nothing from the old holder's own questions.

**SB-6706 Procedures that drift.** When a step is skipped, or carries a note, in three of a procedure's last five runs, the procedure's owner gets a suggested edit (SB-5201) with the runs and notes as evidence. Nothing is written to the source.
*Laws:* LAW-16, LAW-28. *Acceptance:* a fixture step skipped three times proposes one edit. Two skips propose nothing. The procedure's source is unchanged.

**SB-6707 Empty seats.** A role with no holder, including one whose last holder was deprovisioned (LAW-12), is marked vacant on the chart and listed on the space's review list. Its procedures' steps, its obligations, metrics and the questions sent to it go to the space's stewards until it's filled, and the admin's week (SB-5006) counts vacant roles.
*Laws:* LAW-12, LAW-15. *Acceptance:* deprovisioning the fixture role's holder marks it vacant within the deprovisioning window. A question sent to it reaches the stewards. The admin's week counts it.

## W67 Dates, risks and reports (epic E68, SB-6801 to SB-6806)

The goal is that no renewal, filing or risk slips by unseen, and that the leadership team gets one cited picture of the business each month.

### S67.1 Dates

**SB-6801 Key dates from contracts.** Documents in a space's contracts (front matter `type: contract`, a Drive or SharePoint label, or a folder the space names in sb-space(5) `contracts:`) are read by the batch tier (SB-5604) for start, end, renewal date, notice period and deadline, and auto-renewal. The result is stored as a proposed date set, marked machine-read (LAW-28), with the passage each date came from. The contract's owner confirms or corrects each date in their inbox (SB-4301); only confirmed dates remind anyone. A new version of the contract (SB-4905) proposes the dates again.
*Laws:* LAW-06, LAW-26, LAW-28. *Acceptance:* the fixture contract proposes a renewal date and a notice deadline, each with its passage. No reminder before the owner confirms. A new version proposes again.

**SB-6802 An obligations calendar.** A document with `type: obligation` (`due`, `recurs` monthly, quarterly or yearly, `owner` a person or role, `space`) and every confirmed contract date join `GET /v1/spaces/NAME/calendar`, shown on the space's home as the next 90 days. Owners are reminded 60, 30 and 7 days before (notify kind `due`), the next due date of a recurring one is computed when it's marked done, and one overdue for 5 working days goes up the tree as requests do (SB-4104). The calendar downloads as an iCalendar file.
*Laws:* LAW-01, LAW-15. *Acceptance:* the fixture shows a filing and a notice deadline in the next 90 days. Reminders come at 60, 30 and 7 days, once each. An overdue one reaches the department's stewards.

**SB-6803 A vendor register.** A document with `type: vendor` (`owner`, `annual_cost`, `contract` naming the contract document, `data` it holds, its label) becomes a vendor. `GET /v1/spaces/NAME/vendors` lists each with its owner, its contract dates from SB-6801 and its last 12 months of spend from the QuickBooks lines that name it. Who's who and answers cite the vendor for "who owns Zoom?" and "what does Zoom cost us?". A vendor that holds personal data with no contract named is flagged to its owner.
*Laws:* LAW-01, LAW-14. *Acceptance:* the fixture vendor shows its owner, contract dates and spend. Its spend is computed by code. A vendor with personal data and no contract is flagged.

### S67.2 Risks and reports

**SB-6804 A risk register.** A document with `type: risk` (`likelihood` and `impact` from 1 to 5, `owner`, `mitigation`, `review_by`) joins the space's register at `GET /v1/spaces/NAME/risks`, sorted by likelihood times impact and rolled up the tree as counts. An incident review (SB-4604), an issue left open for 4 weeks and a metric red for 4 weeks propose a risk to the stewards as a draft note. A risk past `review_by` goes to its owner, as documents do (SB-3105).
*Laws:* LAW-24, LAW-29. *Acceptance:* the fixture register lists three risks in order. An incident review proposes one risk. A risk past its review date notifies its owner once.

**SB-6805 The monthly business review.** sb-space(5) `business_review: true` on a parent space drafts, on the first working day of each month, a review for its stewards: the scorecard (SB-6603), goals and key results, budget against actual from QuickBooks (computed by code), the top 5 risks, dates in the next 90 days, decisions and the top open issues across the branch. Each line is cited or counted, the highest label goes with it (LAW-32), and it waits in the steward queue as a draft to edit, publish to the space or download and print (SB-2402).
*Laws:* LAW-14, LAW-24, LAW-29, LAW-32. *Acceptance:* the fixture company space drafts a review with all seven sections. Every number matches the code's value. Nothing is published until the steward does.

**SB-6806 The update to everyone.** From a published business review, **Draft an update for everyone** drafts a short company update for the space's whole audience. Each line is checked as that audience (SB-5804's rule): a line citing anything not every member can open is left out and counted for the steward, and confidential content never goes to a chat channel (LAW-32). The steward edits and publishes it to the space, or posts it themselves (SB-5304).
*Laws:* LAW-01, LAW-24, LAW-32. *Acceptance:* a review citing a finance-only sheet drafts an update without that line and says one was left out. Nothing is posted by the brain.

## What we leave out

- **Becoming the system of record** (monday.com, ClickUp, Odoo). Accounting, HR, CRM and task tracking stay in their own tools; records here are documents people already keep.
- **Typing numbers into the brain.** A metric changes when its source changes. A form for weekly numbers would be a new store and a second truth.
- **Scoring people** (the EOS People Analyzer, performance ratings). Scorecards measure work and roles (LAW-30).
- **Sending to a board or investors.** The business review and the update are drafts a person downloads or posts.
- **Contract drafting, e-signature and approval workflows** (CLM tools). The brain reads contracts and their dates, read-only.
- **A visual chart editor and Gantt charts.** The chart is drawn from role documents; plans stay in the tracker.
- **The EOS name and its trademarks.** The meeting follows the familiar order under plain names.

## Decisions for the user

Decided by the user 2026-11-28: every recommended option.

1. **Scope and order.** *Recommended:* all three waves, all twenty tickets, in the order W65, W66, W67. *Other:* W67 first (missed renewals and filings cost money soonest), or W65 and W66 only.
2. **Where records live (rule 21).** *Recommended:* metrics, roles, procedures, obligations, vendors and risks are documents with front matter in a connected source or a published note, as goals are; issues are queue items. *Other:* forms in the web UI that keep records in the cell (faster to start, but a new store and a second source of truth).
3. **Metric values (SB-6601, SB-6602, LAW-35).** *Recommended:* computed only by code from a sheet, QuickBooks, HubSpot, a ticket count or the brain's own counts; a viewer who can't open the source sees the row counted. *Other:* also allow a weekly number typed by the metric's owner.
4. **The weekly meeting (SB-6606).** *Recommended:* a built-in `team-meeting` rhythm, off until a space names its meeting day, in the order red metrics, goals at risk, headlines, issues, action items, renamable by a skill. *Other:* a free-form agenda drafted from the same material with no fixed order.
5. **Contract dates (SB-6801).** *Recommended:* the batch tier proposes dates, marked machine-read with their passages, and nothing reminds anyone until the owner confirms. *Other:* only dates people write in front matter, no extraction.
6. **Reminders (SB-6802).** *Recommended:* 60, 30 and 7 days before, and an obligation overdue 5 working days climbs the tree. *Other:* 30 and 7 days only.
7. **Business review (SB-6805, SB-6806).** *Recommended:* monthly for a parent space that turns it on, a draft for its stewards, with the update to everyone drafted only on request. *Other:* on demand only, no monthly draft.

## Still open from earlier waves

- **SB-6501 to SB-6504** need real Box, Dropbox, GitLab and Zendesk accounts; `sb prove` makes each one run.
- **SB-5901** needs a real Microsoft 365 tenant, and **SB-6201** and **SB-6204** a real Atlassian site.
- **SB-1605** and **SB-2601** need a run on a real Linux VM.
- **SB-903** and **SB-908** need a real GCP project.
- **Mattermost (SB-2005, SB-2105, SB-2603)** has been tested against a fake server only.
- **LAW-23** stays red while E13 portfolio grants are parked (Q-01).

## Sources

- [What is a Level 10 Meeting? (EOS Worldwide)](https://www.eosworldwide.com/?p=29140), [Level 10 meetings that actually move work (Ninety)](https://mail.ninety.io/level-10-meetings-that-actually-move-work), [How Ask Maz helps EOS teams (Ninety)](https://www.ninety.io/eos/blog/how-ask-maz-helps-eos-teams-gain-more-traction), [Strety](https://strety.com/?p=7939), [Rockpilot](https://www.startuphub.ai/startups/rockpilot)
- [ClickUp 4.0 agents (TechCrunch)](https://techcrunch.com/2025/11/04/clickup-adds-new-ai-assistant-to-better-compete-with-slack-and-notion), [Notion's agent platform (BornCity)](https://borncity.com/news/notion-startet-ki-agenten-plattform-produktivitaet-wird-intelligent/), [monday.com agents (Rework)](https://resources.rework.com/de/news/productivity-tech/monday-agentalent-marketplace-coo)
- [Cascade for OKRs](https://www.cascade.app/solutions/okr-management-software), [Lattice OKRs](https://lattice.com/platform/goals/okrs)
- [Process Street on SOP software](https://www.process.st/?p=97294), [Trainual on AI SOP software](https://trainual.com/manual/ai-sop-software-operations-documentation), [Tallyfy on SOP adoption](https://tallyfy.com/sop-software-adoption-problem/)
- [Fellow on meeting agendas](https://fellow.ai/blog/meeting-agenda/), [Fellow action items](https://fellow.app/features/action-items)
- [Spendflo on renewal management](https://www.spendflo.com/blog/contract-renewal-management-software), [Renewly](https://slashdot.org/software/p/Renewly/)
- [Delos on AI board reporting](https://delos.so/blog/ai-powered-board-reporting), [Diligent on board pack preparation](https://diligent.com/en-au/resources/blog/ai-board-pack-preparation), [Littlebird on AI investor updates](https://littlebird.ai/blog/ai-investor-updates)
- [The RAID log is becoming a question (Servantium)](https://servantium-website-a9a.pages.dev/blog/the-raid-log-is-becoming-a-question-not-a-database/)
- [The AI operating system (McKinsey)](https://www.mckinsey.com/capabilities/tech-and-ai/our-insights/the-ai-operating-system-a-new-way-for-ceos-to-run-the-enterprise), [2026 goals for AI leaders (IBM)](https://www.ibm.com/think/insights/2026-resolutions-for-ai-and-technology-leaders), [How AI-native companies turn workflows into operating capability (OpenAI)](https://openai.com/index/ai-native-company-workflows/), [Rework's Agentic OS (The Sun)](https://thesun.my/business/rework-launches-ai-operating-system-to-transform-business-operations)
