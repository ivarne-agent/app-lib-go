// Package calculate runs the calculations of a data type, the expressions in models/<dataType>.calculation.json
// whose results are written into the form data on the backend when data is written. It is the Go counterpart of
// DataModelFieldCalculator and CalculationConfig in Altinn.App.Core.
//
// A Config is parsed once, at startup, with Parse. Everything CalculationConfig.Parse rejects is an error there,
// as .NET rejects the file when the app files are loaded; nothing in the file is skipped. Run then runs the
// calculations, in file order, on one data element of a *layout.State and writes the results into its
// *formdata.Document. A problem with one result does not stop the run: what .NET logs is given to the caller as
// an Event, with the .NET message, and the field keeps its value. Run returns an error only for what .NET
// throws: form data that cannot be read.
//
// Which data elements are calculated, and when, is the caller's job: .NET calculates every form data element of
// the current task after the data processors of a write, and the elements a task start creates.
//
// The package does no I/O of its own and does not panic on malformed app files or data.
package calculate
