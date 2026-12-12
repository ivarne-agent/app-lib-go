package sharedtests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/internal/expr"
)

// checkExpected compares a result with the "expects" of a test, as the .NET runner does by JSON kind. A missing
// "expects" means the result must be undefined.
func checkExpected(expects json.RawMessage, got expr.Value) error {
	if len(expects) == 0 {
		if got.Kind() != expr.KindUndefined {
			return fmt.Errorf("expected undefined, got %v %s", got.Kind(), got.JSON())
		}
		return nil
	}
	var want any
	if err := json.Unmarshal(expects, &want); err != nil {
		return fmt.Errorf("bad expects: %w", err)
	}
	switch w := want.(type) {
	case string:
		s, ok := got.AsString()
		if !ok || s != w {
			return fmt.Errorf("expected string %q, got %v %s", w, got.Kind(), got.JSON())
		}
	case bool:
		b, ok := got.AsBool()
		if !ok || b != w {
			return fmt.Errorf("expected %v, got %v %s", w, got.Kind(), got.JSON())
		}
	case nil:
		if got.Kind() != expr.KindNull {
			return fmt.Errorf("expected null, got %v %s", got.Kind(), got.JSON())
		}
	case float64:
		n, ok := got.AsNumber()
		if !ok || n != w {
			return fmt.Errorf("expected number %v, got %v %s", w, got.Kind(), got.JSON())
		}
	default:
		wantJSON, err := canonicalJSON(expects)
		if err != nil {
			return fmt.Errorf("bad expects: %w", err)
		}
		gotJSON, err := canonicalJSON([]byte(got.JSON()))
		if err != nil {
			return fmt.Errorf("result %v is not JSON (%q): %w", got.Kind(), got.JSON(), err)
		}
		if wantJSON != gotJSON {
			return fmt.Errorf("expected %s, got %s", wantJSON, gotJSON)
		}
	}
	return nil
}

// canonicalJSON rewrites JSON without whitespace and with numbers as float64, keeping the order of properties
// (the .NET runner compares serialized text).
func canonicalJSON(raw []byte) (string, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	var b strings.Builder
	if err := writeCanonical(&b, dec); err != nil {
		return "", err
	}
	if _, err := dec.Token(); err != io.EOF {
		return "", fmt.Errorf("trailing data")
	}
	return b.String(), nil
}

func writeCanonical(b *strings.Builder, dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	switch t := tok.(type) {
	case json.Delim:
		closing := byte(']')
		if t == '{' {
			closing = '}'
		}
		b.WriteByte(byte(t))
		for first := true; dec.More(); first = false {
			if !first {
				b.WriteByte(',')
			}
			if t == '{' {
				key, err := dec.Token()
				if err != nil {
					return err
				}
				k, _ := json.Marshal(key)
				b.Write(k)
				b.WriteByte(':')
			}
			if err := writeCanonical(b, dec); err != nil {
				return err
			}
		}
		if _, err := dec.Token(); err != nil {
			return err
		}
		b.WriteByte(closing)
	default:
		v, err := json.Marshal(t)
		if err != nil {
			return err
		}
		b.Write(v)
	}
	return nil
}

func TestCanonicalJSON(t *testing.T) {
	got, err := canonicalJSON([]byte(` {"a": [1, 2.0, "x", null, true], "b": {"c": 1e2}} `))
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"a":[1,2,"x",null,true],"b":{"c":100}}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	a, _ := canonicalJSON([]byte(`{"a":1,"b":2}`))
	b, _ := canonicalJSON([]byte(`{"b":2,"a":1}`))
	if a == b {
		t.Error("property order must matter")
	}
}
