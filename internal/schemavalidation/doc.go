// Package schemavalidation validates form data against the JSON Schema of its data type, the
// App/models/<type>.schema.json Altinn Studio Designer writes, and returns the problems as validation issues
// the app frontend shows on the right field.
//
// It replaces what data annotations on the generated C# class do in .NET (validator source DataAnnotations),
// and follows the frontend's own schema validation (Ajv, features/validation/schemaValidation in the app
// frontend) where the two differ: the same keywords and formats are checked, the same errors are left out (a
// value that is null or "", required, the oneOf wrapper, the {type: "null"} branch of a nillable value), and
// the same text keys are used. In addition it checks Designer's totalDigits, which .NET enforces and Ajv
// ignores, and leaves out additionalProperties, since formdata's CheckShape rejects unknown properties and rows
// carry altinnRowId, which schemas do not declare.
//
// A Validator is compiled once per data type and is safe for concurrent use:
//
//	v, err := schemavalidation.Compile("model.schema.json", data)
//	issues, err := v.ValidateContext(ctx, doc, "nb")
//
// Patterns are user-controlled backtracking work, so their matching is bounded twice: one match stops after
// matchTimeout (and is then not a match), and one validation stops matching when its pattern budget
// (PatternBudget, or WithPatternBudget) is spent or its context is done. The values left after that are not
// matched and get no pattern issue, rather than an issue for a value that may be valid; ValidateContext returns
// the issues it found with an error that counts those values and wraps ErrPatternBudget or the context's cause,
// for the caller to log. The last match started may overrun the budget by up to one matchTimeout.
package schemavalidation
