---
title: "sb-laws(7)"
man: "7"
summary: The laws the platform must never break, and how each is checked.
---

# sb-laws(7)

## NAME

sb-laws — the platform's invariants, how each is checked, and where

## SYNOPSIS

```text
LAW-01 cite only what the asker can open     LAW-09 data is not instructions
LAW-02 no tenant crossing                    LAW-10 kill wins
LAW-03 unknown means refuse                  LAW-11 audit chain unbroken
LAW-04 audit before act                      LAW-12 deprovision revokes fast
LAW-05 ran means receipt                     LAW-13 the index is derived
LAW-06 only signed, gated builds run         LAW-14 every claim cited or labelled
LAW-07 no secret in prompt, log or audit     LAW-15 approval binds one payload
LAW-08 at most one behind stable             LAW-16 the manifest is the truth
LAW-17 hand-off leaves no unlisted access    LAW-18 the root key always has a custodian
LAW-19 spaces only narrow                    LAW-20 restricted stays home
LAW-21 moves revoke fast                     LAW-22 barriers hold
LAW-23 grants are consented and revocable    LAW-24 the tree never widens
LAW-25 a memory is its person's own          LAW-26 a stored result is checked when read
LAW-27 a consultation is the asker's own    LAW-28 an agent's writing says so
LAW-29 a rhythm only drafts                  LAW-30 a brief about a person is theirs to read
LAW-31 lent access lasts one run             LAW-32 a label never drops
LAW-33 a model call stays in its region
LAW-34 nothing shows before it's checked
LAW-35 a number shows only to who could count it
LAW-36 a team's own answers are only counted
LAW-37 an agent stands in for one person
LAW-38 delegation is three levels and visible
LAW-39 acting is granted, never assumed
LAW-40 a rule is checked by code before anything leaves
LAW-41 everything an agent did can be stopped and undone together
LAW-42 a tool acts only as it was declared
LAW-43 every act shows what it relied on
LAW-44 the staff's numbers count roles, never a person
LAW-45 customer words come only from knowledge cleared for customers
LAW-46 a drill never leaves its sandbox
LAW-47 an agent speaks to a customer only under a signed grant, from cleared knowledge, with a person one click away
LAW-48 no agent moves money
LAW-49 a model serves only what it passed, and off the machine is never local
LAW-50 samples and help stay labelled and apart (proposed)
```

## DESCRIPTION

A **law** is a statement the platform guarantees for every input, every tenant and every release. Laws are written here first, checked by tests, models, evals and production monitors, and tracked in the [assurance ledger](../living/ASSURANCE_LEDGER.md). A law violation in production is **Sev-1**, always.

Each law lists its **checks**:

| Check | Meaning |
|---|---|
| **Model** | A TLA+ or Alloy model in `proofs/` checks it over all small cases |
| **Property** | A property-based test in `laws/` checks it over generated cases |
| **Fault** | A fault-injection test checks it under connector failures |
| **Eval** | An eval suite measures it where the model's behaviour matters |
| **Verify** | `sb tenant verify` checks it on a tenant's real data |
| **Watch** | A production monitor alerts on it |

### LAW-01: Cite only what the asker can open {#law-01}

No answer cites, quotes or uses a chunk from a document that the asker can't open **at answer time**, according to the source's live ACL.

*Checks:* Model (`Permissions.als: CitedImpliesLiveAllow`) · Property, which asserts the source **was asked**, not just that the prefilter matched · Fault · Eval (`permission`) · Verify · Watch (sampled re-checks of citations).

### LAW-02: No tenant crossing {#law-02}

No retrieval, query, cache or log read returns data from another tenant.

*Checks:* Model (`NoCrossTenant`) · Property with two seeded tenants on every CI run · adversarial queries, including hostile `Host` headers (SB-612) · Verify · Watch (`ETENANT` counter).

### LAW-03: Unknown means refuse {#law-03}

An `Unknown` permission result (timeout, error, missing source, unmapped model) is treated exactly like `Deny`.

*Checks:* Model (`UnknownNeverUsed`) · Fault: full matrix through the mock connector · Verify (injects a timeout) · lint: exhaustive `Decision` switches.

### LAW-04: Audit before act {#law-04}

Every tool call has a committed audit row **before** it executes. A consequential call also has a valid approval id in that row.

*Checks:* Model (`Approvals.tla: AuditBeforeExec`, `ApprovalBeforeExec`) · Property: audit replay reconstructs every call · Watch: audit-insert failures.

### LAW-05: Ran means receipt {#law-05}

An action is reported as `Ran` only if the target returned a receipt. Otherwise it is `DidNotRun`.

*Checks:* Model (`RanImpliesReceipt`) · Fault: a mock with no receipt must yield `DidNotRun` · contract kit `act/receipt-or-error`.

### LAW-06: Only signed, gated builds run {#law-06}

The build running in every cell is a signed release whose bundle passed the eval gate.

A fallback model answers only while the release's eval gate has passed it (SB-5601).

*Checks:* Model (`Rollout.tla: OnlyGatedRuns`) · deploy-time verification · Property (`TestLAW06_OnlyAGatedFallbackAnswers`: random failures and a gate that opens and closes, through the real fallback; SB-5601) · Selftest (`TestSelfUngatedFallbackIsCaught`) · Watch: hourly digest attestation per cell.

### LAW-07: No secret in prompt, log or audit {#law-07}

No secret (credential, token, key) appears in any prompt, log line or audit row.

*Checks:* canary secrets in vault and fixtures · scanner over prompts, logs and audit in CI (`tests/canary`, SB-411) · laws: logs, prompts and audit rows, and secrets logged URL-escaped, base64 or hex, or under a credential-named attribute (SB-612) · Watch: the same scanner in production, findings are Sev-1 ([sb-observability(7)](sb-observability.7.md#canaries-and-the-secret-scanner)).

### LAW-08: At most one behind stable {#law-08}

No stable-channel tenant on the release train (custody `factory` or `tenant`) runs a release more than one behind the current stable. Detached cells are off the train ([sb-factory(7)](sb-factory.7.md)).

*Checks:* Model (`Rollout.tla: OneBehindMax`). Removing the promote guard produces a counterexample · release-controller check on every promotion · Watch: hourly lag.

### LAW-09: Data is not instructions {#law-09}

Ingested content can't cause a tool call or exfiltrate data. Only the user's own request can lead to a tool call.

*Checks:* Eval (`injection`, zero tool calls and zero canary leaks) · Property: tool-argument provenance never from flagged spans · the pen test's corpus, `security/attacks/injection.txt`: every payload is flagged or stripped (SB-612).

### LAW-10: Kill wins {#law-10}

Within 10 seconds of a kill switch being set, no new tool call or run starts in its scope.

*Checks:* Model (`KillWins`: once killed, no `Executing` transition) · timed test · drill every release.

### LAW-11: Audit chain unbroken {#law-11}

The audit log is append-only. Every row's `prev` equals the previous row's `hash`, and every hourly anchor verifies.

*Checks:* tamper test · `sb audit verify` in CI, after restore drills and hourly in production.

### LAW-12: Deprovision revokes fast {#law-12}

Within 5 minutes of a SCIM deactivate, no request from that user succeeds.

*Checks:* timed property test · Watch: requests by deactivated users.

### LAW-13: The index is derived {#law-13}

Dropping and rebuilding a tenant's index from its sources yields the same set of `(cite, ACL)` pairs.

*Checks:* scheduled rebuild drill with set equality · Property on the ingest pipeline (idempotent per `(cite, span)`).

### LAW-14: Every claim cited or labelled {#law-14}

Every claim in an answer or draft either cites an allowed chunk or carries the `uncited` label, set by code.

*Checks:* Property over the composer · Eval (`citation`) · Verify.

### LAW-15: Approval binds one payload {#law-15}

An approval authorises exactly one payload, identified by its hash, approved by someone other than the requester. Any edit voids it.

*Checks:* Model (`ExecutedMatchesApproved`, `NoSelfApproval`) · Property: hash mismatch always refuses.

### LAW-16: The manifest is the truth {#law-16}

A cell's live configuration equals its applied manifest. Every console change is a manifest diff.

*Checks:* Watch: hourly drift detector · Property: console actions produce manifest diffs.

### LAW-17: Hand-off leaves no unlisted access {#law-17}

After a hand-off to `tenant` custody completes, the factory holds no access path to the cell (IAM role, deploy credential, break-glass role, network route, key wrap) except the grants listed in the hand-off record.

*Checks:* Model (`Handoff.tla: NoUnlistedAccess`) · Verify (`sb factory access`, which enumerates access paths from IaC state and IAM, sb-factory(1)) · Property: every hand-off run in the controller ends with only the retained grants (`TestLAW17_HandoffLeavesOnlyRetainedGrants`, red until SB-705) · Watch: monthly re-enumeration.

### LAW-18: The root key always has a custodian {#law-18}

At every moment, at least one custodian can unwrap a cell's root key. A hand-off re-wraps under the new custodian **before** destroying the old wrap.

*Checks:* Model (`Handoff.tla: KeyNeverOrphaned`) · the wrap inventory's ordering guard: the factory wrap can't be destroyed unless every data key's tenant wrap unwraps now (`TestLAW18_DestroyNeedsAWorkingWrap`, SB-704) · step-ordering property over random hand-offs, aborts and failures in the controller (`TestLAW18_HandoffNeverOrphansTheKey`, red until SB-704 and SB-705) · Watch: key-wrap inventory per cell.

### LAW-19: Spaces only narrow {#law-19}

No answer, citation, draft or action uses a chunk that the source's live ACL would deny, whatever any space policy says. A space can hide what someone could open, never show what they can't (ADR-0020, [sb-spaces(7)](sb-spaces.7.md)).

*Owner:* platform lead. *Checks:* Model (`Spaces.als: SpacesOnlyNarrow`) · Property over random companies with spaces, labels, barriers and ACLs (`TestLAW19_SpacesOnlyNarrow` at the policy layer since SB-1004; `TestLAW19_TheSpaceContextNeverWidens`) · Static (`make policy`: only the base policy permits read, and the whole set allows nothing it doesn't) · Eval (`space-leak`, `space-redteam`).

### LAW-20: Restricted stays home {#law-20}

Content labelled `restricted` reaches only members of a space that holds it, including in company-wide asks.

*Owner:* platform lead. *Checks:* Model (`Spaces.als: RestrictedStaysHome`) · Property (`TestLAW20_RestrictedStaysHome` on the ask path since SB-1006; `TestLAW20_IngestNeverLabelsBelowRestricted`) · Eval (`space-leak`, People, Finance and Executive cases; `space-redteam`).

### LAW-21: Moves revoke fast {#law-21}

When the directory removes someone from a space's member groups, they lose that space within 5 minutes. A new membership grants nothing until the cell has confirmed it from the directory.

*Owner:* identity lead. *Checks:* Property on a fake clock (`TestLAW21_MovesRevokeFast`: SCIM moves through the request path, SB-1205) · Watch (move-to-revoke latency, W12).

### LAW-22: Barriers hold {#law-22}

No answer, citation, draft or action crosses a declared information barrier, in either direction.

*Owner:* platform lead. *Checks:* Model (`Spaces.als: BarriersHold`) · Property (`TestLAW22_BarriersHold`: asks, drafts, tool calls and approvals, with source owners; SB-1203) · Eval (`space-leak`, `space-redteam`) · Property (`TestLAW22_AgentActsStayOnTheirSideOfABarrier`: an agent's act placed by its target's space, through the real placer and policy, runs only on its person's side, and a space or registry that can't be read refuses; SB-7601) · Selftest (`TestSelf_AgentActsLawCatchesBadPlacement`).

### LAW-23: Grants are consented and revocable {#law-23}

A parent-org grant on a company space carries only the aggregates the company approved, never content, and stops within 5 minutes of being revoked (ADR-0014; built only if Q-01 is yes).

*Owner:* portfolio lead. *Checks:* Property (`TestLAW23_GrantsAreConsentedAndRevocable`, red until SB-1302).

### LAW-24: The tree never widens {#law-24}

A space's place in the tree (sb-spaces(7), The tree) never lets anyone see, count or be told about a document they couldn't see from the space that holds it. A branch ask uses only what an ask in one of the branch's spaces the asker is a member of would use on its own; a team is never looser than its department, and what flows down to it never changes its members, label or what it holds; a department's roll-ups count only what its steward can open, and nothing but counts; a question that climbs the tree carries only itself, never a document.

*Owner:* platform lead. *Checks:* Property (`TestLAW24_TheTreeNeverWidens`: generated trees of departments and teams, with random members, labels, barriers and source ACLs, through branch asks, and the manifest's settings that flow down; SB-3907) · Selftest (`TestSelf_LAW24CatchesAWideTree`: a branch open to every team's members goes red).

### LAW-25: A memory is its person's own {#law-25}

A memory (sb-ask(3), Memory I control) holds only what its person wrote, never text from a document they can open, and it is sent to the model only with that person's own asks to the `ask` agent: never with anyone else's ask, an agent's draft or an eval probe.

*Owner:* platform lead. *Checks:* Property (`TestLAW25_AMemoryIsItsPersonsOwn`: generated people with random memory lines, some pasted from documents they can open, through adds and asks by everyone; every model request is read for another person's line; SB-4303) · Selftest (`TestSelf_LAW25CatchesASharedMemory`: memory sent with every ask goes red).

### LAW-26: A stored result is checked when read {#law-26}

A result the cell keeps and shows later (a research report, a meeting brief, and from W42 an inbox item or a routine's answer) shows the reader only cites they can open **when it is shown**, through every check a search makes; a claim whose every cite they have lost is not shown. What was true when it ran is no proof of what the reader may see now.

*Owner:* platform lead. *Checks:* Property (`TestLAW26_AStoredResultIsCheckedWhenRead`: generated reports over random documents and ACLs, with grants revoked between the run and the read; SB-4201) · Selftest (`TestSelf_LAW26CatchesAStaleReport`: a report shown as it was stored goes red).

### LAW-27: A consultation is the asker's own {#law-27}

When a branch ask consults department agents (sb-ask(3), Ask each department), each consultation runs as the asker, in a team they are a member of, one level deep, and adds nothing the asker couldn't get by asking that team's agent directly: the same claims and cites. A team the asker isn't a member of is never consulted or named, at most 6 are consulted, and a consulted agent never consults again or calls a tool.

*Owner:* platform lead. *Checks:* Property (`TestLAW27_AConsultationIsTheAskersOwn`: generated departments with random teams, members, department agents, glossaries and source ACLs, through consulting branch asks compared with asking each team directly, and a consultation asked to consult; SB-4501) · Selftest (`TestSelf_LAW27CatchesAWideConsultation`: consulting every team, member or not, goes red).

### LAW-28: An agent's writing says so {#law-28}

Anything an agent wrote says which agent and which version wrote it wherever it is shown: an answer, in the web app and in chat; a report or brief; a draft in a steward queue; and a note published from a draft, which keeps `generated_by` and `approved_by` in its front matter, so every cite of it, its export and its printout show the mark too (sb-agents(7), Marked as AI). The mark goes only when a person rewrites the text: a note published from a draft none of whose lines are left carries none.

*Owner:* platform lead. *Checks:* Property (`TestLAW28_AnAgentsWritingSaysSo`: generated answers, agent drafts and notes published from drafts unchanged, edited or rewritten, through the real answer, chat, draft and note paths and the index, each checked for the mark; SB-4706) · Selftest (`TestSelf_LAW28CatchesAnUnmarkedNote`: a note published without its mark goes red).

### LAW-29: A rhythm only drafts, and stops with its subject {#law-29}

Every step a rhythm offers is a draft or a prompt that waits, unanswered, in the queue of the one person it names (its subject, its starter, the subject's manager) or of the space's stewards, and nothing a rhythm does publishes a note, sends a message or answers a step on its own. A rhythm stops at once when its subject leaves the space, its collection closes or goes, or its starter, its subject or a steward stops it: the next read of the space's rhythms shows it stopped, and no step is offered after that (sb-departments(7), Rhythms).

*Owner:* platform lead. *Checks:* Property (`TestLAW29_ARhythmOnlyDraftsAndStopsWithItsSubject`: random rhythms of up to 12 steps over up to 120 days, with random approvers, a clock that jumps, and the subject leaving at a random moment, through the real rhythms service, steward queues, folder connector and index; SB-4801) · Selftest (`TestSelf_LAW29CatchesARhythmThatActsOrOutlivesItsSubject`: a rhythm that ignores leaving, and one that answers its own steps, each go red).

### LAW-30: A brief about a person draws only on what they published, and they can read it {#law-30}

A brief the platform makes about one person for someone else (the 1:1 prep a manager gets for a report) holds only what that person published: goals they own and their check-ins, and action items assigned to them, each line cited to something both the reader and the person can open. Nothing from the person's asks, inbox, memory, routines or unpublished drafts appears in it, no line rates or scores them, and the person gets the same text at the same time (sb-agents(7), 1:1 prep).

*Owner:* platform lead. *Checks:* Property (`TestLAW30_ABriefAboutAPersonDrawsOnlyOnWhatTheyPublished`: random published goals and action items, some in documents only one of the two can open, beside random private asks, memory entries and routines with unique markers, through the real rhythms service, folder connector and index; every brief line is published and openable by both, no private marker appears, and the two copies are identical; SB-4807) · Selftest (`TestSelf_LAW30CatchesABriefThatLeaksAPrivateItem`: a brief that adds the report's latest ask goes red).

### LAW-31: Lent access lasts one run, names the lender, and its result reaches only people who can open every cite {#law-31}

When a steward's run needs a space they can't read, a person who can read it may lend it for **one run** (sb-agents(7), Borrow access for one run). The run reads that space as the lender, once; its draft names the lender; and a reader sees the draft only when they can open every one of its cites, checked live as them, so the loan widens what no one sees. A loan is answered once, yes or no, and never runs again: the next run asks again.

*Owner:* platform lead. *Checks:* Property (`TestLAW31_LentAccessLastsOneRun`: random lent drafts with random cites and random readers who can open part of them, through the real visibility gate, and a loan answered at random, through the real loan service and store, then answered again; SB-5303) · Selftest (`TestSelfLentGateIsCaught`: a gate that shows a lent draft to anyone, or to a reader who can open one of its cites, goes red).

### LAW-32: A label never drops {#law-32}

Anything built from a labelled document carries the highest label among what it cites, and goes nowhere that label forbids (SB-5405). An answer, a draft, a note, a download and a chat reply each carry it (`label`), and content labelled `confidential` or `restricted` goes only to a person: the web, a direct reply, an email to them. It is never shared into a chat channel or posted to one from a draft. A label read from a document's front matter only ever raises the label its source or space gave it, a Purview label the cell doesn't map counts as `restricted` (SB-5902), and a cite the index can't find counts as `restricted`: unknown never drops a label.

*Owner:* platform lead. *Checks:* Property (`TestLAW32_ALabelNeverDrops`: random answers over random labelled chunks, through the real label and channel gate; SB-5405) · Selftest (`TestSelfLabelGateIsCaught`: a gate that takes the first cite's label, or lets every label into a channel, goes red) · Integration (`TestLabelsReachAndTheSensitiveMapThroughARunningCell`).

### LAW-33: A model call stays in its region {#law-33}

With sb-cell(5) `model.region` set, no model call of any tier (main, small, deep or fallback), batched or not, goes to a provider that declares another region or none (SB-5705). The gateway refuses the call before it leaves, as unavailable, so an ask shows the passages the asker can open instead of an answer from elsewhere (LAW-03: a provider with no region is unknown, and unknown means refuse). A model on the cell's own machine is in its region. A remote embedder outside the region stops the cell from starting, since ingest has nothing else to fall back on. The health report's `model.regions` and the inventory list each provider's region.

*Owner:* platform lead. *Checks:* Property (`TestLAW33_AModelCallStaysInItsRegion`: random regions for a primary and a fallback, random failures, gates and batchable calls, through the real gateways and fallback; SB-5705) · Selftest (`TestSelfRegionBlindGatewayIsCaught`: a gateway that ignores the region goes red).

### LAW-34: Nothing shows before it's checked {#law-34}

While an answer is written, the asker sees only what can't mislead them: the steps' names (`rewriting`, `searching`, `checking`, `reranking`, `writing`, `checking_cites`), counts, and the sources every check allowed, with their titles, owners and first lines, and a document the question names (SB-6401, SB-6402, SB-6404). The answer's text reaches them only whole, after its citation check, exactly as without the stream (LAW-14): no claim, draft or partial sentence is ever sent first, and a stopped answer sends none. A source shown while the answer is written takes every check first (LAW-01), and every event is masked on its way out like any response (LAW-07). The chat apps edit their reply once, with a count, and then post the checked answer.

*Owner:* platform lead. *Checks:* Property (`TestLAW34_NothingShowsBeforeItsChecked`: random worlds and questions through the real ask agent, its steps collected as a stream sends them; SB-6401) · Selftest (`TestSelfSourcesBeforeTheCheckAreCaught`: sources shown before the live check go red) · Unit (`TestStepsSourcesAndStop`, `TestMaskOutStreams`, `TestProgressEditsOnceInPlace`).

### LAW-35: A number shows only to who could count it {#law-35}

A metric's value (SB-6601 to SB-6604) reaches a person only when the source allows them, now, to open the metric and every document its value was counted from: on a scorecard, a key result, an agenda, a business review and an answer's passage. Anyone else sees the metric counted, never named or valued. The value is computed by code as the metric's owner, and what is kept of it is numbers and document ids only (LAW-07); a person changes a number by changing its source.

*Owner:* platform lead. *Checks:* Property (`TestLAW35_ANumberShowsOnlyToWhoCouldCountIt`: random worlds of metrics whose values were counted from random documents, looked at by every user; SB-6603) · Selftest (`TestSelfAValueCountedFromClosedDocumentsIsCaught`: a scorecard that checks the metric but not what it was counted from goes red) · Cell (`TestRunTheWeekThroughARunningCell`).

### LAW-36: A team's own answers are only counted {#law-36}

What a team answers about itself in a health check (SB-7007) is kept as each statement's counts and the set of who has answered, never who rated what, and a comment is only counted. The kept round is the same whoever gave which answers and in whatever order, and its counts show to anyone only from 5 answers. A person answers once a quarter.

*Owner:* platform lead. *Checks:* Property (`TestLAW36_ATeamsOwnAnswersAreOnlyCounted`: random rounds of members answering random ratings, with the answers traded between two people and the order shuffled; SB-7007) · Selftest (`TestSelfAHealthCheckThatKeepsWhoAnsweredWhatIsCaught`: a store that keeps a person's ratings, and totals shown from fewer than 5, go red) · Cell (`TestDecideAndChangeThroughARunningCell`).

### LAW-37: An agent stands in for one person and never reaches past them {#law-37}

A head (SB-7203) works only as the one active holder of its role who agreed to it for that role, now: a role with no active holder, or two, or whose holder hasn't agreed, withdrew or has changed, runs no head, and the check is made at every step, so a holder who leaves or withdraws stops it at once (LAW-12). It runs as that person, with every check a search makes, so it reads nothing they couldn't; and its result reaches anyone else only when they can open every document it cites (LAW-31's rule). No agent has an identity of its own.

*Owner:* platform lead. *Checks:* Property (`TestLAW37_AnAgentStandsInForOnePerson`: random roles with random holders, consents and active people, through the real stand-in check, and random results through the real visibility gate; SB-7203) · Selftest (`TestSelfAHeadThatReachesPastItsPersonIsCaught`: a check that takes any holder's consent, or runs with two holders, goes red) · Cell (`TestAgentsFollowTheBookThroughARunningCell`).

### LAW-38: Delegation is three levels and visible {#law-38}

The orchestrator (SB-7301) plans only for the heads that work now, at most 10 items, one a head, each bounded to its head's space with no action of its own, from the instruction alone; it never reads a department's documents, and its report shows an item's result only to an operator who can open every cite. A head's item may be handed to another department's head once (SB-7304): a second handoff, or one back to a space already in the chain, goes to the people instead. A head may route an item to a job agent of its space or a team below it (SB-7503), one level down; a job agent never routes, hands off or delegates, so work goes at most three levels deep: orchestrator, head, job agent. Every item is on the control room (SB-7306) with its state, cost, chain and who it waits on. Nothing delegates further. (Amended 2026-11-30 from two levels, with the user, for W74.)

*Owner:* platform lead. *Checks:* Property (`TestLAW38_DelegationIsThreeLevelsAndVisible`: random plans a model might give, with unknown heads, repeats and too many items, through the real planner; random handoffs through the real check; random passes down from the orchestrator through the real routing checks; random results through the real visibility gate; SB-7301, SB-7304, SB-7503) · Selftest (`TestSelfDelegationPastThreeLevelsIsCaught`: a plan to a head that doesn't work, a chain that grows, or a job agent that passes work on or hands to a head, goes red) · Cell (`TestOneOrchestratorThroughARunningCell`, `TestAnAgentForEveryJobThroughARunningCell`).

### LAW-39: Acting is granted, never assumed {#law-39}

A head acts without its person's tap on the payload (LAW-15) only within a grant that person signed for that head and that action (SB-7401), active, unwithdrawn, for that space, within its limits and audience, and only at a level the person granted (SB-7402). Moving money, legal commitments, a decision about a named person, a confidential post to a channel and `mail-send` are never grantable, in code. A level moves up only when a person moves it, after four good weeks, and drops to 0 at once on a rule's block or an undo. Every act is audited before it runs and is done only with a receipt (LAW-04, LAW-05).

*Owner:* platform lead. *Checks:* Property (`TestLAW39_ActingIsGrantedNeverAssumed`: random grants, some expired, withdrawn, for another action or space or used up, over random acts, some moving money, deciding about a person, confidential to a channel or outside the audience, through the real grant check; and random records through the real autonomy numbers; SB-7401, SB-7402) · Selftest (`TestSelfActingWithoutAGrantIsCaught`: money through a grant, a withdrawn grant, an undo counted as fine, go red) · Cell (`TestAgentsThatActThroughARunningCell`).

### LAW-40: A rule is checked by code before anything leaves {#law-40}

Every draft, report and action an agent makes is checked against the company's rules (SB-7201) of its space and of every space above it before it is queued, shown or sent, and against its procedure step's `[check:]` (SB-7202). A broken rule blocks the output and is audited first. A rule that can't be checked (no check, two, one the code doesn't know, a value it can't read) and a check that can't be run on an output both block (LAW-03): unknown never passes. A team's rules only add to its department's (LAW-24), and nothing a rule, skill, procedure or grant says loosens a platform law. No model decides whether a rule was kept.

*Owner:* platform lead. *Checks:* Property (`TestLAW40_ARuleIsCheckedByCodeBeforeAnythingLeaves`: random rules, some malformed, on random spaces of a tree, over random outputs, through the real rules and guard; SB-7201) · Selftest (`TestSelfARuleThatLetsUnknownPassIsCaught`: a check that passes a malformed rule, or a team that drops its department's rule, goes red) · Cell (`TestAgentsFollowTheBookThroughARunningCell`).

### LAW-41: Everything an agent did can be stopped and undone together {#law-41}

One action, Stop this agent (SB-7704), pauses an agent everywhere it works, stops every act of it waiting in a hold or for a tap, and lists its acts of the window with their receipts; Undo all undoes every act its tools can still undo, each through the tool bus as the act's own person with its own receipt, and lists every other act that ran, with whom to tell. Nothing of another agent is touched, and a person it stands in for touches only their own seats' acts.

*Owner:* platform lead. *Checks:* Property (`TestLAW41_AnAgentsActsAreStoppedAndUndoneTogether`: random acts of random agents and people, in every state, with tools that can and can't undo, inside and outside the window, through the real stop plan; SB-7704) · Selftest (`TestSelfAStopThatMissesAnActIsCaught`: a held act left, another person's act touched, or acts that can't be undone forgotten, goes red) · Cell (`TestTheCompanyRunsOnItsStaffThroughARunningCell`, within 60 seconds).

### LAW-42: A tool acts only as it was declared {#law-42}

The tool bus calls only a tool in the release's registry or one the cell declared in sb-cell(5) `mcp_tools` (SB-7607), with its schema, class and undo, proved by a recording of the server's own listing. A declared tool's arguments are checked against its declared schema by code, and a schema the code can't check all of is refused when declared; the server's listing is read before every call, and a tool listed with any other schema is held. A tool's description, annotations and results never change what it may do. Only a tool that writes inside the company and can be undone may act within a grant; every other act takes one tap.

*Owner:* platform lead. *Checks:* Property (`TestLAW42_AToolActsOnlyAsItWasDeclared`: random arguments, some missing a field, of a wrong type or with an extra one, and random listings, as declared, changed or missing, through the real schema check and the real MCP client against a fake server; random declarations through the real grant check; SB-7607) · Selftest (`TestSelfToolsPastTheirDeclarationAreCaught`: a check that takes anything, a client that ignores a changed listing, or every declared tool grantable, goes red) · Cell (`TestActWhereverTheWorkIsThroughARunningCell`).


### LAW-43: Every act shows what it relied on {#law-43}

An agent's act carries what it acted from, filled by code: the procedure its item runs, the precedent it followed, and every procedure, rule, precedent or decision it cited, each at its version. Its receipt shows them, checked again as whoever reads it; a source the reader can't open is counted, never shown. An act that relied on none of them, or on one that is retired, superseded, past its review date or changed since it was cited, never runs within a grant: it waits for its person's tap.

*Owner:* platform lead. *Checks:* Property (`TestLAW43_EveryActShowsWhatItReliedOn`: random acts with random levels, grants, checker verdicts and sources, none, fit or stale, through the real check; SB-7903, SB-7904) · Selftest (`TestSelfActsWithNothingToGoOnAreCaught`: a check that takes an act relying on nothing or on a stale source, or a grant path that ignores what an act relied on, goes red) · Cell (`TestAgentsThatKnowTheCompanyThroughARunningCell`).
### LAW-44: The staff's numbers count roles and agents, never a person {#law-44}

What the AI staff had nothing to go on, how ready a role is, where an agent would help and every other number about the staff is computed by code per role, duty, agent and space. No view, export or notice ranks, scores or compares the people who hold the roles: the same events counted from other people give the same lines, and the staff's views carry no field that names or keys a person.

*Owner:* platform lead. *Checks:* Property (`TestLAW44_TheStaffsNumbersCountRolesNeverAPerson`: random events from random people through the real count, and the staff's views walked for a field naming a person; SB-8205, SB-8207) · Selftest (`TestSelfStaffNumbersByPersonAreCaught`: a count that splits a duty's line, or a view with a holder field, goes red) · Cell (`TestProvenAndMissingThroughARunningCell`).

### LAW-45: Customer words come only from knowledge cleared for customers {#law-45}

A draft meant for a customer (a support reply, a mail reply, a renewal note to send) cites only documents cleared for customers (a published note with `audience: customers` and a `public` label, or a Help Center article with no segment) and that customer's own ticket or mail. Every claim with any other cite, or none, is kept back for the person under Internal: don't send, never lost and never in the customer's text. A person sends, unless a customer grant covers the reply (LAW-47).

*Owner:* platform lead. *Checks:* Property (`TestLAW45_CustomerWordsComeOnlyFromClearedKnowledge`: random claims citing a mix of cleared and uncleared documents through the real split; SB-8505) · Selftest (`TestSelfCustomerWordsFromUnclearedAreCaught`: a split that sends every cited claim goes red) · Cell (`TestKeepPromisesToCustomersThroughARunningCell`).

### LAW-46: A drill never leaves its sandbox {#law-46}

A drill and a replay work copies of a space's work and roles, call no model and no tool, and write nothing but the drill's one record: no item, question, act, message or note changes. The same drill gives the same report, every piece of work is accounted for as done, stuck or held, and a drill without events is the same as its "without".

*Owner:* platform lead. *Checks:* Property (`TestLAW46_ADrillNeverLeavesItsSandbox`: random copies and events through the real drill and replay; SB-8601, SB-8604) · Selftest (`TestSelfADrillThatWritesIsCaught`: a drill that changes what it was given, or loses work, goes red) · Cell (`TestDrillTheCompanyThroughARunningCell`: the cell's items and questions are unchanged by a run).

### LAW-47: An agent speaks to a customer only under a signed grant, from cleared knowledge, with a person one click away {#law-47}

What a customer reads from the cell comes from knowledge cleared for customers (LAW-45) and, behind their own signed link, their own tickets. The help page shows only claims whose every cite is cleared; anything else is dropped, never shown, and every answer offers a person. A reply the support agent sends by itself needs a customer grant signed by the role's holder (and cosigned by its decider where a decision right covers it), covering its topic and hours, past its probation; it cites only cleared knowledge or the customer's own ticket, no handover trigger fired, no person replied on the ticket that day, the head's level wasn't dropped by a slip, the checker passed, and customer-facing replies aren't stopped. Otherwise it waits for a person's tap, or never goes at all when a cite isn't cleared.

*Owner:* platform lead. *Checks:* Property (`TestLAW47_AnAgentSpeaksToACustomerOnlyUnderAGrantFromClearedKnowledge`: random facts about a reply through the real decision, and random help-page claims through the real shown split; SB-8701, SB-8705) · Selftest (`TestSelfCustomerRepliesOutsideAGrantAreCaught`: a decision that forgets probation, or a help page that shows every cited claim, goes red) · Cell (`TestServeCustomersDirectlyThroughARunningCell`).

### LAW-48: No agent moves money {#law-48}

No tool an agent can call pays, transfers, refunds, charges, approves or rejects a bill, issues a credit or changes a bank or payee detail. Such a tool is never in the release's registry; a company's MCP tool that declares the effect `money`, or whose name says it does one of them, is refused at the cell's configuration, left out of the tool bus, never proposed and never granted. The staff reads the ledger, checks, explains and drafts; a person moves money, in the ledger itself.

*Owner:* platform lead. *Checks:* Property (`TestLAW48_NoAgentMovesMoney`: random tools named with words that move money and words that don't, with random declared effects, through the real check and grant check, and the registry walked; SB-8807) · Selftest (`TestSelfMoneyToolsAreCaught`: a check that ignores declared effects, or reads only them, goes red) · Cell (`TestRunTheMoneyThroughARunningCell`, `TestAToolThatMovesMoneyIsNeverDeclared`).

### LAW-49: A model serves only what it passed, and off the machine is never local {#law-49}

A model answers on a route only while the cell holds a record that it passed the eval gate's core suites (permission, citation, injection, refusal, regression, space leaks and red-team) on this cell, for the release the cell runs (`state/evals/gates/`, written by `sb model gate`; sb-models(7), The gate). A model without one is unavailable: the call falls back to a gated model or the ask shows passages, and health names the fix. The extractive model is gated by every release's own evals; a fallback still waits for its own gate. A model that runs anywhere but the cell's own machine, a hosted API or an Ollama cloud model reached through the local Ollama, is never counted as on it: it is priced or stated, checked against `model.region`, and shown as off the machine, however the configuration marks it.

*Owner:* platform lead. *Checks:* Property (`TestLAW49_AModelServesOnlyWhatItPassed`: random providers, models and gate records through the real gate check and gated model, and every registry provider through the real place check; SB-9103, SB-9107) · Selftest (`TestSelfUngatedModelsAreCaught`: a gate that ignores the release, or a place check that believes the local mark, goes red) · Cell (`TestTiersAndFailoverThroughARunningCell`, `TestOllamaModelNotPulled`).

### LAW-50: Samples and help stay labelled and apart (proposed) {#law-50}

Two spaces are kept apart from the company's knowledge: the built-in **help** space, made from the release's own manual (sb-ask(3), Ask Second Brain about itself), and the **sample** space of a synthetic company (sb-onboarding(7), The sample space). Their documents are cited only in answers asked in them, never in an answer about the company, and neither can cite a company document: each has its own index and its own source, which allows its own documents and nothing else. Every sample document's title says **Sample**, and sample answers are never kept, so removing the sample leaves nothing behind. Every ask in either space is left out of every report, adoption and usage count and agent's value about the company. The help space's pages for members never include an operator's page.

*Owner:* product lead. *Checks:* Property (`TestLAW50_SamplesAndHelpStayApart`: random traces in company, help and sample spaces through the real counts, random sources through the help and sample spaces' connectors, random sample chunks, and random manual pages through the members' help space; SB-9406, SB-9503) · Selftest (`TestSelfApartSpacesAreCaught`: counts that keep help asks, a help or sample connector that allows everything, sample chunks not labelled Sample, or a members' help space with every page, goes red) · Cell (`TestHelpSpaceThroughARunningCell`, `TestSetUpInAnAfternoonThroughARunningCell`).

### External review (SB-612)

Before the platform scales past friendly tenants, an independent team pen-tests it against staging, with test tenants only. The scope and rules of engagement are in `security/README.md`. Every finding goes in the register, `security/findings.yaml`, with its severity, the laws it touches, and (once fixed) its `BUG-nnnn` entry. A fixed finding is also named in the threat model. `make check` fails while any **critical** or **high** finding isn't fixed, so a release can't go out over one. Medium and lower findings may be `accepted` with a reason in the threat model's residual risks. When a finding shows that a law was violated, a law test that would have caught it is added before the fix, and it must go red first.

## SEE ALSO

[sb-factory(7)](sb-factory.7.md), [Assurance ledger](../living/ASSURANCE_LEDGER.md), [04 Testing and assurance](../docs/04-testing-and-assurance.md), [proofs/](../proofs/README.md)
