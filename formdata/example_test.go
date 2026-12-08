package formdata_test

import (
	"encoding/json"
	"errors"
	"fmt"

	"altinn.studio/app-lib-go/formdata"
)

const schemaJSON = `{
  "type": "object",
  "properties": {
    "applicant": {"type": "object", "properties": {
      "name": {"type": "string"},
      "age": {"type": "integer"}
    }},
    "expenses": {"type": "array", "items": {"type": "object", "properties": {
      "text": {"type": "string"},
      "amount": {"type": "number"}
    }}},
    "total": {"type": "number"}
  }
}`

func newDocument() *formdata.Document {
	schema, err := formdata.ParseSchema("model", []byte(schemaJSON))
	if err != nil {
		panic(err)
	}
	doc, err := formdata.ParseDocument([]byte(`{"applicant":{"name":"Ola","age":17},"expenses":[{"text":"Bus","amount":10.10},{"text":"Lunch","amount":20.2}]}`),
		formdata.WithSchema(schema))
	if err != nil {
		panic(err)
	}
	return doc
}

// Both path syntaxes read the same value.
func Example() {
	doc := newDocument()

	age, _ := doc.Get("applicant.age").AsInt()
	same, _ := doc.Get("/applicant/age").AsInt()
	fmt.Println(age, same)

	// A path with a list and no index is completed with the row of the context.
	text, _ := doc.Get("expenses.text", 1).AsString()
	fmt.Println(text)

	// Missing, null and present are different.
	fmt.Println(doc.Get("applicant.name").Exists(), doc.Get("applicant.email").Exists())

	// Set coerces to the schema type, and refuses what does not fit.
	fmt.Println(doc.Set("applicant.age", "18"))
	fmt.Println(doc.Set("applicant.name", 18) != nil)

	// Output:
	// 17 17
	// Lunch
	// true false
	// <nil>
	// true
}

// A data-write hook: sum the rows with Decimal and write the total back.
func ExampleDocument_Rows() {
	doc := newDocument()

	total := formdata.Zero
	rows, _ := doc.Rows("expenses")
	for _, row := range rows {
		if amount, ok := row.Get("amount").AsDecimal(); ok { // relative to the row
			total = total.Add(amount)
		}
	}
	_ = doc.Set("total", total)
	fmt.Println(doc.Get("total").Text())

	// Output: 30.30
}

func ExampleDocument_Resolve() {
	doc := newDocument()

	p, _ := doc.Resolve("expenses.amount", 1) // as AddIndexToPath does in .NET
	dotted, _ := p.Dotted()
	fmt.Println(dotted, p.Pointer())

	// A pointer is decided by the data: 1 is a row here.
	p, _ = doc.Resolve("/expenses/1/amount")
	dotted, _ = p.Dotted()
	fmt.Println(dotted)

	// Output:
	// expenses[1].amount /expenses/1/amount
	// expenses[1].amount
}

// Strict mode, for development and tests, finds a misspelled path.
func ExampleWithStrict() {
	schema, _ := formdata.ParseSchema("model", []byte(schemaJSON))
	doc, _ := formdata.ParseDocument([]byte(`{}`), formdata.WithSchema(schema), formdata.WithStrict(true))

	fmt.Println(doc.Get("applicant.agee").Err())

	// Output: path "applicant.agee" is not in the schema of "model": "applicant" has no property "agee", did you mean "age"?
}

// Apply a patch the way the PATCH endpoint does, and tell the failures apart.
func ExampleDocument_ApplyPatch() {
	doc := newDocument()

	var ops []formdata.PatchOperation
	_ = json.Unmarshal([]byte(`[
	  {"op":"test","path":"/applicant/age","value":17},
	  {"op":"replace","path":"/applicant/age","value":18},
	  {"op":"add","path":"/expenses/-","value":{"text":"Taxi","amount":5}}
	]`), &ops)

	work := doc.Clone() // keep the original in case the shape check fails
	if err := work.ApplyPatch(ops); err != nil {
		fmt.Println("rejected:", err)
		return
	}
	if errs := work.CheckShape(); len(errs) > 0 {
		fmt.Println("422:", errs[0])
		return
	}
	work.InitializeRowIDs()
	fmt.Println(len(formdata.ChangedPaths(doc, work)), "changes")

	// The same patch again: the test now fails, which the API layer answers with 409.
	err := work.ApplyPatch(ops)
	fmt.Println(errors.Is(err, formdata.ErrPatchTestFailed))

	// Output:
	// 4 changes
	// true
}
