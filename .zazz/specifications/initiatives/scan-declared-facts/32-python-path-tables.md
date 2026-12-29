# 32 — Python path functions, constructors and methods

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-29

## Purpose and scope

Four maps in `langpy/path.go` describe 39 names. Two readers check the same
pair of maps in succession. Several other readers repeat parts of the lists.
A change to a path spelling or an argument can leave those uses out of step.
Keep the names and their data together, with one lookup at each decision.

Michael owns this T1-5 deliverable. No milestone applies. The prerequisite is
[contract 29](29-python-path-calls.md). Use the [Declared Facts design](../../../architecture/analysis-packs.md#declared-facts)
and [existing lookup](20-python-command-calls.md#d-3--the-shared-types-and-the-lookup).
Preserve all matching, argument choices, receiver checks, import rules, saved
labels and reports. No new name, receiver, interpretation, CI change or
language-specific branch in shared code is in scope.

## Inventory at `5041bf753`

Look up all references to the four maps at lines 16, 20, 24 and 32 of
`scan/internal/langpy/path.go`. Search the 39 keys as words in the non-test
Go literals of `langpy` and `parse`, including patterns and saved labels.
Below, paths are relative to `scan/internal` and use `langpy` unless specified.

| Original map | Keys | Consumers |
| --- | --- | --- |
| `pyModeledPathCalls` | Under `os.path` and `posixpath`, each of `join`, `abspath`, `normpath`, `realpath`, `basename`, `dirname`. Also `os.path.relpath`, `os.path.commonpath`, `os.path.isabs`, `os.path.expanduser`, `os.path.normcase`, `os.getcwd`, `urllib.parse.unquote`, `urllib.parse.unquote_plus` and `werkzeug.utils.secure_filename` | `path_claims.go` and `path_guards.go` read these 21 keys together with the four constructors. |
| `pyPathObjectNames` | Under `pathlib`, each of `Path`, `PurePath`, `PosixPath`, `PurePosixPath` | The two joint reads above. Only these four bind objects in `calls.go`, `values.go` and `path_guards.go`. |
| `pyPathMethods` | `resolve`, `joinpath`, `absolute`, `with_name`, `with_suffix`, `expanduser`, `relative_to`, `is_relative_to` | `path_claims.go` uses the attribute name. Keep this lookup separate from qualified functions. |
| `pyPathlibOps` | `read_text`, `read_bytes`, `write_text`, `write_bytes`, `open`, `unlink` | `path.go` uses the bound receiver, role, mode and content keyword. `dangerous_calls.go` indexes all six at startup and repeats `open` and `unlink`. |

### Other uses of these spellings

| Keys | Places |
| --- | --- |
| `os.path.dirname`, `os.path.basename`, `os.path.join` | `dynamic_values.go` selects static operations. The first name also selects the directory result. |
| `urllib.parse.unquote`, `urllib.parse.unquote_plus` | `decode.go`, `deserialization.go`, `summary_witness.go` and `wsgi_tables.go`. The last also uses `posixpath.normpath` and `os.path.normpath`. |
| `pathlib.Path`, `werkzeug.utils.secure_filename` | The first is the operation prefix in `path.go` and the class comparison in `html_responses.go`. The second is also compared in `path.go`. |
| `open` | The builtin in `path.go`, `general_routes.go`, `page_calls.go` and two switches in `summary_witness.go`. The HTTP client method of `http_clients.go` is independent. Qualified `io.open` and `os.unlink` are distinct functions. |
| `resolve`, `relative_to`, `is_relative_to` | `parse/path_claims.go` has two uses of `resolve`. `parse/path_guard_classify.go` has both relative method names in a pattern and repeats `is_relative_to` in a substring check. |

## Design and files

1. In `analysispacks/declared_facts_python.go`, register three tables under
   the existing path tag. Combine the 25 qualified keys with a constructor
   flag, false on a miss. Keep the eight attribute names and six file methods
   separate so that only file methods enter the startup index. Mode selection
   stays in the reader. Keep shared spellings as constants for existing switches.
2. Modify the fourteen Python files above except `http_clients.go`.
   Record that unrelated use of `open` at its exact declaration in
   `scan/cli/testdata/reader-names-other-meanings.txt` under the
   [one-word rule](22-js-module-operations.md#d-6--the-names-test-and-a-name-of-one-word).
   Share the three method spellings with the two parser files through
   constants in `analysispacks/declared_facts.go`. The parser still uses its
   own existing sets. No parser code selects a language table.
3. Add `langpy/path_tables_test.go` and `parse/path_method_names_test.go`
   first. Check both the parser's member set and compiled pattern. In `analysispacks`, add three
   counts to `declared_facts_test.go` under the [count rule](20-python-command-calls.md#d-7--the-count-and-the-cost-of-a-lookup)
   and add independent allocation checks to `declared_facts_python_test.go`.
   Preserve every prior test, fixture, threshold and golden.
4. One PR against `stage` covers the tables and their consumers. Register
   this file in both indexes and the plan. Work only in the assigned checkout.
   Follow the [execution rules](../../../standards/agent-execution.md#authorization-and-delivery)
   and record commands and outcomes in the initiative run log.
5. In the architecture guide linked above, illustrate how a reader uses a
   path row and how to distinguish validation from a returned value. Link
   the existing rules for tracking values and asking the decision model.
   No new request or result format is part of this change.

## Acceptance and review

1. Run independent tests of all 39 keys, constructors versus functions, missing
   names, role, mode, data selection and the startup index twice on the original
   reader, then twice unchanged after the move. Check the other spelling uses
   and the existing path tests. Stop and investigate any changed result.
2. Require `TestDeclaredFactsCount`, zero allocations on hits and misses,
   `TestReaderNames` with the documented exception and an unchanged
   `TestArchitectureBaseline`. Compare both word inventories.
3. Under the [Track 1 evidence decision](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures),
   run `TestCompareApplications` in equal mode and compare bytes on all
   `scan/internal/langpy/testdata` projects. Include JavaScript and PHP as
   controls for the shared parser. Time alternating runs and investigate any
   slower median. The external projects are outside this comparison.
4. Build and vet, check documentation, run changed packages normally and under
   race, and follow the [independent PR review process](../../../standards/pr-process.md#review-passes-run-in-series).
   Human approval and merge remain with Michael.

## Decisions and implementation log

On 2026-12-29 Michael approved moving these four path tables next. The
remaining PHP builtins, JavaScript tables, linter, Java, framework names and
shared parser tables follow separately. No open decision blocks this move.

The tests in `b75a33a15` passed twice with the original maps and twice
unchanged with the three tables. The word inventory lost 38 Python words
and three shared parser words. The HTTP use of `open` remains at the one
declaration listed above. No words were added. Michael asked how input
validation and sanitization can reuse this design. The architecture example
uses the existing input facts and decision process.

[Pass 1 of #967](https://github.com/zazzcode/zazzles/pull/967#issuecomment-8203283440) identified two missing consumer checks.
The added cases distinguish the two relative path methods with the same branch
polarity, reverse the boolean case and check the effect of a builtin `open`
call versus `str` in a compiled summary. They passed twice on the original
production sources. The exported constants now document their consumers.
