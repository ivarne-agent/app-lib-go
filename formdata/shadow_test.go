package formdata_test

import (
	"testing"

	"altinn.studio/app-lib-go/formdata"
)

func TestRemovePrefixed(t *testing.T) {
	const in = `{"root":{"SF_a":true,"b":1,"rows":[{"SF_c":"x","d":2}],"nested":{"SF_e":{"f":1}},"x_SF_":3}}`
	doc, err := formdata.ParseDocument([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	if !doc.RemovePrefixed("SF_") {
		t.Fatal("RemovePrefixed reported no change")
	}
	const want = `{"root":{"b":1,"rows":[{"d":2}],"nested":{},"x_SF_":3}}`
	if got := doc.String(); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	if doc.RemovePrefixed("SF_") {
		t.Fatal("second RemovePrefixed reported a change")
	}
	if doc.RemovePrefixed("") {
		t.Fatal("empty prefix reported a change")
	}
}
