// Package validate holds the built-in validators of an Altinn app that rest on the layout model: Required, the
// required components of the layouts, and Expression, the rules of a data type's <dataType>.validation.json.
// They are the Go counterparts of LayoutEvaluator.RunLayoutValidationsForRequired (RequiredLayoutValidator)
// and ExpressionValidator in Altinn.App.Core.
//
// Both are pure functions over a *layout.State: they read form data, texts and the hidden state through it, do
// no I/O of their own and change nothing. They return issues without Source; the runtime sets it to
// SourceRequired or SourceExpression, as the .NET validation service does with ValidationSource.
//
// DataElements and TaskDataTypes are the Go counterparts of DefaultDataElementValidator and DefaultTaskValidator:
// they check the data elements of a task against the metadata of their data types (count, content type, size and
// file scan result) from the instance alone.
//
// The package does not panic on malformed app files or data: they come back as errors.
package validate

// The validation sources of the validators, as the frontend knows them (.NET ValidationIssueSources).
const (
	SourceRequired   = "Required"
	SourceExpression = "Expression"
)
