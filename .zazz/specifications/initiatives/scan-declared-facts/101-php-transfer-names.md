# 101 — PHP transfer names

[Declared facts](index.md) · [Plan](implementation-plan.md#parallel-preparation-for-track-1) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

The [PHP reader](../../../../scan/internal/langphp/deserialization.go)
checks nine function names in one switch arm. Keep one membership
decision for that reader and collect its keys in the PHP rows file.
Preserve every binding check, result and report byte.

Michael owns the project and this T1-9 change. Compare
`scan-declared-facts-101-php-transfer-names` with
`scan-declared-facts-100-js-axios-url-methods` at `a238170fd`.
When selected, [contract 100](100-js-axios-url-methods.md)
was unmerged in [#1099](https://github.com/zazzcode/zazzles/pull/1099).
Both changes add entries at the same place in the dated indexes.
At selection the parent also included the unmerged [#1102](https://github.com/zazzcode/zazzles/pull/1102)
at `a61f413ad`, which registers two Agent readers in
`tools/testselect/docs_test.go` and tests their selection in
`tools/testselect/sample_readers_test.go`.
Neither prerequisite changes the PHP reader.
No separate issue or milestone applies.

Read the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[applicable standards](../../../standards/index.yaml),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[table schema](../../../architecture/declared-facts.md#schema)
and [string transform contract](46-php-string-transforms.md).

## Design

Use `PHPDeserializationTransfers` with an empty
`PHPDeserializationTransfer` row in the existing
`deserialization` family. PHP already belongs to the family.
Only the presence result of `Get` matters. A row says that
the spelling reaches the reader's existing builtin check.
All nine keys take the same path. No shared algorithm, tag,
policy, parser, saved spelling or classification changes.

On the parent, the expressions on line 167 of `deserialization.go`
start at these zero-based byte offsets. Count the opening quote
for a literal and the first letter of the package for a constant.

| Expression start | Name | Spelling owner |
| ---: | --- | --- |
| 6100 | `base64_decode` | `PHPBase64Decode` |
| 6131 | `urldecode` | Literal |
| 6144 | `rawurldecode` | Literal |
| 6160 | `hex2bin` | Literal |
| 6171 | `gzuncompress` | Literal |
| 6187 | `gzinflate` | Literal |
| 6200 | `gzdecode` | Literal |
| 6212 | `stripslashes` | `PHPStripSlashes` |
| 6243 | `trim` | `PHPTrim` |

Reuse the three constants and keep the original order.
The content, string transform and plain call tables answer
different questions. Sharing any of those lookups would
change membership. Keep the separate seven-name guard,
builtin catalog, request arrays, Twig filters and shared
parser decisions intact.

In `phpDeserializationTransfer`, require the module and an exact
function-call node as before. Extract the callee, remove one
leading separator and lowercase the result. Look it up once.
Only a hit reaches the nil and [binding checks](../../../../scan/internal/langphp/deserialization_binding.go).
Keep the explicit root, namespace, declaration and import rules.
Do not check arity. Return the same whole-call evidence or the
original empty result and false.

The PHP reader owns syntax. For each `analysis.Gap` the helper
returns `analysis.Evidence` and a boolean.
The only production caller, `recordDeserialization`, visits gaps
in order. For a matching call it appends evidence and coverage,
then continues. Preserve dependency checks on a miss and all
other gap handling. The caller passes ordered evidence, blockers
and coverage to `parse.SSRFCompleteness`. The shared consumer,
caller and binding helper stay unchanged.

## Checks

1. Verify the nine expressions, symbol definitions, callers,
   multiplicities, offsets, patterns and independent uses on the
   assigned parent. Confirm the inverse restores both production
   files byte for byte. Expect six fewer PHP words and positions,
   from 1,701 at 7,405 places to 1,695 at 7,399.
2. Test all nine helper results directly, including evidence text
   and spans. Check case, root, namespace, local and imported
   names, cross-file binding, unknown names, unavailable module,
   absent or wrong node, nonfunction shapes and argument variants.
   Verify that a bare hit needs binding data while an unknown
   bare name and an explicit root hit leave it unbuilt. Check
   multiple ordered gaps, continuation and fallback at the caller.
   Run `TestPHPTransferNames`, `TestPHPTransferAvailability`,
   `TestPHPTransferOrder`, `TestPHPDeclaredStringNames`,
   `TestDeserializationPHPTransfers`, `TestDeserializationPHPBinding`
   and `TestDeserializationPHPBindingAcrossFiles`. Independently derive
   test identities and require two full runs per reader without skips.
   Detect an omission, stale spelling, same-count substitution,
   neighboring role change and a misplaced or extra read.
3. Use `TestPHPDeserializationTransfers` to check exact membership,
   rejected keys and allocation-free lookup. Add only the new count to `TestDeclaredFactsCount`.
   Run the reader checks and architecture baseline. Expect 115 tables
   and 1,005 entries to become 116 and 1,014. Keep all 879 explanations
   unchanged, including the three independent uses of `trim`.
4. Require equal mode, project identities and byte equality against
   the parent and the cumulative start at `dbc13f08f`. Run
   `TestCompareApplications` on 11 Python, 16 JS/TS and 25 PHP
   in-tree projects. Include `package_folders` throughout.
   Verify both merge orders and the combined reports.
   Check ordered work separately. Use `BenchmarkPHPTransferNames`
   to compare the switch and table on hits and misses. Count membership
   decisions and binding calls by invocation. Measure warm elapsed
   time, CPU, allocations and startup with balanced pairs and
   same-binary controls. Repeat the explicit root case and
   investigate increases before proceeding.

## Files

| Path | Change |
| --- | --- |
| `101-php-transfer-names.md` | New contract in this initiative |
| `index.md`, `implementation-plan.md`, `.zazz/specifications/index.md` | Record the move and review boundary |
| `scan/internal/analysispacks/declared_facts_php.go` | Declare nine keys |
| `scan/internal/analysispacks/declared_facts_php_test.go` | Verify the lookup |
| `scan/internal/analysispacks/declared_facts_test.go` | Add the registry expectation |
| `scan/internal/langphp/deserialization.go` | Replace the membership comparison |
| `scan/internal/langphp/declared_transfer_names_test.go` | New helper and caller tests |
| `scan/internal/langphp/declared_transfer_names_bench_test.go` | New reader benchmark |

## Delivery

**Implementation prompt.** Use the assigned checkout and one
writer. Obtain independent scope review and commit the design.
Commit the tests and benchmark on the original reader, then obtain
an independent original-reader check before changing production.
Expect ten counted files. Revert the layer as a unit.

Stop for a scope change, unresolved cost increase, conflicting
edit or output drift. Repeat affected checks on a new parent.
Keep all existing assertions, goldens, thresholds and CI.
Leave contract 25, item 27, Twig and Track 2 separate. Require
build, vet, ordinary and race tests, documentation and size checks,
green hosted checks and [serial independent reviews](../../../standards/pr-process.md#review-passes-run-in-series)
with separate published outcomes before Ready. Michael approves
and merges.

## Open questions

None on the membership decision.

## Change log

- 2027-01-01 · Record the nine original names and reader boundary.
- 2027-01-02 · Pin the reviewed parent and its inventory for verification.
