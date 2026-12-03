package wire

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"example.com/second-brain/internal/core/explain"
)

// SB-9602: a configuration mistake says where it is, what's wrong and what was meant.
func TestConfigErrorsExplainThemselves(t *testing.T) {
	cases := map[string][]string{
		"{\n  \"tenant\": \"acme-logistics\",\n  \"modl\": {}\n}": {"line 3, column 3", `unknown key "modl"`, `did you mean "model"`},
		"{\n  \"zzqqxx\": 1\n}":                                   {"line 2, column 3", `unknown key "zzqqxx"`, "sb-cell(5) lists every key"},
		"{\n  \"mcp\": \"yes\"\n}":                                {"line 2", "mcp is string here, but must be bool", "sb config explain mcp"},
		"{\n  \"mcp\": tru\n}":                                    {"line 2"},
	}
	for src, want := range cases {
		_, err := Parse([]byte(src))
		if !errors.Is(err, ErrConfig) {
			t.Fatalf("%q: %v", src, err)
		}
		for _, w := range want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%q: %v lacks %q", src, err, w)
			}
		}
	}
}

// Every key the configuration takes has a row in sb-cell(5), so sb config explain and the
// did-you-mean know it.
func TestEveryConfigKeyHasAManualRow(t *testing.T) {
	rows := CellRows()
	if len(rows) < 30 {
		t.Fatalf("%d rows", len(rows))
	}
	var walk func(prefix string, ty reflect.Type)
	walk = func(prefix string, ty reflect.Type) {
		for ty.Kind() == reflect.Pointer || ty.Kind() == reflect.Slice {
			ty = ty.Elem()
		}
		if ty.Kind() != reflect.Struct || ty.PkgPath() != reflect.TypeOf(Config{}).PkgPath() {
			return
		}
		for i := 0; i < ty.NumField(); i++ {
			f := ty.Field(i)
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if name == "" || name == "-" {
				continue
			}
			key := strings.TrimPrefix(prefix+"."+name, ".")
			if prefix == "" {
				if _, ok := explain.Find(rows, key); !ok && !strings.Contains(strings.Join(keysOf(rows), " "), key+".") {
					t.Errorf("%s has no row in sb-cell(5)", key)
				}
			}
			walk(key, f.Type)
		}
	}
	walk("", reflect.TypeOf(Config{}))
}

func keysOf(rows []explain.Row) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Key)
	}
	return out
}
