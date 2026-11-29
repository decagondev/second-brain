---
title: Strategy You Can Trace; Decide and Change; Prove It Runs
summary: Concept for W68 to W70 (accepted 2026-11-29): twenty features that take the business operating system from running the week to steering the company. Finish what W65 to W67 left (work sent to a role from anywhere, the meeting in a team's own words); a plan on one page that every goal, metric and project traces up to, numbers that explain and forecast themselves by code, and a yearly plan drafted from the year; decision rights, proposals that end in a named person's decision, decisions that come back when they should, the people a change affects told and asked to confirm, problem briefs, agreements between teams and a team health check shown only in aggregate; controls with evidence from the brain's own records, a signed evidence pack, the operating system's own health, questions answered from the records by code, and a new space set up in an afternoon. Every record is a document with front matter. No new service, store or Go module.
---

# Strategy you can trace; decide and change; prove it runs

| Version | Date | Owner | Status | Related |
|---|---|---|---|---|
| 0.2 | 2026-11-29 | Platform lead | Accepted by the user 2026-11-29, with every recommended decision | [Principles](01-principles.md) · [17-org-agents-os.md](17-org-agents-os.md) · [20-rhythms-check-run.md](20-rhythms-check-run.md) · [26-week-roles-dates.md](26-week-roles-dates.md) · [PRD waves](03-prd.md#waves) |

## Summary

W65 to W67 are built and pushed (`01fe7bc`, `950f2c2`, `4aa7435`, site `97c63dd`). Every team has a scorecard computed by code, an issues list, a weekly meeting that drafts its agenda and closes its loop, roles, procedures run as checklists, contract dates, an obligations calendar, vendor and risk registers, and a monthly business review.

Still open from W67 and before: SB-6501 to SB-6504 (real Box, Dropbox, GitLab and Zendesk accounts), SB-5901 (a real Microsoft 365 tenant), SB-6201 and SB-6204 (a real Atlassian site), SB-1605 and SB-2601 (a real VM), SB-2005, SB-2105 and SB-2603 (a real Mattermost), SB-903 and SB-908 (a real GCP project). LAW-23 stays red while E13 is parked.

W65 to W67 gave the brain the weekly mechanics of a business operating system. This round asked what a company OS has above and around the week. It looked again at the EOS-style tools (Ninety, Strety, success.co) and the Scaling Up tools (Scoreboard, the one-page strategic plan), at strategy execution platforms (WorkBoard's Chief of Staff agent, Cascade, Quantive), at metric trees (Mixpanel, Pigment's Analyst Agent, Mooncamp), at decision frameworks (Bain's RAPID, DACI, decision logs, the RFC with a named approver and a fixed window), at self-management governance (sociocracy's consent, Holacracy's tensions and roles), at team health checks (Atlassian's Health Monitor, Spotify's Squad Health Check), at continuous compliance (Vanta, Drata), and at the EOS organisational checkup.

Four gaps stand out, each checked against the code:

1. **W65 to W67 left five pieces out.** `@role:` in the ask box and `to_role` on requests and waits (SB-6702), `/issue` in chat and issues proposed from overdue waits (SB-6605), renaming the meeting's sections through a skill (SB-6606), two of the brain's own measures (`policy_read_share`, `found_nothing`, SB-6602), and the reorg dry run listing scheduled procedures (SB-6704). Each is in its ticket's Progress as a deviation.
2. **Goals don't trace to a strategy, and numbers don't explain themselves.** Goals have `parent_goal` (SB-4101), but there is no plan on one page above them (`grep` finds no `type: strategy`), so "why are we doing this?" has no cited answer and a goal that supports nothing goes unnoticed. A metric is red or green, but nothing says which of its parts moved, whether it is on pace to miss its quarter, or what else happened that week. Every strategy tool now does all three, and Mixpanel and Pigment do the decomposition by formula.
3. **The brain records decisions but doesn't help make them.** Decisions are documents with `type: decision` and a supersede trail (SB-3702, SB-4505), and issues are solved by a decision (SB-6605). Nothing says who decides what, a proposal has no decider or deadline, nobody is asked for input, a decision never comes back for review, and the people a change affects aren't told. A written proposal "without a deadline and a decider is just a long email", and every decision framework starts by naming the decider.
4. **Nobody can show the operating system works.** Procedures run, policies are read and access is reviewed (SB-6703, SB-4103, SB-3504), but none of it is tied to a control an auditor asks about, so the evidence is gathered by hand at audit time. A leader can't see which teams have stopped holding their meeting or reviewing their risks. And a new space starts empty: every piece of W65 to W67 is a document someone has to write first.

Three waves, twenty tickets: **W68 Strategy You Can Trace** is first, then **W69 Decide and Change**, then **W70 Prove It Runs**.

## What others do, November 2026

| Product | What it does that matters here |
|---|---|
| **Scaling Up Scoreboard, success.co, Ninety** | A **one-page strategic plan** (purpose, values, a three-to-five-year target, this year's goals, this quarter's priorities) that every priority and number hangs off. Ninety and success.co add a twice-yearly **organisational checkup** of the six parts of the system. |
| **WorkBoard, Cascade, Quantive** | Strategy cascaded into goals and key results with **alignment views** that show unaligned work; WorkBoard's Chief of Staff agent drafts business reviews and keeps the operating cadence. |
| **Mixpanel metric trees, Pigment Analyst Agent, Mooncamp** | A **driver tree**: a top metric as a formula of its drivers, so a change is traced to the driver that moved; variance against plan and **forecast to period end**. |
| **Bain RAPID, DACI, decision logs** | A **decision-rights chart** naming who decides, who must agree, who gives input and who is told; a decision log with the options and the reasoning. |
| **RFCs and the Amazon narrative** | A **written proposal** with a named approver, a fixed input window (five working days is common), and a recorded outcome. |
| **Sociocracy, Holacracy** | **Consent**: a proposal passes unless someone raises a reasoned objection by the deadline; tensions processed into proposals; roles with clear accountabilities. |
| **Atlassian Health Monitor, Spotify Squad Health Check** | A **team health check** each quarter: a handful of plain statements rated green, amber or red by the team, anonymous where trust is low, tracked as a trend. |
| **Vanta, Drata** | **Controls** mapped to frameworks, **evidence collected continuously** from the systems the company already runs, a control that drifts flagged before the audit. |

**What they agree on:** a company OS ties the week to a written plan, names who decides, measures whether the system itself is running, and keeps the evidence as it goes.

**Where we differ, on purpose:**

- **A record is a document** (rule 21). A strategy, decision-rights chart, proposal, agreement or control is front matter on a document in a connected source, or a note a steward publishes.
- **Forecasts and explanations are code.** A driver's contribution, a pace to target and a usual range are arithmetic the person can check, with the method named. What else happened that week is shown as context, never as a cause.
- **The brain never decides.** A proposal is decided by a named person, or passes by consent only when nobody objected by the date the person set.
- **Nothing scores a person** (LAW-30). A team health check shows only a team's totals, from at least five answers, and never who answered what.
- **No trademarked method.** Plain names throughout: the plan on one page, priorities, the checkup.

## Keeping it small

Rules 1 to 21 from earlier waves still apply. One more:

22. **A computed signal says how it was computed, and a person's own answer is only ever counted.** Every forecast, contribution, range and health number shows its method and its inputs as a viewer can open them. Anything people answer about their team (the health check, objections to a proposal by consent) is stored as counts per team, with only "has answered this round" kept per person, and shown for five answers or more (LAW-36 proposed).

## The twenty features

| # | Ticket | Wave | Feature | For | What it does | Seen in |
|---|---|---|---|---|---|---|
| 1 | SB-6901 | W68 | Work to a role from anywhere | Everyone | `@role:` in the ask box, `to_role` on requests and `role` on waits, and the reorg dry run lists scheduled procedures and the roles that move | Rovo, Glassfrog |
| 2 | SB-6902 | W68 | The meeting in a team's own words | Steward | `/issue` in Slack, Mattermost and Teams; a skill renames and reorders the agenda's sections; an overdue wait proposes an issue; `policy_read_share` and `found_nothing` as measures | Ninety, Fellow |
| 3 | SB-6903 | W68 | The plan on one page | Everyone | A document with `type: strategy` (purpose, values, a long-range target, this year's targets, this quarter's priorities) per space, on the space's home, cited by "what's our strategy?" | Scaling Up, success.co |
| 4 | SB-6904 | W68 | Every goal traces up | Steward, leader | Goals, metrics and projects name the target they `support:`; the plan shows each target with what supports it, and work that supports nothing is listed for the steward | WorkBoard, Cascade |
| 5 | SB-6905 | W68 | Numbers that explain themselves | Owner, leader | A metric's `formula:` over other metrics makes a driver tree; when it moves, code ranks which driver moved it, and the week's decisions, incidents and updates show alongside as context | Mixpanel, Pigment |
| 6 | SB-6906 | W68 | Early warnings | Owner | Code projects each metric's pace to its quarter target and its usual range from 13 weeks; off pace or out of range warns the owner before it turns red, with the method shown | Pigment, Quantive |
| 7 | SB-6907 | W68 | The yearly plan | Leader | On a date the space sets, a drafted plan for next year: the plan on one page, the year's scorecard trends, the reviews, the open risks and the lessons, for the stewards to edit | Scaling Up, WorkBoard |
| 8 | SB-7001 | W69 | Who decides what | Everyone | A document with `type: decision-rights` names, for each kind of decision, the role that decides, those who must agree, those consulted and those told; "who decides discounts over 20%?" cites it | Bain RAPID, DACI |
| 9 | SB-7002 | W69 | Proposals that end in a decision | Everyone | A document with `type: proposal`, a decider and a date asks the consulted roles for input, sums it up for the decider by code and cites, and records the decision as a `type: decision` note once the decider says | RFCs, Amazon |
| 10 | SB-7003 | W69 | Decide by consent | Steward | A proposal with `mode: consent` passes on its date unless someone consulted raised a reasoned objection; each objection goes back to the author to answer or amend | Sociocracy |
| 11 | SB-7004 | W69 | Decisions that come back | Decider | A decision's `revisit_by:` date or `revisit_if:` metric condition asks its decider to keep, change or retire it, with what has happened since; a decision with no decider is flagged | Decision logs |
| 12 | SB-7005 | W69 | Tell the people it affects | Decider, everyone | A decision or changed policy names who it `informs:`; they get a notice with **Got it**, the decider sees who has and hasn't, and the policy read share counts it | DACI, policy tools |
| 13 | SB-7006 | W69 | Problem briefs and team agreements | Steward | An issue can draft a one-page problem brief (what's wrong, the numbers, possible causes, options) from what the steward can open; a `type: agreement` between two teams sets a service level the brain measures on both scorecards | A3, internal SLAs |
| 14 | SB-7007 | W69 | The team health check | Team, steward | A quarterly check of eight plain statements rated green, amber or red, shown only as the team's totals from five answers or more, tracked on the scorecard; a red area proposes an issue | Atlassian, Spotify |
| 15 | SB-7101 | W70 | Controls | Admin, owner | A document with `type: control` (what it guards, its owner role, how often, and its evidence: a procedure's runs, a policy's reads, an access review, a document review) gets a status computed each period | Vanta, Drata |
| 16 | SB-7102 | W70 | Evidence as you go | Owner | A control whose evidence is missing near the period's end reminds its owner; once the period ends it proposes an issue and, after two periods, a risk | Vanta, Drata |
| 17 | SB-7103 | W70 | The evidence pack | Admin | For a period and a framework name, a signed pack listing each control's evidence by id, date and count, with no document text, for the admin to download and hand to an auditor | Vanta, Drata |
| 18 | SB-7104 | W70 | Is the system running? | Leader, admin | Per space and rolled up the tree, computed by code: metrics with owners and targets, goals with key results, meetings held, issues solved, procedures run on time, roles filled, risks reviewed, dates kept, controls met | EOS checkup |
| 19 | SB-7105 | W70 | Ask the records | Everyone | "Which vendors renew before March and cost over $10k?" is turned by the small tier into a filter the person sees, and code runs it over the records they can open, answering with a cited table | Notion, ClickUp |
| 20 | SB-7106 | W70 | Set up in an afternoon | Steward | A new space's home lists the parts it doesn't have yet and drafts each from what the brain already knows (roles from who's who, metrics from its sheets, the meeting day from the calendar, obligations from its contracts), as drafts the steward publishes | success.co, Trainual |

## W68 Strategy you can trace (epic E69, SB-6901 to SB-6907)

The goal is that everyone can see the plan, every piece of work shows which part of it it serves, and every number says why it moved and where it's heading.

### S68.1 Finish the week

**SB-6901 Work to a role from anywhere.** `@role:NAME` in the ask box (SB-5207's hint lists the roles the asker can see) sends the question to the role as SB-6702 does. A request's `to_role` (SB-4104) and a wait's `role` (SB-4504) resolve to the role's holders when they're needed, and follow the role when its holders change (SB-6705). `sb tree move|merge --plan` (SB-4806) lists the procedures with a `schedule:` and the roles that move with the space.
*Laws:* LAW-01, LAW-12. *Acceptance:* `@role:payroll-owner` in the ask box reaches the holder. A wait on a role shows for the new holder after a change. The fixture move lists one scheduled procedure and two roles.

**SB-6902 The meeting in a team's own words.** `/issue TEXT` in Slack, Mattermost and Teams raises an issue in the channel's space as **Raise an issue** does. A skill (SB-4601) may rename and reorder the agenda's six sections, never drop one. A wait overdue for 5 working days proposes an issue to the stewards once. `policy_read_share` and `found_nothing` join the brain's measures (SB-6602).
*Laws:* LAW-01, LAW-16. *Acceptance:* `/issue` in each fixture chat app files one issue. A skill renames "Headlines" to "News"; a skill that drops a section is refused by `sb agents lint`. An overdue wait proposes one issue, not one a week.

### S68.2 The plan

**SB-6903 The plan on one page.** A document with `type: strategy` in a space becomes its plan: front matter `owner`, `review_by`, and the body's sections Purpose, Values, Long-range target (with a year), This year's targets (each a short name and an optional metric) and This quarter's priorities. `ask.ParseStrategy` reads it as `ParseGoal` does; one plan per space, the newest published one wins and the older is listed for the owner. The space's home shows it first; "what's our strategy?" and "what are this year's targets?" cite it. A team's plan shows its department's plan above it.
*Laws:* LAW-01, LAW-24. *Acceptance:* the fixture company plan shows on the home with its five sections. A team member sees the department's plan above the team's. A second plan in one space is listed for the owner, not shown twice.

**SB-6904 Every goal traces up.** A goal, metric or project may name `supports: TARGET` (a target or priority of its space's plan or a parent's). `GET /v1/spaces/NAME/plan` shows each target with the goals, key results and projects under it and their status; a target with nothing under it and a goal that supports nothing are listed for the steward on the review list. A viewer who can't open a goal sees it counted (LAW-35).
*Laws:* LAW-24, LAW-35. *Acceptance:* the fixture plan shows two targets with their goals. A goal with no `supports:` is listed for the steward. A finance-only goal is counted for a viewer outside finance.

### S68.3 Numbers that talk and the year ahead

**SB-6905 Numbers that explain themselves.** A metric may set `formula:` over other metrics in its space or branch (`revenue = customers * revenue_per_customer`, `+ - * /` only, parsed and computed by code). The scorecard draws the tree; when a metric with a formula moves more than its usual range or turns red, code ranks each driver by its share of the change (by substitution, the method named) and shows the top three. Beside them, **That week** lists the decisions, incidents and updates published in the space that week, cited and labelled "happened at the same time; not shown to cause it". A driver the viewer can't open is counted, and its share isn't shown.
*Laws:* LAW-14, LAW-35. *Acceptance:* the fixture revenue drop ranks customers above revenue per customer with the shares the test computes. A finance-only driver is counted for others. **That week** never says a cause.

**SB-6906 Early warnings.** Each week, code computes a metric's pace (a straight line through the quarter's weeks so far, to the quarter's end) and its usual range (the middle 80% of its last 13 weeks). A metric on pace to miss its quarter target, or outside its usual range, warns its owner once (notify kind `goal`), with the method and the numbers. The scorecard shows the pace as a dotted line. A metric with fewer than 4 weeks of values gets no warning.
*Laws:* LAW-14. *Acceptance:* a fixture metric on pace to miss warns once, with its projected value. An out-of-range week warns once. Three weeks of values warn nothing.

**SB-6907 The yearly plan.** sb-space(5) `yearly_plan: MONTH-DAY` on a space with a plan drafts, on that day, next year's plan for its stewards: this year's targets with their metrics' trends, the business reviews (SB-6805), open risks, the year's decisions and published lessons (SB-4804), and a proposed plan on one page with the current one's sections. It's a draft (LAW-29) the stewards edit and publish as the new `type: strategy` note; nothing replaces the plan until they do.
*Laws:* LAW-14, LAW-29. *Acceptance:* the fixture company drafts a plan on its date with every section cited or counted. The current plan stays until the new one is published.

## W69 Decide and change (epic E70, SB-7001 to SB-7007)

The goal is that everyone knows who decides, a proposal always ends in a decision by a named person, and the people a decision affects know about it.

### S69.1 Who decides

**SB-7001 Who decides what.** A document with `type: decision-rights` in a space lists, per kind of decision (a short name and a sentence), the role that `decides`, the roles that must `agree`, those `consulted` and those `informed`. `GET /v1/spaces/NAME/decision-rights` shows the chart with the roles' holders; a kind with no decider or a decider role that's vacant (SB-6707) is listed for the steward. "Who decides discounts over 20%?" cites the row and names the holders. A team inherits its department's rows it doesn't set (as `Tenant.Effective` does).
*Laws:* LAW-01, LAW-24. *Acceptance:* the fixture chart answers "who decides discounts?" with the row and the holder. A team without its own row shows its department's. A vacant decider role is listed.

**SB-7002 Proposals that end in a decision.** A document with `type: proposal` (`decider` a person or role, `consulted` roles or people, `decide_by` a date, `kind` naming a decision-rights row, which fills the decider and consulted when they're left out) is opened by its author. The consulted get a queue item **Give input** that takes a comment on the proposal's sections (SB-4902) or "no comment"; at `decide_by` the decider gets a summary by code (who gave input, who didn't, each comment cited) and decides: **Agree**, **Decline** or **Rework** with a reason. Agree or Decline drafts a `type: decision` note linked to the proposal (SB-3702) that the decider publishes; Rework goes back to the author. An issue can be solved by a proposal's decision.
*Laws:* LAW-09, LAW-16, LAW-29. *Acceptance:* the fixture proposal asks two roles for input and summarises one comment and one silence for the decider. Nothing is published until the decider publishes it. A proposal with a `kind` takes its decider from the chart.

**SB-7003 Decide by consent.** A proposal with `mode: consent` (allowed only where its decision-rights row says `consent: true`) passes on `decide_by` unless someone consulted raised an objection with a reason. Each objection goes to the author to **Answer** or **Amend** (which restarts the window, at most 3 rounds); an unresolved objection on the date sends the proposal to the decider. A passed proposal is still published by its author as a decision note, which names that it passed by consent and how many were asked.
*Laws:* LAW-29, LAW-36. *Acceptance:* a fixture proposal with no objection passes on its date and drafts a decision note. One objection goes to the author; an amend restarts the window. A fourth round goes to the decider.

**SB-7004 Decisions that come back.** A decision note may set `revisit_by:` (a date) or `revisit_if:` (a metric and a condition, `churn > 3%`, checked by code at each computation). When it comes due, the decider (or the role's holder) gets **Keep**, **Change** (opens a proposal from it) or **Retire** (SB-2801), with what's been published since that cites it or the same topic. The review list shows decisions with no decider and decisions past their date.
*Laws:* LAW-14, LAW-26. *Acceptance:* a fixture decision with `revisit_if: churn > 3%` asks its decider once when the metric crosses. **Change** opens a proposal. A decision with no decider is listed.

### S69.2 Change and teams

**SB-7005 Tell the people it affects.** A decision or policy may name who it `informs:` (roles, spaces or people), or take them from its decision-rights row. When it's published, each gets a notice (notify kind `policy`) with the decision's summary and **Got it**. The decider sees who has and hasn't, by count for a space of more than 20 people; a policy's `policy_read_share` counts the same acknowledgements (SB-4103). Only people who can open the decision are told; the others are counted for the decider.
*Laws:* LAW-01, LAW-15. *Acceptance:* the fixture decision tells one role and one team. The decider sees 3 of 5 confirmed. A person who can't open it isn't told and is counted.

**SB-7006 Problem briefs and team agreements.** On an issue, **Draft a brief** drafts one page for the steward from what they can open: the issue, the metrics it touches with their numbers (code), possible causes drawn from cited documents and marked as suggestions, options, and the questions still open. The steward edits it, and it can become a proposal. A document with `type: agreement` between two spaces (`from`, `to`, a request category and a first-reply or done-within time) is measured by code from the requests between them (SB-4507) and shows on both spaces' scorecards.
*Laws:* LAW-14, LAW-28, LAW-29. *Acceptance:* a fixture issue drafts a brief with every number computed and every cause cited and marked. An agreement of 2 working days shows red on both scorecards when the fixture misses it.

**SB-7007 The team health check.** sb-space(5) `health_check: quarterly` sends each member, at the start of a quarter, eight plain statements (the work is clear, we can ask for help, we deliver what we say, we learn from mistakes, we have what we need, meetings are worth it, decisions are clear, I'd recommend this team) to rate green, amber or red, with an optional comment kept only as part of a team's count. The space's scorecard shows each statement's totals and trend only from 5 answers or more, never per person; the stewards see the totals, and a statement mostly red proposes an issue. Only "answered this quarter" is kept per person.
*Laws:* LAW-30, LAW-36. *Acceptance:* a fixture team of 6 with 5 answers shows totals. 4 answers show "not enough answers yet". The store holds no person's ratings.

## W70 Prove it runs (epic E71, SB-7101 to SB-7106)

The goal is that the company can show an auditor its controls work without a scramble, a leader can see where the operating system has stopped running, and a new team gets it running in an afternoon.

### S70.1 Controls and evidence

**SB-7101 Controls.** A document with `type: control` (`owner` a role, `every` month, quarter or year, `frameworks` as free text such as `SOC 2 CC6.1`, and `evidence` naming one or more of: `procedure: DOC` runs completed, `policy: DOC` read share at or above a level, `access_review` completed (SB-3504), `review: DOC` marked reviewed) is a control. Each period, code computes its status (met, missing, partial) from the brain's own records. `GET /v1/spaces/NAME/controls` lists them; the owner sees why one is missing.
*Laws:* LAW-14, LAW-15. *Acceptance:* the fixture control with a quarterly procedure is met after one completed run and missing without. A policy read at 60% against a 90% level is partial.

**SB-7102 Evidence as you go.** Two weeks before a period ends, a control still missing evidence reminds its owner once (notify kind `due`) with what's left. After the period ends missing, it proposes an issue to its space's stewards; missing two periods running, it proposes a risk (SB-6804). A control's owner role vacant goes to the stewards (SB-6707).
*Laws:* LAW-15. *Acceptance:* the fixture reminds two weeks before, once. A missed period proposes one issue, two propose one risk.

**SB-7103 The evidence pack.** `GET /v1/admin/evidence?framework=NAME&from=&to=` and `sb evidence export` make a pack for the period: each control naming that framework, its status per period, and each piece of evidence by id, date, who did it (role holders by email, as the audit log already records) and counts, with no document text. It's signed with `audit.Signer.SignDocument` (SB-4707) and checks with `sb evidence verify`. Only an admin can make one.
*Laws:* LAW-07, LAW-15. *Acceptance:* the fixture pack lists two controls with their runs and verifies. A pack holds no text from any document. A non-admin is refused.

### S70.2 The system's own health

**SB-7104 Is the system running?** `GET /v1/spaces/NAME/operating` and a section on the space's home show, computed by code for the last quarter: metrics with an owner and a target, goals with key results, goals that trace to the plan, meetings held against weeks, issues solved, procedures run on schedule, roles filled, risks reviewed on time, obligations kept, controls met, and, where it's on, health-check answers. Each is a share with its count; a department sees its teams as rows. The leader's week (SB-4503) and the admin's week (SB-5006) quote the parts that fell. Nothing names a person.
*Laws:* LAW-24, LAW-30, LAW-35. *Acceptance:* the fixture team shows 3 of 4 meetings held and 1 of 2 roles filled. A department sees both teams. No row names a person.

**SB-7105 Ask the records.** A question about records ("which vendors renew before March and cost over $10k?", "risks owned by finance with impact 4 or more") is turned by the small tier (SB-4405) into a filter over record types and their front-matter fields, shown to the person above the answer ("vendors where renewal < 2027-03-01 and annual_cost > 10000"). Code runs it over the records the person can open and answers with a table (SB-4307), each row cited; a record they can't open is counted. A filter the code can't run is said, never guessed. `GET /v1/records?type=&where=` takes the filter directly.
*Laws:* LAW-01, LAW-14, LAW-35. *Acceptance:* the fixture question gives the two vendors with their cites and shows its filter. A finance-only vendor is counted for others. A field that doesn't exist says so.

**SB-7106 Set up in an afternoon.** A space's home shows **Get set up**: the parts it doesn't have (a plan, metrics, a meeting day, roles, procedures, obligations, decision rights) and, for each, **Draft it**, which drafts a starter from what the stewards can open: roles from who's who (SB-3906) and the owners of its documents, metrics from the columns of its sheets and the brain's own counts, the meeting day from a recurring calendar event (SB-4202), obligations and contract dates from its contracts (SB-6801), procedures from documents `sop-steps` answers from. Each is a draft note (LAW-29) marked as AI-written (LAW-28) that a steward edits and publishes; nothing is set up until they do.
*Laws:* LAW-28, LAW-29. *Acceptance:* the fixture empty space lists six missing parts and drafts three roles and two metrics from its documents, each marked. Nothing is published until a steward publishes.

## What we leave out

- **A model writing the strategy.** The yearly plan is drafted from the year's own records, and a steward writes the plan; the brain never sets a target.
- **Causes from a model.** Driver contributions are arithmetic; the week's events are shown as context, labelled as not causes.
- **Voting.** A proposal is decided by its decider, or passes by consent; there's no majority vote.
- **Scoring people.** The health check counts a team; the operating section counts spaces (LAW-30).
- **A built-in compliance catalogue.** Controls name frameworks as free text; the brain doesn't ship SOC 2 or ISO 27001 control text, test cloud infrastructure, or replace a GRC tool.
- **Holding an off-site.** The yearly plan is a draft for the people who meet; the brain doesn't run workshops.
- **The trademarks.** No Rocks, V/TO, Level 10, RAPID, Holacracy or Squad Health Check names; the ideas under plain ones.

## Decisions for the user

Decided by the user 2026-11-29: every recommended option.

1. **Scope and order.** *Recommended:* all three waves, all twenty tickets, in the order W68, W69, W70. *Other:* W69 first (decisions touch everyone), or W68 and W69 only.
2. **Numbers that explain and forecast (SB-6905, SB-6906, rule 22).** *Recommended:* computed only by code (a formula's drivers by substitution, a straight-line pace, a usual range of the middle 80% of 13 weeks), with the week's events shown beside as context labelled as not causes. *Other:* leave out the week's events; or let the small tier write a short explanation, marked as AI-written.
3. **Proposals (SB-7002, SB-7003).** *Recommended:* a named decider always decides, the input window is the author's `decide_by` (5 working days if left out), and consent is allowed only where the decision-rights row says so, at most 3 rounds of objections. *Other:* no consent mode; or consent everywhere a proposal asks for it.
4. **The team health check (SB-7007, LAW-36).** *Recommended:* off until a space turns it on, quarterly, eight fixed plain statements, totals shown from 5 answers or more, only "answered this quarter" kept per person. *Other:* leave it out; or let a skill change the statements.
5. **Controls and evidence (SB-7101 to SB-7103).** *Recommended:* evidence only from the brain's own records (runs, reads, access reviews, review marks), frameworks as free text, a signed pack for admins with no document text. *Other:* also accept a document a person attaches as evidence; or ship a SOC 2 starter set of controls as an example.
6. **Ask the records (SB-7105).** *Recommended:* the small tier writes the filter, the person sees it, code runs it as them. *Other:* only fixed filters on each register's page, no model in the loop.
7. **Set up in an afternoon (SB-7106).** *Recommended:* drafts from what the brain already knows, each marked as AI-written and published by a steward. *Other:* static templates from `examples/` only.

## Still open from earlier waves

- **SB-6501 to SB-6504** need real Box, Dropbox, GitLab and Zendesk accounts; `sb prove` makes each one run.
- **SB-5901** needs a real Microsoft 365 tenant, and **SB-6201** and **SB-6204** a real Atlassian site.
- **SB-1605** and **SB-2601** need a run on a real Linux VM.
- **SB-903** and **SB-908** need a real GCP project.
- **Mattermost (SB-2005, SB-2105, SB-2603)** has been tested against a fake server only.
- **LAW-23** stays red while E13 portfolio grants are parked (Q-01).

## Sources

- [Scaling Up Scoreboard](https://scalingup.com/software/), [Scaling Up on strategic planning](https://coaches.scalingup.com/blog/what-is-strategic-planning), [One-page strategic plan template (Taskade)](https://www.taskade.com/templates/strategic-plan/one-page-strategic-plan)
- [EOS Organizational Checkup](https://eosworldwide.com/checkup), [Ninety's Org Assessment](https://help.eos.ninety.io/en/articles/14062622-measuring-your-six-key-components-with-the-org-assessment), [success.co Organizational Checkup](https://www.success.co/docs/guides/organizational-checkup)
- [WorkBoard agents](https://workboard.com/what-are-agents), [WorkBoard for business leaders](https://www.workboard.com/solutions/business-leaders)
- [Mixpanel metric trees](https://mixpanel.com/blog/mixpanel-metric-trees/), [Mixpanel on root-cause analysis](https://mixpanel.com/blog/root-cause-analysis-data-analytics), [Pigment Analyst Agent](https://pigment.com/ai/analyst-agent), [Pigment on variance analysis](https://www.pigment.com/blog/variance-analysis-explained), [KPI trees (Mooncamp)](https://mooncamp.com/glossary/kpi-tree)
- [RACI vs DACI vs RAPID (Centercode)](https://www.centercode.com/blog/raci-vs-daci-vs-rapid), [RAPID (ideaplan)](https://www.ideaplan.io/glossary/rapid-framework), [Decision logs (monday.com)](https://monday.com/blog/project-management/decision-log/)
- [An RFC without a deadline and a decider is just a long email](https://buttondown.com/critical-path/archive/an-rfc-without-a-deadline-and-a-decider-is-just-a/), [RFCs and design docs (The Pragmatic Engineer)](https://blog.pragmaticengineer.com/rfcs-and-design-docs/), [AWS ADR process](https://docs.aws.amazon.com/prescriptive-guidance/latest/architectural-decision-records/adr-process.html), [Amazon's narratives (AWS Startups)](https://aws.amazon.com/blogs/startups/startup-advice-how-to-write-a-narrative)
- [Comparing decision-making methods (Corporate Rebels)](https://www.corporate-rebels.com/blog/comparing-decision-making-methods), [Holacracy glossary](https://holacracy.org/glossary), [Beyond consensus (Holacracy)](https://holacracy.org/blog/beyond-consensus)
- [Atlassian Team Health Monitor](https://www.atlassian.com/team-playbook/health-monitor), [Health checks for agile teams (Scrum.org)](https://www.scrum.org/resources/blog/health-checks-agile-teams)
- [Vanta vs Drata](https://vanta.com/compare/drata), [Drata Q1 2026 product updates](https://drata.com/blog/product-updates-2026-q1)
