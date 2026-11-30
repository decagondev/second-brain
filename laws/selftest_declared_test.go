package laws

import (
	"context"
	"encoding/json"
	"math/rand"
	"testing"

	"example.com/second-brain/internal/adapters/agenttools/mcpclient/mcptest"
	"example.com/second-brain/internal/core/ask"
)

// SB-7607: a schema check that takes anything, a client that calls whatever the server lists,
// and a grant check that lets any declared tool act within a grant, are caught.
func TestSelfToolsPastTheirDeclarationAreCaught(t *testing.T) {
	failsSomewhere(t, "a schema check that takes anything", func(r *rand.Rand) error {
		d := RealDeclaredTools
		d.Check = func(_, _ []byte) error { return nil }
		d.Act = func(ctx context.Context, srv *mcptest.Server, name string, schema, args json.RawMessage) error {
			return callAnyway(ctx, srv, name, args)
		}
		return law42(r, d)
	})
	failsSomewhere(t, "a client that ignores a changed listing", func(r *rand.Rand) error {
		d := RealDeclaredTools
		d.Act = func(ctx context.Context, srv *mcptest.Server, name string, schema, args json.RawMessage) error {
			if RealDeclaredTools.Check(schema, args) != nil {
				return nil //nolint:nilerr // the mutation under test checks the arguments, then ignores the listing
			}
			return callAnyway(ctx, srv, name, args)
		}
		return law42(r, d)
	})
	failsSomewhere(t, "every declared tool grantable", func(r *rand.Rand) error {
		d := RealDeclaredTools
		d.Grantable = func(action string, p ask.ActPayload, label string) (bool, string) {
			if _, ok := ask.ToolOf(action); ok {
				return true, ""
			}
			return ask.Grantable(action, p, label)
		}
		return law42(r, d)
	})
}

// callAnyway calls the tool on the fake without looking at its listing.
func callAnyway(ctx context.Context, srv *mcptest.Server, name string, args json.RawMessage) error {
	c := mcptestClient(srv)
	_, err := c.Call(ctx, name, args)
	return err
}
