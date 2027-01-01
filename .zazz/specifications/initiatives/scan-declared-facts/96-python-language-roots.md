# 96 — Python language roots

[Declared facts](index.md) · [Approved category](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Source inventory](#source-inventory) · [Verification](#verification) · [Delivery](#delivery) · [Change log](#change-log)

## Intent

The general Python reader uses the same names to exclude calls from
route registration and keep qualified requests intact. For example,
`os.request` keeps its spelling while `kit.request` becomes
`flask.request`. Give those names one owner. Preserve every decision.

Michael owns this T1-10 change and approved the category in
[#1091](https://github.com/zazzcode/zazzles/pull/1091).
Use one independent PR from `scan-declared-facts-96-python-language-roots`
to `stage` at `dbc13f08f`. No separate issue or milestone applies.

Read the [working protocol](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[applicable standards](../../../standards/index.yaml),
[reader guidance](../../../../scan/AGENTS.md#adding-or-reviewing-a-name),
[table schema](../../../architecture/declared-facts.md#schema) and
[shared design](implementation-plan.md#shared-design).

## Design

The [route reader](../../../../scan/internal/langpy/general_routes.go)
recognizes paths and handlers by shape in calls, decorators and
tuples. A `language_root` is the first component a reader treats as
a builtin or standard library name when ruling out a framework
interpretation. Membership alone establishes neither import nor binding.

Declare `PythonLanguageRoots` with 14 empty `PythonLanguageRoot`
rows under `tagLanguageRoot`. Build `languageModules` once from
`Names()`, reserving space for every name. Both readers and
[`TestPythonPathNameConsumers`](../../../../scan/internal/langpy/path_tables_test.go)
must use that live map. Compare direct `Get` calls in scratch.
They save an index but would disconnect the existing map assertion
if used in production. Keep one allocation-free map read per probe.

- `noRouteCall` preserves missing functions, await, project definitions,
  the decorator exception and qualification before checking the root.
  Keep wrapper depth and class precedence. Only an attribute miss
  reaches the lazy client cache. Only the four [client modules](90-python-client-modules.md)
  can seed it. Combining the lists would change assigned objects.
- [`packageRequest`](../../../../scan/internal/langpy/general_entries.go)
  keeps the first complete request segment, including terminal and
  repeated segments. Preserve the language check before the client
  check. [Qualification](../../../../scan/internal/langpy/values.go)
  keeps shadowing, local imports, proxy precedence and general mode.
- Python syntax stays in `langpy`. The [pipeline](../../../../scan/internal/pipeline/pipeline.go)
  passes the `*analysis.AnalysisReport` from `langpy.RunWithRegistrations`
  to `parse.Assemble` and handles `parse.Registrations` separately.
  No shared language conditional, selection, policy or saved field changes.

## Source inventory

These are zero-based first-letter byte offsets in production Go
string literals at the parent. Paths are under `scan/internal/langpy`
except for the four files marked `parse` under `scan/internal`.
Exclude Go imports. Include the escaped boundary at byte 1644.

| File | Component and byte |
| --- | --- |
| `calls.go` | os 1996, os 2016, logging 9608 |
| `deserialization.go` | io 10439, io 10453 |
| `dynamic_mutations.go` | print 2695 |
| `dynamic_values.go` | os 14556, glob 14655, glob 14660 |
| `function_uses.go` | functools 14887 |
| `general_routes.go` | os 19227, io 19239, shutil 19251, pathlib 19267, posixpath 19284, glob 19303, subprocess 19317, re 19337, functools 19349, threading 19368, logging 19387, tempfile 19404, print 19454 |
| `http_clients.go` | open 1152, functools 2427, glob 2475, io 2563, logging 2618, os 2765, pathlib 2768, posixpath 2838, re 2943, shutil 3036, subprocess 3174, tempfile 3232, threading 3265 |
| `log_content.go` | print 1678, logging 5167, logging 5781 |
| `logging.go` | logging 4246, print 8743, print 8764, logging 8929, logging 9348 |
| `page_calls.go` | print 28310 |
| `path.go` | pathlib 334, os 370, posixpath 406, io 428, open 431, io 3981, open 3984, io 4096, io 4127, open 4130, os 4275, os 4295, os 4412, shutil 5421, shutil 5443, shutil 5466, shutil 5492, shutil 5537, pathlib 7428 |
| `path_claims.go` | os 4791, os 4797, posixpath 4808, pathlib 4821, io 4832 |
| `path_guards.go` | os 5861 |
| `regex_values.go` | re 591, re 610, re 633 |
| `summary_witness.go` | print 6943, os 7085, subprocess 7116, logging 7155, print 8317, logging 8875 |
| `unread_calls.go` | functools 8888 |
| `upload.go` | open 554 |
| `values.go` | os 18633, logging 22337 |
| `wsgi_walk.go` | print 11767 |
| `parse/path_claims.go` | posixpath 3696 |
| `parse/path_guard_classify.go` | os 1644, os 3079, os 3144 |
| `parse/stored_census.go` | open 4628 |
| `parse/xss_claims.go` | open 5341 |

Move the 13 literals in `general_routes.go` and its existing
`analysispacks.PythonOpen` key at byte 19421. Use literal rows for
`threading` and `tempfile`. Share the other 11 spellings as constants
at 53 positions in the other 16 Python files, including 18 whole
words and 35 parts of longer literals. Preserve the compiled strings,
both `print` comparisons in `logging.go`, the builtin list and each
separate predicate. Only the two original lookups ask about membership.

Keep all 12 overlaps with the standard library snapshot in
`http_clients.go` independent. Preserve the HTTP method `open`,
the second `glob` in `glob.glob`, all three `.open` suffixes in
`io.open` and the image method in `upload.go`. Keep the six shared
parser positions and all existing qualified constants unchanged.
These exclusions complete the 84 Python and six shared positions.
Computed strings require separate inspection.

## Verification

1. Independently check scope, source offsets and Go references.
   Pin the 115 in-tree roots and 1,176 identities in the PR.
   Exclude the opt-in external diagnostic `TestPythonFiniteSelectionVulnpy`.
   Commit the design, then `TestPythonLanguageRoot` cases and
   `BenchmarkPythonLanguageRoot` before production. Have a fresh
   verifier check the original reader. Run the identical selection
   twice per reader without skips. Test both consumers independently
   on all 14 roots, aliases in both directions, misses, local bindings,
   client assignment order and route evidence. Check the exact map.
2. Substitute a same-count key and disable each probe separately
   in scratch. Predict the failing and unaffected assertions. Check
   the ordered correspondence of every compiled string, including
   prefixes, members and repeated names. Reverse the edits to recover
   the original files byte for byte.
3. Check `TestPythonLanguageRoots`, `TestDeclaredFactsCount` and
   `TestDeclaredCategories` for exact names, misses, zero allocations,
   115 tables and 1,012 entries overall, including 35 tables and 292
   entries in Python. Retain all 886 scoped reasons. Add 12 for
   `standardModules` and one for the shared `pathReceivers` spelling
   `posixpath`. Check omissions, stale and neighboring entries and scope.
4. Compare the 11 Python, 16 JS/TS and 25 PHP [fixture projects](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures)
   by ordered identities, `TestCompareApplications` equal mode and
   bytes against the parent and cumulative baseline. Keep the
   architecture golden unchanged. Measure ordered work separately
   from warm balanced timing, same-binary controls, CPU, elapsed time,
   startup and allocations. Investigate increases.
5. Run the [contributor checks](../../../../docs/contributing.md#verification),
   ordinary and race suites, isolated JS checks, selection, names,
   documentation, size, hosted checks and coordinated trial trees.

## Delivery

Keep the spellings, index and coverage together. Estimate 27 counted
files and one fixture. Change this contract, the plan and both indexes,
the 17 Python files identified above, `declared_language_roots_test.go`
and `declared_language_roots_bench_test.go` in `langpy`, and
`declared_facts.go`, `declared_facts_python.go` and their tests
in `analysispacks`. Extend only `scan/cli/testdata/reader-names-other-meanings.txt`
among fixtures. Revert as one unit.

**Implementation prompt.** Work only in the assigned checkout.
The lead owns edits and records evidence in the ignored Python run log.
Use fresh read-only reviewers. Follow the verification order above.
Stop affected work for competing edits, changed behavior, unexplained
costs or an owner decision. Keep existing tests, goldens, thresholds,
WSGI semantics, contract 25, item 27 and Track 2 outside this change.
Follow the [review process](../../../standards/pr-process.md#review-passes-run-in-series).
Publish and verify each review and separate outcome. Notify Michael
when all checks pass and the PR is Ready. He approves and merges.

## Change log

- 2027-01-01 · Apply the approved root category to the two existing lookups. No open decisions.
