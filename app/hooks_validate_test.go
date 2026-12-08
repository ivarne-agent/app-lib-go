package app

import (
	"context"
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
		if age, ok := v.Data.Get("soker.postnummer").String(); ok && age == "5003" {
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
		if n, _ := f.skjema.Get("soker.alder").Int(); n != 17 {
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
