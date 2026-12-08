package formdata

import (
	"encoding/json"
	"testing"
)

func TestFromGoNumbers(t *testing.T) {
	tests := []struct {
		in   any
		want string
	}{
		{int8(-8), "-8"}, {int16(16), "16"}, {int32(-32), "-32"}, {int64(64), "64"},
		{uint(1), "1"}, {uint8(8), "8"}, {uint16(16), "16"}, {uint32(32), "32"}, {uint64(18446744073709551615), "18446744073709551615"},
		{float32(1.5), "1.5"}, {float64(1e21), "1e+21"}, {float64(-0.000001), "-0.000001"}, {float64(1e-7), "1e-7"},
		{json.Number("1e5"), "1e5"}, {mustDec(t, "0.50"), "0.50"},
	}
	for _, tt := range tests {
		n, err := fromGo(tt.in)
		if err != nil || n.kind != kNumber || n.s != tt.want {
			t.Errorf("fromGo(%#v) = %v, %v; want %s", tt.in, n, err, tt.want)
		}
	}
	if _, err := fromGo(float32(nan())); err == nil {
		t.Error("NaN float32")
	}
	if n, err := fromGo((*Document)(nil)); err != nil || n.kind != kNull {
		t.Errorf("nil *Document = %v %v", n, err)
	}
	m, err := fromGo(map[string]any{"b": 1, "a": []any{true, nil, "x"}})
	if err != nil || string(m.appendJSON(nil)) != `{"a":[true,null,"x"],"b":1}` {
		t.Errorf("map = %s, %v", m.appendJSON(nil), err)
	}
	if _, err := fromGo(map[string]any{"a": make(chan int)}); err == nil {
		t.Error("map with a channel")
	}
	if _, err := fromGo([]any{make(chan int)}); err == nil {
		t.Error("slice with a channel")
	}
}

func TestSetPathAndGetPath(t *testing.T) {
	d := skjema(t, false)
	p := Path{}.Child("skjemainnhold").Row(0).Child("alder")
	if err := d.SetPath(p, "51"); err != nil {
		t.Fatal(err)
	}
	if n, ok := d.GetPath(p).AsInt(); !ok || n != 51 {
		t.Errorf("GetPath = %d %v", n, ok)
	}
	// a path built with Child does not complete rows: it is final
	if err := d.SetPath(Path{}.Child("skjemainnhold").Child("navn"), "x"); err == nil {
		t.Error("SetPath through a list without an index succeeded")
	}
	if d.nodeAt(Path{}.Child("skjemanummer").Child("x")) != nil || d.nodeAt(Path{}.Row(1)) != nil {
		t.Error("nodeAt through a scalar")
	}
}
