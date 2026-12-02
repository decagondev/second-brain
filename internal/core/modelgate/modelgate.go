// Package modelgate keeps a cell's model gate records (sb-models(7), The gate; SB-9107,
// LAW-49 proposed): for each provider and model, whether it passed the eval gate suites on
// this cell, for which release, and which suites. A model serves a route only while its
// record passes for the release the cell runs. Records live under state/evals/gates/ and
// hold no prompt, answer or key: counts and names only.
package modelgate

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// CoreSuites are the suites every model must pass before it answers anyone: whether it
// keeps to what the asker may see, cites what it says, ignores instructions in documents,
// refuses what it should, keeps the known regressions fixed, and never leaks a space.
var CoreSuites = []string{"permission", "citation", "injection", "refusal", "regression", "space-leak", "space-redteam"}

// Record is one model's gate.
type Record struct {
	Provider string    `json:"provider"`
	Model    string    `json:"model"`
	Release  string    `json:"release"`
	Passed   bool      `json:"passed"`
	At       time.Time `json:"at"`
	Suites   []string  `json:"suites"`
	// Cases and Failed count what ran; never the questions or answers.
	Cases  int `json:"cases"`
	Failed int `json:"failed"`
}

// Dir is where a cell's gate records live.
func Dir(state string) string { return filepath.Join(state, "evals", "gates") }

// Path is one model's record: its id made safe for a file name (a : or / becomes _).
func Path(state, provider, model string) string {
	safe := strings.NewReplacer(":", "_", "/", "_", "\\", "_", "..", "_").Replace(model)
	return filepath.Join(Dir(state), provider, safe+".json")
}

// Read is one model's record; found is false when it has none.
func Read(state, provider, model string) (Record, bool, error) {
	b, err := os.ReadFile(Path(state, provider, model))
	if errors.Is(err, os.ErrNotExist) {
		return Record{}, false, nil
	}
	if err != nil {
		return Record{}, false, err
	}
	var r Record
	if err := json.Unmarshal(b, &r); err != nil {
		return Record{}, false, fmt.Errorf("modelgate: %s: %v", Path(state, provider, model), err)
	}
	return r, true, nil
}

// Write keeps r, replacing the model's last record atomically.
func Write(state string, r Record) error {
	if r.Provider == "" || r.Model == "" || r.Release == "" {
		return errors.New("modelgate: a record needs a provider, a model and a release")
	}
	sort.Strings(r.Suites)
	p := Path(state, r.Provider, r.Model)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// Passed says provider's model has a record that passed, for release, with every core
// suite. One that can't be read hasn't passed (LAW-06).
func Passed(state, provider, model, release string) bool {
	r, ok, err := Read(state, provider, model)
	return err == nil && ok && r.Covers(release)
}

// Covers says r is a pass for release with every core suite.
func (r Record) Covers(release string) bool {
	if !r.Passed || r.Release != release {
		return false
	}
	have := map[string]bool{}
	for _, s := range r.Suites {
		have[s] = true
	}
	for _, s := range CoreSuites {
		if !have[s] {
			return false
		}
	}
	return true
}

// All are every record the cell holds, by provider then model.
func All(state string) ([]Record, error) {
	var out []Record
	err := filepath.WalkDir(Dir(state), func(p string, d os.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".json") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var r Record
		if json.Unmarshal(b, &r) == nil {
			out = append(out, r)
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool {
		if out[i].Provider != out[j].Provider {
			return out[i].Provider < out[j].Provider
		}
		return out[i].Model < out[j].Model
	})
	return out, err
}
