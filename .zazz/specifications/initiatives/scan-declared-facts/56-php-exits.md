# 56 — PHP named exits

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-30

[Scope](#scope) · [Design](#design) · [Checks](#checks) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Scope

Apply [contract 54](54-control-flow.md) to the names the PHP reader
uses for termination. Keep every existing path, including response and
call handling. Each operation needs its current key form. Michael
approved the category `control_flow` for names a reader uses to decide
whether execution can continue. This inventory describes the reader.
It makes no claim about the behavior of a PHP version.

Michael owns this T1-9 deliverable on `scan-declared-facts-56-php-exits` after the
JavaScript and TypeScript exit roles. Base this on the reviewed [#1028](https://github.com/zazzcode/zazzles/pull/1028)
at `4f43e002f` with 61 tables and 568 rows. No issue or milestone.
Follow the [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md), [Scan guidance](../../../../scan/AGENTS.md)
[shared design](implementation-plan.md#shared-design) and applicable [standards](../../../standards/index.yaml).

Search case-insensitively for both names in non-test Go and text files
at the top of `scan/internal/langjs`, `langphp`, `langpy`, `langjava`,
`analysispacks` and `parse`. At `4f43e002f`, 296 key and line pairs in
71 files include six exact PHP `die` literals and five `exit` literals.
All eleven stand at distinct places. Check split, partial, folded,
qualified and pattern uses. Word parts like “bodies” and internal labels
such as `branch_exit` have different meanings. The JavaScript property in
`NodeProcessExit` has a different owner.
Neither key is in a registered PHP exit table. The separate
[builtin vocabulary](../../../../scan/internal/langphp/php_builtins.txt)
includes `die()` and `exit()`. Keep that vocabulary unchanged.

## Design

Declare `PHPExitCall` with two membership rows in
[declared_facts_php.go](../../../../scan/internal/analysispacks/declared_facts_php.go).
Ask the same question for an already prepared key. Keep the name for
the narrower bare form in a shared key constant. Never widen that
comparison to both names. Use the existing table type. Prefer a direct
read when performance is comparable. If a compiled check proves
necessary in real callers, keep constants and membership together in the rows file. Check agreement in
both directions, including a key in the predicate alone.

| Existing consumer in `scan/internal/langphp` | Names | Behavior to preserve |
| --- | --- | --- |
| [authorization_guards.go](../../../../scan/internal/langphp/authorization_guards.go) · `phpFlow.authzExits` | Both | Select the body and last statement, retain earlier returns, trim one leading namespace separator then lowercase. No extra builtin check. |
| [branch_responses.go](../../../../scan/internal/langphp/branch_responses.go) · `phpExitCall` | Both | Function call only, lowercase function field. Keep namespace spelling. |
| [branch_responses.go](../../../../scan/internal/langphp/branch_responses.go) · `statementResponse` | Both | Same lowercased key. Return a successful empty result or a response for the first argument with its original span. |
| [control.go](../../../../scan/internal/langphp/control.go) · `phpFlow.terminatingCall` | Both | Single expression, lowercase callee and separate builtin check. |
| [calls.go](../../../../scan/internal/langphp/calls.go) · `phpFlow.callValues` | Both | The existing qname removes one leading separator and stays case-sensitive here. Preserve earlier dispatch and the empty result before helper lookup. |
| [page_maps.go](../../../../scan/internal/langphp/page_maps.go) · `phpFlow.mapCode` | Only bare `die` in the expression test | Keep `EqualFold`, child selection, the preceding `phpExitCall` and the syntax steps. |

The PHP reader owns the syntax. It asks the analysis packs package
only about membership. Keep `analysis.BranchResponse`,
`phpValue` and the steps sent to `parse.MapCode` unchanged.

Keep `exit_statement` and other grammar names in the reader. The parser
has separate paths in page maps, statement reading, branch responses,
authorization exits and deserialization guards. A syntax label cannot
supply evidence that a call lookup ran. In the current grammar, a
standalone `exit($a);` is syntax. Inside `return exit($a);` the child
is a real call. Use that child to check the call predicates directly.
Do not claim that the expression statement path ran on that input.

## Checks

1. Trace all six consumers with Go references. Establish the parser's
   actual node kinds on the original reader for bare names, empty
   arguments, arguments with a value, case variants, leading separator,
   namespace member and method forms. Identify which reach each
   comparison. Check each name independently at each site. Keep any
   unreachable branch intact. Record a source
   comparison for that branch and which parser result prevents entry.
2. Before production edits run independent reader cases. Repeat unchanged
   twice on the original production overlay and the submitted code. Check
   exact response, span, return value, termination, path step and builtin
   decisions. Separate a syntax exit from a named call. Include a nonempty
   input for an empty result where the fallback could agree by accident.
   Check methods, non-calls, local definitions and ordinary fallthrough.

   | Decision | Distinguishing observation on a parsed example |
   | --- | --- |
   | Last statement | Check that no earlier skip decides the result. Compare one leading separator with a namespace and with an unrelated statement after the call. |
   | Stop collecting responses | Follow the call with an echo, without a return. Check both the response sequence and whether collection stops. |
   | Write a response | Check the success flag even with no arguments. Compare a literal and an unresolved first argument and require their exact spans. A working stop can hide a missing response. |
   | End the expression | Check the single call child, the direct predicate, statement reading and branch rejection. For a shadow check confirm the function really exists under the lowercased key in the module index. A variable with that name has no effect. |
   | Call result | Put a dependency in the argument and in the aggregate. Check an empty result against unresolved fallback evidence and a retained dependency on a miss. Keep helpers out of this probe. Separately verify that a real local helper does not intercept an exact match. |
   | Path step | Check the bare expression and a longer name, then the wrapper around a call and its child. The bare comparison asks about first child text. It adds no node-kind test on that child. |
3. In ignored source overlays change each comparison in isolation.
   Require a failing assertion and a passing neighbor for every reachable
   comparison. Show a count-preserving substitution, a bare-name error
   and an altered normalization rule. Vary the bare form separately
   from the shared question. A parsed `exit_statement` already leaves
   by syntax. If no expression child can spell `exit`, prove the
   narrower key from source and change it in an overlay to break the
   bare `DiE` result. Do not manufacture a parser result.
4. Check exact membership against independent names, misses and zero
   allocations. Match the keys to positive reader examples. Preserve all
   earlier rows. Require 62 tables, 570 rows and eleven removed places.
   Expect 1,788 PHP words at 7,560 places, other inventories unchanged.
   Require the five scoped checks
   and architecture baseline without any new exceptions.
5. Follow the [offline comparison agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Rebuild parent and submitted code with identical tests. Check binary
   identities, test and project names. Compare all 25 PHP, 16 JavaScript
   and 11 Python projects byte for byte and in equal mode. Measure
   representative callers including the larger dispatch and project
   workloads. After warmup use at least 24 paired groups balanced across both orders
   and same-build controls. Report paired differences and percentages,
   allocations, elapsed and CPU. Investigate increases. Stop for changed
   output or unexplained cost. Attribute every series to a verified build.
6. Require formatting, both builds, vet, documentation checks, both sizes,
   test selection, full offline tests, affected race runs, scoped race
   checks and separate non-race proofs. Preserve CI, goldens, thresholds
   and existing expectations. Extend the registration count and PHP
   lookup tests for the new rows. No downloads, external samples or live models.

## Delivery

Estimate 14 counted files. Include this specification and two indexes,
the plan, five reader files, three pack files and two new reader test
files. Independent contract review precedes code. Record execution in
the [initiative log](../../../standards/agent-execution.md#execution-records).
Use a draft with the existing-test warning and fresh independent
[reviews](../../../standards/pr-process.md#review-passes-run-in-series)
with published outcomes. The lead verifies the submitted and integrated
results and confirms Ready on GitHub. Michael approves and merges.
Revert this layer as one unit. No migration.

## Open questions

No new category. Framework roles and the separately planned analyzer in
item 27 are outside this change. Keep Track 2 and #921 on hold.

## Implementation and review change log

The independent contract review separated the stop decision from the
response value and the text of a bare expression from a syntax exit.
Require a result for each reachable name in every comparison. The
recount on the reviewed JavaScript parent added twelve text matches
across the six directories. The eleven PHP places stayed the same.
