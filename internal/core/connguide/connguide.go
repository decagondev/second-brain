// Package connguide is the guided setup of each source (sb-connector(3), Connecting a source,
// guided; SB-9504): the vendor's steps, the read-only scopes to grant and where the
// credentials go. It holds no secret and asks for none: credentials go into the vault, never
// through the console. A test holds every entry to sb-connector(3) and the runbook.
package connguide

import (
	"sort"
	"strings"
)

// Manual is the page whose sections each entry follows.
const Manual = "sb-connector.3.md"

// Runbook is where each check's fixes are.
const Runbook = "docs/runbooks/connectors.md"

// Guide is one vendor's setup.
type Guide struct {
	Vendor string   `json:"vendor"`
	Kind   string   `json:"kind"` // the manifest's connector kind: docs, chat, code, …
	Steps  []string `json:"steps"`
	// Scopes are the read-only scopes or permissions to grant, word for word as the vendor
	// names them; none is a write scope.
	Scopes []string `json:"scopes"`
	// Vault is where the credentials are stored, TENANT standing for the tenant.
	Vault string `json:"vault"`
	// Fields are the names of the credential's JSON fields, never their values.
	Fields []string `json:"fields,omitempty"`
	// Manual is the sb-connector(3) section, and Runbook the runbook section, if any.
	Manual  string `json:"manual"`
	Runbook string `json:"runbook,omitempty"`
	// Checkable is a connector `POST /v1/admin/connectors/KIND/check` can check before its
	// first sync; the others show their state in the setup checklist once they sync.
	Checkable bool `json:"checkable"`
}

func vault(kind string) string { return "vault://tenants/TENANT/connectors/" + kind }

var guides = []Guide{
	{Vendor: "google-drive", Kind: "docs", Manual: Manual + "#docs-google-drive", Vault: vault("docs"),
		Scopes: []string{"https://www.googleapis.com/auth/drive.readonly"},
		Steps: []string{"Create a service account in a Google Cloud project you own.", "In the Google Workspace admin console, give it domain-wide delegation for the one read-only scope below.",
			"Store its JSON key in the vault at the path below.", "Name the folders each space covers in the manifest's scope."}},
	{Vendor: "folder", Kind: "docs", Manual: Manual + "#docs-folder", Vault: "",
		Steps: []string{"Mount the share read-only into the cell (on a box, SB_SHARE in install.sh).", "Give each folder its readers in a .acl file.",
			"Name the folders each space covers in the manifest's scope."}},
	{Vendor: "slack", Kind: "chat", Manual: Manual + "#chat-slack", Vault: vault("chat"), Fields: []string{"bot_token", "signing_secret"},
		Scopes: []string{"channels:history", "groups:history", "channels:read", "groups:read", "users:read", "users:read.email"},
		Steps: []string{"Create a Slack app for your workspace.", "Add only the bot scopes below; no im: or mpim: scope, so no direct message is ever read.",
			"Install it, and store its bot token and signing secret in the vault.", "Invite it to the channels the spaces cover."}},
	{Vendor: "github", Kind: "code", Manual: Manual + "#code-github", Vault: vault("code"), Fields: []string{"token", "org"},
		Steps: []string{"Create a fine-grained token with read-only access to the organisation's repositories, metadata, issues and pull requests.",
			"Store it and the organisation's name in the vault."}},
	{Vendor: "linear", Kind: "tickets", Manual: Manual + "#tickets-linear", Vault: vault("tickets"),
		Steps: []string{"Create a Linear API key with read access.", "Store it in the vault."}},
	{Vendor: "hubspot", Kind: "crm", Manual: Manual + "#crm-hubspot", Vault: vault("crm"), Fields: []string{"token", "roles"},
		Scopes: []string{"crm.objects.companies.read", "crm.objects.deals.read", "crm.objects.owners.read", "settings.users.read"},
		Steps: []string{"Create a HubSpot private app with only the read scopes below.", "Write the role map from your HubSpot permission sets.",
			"Store the token and the role map in the vault."}},
	{Vendor: "sharepoint", Kind: "docs", Manual: Manual + "#docs-sharepoint", Runbook: "docs/runbooks/microsoft.md", Vault: "vault://tenants/TENANT/msgraph",
		Fields: []string{"tenant_id", "client_id", "client_secret"},
		Scopes: []string{"Sites.Read.All", "Files.Read.All", "Group.Read.All", "User.Read.All"},
		Steps: []string{"Register an Entra app with only the application permissions below, and grant admin consent.",
			"Store its tenant id, client id and secret in the vault.", "Name the drives in sb-cell(5) microsoft, then run sb selfhost check-microsoft."}},
	{Vendor: "box", Kind: "docs", Manual: Manual + "#box-dropbox-gitlab-zendesk-and-public-sites", Runbook: Runbook + "#box-app", Vault: vault("docs"),
		Fields: []string{"client_id", "client_secret", "enterprise_id"}, Checkable: true,
		Steps: []string{"Create a Box client-credentials app with Read all files and folders only.", "Have a Box admin authorise it.",
			"Store its client id, secret and enterprise id in the vault.", "Name the folders in connectors.docs.folders."}},
	{Vendor: "dropbox", Kind: "docs", Manual: Manual + "#box-dropbox-gitlab-zendesk-and-public-sites", Runbook: Runbook + "#dropbox-app", Vault: vault("docs"),
		Fields: []string{"access_token", "admin_member_id"}, Checkable: true,
		Scopes: []string{"files.content.read", "sharing.read", "team_info.read", "members.read"},
		Steps: []string{"Create a Dropbox team app with only the read scopes below.", "Store its team token and an admin's member id in the vault.",
			"Name the folders in connectors.docs.folders."}},
	{Vendor: "gitlab", Kind: "code", Manual: Manual + "#box-dropbox-gitlab-zendesk-and-public-sites", Runbook: Runbook + "#gitlab-token", Vault: vault("code"),
		Fields: []string{"token", "webhook_secret"}, Checkable: true, Scopes: []string{"read_api", "read_repository"},
		Steps: []string{"Create a group or personal access token with read_api and read_repository only.", "Store it and a webhook secret in the vault.",
			"Name the projects in connectors.code.projects."}},
	{Vendor: "zendesk", Kind: "tickets", Manual: Manual + "#box-dropbox-gitlab-zendesk-and-public-sites", Runbook: Runbook + "#zendesk-token", Vault: vault("tickets"),
		Fields: []string{"oauth_token"}, Checkable: true, Scopes: []string{"read"},
		Steps: []string{"Create a Zendesk OAuth client and a token with the read scope only.", "Store it in the vault."}},
}

// All are every vendor's guide, by kind and then vendor.
func All() []Guide {
	out := append([]Guide(nil), guides...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].Vendor < out[j].Vendor
	})
	return out
}

// For is the guide for a vendor, with TENANT in its vault path replaced by tenant.
func For(vendor, tenant string) (Guide, bool) {
	for _, g := range guides {
		if g.Vendor == vendor {
			g.Vault = strings.ReplaceAll(g.Vault, "TENANT", tenant)
			return g, true
		}
	}
	return Guide{}, false
}

// Of are the guides for the vendors a manifest's connectors name (kind → vendor), for tenant.
func Of(connectors map[string]string, tenant string) []Guide {
	var out []Guide
	for _, g := range All() {
		if connectors[g.Kind] == g.Vendor {
			g, _ = For(g.Vendor, tenant)
			out = append(out, g)
		}
	}
	return out
}
