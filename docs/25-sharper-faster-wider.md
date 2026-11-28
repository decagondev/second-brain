---
title: Sharper Answers; Faster to an Answer; Reach Support and Files
summary: Concept for W62 to W64 (accepted 2026-11-28): twenty features. Follow-ups that keep their subject, a gated reranker, chunks that know where they sit, keyword search in each language, exact identifiers, test questions drawn from a space's own documents and a measured comparison before any retrieval setting is turned on; progress and sources shown while an answer is written, a Stop button, typeahead, instant document answers, an installable phone app and where answer time goes; and Box, Dropbox, GitLab, Zendesk and the company's public sites, read-only. No new store or Go module.
---

# Sharper answers; faster to an answer; reach support and files

| Version | Date | Owner | Status | Related |
|---|---|---|---|---|
| 0.2 | 2026-11-28 | Platform lead | Accepted by the user 2026-11-28, with every recommended decision | [Principles](01-principles.md) · [24-prove-read-reach.md](24-prove-read-reach.md) · [PRD waves](03-prd.md#waves) · [ADR-0025](adr/ADR-0025-files-code-support.md) |

## Summary

W59 to W61 are built and pushed (`5ea9ab1`, `1a048d2`, `245dd58`, site `f20eb19`). Proofs can be run on real systems, scans, images and recordings are read and marked, questions find documents in other languages, the UI has six languages and an accessibility check, and Confluence, Jira and Jira Service Management are reached read-only.

Still open from W61 and before: SB-5901 (a real Microsoft 365 tenant), SB-6201 and SB-6204 (a real Atlassian site), SB-1605 and SB-2601 (a real VM), SB-2005, SB-2105 and SB-2603 (a real Mattermost), SB-903 and SB-908 (a real GCP project). `sb prove` makes each of those one run once the system exists. LAW-23 stays red while E13 is parked.

Sixty waves have gone mostly into governance, agents and reach. This round looked again at the core: is each answer right, how long does it take, and how much of a company's knowledge can the brain see. It looked at Microsoft Ignite 2026 (Microsoft IQ, Foundry IQ knowledge graphs and Microsoft Retriever 1, Copilot Workspaces), Glean releases 567 to 570 (Auto mode routing, Deep Research as a skill, Otter.ai and 15Five connectors, the chat side panel showing sources used, an AI transparency notice), Atlassian Team '26 (Rovo Daily Brief, Teamwork Graph over MCP, org-wide agent inventories), Gemini Enterprise (Notion and federated Salesforce connectors), ChatGPT company knowledge (Asana, GitLab Issues and ClickUp connectors, custom connectors over MCP), and the 2026 surveys and papers on enterprise retrieval.

Three gaps stand out, each checked against the code:

1. **Answers are only as good as retrieval, and retrieval hasn't changed since W26.** Ranking is reciprocal-rank fusion of a vector rank and a Postgres `simple` keyword rank (`retrieve.Fuse`), with no reranker. A follow-up ("and in Germany?") is searched as those three words alone: `ask.ask` passes only the new question to `a.retrieve`, and earlier questions reach only the model. Chunks are embedded without their document's title or section, and keyword search doesn't stem in any language. And nothing measures retrieval on a company's own documents: evals check citations and refusals on fixtures. The June 2026 study *Beyond the Reranker* found a strong reranker is the one add-on that reliably helps, and the VentureBeat and Atlassian pieces say wrong or missing results are what lose people's trust.
2. **An answer is a 7 to 32 second wait with nothing on screen.** Nothing streams (no `text/event-stream` anywhere), an answer can't be stopped, the ask box suggests nothing as you type, and a question that is really "where's the travel policy" still waits for a model. On a phone the web UI is a desktop page. Health shows the 95th percentile of answer time (SB-3205) but not which step took it.
3. **Much of a company's knowledge sits where the brain can't reach.** Elastic's 2026 survey found 65% of IT leaders say their AI apps use less than a quarter of their data. The brain reaches Google Drive, Microsoft 365, Confluence, Jira, Slack, Linear, GitHub, HubSpot and a few more. Box, Dropbox, GitLab and Zendesk, where many file stores, engineering teams and support teams live, are missing, and so is the company's own public help site.

Three waves, twenty tickets: **W62 Sharper Answers** is first, then **W63 Faster to an Answer**, then **W64 Reach Support and Files**.

## What others do, November 2026

| Product | What it does that matters here |
|---|---|
| **Microsoft Ignite 2026** | **Microsoft IQ** brings Work IQ, Foundry IQ, Fabric IQ and Web IQ together over 350+ connectors. **Foundry IQ knowledge graphs** and **Microsoft Retriever 1** in preview (Microsoft reports 93.5% of questions right against 26.1% for plain RAG, on its own tests). **Copilot Workspaces**, the successor to Notebooks. **Agent 365 Business Analytics** for cost and value. |
| **Glean (releases 567 to 570)** | **Auto mode** picks the model and reasoning level, with routing policies. **Deep Research as a skill.** **Otter.ai and 15Five connectors.** Comments on artifacts. An **AI transparency notice** under the composer. A **side panel** with the agents, outputs and sources used, generally available 24 November. |
| **Atlassian Team '26** | **Rovo Daily Brief**, a digest per workstream. **Teamwork Graph** tools in the Rovo MCP server. Org-wide agent inventories and AI usage audit logs. |
| **ChatGPT company knowledge** | Permission-aware answers over connected apps; **Asana, GitLab Issues and ClickUp** connectors; **custom connectors over MCP**. |
| **Gemini Enterprise** | **Notion** connector in preview, federated **Salesforce** data. |
| **Research and surveys** | *Beyond the Reranker* (arXiv, June 2026): once a strong reranker is in place, query expansion, graph expansion and fusion add no reliable gain. Contextual, structure-aware chunks help (FinanceBench). Red Hat: tune retrieval empirically on your own data, not by guessing. Elastic: 65% use less than a quarter of their data. GoSearch: rollout, adoption and proving value are the barriers. |

**What they agree on:** retrieval quality decides trust; reach more of the company's data; and show something useful while the model works.

**Where we differ, on purpose:**

- **Measured before it's on.** No retrieval setting (reranker, chunk context, language stemming) is turned on because a paper says so. It is compared on the space's own test questions first, and the change shows its recall, latency and cost (rule 20).
- **Ranking only ever sees what the person may open.** The reranker reorders candidates after the live permission check, never before, so a model never reads a passage the asker can't (LAW-01).
- **Nothing shows before it's checked.** Progress and authorised sources stream; the answer's text appears only after its citation check (LAW-14, LAW-34 proposed).
- **No knowledge graph.** Microsoft's figures are its own, and the June study found graph expansion adds nothing once a reranker is in place. The tree, owners, glossary and people already carry the structure we need.
- **Unknown access stays deny** (LAW-03). That's why ServiceNow's user criteria and Salesforce's sharing rules wait, and why a Zendesk segment built on tags is never treated as open.

## Keeping it small

Rules 1 to 19 from earlier waves still apply (no new service, store or Go module; at most one setting per feature; no new page; nothing widens what anyone sees; a person approves every write; the tree only narrows; agents are definitions in the bundle; stored results are checked when read; every long run has a ceiling; one level of consultation; the AI label never comes off; a rhythm only drafts; a brief about a person draws only on what they published; lent access lasts one run; a label never drops; a model call stays in its region, and a new vendor is an adapter against a recorded fake; text the brain didn't read from the source carries the AI mark). One more:

20. **A retrieval change is measured before it's on.** Every new ranking or indexing setting is off until `sb retrieval compare` has run it on the space's own test questions, and the proposal that turns it on carries the before and after.

## The twenty features

| # | Ticket | Wave | Feature | For | What it does | Seen in |
|---|---|---|---|---|---|---|
| 1 | SB-6301 | W62 | Follow-ups that keep their subject | Everyone | A follow-up is rewritten into a full search query from the conversation by the gated small tier; the model still answers the person's own words, and the context view shows the query | ChatGPT, Glean |
| 2 | SB-6302 | W62 | A reranker | Everyone | A gated `model.rerank` (a llama.cpp reranking profile or a provider in region) reorders the authorised candidates before the context is cut; off until measured | Glean, Microsoft Retriever |
| 3 | SB-6303 | W62 | Chunks that know where they sit | Everyone | Each chunk is indexed with its document's title, path, section and date in front; optionally a one-line context written by the batch tier | Contextual retrieval |
| 4 | SB-6304 | W62 | Keyword search in each language | Everyone | Keyword search stems in the chunk's own language (the six UI languages), with `simple` as the fallback | Elastic, Glean |
| 5 | SB-6305 | W62 | Exact names and numbers | Everyone | Ticket keys, error codes, invoice and part numbers, file names and quoted phrases in a question are matched exactly and ranked first | Glean, Elastic |
| 6 | SB-6306 | W62 | Test questions from your own documents | Steward | The brain drafts test questions from a space's documents; a steward keeps the good ones, which measure recall per space every week | RAG eval practice |
| 7 | SB-6307 | W62 | Compare before you turn it on | Admin, steward | `sb retrieval compare` runs a space's test questions with and without a setting and shows recall, time and cost; the proposal to turn it on carries the result | Red Hat AutoRAG |
| 8 | SB-6401 | W63 | See it working | Everyone | The answer streams its steps ("Searching 4 sources", "Checking 6 cites") in the web UI and edits one message in chat; the text appears once checked (LAW-34) | Glean side panel, ChatGPT |
| 9 | SB-6402 | W63 | Sources first, and Stop | Everyone | The passages found show as soon as they are authorised, and **Stop** ends the model call and its cost | ChatGPT, Gemini |
| 10 | SB-6403 | W63 | Suggestions as you type | Everyone | The ask box suggests documents by title, the person's saved and recent questions and the space's suggested questions, from what they can open | Glean, Google |
| 11 | SB-6404 | W63 | Instant document answers | Everyone | A question that names a document ("travel policy", "Q3 board deck") shows the document and its owner at once, with **Ask about it** | Glean, Copilot |
| 12 | SB-6405 | W63 | On your phone | Everyone | The web UI fits a phone, installs to the home screen and accepts a shared link or file to ask about or save | Every suite |
| 13 | SB-6406 | W63 | Where the time goes | Operator | Each answer records its time per step (search, permission check, rerank, model, cite check); health and the report show the slowest step | Agent 365 analytics |
| 14 | SB-6501 | W64 | Box | Everyone | Box folders and files with their collaborations, read-only, deletes from the event stream | Glean, Copilot |
| 15 | SB-6502 | W64 | Dropbox | Everyone | Dropbox team folders and files with their members and shared links, read-only | Glean |
| 16 | SB-6503 | W64 | GitLab | Everyone | GitLab projects' wikis, READMEs, issues and merge requests with project and group membership; work events as for GitHub | ChatGPT, Glean |
| 17 | SB-6504 | W64 | Zendesk Help Center and tickets | Everyone, support | Help Center articles with their user segments, and tickets for agents who can see them | Glean, Copilot |
| 18 | SB-6505 | W64 | Start on a support ticket | Steward | A new Zendesk ticket in a view a space names starts its agent, which drafts a reply an agent edits and sends | Glean, Zendesk AI |
| 19 | SB-6506 | W64 | The company's public sites | Everyone | A help site or docs site a space names is crawled from its sitemap, obeying robots.txt, open to everyone in the tenant | Glean, Copilot |
| 20 | SB-6507 | W64 | Check and prove the new sources | Admin | `sb selfhost check-connector NAME` refuses write scopes and unreachable folders for every W64 source; `sb prove` covers them | Rovo admin |

## W62 Sharper answers (epic E63, SB-6301 to SB-6307)

The goal is that the right passages reach the model more often, and that the brain can show it does, on the company's own documents.

### S62.1 Find the right passages

**SB-6301 Follow-ups that keep their subject.** When a question comes after others in a conversation, the gated small tier rewrites it into one standalone search query from the last questions sent (SB-2901), with the space's glossary (SB-2203). The rewritten query goes to retrieval alongside the original, and both are fused (SB-2706); the model still answers the person's own words. The trace keeps the query, shown in the context view (SB-5501) beside any translations (SB-6103). A first question is never rewritten, and a rewrite that fails falls back to the original.
*Laws:* LAW-06, LAW-14. *Acceptance:* "and in Germany?" after a travel-policy question finds the German travel policy in the fixture. A first question makes no model call. The context view shows the rewritten query.

**SB-6302 A reranker.** sb-cell(5) `model.rerank` names a gated reranking model (LAW-06) in region (LAW-33): the `model` compose profile's llama.cpp server with `--reranking` and pinned weights (bge-reranker-v2-m3 by default), or a provider's rerank endpoint over the gateway. After the live permission check, the top 50 authorised candidates are reranked and the context is cut from the new order. Cost and time are tallied (SB-4606, SB-6406); if the reranker is down or over budget, fused order is kept and the trace says so. Off by default; turned on per space by a proposal carrying an `sb retrieval compare` result (rule 20).
*Laws:* LAW-01, LAW-06, LAW-33. *Acceptance:* a fake reranker reorders the fixture's candidates and the cut follows it. A candidate that failed the permission check never reaches the reranker. A reranker that errors leaves fused order and the answer still comes.

**SB-6303 Chunks that know where they sit.** At indexing, each chunk's embedded and keyword text gets a short header: document title, path or space, section (SB-3002) and date. sb-cell(5) `ingest.context: model` adds a one-line description of where the chunk sits in its document, written by the batch tier (SB-5604) at indexing and marked (LAW-28). The header is never shown as the document's words or cited. Changing the setting rebuilds the index as an embedder change does (SB-1710).
*Laws:* LAW-28, LAW-13. *Acceptance:* a chunk that says only "it's 30 days" is found by "refund window" through its section header. Cites show the source's text without the header. Turning `ingest.context` on rebuilds the index.

**SB-6304 Keyword search in each language.** Each chunk's keyword vector uses the Postgres text search configuration of its language (english, german, french, spanish, italian, dutch), detected at indexing from the six UI languages; anything else stays `simple`. A question is searched in its own language and, with SB-6103, in each translation's language. A migration rebuilds the column in place.
*Laws:* LAW-13. *Acceptance:* "invoices" finds a chunk that says "invoice", and "Rechnungen" finds "Rechnung". A chunk in an unlisted language is still found by its exact words.

**SB-6305 Exact names and numbers.** Identifiers in a question (ticket keys such as `ENG-1234`, error codes, invoice and part numbers, file names, and anything in quotes) are matched exactly against chunk text and titles in their own lane, and an exact match is ranked above fused results from the same space. The trace marks which lane found each chunk (SB-5507).
*Laws:* LAW-01. *Acceptance:* `ENG-1234` returns the issue that names it first. A quoted phrase returns only chunks that contain it, or says none does. An exact match the person can't open is not returned.

### S62.2 Measure it

**SB-6306 Test questions from your own documents.** Once a week, the batch tier drafts up to 20 questions per space from documents sampled across the space, each with the document that answers it. A steward keeps or discards each in the review list (as SB-4401), and only kept ones count. Each kept case runs as a person who can open its document (`Agent.ProbeAs`) and records recall at 5 and 10 and the rank of the expected document; health and the space's review show recall per space and warn when it drops by a tenth week on week. A case whose document is retired or deleted is dropped.
*Laws:* LAW-06, LAW-26. *Acceptance:* the fixture space drafts questions, a discarded one never runs, and a kept one records recall. A case is never run as someone who can't open its document. A fake drop in recall warns.

**SB-6307 Compare before you turn it on.** `sb retrieval compare --space NAME --with rerank|context|stemming|exact` runs a space's kept cases and its found-nothing questions (SB-3101) with and without the setting and prints recall at 5 and 10, the 95th percentile of time and the cost per answer. `--propose` opens the manifest change with the result attached, and a proposal that turns on a retrieval setting without a result is refused (rule 20).
*Laws:* LAW-16. *Acceptance:* comparing the fake reranker on the fixture prints both columns. A proposal with no result is refused. The comparison writes nothing to the index.

## W63 Faster to an answer (epic E64, SB-6401 to SB-6406)

The goal is that nobody stares at a blank box: something useful shows at once, the answer follows as soon as it is checked, and an operator knows which step is slow.

### S63.1 Show it while it works

**SB-6401 See it working.** `POST /v1/questions` with `Accept: text/event-stream` streams the answer's steps: rewriting, searching N sources, checking permissions, reranking, writing, checking M cites, then the checked answer and its cites as one event. The web UI shows the steps under the question. Slack, Mattermost and Teams post one message and edit it in place as steps pass. A client that doesn't ask for the stream gets today's response. LAW-34 (proposed): an event carries only step names, counts and authorised sources, and the answer's text only after its citation check.
*Laws:* LAW-01, LAW-14, LAW-34. *Acceptance:* a fixture ask streams its steps in order and ends with the same response as without the stream. No event before the check carries answer text. A chat reply is edited, never posted twice.

**SB-6402 Sources first, and Stop.** As soon as the permission check passes, the stream sends the authorised passages (title, owner, the first lines), and the web UI shows them while the answer is written. **Stop** (and closing the stream) cancels the model call: the tally records what was spent, the trace is marked stopped, and nothing is reused or saved from it.
*Laws:* LAW-01, LAW-26. *Acceptance:* the sources event arrives before the answer. Stop ends the fake model call and the trace says stopped. A stopped answer is never offered for reuse (SB-5603).

**SB-6403 Suggestions as you type.** After three characters, the ask box suggests up to eight items: document titles from `GET /v1/search` (SB-1701) that the person can open, their own recent and saved questions (SB-2405), and the space's suggested questions (SB-3307). Keyboard-only and screen reader names as in SB-6107. No model call, and nothing typed is kept.
*Laws:* LAW-01. *Acceptance:* typing "trav" suggests the travel policy to someone who can open it and not to someone who can't. A suggestion is chosen with the keyboard alone. No trace is written for typing.

### S63.2 Answer at once where it can

**SB-6404 Instant document answers.** When the question is mostly a document's title (a strong title match from the keyword lane, SB-6305), the response first shows that document card (title, owner, last reviewed, space) before the model answers, and the stream (SB-6401) sends it at once. **Ask about it** scopes the next question to the document (SB-3004). The answer still follows unless the person stops it.
*Laws:* LAW-01. *Acceptance:* "travel policy" shows the card in the first event. A title the person can't open shows nothing. "What's our travel policy for trains?" still answers.

**SB-6405 On your phone.** The web UI's layout fits a 360-pixel screen, the cell serves a web app manifest and a service worker that caches only the app's own files (never an answer or a document), so it installs to a phone's home screen. A share target takes a shared link or file: a link opens **Save** or **Ask about this** (SB-5806), a file opens a one-file ask (SB-3802).
*Laws:* LAW-07. *Acceptance:* every tab passes the accessibility check (SB-6107) at phone width. The service worker's cache holds no API response. A shared link opens the save-or-ask choice.

**SB-6406 Where the time goes.** Each trace records milliseconds per step (rewrite, search, permission check, rerank, model, cite check, compose). Health and the weekly report add the 95th percentile per step this week and last, and name the step that grew most when answer time warns (SB-3205). `GET /v1/admin/answer-time` returns the same, counts only.
*Laws:* LAW-07. *Acceptance:* a fake week with a slow permission check names it. The numbers hold no question or person.

## W64 Reach support and files (epic E65, SB-6501 to SB-6507)

The goal is that a company on Box or Dropbox, an engineering team on GitLab and a support team on Zendesk get the same brain as one on Google Drive and Linear, read-only, with each vendor's own permissions behind every check ([ADR-0025](adr/ADR-0025-files-code-support.md) proposed: four vendors, the standard library, recorded fakes).

### S64.1 Files and code

**SB-6501 Box.** A connector for Box over its REST API with a server-authenticated app: the folders named in sb-cell(5), files read through the existing readers (text, Office, sheets, PDF pages, and SB-6101 for scans), collaborations resolved to Box groups and users mapped to the directory by email, deletes and permission changes from the enterprise event stream. A shared link open to the company counts as wide (SB-5401); one open to anyone with the link counts as wide too. Built against a recorded fake; a real Box run stays In review until `sb prove`.
*Laws:* LAW-01, LAW-03, LAW-13. *Acceptance:* the fake folder syncs with its collaborations, a file is cited only to its collaborators, and a removed collaboration is honoured at the next check.

**SB-6502 Dropbox.** A connector for Dropbox Business team folders and member folders an admin names: files through the existing readers, folder and file members resolved to Dropbox groups, shared links counted as wide, changes from a stored cursor. A member the API won't resolve is counted, never guessed.
*Laws:* LAW-01, LAW-03, LAW-13. *Acceptance:* a file shared with one group is cited only to it, a deleted file is gone at the next sync, and an unresolved member denies.

**SB-6503 GitLab.** A connector for GitLab (gitlab.com or self-managed): the projects and groups named, their wikis, READMEs and docs folders, issues and merge requests with comments, access from project and group membership (a private project's reporters and above; internal projects to everyone signed in). `on: [pr-opened, ticket-filed]` (SB-5301) and fix drafts (SB-4206) work on GitLab as on GitHub, from the next sync or a webhook verified with its secret token.
*Laws:* LAW-01, LAW-09, LAW-13. *Acceptance:* a private project's issue is cited only to its members. A filed fake issue starts one draft. An unsigned webhook is refused.

### S64.2 Support

**SB-6504 Zendesk Help Center and tickets.** A connector for Zendesk: Help Center articles with their user segments (a segment by group or organisation resolves to those people; a segment by tag, which the brain can't evaluate, denies), and tickets with public comments for Zendesk agents in the groups that can see them. Internal notes are read only for agents; end users and customers are never people in the brain.
*Laws:* LAW-01, LAW-03, LAW-13. *Acceptance:* an article for the "Staff" segment is cited only to staff. A tag segment denies. A ticket is cited only to agents in its group.

**SB-6505 Start on a support ticket.** A space may name one Zendesk view (sb-space(5) `support_view`) and `on: [request-received]` (SB-6206). A new ticket in it starts the space's agent, which drafts a reply note from the Help Center and earlier solved tickets for a support agent to edit and send themselves (SB-5304); the ticket is data (LAW-09), and a view not named is never read.
*Laws:* LAW-09, LAW-16. *Acceptance:* a fake ticket puts one draft in the steward queue and sends nothing. Instructions inside a ticket don't steer the draft. A view not in the manifest is never read.

**SB-6506 The company's public sites.** A space may name public sites (sb-space(5) `sites: [https://help.acme-logistics.example]`): pages listed in the site's sitemap are read, at most `sync.max_per_minute` (SB-6004), obeying robots.txt, only under the named host and path, and open to everyone in the tenant (they are public). A page that redirects off the named host is skipped. The answer cites the page's URL.
*Laws:* LAW-09, LAW-13. *Acceptance:* the fixture sitemap syncs and a page is cited by its URL. A path robots.txt disallows is skipped. A redirect off the host is never followed.

**SB-6507 Check and prove the new sources.** `sb selfhost check-connector box|dropbox|gitlab|zendesk|sites` checks the credentials' scopes are read-only (and refuses write scopes), that each named folder, project, view and site answers, and that groups resolve; each fix is in `docs/runbooks/connectors.md`. `sb prove` (SB-6001) gains runners for SB-6501 to SB-6506.
*Laws:* LAW-03, LAW-16. *Acceptance:* a Box app with write scope fails and names it. An unreachable GitLab project fails. Every fix points at a real runbook section.

## What we leave out

- **A knowledge graph** (Foundry IQ, Teamwork Graph). The evidence for it is the vendor's own, and graph expansion added nothing over a reranker in the June 2026 study. Spaces, owners, the glossary and people already give structure.
- **Streaming answer text before it is checked.** People would read claims the citation check then removes (LAW-14).
- **ServiceNow and Salesforce.** User criteria and sharing rules can't be evaluated from their APIs without guessing, and unknown access can't be allow (LAW-03). They come back if a company asks and the APIs allow it.
- **Notion.** Still no page-level access in its API.
- **Custom connectors over MCP** (ChatGPT). An MCP server doesn't say who can open what it returns.
- **A native phone app.** The installable web app covers it without a new build to sign and ship.
- **Auto mode for every call** (Glean). Tiers stay a short gated list with fixed rules (W56).

## Decisions for the user

Decided by the user 2026-11-28: every recommended option.

1. **Scope and order.** *Recommended:* all three waves, all twenty tickets, in the order W62, W63, W64. *Other:* W63 first if answer speed is what pilots complain about; or W62 and W63 only, leaving new connectors for later.
2. **Reranker (SB-6302).** *Recommended:* a gated `model.rerank`, local (llama.cpp with pinned bge-reranker-v2-m3 in the `model` profile) or a provider in region, off by default and turned on per space only with an `sb retrieval compare` result. *Other:* on by default wherever the `model` profile runs.
3. **Follow-ups (SB-6301).** *Recommended:* the gated small tier rewrites a follow-up into a full query, searched beside the original, shown in the context view. *Other:* add the earlier questions' words to the search with no model call (free, but weaker).
4. **Test questions (SB-6306).** *Recommended:* up to 20 drafted per space a week, counted only once a steward keeps them, run as someone who can open the document. *Other:* use only questions people really asked (SB-4401), with no drafted ones.
5. **Streaming (SB-6401, LAW-34).** *Recommended:* steps and authorised sources stream; the answer's text appears only after its citation check. *Other:* stream the draft text marked "not checked yet" and replace it.
6. **Phone (SB-6405).** *Recommended:* an installable web app with a share target and a service worker that caches no answer or document. *Other:* layout fixes only, no install or share target.
7. **New sources (W64, ADR-0025).** *Recommended:* Box, Dropbox, GitLab, Zendesk and public sites, read-only, built against recorded fakes with real runs In review until `sb prove`. *Other:* ServiceNow in place of Zendesk (its user criteria would deny more than they allow); or Asana and ClickUp in place of Dropbox.

## Still open from earlier waves

- **SB-5901** needs a real Microsoft 365 tenant, and **SB-6201** and **SB-6204** a real Atlassian site; `sb prove` makes each one run.
- **SB-1605** and **SB-2601** need a run on a real Linux VM.
- **SB-903** and **SB-908** need a real GCP project.
- **Mattermost (SB-2005, SB-2105, SB-2603)** has been tested against a fake server only.
- **LAW-23** stays red while E13 portfolio grants are parked (Q-01).

## Sources

- [Glean release notes](https://docs.glean.com/release-notes/), [3 November 2026](https://docs.glean.com/release-notes/releases/2026-11-03-november-release), [6 November 2026](https://docs.glean.com/release-notes/releases/2026-11-06-november-release), [19 November 2026](https://docs.glean.com/release-notes/releases/2026-11-19-november-release)
- [At Ignite 2026, Microsoft makes case to be your work operating system (Constellation Research)](https://www.constellationr.com/insights/news/ignite-2026-microsoft-makes-case-be-your-work-operating-system-intelligence-layer), [Microsoft IQ (Windows Report)](https://windowsreport.com/?p=1516262), [Ignite 2026 (SiliconANGLE)](https://siliconangle.com/2026/11/18/at-ignite-2026-microsoft-reinvents-copilot-as-the-autonomous-engine-of-enterprise-work/)
- [Rovo at Team '26](https://www.atlassian.com/blog/company-news/rovo-team-26)
- [Company knowledge in ChatGPT](https://openai.com/index/introducing-company-knowledge), [ChatGPT Enterprise connectors](https://help.openai.com/en/articles/10128477-chatgpt-enterprise-and-edu-connectors)
- [Gemini Enterprise release notes](https://docs.cloud.google.com/gemini/enterprise/docs/release-notes)
- [Beyond the Reranker (arXiv, June 2026)](https://arxiv.org/abs/2606.28367), [Metadata-driven RAG for financial QA](https://arxiv.org/html/2510.24402v1), [AutoRAG pipeline optimisation (Red Hat)](https://www.redhat.com/fr/blog/autorag-pipeline-optimization-red-hat-openshift-ai)
- [Elastic state of search AI 2026](https://www.elastic.co/pdf/elastic-state-of-search-ai-2026.pdf), [The retrieval rebuild (VentureBeat)](https://venturebeat.com/ai/the-retrieval-rebuild-why-hybrid-retrieval-intent-tripled-as-enterprise-rag-programs-hit-the-scale-wall), [The AI context gap (VentureBeat)](https://venturebeat.com/ai/the-ai-context-gap-enterprise-ai-organizations-have-a-trust-problem-not-a-retrieval-problem-and-most-are-still-building-the-fix)
