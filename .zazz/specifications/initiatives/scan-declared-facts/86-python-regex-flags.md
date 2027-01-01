# 86 — Python regular expression flags

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Source inventory](#source-inventory) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

Keep the flag string the Python reader builds for a literal pattern.
A caller can import `re.search` as `find`. The same resolution does
not apply to the options. The reader recognizes the written `re.I`
but misses `rx.I` even when `rx` names the same module.

Michael owns this T1-10 change. Branch
`scan-declared-facts-86-python-regex-flags` starts at `83f918039`
on `scan-declared-facts-85-python-class-names`. The inventory extends
[#1074](https://github.com/zazzcode/zazzles/pull/1074).
Merge [#1070](https://github.com/zazzcode/zazzles/pull/1070),
[#1071](https://github.com/zazzcode/zazzles/pull/1071),
[#1072](https://github.com/zazzcode/zazzles/pull/1072),
[#1073](https://github.com/zazzcode/zazzles/pull/1073), #1074 and
this change in order. Compare every parent and the cumulative change
against `stage`. No separate issue or milestone applies.

Follow the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[shared design](implementation-plan.md#shared-design) and
[applicable standards](../../../standards/index.yaml).

## Design

Michael approved `setting` for a name that identifies a configuration
option in [contract 63](63-java-annotation-elements.md). Each of these
options configures one match. Declare a Python role `PythonRegexFlag`
and one table `PythonRegexFlags`. Keep the existing single letter
beside each name. No row claims verification. Compare a named string
with a row that holds one string field. Prefer the named string if
costs are comparable.

The [caller](../../../../scan/internal/langpy/calls.go) resolves
the callee, evaluates positional and keyword arguments separately
and passes only the positional nodes and values to `regexMatch`.
After two positional arguments, `flags=re.I` leaves the flags empty.
The [helper](../../../../scan/internal/langpy/regex_values.go)
also handles a directly supplied third keyword node. In that case
only `flags` selects its value. Keep the two paths distinct.

- Preserve the checks for `re.match`, `re.fullmatch` and `re.search`,
  argument count, literal pattern, subject and keyword name.
- Split the same raw text on `|`, trim each part and ask the table
  once per visited part. Match the entire spelling, including the dot
  and case. Preserve order and repeats. Stop at the first miss.
- Keep the subject transfer, original pattern text, decoded pattern,
  call evidence and clearing of literal, constant, fields and finite
  information. Leave capture interpretation and all later work alone.

## Source inventory

On `83f918039` the ten keys in `pythonRegexFlags` are the only
whole places. The offsets below count bytes from zero at the start
of [regex_values.go](../../../../scan/internal/langpy/regex_values.go)
to the first letter. The map has one reader at line 43.

| Letter | Short spelling and offset | Long spelling and offset | Line |
| --- | --- | --- | --- |
| i | `re.I` 378 | `re.IGNORECASE` 391 | 14 |
| x | `re.X` 413 | `re.VERBOSE` 426 | 14 |
| a | `re.A` 445 | `re.ASCII` 458 | 14 |
| s | `re.S` 476 | `re.DOTALL` 489 | 15 |
| m | `re.M` 507 | `re.MULTILINE` 520 | 15 |

The short forms for i, a and m also begin their long spellings.
Count those three substrings separately. The bare `re` module,
callback names, match calls and letters have other jobs. No other
reader or shared parser uses these dotted keys. Check them across
all readers. Keep the scoped fixture unchanged.

## Verification

1. At the parent run `TestRegexCapturePython` twice. Require the
   parent and three children on each run. They omit the flags.
   Commit examples and benchmarks on the original reader before
   production changes. Run `go test -count=2 -json -run '^Test(RegexCapturePython|PythonRegexFlags|PythonRegexFlagArguments)$' ./scan/internal/langpy`
   on the original, both alternatives and submission. Independently
   predict every run and pass identity. Allow no skips.
2. Check each spelling and letter, order, repeats, spacing, aliases,
   case, prefixes, competing arguments, wrong callees, earlier exits
   and misses at either end. Check the caller and the direct keyword
   branch separately. Compare the flags, subject, pattern, source
   bytes and call span. Predict exact failures and unchanged neighbors
   for isolated edits including same-count swaps on both sides.
3. Run `TestPythonRegexFlagRows`, `TestDeclaredFactsCount` and
   `TestDeclaredCategories`. Check sorted keys, values, exact misses
   and zero allocations per lookup. Expect 104 tables and 901 keys,
   including 31 and 261 for Python, from 103 and 891 including 30
   and 251. Prove the inverse to parent bytes. Check all 851 existing
   reasons individually, stale rows, punctuation, repetitions and
   neighboring declarations.
4. Compare ordered probes and results outside timing and before joins.
   Use `BenchmarkPythonRegexFlags` to separate helper and caller work.
   Warm all binaries and use at least 24 balanced groups with identical
   builds as controls. Report allocations, startup, elapsed and CPU.
   Investigate repeated increases. Compare all 11 Python, 16 JS/TS and
   25 PHP in-tree projects in equal mode and byte for byte against
   the parent, earlier layers and the baseline before contract 74.
5. Follow [local verification](../../../../docs/contributing.md#verification),
   including race and separately selected tests. Check the existing
   test alert, both file counts, hosted checks on the final head and
   both trial merge orders. Replay the published commands.

## Files

| File | Change |
| --- | --- |
| `.zazz/specifications/index.md` | Link this change |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | List contract 86 |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Record role and dependency |
| `.zazz/specifications/initiatives/scan-declared-facts/86-python-regex-flags.md` | Specify the move |
| `scan/internal/analysispacks/declared_facts_python.go` | Declare flag letters |
| `scan/internal/analysispacks/declared_facts_python_test.go` | Check keys, letters and lookup cost |
| `scan/internal/analysispacks/declared_facts_test.go` | Add one count |
| `scan/internal/langpy/regex_values.go` | Move the map and read the row |
| `scan/internal/langpy/declared_regex_flags_test.go` | Exercise the original decisions |
| `scan/internal/langpy/declared_regex_flags_bench_test.go` | Measure helper and caller |

## Delivery

One PR, ten counted files. Revert as a unit. Keep existing cases,
goldens, thresholds, CI, tools, skills and shared standards intact.
Item 27 and Track 2 remain separate.

**Implementation prompt.** Use the assigned checkout. The lead owns
the edits and evidence. Verify scope and original examples independently.
Stop for another writer, changed behavior, unresolved cost or an owner
decision. Follow the [review process](../../../standards/pr-process.md#review-passes-run-in-series).
Verify each outcome and report Ready with merge order immediately.
Michael retains approval and merge.

## Open questions

None.

## Change log

- 2027-01-01 · Pin the option letters and both argument paths.
