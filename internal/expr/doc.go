// Package expr is the Altinn layout expression language: the parsed expression, the value type with the coercion
// rules of Altinn.App.Core, and the evaluator with the functions the .NET backend implements.
//
// An expression is JSON: a literal (string, number, boolean, null) or an array whose first item is a function name
// and whose other items are argument expressions, such as ["equals", ["dataModel", "a.b"], 5]. Parse reads one,
// Evaluate runs it. Everything a function reads from outside the expression (form data, components, the instance,
// texts, settings) comes through Source, so the package knows nothing about layouts or storage; package layout
// implements Source for a component context.
//
// Error messages follow the .NET ones, because the shared expression tests match on them. The package does not
// panic on malformed input: expressions that cannot be read or evaluated come back as errors.
package expr
