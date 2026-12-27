# Python handler imports

[Issue 744](https://github.com/zazzcode/zazzles/issues/744) covers one repair in `scan/internal/langpy`. An import in a function binds its local name. A helper from the file can otherwise supply evidence for the wrong call. Use the existing lexical lookup for a conflicting import and leave an uncertain target unresolved.
The existing `analysis.EntryPoint`, gaps and `analysis.CandidateUse` records go to `parse` unchanged in shape. No new provider, analyzer or judgment rule.

## Acceptance

1. When a handler imports a project identity function under an escaping helper’s name, keep the raw output. The sibling handler using the file helper stays encoded.
2. Imported module aliases also hide the file binding. Unresolved local imports cannot borrow the file helper’s encoding.
3. At an unsupported helper signature, unpacked argument or recursive call, preserve inputs on the unknown output and name the binding or work limit.

## Verification

One PR against `stage`, estimated 3 counted files. Use synthetic programs based on the issue in `TestPythonHandlerImport`.
Reproduce the failure first, then run the regression under the race detector, the Python package suite, vet and documentation checks.
Keep [caller evidence](../../architecture/common-entry-dispatch.md#the-records) separate and follow the [testing rules](../../standards/testing.md).

## Implementation and review change log

Pass 1 added criterion 3. A helper reached through an import exposed two fallbacks that lost keyword inputs.

Pass 2 extended criterion 3 to unpacked arguments. A whole dictionary in one positional slot can lose a named input.


## Additional review

The new `scan/internal/langpy/handler_argument_mapping_test.go` checks comments, continuations, typed defaults, positional-only parameters, incomplete calls and a keyword containing a command. At the argument boundary in `scan/internal/langpy/modules.go`, count only actual positional expressions. In `scan/internal/langpy/calls.go`, verify that each import argument reaches a unique parameter before relying on the result. Preserve every input with a binding gap on mismatch. The original `scan/internal/langpy/handler_imports_test.go` covers the collision, siblings, limits and unpacking. The two reader files are modified and the two test files and this contract are new in this five-file PR.

The Python syntax owner is `scan/internal/langpy`. The pipeline passes its `*analysis.AnalysisReport` to `parse.Assemble` with the existing `analysis.EntryPoint`, `analysis.Gap` and `analysis.CandidateUse` records. Shared report formats, existing tests, baselines and judgment rules are excluded.
Verify the criteria above and these additional cases with `go test -race ./scan/internal/langpy -run ^TestPythonHandlerImport -count=1`. Run the full Python suite and the scan CLI architecture baseline separately.

Pass 4 checks calls made by the imported function. Reuse values evaluated in the calling scope in the modified `scan/internal/langpy/followed_methods.go`. In the shared helper frame an unpacked argument may supply any parameter. Read the body with uncertainty to keep operations inside it visible. The new `scan/internal/langpy/handler_nested_inputs_test.go` checks the nested calls in `TestPythonHandlerImportNestedInputs`. The unchanged `TestPythonLogOfAnUnknownValueBesideAFact` checks that the log inside a helper survives. This brings the PR to seven files.

Pass 5 narrows that uncertainty to slots that the unpacked group could supply. Keep explicit keywords and earlier positional arguments, including the request object. Never assign one possible dictionary's fields to the whole group. The new `scan/internal/langpy/handler_unpack_slots_test.go` checks both request forms, later field reads and a single explanation at the call in `TestPythonHandlerImportUnpackSlots`. The PR now contains eight files.
