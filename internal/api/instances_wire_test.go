package api

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/instance"
)

func jsonFields(t reflect.Type) []string {
	var out []string
	for i := range t.NumField() {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		if name != "" && name != "-" {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// The response types repeat the properties of the Storage model in the .NET response shape. A property added to the
// model must be added to the response too, or the app would silently drop it. The extra properties are the app's
// enrichment.
func TestWireTypesHaveEveryPropertyOfTheModel(t *testing.T) {
	tests := []struct {
		model, wire any
		enrichment  []string // properties of the response that the model does not have
	}{
		{instance.Instance{}, wireInstance{}, nil},
		{instance.DataElement{}, wireData{}, nil},
		{instance.InstanceStatus{}, wireStatus{}, nil},
		{instance.InstanceOwner{}, wireOwner{}, []string{"party"}},
		{instance.ProcessState{}, wireProcess{}, nil},
		{instance.ProcessElementInfo{}, wireTaskInfo{}, []string{"actions", "elementType", "read", "userActions", "write"}},
	}
	for _, tc := range tests {
		name := reflect.TypeOf(tc.model).Name()
		want, got := jsonFields(reflect.TypeOf(tc.model)), jsonFields(reflect.TypeOf(tc.wire))
		var missing, extra []string
		for _, f := range want {
			if !slices.Contains(got, f) {
				missing = append(missing, f)
			}
		}
		for _, f := range got {
			if !slices.Contains(want, f) && !slices.Contains(tc.enrichment, f) {
				extra = append(extra, f)
			}
		}
		if len(missing) > 0 || len(extra) > 0 {
			t.Errorf("%s: missing in the response %v, unexplained extra %v", name, missing, extra)
		}
	}
}
