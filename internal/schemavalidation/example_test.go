package schemavalidation_test

import (
	"fmt"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/internal/schemavalidation"
)

func Example() {
	schema := []byte(`{
	  "$schema": "https://json-schema.org/draft/2020-12/schema",
	  "oneOf": [{"$ref": "#/$defs/Skjema"}],
	  "$defs": {
	    "Skjema": {"type": "object", "properties": {
	      "postnr": {"type": "string", "pattern": "^[0-9]{4}$"},
	      "varer": {"type": "array", "items": {"type": "object", "properties": {
	        "antall": {"type": "integer", "minimum": 1}}}}}}}}`)
	v, err := schemavalidation.Compile("model.schema.json", schema)
	if err != nil {
		fmt.Println(err)
		return
	}
	doc, _ := formdata.ParseDocument([]byte(`{"postnr": "12", "varer": [{"antall": 2}, {"antall": 0}]}`))
	for _, is := range v.Validate(doc, "nb") {
		fmt.Printf("%s %s %q %q %v\n", is.Field, is.Code, is.CustomTextKey, is.Description, is.CustomTextParameters)
	}
	// Output:
	// postnr pattern "validation_errors.pattern" "Feil format eller verdi" map[pattern:^[0-9]{4}$]
	// varer[1].antall minimum "" "Minste gyldig tall er 1" map[limit:1]
}
