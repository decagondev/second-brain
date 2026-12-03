package wire

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strings"

	"example.com/second-brain/internal/core/explain"
	"example.com/second-brain/manual"
)

// CellPage is sb-cell(5), whose rows explain each configuration key (SB-9602).
const CellPage = "sb-cell.5.md"

// CellRows are sb-cell(5)'s key rows, from the manual built into the release.
func CellRows() []explain.Row {
	b, err := fs.ReadFile(manual.Pages, CellPage)
	if err != nil {
		return nil
	}
	return explain.Rows(CellPage, b)
}

var unknownField = regexp.MustCompile(`json: unknown field "([^"]+)"`)

// explainDecode turns a decoding error of the configuration src into one that says where,
// what's wrong, the key it probably meant and where that key is documented.
func explainDecode(src []byte, offset int64, err error) error {
	rows := CellRows()
	var keys []string
	for _, r := range rows {
		keys = append(keys, r.Key)
		parts := strings.Split(r.Key, ".")
		for i := range parts {
			keys = append(keys, parts[i], strings.Join(parts[:i+1], "."))
		}
	}
	at := func(off int64) string {
		l, c := explain.Position(src, off)
		return fmt.Sprintf("line %d, column %d", l, c)
	}
	if m := unknownField.FindStringSubmatch(err.Error()); m != nil {
		key := m[1]
		off := offset
		if i := bytes.LastIndex(src[:min(int(offset), len(src))], []byte(`"`+key+`"`)); i >= 0 {
			off = int64(i)
		}
		msg := fmt.Sprintf("%s: unknown key %q", at(off), key)
		if s := explain.DidYouMean(key, keys); s != "" {
			if r, ok := explain.Find(rows, s); ok && !prefixOf(rows, s) {
				s = r.Key
			}
			msg += fmt.Sprintf("; did you mean %q? See sb-cell(5) or sb config explain %s", s, s)
		} else {
			msg += "; sb-cell(5) lists every key"
		}
		return fmt.Errorf("%w: %s", ErrConfig, msg)
	}
	var te *json.UnmarshalTypeError
	if errors.As(err, &te) {
		msg := fmt.Sprintf("%s: %s is %s here, but must be %s", at(te.Offset), te.Field, te.Value, te.Type)
		if r, ok := explain.Find(rows, te.Field); ok {
			msg += fmt.Sprintf("; see sb config explain %s", r.Key)
		}
		return fmt.Errorf("%w: %s", ErrConfig, msg)
	}
	var se *json.SyntaxError
	if errors.As(err, &se) {
		return fmt.Errorf("%w: %s: %v", ErrConfig, at(se.Offset-1), se)
	}
	return fmt.Errorf("%w: %w", ErrConfig, err)
}

// prefixOf says key is a block of rows, such as model for model.provider.
func prefixOf(rows []explain.Row, key string) bool {
	for _, r := range rows {
		if r.Key == key {
			return false
		}
	}
	for _, r := range rows {
		if strings.HasPrefix(r.Key, key+".") {
			return true
		}
	}
	return false
}
