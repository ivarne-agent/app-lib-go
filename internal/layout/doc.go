// Package layout is the layout model of an Altinn app: the layout sets (ui folders) with their pages and
// components, the component contexts generated from them for the data of one instance, and the hidden and
// required state of those contexts. It is the Go counterpart of Models/Layout, ComponentContext,
// LayoutEvaluatorState and LayoutEvaluator in Altinn.App.Core.
//
// ParseLayoutSet reads the pages of a layout set and NewModel collects the sets. A State binds a Model to the
// Data of one instance: it generates the contexts once, with one context per component and per row of a
// repeating group, and evaluates expressions in a context through package expr, for which it implements
// expr.Source (dataModel, component, text, instanceContext and the rest).
//
// Layouts and data come from app files and users, so the package does not panic on malformed input: it returns
// errors with the messages of the .NET implementation. A State and its contexts are not safe for concurrent use.
package layout
