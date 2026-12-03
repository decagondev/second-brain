---
title: "sb-cell(5)"
man: "5"
summary: A cell's own configuration, which builds every part of the running cell (SB-1501).
---

# sb-cell(5)

## NAME

sb-cell — the configuration of one running cell

## SYNOPSIS

```json
{
  "tenant": "acme-logistics",
  "manifest": "/etc/sb/acme-logistics.yaml",
  "state": "/var/lib/sb",
  "vault": "/var/lib/sb/vault",
  "policies": "/etc/sb/policy",
  "listen": { "api": "127.0.0.1:8080" },
  "base_url": "https://acme-logistics.sb.localhost",
  "oidc": { "client_id": "sb-acme-logistics" },
  "model": { "provider": "extractive" },
  "durable": false
}
```

## DESCRIPTION

The manifest (sb-tenant(5)) says what a tenant's brain is; this file says how one cell runs it: where its state lives, where its secrets are, what it listens on. The cell's services (`sb-api`, `sb-ingest` and `sb-jobs`) each read it with `--config FILE` and build every part of the cell from it in one place, `internal/cell/wire`, so no part is built twice or differently in two services.

A cell refuses to start, with the reason and nothing served, if:

- the file has an unknown field, a missing required field, or a value of the wrong type;
- the manifest doesn't pass `sb tenant check`, or its `tenant` isn't this file's `tenant`;
- the policies don't load, the state or vault directory can't be opened, or the identity provider can't be reached (its discovery document and keys);
- a connector kind in the manifest has a vendor no adapter serves (the cell would answer `Unknown` for all of it for ever);
- `durable` is true and any store has only an in-memory adapter today (see Stores).

It never starts with a part switched off.

## FIELDS

| Field | Type | Required | Meaning |
|---|---|---|---|
| `tenant` | string | yes | The tenant this cell serves; must match the manifest |
| `manifest` | path | yes | The applied manifest (sb-tenant(5)) |
| `state` | path | yes | The cell's own state directory: audit log, kill switches, key wraps, cursors, logs, backups |
| `vault` | path | yes | The local vault root (`vault://tenants/TENANT/…` paths, sb-tenant(5), Secrets) |
| `policies` | path | yes | The policy directory: `platform/*.cedar` and the tenant's own |
| `listen.api` | host:port | yes | Where `sb-api` listens |
| `base_url` | URL | yes | The cell's public address, for sign-in redirects and the links in notifications (sb-ask(3), Notifications) |
| `oidc.client_id` | string | yes | The cell's OIDC client id at the tenant's IdP; its secret is `vault://tenants/TENANT/oidc` |
| `oidc.issuer` | URL | no | The issuer, when it isn't the manifest's `idp` written as `https://` (a local test IdP) |
| `web` | path | no | The built web UI (`web/dist`); without it, `GET /` is not served |
| `mcp_groups` | map group → list | no | (SB-5305) Who may use MCP, and which tools: each IdP group named gets the tool families listed, of `search`, `ask` (with `passage`), `agents`, `research`, `skills` (prompts) and `memory` (the person's memory resource and `memory_propose`, SB-5505). A person in none of the groups is refused (`EPERM`), and a tool not granted to any of their groups isn't listed or callable. Without it, everyone gets every family, as before. It needs `mcp: true` |
| `mcp_clients` | list | no | (SB-6006) The AI tools a token may be made for, by short lower-case name (`claude-code`, `cursor`): with any, `POST /v1/tokens` needs a `client` from the list, and only a token made for a listed tool may use MCP (`EPERM` otherwise). Without it, a token may name any tool or none. It needs `mcp: true` |
| `mcp_tools` | list | no | (SB-7607) A company's own MCP servers whose tools its agents may use (sb-agents(7), Tools from your own MCP servers): each `{ "name", "url", "token"?, "recording", "tools": [{ "name", "class": "read"\|"internal-write"\|"external-write", "undo"?, "never_grant"?, "schema", "effects"? }] }`, at most 50 tools. A tool declaring the effect `money`, or whose name says it pays, refunds, transfers, charges, approves a bill or changes a bank or payee detail, is refused: an agent never moves money (LAW-48). `url` is https (http only on this machine); `token: true` sends the bearer token at `vault://tenants/TENANT/mcp-NAME`; `recording` is the file `sb record mcp` wrote, and the cell doesn't start unless it lists every tool and undo with exactly its declared schema. A schema using anything the code can't check is refused (LAW-42) |
| `languages` | list | no | (SB-6103) The languages the cell's documents are in, by code (`en`, `de`, `fr`, `es`, `it`, `nl`, `pt`, `pl`, `sv`, `da`, `fi`, `nb`, `cs`, `ja`, `zh`, `ko`). With two or more, every question is also searched in each, translated first (sb-ask(3), Languages). Empty or one is none |
| `sync.max_per_minute` | integer | no | (SB-6004) How many documents a minute each connector reads at most, every sync (sb-ingest(7), First syncs); default 600 |
| `wide_group_size` | integer | no | (SB-5401) A group grant with more members than this shares a document too widely (sb-permissions(7), Shared too widely). Default 500 |
| `help.spaces`, `help.title`, `help.per_address`, `help.per_cell` | list, string, integers | no | (SB-8701) The help page (sb-api(3), The help page): the spaces whose knowledge cleared for customers (a published note with `audience: customers` on a `public` label, or a Help Center article with no segment) it answers from, its heading (default `Help`), and how many questions a minute one address (default 60) and the whole cell (default 600) may ask; more answer `429 ERATE`. Without `help`, `/help` and `/v1/help/*` answer 404 or `ENOTSUP`. It keeps no question: only counts by month, space, topic and outcome in `state/help/served-YYYY-MM.json`, and the key customer links are signed with in `state/help/link.key`, made on first use |
| `mcp` | bool | no | (SB-3801) `true` serves `POST /v1/mcp`, the read-only MCP endpoint other AI tools use with a person's own API token (sb-api(3), MCP). Off by default |
| `sample` | bool | no | (SB-9503) `true` loads the sample space at the cell's first start, for operators and the pilot group (sb-onboarding(7), The sample space); `sb space remove-sample` removes it and `add-sample` loads it again, whatever this says. Off by default |
| `model.provider` | string | yes | `extractive` (a local model that quotes its sources, for development and tests), or a provider from the registry (sb-models(7), The providers; SB-9101): `openai`, `anthropic`, `groq`, `openrouter`, `xai`, `mistral`, `deepseek`, `gemini`, `together`, `fireworks`, `cerebras`, `azure-openai`, `ollama`, `llamacpp`, `vllm`, `lmstudio`, or `openaicompat` for any other OpenAI-compatible API. A provider on this machine (`ollama` but for a cloud model, `llamacpp`, `vllm`, `lmstudio`) is `model.local` |
| `model.key` | string | no | (SB-9102) Where the key is read at every call: `env:NAME`, `file:/ABSOLUTE/PATH` (owner-only) or `vault://tenants/TENANT/PATH`; left out, `vault://tenants/TENANT/model`, or none for a provider on this machine (sb-models(7), Keys). A key that can't be read stops the start, naming the variable or file |
| `model.api_version` | string | for `azure-openai` | (SB-9101) Azure OpenAI's `api-version`, such as `2024-10-21` |
| `model.price.stated` | bool | no | (SB-9103) The operator states the price, so a model off the machine may cost 0, as an Ollama cloud model on its free tier does (sb-models(7)) |
| `model.routes` | map feature → `main` or `small` | no | (SB-9301) Which tier each kind of work goes to: `ask`, `research`, `brief`, `routine`, `rhythm`, `consultation` (sb-models(7), A model for each job). A space's routing policy comes first; `small` needs `model.small` and falls back to the usual rules while it isn't gated |
| `model.data` (and `.small`, `.deep`, `.vision`, each fallback's `data`) | string | no | (SB-9303) What the provider says it keeps or trains on, in the operator's words; shown on the inventory, the model settings screen and each answer's How. Empty is "not stated" |
| `model.providers.NAME.cap_usd` | number | no | (SB-9304) A provider's monthly cap in dollars: once reached its calls are unavailable until the month ends, the next fallback answers, and the operator gets a `provider_cap` alert once |
| `model.base` | URL | for `openaicompat` and `azure-openai` | The provider's API; for the others the registry's address unless given (sb-models(7)) |
| `model.id` | string | for a gateway provider | The model id |
| `model.small.id`, `model.small.price.in_per_m`, `model.small.price.out_per_m` | string, numbers | no | (SB-4405) A second, smaller model: short plain asks go to it (sb-evals(7), Model tiers). Without it, every call uses `model.id` |
| `model.small`, `model.deep`, `model.vision` `.provider`, `.base`, `.key`, `.region`, `.api_version`, `.price.stated` | strings, bool | no | (SB-9105) A tier's own provider, address, key, region and Azure api-version, as for `model` (sb-models(7), Each tier its own provider); left out, the tier is the main model's provider, base and key with its own id and price. Its key defaults to `vault://tenants/TENANT/model-small` (`-deep`, `-vision`), or none for a provider on this machine. Each is priced, region-checked (LAW-33) and gated on its own |
| `model.fallback` | object or list | no | (SB-5601, SB-9106) Further providers and models for the main tier, tried in order, each `{ "provider", "base", "id", "key", "region", "api_version", "price": { "in_per_m", "out_per_m", "stated" } }`; one object is a list of one. The first one's key defaults to `vault://tenants/TENANT/model-fallback`, the next ones' to `model-fallback-2` and on (or none for a provider on this machine). Each answers only while it is gated: the first by the evals job for the release the cell runs (sb-runtime(7), The fallback model) or by `sb model gate`, the others by `sb model gate` (sb-models(7), The gate). A call moves on when the model before it fails, is rate limited, busy, times out or isn't gated, never on a refusal, a policy denial or a failed citation check, and for 10 minutes after 3 failures in 5 minutes. Each move is on the answer's How and counted on health (`model.failovers`). With none gated, a failing main model gives passages only (sb-ask(3), When the model is down) |
| `model.deep.id`, `model.deep.effort`, `model.deep.price.in_per_m`, `model.deep.price.out_per_m` | strings, numbers | no | (SB-5704) The deep tier: a deeper model of the same provider, base and key (`id`), or the main model asked for a higher reasoning effort (`effort`: `low`, `medium` or `high`, sent as `reasoning_effort`; OpenAI-compatible providers only), or both, with its own price. It writes only research syntheses, answers with a table, consultations' syntheses and one retry of a mostly uncited answer, and only while the evals job has gated it (sb-runtime(7), The deep tier) |
| `model.vision.id`, `model.vision.price.in_per_m`, `model.vision.price.out_per_m` | string, numbers | no | (SB-6101) The vision tier: a model of the same provider, base and key that reads pictures, so ingest can read scans, image files and the pictures in documents (sb-ingest(7), What a model read). It is used only while the evals job has gated it for the release the cell runs (sb-evals(7), Readers; LAW-06), obeys `model.region` (LAW-33), has no fallback, and counts at its own price. It answers no question. On a box it may be the local model profile with a model that reads pictures (`model.local`, no price). Without it, pictures are skipped and counted on health |
| `model.transcribe.provider`, `.base`, `.id`, `.region`, `.local`, `.per_minute_usd`, `.max_minutes` | strings, bool, numbers | no | (SB-6102) The transcribe tier: `whispercpp` (a whisper.cpp server; on a box, the `transcribe` compose profile, `local: true`) or `openaicompat` (`/audio/transcriptions` under `base`, model `id`, key at `vault://tenants/TENANT/model-transcribe`). It turns recordings into transcripts at ingest, only while the evals job has gated it (sb-evals(7), Readers). A remote one needs `per_minute_usd`, which counts in the month's spend, and a `region` inside `model.region` or the cell doesn't start (LAW-33); a month over budget transcribes nothing. `max_minutes` (default 120) caps one recording, estimated before it is sent (a WAV's length from its header, anything else from its size at 128 kbit/s) and checked again after. Without it, recordings are skipped and counted on health |
| `model.rerank.base`, `.id`, `.region`, `.local`, `.per_1k_usd` | strings, bool, number | no | (SB-6302) The reranker: a llama.cpp server started with `--reranking` (on a box, the `rerank` compose profile at `http://model-rerank:8080/v1`, `local: true`) or a provider's rerank endpoint of the same shape (`POST BASE/rerank`, key at `vault://tenants/TENANT/model-rerank`). It orders an answer's allowed passages in a space whose manifest lists `retrieval: [rerank]` (sb-ask(3), Finding the right passages), only while the evals job has gated it (sb-evals(7), The reranker gate). A remote one needs `per_1k_usd`, which counts in the month's spend, and a `region` inside `model.region`, or the cell doesn't start (LAW-33). Without it, no space can turn the reranker on |
| `ingest.context` | `model` | no | (SB-6303) Every chunk is indexed with a header naming where it sits (sb-ingest(7), Where a chunk sits); `model` adds the small tier's one line on what each document is about. It needs a gateway provider. A change rebuilds the index |
| `model.region` | string | no | (SB-5705) The region every model call must stay in, for example `eu`. With it set, no call of any tier, batched or not, goes to a provider that declares another region or none (LAW-33); such a call is refused and an ask shows passages. A remote embedder outside it stops the cell from starting. Empty is anywhere. `this-machine` keeps every call on the cell's own machine (`make local OFFLINE=1`; SB-9205): a main model that runs elsewhere, a cloud model included, and any tier or fallback that does, stop the cell from starting |
| `model.provider_region`, `model.fallback.region`, `embed.region`, `embed.local` | strings, bool | with `model.region` | (SB-5705) Where the main provider (and its small and deep tiers), the fallback and a remote embedder run; `embed.local` is an embedder on the cell's own machine. A local model is in every region. The health report's `model.regions` and the inventory list them |
| `calendar.kind: outlook` | string | no | (SB-5905) Meeting prep, `/v1/me/events` and the leader's week read Outlook calendars through Microsoft Graph (`microsoft`, above) instead of Google's; each person's own events only |
| `model.batch` | bool | no | (SB-5702) `true` says an `openaicompat` provider has OpenAI's file-based Batch API: briefs, routines, rhythm steps and eval probes go through it at half price (sb-runtime(7), Batching). Without it every call runs as before. Refused for any other provider and for a local model |
| `model.price.cached_in_per_m` | number | no | (SB-5605) The price of input tokens the provider read from its prompt cache, per million; 0 or absent is `in_per_m`. Spend, budgets and limits use it |
| `model.price.in_per_m`, `model.price.out_per_m` | number | for a gateway provider | USD per million input and output tokens, until the release bundle carries the price table: the budget guard (`budget_usd_month`), the weekly report and the cost statement use it. `extractive` costs nothing |
| `embed.provider` | string | no, `hashing` | `hashing` (the local 64-dimension embedder), `openaicompat`: `POST {embed.base}/embeddings` with `embed.model`, no key, returning `embed.dim` numbers a text (SB-1710), or `ollama` (SB-9103): Ollama on this machine, `embed.base` defaulting to `http://127.0.0.1:11434/v1` and `embed.dim` to the size Ollama reports. A different embedder than the one the index was built with rebuilds the index (sb-ingest(7)) |
| `embed.base`, `embed.model`, `embed.dim` | URL, string, int | with `openaicompat` | The embeddings endpoint (on a self-hosted cell `http://model-embed:8080/v1`, on the `data` network), the model's id, and its vector size (1 to 4096) |
| `connectors.KIND` | object | no | Overrides for one connector: `base` (the vendor API's address, for a sandbox or a recorded fake; for `tickets: zendesk` required, `https://SUBDOMAIN.zendesk.com`), `folders` (Box folder ids, or Dropbox team or member folder paths, to read; required for `box` and `dropbox`) and `projects` (GitLab projects as `group/project`; required for `gitlab`) (SB-6501 to SB-6504). For `docs: folder` it is required and names the directory, `file:///DIR`; the connector keeps its listings under `state/connectors/KIND/` (sb-connector(3), SB-1606) |
| `microsoft.base`, `microsoft.login` | URLs | no | (SB-5901 to SB-5907) Microsoft Graph's API and Entra's sign-in, for a fake in tests; default `https://graph.microsoft.com/v1.0` and `https://login.microsoftonline.com`. The app's credentials are at `vault://tenants/TENANT/msgraph`, `{ "tenant_id", "client_id", "client_secret" }` (ADR-0023) |
| `microsoft.drives`, `microsoft.organizers`, `microsoft.domain` | lists, string | with `docs: sharepoint` | (SB-5901, SB-5906) The drive ids the sharepoint connector reads (a site's library or a OneDrive), the Entra user ids whose Teams meetings' transcripts it reads, and the company's email domain an organization sharing link grants (sb-connector(3), `docs: sharepoint`) |
| `atlassian.base`, `atlassian.spaces`, `atlassian.projects` | URL, lists | no | (SB-6201 to SB-6207, ADR-0024) Confluence and Jira Cloud: the site (`https://acme.atlassian.net`, or a fake's), the Confluence space keys `docs: confluence` reads and the Jira project keys `tickets: jira` reads; the first project is where a drafted Jira issue opens. A read-only account's API token at `vault://tenants/TENANT/atlassian`, `{ "email", "api_token", "webhook_secret" }`. Check it with `sb selfhost check-atlassian` (sb(1)) |
| `labels.microsoft` | map label id → level | no | (SB-5902) Purview sensitivity label ids to `public`, `internal`, `confidential` or `restricted`. An id it doesn't map counts as `restricted`, and the health report lists it by id and count |
| `teams.app_id`, `teams.openid`, `teams.login` | strings, URLs | no | (SB-5904) The Teams bot's Microsoft app id, its password at `vault://tenants/TENANT/teams` (`{ "app_id", "app_password" }`), and the Bot Framework's OpenID configuration and token addresses, for a fake in tests ("" for Microsoft's). It needs `microsoft` to find people by their Entra ids (sb-ask(3), The chat app (Teams)) |
| `chat.save_reaction` | string | no | (SB-5806, SB-6005) The reaction that offers to save a thread or ask about it, in a direct message to whoever added it, in Slack and in Mattermost (sb-ask(3), The chat app (Slack) and The chat app (Mattermost)); default `brain` |
| `chat.team_id` | string | when `chat: slack` | The tenant's Slack workspace id: the chat app (sb-ask(3)) answers only requests from it, and `POST /connectors/slack/events` takes its events |
| `mattermost.base`, `mattermost.team_id` | https URL, string | no | The Mattermost server and the tenant's team for the Mattermost slash command at `POST /chat/mattermost` (sb-ask(3), The chat app (Mattermost); SB-2005), with `{"command_token", "bot_token"}` at `vault://tenants/TENANT/mattermost`. The same bot sends notifications as direct messages (sb-ask(3), Notifications). Without them nothing answers there. The base is `https`, or `http` on `127.0.0.1` only for a server on this machine |
| `calendar.kind`, `calendar.base` | `google`, https URL | no | (SB-4202) A read-only calendar for meeting prep (sb-ask(3), Meeting prep; sb-connector(3), Calendars): each person's own events, read as them through the Google service account at `vault://tenants/TENANT/calendar` with domain-wide delegation for the one scope `calendar.events.readonly`. `base` defaults to `https://www.googleapis.com`. Without it there is no calendar, and prep takes a pasted agenda only |
| `email.server`, `email.from` | `HOST:PORT`, address | no | The company's mail server and the sender address for notifications by email, on a cell with neither `mattermost` nor a `chat` connector (sb-ask(3), Notifications; SB-2307). The cell always says `STARTTLS` and refuses a server that doesn't offer it, verifying the server's certificate for `HOST` against the system's roots and `/etc/sb/ca`. A server that wants a sign-in reads `{"username", "password"}` from `vault://tenants/TENANT/email`; with no such secret the cell sends without one. Port 587 is usual |
| `alerts.webhook` | https URL | no | Where alerts are posted as JSON (sb-observability(7)); every alert is also logged and counted in `sb_alerts_total` |
| `alerts.report_webhook` | https URL | no | Where the weekly report is posted (sb-observability(7), Weekly leadership report); without it, `alerts.webhook` (SB-1608) |
| `audit.stream` | URL | no | `syslog+tls://HOST:PORT`: forward every audit row to the company's SIEM as it is written, RFC 5424 over TLS, the row as the export has it; the SIEM's certificate is verified against the system's roots and `/etc/sb/ca`. A SIEM that is down never blocks a write: rows queue up to a day, a Sev-2 alert fires after an hour, and the stream resumes from the last row the SIEM took (sb-audit(7), Streaming to a SIEM; SB-2302) |
| `backups` | list | for the `backup` job | The nightly backup's copies, each `{dir, media, offsite}` (with `seal: "sb-recovery-pub:…"`, every object sealed to that recovery key before it is written there, as `NAME.sealed`; SB-1901) or `{worm: true}` for the `worm` store, or `{s3: "s3://BUCKET/PREFIX", offsite: true, seal: "sb-recovery-pub:…"}` for a company bucket with no object lock, its key pair (with `endpoint` and `region` for a store other than AWS) at `vault://tenants/TENANT/offsite`, sealed always, each object written once (SB-2303): at least three, on two kinds of media, one off-site (sb-audit(7)). Without them the `backup` job fails, and its missed run is a Sev-1 |
| `worm.endpoint`, `worm.bucket` | URL, string | no | The write-once store for anchors and the backup's `worm` copy: an S3 API with compliance-mode object lock of at least seven years (sb-selfhost(7), Write-once storage), its key pair at `vault://tenants/TENANT/worm` as `{"access_key", "secret_key"}`. The cell checks the lock before each write and refuses a bucket without it, in governance mode, or shorter. Without `worm`, anchors go to `state/worm/` (development only) |
| `worm.region`, `worm.offsite` | string, bool | no | The signing region (default `us-east-1`), and whether the store is off this machine, so the backup's `worm` copy counts as off-site |
| `custody.tenant`, `custody.retain` | bool, list | no | A tenant-custody cell (sb-factory(7)): the monthly `access` job checks every factory access path against `retain`, the grants the hand-off record keeps, writes a statement of what it found to `state/access/statement-DATE.json` and its SHA-256 to an `access` audit row, so the next anchor signs it (SB-1605). A self-hosted cell is in this custody from its install (sb-selfhost(7)) |
| `release.store` | URL | for `sb-updater` | The release store: `file:///DIR`, or the factory's `https://` store read with `vault://tenants/TENANT/release-pull` |
| `release.registry` | string | with `release` | Where the bundle's images live |
| `release.trusted`, `release.cosign_identity` | string | exactly one, with `release` | The one release identity the cell trusts: an Ed25519 key (`ed25519:BASE64`), or the release workflow's cosign identity |
| `release.deploy.kind`, `.project`, `.location` | string | with `release` | `local`, or `gcp` with the cell's project and region |
| `database` | DSN | for `durable` | The cell's own Postgres (with `pgvector`), e.g. `postgres:///sb_acme?host=/var/run/postgresql`, or `vault://tenants/TENANT/database` to read that DSN, password and all, from the vault at start (sb-selfhost(7)): every record store, the index, the spaces registry and the audit log live there, and each service creates its tables at start, one at a time (SB-1508). A database on another machine is reached with `sslmode=verify-full`, checked against the system's roots and `/etc/sb/ca` (sb-selfhost(7), A database on another machine; SB-1807) |
| `durable` | bool | no, `false` | `true` refuses to start without a `database`, so no store is in memory |

### Stores

| Store | Adapter |
|---|---|
| audit log, kill switches, key wraps, sync cursors, logs, job finishes (`runs/`), the usage ledger (`usage/`), anchors (`worm/`, write-once), weekly reports (`reports/`), what each service runs (`deploy/`) | files under `state` |
| directory and sessions (a session is kept by a hash of its id, never the cookie value), traces and conversations, actions and receipts, spaces registry, index, chat events inbox, proposals, access reviews, legal holds, and the audit log | the `database` when it is set (`internal/adapters/postgres`); without one, in memory (the audit log in files under `state`), for development and tests only |

### Connectors

Each kind in the manifest's `connectors` is served by the vendor's adapter: `docs: gdrive`, `chat: slack`, `tickets: linear`, `crm: hubspot`, `code: github`, `hris: bamboohr`, `accounting: quickbooks`. Credentials are read from the vault at each call (sb-connector(3)). Any other vendor stops the cell from starting.

### One process or several

`sb-ingest` and `sb-jobs` share the cell's stores with `sb-api`. While any store is in memory there is nothing to share, so they refuse to start on their own and run inside the api instead: `sb-api --config FILE --with ingest,jobs` (or `--with ingest`, `--with jobs`). With durable stores (SB-1508) each runs as its own service, as on GCP.

### Environment

| Variable | Meaning |
|---|---|
| `HTTPS_PROXY`, `NO_PROXY` | The outbound proxy for `https://` calls (connectors, the model gateway, the release store, the company's IdP) and the hosts that skip it, read by Go's HTTP clients; plain `http://` calls inside the layout never use one |
| `SB_HTTPS_PROXY_FILE` | A file holding the proxy's URL, credentials and all (SB-1806): read once at start, before any HTTP client, and used as `HTTPS_PROXY`, so the credentials are never in the process's environment as given. It must be an `http://` or `https://` host and port; setting it with `HTTPS_PROXY` stops the service from starting |
| `SSL_CERT_DIR` | The roots the cell trusts for TLS, the proxy's CA and a private database CA among them on a self-hosted cell |

## EXIT STATUS

`sb-api` exits 0 after a clean shutdown (SIGTERM or SIGINT: it stops taking requests and finishes those in flight), and 1 with the reason if it can't start.

## LAWS

[LAW-02](sb-laws.7.md#law-02): one file, one tenant, one cell. [LAW-03](sb-laws.7.md#law-03): nothing that can't be built is skipped. [LAW-16](sb-laws.7.md#law-16): the cell runs its manifest, nothing else.

## SEE ALSO

[sb-runtime(7)](sb-runtime.7.md), [sb-models(7)](sb-models.7.md), [sb-tenant(5)](sb-tenant.5.md), [sb-api(3)](sb-api.3.md), [sb-connector(3)](sb-connector.3.md)
