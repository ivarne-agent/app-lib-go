# Review: M2 expressions, layout model and shared-test runners

Scope: `internal/expr`, `internal/expr/datefmt`, `internal/layout`, `internal/sharedtests`, compared with
`Altinn.App.Core` (`Internal/Expressions`, `Models/Layout`, `Models/Expressions`, `Internal/Texts/TranslationService.cs`).
Known differences in `docs/m2-expressions-notes.md` and `docs/dotnet-oddities.md` are not repeated. Every finding
below was reproduced with a throwaway test (since deleted) or, for .NET, with a `dotnet run` script on the sandbox's
.NET 11.

No high-severity defect was found. The layout model, context generation, hidden/required, hidden-data removal and
the runners follow .NET closely. What remains are resource limits for inputs the shared tests do not reach, and one
date edge case.

## Confirmed findings

| ID | Severity | Where | What happens (concrete input) | How verified | Suggested fix |
| --- | --- | --- | --- | --- | --- |
| X-1 | medium | `internal/expr/functions_string.go:107` | `stringReplace` output grows with the product of the input sizes, and nothing limits it. Take an app expression `["stringReplace", ["dataModel","a"], " ", ["dataModel","b"]]`. With `a` as 16,000 spaces and `b` as 16,000 characters, the result is 256 MB (53 ms). With two 100 kB form fields it is 10 GB. In Go, running out of memory is a fatal runtime error that kills the whole server. In .NET the same input throws `OutOfMemoryException` for that request only. | Probe that calls `stringReplace` with inputs of n = 1k, 4k and 16k: the output is n² bytes. | Before replacing, compute the result length: `len(subject) + count*(len(replacement)-len(search))`. Above a limit (for example 10 MB), return an `*Error`. |
| X-2 | low | `internal/layout/text.go:45` (with `maxTextDepth`, line 11) | The depth limit of 32 bounds how deep `text` variables nest, but not how large the text gets. Make 30 resources `Ti = "{0}{0}{0}{0}"`, each with variable `{key: T(i+1), dataSource: text}`. Every level makes the text 4 times longer: 12 levels give 16 MB, and 32 levels would need 4^32 bytes, so `text("T0")` or `Translate` exhausts memory and crashes the process. A cycle is not a problem, because it fails at the first path. The input is app-authored, and .NET (`TranslationService.cs:218`) behaves the same. | Probe in `internal/layout` with a 4-way chain: 8, 10 and 12 levels gave lengths of 65,536, 1,048,576 and 16,777,216. | Pass a remaining-size budget through `translate`, or memoize each resource per context, and fail with an error when the text exceeds a limit. |
| X-3 | low | `internal/expr/functions_date.go:23` | After `formatDate` converts to the user's time zone, the result is not clamped to years 0001-9999. With zone Europe/Oslo, `["formatDate","9999-12-31T23:30:00Z","yyyy-MM-dd HH:mm G"]` gives `"10000-01-01 00:30 e.Kr."`. .NET `TimeZoneInfo.ConvertTime` (`ExpressionEvaluator.cs:337`) clamps to `DateTimeOffset.MaxValue` (`9999-12-31T23:59:59.9999999+00:00`). With America/New_York, `0001-01-01T00:30:00+00:00` gives `"0000-12-31 19:33 f.Kr."` in Go and `0001-01-01 00:00` (+00:00) in .NET. | Go probe with `fakeSource.zone` set. .NET script calling `DateTimeOffset.Parse` and then `TimeZoneInfo.ConvertTime` on the same inputs. | After `t.In(loc)`, if the result is before 0001-01-01 or after 9999-12-31T23:59:59.9999999 local time, use .NET's clamped value: MinValue/MaxValue with offset 0. |

## Checked and found sound

- **Parser and evaluator.** Nesting depth is bounded at parse (256) and in `eval`. Literal-argument checks run in the
  .NET order (`ValidateExpressionArgs`). An unknown function fails after its arguments are evaluated, as in .NET.
  `if`, `compare` (3 and 4 arguments), `argv`, `dataModel` with a null data type, and `component`, `text`,
  `frontendSettings` and `instanceContext` all match the .NET argument patterns.
- **Coercions.** `ToBoolLoose`, `ToStringForEquals` and `ToStringForText` match, including Undefined, the `"null"` and
  `"TRUE"` strings, and numeric strings with whitespace. `ParseNumber` uses the same regex, trim set and
  overflow-to-infinity. `numericArg` errors and the comma hint match.
- **Arithmetic edge cases.** NaN/±Inf and NaN indexes give no panic or hang (`stringSlice`, `argv`, `round` with
  precision 10,000 on 1e308 and 5e-324, `divide`/`multiply`/`sum`/`average` near the decimal limits, all under
  40 µs). `average` with an empty list and a null fallback gives null, as in .NET.
- **Fuzzing.** `FuzzEvaluate` ran 90 s (1.87 M execs) with no crash. Throughput dropped to 0/s at times, but none of
  the candidate slow inputs reproduced it, so it is not reported.
- **jmespath.** Panics from the library are recovered. Data depth is capped at 256. Encoding is
  order-preserving for objects that come from the input.
- **datefmt.** Token splitting, the `a`/`EEEEE`/`yy`/`S`/single-letter rules and the parse range checks match
  `UnicodeDateTimeTokenConverter`.
- **Layout parsing.** The kind switch (group/maxCount, accordion, grid, tabs, cards, likert, map, options, subform)
  matches. Claiming children matches `ReferenceComponent.ClaimChildren`. A claim cycle (A claims B, B claims A, or
  a group claims itself) cannot be reached from a page, so context generation cannot recurse forever. Synthetic
  row components (`__group_row`, `_row`) copy the same fields as .NET: bindings, `removeWhenHidden`, and `hidden`
  from `hiddenRow` or `not(dataModel(checked))`.
- **Context generation.** Rows are generated for nested repeating groups and for group-backed options. Non-repeating
  containers pass the parent rows through. Subform pages use the subform's element and null rows. Layout-set cycles
  are rejected. The row count for a group binding that is not under the outer list is 0 in both Go and .NET
  (`AddIndexToPath` indexes the last list).
- **Hidden.** The parent is checked first. The memo is per context. A row is hidden when its value is null.
  `removeWhenHidden` defaults to true and also for null or non-boolean values. Cycles between `hidden` expressions
  give an error. `component` looks up only the calling context's data element with prefix row matching, and gives
  the "multiple contexts" error, as `GetComponentContext` does.
- **Hidden-data removal.** References are collected the .NET way: Likert has none, options with a group binding give
  only the group, a map gives its geometry rows, and other components give every binding with row indexes added
  (bindings to another maxCount-1 data type included). Removal order, data element and then field descending with
  numeric runs, deletes later rows and child fields before their row in every case the paths can produce: `a[10]`
  before `a[9]`, `a[1].b` before `a[1]`, `a[1].x[0]` before `a[1].x`.
- **Texts.** Lookup, the fallback to nb, the `appName` fallback, the `{[n]}` cleanup, swallowing data errors, and
  self-reference all match `TranslationService`.
- **`ResolvedKeys`.** Matches `DataModelWrapper.GetResolvedKeys`: a list at the end is the list itself, `[]`
  enumerates the rows, null rows are skipped, and an index on a non-list part is dropped.
- **Runners: function files.** They read `expectsFailureBackend` the way .NET does, run the file-level expression and
  all `testCases`, and compare by JSON kind with property order. Setup errors and panics never pass as expected
  failures. The UTC time zone and first-page context match the .NET fixture (`InstanceDataAccessorFake` uses
  `TimeZoneInfo.Utc`).
- **Runners: `invalid/` and `context-lists/`.** The three `invalid/` layout files fail for the right reason (the
  missing child, the duplicate id, the child claimed twice), not just any error that names the id. Context-list
  comparison is strict about order and row indexes.
- **Runners: validation and calculation.** No expression validation is skipped (`cfg.Skipped()` is empty on every
  file). The calculation runner fails a case that has no expectation, and checks that an expected failure fails.
- **Runner observation, not a defect today.** When a file's `context` names a component that is not found,
  `env_test.go:249` substitutes a context without a component on the default element, where .NET passes `null`.
  In a probe, no backend-enabled file hits this; only `linkToPage` files in skipped folders do. A future file with a
  mistyped context would pass without any check in Go and fail in .NET. Consider making a missing context a setup
  error.

## For docs/dotnet-oddities.md

None new. X-1 and X-2 also apply to .NET, but there they cost one request (`OutOfMemoryException`) rather than the
process, so they are resource limits and not .NET bugs. X-3 is .NET clamping silently. Clamping arguably hides a
nonsense date, but no shared test enforces either behaviour.

## Fixes

- X-1: `stringReplace` computes the result length first and returns an expression error above 10 MB (`maxReplaceBytes`). Test: `TestStringReplaceSizeLimit` in `internal/expr/eval_test.go`.
- X-2: `translate` checks the text size before each variable is filled in and fails above 1 MiB (`maxTextBytes`). Test: `TestTextSizeLimit` in `internal/layout/state_test.go`.
- X-3: `formatDate` clamps the time zone conversion to .NET's MinValue/MaxValue with offset 0 (`clampYear`). Test: `TestFormatDateClampsLikeDotnet` in `internal/expr/eval_test.go` (the two inputs of the report).
- Runner: a `context` naming a component that does not exist is a setup error; no current shared test relied on the substitution. Test: `TestMissingContextComponentIsSetupError` in `internal/sharedtests/env_context_test.go`.
