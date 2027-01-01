# 89 — Upload field names in JavaScript and TypeScript

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Source inventory](#source-inventory) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

Keep the two field names a Multer callback can read from an
uploaded file in one place. The callback's field loops visit
`originalname` before `mimetype`. When both become dependencies,
the report lists the MIME type first. Preserve both orders.

Michael owns this T1-10 change. Branch
`scan-declared-facts-89-js-upload-fields` builds on the inventory
in [#1077](https://github.com/zazzcode/zazzles/pull/1077) at
`368bfde7a` on `scan-declared-facts-88-js-web-awaitables`.
Merge [#1070](https://github.com/zazzcode/zazzles/pull/1070),
[#1071](https://github.com/zazzcode/zazzles/pull/1071),
[#1072](https://github.com/zazzcode/zazzles/pull/1072),
[#1073](https://github.com/zazzcode/zazzles/pull/1073),
[#1074](https://github.com/zazzcode/zazzles/pull/1074),
[#1075](https://github.com/zazzcode/zazzles/pull/1075),
[#1076](https://github.com/zazzcode/zazzles/pull/1076), #1077
and this PR in order. Check the parent and cumulative changes
against `stage`. No separate issue or milestone applies.

Follow the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[shared design](implementation-plan.md#shared-design) and
[applicable standards](../../../standards/index.yaml).

## Design

Use a `JSUploadClientField` row under the existing
[input category](51-symfony-inputs.md#decisions).
The key is the exact property name. Use declared constants for
the individual comparisons. Keep one ordered list for the walks.
Compare a fixed pair of those constants with a list built once
from [declared positions](73-php-invocation-order.md#design).
Prefer the simpler version at comparable cost. Prove agreement
between the inventory, the named constants and the actual order.
Avoid per-callback table reads or sorting to construct this list.

- `uploadCallbackOf` still resolves the function, selects the
  second and third parameters, creates both sets and walks the
  body until local names stop changing. Preserve the shorthand
  pattern, assignment and recursive member checks.
- `conditions` still checks the MIME type first, then the
  filename with a literal. Keep the filter's additional results
  after branch tests. `storedName` and `clientName` keep direct
  field, derived value, fixed suffix and final piece checks
  separate. Keep each short circuit.
- `moduleSet.multerDisk` still visits results in source order.
  For each, ask about the filename first. Keep the first direct
  read per field, omit missing reads, sort the retained names
  alphabetically and emit `analysis.Dependency` records with
  unchanged `analysis.Evidence` and transfers.
- `nodeURLUploadOrigin` shares only the spelling of `originalname`.
  It asks for an origin on `file` or `files`. The existing
  `filename` and `name` alternatives, other origins, projections
  and the stored-name path in `nodeInputFacts` stay independent.
  The stored-name path uses the same field suffix. As in
  [contract 83](83-js-log-options.md), share that constant and
  keep the decisions separate. Do not infer a filename from
  membership. Keep property syntax,
  receiver checks, aliases and binding rules in `langjs`.

The JS/TS reader keeps `multerDiskFacts` local. The report holds
`analysis.CandidateUse` records and their `*analysis.InputFacts`.
The [pipeline](../../../../scan/internal/pipeline/pipeline.go)
passes the `*analysis.AnalysisReport` from `langjs.RunWithRegistrations`
to `parse.Assemble` and handles `parse.Registrations` separately.

## Source inventory

In [langjs](../../../../scan/internal/langjs) at `368bfde7a`,
12 literals occupy ten distinct places. Each entry below gives
the one-based line and zero-based byte of the first letter.

| File | Declaration | `originalname` | `mimetype` |
| --- | --- | --- | --- |
| `upload_multer_callbacks.go` | `uploadClientFields` | 20, 567 | 20, 583 |
| `upload_multer_callbacks.go` | `uploadCallback.conditions` | 186, 5973 | 183, 5852 |
| `upload_multer_callbacks.go` | `uploadCallback.storedName` | 212, 6718 and 248, 7931 | 214, 6783 and 248, 7971 |
| `upload_multer_callbacks.go` | `uploadCallback.clientName` | 260, 8404 | — |
| `upload_multer.go` | `moduleSet.multerDisk` | 261, 11075 | 261, 11091 |
| `node_input_facts.go` | `nodeURLUploadOrigin` | 178, 7051 | — |

The shared parser has neither name. Leave the callback and
disk-storage comments, the Python pattern and the examples in
`analysispacks/upload.go` unchanged.

## Verification

1. Pin the parent. Recount both lists and uses outside them.
   Check references, aliases, spellings, repetitions and positions
   independently. Run `TestExpressUpload`,
   `TestExpressRouteChainUploadComments` and `TestSharedNodeURLUpload`
   including their children. Require seven identities twice.
2. Commit the `TestJSUpload` examples and `BenchmarkJSUploadFields`
   before production. Check both fields together and alone,
   misses, case, computed access, wrong receivers, local chains,
   shorthand, callback selection, repeated reads and results,
   condition order, source spans, origins and dependency order.
   Run all selected identities twice without skips on the
   original reader, both alternatives and the submission.
   Predict exact affected and unaffected names for isolated
   changes. Reverse each of the three field loops separately.
   Detect the change before the join even if final sorting hides
   it. Check that repeating a probe also changes measured work.
3. Check exact sorted keys, constants, misses, zero lookup
   allocations and categories. Expect 107 tables and 921 entries,
   including 32 and 273 for JS/TS. Remove two JS words at ten
   places. Retain all 844 explanations. Check each omission,
   stale and new placements, repetitions, neighbors and language
   scope. Reverse existing-file edits to recover the parent.
4. Compare ordered work separately from timing. Verify all
   16 JS/TS, 11 Python and 25 PHP projects in equal mode and by
   bytes across the parent, alternatives, submission, lower
   layers, `stage` and pre-74 baseline under the
   [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Warm every binary. Balance all 24 orders with same-build
   controls. Measure callback and caller costs, allocations,
   startup, elapsed and CPU time. Investigate increases.
5. Run [contributor checks](../../../../docs/contributing.md#verification),
   formatting, builds, vet, offline and race suites, separate
   JS cases, CLI and architecture checks, documentation, selection,
   both size checks, hosted verification and trial merges in
   both orders. Replay published commands from a clean shell.

## Files

| Path | Change |
| --- | --- |
| `.zazz/specifications/initiatives/scan-declared-facts/89-js-upload-fields.md` | This contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Role and delivery |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Contract link |
| `.zazz/specifications/index.md` | History |
| `scan/internal/langjs/declared_upload_fields_test.go` | Field order and consumers |
| `scan/internal/langjs/declared_upload_fields_bench_test.go` | Caller costs |
| `scan/internal/langjs/upload_multer_callbacks.go` | Field list and individual comparisons |
| `scan/internal/langjs/upload_multer.go` | Reuse the field order |
| `scan/internal/langjs/node_input_facts.go` | Share one spelling |
| `scan/internal/analysispacks/declared_facts_javascript.go` | Field role and names |
| `scan/internal/analysispacks/declared_facts_javascript_test.go` | Independent field checks |
| `scan/internal/analysispacks/declared_facts_test.go` | One additive count |

## Delivery

One PR, 12 counted files. Revert as one unit. Preserve earlier
tests, fixtures, goldens, thresholds, standards, skills and CI.
Keep item 27 and Track 2 separate.

**Implementation prompt.** Stay in the assigned checkout. The lead
owns the listed edits and evidence. Use independent scope and
original-reader checks. Stop for competing work, changed behavior,
unresolved cost or owner decision. Follow the
[review process](../../../standards/pr-process.md#review-passes-run-in-series).
Publish and verify reviews and separate outcomes. Tell Michael
the verified Ready state and merge order immediately. He retains
approval and merge.

## Open questions

None.

## Change log

- 2027-01-01 · Pin both upload fields and their visit and emission orders.
