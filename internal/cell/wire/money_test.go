package wire

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// LAW-48, SB-8807: a company's MCP tool that moves money is refused at the cell's
// configuration, whether it declares the effect or its name says it pays.
func TestAToolThatMovesMoneyIsNeverDeclared(t *testing.T) {
	schema := json.RawMessage(`{"type":"object","properties":{"amount":{"type":"integer"}}}`)
	for _, tc := range []struct {
		tool    MCPToolDecl
		refused bool
	}{
		{MCPToolDecl{Name: "pay_invoice", Class: "external-write", Schema: schema}, true},
		{MCPToolDecl{Name: "issue_refund", Class: "external-write", Schema: schema}, true},
		{MCPToolDecl{Name: "create_po_draft", Class: "internal-write", Schema: schema, Effects: []string{"money"}}, true},
		{MCPToolDecl{Name: "create_po_draft", Class: "internal-write", Schema: schema, Effects: []string{"write"}}, false},
	} {
		c := Config{MCPTools: []MCPServer{{Name: "erp", URL: "https://erp.acme.example/mcp", Recording: "erp.json", Tools: []MCPToolDecl{tc.tool}}}}
		err := c.checkMCPTools()
		got := err != nil && errors.Is(err, ErrConfig) && strings.Contains(err.Error(), "LAW-48")
		if got != tc.refused {
			t.Errorf("%s %v: %v", tc.tool.Name, tc.tool.Effects, err)
		}
	}
}
