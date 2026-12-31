# 75 — JavaScript and TypeScript logger methods

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

Which methods can be used on each logger? Keep the same answer
for every receiver. Put the names together in the JavaScript
declarations. Keep the [math operation](36-js-independent-results.md)
and the [middleware subset](37-js-model-finders.md) independent.

Michael owns this T1-7 slice. Branch `scan-declared-facts-75-js-logger-methods`
starts at `f026427be` on `scan-declared-facts-74-symfony-properties`
after both reviews of [#1062](https://github.com/zazzcode/zazzles/pull/1062).
The [parent](74-symfony-properties.md) establishes the cumulative
table inventory and the shared list of other meanings. Its PHP
change works on its own. Check the parent and both merge orders
against `stage`. No separate issue or milestone applies.

Follow the [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[Scan guidance](../../../../scan/AGENTS.md),
[shared design](implementation-plan.md#shared-design) and
[standards](../../../standards/index.yaml).

## Design

The lookup key is the exact member name. Each `JSLogMethod` in
`JSLogMethods` under `logging` has three independent membership
flags. A miss leaves all three false. Each unverified row says
which receiver checks apply. No name proves a binding.

| Names | Console | Winston | Pino | Middleware |
| --- | --- | --- | --- | --- |
| `debug`, `error`, `info`, `warn` | yes | yes | yes | yes |
| `log` | yes | yes | no | no |
| `trace` | yes | no | yes | no |
| `http` | no | yes | no | no |
| `silly`, `verbose` | no | yes | no | yes |
| `fatal` | no | no | yes | no |

The [logger reader](../../../../scan/internal/langjs/log_sinks.go)
keeps its identifier and member syntax, shadowing and early exits.
Console still requires an unbound global. A console call can work
without a module set. Other receivers need that set before lookup.
Read the table once. Try Winston before Pino when both apply.
Keep the existing imports, factory calls, child depth, reassignments,
source spans, text and evidence. On a miss keep the zero result.

The last column is a separate decision. Share six spelling constants
with `sensitiveMiddlewareCallees`. That set accepts either a bare
identifier or a member name. Keep its other keys, including
`createLogger`, and its traversal unchanged. Do not derive this
subset from any logger flag.

Preserve the four calls to `logSink`. Ordinary evaluation still
records the existing uses and returns the same unknown result.
The witness compiler asks separately in `nativeSink` and `nativeCall`.
The helper gap check still asks about the binding before its
position fallback. The JavaScript reader owns all six sites,
including the two middleware forms. The
[pipeline](../../../../scan/internal/pipeline/pipeline.go) still
passes the language report to [assembly](../../../../scan/internal/parse/assemble.go)
and handles registrations separately. No shared policy changes.

## Verification

1. Before production edits, independently check the parent, scope,
   references and examples. Run the original reader twice with
   `TestJSLogMethods`, `TestJSLogBindings`, `TestJSLogCallers` and
   `TestJSLogMiddleware`. Include existing logging, binding,
   independent-call and witness tests. Repeat unchanged. Check exact
   identities, multiplicities and outcomes, including misses, case,
   both callers in the compiler, competing roles and source identity.
2. Match all 30 receiver and method pairs, 20 memberships and
   both middleware forms against examples independent of the table.
   Check sorted keys, flags, row identity and zero lookup allocations
   on hits and misses. Predict changed and unchanged cases for
   same-count membership exchanges, a middleware substitution and
   evidence from the wrong source. Verify both readers.
3. Check all ten words by literal, file, offset and declaration.
   At the parent 60 whole occurrences in 60 strings give 54
   declaration and word combinations. Inspect folded, qualified,
   assembled, embedded, pattern and partial uses separately.
   Remove the 20 map places and six middleware places. Of the
   other 28, three `log` explanations remain. Add reasons for 19
   uses of `http`, three of `info` and three of `error`. Remove
   only the stale `consoleMethods` and `winstonMethods` reasons
   for `log`. Confirm each reason and both deletions independently,
   including an unexplained use in another declaration. Check
   repeated and joined words manually.
4. Expect 89 tables and 799 keys to become 90 and 809. The scoped
   list goes from 695 to 718. The JavaScript count goes from 2,921
   words at 18,331 places to 2,915 at 18,305. Only `debug`, `fatal`,
   `silly`, `trace`, `verbose` and `warn` disappear. Reverse the move
   and compare the original inventories and all unrelated code.
5. Follow the [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Use equal mode and compare bytes for the 16 JavaScript, 25 PHP
   and 11 Python in-tree projects. Match project identities.
   Record reach, lookups and receiver work per call outside timing.
   Where two map reads become one, verify each result and every
   binding attempt. Distinguish offsetting work with equal totals.
   Measure hits, misses, enclosing calls and allocations. Warm
   builds and compare elapsed and CPU time in at least 24 balanced
   groups with a same-build control. Investigate increases.
6. Run [verification](../../../../docs/contributing.md#verification),
   formatting, builds, vet, the full offline suite, documentation,
   both size counts, selection and hosted checks. Include race
   coverage of affected packages and the six CLI checks for names,
   collection, one-word scope, language ownership, file compilation
   and architecture. Run `TestNodeModuleCallShapes`,
   `TestOutputLibraryCallShapes` and `TestManyFunctions` separately
   without race detection.

## Files

| Repository path | Change | Purpose |
| --- | --- | --- |
| `.zazz/specifications/index.md` | Modified | Link the change |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Modified | List this contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Modified | Record parent and scope |
| `.zazz/specifications/initiatives/scan-declared-facts/75-js-logger-methods.md` | New | Define this change |
| `scan/internal/analysispacks/declared_facts_javascript.go` | Modified | Declare the ten methods |
| `scan/internal/analysispacks/declared_facts_javascript_test.go` | Modified | Check every flag, spelling and lookup cost |
| `scan/internal/analysispacks/declared_facts_test.go` | Modified | Count the table |
| `scan/internal/langjs/log_sinks.go` | Modified | Share one lookup per eligible call |
| `scan/internal/langjs/path_chain.go` | Modified | Reference six constants |
| `scan/internal/langjs/declared_log_methods_test.go` | New | Pin memberships and binding evidence |
| `scan/internal/langjs/declared_log_callers_test.go` | New | Exercise every caller and the middleware subset |
| `scan/internal/langjs/declared_log_bench_test.go` | New | Measure selection on parsed calls |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Modified | Account for 25 other uses and two removed places |

## Delivery

Twelve counted files and a fixture. Standard review of overlapping
memberships, binding order, evidence, work and scope. Keep the
existing row file per language. Leave all other library names,
factories, imports, format handling, analysis rules, goldens, CI,
dependencies, item 27 and Track 2 unchanged. Revert this slice
together.

**Implementation prompt.** Check the design and original tests
independently before moving names. The lead owns the draft,
[reviews and outcomes](../../../standards/pr-process.md#review-passes-run-in-series),
verification and notification. Stop for a changed result, unresolved
cost, scope conflict or owner decision. Verify Ready on GitHub and
notify Michael in merge order. Michael approves and merges.

## Open questions

None. Use the existing logging family.

## Change log

2026-12-31 · Recounted the ten spellings and three receiver subsets
on the reviewed parent. Kept middleware membership separate because
that reader also asks about bare names.
