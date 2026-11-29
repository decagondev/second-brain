// Package recorded is a recorded fake of an agent's write tool (sb-agents(7), The first
// things agents may do; SB-7405): it keeps each act and its undo in memory, once per
// idempotency key, and gives receipts, so the act path runs end to end without a vendor.
// A real vendor's adapter replaces it once an account is there to prove it against.
package recorded

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"example.com/second-brain/internal/core/ports"
)

// Tool is one tool's fake.
type Tool struct {
	Name string
	mu   sync.Mutex
	keys map[string]string // key -> receipt
	acts []ports.ToolAct
	undo map[string]bool // receipt -> undone
}

var _ ports.ActTool = (*Tool)(nil)

// Act implements ports.ActTool: the same key gives the same receipt and acts once.
func (t *Tool) Act(_ context.Context, a ports.ToolAct) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if a.Key == "" {
		return "", errors.New("recorded: no idempotency key")
	}
	if t.keys == nil {
		t.keys, t.undo = map[string]string{}, map[string]bool{}
	}
	if r, ok := t.keys[a.Key]; ok {
		return r, nil
	}
	r := fmt.Sprintf("%s-%d", t.Name, len(t.acts)+1)
	t.keys[a.Key] = r
	t.acts = append(t.acts, a)
	return r, nil
}

// Undo implements ports.ActTool.
func (t *Tool) Undo(_ context.Context, _ ports.ToolAct, receipt string) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.undo == nil || t.undo[receipt] {
		return "", errors.New("recorded: nothing to undo")
	}
	found := false
	for _, r := range t.keys {
		found = found || r == receipt
	}
	if !found {
		return "", errors.New("recorded: no such act")
	}
	t.undo[receipt] = true
	return "undo-" + receipt, nil
}

// Acts are the acts done, for tests.
func (t *Tool) Acts() []ports.ToolAct {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]ports.ToolAct(nil), t.acts...)
}

// Undone says whether receipt was undone.
func (t *Tool) Undone(receipt string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.undo[receipt]
}
