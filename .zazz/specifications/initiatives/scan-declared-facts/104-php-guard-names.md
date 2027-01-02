# 104 — PHP guard names

[Declared facts](index.md) · [Plan](implementation-plan.md#parallel-preparation-for-track-1) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

The [PHP reader](../../../../scan/internal/langphp/deserialization_guards.go)
chooses between two existing results for a bound function name.
Put those seven choices in one typed table. Keep every binding
decision, result, evidence position and report byte unchanged.

Michael owns this T1-9 change on `scan-declared-facts-104-php-guard-names`.
Compare with `scan-declared-facts-103-js-process-state-calls` at
`8f940c443`. At selection [103](103-js-process-state-calls.md) in
[#1123](https://github.com/zazzcode/zazzles/pull/1123) was Ready and
unmerged. Its January 2 entries precede this one in both dated
indexes. It includes [100](100-js-axios-url-methods.md) in
[#1099](https://github.com/zazzcode/zazzles/pull/1099) and
[#1102](https://github.com/zazzcode/zazzles/pull/1102), also Ready
and unmerged. None changes the PHP reader. No milestone or separate
issue applies.

Read the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[standards index](../../../standards/index.yaml),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[table schema](../../../architecture/declared-facts.md#schema),
[digest names](34-php-digests.md) and [typed mail roles](72-php-mail-arguments.md).

## Design

A bound name selects one of two assignments during a tree walk.
The existing `deserialization` family already includes PHP. Declare
`PHPDeserializationGuards` there with a `PHPDeserializationGuard`
value per spelling. Use two nonzero constants for the two arms.
The reader continues to assign the existing `analysis` constants.
The zero value on a miss leaves the previous result alone.

On the parent, each expression occurs once in this switch. These
zero-based byte offsets start at the package name or opening quote.
Keep the order in the [PHP rows](../../../../scan/internal/analysispacks/declared_facts_php.go).

| Line | Offset | Name | Key | Existing assignment |
| ---: | ---: | --- | --- | --- |
| 187 | 6549 | `hash_hmac` | `PHPHashHMAC` | `DeserializationIntegrity` |
| 187 | 6576 | `hash_equals` | Literal | `DeserializationIntegrity` |
| 187 | 6591 | `sodium_crypto_auth_verify` | Literal | `DeserializationIntegrity` |
| 189 | 6671 | `md5` | `PHPMD5` | `DeserializationUnkeyedHash` |
| 189 | 6693 | `sha1` | `PHPSHA1` | `DeserializationUnkeyedHash` |
| 189 | 6716 | `hash` | `PHPHash` | `DeserializationUnkeyedHash` |
| 189 | 6739 | `crc32` | `PHPCRC32` | `DeserializationUnkeyedHash` |

Reuse the five constants from contract 34 directly as keys here.
Its account table answers a different question and includes
`password_hash`. Leave it, the call index, summary and Twig subsets,
shared parser, transfer check and all other roles alone. A single
presence flag would lose the two results. Two tables would repeat
the decision on the same key. The existing switch is the baseline.

The other direct uses of the five constants in `langphp` stay in
`calls.go:264–265`, `sql_facts.go:16,181`, `configured_logging.go:34`,
`recovery_delivery.go:136,139,142,153` and `password_hash.go:34,36,53`.
Leave the separate literal labels and methods in `security_fields.go:364`,
`recovery_delivery.go:231,233`, `sql_facts.go:120,182` and
`password_hash.go:190` alone. The two literal keys in the switch
occur once each in PHP and never in shared parsing. Add no names
there. Keep the rows together in the existing large PHP file.
The collector expects one rows file per language.

In `phpDeserializationGuard`, start with `DeserializationFormat`.
Keep that result on an absent module or node. Keep the existing
`NodeAt` call and `phpWalk` traversal, visiting each node before its
named children. Skip noncalls and skip further callee work after
integrity. Continue the walk. Require a non-nil callee and the
existing [builtin check](../../../../scan/internal/langphp/deserialization_binding.go)
before trimming one leading separator and folding case. Only then
look up the name once. Even an unknown bare name can build the
lazy binding index. Leave rooted, qualified, imported, local and
cross-file names, dynamic forms and argument handling unchanged.
An unkeyed result survives a miss and can be replaced by integrity.

The only production caller is
[`recordDeserialization`](../../../../scan/internal/langphp/deserialization.go).
It pairs each `analysis.Evidence` with its context index and appends
an `analysis.DeserializationControl` with the returned string.
Keep guard collection, order, indices and all later processing
unchanged. PHP owns this syntax and binding. No other language,
classification, saved label or shared rule changes.

The [pipeline](../../../../scan/internal/pipeline/pipeline.go)
takes a `*analysis.AnalysisReport` from
[langphp.RunWithRegistrations](../../../../scan/internal/langphp/registrations.go)
and passes it to [parse.Assemble](../../../../scan/internal/parse/assemble.go).
The report carries `[]analysis.CandidateUse`. The pipeline handles
`parse.Registrations` separately.

## Checks

1. Verify the inventory, offsets, multiplicities, definitions,
   callers and independent uses. Reconstruct the original reader
   from the rows and restore both production files byte for byte.
   Expect two fewer PHP words and positions, from 1,701 at 7,405
   places to 1,699 at 7,403. Preserve all 879 scoped explanations.
2. Before implementation run `TestPHPGuardNames`, `TestPHPGuardOrder`
   and `TestPHPGuardControls` against the original reader. Exercise
   every name separately, both result orders, misses after a hit,
   nested and repeated calls, unavailable evidence, mixed case,
   alternate argument counts, lazy bindings, shadowing and imports.
   Compare exact control order and context indices at the caller.
   Include `TestDeserializationPHP`, `TestDeserializationPHPGuards`,
   `TestDeserializationPHPBinding`, `TestDeserializationPHPBindingAcrossFiles`
   and the three `TestPHPDeclaredDigest` tests. Independently derive
   identities and require two complete runs per reader with no
   skips. Preserve raw event order. Only `TestDeserializationPHP`
   iterates a map of subtests. Require its 23 IDs once each within
   that group, passing in the order started. Compare this group by
   ID across runs. Compare every other sequence in order.
   Catch a same-count role swap, omission, stale spelling,
   lost precedence, premature lookup, extra read and reordered controls.
3. Add only the new count to `TestDeclaredFactsCount`. Expect
   116 tables with 1,008 entries to become 117 with 1,015.
   `TestPHPDeserializationGuards` checks exact names, values,
   misses and zero lookup allocations. Repeat `TestDeclaredCategories`,
   `TestReaderNames` and `TestArchitectureBaseline`. Preserve all existing tests and goldens.
4. Compare ordered visits, binding attempts, decisions and results
   separately from timing. Use `BenchmarkPHPGuardNames` to compare
   the switch and table. Measure warm elapsed time, CPU, allocations
   and initialization with balanced pairs and same-binary controls.
   Investigate increases. Require exact identities and bytes in
   `TestCompareApplications` equal mode on 11 Python, 16 JS/TS and
   25 PHP in-tree projects against the parent and `dbc13f08f`.
   Include `package_folders`, both merge orders and combined reports.

## Files

Resolve bare filenames within this initiative. Modify existing
files unless marked new.

| Path | Change |
| --- | --- |
| `104-php-guard-names.md` | New contract in this initiative |
| `index.md`, `implementation-plan.md`, `.zazz/specifications/index.md` | Record the move and review boundary |
| `scan/internal/analysispacks/declared_facts_php.go` | Declare the seven keys and their two values |
| `scan/internal/analysispacks/declared_facts_php_test.go` | Check the lookup independently |
| `scan/internal/analysispacks/declared_facts_test.go` | Add one count |
| `scan/internal/langphp/deserialization_guards.go` | Replace only the name comparison |
| `scan/internal/langphp/declared_guard_names_test.go` | New helper and caller tests |
| `scan/internal/langphp/declared_guard_names_bench_test.go` | New reader benchmark |

## Delivery

**Implementation prompt.** Use the assigned checkout and one writer.
Obtain independent scope review and commit the design. Commit the
original-reader tests and benchmark and obtain independent verification
before changing production. Expect ten counted files. Revert the layer
as one unit. Stop for output drift, unresolved cost, a scope change or a
conflicting edit. Repeat affected checks on a changed parent.

Keep contract 25, item 27, Twig, PHP function resolution and Track 2
separate. Require build, vet, ordinary and race suites, documentation
and size checks, green hosted checks and [serial reviews](../../../standards/pr-process.md#review-passes-run-in-series)
with separate published outcomes before Ready. Michael approves and merges.

## Open questions

None on the seven existing choices.

## Change log

- 2027-01-02 · Record the two guard results and the order of the reader checks.
