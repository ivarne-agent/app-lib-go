// Command expression-validation-test runs the Cypress test app ttd/expression-validation-test
// (altinn-studio/src/test/apps/expression-validation-test) on the Go runtime. Start it with the working directory set
// to examples/expression-validation-test/App; scripts/run-example.sh does that:
//
//	EXAMPLE=expression-validation-test scripts/run-example.sh
//
// The app has no business logic of its own apart from one task validator. Everything else (required fields,
// models/skjema.validation.json, the JSON schema, hidden-data removal, attachments, the PDF task) is built in.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"

	"altinn.studio/app-lib-go/app"
	"altinn.studio/app-lib-go/validation"
)

// option is an entry of an options file.
type option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func main() {
	a, err := app.New(app.WithFiles(os.DirFS("."), "."))
	if err != nil {
		log.Fatal(err)
	}
	docs, err := readOptions("options/applicationdocs.json")
	if err != nil {
		log.Fatal(err)
	}
	a.Task("Task_1").Validate(allTags(docs))
	if err := a.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func readOptions(name string) ([]option, error) {
	raw, err := os.ReadFile(name)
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
