# Python reads at nested definitions and store targets

[Issue 767](https://github.com/zazzcode/zazzles/issues/767) covers one repair in `scan/internal/langpy`. A handler evaluates decorators, class bases and function defaults at definition time. Keep the default values for subsequent local calls. Read the object and index expressions evaluated by a store without treating plain assignment names as reads. Include exception type expressions and simple name defaults because the interpreter looks them up at those sites.
The existing `analysis.EntryPoint`, gaps and `analysis.CandidateUse` records go to `parse` unchanged in shape. No new provider, analyzer or judgment rule.

## Acceptance

1. Record an unresolved enclosing name in class bases, decorators, exception types, defaults and attribute or subscript targets on the route that reads it.
2. Evaluate defaults once when the definition executes, even if the function is never called or receives an explicit argument. Retain the definition-time value for a later call.
3. Keep nested bodies inactive until called. Preserve gaps for unread wrappers and avoid treating a plain store as a read.

## Verification

One PR against `stage`, estimated 6 counted files. Use synthetic programs based on the issue in `TestPythonDefinitionReads`.
Reproduce the failure first, then run the regression under the race detector, the Python package suite, vet and documentation checks.
Keep [caller evidence](../../architecture/common-entry-dispatch.md#the-records) separate and follow the [testing rules](../../standards/testing.md).
