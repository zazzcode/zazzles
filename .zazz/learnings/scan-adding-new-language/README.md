# Adding a language to Code Scan

**Keep the current split. Improve the tests at the boundaries first.** The Java reader could reuse the inventory,
runner order, entry records, report assembly and logging policy. The hardest errors crossed those boundaries.
A runner could handle the right files under the wrong name. A report could lose a file and still pass validation.
Two routes could trade arguments while every count stayed the same.

These are lessons from [runner organization](https://github.com/zazzcode/zazzles/pull/651),
[Java definitions](https://github.com/zazzcode/zazzles/pull/656) and
[Java HTTP and logging](https://github.com/zazzcode/zazzles/pull/664). The [delivery plan](../../project/scan-language-foundation.md)
and [analyzer checklist](../../standards/analyzers.md#bind-another-language) describe how to extend support.

## What Java taught us

### Test the name separately from the work

Swapping the saved Python and PHP names left the dispatch test green. A sorted mixed-language list still contained
both names. Testing each language alone exposed the swap. Use the same mapping for selection names and diagnostics.
Keep scheduling in the pipeline, syntax in each reader and merging in shared assembly.

In the [fourth-runner rehearsal](../../evaluation/runner-ownership.md), moving runner code to a separate file
increased the production files touched from four to five with the same 13 edit sites. We kept the direct change.
The same test of a proposed abstraction worked for [argument containment](../argument-use-containment/README.md).
Keep the shared `parse.HoldsUse` comparison and let each caller supply sorted spans. A callback for building the
index saved no further edits in the trial.

### Check for evidence that disappeared

The first Java draft could lose its runner and thereby skip the check for missing source files.
[Review exposed the omission](https://github.com/zazzcode/zazzles/pull/656#issuecomment-8071197408).
Both [saved readers](../../architecture/saved-results.md#the-two-readers) now check recorded directory listings
against reads and exclusions. A nested file with no concrete method is a useful control. Removing its read must fail
even if there is no definition left to point at it. Preserve legitimate historical exclusions too.

[Listing a Go file](../../../docs/scan/running-scans.md#java-scan-scope-and-coverage) already works.
That says nothing about selecting a Go runner or enabling an analyzer. Java can inventory methods and directly
returned lambdas. Its supported annotated GET and POST handlers can feed [logging](../../specifications/scan/java-logging.md)
directly or through one bounded same-class helper. Coverage remains partial. A syntax-only file can have zero
findings while its code has never been analyzed for a weakness.

### Check who supplied each value

Give two callers different keys, swap their arguments and keep one argument fixed. Compare the entry, call site,
definition, parameter and source span for every transfer. A deliberate caller swap failed with unchanged totals in
[Python](../../specifications/scan/python-call-context.md) and [Java](../../specifications/scan/java-http-context.md).
Keep the helper signature and incoming call with the argument. When decisive evidence exceeds the limit, record a gap.

Reuse the bindings of the current invocation. Repeatedly reading a method's parameters for each logging call made
cost grow quickly. With 256 comments and 256 calls, median allocations fell from 154,985 to 21,600 in three runs of
[`BenchmarkLoggerFormals`](../../../scan/internal/langjava/logging_test.go) after
[the change](https://github.com/zazzcode/zazzles/pull/664#issuecomment-8074091180).
This measures parsing and discovery on one synthetic input. A helper still needs its own bindings.

### Keep the browser separate

[Mixed project tests](../../../scan/internal/pipeline/web_ui_test.go) cover Java, Python and PHP with external
JavaScript or TypeScript in the backend tree or a sibling UI module. Compare browser identities with and without
the backend, then select the backend file alone. Sharing a directory proves neither a template inclusion nor a
client request to a particular handler. Test inline templates separately.

## Recommended improvements before Go

In priority order, these are proposals for the next language.

1. **Make a reusable test for both saved readers.** Start with one real inert CLI bundle. Remove a runner, a nested
   file read and a required source span in separate copies. Require Scan and Agent to reject the same mutations
   and accept the original and the historical unsupported case. Include explicit, mixed and unselected inputs.
2. **Prove shared code and middleware in Java.** Give two routes one helper with two operations. Check that grouping
   preserves each caller's result. Add a registered middleware function and an unrelated function with the same
   name. Distinguish registration, execution and protection. Exercise the same checks for HTTP handlers, GraphQL
   resolvers and gRPC methods as each becomes available. The [common entry model](../../architecture/common-entry-dispatch.md)
   covers all three. Java support here is limited to HTTP.
3. **Try Go file and symbol selection offline.** Use inert packages with alternate build constraints, generated
   files, import aliases, same-named methods on different receivers and an interface with two possible targets.
   Compare a syntax-only reader with a bounded package-aware trial. Record unresolved targets, cost and exact
   spans without downloading dependencies or building the application. Decide the supported subset from the results.
4. **Prove one analyzer through the whole path.** Start with logging. Write its own contract and assign a dedicated
   implementer and an independent reviewer. Trace one input to the operation, offline request preview and saved
   report. Include an unrelated receiver and an ambiguous call. Enable another analyzer only with its own evidence.

For every step, repeat the [offline comparison](../../evaluation/runner-ownership.md#offline-controls) with one,
two and default workers. The organization trial matched 61 fixture reports and 30 request previews totaling
360,738 bytes per worker setting. Five archived pairs matched on 1,841 rows per side. Add Java to the regression
set before Go work. These checks measure compatibility. They leave detection accuracy and model judgments open.
