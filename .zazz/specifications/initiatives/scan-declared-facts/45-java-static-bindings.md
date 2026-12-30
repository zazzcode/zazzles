# 45 — Java static binding names

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-30

## Purpose and scope

The Java reader uses two method names in both early call comparisons
and the operation readers. Each binding also names a separate method
that supplies a receiver or argument. Keep those supporting names with
the appropriate operation. Keep the decision about how calls bind
inside the reader.

Michael owns this T1-8 deliverable. It uses [typed tables](20-python-command-calls.md)
and the [scoped check](22-js-module-operations.md) on `stage`. It requires
no unmerged code, separate feature or milestone. Preserve exact names,
case, receiver resolution, qualification, arguments, evaluation order,
control flow, diagnostics, evidence, report bytes and model behavior.
Keep both rows unverified. No new matching rule or language support.
Shared parser tables and receipt checks are outside the change.

## Inventory at `6a8ba1cf4`

Search all production strings in `scan/internal/langjava` and
`scan/internal/parse`. The [invocation reader](https://github.com/zazzcode/zazzles/blob/6a8ba1cf4/scan/internal/langjava/invocation.go)
compares `exec` in `visit` and `nestedCall`, and `readString` in
`nestedCall`. The remaining uses are in these two files.

| File | Declaration | Spellings |
| --- | --- | --- |
| `command.go` | `recordCommand`, `commandGap` | `exec` in the comparison and both messages |
| `command.go` | `commandBinding`, `commandUse` | `getRuntime`, `java.lang.Runtime` and `Runtime.exec` |
| `path.go` | `recordPath` | `readString`, `of`, `Files`, `Path` and the prefix `java.nio.file.` |
| `path.go` | `pathGap`, `addPath` | `readString` in both messages and `Files.readString` in the record |

Only `exec` and `readString` are keys. Neither occurs as a key string
in the shared helpers. The word `of` occurs in ordinary prose as well.
The separate `Path` in `scan/internal/parse/path_claims.go` belongs
to the mixed-language table `pathTransformKinds`. Preserve it for
the T1-11 decision. Leave references, explanatory prose and independent
receipt checks intact.

### Word comparison

The Java reader goes from 463 words at 1,741 places to 454 at 1,726.
The seven declaration and word pairs for the two keys leave the reader.
The other seven removed words are `Files`, `Path`, `Files.readString`,
`Runtime.exec`, `getRuntime`, `java.lang.Runtime` and `java.nio.file`.
The factory comparison no longer quotes `of`. This word remains in
prose such as the parameter message in `http.go`. There are no additions.
Other readers and shared helpers are unchanged.

## Implementation decisions

1. In `scan/internal/analysispacks/declared_facts_java.go` declare
   `JavaCommandMethods` and `JavaPathMethods` with separate row types
   under `TagCommand` and `TagPath`. Use the existing
   `scanreceipt.JavaRuntimeLibrary` constant for the runtime class.
   Use one package constant for the path catalog and reader prefix.
2. In `scan/internal/langjava` use key constants for the comparisons
   and messages, including the three comparisons in `invocation.go`.
   Load each row once at startup. Match the getter and factory only
   in their existing contexts. A helper spelling alone does not
   select a row. Keep the original order of the two class checks.
3. Update the [architecture](../../../architecture/analysis-packs.md#declared-facts),
   plan and both indexes. Follow the [design principles](../../../standards/design-principles.md)
   and [testing standard](../../../standards/testing.md).

### Why the shared catalog names the Java package

The `JavaReadStringContract` case in [`PathContract`](../../../../scan/internal/analysispacks/path.go)
names the Java package that supplies the two classes. Each language's
package names differ. Common path data alone cannot identify the
library for a contract ID. The catalog must supply the same reference
data to consumers that do not read Java source. The existing
`JavaRuntimeContract` case of [`CommandContract`](../../../../scan/internal/analysispacks/command.go)
already takes its class from the receipt package. Reuse that value
in the row without changing registration or selection. Neither name
establishes a binding. The reader still resolves it. Under
[principle 2](../../../standards/design-principles.md#2-one-rule-for-every-programming-language),
equivalent evidence, reference data, policy and model answers retain
the same decisions, confidence, limits, reasons, ordering and
recommendations.

## Acceptance and execution

1. Run `TestJavaCommand*` and `TestJavaPath*` in the original
   reader and both catalog selection tests twice before the move.
   Repeat unchanged. Compare all substituted values, including the
   diagnostic text, and account for the full reader word delta.
2. Add the two counts in `scan/internal/analysispacks/declared_facts_test.go`.
   In `declared_facts_java_test.go` check each key, each field, the
   package name, missing names, case and zero lookup allocations.
   Keep the scoped test and its fixture unchanged.
3. Measure both existing repeated-call benchmarks against base.
   Compare the [approved Track 1 evidence](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182)
   for 52 projects and 80 additional servlet controls with warmed
   paired timings and report byte equality. These controls cannot
   replace the original reader tests for the affected methods.
   Keep architecture goldens intact. Use no external projects.
4. Check formatting, both builds, vet, documentation, size, full
   ordinary tests, affected packages under race, CLI names and
   architecture under race and the separate non-race proof tests.
   Investigate differences and repeatable slowdowns before delivery.
   Stop for scope changes. No open questions at start.

## Delivery

Use the assigned checkout only. Read and append to the local initiative
log. Record commands, evidence, timing and reviews. Publish only this
feature branch as a draft to `stage`. Follow the
[review process](../../../standards/pr-process.md#review-passes-run-in-series).
Ready requires all four checks above, independent serial reviews, resolved
findings, green CI on the submitted head and a clean comparison. Michael
retains approval and merge.
