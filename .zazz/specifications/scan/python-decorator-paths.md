# Python scope of decorator paths

[Issue 756](https://github.com/zazzcode/zazzles/issues/756) covers one repair in `scan/internal/langpy`. Decorator operands execute in the enclosing scope. Hide the module binding in the in-place path reader when its name is bound there. An unresolved framework path retains the existing dynamic path gap. A followed registration can still supply its own path.
The existing `analysis.EntryPoint`, gaps and `analysis.CandidateUse` records go to `parse` unchanged in shape. No new provider, analyzer or judgment rule.

## Acceptance

1. An enclosing parameter, local assignment, import or outer binding cannot supply the module path at a decorator. Cover an uncalled factory and an unknown argument.
2. A followed literal argument gives its own route and preserves the raw output. Literal paths and unshadowed or explicitly global constants remain available.

## Verification

One PR against `stage`, estimated 3 counted files. Use synthetic programs based on the issue in `TestPythonDecoratorPaths`.
Reproduce the failure first, then run the regression under the race detector, the Python package suite, vet and documentation checks.
Keep [caller evidence](../../architecture/common-entry-dispatch.md#the-records) separate and follow the [testing rules](../../standards/testing.md).

The general route reader retains the gap when a custom decorator loses its only path. It also checks whether another reader supplied the real path. This adds a fourth counted file.

## Implementation and review change log

Pass 1 distinguishes definitions before and after a decorator in the immediate class body. A bare class annotation also leaves the file value visible. Functions still use their full lexical scope.
