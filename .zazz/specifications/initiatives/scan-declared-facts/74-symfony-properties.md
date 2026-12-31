# 74 — Symfony request properties

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

Which properties of a request return a bag of fields? Move only
the seven existing spellings to the PHP declarations. Keep the
[method checks](51-symfony-inputs.md) and each bag's behavior intact.

Michael owns this project and the T1-10 deliverable. Use one branch,
`scan-declared-facts-74-symfony-properties`, from `stage` at
`b4b83d847`, after [#1056](https://github.com/zazzcode/zazzles/pull/1056).
No separate issue or milestone applies. Follow the
[orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[Scan guidance](../../../../scan/AGENTS.md),
[shared design](implementation-plan.md#shared-design) and
[standards](../../../standards/index.yaml).

## Design

Use the existing `input` category. A `PHPSymfonyRequestProperty`
row records membership alone. A request property needs no extra
value because its spelling already identifies the bag. These
unverified rows describe the current reader.

The [PHP reader](../../../../scan/internal/langphp/symfony_request.go)
first checks for the `symfony_request` binding. Keep the compiled
switch and use constants from `phpSymfonyRequestProperties` for its
seven cases. On a hit return a
fresh `phpValue` with just the `symfony_bag` binding and the original
name as driver. Return the zero value and false on any miss. Preserve
case, whitespace and dynamic text. Keep class, object identity,
properties and all other receiver data out of the result.

| Property | Downstream field |
| --- | --- |
| `query` | Query parameter. Also keep projection and the query-only `has` method. |
| `request` | Form field |
| `attributes` | Path field |
| `cookies` | Cookie |
| `headers` | Header |
| `files` | Upload with its own binding, class and field key |
| `server` | Server evidence or a named input according to the key |

In [ordinary PHP](../../../../scan/internal/langphp/class_index.go),
keep request handling before response handling, written fields,
dynamic names and defaults. Response headers still require a tracked
response. In [Twig](../../../../scan/internal/langphp/twig_functions.go),
the application can supply a request. Its properties precede getters
and fields. Methods take a separate path. The `body` bag from
`getPayload` is independent of these properties.

The PHP package owns this syntax and state. The
[pipeline](../../../../scan/internal/pipeline/pipeline.go) calls
[RunWithRegistrations](../../../../scan/internal/langphp/registrations.go)
and passes the `*analysis.AnalysisReport` to
[parse.Assemble](../../../../scan/internal/parse/assemble.go).
It handles `parse.Registrations` separately. No new language check,
dependency, policy or accepted form enters shared code.

The switch retains the original selection cost. A direct map lookup
would need fewer declarations. In two balanced trials it added
about 12 to 13 ns on bound direct reads and 10 ns through Twig.
Check every constant independently against its original spelling
and compare the complete case list with the rows.

## Checks

1. Verify the base, references and both merge orders. Check literals,
   composed names, patterns, folded, qualified and partial uses. Count
   each source string by package, file and byte offset. In PHP and
   shared parsing, 121 strings contain 122 exact word and string pairs,
   124 whitespace matches and 125 lexical occurrences within these
   pairs. Check the 94 distinct package, file, declaration and word
   combinations. Remove only the seven in `symfonyRequestProperty`.
   Retain both shared `query` explanations. Add 70 PHP and 15 shared
   reasons to the [scoped list](../../../../scan/cli/testdata/reader-names-other-meanings.txt).
   Check each remaining explanation by removing it alone. A new
   declaration must fail. A repeat at the same place or a joined
   word can escape this check. Inspect those by hand.
2. Before production edits run `TestRequestProperties`,
   `TestRequestPropertyRead`, `TestRequestPropertyTwig` and
   `TestRequestPropertyDriver` twice on the original reader. Include
   `TestSymfonyInputMethods`, `TestSymfonyInputComparisons`,
   `TestSymfonyInputUploadMethods`, `TestSymfonyInputs`,
   `TestSymfonyOperations`, `TestPHPUploadFacts`,
   `TestAuthorizationGuards`, `TestAddressTrust` and `TestTwigOutput`.
   Compare each name, multiplicity and result twice after the change.
   Exercise every property, near misses, other receivers, competing
   fields, a method and both callers. Check full values, field source,
   container, origin and key. Check upload identity, server evidence
   and query projection independently.
3. Verify the exact rows against independent examples in both directions.
   Require zero lookup allocations on hits and misses. Reverse the
   change and compare all other keys, words and places. Expect 88
   tables and 792 keys to become 89 and 799. Scoped reasons rise from
   610 to 695. PHP keeps 1,701 filtered words at 7,405 places, down
   from 7,412. The grammar filter omits `attributes`.
4. Predict affected cases and unaffected neighbors before exchanging
   drivers, changing a binding guard, dropping a spelling or treating
   a Twig property as a method. Run equivalent controls against each
   reader. Count visits, eligible reads and results separately from
   timing. Detect an extra discarded read even if all visible results
   agree.
5. Follow the [offline comparison decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Run `TestCompareApplications` in equal mode and compare bytes
   for all 25 PHP, 16 JavaScript and 11 Python projects. Check actual
   reach. Measure direct and enclosing paths, misses and allocations.
   Warm each build. Compare elapsed and CPU time in at least 24
   balanced groups with a same-build control. Investigate increases.
6. Run [verification](../../../../docs/contributing.md#verification),
   formatting, builds, vet, documentation checks, both size counts,
   test selection and the full offline suite. Run PHP and analysispacks
   under race detection and the six CLI checks for reader names,
   the collector, one-word scope, table access, compilation and
   architecture. Run `TestNodeModuleCallShapes`,
   `TestOutputLibraryCallShapes` and `TestManyFunctions` without race.
   Verify the hosted checks on the submitted head.

## Files

| Repository path | Change | Purpose |
| --- | --- | --- |
| `.zazz/specifications/index.md` | Modified | Link the change |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Modified | List this contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Modified | Record parent and scope |
| `.zazz/specifications/initiatives/scan-declared-facts/74-symfony-properties.md` | New | Define this change |
| `scan/internal/analysispacks/declared_facts_php.go` | Modified | Own the seven property names |
| `scan/internal/analysispacks/declared_facts_php_test.go` | Modified | Check the keys and allocations |
| `scan/internal/analysispacks/declared_facts_test.go` | Modified | Count the new table |
| `scan/internal/langphp/symfony_request.go` | Modified | Use the declared membership |
| `scan/internal/langphp/declared_request_properties_test.go` | New | Pin the original reader and both callers |
| `scan/internal/langphp/declared_request_coverage_test.go` | New | Compare examples and registered keys |
| `scan/internal/langphp/declared_request_bench_test.go` | New | Measure hits and misses |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Modified | Explain 85 other uses |

## Delivery

Eleven counted files and one fixture. Keep the PHP rows together
in the existing language file used by the names check. Standard
review of receiver precedence, exact membership, separate meanings
and cost. Keep all goldens, existing cases, name checks, dependencies,
CI, tooling plans and Track 2 unchanged. Revert this layer together.

**Implementation prompt.** Independently review the design and
original-reader evidence before moving any names. The lead records
results, opens a draft and follows the
[review process](../../../standards/pr-process.md#review-passes-run-in-series).
Stop for a changed result, unexplained cost, scope conflict or
unresolved decision. Verify Ready and notify Michael after all gates
pass. Michael approves and merges.

## Open questions

None. Use the existing input meaning.

## Change log

2026-12-31 · Checked the two callers and the inventory after the
report merge. Kept properties separate from bag drivers and methods.

2026-12-31 · The original tests now report failures on the affected
subtest even when two drivers are exchanged. Selected the compiled
switch after measuring the lookup and both callers.
