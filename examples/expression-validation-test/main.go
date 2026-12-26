// Command expression-validation-test runs the Cypress test app ttd/expression-validation-test
// (altinn-studio/src/test/apps/expression-validation-test) on the Go runtime. Start it with the working directory set
// to examples/expression-validation-test/App; scripts/run-example.sh does that:
//
//	EXAMPLE=expression-validation-test scripts/run-example.sh
//
// The app has no business logic of its own apart from one task validator and the SSB code lists kjønn and kommuner,
// which come from SSB as in the .NET app (services.AddAltinnCodelists() in its Program.cs). Everything else
// (required fields, models/skjema.validation.json, the JSON schema, hidden-data removal, attachments, the PDF task)
// is built in.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path"
	"slices"

	"altinn.studio/app-lib-go/app"
	"altinn.studio/app-lib-go/codelists/ssb"
	"altinn.studio/app-lib-go/validation"
)

// option is an entry of an options file.
type option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func main() {
	a, err := newApp(os.DirFS("."), ".", ssb.NewClient())
	if err != nil {
		log.Fatal(err)
	}
	if err := a.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

// newApp builds the app from the App directory at root in fsys, with codes as the client of the SSB code lists.
func newApp(fsys fs.FS, root string, codes *ssb.Client, opts ...app.Option) (*app.App, error) {
	a, err := app.New(append([]app.Option{app.WithFiles(fsys, root)}, opts...)...)
	if err != nil {
		return nil, err
	}
	docs, err := readOptions(fsys, path.Join(root, "options/applicationdocs.json"))
	if err != nil {
		return nil, err
	}
	a.Task("Task_1").Validate(allTags(docs))
	// kjønn and kommuner of the layouts, and the six other SSB ids of AddAltinnCodelists.
	ssb.AddClassifications(a, codes)
	return a, nil
}

func readOptions(fsys fs.FS, name string) ([]option, error) {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	var opts []option
	if err := json.Unmarshal(raw, &opts); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return opts, nil
}

// allTags is AllTagsValidator (altinn-studio/src/test/apps/expression-validation-test/App/logic/Validation/
// AllTagsValidator.cs): when root.SF_validate-tags is true, every option of applicationdocs that no vedlegg-cv
// element has as a tag gives an error on root.vedlegg. The C# model calls the property SF_validatetags; the JSON
// name is SF_validate-tags. It has no OnChangeOfData option, so it runs on every incremental validation, as
// HasRelevantChanges returns true in C#. The options are read once at startup instead of through an options service,
// and only in nb, the only language of the file.
func allTags(docs []option) app.TaskValidateFunc {
	return func(ctx context.Context, data app.DataAccessor) ([]validation.Issue, error) {
		var skjema string
		for _, el := range data.DataElements() {
			if el.DataType == "skjema" {
				skjema = el.ID
				break
			}
		}
		if skjema == "" {
			return nil, fmt.Errorf("instance %s has no skjema element", data.Instance().ID)
		}
		doc, err := data.FormData(ctx, skjema)
		if err != nil {
			return nil, err
		}
		if on, _ := doc.Get("root.SF_validate-tags").AsBool(); !on {
			return nil, nil
		}
		var tags []string
		for _, el := range data.DataElements() {
			if el.DataType == "vedlegg-cv" {
				tags = append(tags, el.Tags...)
			}
		}
		var issues []validation.Issue
		for _, o := range docs {
			if !slices.Contains(tags, o.Value) {
				issues = append(issues, validation.Issue{
					Severity:      validation.SeverityError,
					Code:          "MissingContentType", // ValidationIssueCodes.DataElementCodes.MissingContentType, as in C#
					DataElementID: skjema,
					Field:         "root.vedlegg",
					Description:   "Du må laste opp '" + o.Label + "'",
				})
			}
		}
		return issues, nil
	}
}
