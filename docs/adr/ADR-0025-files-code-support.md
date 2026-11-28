---
title: "ADR-0025: Box, Dropbox, GitLab, Zendesk and public sites are reached through adapters built with the standard library, read-only, and ServiceNow and Salesforce wait"
summary: "Box, Dropbox Business, GitLab, Zendesk and a company's public sites, each an adapter over the vendor's REST API (or the site's sitemap) with no new Go module, read-only, with the vendor's own permissions as each item's ACL, built against a recorded fake. ServiceNow and Salesforce wait while their access rules can't be evaluated from their APIs."
---

# ADR-0025: Box, Dropbox, GitLab, Zendesk and public sites are reached through adapters built with the standard library, read-only, and ServiceNow and Salesforce wait

| Status | Date | Deciders |
|---|---|---|
| Proposed (plan, W64) | 2026-11-28 | Platform lead (the user) |

## Context

The cell reaches Google Workspace, Microsoft 365 (ADR-0023), Confluence and Jira (ADR-0024), Slack, Mattermost, Teams, Linear, HubSpot, GitHub and file shares. Elastic's 2026 survey found 65% of IT leaders say their AI apps use less than a quarter of their data. Box and Dropbox hold many companies' files, GitLab many engineering teams' code and issues, Zendesk many support teams' answers, and a company's own help site is often its best-kept documentation. The W62 to W64 review (2026-11-28, [25-sharper-faster-wider.md](../25-sharper-faster-wider.md)) also looked at ServiceNow, whose knowledge base is governed by user criteria scripts, and Salesforce, whose sharing rules and role hierarchy can't be read as a list of who may open a record.

## Decision

- **One adapter per vendor, standard library only.** OAuth or a server token per vendor, JSON over HTTPS, cursor paging. No vendor SDK and no new Go module (ADR-0017's allow-list doesn't change). Secrets at `vault://tenants/TENANT/box`, `…/dropbox`, `…/gitlab` and `…/zendesk`.
- **Read-only.** Read scopes only; `sb selfhost check-connector` refuses a credential with a write scope. Replies to Zendesk tickets are drafts a person sends (SB-6505), as for Jira Service Management.
- **Permissions at sync, deny when unknown.** Box collaborations, Dropbox members, GitLab project and group membership and Zendesk user segments and groups become each item's ACL copy (LAW-01). A member the API won't resolve, or a Zendesk segment by tag, grants nothing (LAW-03). A shared link open to the company or to anyone counts as wide (SB-5401).
- **Public sites only where a space names them**, read from their sitemap, obeying robots.txt and staying on the named host and path; their pages are open to everyone in the tenant because they are public.
- **Recorded fakes first.** Every adapter is built and tested against a recorded fake; a real run stays In review until `sb prove` (SB-6001) passes on one.

## Alternatives rejected

- **ServiceNow in place of Zendesk.** User criteria are scripts the brain can't evaluate, so most articles would deny. It comes back if a company asks and the API allows it.
- **Salesforce.** Sharing rules, role hierarchy and territory access can't be read as an ACL; HubSpot stays the CRM the brain reads.
- **Custom connectors over MCP.** An MCP server doesn't say who can open what it returns.
- **Vendor SDKs or community Go clients.** They add modules to vet and vendor for a small set of endpoints.
