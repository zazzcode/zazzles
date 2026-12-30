# 36 — JavaScript independent results

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-29

## Purpose and scope

The JavaScript and TypeScript reader repeats the same receiver and method
test in ordinary flow, callable summaries and witness compilation. The
three readers must keep distinguishing `Date.now()` from methods on a
Date instance, and an imported module from an unrelated object.

Michael owns the project and this deliverable. This is one independent
T1-6 PR to `stage` after [contract 22](22-js-module-operations.md).
There is no separate milestone or feature. Keep the rows unverified.
Preserve the resolution kind, shadowing and reassignment rules, argument
and receiver evaluation, cache behavior, evidence and report bytes.
Leave method-only tables, other categories and behavior changes for their
own decisions.

## Inventory at `6a8ba1cf4`

In `scan/internal/langjs/call_effects.go`, `jsIndependentResults` contains
53 distinct methods in seven groups. Count by the receiver key already
produced in `call_index.go`.

| Receiver | Methods | Example |
| --- | ---: | --- |
| `module:os` | 15 | `hostname` |
| `module:config` | 2 | `get` |
| `builtin:JSON` | 1 | `stringify` |
| `builtin:Math` | 13 | `max` |
| `builtin:Date` | 2 | `now` |
| `builtin:Date#instance` | 19 | `getTime` |
| `sequelize_model` | 1 | `count` |

For each row, search the Go string literals of `langjs` and `parse`,
including multiline lists and patterns, with the
[scoped collector](../../../../scan/cli/reader_names_test.go).
All 53 methods and seven keys occur in the declaration above. The three
lookups are in `flow.independentCall`, `summaryWalker.call` and
`jsWitnessCompiler.nativeCall`. Outside the table the collector finds
100 declaration and method pairs. Two repeat the same member of
the same API. `configured_logging.go` reads `config.get` and
`express_access.go` matches `Math.random`. The call index also spells
the model receiver directly. The 98 other
matches are enumerated by file, declaration, method and meaning in the
[scoped list](../../../../scan/cli/testdata/reader-names-other-meanings.txt).
They cover 93 uses in the reader and five in shared parsing. These
include ordinary English, property names and unrelated library calls.

A separate search for qualified strings found seven occurrences of
`JSON.stringify`. These compare the full text of a callee in
`code_constraints.go`, `configured_logging.go`, `document_operand_checks.go`,
`flow_calls.go`, `log_classes.go`, `log_content.go` and `xss_protection.go`.
Keep those full-name comparisons in the T1-9 inventory. They do not
consume this resolved receiver table.

### Word comparison

Compared the sorted `langjs` lists from `TestReaderNames` before and
after. The count falls from 3,012 distinct words to 2,973, with 39
removed and none added. The places counted fall from 18,693 to 18,622.

The 39 removed words include 38 methods and one receiver label.

- `UTC`, `arch`, `ceil`, `cpus`, `endianness`, `exp`, `floor`, `freemem`
- `getDate`, `getDay`, `getFullYear`, `getHours`, `getMilliseconds`,
  `getMinutes`, `getMonth`, `getSeconds`, `getTime`
- `homedir`, `loadavg`, `networkInterfaces`, `now`, `platform`, `pow`,
  `release`, `sequelize_model`, `sqrt`, `stringify`, `tmpdir`
- `toDateString`, `toISOString`, `toLocaleDateString`, `toLocaleString`,
  `toLocaleTimeString`, `toTimeString`, `toUTCString`, `totalmem`,
  `uptime`, `userInfo`, `valueOf`

The other 15 methods break down as follows. Thirteen are still counted.
The grammar excludes `sign` and `type` from both counts. All 15 still
have a separate use in the reader. The scoped list above explains the
whole-word matches individually. Patterns and parts of literals can
also keep a word in the count without triggering that check.

| Method | Why the word remains in the reader |
| --- | --- |
| `abs` | Internal label for an absolute directory |
| `count` | Prisma method, Sequelize suffix in `query_shape.go` and prose about limits and operands |
| `get` | Other APIs, HTTP verb and getter syntax, including the patterns for Next.js headers in `next_practice.go` and the views setting in `xss_templates.go` |
| `has` | Collection membership, a Next.js condition, messages and a presence pattern in `path_guards.go` |
| `hostname` | URL properties and configuration, including suffixes in `redirect_guards.go` and `redirect_normalization.go` |
| `log` | Logger methods, messages and the ID prefix in `log_access.go` |
| `max`, `min` | The `zodTypeOnlyRule` pattern in `path_guards.go` matches string length constraints. Neither has a scoped whole-word match. |
| `random`, `round` | Adjective describing a fresh value and noun for a loop iteration |
| `toJSON`, `toString` | Model serialization and text conversion on other receivers or by last name |
| `trunc` | Substring of a call name in `query_shape.go` |
| `sign`, `type` | Token signing, model fields, annotations, response types and messages |

The six module and builtin labels contain punctuation and are outside
the word count as full keys. Flow still builds those keys from bindings.
The standalone method word `stringify` occurs only on the base. The full callee `JSON.stringify` is a separate word on both builds.

## Implementation decisions

1. Follow the [category rule](implementation-plan.md#the-tags-one-table-for-each-category).
   An independent result means the call reads no request source of its
   own. Show this definition in the PR. Add `independent_result` in
   `scan/internal/analysispacks/declared_facts.go`. The existing method
   table moves to `declared_facts_javascript.go`. Since each method
   currently occurs on one receiver, index by method and keep the exact
   required receiver on its row. The reader in `langjs` calls
   `analysispacks.JSIndependentResults.Get` and compares the
   `Receiver` field of the returned `JSIndependentResult` with the
   resolved receiver. This permits one map read without
   allocating or concatenating a key. If two receivers ever need the
   same method, revisit the key before adding the second row.
2. Keep binding in the reader. Use one test on the call resolution for
   the three accepted kinds and the receiver and method pair. Preserve
   the cache read and write in flow, the read without filling in
   `callable_summary_scan.go` and fresh resolution in
   `js_summary_witness.go`. Share the three repeated spellings above.
   Leave the distinct decisions of those consumers intact.
3. Update the [architecture](../../../architecture/analysis-packs.md#declared-facts),
   the plan and both indexes. Follow the [design principles](../../../standards/design-principles.md)
   and [testing standard](../../../standards/testing.md).

## Acceptance and execution

1. Before product edits, add `declared_independent_test.go` in the
   JavaScript reader. Check every pairing of the seven receivers and
   53 methods through the original reader, plus misses, case, kind and
   binding controls. Exercise all three readers, actual arguments,
   the two shared method spellings and the model label. Run focused
   tests twice and repeat them unchanged on the move.
2. In `scan/internal/analysispacks/declared_facts_test.go`, preserve all
   counts and adapter checks in `TestDeclaredFactsCount`. Require 53 rows
   and reject a collision between the new category and any family.
   In `scan/internal/analysispacks/declared_facts_javascript_test.go`,
   add `TestJSIndependentLookupAllocatesNothing` to require zero lookup
   allocations for a hit, a receiver mismatch and a missing method.
   Run `TestReaderNames` with the original scope. Account for each
   unrelated use in `scan/cli/testdata/reader-names-other-meanings.txt`
   by package, file, declaration, word and meaning. Compare the word
   inventories.
3. Apply the [owner's Track 1 decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Require equal mode and identical report bytes for every in-worktree
   PHP, JavaScript and Python fixture in `TestCompareApplications`.
   Keep the architecture golden unchanged. Time alternating warmed builds
   and benchmark the changed reader for hits and misses. This evidence
   covers no external applications.
4. Check formatting, both builds, vet, documentation, size, full ordinary
   tests, affected race tests and the CLI names and architecture tests
   under race. Keep both JavaScript proof tests in the non-race run.
   Investigate any difference or repeatable slowdown. Stop for changes
   of scope. No open questions at start.

## Delivery

Implement from the assigned checkout root. Read the latest local run log
first and append the baseline, commands, timings and reviews there. Push
only this feature branch. Open one draft following the
[review process](../../../standards/pr-process.md#review-passes-run-in-series).
Ready requires all four checks above, resolved findings, independent serial
reviews, green CI on the submitted head and a clean comparison. Michael
retains approval and merge.

## Implementation and review change log

- 2026-12-29 · [First review](https://github.com/zazzcode/zazzles/pull/975#issuecomment-8209508745).
  Clarified the category comment, named both existing test files and the
  row crossing the package boundary, and recorded the word comparison.
  Matching and acceptance criteria are unchanged.
