// Package sharedtests runs the shared Altinn expression tests in
// testdata/expression-tests against the Go evaluator, validators and calculations.
//
// The runners mirror the .NET ones in Altinn.App.Core.Tests/LayoutExpressions/CommonTests:
// TestSharedFunctions (functions/), TestSharedInvalid (invalid/) and
// TestSharedContextLists (context-lists/), and the runner in Altinn.App.Core.Tests/Features/Validators/Default:
// TestSharedValidation (validation/) and TestDotnetValidationBackend (the backend-only files of .NET, copied
// into testdata/dotnet-validation-backend), and SharedCalculationTests in
// Altinn.App.SourceGenerator.Integration.Tests: TestSharedCalculations (calculation/). Run with -v to see a summary
// of files and cases per folder.
package sharedtests
