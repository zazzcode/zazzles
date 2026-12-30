# 48 — PHP file call names

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-30

## Purpose and scope

The PHP reader spells six file function names in seven files. The same
function can have a different role in an ordinary call, a helper summary
or the list used to select functions. A single spelling should serve
each use while the reader retains the distinctions.

Michael owns this independent T1-9 PR to `stage`. The PHP startup lists
of [contract 28](28-php-builtins.md) exist on that base. No separate
milestone or feature applies. Preserve matching, order, arity, binding,
argument slots, roles, evidence and output. Keep every row unverified.
No new operations, rules, model work, changes to the embedded builtin
list or changes to shared parsing.

## Inventory at `6a8ba1cf4`

The ordinary reader groups five names. A separate arm handles
`file_get_contents`. The six share the same startup list.
The production inventory covers quoted strings, including the multiline
list, and patterns in `scan/internal/langphp` and `scan/internal/parse`.

| File and declaration | Keys in scope | Literal uses |
| --- | --- | ---: |
| `calls.go`, `phpFlow.callValues` | `file_get_contents`, `fopen`, `readfile`, `file`, `file_put_contents`, `unlink` | 11 |
| `function_danger.go`, `phpDangerousNames` | All six in the startup list | 6 |
| `path.go`, `phpPathSlots` and `phpPathRole` | All six for slots, the last two for explicit roles | 8 |
| `summary_witness.go`, `phpWitnessSinkFamily` and `phpWitnessBuiltin` | All except `fopen` in both lists | 10 |
| `configured_logging.go`, `phpFlow.plainConfiguredOutbound` | First four | 4 |
| `php_url_open.go`, `phpFlow.phpURLBuiltin` | First four | 4 |
| `authorization.go`, `phpFlow.noteAuthzFile` | `unlink` | 1 |

Of 54 distinct declaration and word pairs, 39 account for the 44 uses above.
Keep the other 15. All concern `file`. The scoped fixture must name each
declaration and explain the word. In PHP these are the Symfony controller
method, two word classifiers, symbol and evidence kinds, configuration
labels, diagnostics and report text. In shared parsing they are the walk
entry kind and explanations about source excerpts. Preserve every prior
entry. Other operations such as `copy` stay in their own comparisons.

### Word comparison

The scoped PHP inventory drops from 1,903 words at 7,831 places to
1,898 at 7,792. Five words disappear. Only `file` remains for the
meanings above. The count of places counts a repeated word once per
declaration. There are no new words or differences in the other four
inventories.

## Implementation decisions

1. In `scan/internal/analysispacks/declared_facts_php.go` use one constant
   per spelling. Register the six keys as `PHPFileCalls` with the
   existing `path` category. Membership is the only shared fact needed by
   the startup list, so the row needs no fields. Follow the
   [category rule](implementation-plan.md#the-tags-one-table-for-each-category).
2. Use the table at startup alongside the existing process names. Use its
   key constants in the other six files so the existing switches and
   comparisons keep their exact positions. Do not add another map read
   per call. Preserve the controller method, separate call arms and the
   helper exclusions. Only `file_put_contents` among the five accepted
   summaries requires two arguments.
3. Update `scan/cli/testdata/reader-names-other-meanings.txt`, the plan,
   both indexes and the
   [architecture](../../../architecture/analysis-packs.md#declared-facts).
   Follow the [design principles](../../../standards/design-principles.md)
   and [testing standard](../../../standards/testing.md).

## Acceptance and execution

1. Add `declared_file_calls_test.go` first. Run `TestPHPDeclaredFile.*`
   and existing path, summary, function selection, stream and logging
   tests twice on the original reader and unchanged on the move. Pin the
   six names, startup membership, bounds, roles, slots, case, qualification
   and misses. Check the old and new source for each consumer.
2. Require six rows in `declared_facts_test.go`. Extend
   `TestPHPBuiltinNames` in `declared_facts_php_test.go` to check
   disjoint keys. Require zero allocations on hits and misses.
   Retain earlier checks, compare scoped words before and after and
   account for each remaining meaning.
3. Follow the [owner's Track 1 decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Require equal mode and identical bytes from `TestCompareApplications`
   across all PHP, JavaScript and Python fixture projects in this checkout.
   Keep the architecture golden unchanged. Alternate warmed builds and
   measure hits and misses. Investigate differences or repeated slowdowns.
4. Check formatting, builds, vet, documentation and size. Run full tests,
   affected race tests and CLI names and architecture under race. Stop
   for scope changes. No open question at start.

## Delivery

Use the assigned checkout root. Read the local initiative log first and
append the baseline, commands, timings and reviews. Push only this feature
branch. Open one draft under the
[review process](../../../standards/pr-process.md#review-passes-run-in-series).
Require all checks above, resolved findings, independent serial reviews,
green CI on the submitted head and a clean comparison before Ready.
Michael retains approval and merge.

## Implementation and review change log

No changes recorded.
