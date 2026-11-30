package argcheck

import (
	"errors"
	"testing"
)

const po = `{"type":"object","required":["vendor","amount"],"properties":{"vendor":{"type":"string","maxLength":10},` +
	`"amount":{"type":"integer","minimum":0,"maximum":100},"rush":{"type":"boolean"},"tags":{"type":"array","items":{"type":"string","enum":["a","b"]}},` +
	`"price":{"type":"number"},"meta":{"type":"object","additionalProperties":true,"description":"free"}}}`

func TestParseRefusesWhatItCantCheck(t *testing.T) {
	if err := Parse([]byte(po)); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		`{"type":"string"}`,
		`{"type":"object","pattern":"x"}`,
		`{"type":"object","properties":{"a":{"type":"string","format":"email"}}}`,
		`{"type":"object","properties":{"a":{"oneOf":[]}}}`,
		`{"type":"thing"}`,
		`[1]`,
		`{"type":"object","items":{"type":"nope"}}`,
	} {
		if err := Parse([]byte(s)); !errors.Is(err, ErrSchema) {
			t.Errorf("%s: %v", s, err)
		}
	}
}

func TestCheckTakesOnlyWhatFits(t *testing.T) {
	ok := []string{
		`{"vendor":"beta","amount":12}`,
		`{"vendor":"beta","amount":0,"rush":true,"tags":["a","b"],"price":1.5,"meta":{"anything":1}}`,
	}
	for _, a := range ok {
		if err := Check([]byte(po), []byte(a)); err != nil {
			t.Errorf("%s: %v", a, err)
		}
	}
	bad := []string{
		`{"vendor":"beta"}`,
		`{"vendor":"beta","amount":"12"}`,
		`{"vendor":"beta","amount":1.5}`,
		`{"vendor":"beta","amount":500}`,
		`{"vendor":"beta-freight-limited","amount":1}`,
		`{"vendor":"beta","amount":1,"admin":true}`,
		`{"vendor":"beta","amount":1,"rush":"yes"}`,
		`{"vendor":"beta","amount":1,"tags":["c"]}`,
		`{"vendor":"beta","amount":1,"tags":"a"}`,
		`{"vendor":"beta","amount":1,"price":"x"}`,
		`{"vendor":"beta","amount":1,"meta":[]}`,
		`[1]`,
		`not json`,
	}
	for _, a := range bad {
		if err := Check([]byte(po), []byte(a)); !errors.Is(err, ErrArgs) {
			t.Errorf("%s: %v", a, err)
		}
	}
	if err := Check([]byte(`{"type":"object","x":1}`), []byte(`{}`)); !errors.Is(err, ErrSchema) {
		t.Fatalf("a schema it can't check: %v", err)
	}
}

func TestSameIgnoresKeyOrder(t *testing.T) {
	if !Same([]byte(`{"type":"object","properties":{"a":{"type":"string"}}}`), []byte(`{"properties":{"a":{"type":"string"}},"type":"object"}`)) {
		t.Fatal("same schema, other order")
	}
	if Same([]byte(`{"type":"object"}`), []byte(`{"type":"object","additionalProperties":true}`)) || Same([]byte(`x`), []byte(`x`)) {
		t.Fatal("different schemas")
	}
}
