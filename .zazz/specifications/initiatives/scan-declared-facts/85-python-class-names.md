# 85 — Python decorators and base classes

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Source inventory](#source-inventory) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

Keep the Python reader's choice of method and the arguments it
receives. A decorator may let the reader follow the original body.
A base class may supply the method, contribute fields or leave
the reader unsure. Preserve each decision separately.

Michael owns this T1-9 change. Branch
`scan-declared-facts-85-python-class-names` starts at `4d0eb0ea3`
on `scan-declared-facts-84-morgan-formats`. The inventory and
scoped fixture extend [#1073](https://github.com/zazzcode/zazzles/pull/1073).
Merge [#1070](https://github.com/zazzcode/zazzles/pull/1070),
[#1071](https://github.com/zazzcode/zazzles/pull/1071),
[#1072](https://github.com/zazzcode/zazzles/pull/1072), #1073
and this change in order. Check every parent and the cumulative
diff against `stage`. No separate issue or milestone applies.

Follow the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[shared design](implementation-plan.md#shared-design) and
[applicable standards](../../../standards/index.yaml).

## Design

Use the existing [name_resolution](60-java-object-methods.md)
category for names that affect the definition a reference can
select. Use three typed tables with empty rows in the
[Python declarations](../../../../scan/internal/analysispacks/declared_facts_python.go).
All 13 old values are true. Three modules belong to both module
sets. The sets differ on `contextlib` and `enum`.

| Role | Exact key | Used by |
| --- | --- | --- |
| `PythonKeepingMark` | Decorator spelling | `keepsCode` on the written name and the qualified name |
| `PythonKeepingModule` | First component of the qualified decorator | `keepsCode` after both exact misses |
| `PythonPlainBaseModule` | First component of the qualified base | `baseOf` twice in separate cases and `owner` |

Follow the [role decision](../../../proposals/declared-facts-roles.md).
As in [64](64-java-implicit-types.md), share constants for the
same language spellings. Keep the decisions about receivers,
arguments and language decorators independent. Unlike the fixed
priority in [73](73-php-invocation-order.md), base order comes
from the source. Keep that order in the reader.

- In [followed_classes.go](../../../../scan/internal/langpy/followed_classes.go)
  qualify each mark before the raw check. Preserve call stripping,
  both probes even when their keys coincide on a miss, first
  component splitting and the first rejection. Each mark on a
  class and its method must pass. A raw dotted name can match
  even when qualification fails. `functools` alone is insufficient.
- Keep subscript stripping, project definition precedence,
  certainty, extraction of a called function and the final name.
  A plain base module selects `harmlessBase` for an ordinary name
  and `packageBase` for a call. Keep `object`, `collections.namedtuple`,
  `outsideBase` and the unknown fallback in their current order.
  Keep distinct method conflicts, overrides, aliases, caches,
  cycles, field declarations and conditional definitions intact.
- In [general_entries.go](../../../../scan/internal/langpy/general_entries.go)
  keep whole base text, the project walk, first method, fields,
  seen set, limit, doubt and outside flag. An owner can qualify
  different text from `baseOf`. Retain the first receiver and
  static method checks in `ownArguments`.
- In [followed_methods.go](../../../../scan/internal/langpy/followed_methods.go)
  retain static before class binding and separate checks of the
  first parameter. Keep `Protocol` handling and typed arguments.
  In [function_uses.go](../../../../scan/internal/langpy/function_uses.go)
  retain the distinct raw names, modules and suffixes that
  `languageDecorator` accepts. Preserve spans, joins and output.

## Source inventory

All whole Python words at the parent, by zero-based byte of the
first letter. The first three declarations supply the tables.
The next four still compare their own subsets using constants.

| Declaration | Words and offsets |
| --- | --- |
| `keepingMarks` | `staticmethod` 3132, `classmethod` 3154, `functools.cache` 3175, `functools.lru_cache` 3200, `functools.total_ordering` 3229 |
| `keepingModules` | `abc` 3297, `typing` 3310, `contextlib` 3326, `dataclasses` 3346 |
| `plainBases` | `abc` 8088, `typing` 8101, `enum` 8117, `dataclasses` 8131 |
| `ownArguments` | `staticmethod` 7200 |
| `methodCalled` | `staticmethod` 15778, `classmethod` 15824 |
| `receiverParameter` | `classmethod` 18702, `staticmethod` 18756 |
| `languageDecorator` | `staticmethod` 14743, `classmethod` 14759, `contextlib` 14864, `abc` 14878, `typing` 14885 |
| [standardModules](../../../../scan/internal/langpy/http_clients.go) | `abc` 1996, `contextlib` 2217, `dataclasses` 2273, `enum` 2352, `typing` 3374 |

Keep the last five as scoped standard library explanations.
The prefix `dataclasses.` at byte 8981 in
[unread_calls.go](../../../../scan/internal/langpy/unread_calls.go)
has punctuation. It stays independent along with
`functools.singledispatch` and type wrappers such as `typing.Optional`.
The shared reader has no match. `enum` also occurs at 3197, 3268
and 3421 in JavaScript's `graphql_schema.go` and 4943 in PHP's
`outside_entry.go`. Those refer to other languages' declarations.
No dotted key appears in another reader.

## Verification

1. Repin the source positions, uses and counts. Agree independently
   on 190 identities under 17 functions from `followed_methods`,
   `followed_methods_call_path`, `decorator_paths` and `unread_calls`
   tests plus `TestRoutesOfClassesWithoutAHandler` and
   `TestFieldsOfAClassOfAPackage`. Require two runs and passes
   each with no skips.
2. Commit original examples and benchmarks before production.
   Run the expanded selection twice before and after, including
   alternatives. Test every key, wrong case, prefixes, aliases,
   order, raw and qualified names, repeated marks and misses.
   Check base kind and name, certainty, class order, outside flag,
   cold and cached method, exact file and byte, static and class
   binding and argument order. Predict exact pass and failure
   identities for same-count substitutions, lost probes and
   reversed precedence. Include unchanged neighbors.
3. Require exact rows, misses and zero lookup allocations. Expect
   103 tables and 891 entries, including 30 and 251 for Python.
   Verify all 846 existing explanations and the five additions.
   Check each omission, stale entries, dotted words in every
   language, bare words in scope, neighboring declarations and
   repetitions. Reverse all edits to existing files by bytes.
4. Compare actual ordered queries and outcomes before later joins.
   Compare direct lookups to compiled cases with shared constants.
   Prefer the simpler implementation at comparable cost. Under
   the [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182)
   match all 11 Python, 16 JS/TS and 25 PHP projects by identity,
   equal mode and bytes against the parent, every lower layer,
   `stage` and the pre-74 baseline. Warm every executable. Compare
   reader cost, allocations, startup, elapsed and CPU over at least
   24 balanced groups with identical builds as controls. Investigate
   increases separately.
5. Run [contributor checks](../../../../docs/contributing.md#verification),
   formatting, vet, builds, offline suite, race tests, six CLI
   checks including architecture, three separate JS tests, docs,
   selection, size with and without body, published checks and CI.

## Files

| Path | Change |
| --- | --- |
| `.zazz/specifications/index.md` | Link contract and PR |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Link this document |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Record scope and dependency |
| `.zazz/specifications/initiatives/scan-declared-facts/85-python-class-names.md` | Specify the move |
| `scan/internal/analysispacks/declared_facts_python.go` | Declare rows and constants |
| `scan/internal/analysispacks/declared_facts_python_test.go` | Check exact membership |
| `scan/internal/analysispacks/declared_facts_test.go` | Extend the count |
| `scan/internal/langpy/followed_classes.go` | Query decorators and bases |
| `scan/internal/langpy/general_entries.go` | Check bases and owner arguments |
| `scan/internal/langpy/followed_methods.go` | Share receiver spellings |
| `scan/internal/langpy/function_uses.go` | Share decorator spellings |
| `scan/internal/langpy/declared_class_names_test.go` | Test marks, bases and owners |
| `scan/internal/langpy/declared_method_names_test.go` | Test selection and binding |
| `scan/internal/langpy/declared_class_names_bench_test.go` | Measure existing readers |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Explain standard library uses |

## Delivery

One PR, 14 counted files and one fixture. Revert as a unit.
Keep existing cases, thresholds, goldens, CI, skills and shared
standards intact. Item 27 and Track 2 remain separate.

**Implementation prompt.** Use the assigned checkout. The lead
owns these edits and evidence. Check scope and original behavior
independently. Stop for another writer, changed results, unresolved
cost or owner decision. Follow the [review process](../../../standards/pr-process.md#review-passes-run-in-series).
Verify each outcome and report Ready with merge order immediately.
Michael retains approval and merge.

## Open questions

None.

## Change log

- 2027-01-01 · Pin decorator, method and base class selection.
