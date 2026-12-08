// Package formdata is the form data of an Altinn app as a dynamic JSON document addressed by path strings, the Go
// counterpart of IFormDataWrapper in Altinn.App.Core.
//
// A Document is an order-preserving JSON tree. Numbers keep their source text, so a number that is not touched
// is written back byte for byte, and "missing", "null" and "present" are three different states. App code and
// the runtime address it with paths in either syntax: the Altinn dotted path (applicant.children[2].age) and JSON
// Pointer (/applicant/children/2/age). A string that starts with '/' is a pointer, anything else is dotted.
//
// The optional Schema, loaded from the data type's *.schema.json, supplies what the generated C# classes gave
// .NET: which paths are lists before they have rows, the type values are coerced to on Set, strict mode that
// turns a misspelled path into an error with a suggestion, and CheckShape, the hard type check that a patch
// must pass before it is saved. It is a type tree, not a validator: pattern, range and required are not checked here.
//
// A document with a schema is always complete: every property of the schema is there, null when unset, in every
// object and row, the shape the .NET model serializes and the frontend's patches depend on (see complete.go).
// AttachSchema gives a document built without a schema the schema of its data type.
//
// JSON Patch (RFC 6902) is applied with Document.ApplyPatch, atomically, with errors that tell the API layer
// whether to answer 409 (a failed test), 422 (an operation that cannot be applied) or 400 (a malformed patch).
//
// The package has no dependencies beyond the standard library, does no I/O, and does not panic on malformed
// input: paths, JSON, schemas and patches that cannot be read come back as errors.
package formdata
