package manifest

import (
	"embed"
	"sort"
	"strings"
)

// Company templates for sb tenant init (sb-onboarding(7), Company templates; SB-9502): data,
// held to Check, the catalogue and the manual by tests, with no secret and no real name.
//
//go:embed tenants/*.yaml
var tenantTemplates embed.FS

// TenantTemplate is one company template: its name, the first line of its comment, and the
// manifest it writes.
type TenantTemplate struct {
	Name  string `json:"name"`
	About string `json:"about"`
	Body  []byte `json:"-"`
}

// TenantTemplates are every company template, by name.
func TenantTemplates() []TenantTemplate {
	entries, _ := tenantTemplates.ReadDir("tenants")
	var out []TenantTemplate
	for _, e := range entries {
		b, err := tenantTemplates.ReadFile("tenants/" + e.Name())
		if err != nil {
			continue
		}
		first, _, _ := strings.Cut(string(b), "\n")
		about, _, _ := strings.Cut(strings.TrimSpace(strings.TrimPrefix(first, "#")), " (")
		out = append(out, TenantTemplate{Name: strings.TrimSuffix(e.Name(), ".yaml"), About: about, Body: b})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// TenantTemplateFor is the company template called name.
func TenantTemplateFor(name string) (TenantTemplate, bool) {
	for _, t := range TenantTemplates() {
		if t.Name == name {
			return t, true
		}
	}
	return TenantTemplate{}, false
}
