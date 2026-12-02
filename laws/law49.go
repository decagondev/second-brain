package laws

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"os"

	"example.com/second-brain/internal/core/gateway"
	"example.com/second-brain/internal/core/modelgate"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/providers"
)

// LAW-49 A model serves only what it passed, and off the machine is never local (SB-9107;
// sb-laws(7)). Random routes, providers and gate records through the real gate check and
// the real gated model: a call reaches a model only when its record passed, for the release
// the cell runs, with every core suite. And for every registry provider and random model
// ids, a model that runs anywhere but the machine is never counted as on it, however the
// configuration marks it.

// GateCheck is the system under test.
type GateCheck struct {
	Passed    func(state, provider, model, release string) bool
	OnMachine func(provider, id string, markedLocal bool) bool
}

// RealGateCheck is the real one.
var RealGateCheck = GateCheck{Passed: modelgate.Passed, OnMachine: providers.OnMachine}

type countingModel struct{ calls int }

func (m *countingModel) Complete(context.Context, ports.ModelRequest) (ports.ModelResponse, error) {
	m.calls++
	return ports.ModelResponse{Text: "ok"}, nil
}

var modelIDs = []string{"glm-5.2:cloud", "gpt-oss:120b-cloud", "llama3.1:8b", "gemma2:9b", "grok-4", "claude-x", "qwen3:4b", "deepseek-r1:cloud"}

func law49(r *rand.Rand, d GateCheck) error {
	names := providers.Names()
	provider := names[r.Intn(len(names))]
	id := modelIDs[r.Intn(len(modelIDs))]
	release, other := "rel_1", "rel_2"

	// The gate: a random record, or none.
	state, err := os.MkdirTemp("", "law49-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(state) }()
	shouldPass := false
	if r.Intn(5) > 0 {
		rec := modelgate.Record{Provider: provider, Model: id, Release: release, Passed: r.Intn(2) == 0, Suites: append([]string(nil), modelgate.CoreSuites...)}
		if r.Intn(4) == 0 {
			rec.Release = other
		}
		if r.Intn(4) == 0 {
			rec.Suites = rec.Suites[1:] // one core suite missing
		}
		if err := modelgate.Write(state, rec); err != nil {
			return err
		}
		shouldPass = rec.Passed && rec.Release == release && len(rec.Suites) == len(modelgate.CoreSuites)
	}
	m := &countingModel{}
	g := gateway.Gated{Model: m, Ok: func() bool { return d.Passed(state, provider, id, release) }}
	_, err = g.Complete(context.Background(), ports.ModelRequest{})
	switch {
	case shouldPass && (err != nil || m.calls != 1):
		return fmt.Errorf("%s/%s passed its gate but didn't answer: %v", provider, id, err)
	case !shouldPass && m.calls != 0:
		return fmt.Errorf("%s/%s answered without passing its gate for %s", provider, id, release)
	case !shouldPass && !errors.Is(err, gateway.ErrUnavailable):
		return fmt.Errorf("%s/%s ungated gave %v, not unavailable", provider, id, err)
	}

	// Off the machine is never local.
	p, _ := providers.Lookup(provider)
	off := p.Place == providers.PlaceCloud || (provider == "ollama" && providers.CloudModel(id))
	if provider == "openaicompat" {
		off = false // where it runs is the configuration's to say
	}
	if marked := r.Intn(2) == 0; off && d.OnMachine(provider, id, marked) {
		return fmt.Errorf("%s/%s runs off the machine but counts as on it (marked local %v)", provider, id, marked)
	}
	return nil
}
