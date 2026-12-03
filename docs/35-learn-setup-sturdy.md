---
title: Learn It in Minutes; Set Up in an Afternoon; Hard to Break
summary: Concept for W93 to W95 (accepted 2026-12-03). Twenty features that turn the platform into a product people can pick up alone. First a person learns it in minutes (a first-run guide, a getting-started checklist by role, what to ask, empty states that teach, help beside every screen, a help space that answers questions about Second Brain from its own manual, and what's new). Then an admin sets it up in an afternoon (the setup checklist in the console, company templates, sample data before the first sync, guided connectors, invitations and a launch kit, who got going, and a go-live verdict). Then it's hard to break (a preflight before every upgrade, configuration that explains itself, errors people can act on, an hourly end-to-end probe, a status page for members, and backups proven every week). Sample and help documents are never cited as company knowledge (LAW-50 proposed). No new service, store or Go module.
---

# Learn it in minutes; set up in an afternoon; hard to break

| Version | Date | Owner | Status | Related |
|---|---|---|---|---|
| 0.2 | 2026-12-03 | Product lead | Accepted by the user 2026-12-03, with every recommended decision | [Principles](01-principles.md) · [sb-onboarding(7)](../manual/sb-onboarding.7.md) · [sb-tour(7)](../manual/sb-tour.7.md) · [sb-errors(7)](../manual/sb-errors.7.md) · [34-any-model-local.md](34-any-model-local.md) · [PRD waves](03-prd.md#waves) |

## Summary

W90 to W92 are built (`e045ee04`, `c84c5cd4`; state `72d6ad78`): any model behind the one gateway, the whole system on one machine with `make local`, and models chosen and watched per job.

The user asked this round for productization: low-hanging fruit that gets people ramped up and understanding how to use the product, and that makes it a more robust system. Ninety-two waves have built a deep product, and that depth is now the problem a new person meets first. The web UI has six tabs and more than fifty panels; the console has dozens of sections; the manual has 44 pages. All of it is specified, tested and documented, but almost none of it is *taught* inside the product.

### What already exists

- **For a company's IT team:** sb-onboarding(7), a day 0 to 90 runbook with gates, and sb-tour(7), fifteen minutes from manifest to approved action. Both are pages to read; nothing in the console tracks where a company is in them.
- **For a member:** the space's *Start here* list (SB-1706), *What changed this week* (SB-1708), *Who's who* (SB-3906), suggested questions per space (SB-3307, up to 12 by SB-4906), keyboard shortcuts (SB-2403) and a `welcome` notification when SCIM adds someone to a space (SB-4006). The first time someone signs in, the Answer tab is an empty box.
- **For a trial:** `make local` seeds `acme-logistics` (SB-9203) on one machine, but a real cell has nothing to ask about until its first sync drains, which can take days on a big Drive (SB-6004).
- **For robustness:** the doctor (`sb selfhost doctor`, `sb local doctor`), `sb cell check-config` (SB-2604), the error registry with a remedy on every code (sb-errors(7)), health with checks and gauges (SB-3203), the cell notice banner (SB-3207), a monthly restore drill on the box (SB-1803), `install.sh --support` (SB-1808), and the updater that admits a release (SB-1505).

So the parts are there but they fall short in six ways:

1. **Nothing teaches the product inside the product.** No first-run guide, no checklist, no help panel; the manual lives on the docs site.
2. **Empty screens explain nothing.** Most panels render nothing at all when empty (`if (items.length === 0) return null`), so a new person can't tell a feature from an absent one.
3. **Setup progress is invisible.** An admin can't see which of sb-onboarding(7)'s gates pass without running five commands.
4. **There's nothing to try before the data arrives**, outside `make local`.
5. **Rollout is left to the customer.** No invitation, no launch message, no measure of who got going.
6. **Upgrades and configuration fail late.** The updater checks a release's signature, not whether this cell's configuration, backups and gates are fit for it; an unknown key says *unknown field* without suggesting the right one; and nobody notices a broken answer path until a person asks.

Three feature waves, twenty tickets: **W93 Learn It in Minutes**, then **W94 Set Up in an Afternoon**, then **W95 Hard to Break**.

## What others do, December 2026

| Product | What it does that matters here |
|---|---|
| **Glean** | A setup checklist for admins, a phased rollout (a first group of 100 to 300 across departments), an invitation email from the admin console, launch email templates, a 60-minute kickoff and weekly office hours. Its own community says setup time is driven by identity, connector scope and permissions, and advises starting narrow. |
| **Microsoft 365 Copilot** | A prompt gallery inside the product (suggested, your own, your team's), an adoption site with onboarding kits, email templates and a success kit for the people running the rollout. |
| **Metabase** | A first-run wizard that asks the use case and shapes what the admin sees next, a sample database to explore before connecting real data, and a getting-started tutorial afterwards. |
| **Linear** | A short welcome tutorial on first sign-in that introduces the command menu, restartable later by searching "welcome tutorial", and a shortcut help screen. |
| **Notion AI** | Help guides and agent templates (an onboarding agent among them) inside the workspace, and guidance on how to ask for better answers. |
| **GitLab self-managed** | Before every upgrade: check the configuration, wait for background migrations, take a backup with secrets, follow the upgrade path, and have a tested rollback plan. |
| **Appcues, Userpilot (onboarding practice)** | Checklists of three to seven items ordered by value, empty states with one call to action and a sample, short contextual tours tied to one key action rather than a forced tour, progressive disclosure, and help on the element itself. |

**What they agree on:** show value before asking for effort; teach in context, not in a manual; a short checklist beats a long tour; give people something to try before their own data is ready; give the rollout team templates and numbers; and check before an upgrade, not after.

**Where we differ, on purpose:**

- **Progress is what a person did, not what they clicked.** A checklist item is done when the trace, the saved answer or the health check says so, never by ticking it.
- **Samples and help are never company knowledge** (LAW-50 proposed). Sample documents and the product's own manual are labelled on every cite, kept in their own spaces, and never cited in an answer about the company unless the person chose them.
- **What to ask is checked as the asker.** A starter question is offered only if its cited documents are ones this person can open (LAW-01), so the gallery never advertises knowledge someone can't reach.
- **Numbers about people stay counts.** Activation is counted per space with at least five people, like Adoption (SB-3804); nobody's progress is shown to anyone else.
- **Nothing outward without a person.** Invitations and launch messages are drafted from templates and sent only after an admin confirms the count.
- **No onboarding SaaS.** The guide, checklist and help are the cell's own code and the manual it already ships; no third-party script runs in the web UI (the CSP stays as it is).

## Keeping it small

Rules 1 to 34 from earlier waves still apply. One more:

35. **Samples and help stay labelled and apart** (LAW-50 proposed). Documents in the `sample` space and the built-in `help` space carry their space on every cite, are left out of every report, eval, recall case, budget share and agent run about the company, and are cited in an answer only when the person asked in that space (or from the help panel). Removing the sample space removes every chunk, trace link and saved answer that cites it.

No new service the cell must run, no new store (a person's guide and checklist state go in the existing per-person preferences, `notify.Prefs`), and no new third-party Go module or npm runtime dependency. Every new web view keeps the existing CSP and uses the theme tokens of the restyle (whichever lands first rebases onto the other).

## The twenty features

| # | Ticket | Wave | Feature | For | What it does | Seen in |
|---|---|---|---|---|---|---|
| 1 | SB-9401 | W93 | A first-run guide | Member | Three steps on first sign-in, each on the real element (ask, open a cite, save), done by doing it, skippable and restartable from Help | Linear, Appcues |
| 2 | SB-9402 | W93 | Getting started, by role | Member, steward | A checklist of three to six items for a member or a steward, ticked by what the person actually did, until done or hidden | Appcues, Userpilot |
| 3 | SB-9403 | W93 | What can I ask? | Member | A gallery of starter questions per space and department template, each offered only if its cited documents are ones this person can open | Copilot prompt gallery |
| 4 | SB-9404 | W93 | Empty states that teach | Everyone | Every view says what it's for, offers one action and links its manual section when it has nothing to show; a test holds every view to it | Appcues |
| 5 | SB-9405 | W93 | Help beside every screen | Everyone | `?` opens the manual section for the current view, searchable offline, with the shortcuts and "restart the guide" | Linear, Notion |
| 6 | SB-9406 | W93 | Ask Second Brain about itself | Everyone | A built-in `help` space made from the manual and runbooks, so "how do I share an answer?" answers with cites into the manual | Notion help, Glean |
| 7 | SB-9407 | W93 | What's new | Everyone | After an update, each person sees once what changed that they can use, by role and rollout | Linear changelog |
| 8 | SB-9501 | W94 | The setup checklist | Admin | The console's first screen until go-live: sb-onboarding(7)'s steps as live checks, each with its fix | Glean, Metabase |
| 9 | SB-9502 | W94 | Start from a company template | Admin | `sb tenant init --template small\|services\|regulated` writes a commented manifest that passes `sb tenant check` as written | Metabase use case |
| 10 | SB-9503 | W94 | Try it before your data arrives | Admin, pilot | A labelled `sample` space of the synthetic company on a real cell, for admins and the pilot group, removed in one command | Metabase sample database |
| 11 | SB-9504 | W94 | Connect a source, guided | Admin | Per connector: what to create at the vendor, where the credential goes, a live check and first-sync progress | Glean setup |
| 12 | SB-9505 | W94 | Invite people and announce it | Admin | Pilot invitation, launch and office-hours messages from templates, sent by email or DM after an admin confirms the count, and a kickoff kit | Glean rollout, Copilot kits |
| 13 | SB-9506 | W94 | See who got going | Admin, steward | Signed in, asked, opened a cite, came back: counts per space, and what new people found nothing on | Glean, Userpilot |
| 14 | SB-9507 | W94 | Ready to go live | Admin, decider | `sb tenant ready`: a go or no-go from the laws, the eval gate, the pilot's numbers, freshness, a passing drill and a gated model, each blocker with its fix | sb-onboarding(7) gates |
| 15 | SB-9601 | W95 | Check before you upgrade | Operator | `sb selfhost preflight --to RELEASE`, also run by the updater: config valid for the new release, a fresh backup, the drill passed, disk, gates current | GitLab upgrades |
| 16 | SB-9602 | W95 | Configuration that explains itself | Operator | Every configuration error with its line, a "did you mean", and its manual anchor; `sb config explain KEY` | Compilers, GitLab check |
| 17 | SB-9603 | W95 | Errors people can act on | Everyone | Every error in the web shows the registry's remedy in the person's language, a help link and a trace id to copy; never a bare status | Stripe errors |
| 18 | SB-9604 | W95 | A question asked every hour | Operator | A probe asks the `help` space end to end every hour (retrieval, model, citation check), on health, alerting after two failures | Synthetic monitoring |
| 19 | SB-9605 | W95 | A status page for members | Everyone | `/status`: asking, search, chat apps and each source's freshness, with the current notice, in plain words | Status pages |
| 20 | SB-9606 | W95 | Backups proven every week | Operator | The restore drill weekly on every kind of cell, checking the copy's audit chain and row counts, on health and the admin's week | GitLab, SRE practice |

## W93 Learn it in minutes (epic E94, SB-9401 to SB-9407)

The goal is that a person who has never seen Second Brain asks a good question, checks a cite and saves an answer in their first five minutes, alone, and can find help for any screen without leaving it.

### S93.1 First five minutes

**SB-9401 A first-run guide.** On a person's first sign-in to the web, a guide of three steps points at the real element: **Ask** (the ask box, with one of SB-9403's starters to try), **Check** (a cite chip on the answer, opening its passage, SB-3001) and **Keep** (Save, SB-1703). A step is done when the person does it, not when they press Next; *Skip* ends it. It never shows again once done or skipped, and *Restart the guide* is in Help (SB-9405). State in the person's preferences (`notify.Prefs.Guide`: steps done, skipped at), read and written through `GET|PUT /v1/me/onboarding`. Keyboard and screen-reader accessible (focus moves to the step, Esc skips, `prefers-reduced-motion` honoured); no overlay blocks the page. Not shown in chat apps, the MCP endpoint or the help page.
*Laws:* LAW-01, LAW-09. *Acceptance:* a new person sees step 1; asking completes it; reloading resumes at step 2; skipping hides it for good across devices; the axe check (SB-6107) passes with the guide open.

**SB-9402 Getting started, by role.** A checklist on the Answer tab's empty state: for a member, *ask a question*, *open a source*, *save an answer*, *choose your notifications*, *ask from Slack, Teams or Mattermost* (only if the cell has a chat app) and *connect an AI tool* (only if MCP is on); for a steward of any space, *open your review queue*, *set your start-here list*, *add three suggested questions*, *answer a question waiting for you*. Each item is ticked from what the person did (their traces, saved answers, preferences, review marks, `ask.Suggested`), never by hand; three to six items, ordered by value. Hidden when done or when the person hides it. `GET /v1/me/getting-started`.
*Laws:* LAW-09. *Acceptance:* a fixture person who asked and saved sees two of five done; a steward sees the steward items; the list says nothing about anyone else.

**SB-9403 What can I ask?** A gallery on the empty Answer tab and in Help: the space's suggested questions (SB-3307), then up to five starters from the space's department template (`catalogue.json` gains `starters` per template, sb-departments(7)), each with the space it asks in. A template starter is offered in a space only after the evals job has answered it there with at least one cite (as a steward, recorded in `state/spaces/NAME/starters.json` with the cited document ids, no text); a person sees it only if they can open at least one of those documents now (LAW-01). **Try it** asks as the person. Stewards see which starters are offered and can hide one.
*Laws:* LAW-01, LAW-14. *Acceptance:* in the seeded company, operations' starters show to an operations member and not to a finance-only member; a starter whose only cited document the person can't open isn't shown; hiding one removes it.

**SB-9404 Empty states that teach.** Every view in the web UI that can be empty (each tab and panel: Saved, Legwork, Inbox, Questions, Handover, Documents, every console section) shows, when empty, one sentence on what it's for, one action, and a link to its manual section, instead of rendering nothing. One component (`web/src/Empty.tsx`) with a registry of view, sentence, action and manual anchor. `web/src/empty.test.tsx` renders every registered view with no data and fails on a blank render or an anchor missing from the manual.
*Laws:* none new. *Acceptance:* every registered view renders its empty state; deleting an anchor from the manual fails the test with the view's name.

### S93.2 Help where you are

**SB-9405 Help beside every screen.** `?` (and a Help button in the header) opens a side panel with the manual section for the current view (from SB-9404's registry), a search over the whole manual, the keyboard shortcuts (SB-2403), *What can I ask?* (SB-9403) and *Restart the guide*. The manual's HTML is built by `tools/site/build.py` into the web bundle at build time, so help works offline and through the CSP; it's the release's own manual, so it matches the running version. Admin-only pages (runbooks, sb-cell(5)) are shown only to admins.
*Laws:* LAW-09. *Acceptance:* `?` on the Saved tab opens the saved-answers section; a search for "share" finds the sharing section; a member's search finds no runbook.

**SB-9406 Ask Second Brain about itself.** A built-in `help` space, the same in every cell: the manual's member and steward pages (and, for admins, the runbooks and admin pages) indexed as documents with sections (SB-3002), rebuilt when the release changes (ADR-0013), holding no tenant data. A person asks it from the help panel or by choosing the space; the answer cites manual sections like any other answer, and the composer, the citation check and the gate are the same. It never answers a question asked in a company space, and a company answer never cites it (LAW-50 proposed). Costs count against the person's limits like any ask; with no model gated, it gives passages (SB-5602), which for a manual is often enough.
*Laws:* LAW-01, LAW-14, LAW-50 (proposed). *Acceptance:* "how do I share an answer?" in the help space cites sb-ask(3)'s sharing section; the same question in a company space cites nothing from the manual; a member's help answer never cites a runbook.

**SB-9407 What's new.** Each release's `living/CHANGELOG.md` entry gains an `audience:` (member, steward, admin) per line. After an update, a person sees once, in the help panel's header and as a dismissible line on the Answer tab, the lines for their roles, leaving out features behind a rollout (SB-5106) that aren't on for them, each with its manual link. `GET /v1/whats-new`; seen state in `notify.Prefs`. Chat apps don't show it.
*Laws:* LAW-09. *Acceptance:* after a fixture update, a member sees the member lines only, once; a feature in a 14-day pilot shows only to its pilot group.

## W94 Set up in an afternoon (epic E95, SB-9501 to SB-9507)

The goal is that a company's IT team goes from an empty manifest to a pilot asking real questions in one afternoon without the platform team, knows at every step what's done and what's next, has something to try before its data arrives, and knows with evidence when it's ready to go live.

### S94.1 Set up

**SB-9501 The setup checklist.** Until the cell is marked live, the console opens on a checklist of sb-onboarding(7)'s steps, each a live check: sign-in works (an OIDC sign-in recorded), SCIM syncing (a provision within the last day), at least one connector through its first sync (SB-6004), spaces with active stewards (SB-3102), a pilot group with members, a model gated for `ask` (SB-9107) or passages only stated, backups taken and a drill passed, and `sb tenant verify` passed. Each step names its state, its evidence (a time, a count) and its fix with a manual anchor. Read from health, checks and the audit log; never ticked by hand. `GET /v1/admin/setup`, `sb tenant setup` (exit non-zero while anything fails).
*Laws:* LAW-09. *Acceptance:* a fresh fixture cell shows every step open with its fix; after the fixture's first sync, that step shows done with its time; the anchors exist in the manual (a test like SB-2605's).

**SB-9502 Start from a company template.** `sb tenant init --template small|services|regulated --name NAME` writes a commented `tenant.yaml`: departments chosen from sb-departments(7) (small: company, operations, sales and support; services: adds delivery, finance and people; regulated: adds legal and compliance with restricted spaces and stricter retention), `exclude` lines for HR, legal and board sources, a pilot group, and budgets and limits sized for the template. Each comment names the manual section. The file passes `sb tenant check` as written; `sb tenant templates` lists them. Templates are data in `internal/core/manifest/templates/`, held to the manual by a test.
*Laws:* LAW-07. *Acceptance:* each template's output passes `sb tenant check`; no template has a secret or a real name; the catalogue test fails if a template names a department the catalogue doesn't have.

**SB-9503 Try it before your data arrives.** `sample: true` in sb-tenant(5) (or `sb space add-sample`) loads the synthetic `acme-logistics` documents (`examples/local/share`) into a space named `sample`, visible to admins and the pilot group only, with its starter questions. Every cite from it says **Sample**, and LAW-50 (proposed) keeps it out of company answers, reports, evals, recall, budgets per space and agent runs. `sb space remove-sample` (and the console) removes its chunks, its traces' links, its saved answers and shares, with one audit row; the setup checklist (SB-9501) nudges removal once a real connector has synced.
*Laws:* LAW-01, LAW-14, LAW-50 (proposed). *Acceptance:* a pilot member's sample question answers with a **Sample** cite; a company-space answer never cites it; after removal no chunk, saved answer or share refers to it; a non-pilot member can't see the space.

**SB-9504 Connect a source, guided.** A console screen per connector kind (Drive, Slack, Linear, HubSpot, Microsoft 365, Atlassian, Box, Dropbox, GitLab, Zendesk, sites, folder): what to create at the vendor and the read-only scopes, where the credential goes (the vault path, never a key field), **Check** running the existing check (`wire.CheckConnector`, SB-6507) and showing each failure class with its fix (SB-3201), then the first sync's progress (SB-6004). The steps come from `docs/runbooks/connectors.md`, held to the screen by a test.
*Laws:* LAW-07. *Acceptance:* the Drive fixture's **Check** shows the missing-scope failure with its fix; after a fixture sync, progress shows the count drained; no screen has a secret input.

### S94.2 Roll out

**SB-9505 Invite people and announce it.** Three templates, each previewed with the company's name, its spaces and its starters (SB-9403): the pilot invitation, the company launch, and the office-hours notice. An admin chooses a SCIM group and a channel (email, SB-2307, or a chat DM, SB-2101), sees how many people it goes to, and confirms; each person gets each template once (recorded, audited). The manual gains a kickoff kit (sb-onboarding(7), Kickoff): a 30-minute agenda using the sample or real spaces, and what to measure. `POST /v1/admin/announce` with `confirm` carrying the count shown.
*Laws:* LAW-09, LAW-12. *Acceptance:* the preview names the group's size; sending without the matching count is refused; sending twice reaches nobody twice; a person removed from the group before sending gets nothing.

**SB-9506 See who got going.** Admin console and weekly report: per space with at least five members (smaller spaces grouped as *other*), how many people signed in, asked, opened a cite, saved an answer and came back in their second week, over the last 30 days, with the guide's completion rate (SB-9401); and the topics new members found nothing on (SB-3101) in their first two weeks, for stewards. Counts only, no names (like SB-3804).
*Laws:* LAW-09. *Acceptance:* the fixture's funnel counts match its traces; a four-person space is under *other*; no response holds a person's id.

**SB-9507 Ready to go live.** `sb tenant ready` and a console card give a go or no-go: `sb tenant verify` passed in the last 7 days, the eval gate green, the pilot's thumbs-up at least 70% and `unknown` refusals under 1% per connector (sb-onboarding(7) Gate 1), freshness under 15 minutes, a restore drill passed, a model gated or passages-only stated, no open critical or high finding, and the sample space removed or kept on purpose. Each blocker has its fix; the command exits non-zero on no-go. Marking the cell live (`sb tenant live`) needs a go, ends the setup checklist and is audited.
*Laws:* LAW-14, LAW-17. *Acceptance:* the fixture is no-go with each blocker named; fixing them gives go; `sb tenant live` on a no-go is refused.

## W95 Hard to break (epic E96, SB-9601 to SB-9606)

The goal is that an upgrade is checked before it starts, a configuration mistake explains itself, every error tells a person what to do, and the cell notices a broken answer path and an unrestorable backup before anyone else does.

### S95.1 Before it breaks

**SB-9601 Check before you upgrade.** `sb selfhost preflight --to RELEASE` (and the updater before it admits a release, SB-1505) checks: this cell's configuration validates under the new release's schema (from the bundle), a backup newer than 24 hours, the last restore drill passed, disk runway for the new images (SB-3206), no job or migration in flight, and every gated model's record current for the new release's suite versions (SB-9107; a stale one means passages only after the upgrade, so it's named). It refuses with each reason and its fix; `--force` proceeds and is audited. The result is on health and in the admin's week.
*Laws:* LAW-17. *Acceptance:* a fixture with a 30-hour-old backup is refused naming it; a config using a key the new release removes is refused with the key; `--force` proceeds with an audit row.

**SB-9602 Configuration that explains itself.** Every error from `sb tenant check`, `sb cell check-config` and `sb space init` gives the file, line and column, what's wrong, a "did you mean" for an unknown key (edit distance of 2 or less against the schema at that path), and the manual anchor of the key. `sb config explain PATH` (for example `model.routes.ask`) prints the manual's text for the key, its default and an example. A test walks every key of sb-tenant(5), sb-cell(5) and sb-space(5)'s schemas and fails on one with no anchor.
*Laws:* none new. *Acceptance:* `modle:` suggests `model`; `sb config explain model.region` prints its section; removing an anchor fails the test with the key.

**SB-9603 Errors people can act on.** The web shows every API error through one component: the registry's remedy (sb-errors(7)) in the person's language, a link to the manual section, and the trace id with a Copy button; never a bare status code, a Go error string or a stack. Every registry code gains a translated remedy in every catalogue language (en, de, fr, es, it, nl); `web/src/errors.test.tsx` renders each code and fails on a missing translation or link. Chat apps get the same remedy line.
*Laws:* LAW-07. *Acceptance:* an `EPERM` from the fixture shows its remedy and trace id in German for a German person; a test-injected 500 shows the generic remedy, never the body.

### S95.2 Notice first

**SB-9604 A question asked every hour.** The jobs service asks a fixed question of the `help` space (SB-9406) every hour as a service identity: retrieval, the model (or passages), and the citation check end to end, with no company data involved. Health `probe` shows the last result, its time and its parts (SB-6406); two failures in a row raise an alert through the existing webhook (sb-observability(7), Alerts) and a line in the admin's week. The probe's traces are left out of every report and budget, and keep no answer text.
*Laws:* LAW-14, LAW-50 (proposed). *Acceptance:* with the fake model down, the second probe alerts and health names the failing part; the probe never retrieves from a company space.

**SB-9605 A status page for members.** `/status` (signed in) says in plain words whether asking, search and each chat app work now, each source the person's spaces use with its freshness (*up to date*, *a few hours behind*, *not syncing*), and the current cell notice (SB-3207). It names no internals (no host, version or error text) and only sources in the person's spaces. Linked from the error component (SB-9603) and Help.
*Laws:* LAW-01, LAW-09. *Acceptance:* with the fixture's Drive failing, a member of a Drive space sees *not syncing* for it; a member of no Drive space doesn't see Drive; nothing on the page names a host or version.

**SB-9606 Backups proven every week.** The restore drill (SB-1803) runs weekly on every kind of cell (the box's timer, and the jobs service for `make cell` and cloud cells against a scratch database), and checks more than tables: the copy's audit chain verifies (`sb audit verify` against the copy) and its row counts are within 1% of the live database's at dump time. Health warns after 9 days without a passing drill and fails after 16 or on a failed one; the admin's week and the setup checklist (SB-9501) show it.
*Laws:* LAW-13, LAW-17. *Acceptance:* a fixture dump with a broken chain fails the drill naming the chain; health warns on day 10; `make cell` records a drill.

## What we leave out

- **A third-party onboarding tool** (Appcues, Pendo, Userpilot). They need a script in the web UI and send behaviour off the cell; the guide and checklist are a few hundred lines of our own.
- **Video tutorials and an LMS.** The kickoff kit and the help space cover it; videos go stale with every release.
- **A public sandbox on the internet.** `make local` and the sample space cover trying it; a public sandbox is a new service to secure.
- **Product analytics beyond counts.** No click tracking, no session replay; the funnel (SB-9506) is from the traces the cell already keeps.
- **A setup wizard that writes the manifest in the browser.** The manifest stays in git (sb-onboarding(7)); the templates (SB-9502) and the checklist (SB-9501) do the guiding.

## Decisions for the user

Decided by the user 2026-12-03: every recommended option.

1. **Scope and order.** *Recommended:* all twenty in the order W93 (learn), W94 (set up), W95 (hard to break). *Other:* W95 first, then W93 and W94.
2. **The first-run guide (SB-9401).** *Recommended:* three contextual steps on first sign-in, done by doing them, skippable and restartable from Help. *Other:* no guide; the getting-started checklist only.
3. **The help space (SB-9406).** *Recommended:* a built-in `help` space from the manual that answers with cites through the normal ask path, asked only from the help panel or by choosing the space, never mixed into company answers (LAW-50 proposed). *Other:* help panel search only, no model answers.
4. **Sample data on real cells (SB-9503).** *Recommended:* opt-in with `sample: true`, admins and the pilot group only, labelled on every cite, removed in one command. *Other:* sample data only in `make local` and demo cells.
5. **Invitations and announcements (SB-9505).** *Recommended:* drafted from templates and sent by the cell only after an admin confirms the count, once per person. *Other:* the cell drafts them and the admin copies and sends them from their own mail.
6. **Activation numbers (SB-9506).** *Recommended:* counts per space with at least five members, smaller spaces grouped, no names. *Other:* company-wide totals only.
7. **The go-live bar (SB-9507).** *Recommended:* a no-go blocks `sb tenant live`, using sb-onboarding(7)'s Gate 1 numbers (70% thumbs-up, under 1% unknown refusals). *Other:* advisory only; the admin can mark the cell live anyway.
8. **Upgrade preflight (SB-9601).** *Recommended:* the updater refuses on a failed preflight, with `--force` audited. *Other:* warn only.
9. **The hourly probe (SB-9604).** *Recommended:* the `help` space only, so no company data is read by a service identity. *Other:* also one question per space, run as a named steward who agreed to it.
10. **What's new (SB-9407).** *Recommended:* shown once per person, filtered by role and rollout. *Other:* a changelog page in Help only.
11. **The restyle branch.** *Recommended:* build the server, CLI and manual parts now, and the new web views after the restyle is merged, using its theme tokens, so neither has to be redone. *Other:* build the web views now on the current styles and rebase the restyle onto them.
12. **LAW-50.** *Recommended:* propose it, with a law test over answers, reports, evals and agent runs. *Other:* a rule only, no law.
13. **Hardening after.** *Recommended:* no separate hardening wave: W95 is itself robustness work, each ticket carries its tests, and W89's checks run on everything new. *Other:* a short hardening wave W96 after W95.

## Still open from earlier waves

- **SB-9207** (selfhost with Ollama on Docker Desktop) is In review; on the user's machine `glm-5.2:cloud` doesn't pass the core gate, so asks give passages until a model passes (the user's choice of model is open).
- **SB-8203** and **SB-7603 to SB-7606** need sandbox accounts; **SB-8202** a real calendar; **SB-8801**, **SB-1104** and **SB-1105** real accounting and HR accounts; **SB-6501 to SB-6504** real Box, Dropbox, GitLab and Zendesk accounts; **SB-5901** a Microsoft 365 tenant and **SB-6201**, **SB-6204** an Atlassian site; **SB-1605** and **SB-2601** a real Linux VM; **SB-903** and **SB-908** a GCP project; **SB-9005** and **SB-9006** are In review.
- **LAW-23** stays red while E13 portfolio grants are parked (Q-01).

## Sources

- [Glean: rollout strategy](https://docs.glean.com/get-started/golive/launch-preparation)
- [Glean: roll out to teammates](https://docs.glean.com/get-started/golive/roll-out-glean-to-teammates)
- [Glean community: what drives setup time](https://community.glean.com/en/public/resources/what-actually-drives-gleans-setup-time-and-how-can-teams-make-it-smoother-2026-04-23)
- [Microsoft 365 Copilot prompt gallery](https://learn.microsoft.com/copilot/microsoft-365/copilot-prompt-gallery)
- [Microsoft Copilot user onboarding toolkit](https://adoption.microsoft.com/copilot/user-onboarding-toolkit/)
- [Metabase: setting up Metabase](https://www.metabase.com/docs/latest/getting-started/setting-up-metabase)
- [Linear: first-time user experience](https://linear.app/changelog/2019-05-09-first-time-user-experience)
- [Notion: how to get better answers from Notion AI](https://www.notion.com/help/guides/how-to-get-better-answers-from-notion-ai)
- [GitLab: before you upgrade](https://docs.gitlab.com/update/plan_your_upgrade/)
- [Appcues: value-first onboarding](https://www.appcues.com/product-adoption-academy/value-first-onboarding)
