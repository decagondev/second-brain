// Package argcheck checks a tool call's arguments against the JSON schema a cell declared for
// it (sb-agents(7), Tools from your own MCP servers; SB-7607, LAW-42). It knows a small part
// of JSON Schema on purpose: type, properties, required, enum, maxLength, minimum, maximum,
// items and additionalProperties. A schema that uses anything else is refused when it is
// declared, so an argument is never let through by a keyword nothing checked. An object's
// properties the schema doesn't list are refused unless it says additionalProperties: true.
package argcheck

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"unicode/utf8"
)

// ErrSchema is a schema this package can't check all of.
var ErrSchema = errors.New("argcheck: the schema uses what can't be checked")

// ErrArgs is arguments the schema refuses.
var ErrArgs = errors.New("argcheck: the arguments don't fit the schema")

var known = map[string]bool{"type": true, "properties": true, "required": true, "enum": true, "maxLength": true, "minimum": true, "maximum": true,
	"items": true, "additionalProperties": true, "description": true, "title": true}

var types = map[string]bool{"object": true, "string": true, "number": true, "integer": true, "boolean": true, "array": true}

type schema struct {
	Type       string             `json:"type"`
	Properties map[string]*schema `json:"properties"`
	Required   []string           `json:"required"`
	Enum       []json.RawMessage  `json:"enum"`
	MaxLength  *int               `json:"maxLength"`
	Minimum    *float64           `json:"minimum"`
	Maximum    *float64           `json:"maximum"`
	Items      *schema            `json:"items"`
	Extra      *bool              `json:"additionalProperties"`
}

// Parse reads a declared schema, refusing one it can't check all of; the top is an object.
func Parse(b []byte) error {
	s, err := parse(b, 0)
	if err != nil {
		return err
	}
	if s.Type != "object" {
		return fmt.Errorf("%w: a tool's arguments are an object", ErrSchema)
	}
	return nil
}

func parse(b []byte, depth int) (*schema, error) {
	if depth > 8 {
		return nil, fmt.Errorf("%w: nested more than 8 deep", ErrSchema)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("%w: not a JSON object", ErrSchema)
	}
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !known[k] {
			return nil, fmt.Errorf("%w: %q", ErrSchema, k)
		}
	}
	var s schema
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSchema, err)
	}
	if !types[s.Type] {
		return nil, fmt.Errorf("%w: type %q", ErrSchema, s.Type)
	}
	if len(raw["properties"]) > 0 {
		var props map[string]json.RawMessage
		if err := json.Unmarshal(raw["properties"], &props); err != nil {
			return nil, fmt.Errorf("%w: properties", ErrSchema)
		}
		s.Properties = map[string]*schema{}
		for name, pb := range props {
			ps, err := parse(pb, depth+1)
			if err != nil {
				return nil, err
			}
			s.Properties[name] = ps
		}
	}
	if len(raw["items"]) > 0 {
		is, err := parse(raw["items"], depth+1)
		if err != nil {
			return nil, err
		}
		s.Items = is
	}
	return &s, nil
}

// Check checks args against declared schema b: an error refuses the call.
func Check(b, args []byte) error {
	s, err := parse(b, 0)
	if err != nil {
		return err
	}
	var v any
	dec := json.NewDecoder(bytes.NewReader(args))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return fmt.Errorf("%w: not JSON", ErrArgs)
	}
	return check(s, v, "arguments")
}

func check(s *schema, v any, at string) error {
	bad := func(format string, a ...any) error {
		return fmt.Errorf("%w: %s %s", ErrArgs, at, fmt.Sprintf(format, a...))
	}
	if len(s.Enum) > 0 {
		got, _ := json.Marshal(v)
		ok := false
		for _, e := range s.Enum {
			var ev any
			d := json.NewDecoder(bytes.NewReader(e))
			d.UseNumber()
			if d.Decode(&ev) == nil {
				want, _ := json.Marshal(ev)
				ok = ok || bytes.Equal(got, want)
			}
		}
		if !ok {
			return bad("isn't one of its values")
		}
	}
	switch s.Type {
	case "object":
		m, ok := v.(map[string]any)
		if !ok {
			return bad("must be an object")
		}
		for _, r := range s.Required {
			if _, ok := m[r]; !ok {
				return bad("needs %s", r)
			}
		}
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			ps, ok := s.Properties[k]
			if !ok {
				if s.Extra == nil || !*s.Extra {
					return bad("has %s, which the schema doesn't list", k)
				}
				continue
			}
			if err := check(ps, m[k], at+"."+k); err != nil {
				return err
			}
		}
	case "string":
		str, ok := v.(string)
		if !ok {
			return bad("must be a string")
		}
		if s.MaxLength != nil && utf8.RuneCountInString(str) > *s.MaxLength {
			return bad("is longer than %d", *s.MaxLength)
		}
	case "number", "integer":
		n, ok := v.(json.Number)
		if !ok {
			return bad("must be a number")
		}
		if s.Type == "integer" {
			if _, err := n.Int64(); err != nil {
				return bad("must be a whole number")
			}
		}
		f, err := n.Float64()
		if err != nil {
			return bad("must be a number")
		}
		if s.Minimum != nil && f < *s.Minimum || s.Maximum != nil && f > *s.Maximum {
			return bad("is out of range")
		}
	case "boolean":
		if _, ok := v.(bool); !ok {
			return bad("must be true or false")
		}
	case "array":
		xs, ok := v.([]any)
		if !ok {
			return bad("must be a list")
		}
		if s.Items != nil {
			for i, x := range xs {
				if err := check(s.Items, x, fmt.Sprintf("%s[%d]", at, i)); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// Same says whether two schemas are the same once their keys are put in order.
func Same(a, b []byte) bool {
	ca, err1 := canon(a)
	cb, err2 := canon(b)
	return err1 == nil && err2 == nil && bytes.Equal(ca, cb)
}

func canon(b []byte) ([]byte, error) {
	var v any
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	if err := d.Decode(&v); err != nil {
		return nil, err
	}
	return json.Marshal(v) // maps marshal with sorted keys
}
