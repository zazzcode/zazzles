# 34 — PHP digest calls

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-29

## Purpose and scope

The same six function names occur across ten PHP reader files. A change to a
list of helpers can easily miss a separate list inside a multiline string.
Put each spelling in one place and show which consumers share each subset.

Michael owns the project and this deliverable. This is one independent T1-4
PR to `stage` after [contract 30](30-php-predicates.md). The call index and
all six names already exist on that base. No milestone or separate feature
applies. The invariants are unchanged matching, binding, argument handling,
evidence and report bytes. Keep the rows unverified. Other functions, method
names, algorithm labels, changes of behavior and model work are out of scope.

## Inventory at `6a8ba1cf4`

Search production Go files of `scan/internal/langphp` and `scan/internal/parse`
for each spelling, including longer strings and patterns. The ten files below
are in the PHP reader. Shared parsing has no matching function name.

| Reader file | Existing builtin names or subset |
| --- | --- |
| `calls.go` | `md5`, `sha1`, `hash`, `hash_hmac`, `crc32`, `password_hash` all carry the combined argument dependencies as `non_content` |
| `summary_witness.go` | Only `md5` and `sha1`, both unary |
| `twig_given.go` | Only `md5` in the multiline text list |
| `sql_facts.go` | `md5` and `sha1` in the plain list and unary native calls |
| `account_plain.go`, `security_fields.go` | `password_hash` |
| `configured_logging.go` | `hash_hmac` |
| `deserialization_guards.go`, `password_hash.go` | All except `password_hash` |
| `recovery_delivery.go` | `md5`, `sha1`, `hash` and `hash_hmac` |

Keep the `hash` method in two declarations, the `hash` operand label in two
declarations, the `password_hash` claim kind and the two algorithm strings
in `hashOutputBits`. Record their exact scopes in
`scan/cli/testdata/reader-names-other-meanings.txt` under
[contract 22](22-js-module-operations.md#d-6--the-names-test-and-a-name-of-one-word).

## Implementation decisions

1. Add six key constants and `PHPDigestCalls` in
   `scan/internal/analysispacks/declared_facts_php.go`. Use the existing
   `account` family for this group of account functions under the
   [category rule](implementation-plan.md#the-tags-one-table-for-each-category).
   Give `PHPDigestCall` just two flags, `Witness` and `TwigText`.
2. Extend the startup indexes of [contract 28](28-php-builtins.md) for
   unary summaries and Twig. Only the two unary helpers enter the call
   index. Keeping the six keys in the existing result switch avoids a
   slower summary lookup for the other four. Retain one map read at each
   site. In the other seven files use the constants directly so each
   consumer retains its argument and binding checks.
3. Explain the distinction between a key and an unrelated label in
   [the architecture](../../../architecture/analysis-packs.md#declared-facts).
   Register this contract in the plan and both indexes above. Follow the
   [design principles](../../../standards/design-principles.md) and
   [testing standard](../../../standards/testing.md).

## Acceptance and execution

1. Add `declared_digests_test.go` in the PHP reader first. Run
   `TestPHPDeclaredDigest.*` twice on the original reader and unchanged
   after the move. Pin all six names, misses, unary and Twig subsets,
   plain operands, dependency sources, transfers, case, qualification,
   local declarations and empty calls. Repeat the existing password,
   recovery, logging, guard and SQL tests on both versions.
2. Implement the rows and consumers above. Extend `TestPHPBuiltinNames`
   and add a zero-allocation hit and miss check in `declared_facts_php_test.go`.
   In `declared_facts_test.go`, `TestDeclaredFactsCount` must require exactly six
   new rows in one table. Preserve every existing expectation. Run
   `TestReaderNames` and compare remaining words with the base.
3. Apply [the Track 1 decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Require equal mode and byte equality in `TestCompareApplications` across
   all PHP, JavaScript and Python fixture projects in this checkout and an
   unchanged golden for `TestArchitectureBaseline`. Alternate warmed builds
   on the same inputs and benchmark the changed lookup. External samples
   are outside this comparison.
4. Verify both builds, vet, formatting, docs, size, full ordinary tests,
   affected race tests and CLI names and architecture under race. Stop on
   drift, repeated slowdown or a scope decision. No open questions at start.

## Delivery

Implement only this contract in the assigned checkout from its root. Read
the latest local initiative run log first and append the baseline, commands,
measurements and reviews there. Push only the feature branch. Open one draft
with the [required review process](../../../standards/pr-process.md#review-passes-run-in-series).
Ready requires all four checks above, resolved findings, independent serial
review, green CI on the submitted head and a clean comparison. Michael
retains approval and merge.

## Implementation and review change log

The first implementation indexed all six results. The digest summary
benchmark showed a repeatable cost for nonmembers of the unary set.
Restricting the startup entries to the two members removed that cost
in a controlled comparison. The scope, criteria and checks are unchanged.
