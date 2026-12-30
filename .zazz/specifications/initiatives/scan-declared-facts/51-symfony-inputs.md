# 51 — Symfony request, bag and upload method names

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-30

## Purpose and scope

A Symfony request and an uploaded file both have a `getContent` method.
Only the receiver tells the reader whose content it is. Give the method
spellings one owner. Keep those receiver checks in PHP.

Michael owns the project and this T1-10 deliverable. One PR on
`scan-declared-facts-51-symfony-inputs` follows
[contract 50](50-php-callbacks.md) in the PHP rows file, its registration
tests and the indexes. Compare with the reviewed parent,
[#1007](https://github.com/zazzcode/zazzles/pull/1007) at `0ab3115f3`.
After it merges, verify the inventory again on current stage. The parent is usable on
its own. No separate milestone or feature applies.

Read the [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design),
[scoped names](22-js-module-operations.md#d-6--the-names-test-and-a-name-of-one-word),
[architecture](../../../architecture/analysis-packs.md#declared-facts)
and the relevant [standards](../../../standards/index.yaml).

## The inventory

In `scan/internal/langphp/symfony_request.go`, `phpFlow.requestCall`
has 39 distinct quoted case labels. Three identify receivers and six
are drivers. Keep these identifiers, all origin labels and the seven
properties in `symfonyRequestProperty` in their present roles.

| Receiver | Methods |
| --- | --- |
| Request | `getPayload`, `toArray`, `getContent`, `get`, `getUri`, `getRequestUri`, `getPathInfo`, `getQueryString`, `getSchemeAndHttpHost`, `getHost`, `getClientIp`, `getClientIps`, `getMethod`, `isMethod` |
| Bag | `get`, `getString`, `all`, `has`, `getInt`, `getBoolean`, `getDigits`, `getAlpha`, `getAlnum`, `getEnum` |
| Uploaded file | `getClientOriginalName`, `getClientOriginalExtension`, `getClientMimeType`, `getContent`, `guessExtension`, `getMimeType`, `getPathname`, `getRealPath` |

The 32 memberships give **30 distinct methods**. Both the request and
bag accept `get`. The two uses of `getContent` also remain separate.
Do not extend a result on one receiver to any other receiver.

**Search record.** Check each spelling in the PHP reader, shared parser
and declaration package, including case variants, patterns, comments
and embedded lists. No existing PHP row owns these keys. Count uses
in the original comparison as follows.

| File | Method literals to replace |
| --- | --- |
| `symfony_request.go` | 38 in `requestCall` including the second checks of `getString`, `getInt`, `getDigits`, `getBoolean`, `guessExtension` and `getMimeType`. Three in `symfonyMethodCondition` for `isMethod` and `getMethod`. |
| `authorization_guards.go` | Six. `addressExpr` compares `get` and the two lowercased client IP methods. `storedGetter` excludes both IP methods. `requestSide` uses a case-insensitive comparison with `get`. Keep the original tests of bare names, even where the code has no Symfony binding. |
| `upload.go` | Twelve lowercased comparisons. `symfonyUploadFacts` uses the original name, original extension and guessed extension. `symfonyUploadNameCall` uses the original name. `symfonyUploadTypeTest` and `symfonyUploadControlMethod` each use both MIME names and guessed extension. `symfonyUploadFinalExtension` uses the original and guessed extension. Keep `client_extension` as a label. |

The other whole-word uses need **21** scoped entries in 19 declarations.
They cover eleven `get`, nine `has` and one `all`. The [list](../../../../scan/cli/testdata/reader-names-other-meanings.txt)
records package, file, declaration, word and reason for each. Keep every
existing entry and both scope checks. Require each new place to have
the unrelated meaning below.

| Reason | Declarations |
| --- | --- |
| Getter prefix | `storedGetter`, `writesComparedField`, `phpInputName`, `phpRequestName`, `twigScope.property` (both `get` and `has`) |
| Word of a possible operation or container | `phpLogOrigin`, `namedFile`, `namedHTTPRequest`, `namedRedirect` (both `get` and `has`), `phpNamedWords`, `phpSQLRawWord` |
| Word in a message | `unclassified`, `propertyRead`, `emitConfig`, `doctrineSQLCall`, `recordPicker.commit`, `recordValues`, `held`, `phpFullGap` |

A scoped exception covers the word throughout its declaration.
`phpNamedWords` has two `get` literals for one entry. A literal added
beside the prefixes in `twigScope.property` would also pass. Verify
every occurrence in the diff, including the seven lowercased forms
which have no row of their own. Keep the four existing entries in
`parse` for `logParts` and `AttachSQLTextSource`. After moving the literals,
the PHP inventory should fall from 1,824 words at 7,621 places
to 1,790 words at 7,571 places. Recount if the parent changes.

Leave upper-case HTTP verbs and containers, the `phpGetterCall` pattern,
comment examples and unrelated names alone. Make no Twig code change.
Both the ordinary method reader and the Twig property reader call
`requestCall`. Both must retain their behavior.

## Decisions

1. Use the existing `input` category. Declare the private
   `phpSymfonyInputMethods` table in `scan/internal/analysispacks/declared_facts_php.go`
   with named empty row `PHPSymfonyInputMethod`. The table records
   membership only. All rows remain unverified. Keep method names out
   of the builtin index and free-function disjointness check.
2. Export only constants required by the three reader files. Keep the
   compiled cases and comparison order. Preserve the exact spellings in
   the table. Declare the seven already folded forms beside them and
   test their correspondence independently. Do not normalize a new
   input, substitute a broader membership test or add a per-call lookup.
3. Keep evidence, receiver and argument checks, bindings, transfers,
   configuration, model inputs, reports and evaluation unchanged.
   Update the plan, both indexes and architecture. Make no change to
   existing results, goldens, CI, dependencies or the names collector.

## Acceptance and test strategy

1. In [the new PHP reader tests and benchmarks](../../../../scan/internal/langphp/declared_symfony_inputs_test.go)
   pin the 32 receiver and method pairs,
   returned values, origins, keys and transfers on the original reader
   first. Test swapped and unknown receivers, case, query-only `has`,
   `all` on the allowed and excluded bags, file restrictions and the
   two method conditions. Compare `getMethod` on both sides and
   include an unbound receiver. Require a Twig method to select
   the field while a property with the same name does not.
   Pin bare `get` against `getString`, a known and unrelated address
   key, the two client IP exclusions and the generic getter prefix.
   Pin both direct and saved upload MIME calls, distinct sources
   and keys, the client name and extension in `pathinfo`, and the
   existing metadata and extension checks. Swapping the two MIME
   comparisons must fail even with a correct registration.
   Run these and `TestSymfonyInputs`, `TestSymfonyOperations`,
   `TestPHPUploadFacts`, `TestAuthorizationGuards`, `TestAddressTrust`
   and `TestTwigOutput` including `TW-16` twice before and twice
   unchanged after. Reverse all 59 substitutions and imports to
   recover the original files.
2. Add one inventory count in `declared_facts_test.go`. In
   `declared_facts_php_test.go` require the exact independent set,
   the seven folded spellings and zero allocations for hits and misses.
   Substitute one key without changing the count and require failure.
   Run `TestReaderNames.*`, compare place and word sets, and prove
   the behavior in the same declaration and in a different declaration
   with a temporary test. Check that no new method comparison hides
   in the recorded exceptions.
   Show all additive changes to tests and the list in the PR warning.
3. Apply the [in-worktree evidence decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Keep `TestArchitectureBaseline` unchanged. Run
   `TestCompareApplications` in equal mode and compare bytes directly
   on the 25 PHP, 16 JavaScript and 11 Python fixture projects. Check
   the benchmark selection and warm both builds. Measure method dispatch,
   an enclosing call and the projects in at least 24 alternating pairs,
   with same-build controls. Report allocations, units and paired
   differences. Investigate increases before proceeding.
4. Run formatting, builds, vet, documentation, both size checks,
   the full offline suite, affected race checks, CLI names and
   architecture under race and the separate non-race proofs.
   Keep the existing test selection and limits.

## Execution and delivery

Follow the [execution standard](../../../standards/agent-execution.md#execution-records).
Record original evidence, changes and review outcomes in the initiative
run log. Use only the assigned checkout and the reviewed parent.
Stop for a changed result, unexplained slowdown or unresolved scope.

**Implementation prompt.** After independent contract review, follow the
criteria in order. Verify the original reader before modifying it.
The lead coordinates edits, verification, a single feature branch and draft,
then [independent review](../../../standards/pr-process.md#review-passes-run-in-series)
and any repairs. The lead marks Ready and reads the state back only
after all proof, reviews and gates pass. Michael approves and merges.

## Open questions

None. The owner approved the framework meanings. This move uses
an existing category.

## Implementation and review change log

2026-12-30 · Initial count from the PHP methods and their other consumers.

2026-12-30 · Independent contract review traced the Twig call to
`TestTwigOutput/TW-16`. It found that the original test list did
not distinguish the two MIME comparisons or both operand orders.
Added those checks before implementation.

2026-12-30 · [Pass one](https://github.com/zazzcode/zazzles/pull/1009#issuecomment-8235023307) found that a saved
method result could satisfy a direct upload assertion. Give the file
an earlier source with no method result. Vary source and key separately.
Require the direct case alone to lose its result without the file class.
Check bag drivers separately from the explicit receiver misses.
