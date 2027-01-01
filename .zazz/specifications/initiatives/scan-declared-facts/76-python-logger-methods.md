# 76 — Python logger methods

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

Which methods write a message, and which leave a package logger
available for chaining? Move the two Python method lists and the
spellings repeated in the reader. Keep every answer, including the
difference between `warn` and `warning` on a qualified fallback.

Michael owns this T1-5 slice, including the related T1-9 comparisons.
Branch `scan-declared-facts-76-python-logger-methods` starts at
`bc7fc66a6` on `scan-declared-facts-75-js-logger-methods` after both
reviews of [#1063](https://github.com/zazzcode/zazzles/pull/1063).
The [parent](75-js-logger-methods.md) supplies the shared inventory
and fixture after [#1062](https://github.com/zazzcode/zazzles/pull/1062).
Check both layers against `stage` and merge in that order. There is
no separate issue or milestone.

Follow the [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[principles](../../../standards/design-principles.md),
[Scan guidance](../../../../scan/AGENTS.md),
[shared design](implementation-plan.md#shared-design) and
[standards](../../../standards/index.yaml).

## Design

One `PythonLogMethod` row per exact method name under `logging`.
Membership in `PythonLogMethods` answers the package question. A
field records standard membership. Standard lookup on an attribute
uses this field without claiming a binding. Compare using the same
table for the fallback with retaining the two compiled switches
and sharing the keys as [constants](53-python-framework-calls.md).
Preserve the short circuits. Keep the simpler choice at comparable
cost. Avoid adding work where the compiler already selects a name.

| Names | Package | Standard | Fallback |
| --- | --- | --- | --- |
| `critical`, `debug`, `error`, `exception`, `info`, `log`, `warning` | yes | yes | yes |
| `warn` | yes | yes | no |
| `fatal`, `notice`, `success`, `trace` | yes | no | no |

- [Flow](../../../../scan/internal/langpy/logging.go) checks the
  unshadowed builtin `print` first. A package binding answers
  immediately, even on a miss. Only a `logging.` prefix or logger
  binding permits the standard test. A failed method check tries
  the original qualified input with one `logging.` prefix removed.
  An unprefixed input on a bound logger still gets this comparison.
- The package chain still checks factories first. An attribute call
  continues the chain only on a package method miss and a recognized
  receiver. Keep the depth limit and lookup order.
- The [standalone call](../../../../scan/internal/langpy/dangerous_calls.go)
  needs an attribute and a standard method before walking the
  enclosing function. Preserve all existing body conditions.
- [Calls](../../../../scan/internal/langpy/calls.go) has two independent
  tests for `log` or `logging.log`. Only the first has earlier
  alternatives. Keep their order and arguments. The
  [traceback check](../../../../scan/internal/langpy/log_content.go)
  has a narrower `exception` or `logging.exception` test followed
  by its existing keyword check. Share these exact spellings as
  constants in the Python declarations. The two qualified forms
  are comparisons, never extra package methods.

Keep the [selection rules](52-python-final-names.md), bindings,
source spans, calls, outputs and analysis policy intact. No new
category, language dispatch or shared [assembly](../../../../scan/internal/parse/assemble.go)
change. Python still returns the same report to the
[pipeline](../../../../scan/internal/pipeline/pipeline.go).

## Verification

1. Independently check the parent and design. Before moving names,
   run the original reader twice with the new method, caller and
   benchmark cases. Include existing Python logging tests. Repeat
   on the implementation. Compare complete names, multiplicities,
   results and benchmark selection.
2. Check all twelve names and misses for the direct, fallback,
   package, standalone and chained decisions. Exercise conflicting
   inputs, shadowing, case, depth, level argument and traceback
   checks. Verify actual calls and source identity. Predict changed
   and unaffected cases on both readers for same-count exchanges,
   a wrong fallback and a narrower comparison. Check keys, flags,
   constants, misses and zero lookup allocations.
3. Recount Python and the shared parser. The two maps supply 20
   occurrences and the two switches another 15. Two level tests
   add four, the traceback test two. These 41 whole literals
   occupy 32 declaration and word combinations. Of 37 matching
   combinations, retain five reasons. Four describe a log record
   in messages in `configuredLimit`, `configuredRole`,
   `configuredUnfollowed` and `pythonFlow.log`. One names the
   `trace` module in `standardModules`. Verify each omission,
   repeat and new place independently. Inspect partial, assembled
   and qualified spellings, including `configured-log`, `form/error`,
   punctuation in `logWritten` and the `.log` extension in `notPages`.
4. Expect 90 tables and 809 keys to become 91 and 821. The 718
   scoped explanations grow to 723. Python goes from 1,481
   filtered words at 6,584 places to 1,469 at 6,552. Only `log`
   and `trace` remain among the twelve method names. Both qualified
   spellings move to the declarations. Compare the exact inventories and reverse the move.
5. Under the [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182),
   check equal mode, project identities and exact bytes on all 11
   Python, 16 JavaScript and 25 PHP projects. Trace caller order,
   each decision, short circuits and work separately from timing.
   Test that equal totals cannot hide compensating differences.
   Measure method selection and enclosing calls, allocations, elapsed and
   CPU time in at least 24 balanced groups after warm-up with
   same-build controls. Investigate increases.
6. Run [verification](../../../../docs/contributing.md#verification),
   formatting, both builds, vet, the offline suite, affected race
   checks, six CLI checks for names, collection, one-word scope,
   ownership, file compilation and architecture, and the three
   separate non-race JavaScript tests. Check docs, selection, both
   size counts and hosted results.

## Files

| Repository path | Change | Purpose |
| --- | --- | --- |
| `.zazz/specifications/index.md` | Modified | Track delivery |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Modified | List the contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Modified | Link the role and parent |
| `.zazz/specifications/initiatives/scan-declared-facts/76-python-logger-methods.md` | New | Define the comparison |
| `scan/internal/analysispacks/declared_facts_python.go` | Modified | Declare method memberships |
| `scan/internal/analysispacks/declared_facts_python_test.go` | Modified | Pin keys, roles and lookup cost |
| `scan/internal/analysispacks/declared_facts_test.go` | Modified | Count the new table |
| `scan/internal/langpy/logging.go` | Modified | Keep binding and chain decisions |
| `scan/internal/langpy/dangerous_calls.go` | Modified | Select standard attributes |
| `scan/internal/langpy/calls.go` | Modified | Preserve both level tests |
| `scan/internal/langpy/log_content.go` | Modified | Preserve the exception comparison |
| `scan/internal/langpy/declared_log_methods_test.go` | New | Check all memberships |
| `scan/internal/langpy/declared_log_callers_test.go` | New | Check callers and narrow forms |
| `scan/internal/langpy/declared_log_bench_test.go` | New | Measure selection and callers |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Modified | Explain five other meanings |

## Delivery

Fourteen counted files and one fixture. Standard review of the
overlapping roles, fallback, compiled checks, source evidence and
scoped reasons. Leave all other names, factories, settings,
interpretations, goldens, CI, tooling, item 27 and Track 2 alone.
Revert this layer together.

**Implementation prompt.** Check the design and original tests
independently first. The lead owns the draft, [reviews and
outcomes](../../../standards/pr-process.md#review-passes-run-in-series),
verification and notification. Stop for a changed answer, unresolved
cost, scope conflict or owner decision. Verify Ready on GitHub and
notify Michael in order. Michael retains approval and merge.

## Open questions

None. Use the existing logging category.

## Change log

2026-12-31 · Pinned the two method sets, the narrower fallback and
three qualified uses on the reviewed parent.
