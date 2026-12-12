package schemavalidation

import "strings"

// frontendTexts are the validation_errors texts of the app frontend, verbatim from
// src/common/ts/language/src/texts/{nb,nn,en}.ts in Altinn/altinn-studio. They give the Description of an
// issue in the user's language; {0} is the one positional parameter the frontend fills from Ajv's error.
var frontendTexts = map[string]map[string]string{
	"nb": {
		"min":           "Minste gyldig tall er {0}",
		"max":           "Største gyldig tall er {0}",
		"minLength":     "Bruk {0} eller flere tegn",
		"maxLength":     "Bruk {0} eller færre tegn",
		"length":        "Antall tillatte tegn er {0}",
		"pattern":       "Feil format eller verdi",
		"required":      "Feltet er påkrevd",
		"enum":          "Kun verdiene {0} er tillatt",
		"minItems":      "Minst {0} rader er påkrevd",
		"maxItems":      "Maks {0} rader er tillatt",
		"formatMinimum": "Minste gyldig verdi er {0}",
		"formatMaximum": "Største gyldig verdi er {0}",
	},
	"nn": {
		"min":           "Minste gyldige tal er {0}",
		"max":           "Største gyldige tal er {0}",
		"minLength":     "Bruk {0} eller fleire teikn",
		"maxLength":     "Bruk {0} eller færre teikn",
		"length":        "Talet på tillatne teikn er {0}",
		"pattern":       "Feil format eller verdi",
		"required":      "Feltet er påkravd",
		"enum":          "Kun verdiane {0} er tillatne",
		"minItems":      "Minst {0} radar er påkravd",
		"maxItems":      "Maks {0} radar er tillatne",
		"formatMinimum": "Minste gyldige verdi er {0}",
		"formatMaximum": "Største gyldige verdi er {0}",
	},
	"en": {
		"min":           "Minimum valid number is {0}",
		"max":           "Maximum valid number is {0}",
		"minLength":     "Use {0} or more characters",
		"maxLength":     "Use {0} or fewer characters",
		"length":        "Number of characters allowed is {0}",
		"pattern":       "Wrong format or value",
		"required":      "Field is required",
		"enum":          "Only the values {0} are permitted",
		"minItems":      "A minimum of {0} rows are required",
		"maxItems":      "A maximum of {0} rows are permitted",
		"formatMinimum": "Minimum valid value is {0}",
		"formatMaximum": "Maximum valid value is {0}",
	},
}

// defaultLanguage is the frontend's default language, used for any language without texts.
const defaultLanguage = "nb"

// frontendText returns the text of validation_errors.<key> in the language with {0} replaced by param, and
// whether the frontend has the key.
func frontendText(language, key, param string) (string, bool) {
	texts, ok := frontendTexts[strings.ToLower(language)]
	if !ok {
		texts = frontendTexts[defaultLanguage]
	}
	t, ok := texts[key]
	return strings.ReplaceAll(t, "{0}", param), ok
}

// hasPlaceholder reports whether the frontend text of the key has {0}. The frontend does not fill {0} in the
// text of a backend issue, so such a key is not sent as customTextKey.
func hasPlaceholder(key string) bool {
	return strings.Contains(frontendTexts[defaultLanguage][key], "{0}")
}
