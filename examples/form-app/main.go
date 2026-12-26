// Command form-app runs the example Altinn app on the Go runtime. Start it with the working directory set to
// examples/form-app/App (as a .NET app is started in its own directory); scripts/run-example.sh does that.
//
// The hooks below are the app's business logic. Register them between app.New and a.Run.
package main

import (
	"context"
	"log"
	"os"
	"strings"

	"altinn.studio/app-lib-go/app"
	"altinn.studio/app-lib-go/validation"
)

func main() {
	faultOpts, err := testFaultOptions(os.Getenv) // test-only, off unless FORMAPP_TEST_FAULTS=1 (faults.go)
	if err != nil {
		log.Fatal(err)
	}
	a, err := app.New(append([]app.Option{app.WithFiles(os.DirFS("."), ".")}, faultOpts...)...)
	if err != nil {
		log.Fatal(err)
	}
	registerFiles(a) // the file validator kun-a4 (files.go)

	// Data type hook: one document. The total is the sum of the quantities of the rows of "varer".
	a.OnDataWrite("skjema", func(ctx context.Context, w *app.DataWrite) error {
		if !w.Changed("varer") {
			return nil
		}
		var total int64
		n, _ := w.Data.RowCount("varer")
		for i := range n {
			q, _ := w.Data.Get("varer.antall", i).AsInt()
			total += q
		}
		return w.Data.Set("antallTotalt", total)
	})

	// Task hook: all data of the instance, here only the form. Runs after the data type hooks.
	a.Task("Task_1").OnDataWrite(func(ctx context.Context, data app.DataMutator, changes app.Changes) error {
		if !changes.Touched("skjema", "navn") && !changes.Touched("skjema", "etternavn") {
			return nil
		}
		skjema, err := data.FormDataOfType(ctx, "skjema")
		if err != nil {
			return err
		}
		first, last := skjema.Get("navn").Text(), skjema.Get("etternavn").Text()
		return skjema.Set("fulltNavn", strings.TrimSpace(first+" "+strings.ToUpper(last)))
	})

	// Instantiation hook: the initial value comes from the instance owner.
	a.OnInstantiate(func(ctx context.Context, in *app.Instantiation) error {
		for _, c := range in.Created {
			if err := c.Data.Set("eier", in.Data.Instance().InstanceOwner.PartyID); err != nil {
				return err
			}
		}
		return nil
	})

	// Validator: runs when alder or kommentar changes, and when the whole task is validated. The built-in validation
	// (required fields of the layout, models/skjema.validation.json, the JSON schema) needs no code.
	a.Validate("skjema", func(ctx context.Context, v *app.DataValidation) ([]validation.Issue, error) {
		if n, ok := v.Data.Get("alder").AsInt(); ok && n < 18 && v.Data.Get("kommentar").IsEmpty() {
			return []validation.Issue{validation.Error("kommentar", "kommentar.mangler")}, nil
		}
		return nil, nil
	}, app.OnChangeOf("alder", "kommentar"))

	if err := a.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
