// Command expression-validation-test runs the Cypress test app ttd/expression-validation-test
// (altinn-studio/src/test/apps/expression-validation-test) on the Go runtime. Start it with the working directory set
// to examples/expression-validation-test/App; scripts/run-example.sh does that:
//
//	EXAMPLE=expression-validation-test scripts/run-example.sh
//
// The app has no business logic of its own apart from one task validator. Everything else (required fields,
// models/skjema.validation.json, the JSON schema, hidden-data removal, the PDF task) is built in.
package main

import (
	"context"
	"log"
	"os"

	"altinn.studio/app-lib-go/app"
)

func main() {
	a, err := app.New(app.WithFiles(os.DirFS("."), "."))
	if err != nil {
		log.Fatal(err)
	}

	// TODO(attachments, G8 in docs/m4-cypress-app-candidates.md): port AllTagsValidator
	// (altinn-studio/src/test/apps/expression-validation-test/App/logic/Validation/AllTagsValidator.cs). On Task_1,
	// when root.SF_validate-tags is true, every option of options/applicationdocs.json that no vedlegg-cv data element
	// has as a tag gives an error on root.vedlegg with the description "Du må laste opp '<label>'". It needs the
	// attachment routes (upload, delete, tags; G4-G7) first, and is only exercised by tags-validation.ts. Sketch:
	//
	//	a.Task("Task_1").Validate(func(ctx context.Context, data app.DataAccessor) ([]validation.Issue, error) {
	//		// read root.SF_validate-tags from the skjema element, the tags of the vedlegg-cv elements from
	//		// data.Instance().Data, options/applicationdocs.json from the app files, and return
	//		// validation.Error("root.vedlegg", ...).WithDescription("Du må laste opp '" + label + "'") per missing tag
	//	})

	if err := a.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
