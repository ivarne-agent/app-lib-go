package app_test

import (
	"context"
	"log"

	"altinn.studio/app-lib-go/app"
	"altinn.studio/app-lib-go/validation"
)

// An app's main.go registers its hooks between New and Run. Simple work on one data element is a data type hook;
// work across data elements is a task hook.
func Example() {
	a, err := app.New( /* app.WithFiles(appFiles, "App") */ )
	if err != nil {
		log.Fatal(err)
	}

	// Data type hooks: one data type, one document.
	a.OnDataWrite("skjema", func(ctx context.Context, w *app.DataWrite) error {
		if !w.Changed("soker.postnummer") {
			return nil
		}
		code, _ := w.Data.Get("soker.postnummer").AsString()
		return w.Data.Set("soker.poststed", lookupCity(ctx, code))
	})
	a.Validate("skjema", func(ctx context.Context, v *app.DataValidation) ([]validation.Issue, error) {
		if age, ok := v.Data.Get("soker.alder").AsInt(); ok && age < 18 && v.Data.Get("verge.fnr").IsEmpty() {
			return []validation.Issue{validation.Error("verge.fnr", "verge.mangler")}, nil
		}
		return nil, nil
	}, app.OnChangeOf("soker.alder", "verge.fnr"))

	// Task hooks: everything the task holds.
	task := a.Task("Task_1")
	task.OnDataWrite(func(ctx context.Context, data app.DataMutator, changes app.Changes) error {
		if !changes.Touched("skjema", "vedlegg.antall") {
			return nil
		}
		skjema, err := data.FormDataOfType(ctx, "skjema")
		if err != nil {
			return err
		}
		summary, err := data.FormDataOfType(ctx, "oppsummering")
		if err != nil {
			return err
		}
		return summary.Set("antallVedlegg", skjema.Get("vedlegg.antall"))
	})
	task.Validate(func(ctx context.Context, data app.DataAccessor) ([]validation.Issue, error) {
		for _, el := range data.DataElements() {
			if el.DataType == "vedlegg" && el.Size > 10<<20 {
				return []validation.Issue{validation.Warning("", "vedlegg.stort").OnElement(el.ID)}, nil
			}
		}
		return nil, nil
	}, app.OnChangeOfData("skjema", "vedlegg"))

	// Runs when the runtime creates the initial form data of a task.
	a.OnInstantiate(func(ctx context.Context, in *app.Instantiation) error {
		for _, c := range in.Created {
			if c.DataType == "skjema" {
				if err := c.Data.Set("soker.land", "NO"); err != nil {
					return err
				}
			}
		}
		return nil
	})

	if err := a.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func lookupCity(context.Context, string) string { return "Oslo" }

// Hooks are plain functions of the context and one argument, so they are tested without the runtime.
func ExampleDataWrite_Changed() {
	var w *app.DataWrite               // the hook argument
	_ = w.Changed("soker.postnummer")  // dotted
	_ = w.Changed("/soker/postnummer") // JSON Pointer
	_ = w.Changed("vedlegg.antall")    // in any row of vedlegg
	_ = w.Changed("vedlegg[1].antall") // in row 1
}
