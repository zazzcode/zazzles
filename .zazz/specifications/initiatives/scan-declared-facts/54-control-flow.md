# 54 — Control flow and Python exit calls

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · [Design decision](../../../proposals/declared-facts-roles.md) · 2026-12-30

[Purpose](#purpose) · [Design](#design) · [Acceptance and evidence](#acceptance-and-evidence) · [Delivery](#delivery) · [Open questions](#open-questions) · [Implementation and review change log](#implementation-and-review-change-log)

## Purpose

Michael requested a reusable addition to Track 1, an implementation,
tests, architecture and user documentation and guidance for Scan agents.
This T1-9 slice gives the two Python consumers one answer about membership.
Preserve the behavior of each consumer and all previously registered tables.
No issue or milestone applies.

Work on `scan-declared-facts-54-control-flow`, one branch and one pull
request above [contract 53](53-python-framework-calls.md)
([#1016](https://github.com/zazzcode/zazzles/pull/1016)). Start only after its
review. Check the live comparison and use the merged parent if available.
The comparison starts at `03cf22946`. The inventory agrees with `03cf22946`.

Follow the [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design),
[scoped check](22-js-module-operations.md#d-6--the-names-test-and-a-name-of-one-word),
[architecture](../../../architecture/analysis-packs.md#declared-facts)
and matching [standards](../../../standards/index.yaml).

## Design

### Category and role

Michael chose `control_flow` for names the reader uses to decide whether
execution can continue. A category organizes the inventory. The
`PythonExitCall` row answers only whether a qualified call belongs to the
set this reader treats as ending a path. No independent verification of
library behavior is implied. An empty row carries membership. The
[existing table](../../../../scan/internal/analysispacks/declared_facts.go)
needs no new field, interface, loader or dispatch by tag.

Keep one typed declaration in `declared_facts_python.go`. Both readers use
one membership decision after their own call to `pythonFlow.qualified`.
Try a direct table read first. Compare it with one shared compiled predicate
using the same key constants. A compiled predicate is justified by a
repeatable improvement in an actual caller with no loss on the other
beyond measured variation. If selected, keep the predicate beside the
rows, test every key independently and check agreement in both directions.
No second list of literal spellings. Each membership check allocates zero.

Keep category validation outside the lookup. Use a test-only set of
explicit cross-family tags including all existing ones. Retain the family
collision, unknown category, adapter, row identity, name and count checks.
An unknown tag needs a decision. A test must reject a family passed off as
a cross-family category. Preserve the exact expected counts of the earlier
tables. Check shared category values against `^[a-z]+(_[a-z]+)*$`. Reject empty
components, capitals and punctuation. Family tags continue to use the
catalog spelling. Keep `token.IsExported` for Go row names.

### Inventory and decisions to preserve

Search the top-level production Go and text files of `langpy`, `langjs`,
`langphp`, `langjava`, `parse` and `analysispacks` under `scan/internal`
for each key, including case-insensitive substrings. On the parent,
eight key and line pairs occupy two lines, eight literals at eight
places. No earlier table owns any of the four names.

| Qualified key | Expression statement | Call inside a collected guard |
| --- | --- | --- |
| `flask.abort` | Counts as an exit | Look for its import |
| `werkzeug.exceptions.abort` | Counts as an exit | Look for its import |
| `sys.exit` | Counts as an exit | Look for its import |
| `fastapi.HTTPException` | Counts as an exit even in the bare call form | Look for its import |

- In [guard_lang.go](../../../../scan/internal/langpy/guard_lang.go),
  replace the `pythonExitCalls` map use in `pyAlwaysExits`. Keep the
  statement kind, short circuit, block walk, return, raise and complete
  branch checks. Keep resolution and shadowing in Python. A bare call
  to the exception constructor is a description of current reader
  behavior. A change to it requires separate authorization.
- In [path_guards.go](../../../../scan/internal/langpy/path_guards.go),
  replace only the membership switch in `pythonPathGuards`. Keep the
  original callee root, module import node, source span, kind, order and
  deduplication by start byte. An independent return can make this walk
  run even when a name misses. Do not require the call itself to prove
  that the guard ends the path.

## Acceptance and evidence

1. Before production edits run the new reader tests on the original code.
   Repeat unchanged on both builds. Exercise each key as an expression and
   in an already collected guard. Include aliases, shadowing, a wrong
   module, unknowns, bare and raised forms, a non-call, two calls sharing
   an import and distinct imports. Assert the exact declarations, order
   and spans, including two roots from one import statement. Preserve a
   guard on a membership miss. Check an incomplete
   and a complete branch. In ignored overlays change one reader at a time.
   Preserve the other result and a passing neighbor. A count-preserving
   substitution must fail the matching test. Verify the actual qualified
   keys of independently written positive examples for each consumer.
   After the move check each set against the registry in both directions.
   Show that adding a fifth key without either example fails. A compiled
   alternative must reject even an extra switch-only key.
2. Check all four registered names against an independent list, exact
   hits and misses, allocation count and any compiled predicate. Test
   category handling with valid, malformed, colliding, unknown and
   unsupported combinations. Preserve the other 57 tables and 556 rows.
   Expect 58 tables and 560 rows, 1,500 Python words at 6,623 places.
   Check all eight removals and unchanged inventories elsewhere. Keep
   the five names and ownership tests in their existing scope and the
   architecture baseline unchanged.
3. Check the pattern against two existing JavaScript roles with shared
   names (`map`, `sort`, `slice` and `push`) and the Java request
   method table. Distinguish a known method
   from the receiver that makes it relevant. Use current code and tests,
   including the 80 servlet controls. Describe a future Go reader's
   binding requirement without adding support. Add the [Scan agent guide](../../../../scan/AGENTS.md),
   [architecture guidance](../../../architecture/analysis-packs.md#declared-facts)
   and a [user example](../../../../docs/scan/how-it-works/static-analysis.md#the-general-rule-first).
   Explain the existing naming rule, roles, fallback and manual review
   for split names and aliases. Link the general detection standard.
   Verify links and run the documented checks from tracked files alone.
   Describe current reader treatment in both consumer comments. Show
   the definition as a schema table in the architecture guide, followed
   by the four names, both consumers and the path from alias to decision.
   Verify the four language examples and links against their declarations.
   Keep the complete inventory in code and in verification evidence.
4. Use the [offline comparison agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Rebuild parent and head with identical tests. Check executable identity,
   selected names and project IDs. Require direct byte equality and equal
   mode on all 25 PHP, 16 JavaScript and 11 Python projects. Compare both
   real callers and project workloads in isolation after warmup, at least
   24 paired groups in both orders with same-build controls. Report
   allocation, elapsed time, CPU, paired changes and percentages. Explain
   any increase and uncertainty. Stop for unexplained cost or changed output.
5. Check formatting, both builds, vet, documentation, both size counts,
   test selection, full offline tests, affected race checks, the scoped
   CLI checks with race and the separate non-race proofs. Preserve
   existing test expectations, goldens, exceptions, thresholds, selection
   and CI. No external applications, downloads or live models.

## Delivery

Estimate 18 counted files including the proposal and index, this
contract, both specification indexes, the plan, architecture and [table definitions](../../../architecture/declared-facts.md), user guide,
Scan agent guidance, the shared tag and Python rows, two consumers and
tests. After independent contract review, commit the contract first.
Record execution and evidence in the initiative log
under the [execution rules](../../../standards/agent-execution.md#execution-records).
The previous layer works independently. Revert this layer as a unit to
restore both membership lists. No backfill, schema change or migration.

Use a draft and [fresh independent reviews](../../../standards/pr-process.md#review-passes-run-in-series).
Keep the existing-test warning. The lead checks the submitted and
integrated comparisons and confirms Ready on GitHub after all gates.
Michael retains approval and merge.

## Open questions

None for these four names. Each new cross-family meaning needs its own
decision. The [separate analyzer](implementation-plan.md#enforcement-by-an-analyzer)
remains planned and held. No Track 2 work.

## Implementation and review change log

2026-12-30. Michael chose the shared category and specific role. Added
the cross-language checks, project guidance and real-caller comparison
after the design discussion.

Independent contract review showed a missing fifth name could pass
the original examples. Require both sets of cases to match the rows.
A single import can supply two roots. Check the identity of its source
declaration and preserve a separate test for two distinct imports.

The owner requested a schema table, then chose one worked example
and four language examples with source links in place of a second
complete inventory. Link the guide from the architecture overview.
That brings the estimate from 17 to 18 files. The pilot uses one
direct lookup. The compiled variant had a small advantage on the
statement benchmark within the observed same-build variation.

[Review one on #1017](https://github.com/zazzcode/zazzles/pull/1017#issuecomment-8240092610)
identified a missing case for declaration identity. Hold the resolved
key fixed. Calls through aliases b, a, b retain the declarations for
b then a when the imports are separate, and one declaration when they
share a statement. Keep the earlier examples unchanged. Identify each
benchmark build and verify both new examples on the compared readers.
