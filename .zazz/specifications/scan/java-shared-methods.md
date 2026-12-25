# Shared Java methods in logging reports

When two HTTP handlers reach logging operations inside one helper, show the helper once in shared code. Keep
the argument and outcome of every caller. A developer can then see what to fix in one place and which inputs
reach it. This adds enclosing methods to [Java logging](java-logging.md) in the existing
[HTTP context](java-http-context.md). It enables no new entry kind or analyzer.

## Boundaries and decisions

Read [function ownership](../../architecture/saved-results.md#function-around-an-operation),
[shared code](../../architecture/saved-results.md#shared-code), [the two readers](../../architecture/saved-results.md#the-two-readers),
[the middleware decision](../../learnings/report-shared-code-middleware/README.md#verdicts),
[the logging rules](../../../docs/scan/analysis/sensitive-data-logging.md#rules) and
[the standards index](../../standards/index.yaml). Follow [language binding](../../standards/analyzers.md#bind-another-language)
and [the delivery plan](../../project/scan-language-foundation.md#java-analyzer-rollout).

- Use the shared function identity. Two uses of a helper can have the same operation and different arguments.
  The method declaration owns the operation. The invocation owns the argument transfer. A name alone identifies neither.
- Follow the Python, PHP and JavaScript adapters in asking `parse.AttachFunctions` about operations while the
  syntax is available. Java releases one tree at a time. Limit the input to the uses just emitted for that file,
  retain only rows and merge once. Repeatedly indexing all earlier entries or sorting the growing table per file
  would add work for unrelated files. Do not retain trees, reparse files or add a language switch to the readers.
- Keep `parse.HoldsUse`, classification, report version, existing IDs, exact requests, selection and incomplete
  coverage. Preserve historical reports with no function reference. A route may be an HTTP handler, GraphQL
  resolver or gRPC method. The present Java reader proves only the supported HTTP dispatches. Handing a function
  to a framework establishes no route execution. Middleware registration and the two additional Java protocols
  need separate evidence and contracts. Do not infer them here.

## Scope and review

One PR against `stage`, estimated 7–11 counted files. Roll back the PR as a unit. Keep production work in
`scan/internal/langjava`. Use the same checkout. The logging implementer owns the new enclosing-method adapter
and tests. The lead owns `operation_function.go`, its benchmark caller in `logging_test.go`, the final merge, the specification and index, and the
[architecture page](../../architecture/saved-results.md#function-around-an-operation) and
[coverage page](../../../docs/scan/detection-capabilities/sensitive-data-logging.md#java-handlers).
The pipeline tester owns `scan/internal/pipeline/java_shared_test.go`. The saved-report tester owns
`agent/cli/scan_java_shared_test.go` and, only for sharing the inert bundle helper, `agent/cli/scan_java_http_test.go`.
Keep tests in those packages. No shared production edits, schema changes, fixtures from applications or new dependencies.

## Acceptance and tests

1. **Method identity.** Start with a failing `TestJavaEnclosingMethod` in `langjava`. Build inert Java source using
   the imports and logger helpers in that package. Check a direct call and repeated calls from two handlers
   to the same private helper. Require the full method's byte range, file digest, qualified class and method
   name and `analysis.FunctionID`. Include UTF-8, CRLF, two classes with a method of the same name, unsupported
   overloads and an unsavable label. Check the same qualified label in two files in a mixed run. No invented row when ownership is unknown. The route listing, files
   with no uses and rejected syntax must acquire no references.
2. **Grouping.** In `TestJavaSharedMethod` use the existing pipeline web fixtures. Two callers reach one helper.
   One argument reaches the first log site from both callers, another reaches a second site from just one.
   Check one shared function card, both operations and the exact caller-to-argument associations. Reverse the
   callers and test a wrong association at equal totals. Select one route and require only its records and no
   shared card for one owner. Check a sibling browser script and browser-only selection. Run with one, two
   and default workers. Compare existing use and invocation IDs and logging request bytes against the base.
3. **Persistence.** In `TestJavaSharedReceipts`, generate an inert CLI bundle. Have Scan and Agent accept the
   valid report and its manifest. Check the saved function, card and caller identities. Reject invalid function
   references, wrong revision and orphan rows in both readers. Retain the existing historical pair controls.
   Exercise the shared report and export tests with no change to saved evidence.
4. **Cost and compatibility.** Check one lookup per distinct operation and reuse for repeated callers, with
   no lookups on unrelated files. Compare increasing synthetic file counts and record costs in the run log.
   Run focused tests, race on changed packages, repository tests, vet, format, documentation and size checks.
   Require strict equality on the four inert predecessor languages, compatible saved pairs and unchanged
   request previews. Keep failed trials. No application changes, builds, live model calls or baseline rewrites.

## Execution and sign-off

Start from the recorded base. Load the local language foundation run log and the [test rules](../../standards/testing.md#9-evidence-expected-on-a-pr).
Write the tests first. Add the Java classifier, attach the file's new uses before tree close, then combine function
rows through `analysis.AnalysisReport.MergeFunctions` before finalizing entries. Check both readers and the mixed run
before documenting support. Stop on any reader disagreement, lost caller evidence, changed request or scope growth.
The lead records the experiment, review fixes and restart point in the local run log. Only the review loop may mark
the verified draft ready. The owner merges.

**Implementation brief.** Work only on your assigned files. Return the failing control, the smallest working
change, observed results and limits to the lead. Leave shared changes to the lead. No open design question blocks
the initial test.

- [ ] All four criteria have evidence and no unrelated output changed.
- [ ] Independent review and CI pass on the final revision. Human acceptance remains with the owner.

## Implementation and review change log

- 2026-12-25. Initial contract for the owner's request to account for Java shared code and preserve route context.
- 2026-12-25. Call-site inspection found a second caller in the logging benchmark. Include its error check
  in scope and check that the final merge keeps distinct files with the same method name. Estimate unchanged.
