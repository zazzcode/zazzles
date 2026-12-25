# PHP reader layout

The PHP reader has three production files above the [size guidance](../../standards/code-structure.md#2-file-size-thresholds).
Value collection takes 1,038 lines, call evaluation 1,116 and SQL text recording 727. The owner wants these
responsibilities separated before further Java work. One PR against `stage`, 14–16 counted files on
`scan-php-reader-layout`. This change can land independently of the [Python layout](https://github.com/zazzcode/zazzles/pull/667).

## Scope and implementation

Read [code structure](../../standards/code-structure.md#3-contextual-splitting), [testing](../../standards/testing.md),
[argument containment](argument-use-containment.md) and the [standards index](../../standards/index.yaml).
Three implementers each own one group under `scan/internal/langphp`. The lead owns the [specification listing](../spec-index.md),
architecture references, integration and verification. Keep the existing package and one traversal.

1. Keep the collection walk and value placement in `value_uses.go`. Move binding and receiver helpers to
   `value_bindings.go` and registration call facts to `value_call_facts.go`. Remove the private `runValueUses`
   wrapper used only by `registrationFactsOf`. In `value_uses_test.go`, open the PHP set, defer close, collect uses and query
   the same definitions with the empty span before the trees close. Preserve the public collection path.
2. Keep argument evaluation, native call handling and the order of hooks in `calls.go`. Group instance and static
   dispatch and construction in `call_methods.go`. Group project helper expansion, its work limits and named
   callback execution in `call_helpers.go`. Update [call bounds](../../architecture/evidence-and-claims.md).
3. Keep the per-run state, statement identity, contract precedence and call hook in `sql_text_record.go`. Separate
   PHP text reconstruction in `sql_text_pieces.go` from record and excerpt output in `sql_text_emit.go`. Update
   the [SQL architecture map](../../architecture/query-judgment.md).

Do not change call resolution, work limits, filtering, evidence, shared helpers, analyzer policy, fixtures or
saved results. Keep the existing long dispatch functions intact so the layout change can be checked mechanically.
Changing the decisions inside those functions would require a separate behavioral contract.

## Verification and acceptance

1. Compare each original production file with its resulting group using Go's `go/parser` and `go/format`.
   Sorted non-import declarations including bodies must match after excluding comments and the one private
   wrapper. An in-memory change to a returned value or work limit must fail the comparison. Confirm each new
   group is below 700 lines per file, `parse.HoldsUse` stays shared, and no registration assertion changes.
2. Run `go test -count=1 ./scan/internal/langphp ./scan/internal/parse ./scan/internal/pipeline ./scan/cli` on
   both pins. Include registration and entry filtering, callback dispatch, method bounds, prepared statements,
   duplicate suppression and negative SQL cases. Run `TestArgumentUseContainment` in `langjs`, `langpy` and
   `langphp`. Run `go vet` and `go test -race` on the PHP and parse packages on the new head.
3. Follow [the application comparison guide](../../../docs/contributing.md) with the same four inert PHP,
   Python, JavaScript and TypeScript folders on both pins. Run `TestCompareApplications` in `./scan/cli` with
   separate outputs and require equality against the base with `ZAZZLES_COMPARE_EQUAL=1`. No sample runs,
   model calls or refreshed reference results.
4. Keep both CLI guard tests checking all collector sources after the split. In `scan/cli/value_uses_test.go`
   and `scan/cli/registrations_test.go`, include production siblings of the value and registration collectors.
   Verify a temporary framework name in a moved PHP comment fails both guards and removal restores green.
5. Check formatting, whitespace, documentation links, `docguard`, `mdlint` and `prsize` with and without the
   PR body. Require independent review and green CI on the final comparison. The owner merges. Revert this
   PR alone to restore the previous layout.
