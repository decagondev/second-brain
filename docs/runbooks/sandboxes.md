---
title: Sandboxes for the write tools
summary: The free developer accounts the agents' write tools need before they are proved on real vendors (SB-8203, SB-9005), where each secret goes, and the one command that proves each once it is there.
---

# Sandboxes for the write tools

The agents' write tools (sb-agents(7), Agents that act) are built against recorded fakes. Each stays In review (SB-7603 to SB-7606, SB-8203) until it has run against a real vendor's sandbox. Nothing here touches a company's live account: every account below is a free developer or trial account made for this, holding only test data.

Each account's credential goes in the cell's vault at the path below, as JSON, owner-only (`chmod 600`). `sb selfhost check-connector VENDOR --config build/selfhost/cell.json` then checks it can do exactly what the tool declares and no more (ADR-0026), and `sb prove TICKET --config build/selfhost/cell.json` proves the ticket once its runner is there (sb(1)).

| Tool | Vendor | Free sandbox | Vault path | Scopes |
|---|---|---|---|---|
| `crm-note`, `crm-task`, `crm-field` | HubSpot | A developer account's test portal (developers.hubspot.com, Create a developer account, then a test account) | `vault://tenants/TENANT/connectors/crm` | `crm.objects.companies.read`, `crm.objects.deals.read`, `crm.objects.contacts.read`, and for the write tools `crm.objects.deals.write` and `crm.objects.notes.write`, never `crm.objects.owners.write` |
| `support-tag`, `support-priority`, `support-assign`, `support-note`, `support-reply` | Zendesk | A Zendesk sandbox or a free trial subdomain (zendesk.com/register) | `vault://tenants/TENANT/connectors/tickets` | An API token of an agent account; tickets read and update only |
| `jira-issue` | Jira Service Management | A free Atlassian Cloud site (atlassian.com/try) with one service project | `vault://tenants/TENANT/atlassian` | An API token of an account with Browse and Create issues on that project only |
| `doc-draft` | Google Drive or SharePoint | A Google Workspace trial, or a Microsoft 365 developer tenant (developer.microsoft.com/microsoft-365/dev-program) | `vault://tenants/TENANT/connectors/docs` or `vault://tenants/TENANT/msgraph` | Drive: `drive.file` on the space's drafts folder only; SharePoint: `Sites.Selected` on one site |
| `issue-comment`, `issue-label`, `draft-pr` | GitHub | A free organisation with one test repository | `vault://tenants/TENANT/connectors/code` | A fine-grained token on that one repository: Issues read and write, Pull requests read and write, Contents read; never Administration |
| `issue-comment`, `issue-label`, `draft-pr` | GitLab | A free GitLab.com group with one test project | `vault://tenants/TENANT/connectors/code` | A project access token with `api` on that one project, Developer role |
| `linear-issue` | Linear | A free Linear workspace | `vault://tenants/TENANT/connectors/tickets` | A personal API key in a workspace made for the test |
| `chat-post` | Slack | A free Slack workspace made for the test | `vault://tenants/TENANT/connectors/chat` | The bot's `chat:write` in one channel |
| `calendar-hold` | Google Calendar or Outlook | The same Workspace trial or developer tenant | `vault://tenants/TENANT/calendar` or `vault://tenants/TENANT/msgraph` | Calendar events on one test person's calendar |
| `mail-send` | the company's mail server | A test mailbox on the developer tenant | `vault://tenants/TENANT/email` | Send as one test address |

## Steps

1. Make the account and its test data: two companies and a deal in HubSpot, three tickets in Zendesk, one service project in Jira, a drafts folder, one repository, one channel.
2. Put the credential at its vault path, owner-only.
3. Run `sb selfhost check-connector VENDOR --config build/selfhost/cell.json`. It names any scope that is missing, or any it has and shouldn't.
4. Run `sb record` for the vendor (sb(1)) to refresh its recorded fake from the sandbox; commit the recording, which holds no secret.
5. Run `sb prove` for the ticket; attach the signed proof to the ticket's Progress section, and move it from In review.

## Never

- A company's live account. The write tools only ever act on a sandbox until a person has proved them there.
- A token with more than the table's scopes. `check-connector` refuses it.
- A tool that moves money: there is none, and none can be declared (LAW-48).
