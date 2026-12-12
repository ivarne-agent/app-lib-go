package app

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"altinn.studio/app-lib-go/validation"
)

func TestRunValidators(t *testing.T) {
	var a App
	var calls []string
	a.Validate("skjema", func(ctx context.Context, v *DataValidation) ([]validation.Issue, error) {
		calls = append(calls, "age")
		// validators get a copy: this Set does not reach the stored data
		_ = v.Data.Set("soker.alder", 99)
		if age, ok := v.Data.Get("soker.postnummer").AsString(); ok && age == "5003" {
			return []validation.Issue{validation.Error("/soker/postnummer", "postnummer.ugyldig")}, nil
		}
		return nil, nil
	})
	a.Validate("skjema", func(ctx context.Context, v *DataValidation) ([]validation.Issue, error) {
		calls = append(calls, "poststed:"+boolStr(v.Changed("soker.poststed")))
		return []validation.Issue{validation.Warning("soker.poststed", "w")}, nil
	}, OnChangeOf("soker.poststed"))
	a.Validate("oppsummering", func(ctx context.Context, v *DataValidation) ([]validation.Issue, error) {
		calls = append(calls, "sum")
		return nil, nil
	})
	a.Task("Task_1").Validate(func(ctx context.Context, d DataAccessor) ([]validation.Issue, error) {
		calls = append(calls, "task-always")
		sum, err := d.FormDataOfType(ctx, "oppsummering")
		if err != nil {
			return nil, err
		}
		_ = sum.Set("antallVedlegg", 7) // copy
		return []validation.Issue{validation.Error("", "task").OnElement("e-sum")}, nil
	})
	a.Task("Task_1").Validate(func(ctx context.Context, d DataAccessor) ([]validation.Issue, error) {
		calls = append(calls, "task-vedlegg")
		return nil, nil
	}, OnChangeOfData("skjema", "vedlegg"))
	a.Task("Task_1").Validate(func(ctx context.Context, d DataAccessor) ([]validation.Issue, error) {
		calls = append(calls, "task-postnr")
		return nil, nil
	}, OnChangeOfData("skjema", "soker.postnummer"))
	a.Task("Task_2").Validate(func(context.Context, DataAccessor) ([]validation.Issue, error) {
		t.Error("other task")
		return nil, nil
	})

	t.Run("incremental", func(t *testing.T) {
		calls = nil
		f := newFixture(t)
		issues, err := a.registry().RunValidators(context.Background(), f.work)
		if err != nil {
			t.Fatal(err)
		}
		// poststed did not change: second validator skipped; oppsummering was not changed: skipped; vedlegg did not change.
		want := "age,task-always,task-postnr"
		if got := join(calls); got != want {
			t.Errorf("calls %s, want %s", got, want)
		}
		if len(issues) != 2 {
			t.Fatalf("issues = %+v", issues)
		}
		first, second := issues[0], issues[1]
		if first.Field != "/soker/postnummer" || first.DataElementID != "e-skjema" || first.Source != "data-skjema-1" {
			t.Errorf("first = %+v", first)
		}
		if second.DataElementID != "e-sum" || second.Source != "task-Task_1-1" || second.Field != "" {
			t.Errorf("second = %+v", second)
		}
		if n, _ := f.skjema.Get("soker.alder").AsInt(); n != 17 {
			t.Error("validator changed stored data")
		}
	})

	t.Run("all", func(t *testing.T) {
		calls = nil
		f := newFixture(t)
		f.work.Changed = nil
		f.loader.docs["e-skjema"] = f.skjema.String()
		issues, err := a.registry().RunValidators(context.Background(), f.work)
		if err != nil {
			t.Fatal(err)
		}
		want := "age,poststed:true,sum,task-always,task-vedlegg,task-postnr"
		if got := join(calls); got != want {
			t.Errorf("calls %s, want %s", got, want)
		}
		if len(issues) != 3 { // postnummer error, poststed warning, task issue
			t.Errorf("issues = %+v", issues)
		}
		if f.loader.calls["e-skjema"] != 1 || f.loader.calls["e-sum"] != 1 {
			t.Errorf("loads %v", f.loader.calls)
		}
	})

	t.Run("no hooks for task", func(t *testing.T) {
		f := newFixture(t)
		f.work.TaskID = "Task_7"
		var b App
		if issues, err := b.registry().RunValidators(context.Background(), f.work); err != nil || issues != nil {
			t.Errorf("%v %v", issues, err)
		}
	})

	t.Run("cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := a.registry().RunValidators(ctx, newFixture(t).work); err == nil {
			t.Error("want error")
		}
		if _, err := (&hooks{}).RunValidators(ctx, newFixture(t).work); err == nil {
			t.Error("want error without hooks too")
		}
	})
}

func TestDataValidationChangedWithoutPrevious(t *testing.T) {
	v := &DataValidation{Data: doc(t, `{}`)}
	if !v.Changed("anything") {
		t.Error("no previous: everything counts as changed")
	}
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func join(s []string) string {
	out := ""
	for i, x := range s {
		if i > 0 {
			out += ","
		}
		out += x
	}
	return out
}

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

// A validator whose source is not wanted does not run, so its work and its errors do not reach the request
// (ValidationService removes ignored validators before it runs any).
func TestValidateSkipsUnwantedValidators(t *testing.T) {
	var a App
	var calls []string
	a.Validate("skjema", func(context.Context, *DataValidation) ([]validation.Issue, error) {
		calls = append(calls, "data-1")
		return nil, errors.New("ignored data validator ran")
	})
	a.Validate("skjema", func(context.Context, *DataValidation) ([]validation.Issue, error) {
		calls = append(calls, "data-2")
		return nil, nil
	})
	a.Task("Task_1").Validate(func(context.Context, DataAccessor) ([]validation.Issue, error) {
		calls = append(calls, "task-1")
		return nil, errors.New("ignored task validator ran")
	})
	f := newFixture(t)
	f.work.Changed = nil
	f.loader.docs["e-skjema"] = f.skjema.String()
	wants := func(source string) bool { return source != "data-skjema-1" && source != "task-Task_1-1" }
	run, err := a.registry().Validate(context.Background(), f.work, wants)
	if err != nil {
		t.Fatal(err)
	}
	if got := join(calls); got != "data-2" {
		t.Errorf("calls %s", got)
	}
	if got := join(run.Sources); got != "data-skjema-2" {
		t.Errorf("sources %s", got)
	}

	// Nothing wanted: no validator runs and no data is read.
	calls = nil
	f = newFixture(t)
	f.work.Changed = nil
	run, err = a.registry().Validate(context.Background(), f.work, func(string) bool { return false })
	if err != nil || len(calls) != 0 || len(run.Sources) != 0 || len(f.loader.calls) != 0 {
		t.Errorf("calls %v, run %+v, loads %v, err %v", calls, run, f.loader.calls, err)
	}
}
