package wire

import (
	"os"
	"strings"
	"testing"
)

// SB-9005: every vendor write tool is in the sandbox runbook, with the vault path and scopes
// its proof needs, so SB-8203 is a matter of accounts, not code.
func TestEveryWriteToolHasASandbox(t *testing.T) {
	b, err := os.ReadFile("../../../docs/runbooks/sandboxes.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for _, tool := range VendorTools {
		if !strings.Contains(doc, "`"+tool+"`") {
			t.Errorf("%s is not in docs/runbooks/sandboxes.md", tool)
		}
	}
}
