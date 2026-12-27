# Python factory captures that can change

[Issue 745](https://github.com/zazzcode/zazzles/issues/745) covers one repair in `scan/internal/langpy`. A function body reads a captured name when it runs. The value at registration can already be stale or it can change later. Use lexical bindings and the existing dynamic-write index to keep uncertain values out of closure constants. Keep path discovery separate.
The existing `analysis.EntryPoint`, gaps and `analysis.CandidateUse` records go to `parse` unchanged in shape. No new provider, analyzer or judgment rule.

## Acceptance

1. A second write after a decorator or an unread write before it, including to a parameter or in another iteration, leaves no encoded template claim from an earlier text. Keep the unresolved value and its gap.
2. Check rebinding in the module too, including `global`, a loop, `with`, a pattern, `:=` and a write through `globals()`, before a call passes a name as an argument, including through a wrapper.
3. Preserve a stable literal, an independently passed raw template, a scalar copied before its source changes, and a last direct assignment to raw text. Retain generated paths when a captured value is uncertain.

## Verification

One PR against `stage`, estimated 5 counted files. Use synthetic programs based on the issue in `TestPythonFactoryCapture`.
Reproduce the failure first, then run the regression under the race detector, the Python package suite, vet and documentation checks.
Keep [caller evidence](../../architecture/common-entry-dispatch.md#the-records) separate and follow the [testing rules](../../standards/testing.md).

## Implementation and review change log

Pass 1 added a repeated loop write, an independent copy and a wrapper lookup. Check each read at its own point in the function and allow for another iteration after the decorator.

Pass 2 covers a prior iteration, an indirect nonlocal write, an unrelated namespace key and selection of one independent literal. The namespace index keeps track of literal keys as well as unrestricted calls. This brings the implementation to ten counted files.


## Additional review

Keep the decision about a write in `scan/internal/langpy/binding_index.go`, using the existing store target reader. Index only writes, including dynamic keys whose runtime spelling is uncertain. In `scan/internal/langpy/capture_writes.go`, `scan/internal/langpy/dynamic_factories.go`, `scan/internal/langpy/dynamic_registrations.go` and `scan/internal/langpy/dynamic_values.go`, carry uncertainty with each result through selection, unpacking and iteration. Remove the count of uncertain reads. The new `scan/internal/langpy/factory_selected_values_test.go` verifies direct and derived choices, stable siblings and namespace reads and writes. The original `scan/internal/langpy/factory_captures_test.go` remains unchanged. This brings the change to eleven files.

The Python syntax owner is `scan/internal/langpy`. The pipeline passes its `*analysis.AnalysisReport` to `parse.Assemble` with the existing `analysis.EntryPoint`, `analysis.Gap` and `analysis.CandidateUse` records. Shared report formats, existing tests, baselines and judgment rules are excluded.
Verify the criteria above and these additional cases with `go test -race ./scan/internal/langpy -run ^TestPythonFactoryCapture -count=1`. Run the full Python suite and the scan CLI architecture baseline separately.

Pass 4 separates the identity of a list during route registration from what the reader can say about its later value. An uncertain branch can still register a path. It cannot establish a constant template. Use the existing scope index to exclude unrelated nonlocal declarations, and distinguish direct namespace getters from possible mutation. The new `scan/internal/langpy/factory_capture_scope_test.go` checks these cases and the unchanged controls in `TestPythonFactoryCaptureScope`. Twelve files in total.

Pass 5 distinguishes a conditional call from the arguments supplied if it runs. The registration still sees a literal argument. Inside a factory, account for alternative returns and changes to collections on either side of an uncertain branch within the existing work bound. A scope declaration without a write and a membership test do not change the template. The new `scan/internal/langpy/factory_capture_effects_test.go` checks these cases in `TestPythonFactoryCaptureEffects`. Thirteen files in total.
