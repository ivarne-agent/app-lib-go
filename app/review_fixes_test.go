package app

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/api"
	"altinn.studio/app-lib-go/validation"
)

// The wrong combinations, a task validator with OnChangeOf and a data type validator with OnChangeOfData, do not
// compile: the two options are different types and each registration method takes only its own.
func TestValidateOptionsAreSpecificToTheValidatorKind(t *testing.T) {
	data, task := reflect.TypeOf(OnChangeOf("a")), reflect.TypeOf(OnChangeOfData("t", "a"))
	if data == task {
		t.Fatalf("OnChangeOf and OnChangeOfData both return %v", data)
	}
	var a App
	if got := reflect.TypeOf(a.Validate).In(2).Elem(); got != data {
		t.Errorf("App.Validate takes %v, want %v", got, data)
	}
	if got := reflect.TypeOf(a.Task("T").Validate).In(1).Elem(); got != task {
		t.Errorf("Task.Validate takes %v, want %v", got, task)
	}
}

func TestValidatorCannotChangePreviousOfTheRequest(t *testing.T) {
	var a App
	a.Validate("skjema", func(ctx context.Context, v *DataValidation) ([]validation.Issue, error) {
		return nil, v.Previous.Set("soker.poststed", "Bergen")
	})
	f := newFixture(t)
	if _, err := a.registry().RunValidators(context.Background(), f.work); err != nil {
		t.Fatal(err)
	}
	if got := str(t, f.prev, "soker.poststed"); got != "Oslo" {
		t.Errorf("the handler's Previous now has poststed %q", got)
	}
}

func TestPreviousBinaryOfRemovedElement(t *testing.T) {
	f := newFixture(t)
	m := mutator{newUnit(f.work, false)}
	if err := m.Remove("e-vedlegg"); err != nil {
		t.Fatal(err)
	}
	if b, err := m.Previous().Binary(context.Background(), "e-vedlegg"); err != nil || string(b) != "pdf" {
		t.Errorf("previous binary of removed element: %q, %v", b, err)
	}
	if _, err := m.Binary(context.Background(), "e-vedlegg"); !errors.Is(err, ErrDataElementNotFound) {
		t.Errorf("current binary of removed element: %v", err)
	}
}

func TestInstantiationCreatedElementsHaveAssignedIDs(t *testing.T) {
	f := newFixture(t)
	f.work.Changed = []api.ChangedData{{DataElement: instance.DataElement{DataType: "ny"}, DataType: "ny", Current: doc(t, `{"a":1}`)}}
	var a App
	a.OnInstantiate(func(ctx context.Context, in *Instantiation) error {
		id := in.Created[0].DataElement.ID
		d, err := in.Data.FormData(ctx, id)
		if err != nil || d != in.Created[0].Data {
			t.Errorf("FormData(%q) = %v, %v", id, d, err)
		}
		return nil
	})
	if _, err := a.registry().Instantiated(context.Background(), f.work); err != nil {
		t.Fatal(err)
	}
	if f.work.Changed[0].DataElement.ID != "" {
		t.Error("the caller's changed list was written to")
	}
}

func TestDataWriteChangedWithoutPrevious(t *testing.T) {
	w := &DataWrite{Data: doc(t, `{}`)}
	if !w.Changed("anything") {
		t.Error("no previous: every path counts as changed")
	}
}

func TestStartupCheckRequiresClassRefForFormData(t *testing.T) {
	const bpmn = `<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"><process id="P"><task id="Task_1"/></process></definitions>`
	for _, appLogic := range []string{`{}`, `{"classRef":null}`, `{"classRef":""}`, `null`, ``} {
		types := `[{"id":"skjema"` + map[bool]string{true: `,"appLogic":` + appLogic, false: ``}[appLogic != ""] + `}]`
		var a App
		a.OnDataWrite("skjema", func(context.Context, *DataWrite) error { return nil })
		err := a.checkHooksFromFiles([]byte(types), []byte(bpmn), nil)
		if err == nil || !strings.Contains(err.Error(), "no appLogic") {
			t.Errorf("appLogic %q: %v", appLogic, err)
		}
	}
}

const schemaJSON = `{"type":"object","properties":{"soker":{"type":"object","properties":{"postnummer":{"type":"string"}}},
"vedlegg":{"type":"array","items":{"type":"object","properties":{"antall":{"type":"integer"}}}}}}`

func TestStartupCheckReportsPathsNotInSchema(t *testing.T) {
	schema, err := formdata.ParseSchema("skjema", []byte(schemaJSON))
	if err != nil {
		t.Fatal(err)
	}
	var a App
	noop := func(context.Context, *DataValidation) ([]validation.Issue, error) { return nil, nil }
	task := func(context.Context, DataAccessor) ([]validation.Issue, error) { return nil, nil }
	a.Validate("skjema", noop, OnChangeOf("soker.postnummer", "vedlegg.antall", "/soker/postnummer", "soker.postnumer"))
	a.Task("Task_1").Validate(task, OnChangeOfData("skjema", "vedlegg[0].antall", "/vedlegg/0/belop", "bad["))
	got := a.checkHooks([]dataTypeInfo{{ID: "skjema", HasAppLogic: true, Schema: schema}}, []string{"Task_1"})
	if got == nil {
		t.Fatal("want errors")
	}
	msg := got.Error()
	for _, want := range []string{`OnChangeOf("soker.postnumer")`, `OnChangeOfData("skjema", "/vedlegg/0/belop")`, `OnChangeOfData("skjema", "bad[")`} {
		if !strings.Contains(msg, want) {
			t.Errorf("missing %q in:\n%s", want, msg)
		}
	}
	if n := strings.Count(msg, "review_fixes_test.go:"); n != 3 {
		t.Errorf("want 3 reported paths with their site, got %d in:\n%s", n, msg)
	}
}

func TestZeroValueAppReturnsErrors(t *testing.T) {
	var a App
	if err := a.CheckRegistrations(); err == nil {
		t.Error("CheckRegistrations on a zero App: want an error")
	}
	if err := a.Run(context.Background()); err == nil {
		t.Error("Run on a zero App: want an error")
	}
	if a.Handler() == nil {
		t.Error("Handler on a zero App: want a handler")
	}
}

func TestValidatorIssuePathsAreResolvedAgainstTheDocument(t *testing.T) {
	var a App
	var seen []string
	a.Validate("skjema", func(ctx context.Context, v *DataValidation) ([]validation.Issue, error) {
		return []validation.Issue{
			validation.Error("/years/2020", "k"), validation.Error("/items/2/name", "k"), validation.Error("/items/9/nope", "k").OnElement("e-sum"),
			validation.Error("/items/0/name", "k").OnElement("e-skjema"),
		}, nil
	})
	f := newFixture(t)
	f.work.Changed = nil
	f.loader.docs["e-skjema"] = `{"years":{"2020":{"sum":1}},"items":[{"name":"a"},{"name":"b"},{"name":"c"}]}`
	issues, err := a.registry().RunValidators(context.Background(), f.work)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range issues {
		seen = append(seen, i.Field)
	}
	want := []string{"years.2020", "items[2].name", "/items/9/nope", "items[0].name"}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("fields %q, want %q", seen, want)
	}
}

func TestTaskValidatorIssueWithoutElementKeepsItsPointer(t *testing.T) {
	var a App
	a.Task("Task_1").Validate(func(ctx context.Context, d DataAccessor) ([]validation.Issue, error) {
		return []validation.Issue{validation.Error("/items/2/name", "k"), validation.Error("/items/2/name", "k").OnElement("e-skjema")}, nil
	})
	f := newFixture(t)
	f.work.Changed = nil
	f.loader.docs["e-skjema"] = `{"items":[{"name":"a"},{"name":"b"},{"name":"c"}]}`
	issues, err := a.registry().RunValidators(context.Background(), f.work)
	if err != nil || len(issues) != 2 || issues[0].Field != "/items/2/name" || issues[1].Field != "items[2].name" {
		t.Errorf("%+v %v", issues, err)
	}
}
