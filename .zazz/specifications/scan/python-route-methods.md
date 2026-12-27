# Python route methods supplied by a call

[Issue 735](https://github.com/zazzcode/zazzles/issues/735) covers one repair in `scan/internal/langpy`. A method learned from one registration cannot account for every call. Keep the independent reading of the decorator when only a call supplies the methods.
The existing `analysis.EntryPoint`, gaps and `analysis.CandidateUse` records go to `parse` unchanged in shape. No new provider, analyzer or judgment rule.

## Acceptance

1. With a method in a list, a list parameter or a method named in the file, even alongside an endpoint named after a verb, keep the raw `ALL` entry beside the followed call’s encoded `POST` entry.
2. Keep known methods and default `GET` unchanged. A decorator with no followed call still has its original fallback.
3. With a literal `path=` and a method parameter, keep the query under `ALL` alone or alongside the generated `POST`.

## Verification

One PR against `stage`, estimated 4 counted files. Use synthetic programs based on the issue in `TestPythonMethodsFromCall`.
Reproduce the failure first, then check the Python package under the race detector, vet and run the documentation checks.
Keep [caller evidence](../../architecture/common-entry-dispatch.md#the-records) separate and follow the [testing rules](../../standards/testing.md).

## Implementation and review change log

Pass 1 clarified criterion 1. An endpoint named `get` supplies no method. Check both readings with this extra keyword.

Pass 2 added criterion 3. A path passed by name needs the same fallback as a positional path.
