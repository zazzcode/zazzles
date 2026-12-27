# Python Flask configuration roots

[Issue 768](https://github.com/zazzcode/zazzles/issues/768) covers one repair in `scan/internal/langpy`. A file declaration is evidence for a Flask configuration root only when it supplies the receiver at this use. Share that check between path expressions and the resolution of gaps. Keep request dependencies and unresolved enclosing bindings visible to the existing path reader.
The existing `analysis.EntryPoint`, gaps and `analysis.CandidateUse` records go to `parse` unchanged in shape. No new provider, analyzer or judgment rule.

## Acceptance

1. A helper parameter, a local variable or an enclosing name can hide the file’s Flask application. Keep the path raw for request-selected directories, regardless of the spelling of the application.
2. Retain the framework root guard for the actual application. Keep unresolved receiver evidence on the route and in path coverage for a prefix comparison.

## Verification

One PR against `stage`, estimated 4 counted files. Use synthetic programs based on the issue in `TestPythonConfigRoots`.
Reproduce the failure first, then run the regression under the race detector, the Python package suite, vet and documentation checks.
Keep [caller evidence](../../architecture/common-entry-dispatch.md#the-records) separate and follow the [testing rules](../../standards/testing.md).
