package sharedtests

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMissingContextComponentIsSetupError(t *testing.T) {
	var sc scenario
	if err := json.Unmarshal([]byte(`{"context":{"component":"doesNotExist","rowIndices":[]}}`), &sc); err != nil {
		t.Fatal(err)
	}
	_, err := sc.build(contextNoComponent)
	if err == nil || !strings.Contains(err.Error(), "doesNotExist") {
		t.Fatalf("got %v, want an error naming the component", err)
	}
}
