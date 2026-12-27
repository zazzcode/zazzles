# Python type names in enclosing functions

[Issue 751](https://github.com/zazzcode/zazzles/issues/751) covers one repair in `scan/internal/langpy`. An identifier inside a type can declare a name or refer to an existing one. The Python reader supplies the declaration test during the single shared `parse.NewBindings` walk. Other readers keep their existing rules.
The existing `analysis.EntryPoint`, gaps and `analysis.CandidateUse` records go to `parse` unchanged in shape. No new provider, analyzer or judgment rule.

## Acceptance

1. A type alias or function type parameter in an enclosing scope hides the module template. Expect unknown output and a `python_value_unresolved` gap naming the binding.
2. Exercise generic aliases and constrained parameters. An annotation, alias target, bound or argument of a generic type alone must leave the module template encoded.
3. An unrelated type declaration cannot change a log in a sibling or enclosing function. Check module constants, builtins and imports.

## Verification

One PR against `stage`, estimated 4 counted files. Use synthetic programs based on the issue in `TestPythonTypeBindings`.
Reproduce the failure first, then run the regression under the race detector, the Python package suite, vet and documentation checks.
Keep [caller evidence](../../architecture/common-entry-dispatch.md#the-records) separate and follow the [testing rules](../../standards/testing.md).

## Implementation and review change log

Pass 1 added an explicit line continuation before a variadic name. Skip grammar extras, including comments and line continuations, before checking whether another part of the type precedes this name.

Pass 2 found that an added declaration affected the log reader outside its scope. Keep it in the shared index. Filter only these new lexical declarations by range at each log read.
