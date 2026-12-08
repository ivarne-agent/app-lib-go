package formdata

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// formBody builds a form-sized document: about 330 fields, 8 plain properties, 3 nested objects and a list of
// 40 rows with 7 fields each, a nested list and a list of scalars.
func formBody() (string, string) {
	var b strings.Builder
	b.WriteString(`{"applicant":{"name":"Ola Nordmann","age":42,"email":"ola@example.org","address":{"street":"Storgata 1","zip":"0155","city":"Oslo"}},`)
	b.WriteString(`"flags":{"a":true,"b":false,"c":null},"total":123456.78,"comment":"hello",`)
	b.WriteString(`"expenses":[`)
	for i := 0; i < 40; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"altinnRowId":"7c9e6679-7425-40de-944b-e07fc1f9%04d","text":"Expense %d","amount":%d.50,"date":"2026-12-%02d","paid":%t,"category":"c%d","tags":["a","b"],"notes":[{"n":"x"},{"n":"y"}]}`,
			i, i, i*10, i%28+1, i%2 == 0, i%5)
	}
	b.WriteString(`]}`)
	schema := `{"type":"object","properties":{
	 "applicant":{"type":"object","properties":{"name":{"type":"string"},"age":{"type":"integer"},"email":{"type":"string"},
	   "address":{"type":"object","properties":{"street":{"type":"string"},"zip":{"type":"string"},"city":{"type":"string"}}}}},
	 "flags":{"type":"object","properties":{"a":{"type":"boolean"},"b":{"type":"boolean"},"c":{"type":["boolean","null"]}}},
	 "total":{"type":"number"},"comment":{"type":"string"},
	 "expenses":{"type":"array","items":{"type":"object","properties":{"altinnRowId":{"type":"string"},"text":{"type":"string"},"amount":{"type":"number"},
	   "date":{"type":"string"},"paid":{"type":"boolean"},"category":{"type":"string"},"tags":{"type":"array","items":{"type":"string"}},
	   "notes":{"type":"array","items":{"type":"object","properties":{"n":{"type":"string"}}}}}}}}}`
	return b.String(), schema
}

func benchDoc(b *testing.B) *Document {
	b.Helper()
	body, schema := formBody()
	return mustDoc(b, body, WithSchema(mustSchema(b, schema)))
}

func BenchmarkParseDocument(b *testing.B) {
	body, _ := formBody()
	b.SetBytes(int64(len(body)))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := ParseDocument([]byte(body)); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseDocumentEncodingJSON(b *testing.B) { // for comparison: into map[string]any
	body, _ := formBody()
	b.SetBytes(int64(len(body)))
	b.ReportAllocs()
	for b.Loop() {
		var v map[string]any
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBytes(b *testing.B) {
	d := benchDoc(b)
	b.ReportAllocs()
	for b.Loop() {
		_ = d.Bytes()
	}
}

func BenchmarkClone(b *testing.B) {
	d := benchDoc(b)
	b.ReportAllocs()
	for b.Loop() {
		_ = d.Clone()
	}
}

func BenchmarkGetDotted(b *testing.B) {
	d := benchDoc(b)
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := d.Get("applicant.address.city").AsString(); !ok {
			b.Fatal("missing")
		}
	}
}

func BenchmarkGetDottedWithRows(b *testing.B) {
	d := benchDoc(b)
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := d.Get("expenses.notes.n", 39, 1).AsString(); !ok {
			b.Fatal("missing")
		}
	}
}

func BenchmarkGetPointer(b *testing.B) {
	d := benchDoc(b)
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := d.Get("/expenses/39/amount").AsDecimal(); !ok {
			b.Fatal("missing")
		}
	}
}

func BenchmarkGetPath(b *testing.B) {
	d := benchDoc(b)
	p, _ := d.Resolve("expenses.amount", 39)
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := d.GetPath(p).AsDecimal(); !ok {
			b.Fatal("missing")
		}
	}
}

func BenchmarkSetCoerced(b *testing.B) {
	d := benchDoc(b)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		if err := d.Set("expenses.amount", "12.5", i%40); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSetPath(b *testing.B) {
	d := benchDoc(b)
	p, _ := d.Resolve("applicant.age")
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		if err := d.SetPath(p, i); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAddRowAndDelete(b *testing.B) {
	d := benchDoc(b)
	row := map[string]any{"text": "x", "amount": 1}
	b.ReportAllocs()
	for b.Loop() {
		p, err := d.AddRow("expenses", row)
		if err != nil {
			b.Fatal(err)
		}
		if err := d.Remove(p.String(), DeleteRow); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRowsLoop(b *testing.B) {
	d := benchDoc(b)
	b.ReportAllocs()
	for b.Loop() {
		total := Zero
		rows, _ := d.Rows("expenses")
		for _, r := range rows {
			if a, ok := r.Get("amount").AsDecimal(); ok {
				total = total.Add(a)
			}
		}
	}
}

// The patch the frontend sends for one edited field: a test and a replace. ApplyPatch works on a copy, so its
// cost is dominated by the size of the document.
func BenchmarkApplyPatchOneField(b *testing.B) {
	d := benchDoc(b)
	var ops []PatchOperation
	_ = json.Unmarshal([]byte(`[{"op":"test","path":"/expenses/20/text","value":"Expense 20"},{"op":"replace","path":"/expenses/20/text","value":"Expense 20"}]`), &ops)
	b.ReportAllocs()
	for b.Loop() {
		if err := d.ApplyPatch(ops); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkApplyPatchAddRow(b *testing.B) {
	d := benchDoc(b)
	var add, del []PatchOperation
	_ = json.Unmarshal([]byte(`[{"op":"add","path":"/expenses/-","value":{"text":"x","amount":1}}]`), &add)
	_ = json.Unmarshal([]byte(`[{"op":"remove","path":"/expenses/40"}]`), &del)
	b.ReportAllocs()
	for b.Loop() {
		if err := d.ApplyPatch(add); err != nil {
			b.Fatal(err)
		}
		if err := d.ApplyPatch(del); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCheckShape(b *testing.B) {
	d := benchDoc(b)
	b.ReportAllocs()
	for b.Loop() {
		if errs := d.CheckShape(); len(errs) != 0 {
			b.Fatal(errs)
		}
	}
}

func BenchmarkChangedPaths(b *testing.B) {
	d := benchDoc(b)
	c := d.Clone()
	_ = c.Set("expenses.text", "changed", 7)
	b.ReportAllocs()
	for b.Loop() {
		if got := ChangedPaths(d, c); len(got) != 1 {
			b.Fatal(got)
		}
	}
}

func BenchmarkInitializeRowIDs(b *testing.B) {
	d := benchDoc(b)
	b.ReportAllocs()
	for b.Loop() {
		d.InitializeRowIDs()
	}
}
