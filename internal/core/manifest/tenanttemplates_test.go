package manifest

import (
	"regexp"
	"strings"
	"testing"
)

// Every company template passes Check as written, uses only catalogue templates, names only
// the placeholder company and holds nothing that looks like a secret (SB-9502).
func TestCompanyTemplatesPassCheckAsWritten(t *testing.T) {
	all := TenantTemplates()
	if len(all) != 3 || all[0].Name != "regulated" || all[1].Name != "services" || all[2].Name != "small" {
		t.Fatalf("%+v", all)
	}
	secret := regexp.MustCompile(`(?i)(token|secret|password|api_key|key)\s*:\s*\S|sk-[a-z0-9]|xox[bp]-|BEGIN [A-Z ]*PRIVATE`)
	for _, tt := range all {
		m, ds := Check(tt.Body)
		if len(ds) > 0 {
			t.Fatalf("%s: %+v", tt.Name, ds)
		}
		if m.Tenant != "acme-logistics" || m.PilotGroup == "" || len(m.Spaces) == 0 {
			t.Fatalf("%s: %+v", tt.Name, m)
		}
		for name, sp := range m.Spaces {
			if _, ok := Templates[sp.Template]; !ok {
				t.Fatalf("%s: space %s uses template %q, not in the catalogue", tt.Name, name, sp.Template)
			}
		}
		if secret.Match(tt.Body) {
			t.Fatalf("%s holds something like a secret", tt.Name)
		}
		if !strings.Contains(string(tt.Body), "vault://tenants/TENANT/connectors/KIND") || tt.About == "" {
			t.Fatalf("%s doesn't say where credentials go, or has no summary", tt.Name)
		}
	}
	if _, ok := TenantTemplateFor("small"); !ok {
		t.Fatal("small")
	}
	if _, ok := TenantTemplateFor("huge"); ok {
		t.Fatal("huge")
	}
}

// SB-9602: a mistyped field says what was meant.
func TestUnknownFieldSaysWhatWasMeant(t *testing.T) {
	src, _ := TenantTemplateFor("small")
	_, ds := Check([]byte(strings.Replace(string(src.Body), "retention_days:", "retension_days:", 1)))
	if len(ds) != 1 || !strings.Contains(ds[0].Msg, "did you mean retention_days?") || ds[0].Line == 0 {
		t.Fatalf("%+v", ds)
	}
}
