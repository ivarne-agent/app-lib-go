package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/internal/api"
)

const docsSchema = `{"type":"object","properties":{"a":{"type":"integer"},"b":{"type":"string"}}}`

// fakeDocs is the DocumentSource of the runtime over one schema, for the data type "ekstra".
type fakeDocs struct{ sc *formdata.Schema }

func newFakeDocs(t testing.TB) fakeDocs {
	t.Helper()
	sc, err := formdata.ParseSchema("ekstra", []byte(docsSchema))
	if err != nil {
		t.Fatal(err)
	}
	return fakeDocs{sc}
}

func (f fakeDocs) New(dataType string) (*formdata.Document, error) {
	if dataType != "ekstra" {
		return nil, errors.New("unknown data type " + dataType)
	}
	return formdata.New(formdata.WithSchema(f.sc), formdata.WithStrict(true)), nil
}

func (f fakeDocs) Adopt(dataType string, doc *formdata.Document) error {
	if dataType != "ekstra" {
		return errors.New("unknown data type " + dataType)
	}
	if err := doc.AttachSchema(f.sc); err != nil {
		return err
	}
	doc.Configure(formdata.WithStrict(true))
	return nil
}

var _ api.DocumentSource = fakeDocs{}

func TestNewFormDataAndAddFormDataAttachTheSchema(t *testing.T) {
	f := newFixture(t)
	f.work.Docs = newFakeDocs(t)
	m := mutator{newUnit(f.work, false)}

	d, err := m.NewFormData("ekstra")
	if err != nil {
		t.Fatal(err)
	}
	if d.Schema() == nil || d.String() != `{"a":null,"b":null}` {
		t.Errorf("NewFormData = %s, schema %v", d, d.Schema())
	}
	if err := d.Set("a", "5"); err != nil {
		t.Errorf("coercion through the attached schema: %v", err)
	}
	if err := d.Set("c", 1); err == nil {
		t.Error("a property the schema lacks was accepted")
	}
	if _, err := m.AddFormData("ekstra", d); err != nil {
		t.Errorf("AddFormData of a new document: %v", err)
	}

	// a document built without a schema gets it here
	plain := doc(t, `{"a":"7"}`)
	if _, err := m.AddFormData("ekstra", plain); err != nil {
		t.Fatal(err)
	}
	if plain.Schema() == nil || plain.String() != `{"a":7,"b":null}` {
		t.Errorf("attached document = %s", plain)
	}

	// not fitting: the error names the data type and the first problem, and the document is left alone
	bad := doc(t, `{"a":"x","z":1}`)
	_, err = m.AddFormData("ekstra", bad)
	if err == nil || !strings.Contains(err.Error(), `"ekstra"`) || !strings.Contains(err.Error(), `"a"`) {
		t.Errorf("AddFormData with a wrong type: %v", err)
	}
	if bad.Schema() != nil {
		t.Error("a failed AddFormData attached the schema")
	}

	// another schema
	other, _ := formdata.ParseSchema("annen", []byte(docsSchema))
	d2 := formdata.New(formdata.WithSchema(other))
	if _, err := m.AddFormData("ekstra", d2); err == nil || !strings.Contains(err.Error(), "already has the schema") {
		t.Errorf("document with another schema: %v", err)
	}
	if _, err := m.NewFormData("nope"); err == nil || !strings.Contains(err.Error(), "NewFormData") {
		t.Errorf("unknown data type: %v", err)
	}
	if _, err := m.AddFormData("nope", doc(t, `{}`)); err == nil {
		t.Error("AddFormData of an unknown data type")
	}
	_ = context.Background
}
