# Python inline template arguments

[Issue 766](https://github.com/zazzcode/zazzles/issues/766) covers one repair in `scan/internal/langpy`. Bind source and data from a single evaluation of the render call. Use the same source for template compilation and output. Read supported mapping fields into locals. Keep unresolved mapping evidence on the entry at the render call.
The existing `analysis.EntryPoint`, gaps and `analysis.CandidateUse` records go to `parse` unchanged in shape. No new provider, analyzer or judgment rule.

## Acceptance

1. Read positional and named source consistently for both HTML and template-source records. A data argument alone cannot supply the source.
2. Resolve a literal or assigned dictionary passed with **, including beside a named source. Preserve the output’s filter and ordinary autoescape.
3. Keep an unresolved mapping gap at the render call on its own route when the reader lacks the keys. Preserve other known inputs.

## Verification

One PR against `stage`, estimated 5 counted files. Use synthetic programs based on the issue in `TestPythonInlineArguments`.
Reproduce the failure first, then run the regression under the race detector, the Python package suite, vet and documentation checks.
Keep [caller evidence](../../architecture/common-entry-dispatch.md#the-records) separate and follow the [testing rules](../../standards/testing.md).

The sixth file stores a scan-local index of mapping names that could change. Keep a route gap when a name is written through or escapes.

## Implementation and review change log

Pass 1 now indexes possible mutations by dictionary definition. Two handlers and a nested local can use the same name independently. A nested call that hands on the outer dictionary keeps its gap.

Pass 2 starts name lookup in the scope where default expressions run. Verify ordinary, typed and lambda defaults alongside independent parameters.
