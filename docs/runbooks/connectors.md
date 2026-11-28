---
title: Connector syncs
summary: Why a connector's sync fails, by the class health shows, and how to fix it (SB-3201).
---

# Connector syncs

`GET /v1/admin/health` names the class of a connector's last failed sync in `failure`, and links the section below in `fix` ([sb-admin(3)](../../manual/sb-admin.3.md)). The cell keeps only the class: look at the source's own admin console for the detail. Every class is a warning until the next sync succeeds.

## auth

The source answered 401 or 403, or said the credentials were revoked. The connector's credentials have expired, been rotated, or lost a permission.

1. Check in the source's admin console that the connector's app, token or service account still exists and still has read access.
2. Put new credentials in the vault under the connector's name, as at install ([sb-connector(3)](../../manual/sb-connector.3.md)).
3. Wait for the next sync, about a minute, and check that health shows a new `last_success`.

## rate_limited

The source answered 429: the connector asked faster than the source allows. Syncs back off and repeat their work, so nothing is lost.

1. If it lasts more than an hour, check whether another tool shares the same app or token and its quota.
2. Ask the source's admin for a higher quota, or give the connector its own app.

## unreachable

The cell got no answer: a name that doesn't resolve, a TLS error, a refused connection or a timeout.

1. Check the source's status page.
2. From the cell's network, check that the source's host resolves and answers on 443.
3. On a self-hosted cell, check the box's outbound proxy and clock; a clock far off breaks TLS.

## source_error

The source answered with a 5xx, or the sync failed in a way the cell can't place. It is never treated as fine.

1. Check the source's status page.
2. If the source is up, run `sb index refresh CITE --reason TEXT` on one document the connector should have, to see whether one document or the whole sync fails ([sb(1)](../../manual/sb.1.md)).
3. If it keeps failing, send `install.sh --support` (self-hosted) or tell the maintainers the connector's kind and the time of `last_failure`.

## Setting up Box, Dropbox, GitLab, Zendesk and public sites

`sb selfhost check-connector VENDOR --config FILE` ([sb(1)](../../manual/sb.1.md)) checks one of these sources (SB-6507) and names the section below for each line that fails or warns.

## box-app

Box doesn't report an app's scopes, so this line warns until you have confirmed it in the Box Developer Console.

1. Make the app a Server Authentication (Client Credentials Grant) app, authorised by the enterprise's admin.
2. Give it **Read all files and folders** only: not *Write*, *Manage users*, *Manage groups* or *Manage enterprise*.
3. Put `{"client_id", "client_secret", "enterprise_id"}` in the vault at `connectors/docs`.

## box-folders

A folder in `connectors.docs.folders` doesn't answer: its id is wrong, or the app's service account isn't a collaborator on it. Add the service account to the folder as a *Viewer*, or fix the id (the number in the folder's address).

## dropbox-app

Dropbox doesn't report a team token's scopes, so this line warns until you have confirmed them in the App Console: `files.content.read`, `sharing.read`, `team_info.read`, `members.read` and `team_data.member`, and nothing that writes. Put `{"access_token", "admin_member_id"}` in the vault at `connectors/docs`.

## dropbox-folders

A path in `connectors.docs.folders` doesn't list: check it is a team folder or a member folder the admin in `admin_member_id` can see, written as Dropbox shows it (`/Sales`).

## gitlab-token

The token doesn't sign in, or has a scope that can write. Make a personal or group access token with **read_api** and **read_repository** only (not `api`, `write_repository` or `sudo`), from an account that can see every project you name and look users up by email (an administrator on self-managed GitLab), and put `{"token", "webhook_secret"}` in the vault at `connectors/code`.

## gitlab-projects

A project in `connectors.code.projects` doesn't answer. Write it as `group/project`, as in its address, and check the token's account is a member of it.

## zendesk-token

The token doesn't sign in, or has a scope beyond `read`. Zendesk API tokens can always write, so use an OAuth client with the `read` scope only, and put `{"oauth_token"}` in the vault at `connectors/tickets`.

## zendesk-views

A space's `support_view` doesn't answer: the id is wrong, or the OAuth account can't see the view. Use the number in the view's address, and make the view shared.

## sites

A site a space names doesn't answer, or has no `sitemap.xml` at its root. Check the address in sb-space(5) `sites`, that the cell can reach it, and that the site publishes a sitemap; robots.txt may also keep the brain out of a path on purpose.

## Alert rules

Health is also on `/metrics` as `sb_health_warning{check}` and `sb_health_unknown{check}` ([sb-observability(7)](../../manual/sb-observability.7.md#health-as-gauges-exactly-sb-3203)). A connector line is `check="connector:KIND"`.
