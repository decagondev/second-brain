---
title: Serve Customers Directly; Run the Money; One Workforce; Make It Solid
summary: Concept for W86 to W89 (accepted 2026-12-02). Twenty features, then a hardening wave. First customers served straight from the company's cleared knowledge (a help page that answers at any hour, a customer's own requests behind a signed link, a person one click away, every customer language, and replies the support agent sends itself only under a signed grant it loses on a slip). Then the money (the ledger read from QuickBooks and Xero, the month closed on a checklist code checks, every variance explained with its evidence, cash ahead by arithmetic, spending asked for and decided in one place, bills checked before a person approves them, and no agent ever moving money). Then one workforce of people and agents (joiners, movers and leavers from the HR system moving roles and handovers, time off moving cover, knowledge that rests on one person found, one plan for every seat, a path for a new holder to learn the role and a hiring kit drawn from the role). Then W89 makes it solid (no flaky test, fresh eyes on the new surfaces, crash safety, the narrowings of W83 to W85 finished, write tools ready for real vendors, speed budgets, and the manual and coverage kept honest). No new service, store or Go module; one new read-only adapter on the standard library.
---

# Serve customers directly; run the money; one workforce; make it solid

| Version | Date | Owner | Status | Related |
|---|---|---|---|---|
| 0.2 | 2026-12-02 | Platform lead | Accepted by the user 2026-12-02, with every recommended decision | [Principles](01-principles.md) · [29-jobs-reach-run.md](29-jobs-reach-run.md) · [31-close-prove-team.md](31-close-prove-team.md) · [32-team-customers-drills.md](32-team-customers-drills.md) · [PRD waves](03-prd.md#waves) |

## Summary

W83 to W85 are built and pushed (`1a87fea3`, `a8e05398`, `98baa929`; site `8f5ab91a`). The team is on people's screens and the operator's morning, every request carries a promise, staffing starts from a department template, waits are named by procedure step, a delegate is picked from a list and a successor can get a handover brief. The staff finds what was promised to customers and keeps it, shows each account whole, briefs a renewal ahead and drafts customer words only from knowledge cleared for customers (LAW-45). Drills run bad weeks through a sealed copy of the staff (LAW-46), changes are replayed before they're decided, and demand ahead is forecast by arithmetic.

The user's goal is still an automated company operating system with an AI agent for every job, built on the second brain's knowledge. This round looks for the biggest gaps left against that goal, not for loose ends; the loose ends of W83 to W85 go to the hardening wave, W89, which the user asked for after the features.

Three gaps stand out:

1. **Customers still wait for a person for every answer.** W84 made sure customer words come only from cleared knowledge, but a person drafts and sends every one. Customers can't ask the company anything themselves, can't see their own requests and promises, and a support agent that has answered the same cleared question correctly a hundred times still waits for a tap.
2. **The staff doesn't run the money.** The accounting connector (SB-1105) reads the chart of accounts, budgets and reports for metrics, and nothing more. Nobody closes the month on a checklist, explains a variance with its evidence, forecasts cash, checks a bill against its contract, or answers "can I buy this?" in one place. And nothing yet says, as a law, that an agent never moves money.
3. **People and agents are planned apart.** The HR system (SB-1104) is read for records, but a promotion, a move or a leaver still has to be retyped as a holder change, a handover and a delegate. Time off doesn't move cover unless it's in a calendar. The staffing plan counts agents; the people seats live somewhere else. A new person in a role learns it the hard way, while a new agent gets an induction pack.

Three feature waves, twenty tickets: **W86 Serve Customers Directly**, then **W87 Run the Money**, then **W88 One Workforce**. Then **W89 Make It Solid**, seven tickets.

## What others do, December 2026

| Product | What it does that matters here |
|---|---|
| **Intercom Fin, Sierra, Zendesk AI agents** | Customer-facing agents that resolve questions from approved content around the clock, in the customer's language, hand over to a person with the conversation, and report resolutions and their cost. |
| **Numeric, Rillet and other close tools** | The month-end close as a checklist with automatic checks against the ledger, and variances explained with the transactions behind them. |
| **Ramp and Brex** | Spend requests routed to the right approver against budget, and bills matched to contracts and purchase orders before anyone approves them. |
| **Pigment, Workday Adaptive Planning** | A driver-based cash forecast and one workforce plan joining headcount, cost and demand. |
| **Rippling and HiBob** | Joiners, movers and leavers in the HR system driving everything downstream: access, equipment, approvals and handovers. |

**What they agree on:** let customers serve themselves from approved content with a person always reachable; close the books on a checklist the system checks; route spend to the right person with the evidence attached; forecast cash and headcount from drivers; and let the HR system's changes flow through the company.

**Where we differ, on purpose:**

- **An agent speaks to a customer only under a signed grant it can lose** (LAW-47 proposed). Every claim cites cleared knowledge or the customer's own thread, the first two weeks are tapped by a person, then sampled, and a slip pauses the grant and tells its decider.
- **No agent moves money** (LAW-48 proposed). The staff reads the ledger, checks, explains and drafts; paying, approving a bill, refunding and changing bank details stay with a person in the ledger itself.
- **Forecasts are arithmetic you can check.** Cash ahead and the workforce plan are computed by code with their inputs shown; a model words a variance's causes but code finds them, and an uncited cause is dropped.
- **People are never scored.** Payroll is read as a department's monthly total from the ledger, never per person; a learner's progress is their own; a hiring kit reads no candidate data (LAW-44).
- **HR changes are proposals.** A move in the HR system proposes the holder change, handover and cover; a steward confirms. The HR system's pay, reasons and personal fields are never read.

## Keeping it small

Rules 1 to 31 from earlier waves still apply. Two more:

32. **An agent speaks to a customer only under a signed grant, from cleared knowledge, with a person one click away** (LAW-47 proposed). The help page and the customer link answer only from documents cleared for customers (rule 30) and, behind a link, that customer's own tickets and mail. A reply the support agent sends itself needs a decider's signed grant (SB-7401) scoped by topic, account, volume and hours; it passes the citation check, the rules and the second check first; every answer offers a person; and the grant pauses itself on a slip.
33. **No agent moves money** (LAW-48 proposed). No tool an agent can call pays, transfers, approves or rejects a bill, issues a refund or credit, or changes a bank or payee detail. A tool declaring the effect `money` is refused by the tool bus, failed by `sb agents lint`, and can't be named in a grant.

No new service the cell must run (the help page is served by `sb-api`), no new store, no new third-party Go module. The one new adapter, Xero, is read-only on the standard library (ADR-0027 proposed).

## The twenty features

| # | Ticket | Wave | Feature | For | What it does | Seen in |
|---|---|---|---|---|---|---|
| 1 | SB-8701 | W86 | A help page that answers | Customer, steward | A public help page and an embeddable widget answer customers at any hour, only from knowledge cleared for customers, with steps and sources shown and a person offered when nothing covers the question | Intercom Fin |
| 2 | SB-8702 | W86 | A customer's own requests | Customer, support | A signed link sent in a reply lets a customer see their open tickets, promised times and the commitments made to them, and ask about them | Customer portals |
| 3 | SB-8703 | W86 | A person one click away | Customer, support holder | Every answer offers a person; it's offered first when nothing cleared covers the question, the customer asks twice, is angry or names a legal word, and the handover carries the conversation and a cited case summary | Sierra |
| 4 | SB-8704 | W86 | Every customer language | Customer, steward | A question in any of the cell's languages finds cleared knowledge in every language, is answered in the customer's language with translation marked, and approved translations are cited first | Zendesk AI agents |
| 5 | SB-8705 | W86 | Replies sent under a grant | Decider, support holder | A signed grant lets the support agent send replies itself within topics, accounts, volume and hours; every reply checked first; 14 days of taps, then 1 in 10 sampled (LAW-47 proposed) | Fin, Sierra |
| 6 | SB-8706 | W86 | Lose it on a slip | Decider, operator | A complaint, an edited or retracted reply, rejected samples or reopened tickets pause the grant and tell its decider; one switch stops every customer-facing answer | Autonomy you earn |
| 7 | SB-8707 | W86 | How customers are served | Support holder, operator | Answered, handed over and why, sent, held, sampled, reopened, time to first answer and cost per resolution, by topic; gaps become drafted cleared answers | Resolution reporting |
| 8 | SB-8801 | W87 | The ledger, read | Finance holder | QuickBooks read further (bills, invoices, reconciliation status, totals by class) and a Xero adapter reading the same, read-only, with no account numbers | Ledger sync |
| 9 | SB-8802 | W87 | Close the month | Finance head, finance holder | A built-in month-end close the finance head runs, each step checked by code against the ledger, its days on the scorecard and its waits on the flow | Numeric |
| 10 | SB-8803 | W87 | Every variance explained | Finance holder, head's holders | Budget and last year against actual by account and department; each variance over the threshold gets causes found by code and worded with cites | Rillet |
| 11 | SB-8804 | W87 | Cash ahead | Finance head, operator | Thirteen weeks of cash by arithmetic from invoices, bills, contracts, payroll totals and decided hires, its lowest week on the operator's morning | Pigment |
| 12 | SB-8805 | W87 | Ask to spend | Anyone, decider | "Can I buy this?" through the front door: budget left, the vendor and its contract, what's already paid for and who decides, drafted as a proposal; the purchase stays with the asker | Ramp |
| 13 | SB-8806 | W87 | Bills checked before they're approved | Finance holder | Each open bill matched to its vendor, contract price and decided request; duplicates and overcharges flagged with a promised time; approval stays in the ledger | Brex |
| 14 | SB-8807 | W87 | No agent moves money, and what each department costs | Everyone, head's holders | LAW-48 proposed over every tool, and each space's spend from the ledger, its vendors and its AI staff on its home | Spend by department |
| 15 | SB-8901 | W88 | Joiners, movers and leavers | Steward, holder | Changes in the HR system proposed as holder changes, handover asks, a first week, capture before leaving and delegations ended | Rippling |
| 16 | SB-8902 | W88 | Time off moves cover | Holder, head's holder | Time off from the HR system (dates only) moves cover and the promise clock, and a role nobody covers is flagged a week ahead | HiBob |
| 17 | SB-8903 | W88 | Knowledge that rests on one person | Steward, holder | Each role's duties and procedures whose every source is its holder, flagged with capture and a drill proposed | Continuity planning |
| 18 | SB-8904 | W88 | One workforce plan | Steward, decider, operator | Every seat, person or agent, against demand ahead, with cost by arithmetic and people requisitions beside agent hires, read by quarterly planning | Workday Adaptive Planning |
| 19 | SB-8905 | W88 | Learn the role | New holder | A path through the role from the brain, each part cited, with self-checks code marks; progress is the learner's own | Enablement |
| 20 | SB-8906 | W88 | Hire a person well | Hiring manager | A decided requisition gets a hiring kit from the role: description, questions tied to duties and a work sample; no candidate data | Structured hiring |

## W86 Serve customers directly (epic E87, SB-8701 to SB-8707)

The goal is that customers get answers straight from the company's cleared knowledge at any hour and in their language, see their own requests, reach a person in one click, and the support agent replies itself only under a signed grant it loses on a slip.

### S86.1 Answers for customers

**SB-8701 A help page that answers.** sb-cell(5) `help:` (off by default) names the spaces whose cleared knowledge it may use, its languages and its wording. `sb-api` serves `GET /help`, an embeddable `GET /help/widget.js`, and `POST /v1/help/ask`, which answers as the `customer` principal: retrieval only over documents cleared for customers (SB-8505) in those spaces, steps and sources streamed and no text before the citation check (LAW-34), cites as links to the cleared article. There's no session and no memory; the browser keeps the conversation for 30 minutes. Questions are rate-limited per address and per cell (SB-2305, `ERATE`) and screened for suspect input (SB-5101). When nothing cleared covers the question, the answer says so and offers a person (SB-8703).
*Laws:* LAW-09, LAW-14, LAW-34, LAW-45, LAW-47 (proposed). *Acceptance:* the fixture help page answers "how do I export to CSV?" from the cleared export article with its cite. A question only an internal runbook covers gets "I don't know" and a person. The 61st question in a minute from one address gets `ERATE`. With no `help:` block, `/help` is 404.

**SB-8702 A customer's own requests.** A person replying to a ticket or mail can add a signed link (HMAC under the cell's key, one customer account, 7 days, revocable, `POST /v1/spaces/NAME/customer-links`). Behind it the help page shows that account's open tickets and their promised times (SB-8404) and the commitments a holder marked **Tell the customer** when confirming (SB-8501), and answers questions about them from cleared knowledge and that account's own tickets and mail only (rule 30). Opening a link is audited; nothing else is kept.
*Laws:* LAW-07, LAW-14, LAW-35, LAW-45, LAW-47 (proposed). *Acceptance:* beta-freight's link shows its 3 open tickets and the export commitment due 4 December. Nothing of gamma-parts ever appears. An expired or revoked link shows the plain help page.

**SB-8703 A person one click away.** Every answer offers **Talk to a person**. It's offered first when nothing cleared covers the question, the customer asks the same thing twice, code's word list or the small tier finds anger or a legal word (cancel, refund, lawyer, complaint), or the account has a renewal warning (SB-8504). The handover makes a ticket through the support desk tool (SB-7604; a queue item in the support space until its real-vendor run) with the conversation and a case summary whose internal lines are marked **Internal: don't send** (SB-8506), starts the role's promise (SB-8404) and tells the customer the time.
*Laws:* LAW-14, LAW-38, LAW-45, LAW-47 (proposed). *Acceptance:* the fixture customer who asks twice to cancel is offered a person first; support's queue gets the conversation and a cited summary, and the customer sees "a person will answer within 8 working hours".

**SB-8704 Every customer language.** A help question in any of the cell's `languages` (SB-6103) is matched against cleared knowledge in every language; the answer is written in the customer's language, and passages the model translated are marked (SB-6105). A steward may publish an approved translation of a cleared note (front matter `translation_of:`), which is cited before a machine translation.
*Laws:* LAW-14, LAW-28, LAW-45. *Acceptance:* a German question finds the English export article and answers in German, marked translated. Once a German translation is cleared, it's cited instead.

### S86.2 Replies the agent sends

**SB-8705 Replies sent under a grant.** A decider may sign a grant (SB-7401, SB-7602) letting the support-ticket agent (SB-6505) send replies itself, scoped by topic (cleared spaces or tags), account (none with a renewal warning), a daily volume and hours. Before a reply goes, code checks that every claim cites cleared knowledge or the customer's own thread (LAW-45), the rules (SB-7201) and the second check (SB-7404) pass, no handover trigger fired (SB-8703), and no person replied on that ticket in the last 24 hours. For 14 days of probation each reply waits for a person's tap; after that, 1 in 10 sent replies is sampled into the holder's queue. LAW-47 proposed, with a law test over every customer-facing path.
*Laws:* LAW-14, LAW-15, LAW-39, LAW-40, LAW-45, LAW-47 (proposed). *Acceptance:* under the fixture grant for "exports", the export reply waits for a tap in probation and is sent after it. A reply that would lean on the internal runbook is held for a person. A reply to an account with a renewal warning is held.

**SB-8706 Lose it on a slip.** The grant pauses itself, as autonomy is lost on a slip (SB-7402), when a customer answers a sent reply with a complaint, a person edits or retracts a sent reply, two samples are rejected in a week, or the reopen rate passes the grant's limit; its decider is told with the evidence and decides whether to resume. A kill switch scope `customers` (LAW-10) turns every customer-facing answer and reply into "a person will reply" within a minute, and drafts not yet sent are held (SB-7704).
*Laws:* LAW-10, LAW-39, LAW-41, LAW-47 (proposed). *Acceptance:* two rejected samples pause the fixture grant and tell the decider. `sb kill customers` turns the help page to "reach a person" and holds the queued replies.

**SB-8707 How customers are served.** `GET /v1/spaces/NAME/customers/served` and a screen for support's holder and operators show, by code and by topic: questions answered on the help page, handed to a person and why, replies sent, held, sampled and rejected, reopened, time to first answer, and the cost per resolution beside the minutes people spent (SB-7705). It never ranks a customer or a person (LAW-44). Questions with nothing cleared and handovers feed what customers keep asking (SB-8507), whose monthly draft is now written by the `sop-steps` agent from what people replied, for a holder to edit and a steward to publish.
*Laws:* LAW-14, LAW-35, LAW-44, LAW-45. *Acceptance:* the fixture month shows 120 answered, 14 handed over (6 with nothing cleared), 30 sent, 3 held and none rejected; the 6 come back as a drafted cleared answer.

## W87 Run the money (epic E88, SB-8801 to SB-8807)

The goal is that finance work runs on the AI staff: the books closed on a checklist code checks, every variance explained with its evidence, cash forecast by arithmetic, spending asked for and decided in one place, bills checked before a person approves them, and no agent ever moving money.

### S87.1 The books

**SB-8801 The ledger, read.** The QuickBooks connector (SB-1105) also reads open bills and invoices (vendor or customer, amount, dates, status), each bank account's last reconciled date, and monthly totals by account and class or department. A Xero adapter (ADR-0027 proposed, standard library, OAuth 2 like the others) reads the same shape. Declared fields only (sb-connector(3)): account, routing and card numbers, tax ids and per-person payroll lines are never read. Both are built against recorded fakes; real runs stay In review until there are accounts.
*Laws:* LAW-03, LAW-07, LAW-09, LAW-19. *Acceptance:* the fixture QuickBooks gives 14 open bills, two bank accounts reconciled to 31 October and totals by class; the Xero fake gives the same shape. No chunk holds an account number (a LAW-07 law test).

**SB-8802 Close the month.** A built-in `month-end-close` procedure (SB-6703, SB-7202) for a finance space, each step checked by code against the ledger: every bank account reconciled through the month's end, no uncategorised transactions, the month's bills and invoices entered, accruals for contracts' key dates (SB-6801) drafted for the holder, and the books locked. The finance head runs it from the first working day; each step shows its check passing or the items failing it. The close's working days go on finance's scorecard (SB-6601) and its waits on the flow (SB-8406). The agent posts nothing (LAW-48).
*Laws:* LAW-14, LAW-39, LAW-43, LAW-48 (proposed). *Acceptance:* the fixture November close shows the bank reconciled, 3 uncategorised transactions failing step 2 with their ids and accruals drafted for 2 contracts, and closes on working day 4.

**SB-8803 Every variance explained.** After a close, code compares each account's and department's actual with its budget and the same month last year. Each variance over the space's threshold (default 10% and $1,000) gets its likely causes found by code (a vendor's new bills, a contract's key date, a decided hire, a project's start, a binding decision; matched by vendor, date and space), worded by the model with every cause cited (LAW-43); an uncited cause is dropped and a variance with none found says so. The lines go into the monthly business review (SB-6805) and the numbers that explain themselves (SB-6905).
*Laws:* LAW-14, LAW-35, LAW-43. *Acceptance:* the fixture software spend, 32% over budget, is explained by the observability contract signed 3 November, cited. A variance with no cause found says "no cause found in the brain".

**SB-8804 Cash ahead.** A 13-week cash forecast by code: today's cash total (never an account number), invoices by due date adjusted by each customer's own past lateness, bills by due date, recurring costs from the vendor register and contracts, payroll as each department's monthly total in the ledger, and decided hires' cost (SB-8304). It's shown week by week with every input. The lowest week and the runway go on the operator's morning (SB-7305), and an early warning (SB-6906) fires when the lowest week falls under the space's floor.
*Laws:* LAW-14, LAW-35, LAW-44. *Acceptance:* the fixture forecast's lowest week is 12 January at $84,000, with its inputs. A floor of $100,000 raises a warning on the operator's morning.

### S87.2 Spending

**SB-8805 Ask to spend.** Anyone asks to spend through the front door (SB-7905): "can I buy 10 seats of a design tool for $4,800 a year?" Code finds the department's budget left in the ledger, the vendor in the register (SB-6803) and any contract with its dates, what the company already pays for in that category, and who decides at that amount (SB-7001). A proposal (SB-7002) with all of it, cited, goes to the named decider; the decision goes back to the asker, and the purchase stays theirs to make.
*Laws:* LAW-14, LAW-35, LAW-39, LAW-48 (proposed). *Acceptance:* the fixture request finds $6,200 left, a contract for a similar tool and the finance lead as decider; the decision reaches the asker.

**SB-8806 Bills checked before they're approved.** Each open bill is matched by code to its vendor in the register, its contract's price and dates, and a decided spend request (SB-8805). A likely duplicate (same vendor and amount within 7 days), a price above the contract, a vendor not in the register or a bill nobody decided becomes a work item for the finance holder with a promised time (SB-8404). Approving and paying stay in the ledger, with a person.
*Laws:* LAW-14, LAW-38, LAW-48 (proposed). *Acceptance:* the fixture flags one duplicate bill and one 15% above its contract. A matching bill shows "matches contract and request".

**SB-8807 No agent moves money, and what each department costs.** LAW-48 proposed: no tool an agent can call pays, transfers, approves or rejects a bill, issues a refund or credit, or changes bank or payee details. Tools declare effects (sb-agents(7)); one declaring `money` is refused by the tool bus, failed by `sb agents lint` and can't be named in a grant, with a law test over the whole catalogue and a crafted MCP tool. Each space's home shows what it costs: the ledger's spend for its class or department, its top vendors, and its AI staff (SB-7705).
*Laws:* LAW-39, LAW-42, LAW-44, LAW-48 (proposed). *Acceptance:* a company MCP tool declaring a payment is refused and audited. The fixture finance home shows $212,000 this quarter, its top vendors and its AI staff's $1,140.

## W88 One workforce (epic E89, SB-8901 to SB-8906)

The goal is that people and the AI staff are one workforce: changes in the HR system move roles, cover and handovers without retyping, one plan shows every seat, no role's knowledge rests on one person unseen, and a new holder learns the role from the brain.

### S88.1 People changes

**SB-8901 Joiners, movers and leavers.** The HR system (SB-1104, BambooHR, read-only) is read daily for changes to job title, department, manager, start date and end date; pay, reasons and personal fields are never read. Code turns each change into proposals a steward confirms: a joiner as a role's holder with their first week (SB-8005); a mover's old role asking for a handover (SB-8407) and their new role; a leaver's capture before they leave (SB-8206) starting on the date the change is seen, and their delegations and grants ended on the last day (LAW-12). Directory access stays with SCIM.
*Laws:* LAW-12, LAW-30, LAW-37, LAW-44. *Acceptance:* the fixture mover from support to finance on 15 December brings a handover ask, a new holder for accounts payable and a replaced delegate. A leaver's capture starts the day their end date appears.

**SB-8902 Time off moves cover.** Time off from the HR system (dates only, never the kind or reason) feeds cover while you're away (SB-8004) alongside calendars (SB-8202). While a holder is away the promise clock nudges their delegate instead (SB-8404), and a role nobody covers for those dates is flagged to its head's holder a week ahead (SB-8603's single cover, now with dates).
*Laws:* LAW-35, LAW-38, LAW-44. *Acceptance:* the fixture accounts-payable holder away 22 to 31 December with no delegate is flagged on 15 December; with a delegate, the nudges go to them.

**SB-8903 Knowledge that rests on one person.** For each role, code finds the duties, procedures and answers whose every source, edit and steward reply comes from its holder alone (owners, `asked_by`, `edited_by`, replies), flags the role with the items, and proposes capture (SB-8206) and a "holder leaves" drill (SB-8601). It counts roles; the holder sees their own list and nobody is ranked (LAW-44).
*Laws:* LAW-14, LAW-35, LAW-44. *Acceptance:* the fixture legal role has 4 of 6 duties resting on its holder, with capture proposed. A role whose duties have two authors isn't flagged.

### S88.2 One plan

**SB-8904 One workforce plan.** Each department's seats in one plan: roles held by people, agents (SB-7506) and empty seats; demand ahead against hands (SB-8605); decided agent hires and the people requisitions a steward adds (a document with front matter); and cost by arithmetic (the ledger's payroll total for the department, never per person, plus the agents' cost). Quarterly planning (SB-8104) and where to hire (SB-8007) read it, and a change is replayed (SB-8604) before it's decided.
*Laws:* LAW-14, LAW-35, LAW-44, LAW-46. *Acceptance:* the fixture finance plan shows 4 people seats, 3 agents, an empty seat, January demand past its hands, and a proposed agent hire with its replay.

**SB-8905 Learn the role.** A person who becomes a role's holder gets a path through it: the role's description, duties, procedures, binding decisions (SB-8006), the last holder's handover and what the role relies on (SB-8003), in order, each part cited. After each part a self-check asks questions the model drafted from the cited passages; code marks each answer against its passage, as the agents' knowledge check does (SB-7902). Progress is the learner's own: their manager sees nothing unless the learner shares "finished".
*Laws:* LAW-01, LAW-14, LAW-30, LAW-44. *Acceptance:* the fixture new accounts-payable holder gets 6 parts and 12 questions, each cited. Their manager sees no progress until it's shared.

**SB-8906 Hire a person well.** When a people requisition is decided in the plan, the hiring manager gets a draft hiring kit from the role: the job description from its duties, interview questions tied to each duty, and a work sample drawn from a real procedure with confidential and personal data left out (LAW-32, SB-1904). No candidate data is read, stored or scored.
*Laws:* LAW-14, LAW-29, LAW-32, LAW-44. *Acceptance:* the fixture accounts-payable kit has 5 duties, 10 questions and a work sample from the invoice procedure. A confidential procedure is never used.

## The hardening wave

### W89 Make it solid (epic E90, SB-9001 to SB-9007)

The goal is that before more features, the platform is solid again: no flaky test, the new surfaces reviewed and threat-modelled, every job safe to crash, the narrowings of recent waves finished, the write tools one command from real vendors, fast at a company's size, and the manual and coverage honest.

| # | Ticket | Slice | Ticket title | What it does |
|---|---|---|---|---|
| 1 | SB-9001 | S89.1 | No flaky tests | Fix the known flakes and the class behind them, and run the suites 20 times shuffled under the race detector each night |
| 2 | SB-9002 | S89.1 | Fresh eyes on W71 to W88 | A security review and threat-model update for acts, grants, write tools, the help page, customer links and replies, the ledger and HR changes; fuzz the new parsers |
| 3 | SB-9003 | S89.1 | Safe to crash | Every scheduled job idempotent after a crash, state written atomically, panics recovered and alerted, backup and restore covering every new state |
| 4 | SB-9004 | S89.2 | What W83 to W85 narrowed, finished | Demand ahead with key dates and project ends, in the staffing list and planning; ticket opened dates so the renewal warning on doubled tickets returns; commitments as work items where a role has an agent; drill files |
| 5 | SB-9005 | S89.2 | Write tools ready for real vendors | Recorded fakes and `sb prove` runners for every write tool, write scopes in `check-connector`, and a runbook of free sandboxes, so SB-8203 is one command once accounts exist |
| 6 | SB-9006 | S89.3 | Fast at a company's size | A scale fixture and budgets for the business tick, the notify job, the morning and the answer path, with a benchmark job in CI |
| 7 | SB-9007 | S89.3 | The manual and the code agree again | The manual check extended to endpoints and sb-space(5) fields, every package of W71 to W88 at the 75% floor, dead code gone |

**SB-9001 No flaky tests.** Two tests fail now and then: TestAuditStreamToASIEM (it waits for a closed TLS peer to be noticed and for a 3-second wall-clock deadline) and TestUnhelpfulAnswerQueue (a random trace id can contain the "4200" it looks for). Earlier, TestOneOrchestratorThroughARunningCell failed before 09:00 UTC and the dates-and-risks tests near a month's first working day. This ticket fixes each (the fake SIEM reports closes and the test steps until the cursor moves; fixed ids; fake clocks), then removes the class: a check that no test reads the wall clock unless marked, and `make flaky`, a nightly CI job running the cell and law suites 20 times with `-shuffle=on` and `-race`. A flake becomes a BUG entry, never a retry or a quarantine.
*Laws:* LAW-05, LAW-11 (their tests stay deterministic). *Acceptance:* 20 shuffled race runs green on the WSL copy; the wall-clock check passes with every remaining use marked.

**SB-9002 Fresh eyes on W71 to W88.** A review in the manner of SB-1401 over acts, grants and write tools (W71 to W76), the front door and consults (W78), customers (W84), drills (W85) and the new public surfaces (W86 to W88). The threat model (docs/07) gains the help page, signed customer links, sent replies, the ledger and HR changes. Findings go to `security/findings.yaml`; critical and high are fixed in the wave, and PT-0004 is checked again. New fuzz targets: drill scenario bodies, commitment dates, `audience` and `translation_of` front matter, customer links and the help request.
*Laws:* LAW-03, LAW-07, LAW-09, LAW-45, LAW-47 (proposed), LAW-48 (proposed). *Acceptance:* no open critical or high finding; the new targets are in `make fuzz`.

**SB-9003 Safe to crash.** Every scheduled job (the business tick, notify, rhythms, drills, batches, the help page's limits) is checked by a test that kills it at each write and runs it again: nothing is sent twice and nothing is lost. State files are written atomically; a panic in a job is recovered, audited and raised as a Sev-2 alert; backup and restore (SB-1803) cover every state directory added since W71, with the restore drill extended.
*Laws:* LAW-04, LAW-05, LAW-11. *Acceptance:* the crash test passes for every job; a restore brings back commitments, drills and grants.

**SB-9004 What W83 to W85 narrowed, finished.** Demand ahead (SB-8605) adds key dates and project ends and joins the staffing list and quarterly planning. Tickets carry their opened date from every ticket vendor (Zendesk, Linear, Jira, GitLab, GitHub), so the renewal warning on doubled tickets (SB-8504) comes back. A commitment owned by a role with a working agent becomes a work item (SB-8501). Drill scenarios can live in sb-space(5) `drills:` files as well as API bodies (SB-8601). The stand-up and where work waits are on the operator's morning page already (SB-8403); a web test now holds them there.
*Laws:* LAW-14, LAW-35, LAW-44, LAW-46. *Acceptance:* each narrowing's own Progress note is closed by a test that would have failed before.

**SB-9005 Write tools ready for real vendors.** SB-8203 (vendor write tools on real systems) and SB-7603 to SB-7606 wait on sandbox accounts, not code. This ticket makes them one command: a recording of each write tool's calls (SB-6002's recorder), `sb prove write --vendor NAME` runners, write scopes in `sb selfhost check-connector`, and `docs/runbooks/sandboxes.md` listing the free developer accounts (HubSpot, Zendesk, a Jira Service Management site, Google Drive, a SharePoint developer tenant, Confluence, GitHub and GitLab) and where each secret goes.
*Laws:* LAW-39, LAW-42. *Acceptance:* `sb prove write` passes on recordings for every write tool; the runbook's steps are checked by the docs check.

**SB-9006 Fast at a company's size.** A scale fixture (50 spaces, 20,000 documents, 600 roles, 90 days of work) and budgets: the business tick under 60 seconds, the operator's morning under 2 seconds at p95, retrieval under 300 ms at p95 at that size. Profiles guide the fixes; Postgres gets indexes for columns added since W71 with their query plans checked. `make bench` runs in CI and fails on a 25% regression.
*Laws:* none changed. *Acceptance:* every budget met on the fixture and enforced in CI.

**SB-9007 The manual and the code agree again.** The manual check (SB-1404) is extended to every endpoint in sb-api(3) and every sb-space(5) and sb-cell(5) field, both ways. Every package added or grown since W71 reaches the 75% coverage floor, and code `staticcheck` finds unused is removed.
*Laws:* LAW-16. *Acceptance:* the extended check is green, and `make coverage` holds every core package at 75%.

## What we leave out

- **Agents that pay, approve or refund.** Money stays with a person in the ledger (LAW-48 proposed).
- **Customer replies outside a grant.** Without a signed grant, every customer reply is still a draft a person sends.
- **Health scores and people scores.** Accounts, roles, learners and candidates are shown as evidence or kept private, never ranked (LAW-44).
- **Candidate data.** The hiring kit reads the role, never an applicant.
- **Model-made forecasts.** Cash and the workforce plan are arithmetic with their inputs.
- **Writing to the HR system or the ledger.** Both stay read-only.

## Decisions for the user

Decided by the user 2026-12-02: every recommended option.

1. **Scope and order.** *Recommended:* all twenty features in the order W86 (customers), W87 (money), W88 (workforce), then W89 Make It Solid (seven tickets). *Other:* W89 first; or leave W88 out.
2. **The help page (SB-8701).** *Recommended:* off by default; when on, anonymous answers from cleared knowledge only, rate-limited, nothing kept by the cell. *Other:* only behind a customer's signed link.
3. **A customer's own requests (SB-8702).** *Recommended:* a signed link a person adds to a reply, one account, 7 days, revocable. *Other:* leave customer identity out this round.
4. **Replies the agent sends (SB-8705, LAW-47).** *Recommended:* under a decider's signed grant, tapped for 14 days then 1 in 10 sampled, paused on a slip; propose LAW-47 with a law test. *Other:* drafts only, as W84 left it.
5. **The ledger (SB-8801).** *Recommended:* QuickBooks read further and a Xero adapter added (ADR-0027, standard library). *Other:* QuickBooks only.
6. **Money (SB-8807, LAW-48).** *Recommended:* no agent tool may move money, enforced on declared effects; propose LAW-48 with a law test. *Other:* let a grant approve bills under a small limit (not recommended).
7. **Variance threshold (SB-8803).** *Recommended:* 10% and $1,000 by default, set per space. *Other:* 5% and $500.
8. **Payroll (SB-8804, SB-8904).** *Recommended:* each department's monthly payroll total from the ledger, never per person; the HR system's pay never read. *Other:* leave payroll out of cash and the plan.
9. **HR changes (SB-8901).** *Recommended:* BambooHR (built), each change a proposal a steward confirms. *Other:* apply holder changes without a steward; or add HiBob or Personio (a new ADR).
10. **Learning a role (SB-8905).** *Recommended:* progress is the learner's own; a manager sees only what they share. *Other:* managers see completion.
11. **Hiring kit (SB-8906).** *Recommended:* a drafted kit from the role, no candidate data ever. *Other:* leave it out.
12. **Make it solid (W89).** *Recommended:* flakes fixed, never quarantined; the budgets above; and the user creates the free sandbox accounts in `docs/runbooks/sandboxes.md` when convenient, so SB-8203 can close. *Other:* quarantine flakes; keep SB-8203 open with no sandboxes.

## Still open from earlier waves

- **SB-8203** (vendor write tools) and **SB-7603 to SB-7606** need sandbox accounts for HubSpot, Zendesk, Jira Service Management, Drive, SharePoint, Confluence, GitHub and GitLab; **SB-8202**'s real run needs a Google or Outlook calendar; **SB-7405**'s vendor tools need real accounts. SB-9005 makes each one command.
- **SB-1104** and **SB-1105** (HR and accounting connectors) need real accounts; W87 and W88 build on their recorded fakes.
- **SB-6501 to SB-6504** need real Box, Dropbox, GitLab and Zendesk accounts.
- **SB-5901** needs a real Microsoft 365 tenant, and **SB-6201** and **SB-6204** a real Atlassian site.
- **SB-1605** and **SB-2601** need a run on a real Linux VM.
- **SB-903** and **SB-908** need a real GCP project.
- **Mattermost (SB-2005, SB-2105, SB-2603)** has been tested against a fake server only.
- **LAW-23** stays red while E13 portfolio grants are parked (Q-01).

## Sources

- [Intercom Fin](https://www.intercom.com/fin)
- [Sierra](https://sierra.ai/)
- [Zendesk AI agents](https://www.zendesk.com/service/ai/ai-agents/)
- [Numeric](https://www.numeric.io/)
- [Rillet](https://www.rillet.com/)
- [Ramp](https://ramp.com/)
- [Brex](https://www.brex.com/)
- [Pigment](https://www.pigment.com/)
- [Workday Adaptive Planning](https://www.workday.com/en-us/products/adaptive-planning/overview.html)
- [Rippling](https://www.rippling.com/)
- [HiBob](https://www.hibob.com/)
- [Xero developer API](https://developer.xero.com/)
