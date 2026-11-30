---
title: "ADR-0026: The agents' write tools use each vendor's narrowest write scope, on the spaces that allow them, and each needs its own adapter proved on a sandbox"
summary: "The write tools of SB-7603 to SB-7606 (HubSpot notes, tasks and named fields; Zendesk and Jira Service Management replies, tags, priority and assignment; drafts in Drive, SharePoint and Confluence; issue comments, labels and draft pull requests on GitHub and GitLab) each get a standard-library adapter with the narrowest write scope the vendor offers, a credential separate from the read connector's, and a recording made with sb record on a sandbox before the recorded tool is replaced."
---

# ADR-0026: The agents' write tools use each vendor's narrowest write scope, on the spaces that allow them, and each needs its own adapter proved on a sandbox

| Status | Date | Deciders |
|---|---|---|
| Proposed (plan, W81) | 2026-11-30 | Platform lead (the user) |

## Context

W75 (SB-7603 to SB-7606, [29-jobs-reach-run.md](../29-jobs-reach-run.md)) gave agents write tools where the work happens: notes, tasks and a short list of fields in the CRM, replies and triage in the support desk, drafts of documents, and comments, labels and draft pull requests on the code host. Each runs through the tool bus with a grant its decider signed (LAW-39), a receipt and, where the vendor allows it, an undo (LAW-41). The cell runs every one of them as one recorded tool: no vendor has a write adapter yet. W81 (SB-8203, [31-close-prove-team.md](../31-close-prove-team.md)) asked for each to be proved against a real sandbox, and for the scopes HubSpot's writes need to be decided first.

## Decision

- **A write credential is not the read credential.** Each vendor's write tools use their own credential at `vault://tenants/TENANT/VENDOR-write`, so a connector that reads never holds a write scope, and `sb selfhost check-connector` keeps refusing one that does (ADR-0025).
- **The narrowest write scope each vendor offers.**
  - **HubSpot** (crm-note, crm-task, crm-field): a private app with `crm.objects.contacts.write`, `crm.objects.companies.write` and `crm.objects.deals.write`, with their read scopes, and nothing else: no settings, owners, users, files, schemas or automation. Which fields an agent may set stays the space's `crm_fields` list, checked by code (SB-7603); amounts, stages, owners, prices, discounts, revenue and close dates are refused whatever the scope allows.
  - **Zendesk** (support-*): an OAuth client with `tickets:write` and `tickets:read`; a public reply is a customer tool, one tap each (SB-7604).
  - **Jira Service Management** (support-* on a service queue): `write:servicedesk-request` and `read:servicedesk-request`.
  - **Google Drive** (doc-draft): `drive.file`, so the cell can write only files it created, in the space's drafts folder (SB-7605).
  - **SharePoint** (doc-draft): `Sites.Selected`, granted write on the drafts site only.
  - **Confluence** (doc-draft): `write:page:confluence` with the read scopes, on the drafts space only.
  - **GitHub** (issue-comment, issue-label, draft-pr): a GitHub App with `issues: write`, `pull_requests: write` and `contents: write`, installed on named repositories only; a draft pull request comes from a branch the app creates, never the default branch.
  - **GitLab** (the same): GitLab has no narrower write scope than `api`, so a project access token with the Developer role on named projects only, never a group or personal token.
- **One adapter per vendor, standard library only**, as for reading (ADR-0023 to ADR-0025): no SDK and no new Go module.
- **Recorded, then proved.** Each adapter is built against a recording made with `sb record` on the vendor's sandbox, replayed in `make check`, and `sb prove` gets a runner that checks the credential holds exactly the scopes above. Until both exist, the recorded tool stays and its ticket stays In review.

## Alternatives rejected

- **The read connector's credential with write scopes added.** One leaked token would then read and write; the split keeps reading safe when writing is off.
- **Broader scopes for a simpler setup** (HubSpot's CRM-wide scopes, GitHub's `repo`, GitLab group tokens). The tools need little, and the grant model assumes the vendor refuses anything wider.
- **Writing through a company's own MCP servers only** (SB-7607). That stays for tools a company declares; these are the release's own tools, whose limits code checks.
