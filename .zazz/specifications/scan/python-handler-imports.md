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
