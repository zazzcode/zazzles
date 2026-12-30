# 52 — Python final names for function selection

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-30

## Purpose and scope

The Python reader checks final names when choosing which functions
to read. A method called `render` can lead it to inspect a function.
Only the existing checks in the reader decide what the call means.
Move the last 34 individually listed names into the language file,
including the same spellings used in narrower checks. Preserve
exactly which functions and calls the reader considers.

Michael owns the project and this T1-5 deliverable. No other feature
or milestone applies. One branch `scan-declared-facts-52-python-final-names`
builds on the reviewed inventory and scoped fixture in
[contract 51](51-symfony-inputs.md), [#1009](https://github.com/zazzcode/zazzles/pull/1009).
The parent works independently. Compare with its reviewed inventory at
`4254558a4`. Recheck the inventory on integration.

Read the [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design),
[scoped names](22-js-module-operations.md#d-6--the-names-test-and-a-name-of-one-word),
[architecture](../../../architecture/analysis-packs.md#declared-facts)
and the applicable [standards](../../../standards/index.yaml).

## What the reader compares

In `scan/internal/langpy/dangerous_calls.go`, `dangerousNames` first
takes the last components of command calls, file methods, path calls,
network clients except those marked `QualifiedOnly` and redirects.
The 77 eligible rows from these five sources yield 70 final names.
Six rows end in `open`. Two end in `redirect` and two in `RedirectResponse`.
Keep `xmlrpc.client.Server` out of this short-name projection.
The following 34 distinct extra names
occur in a list split on whitespace. None is already registered as
a Python key or a final component of those tables. The resulting
index has 104 keys.

| Existing family | Row type | Extra names for this index only |
| --- | --- | --- |
| `code` | `PythonCodeRoot` | `eval`, `exec`, `compile`, `Template`, `from_string`, `render_template_string` |
| `path` | `PythonPathRoot` | `remove`, `copy`, `copy2`, `copyfile`, `move`, `extractall`, `save`, `send_file`, `send_from_directory`, `FileResponse` |
| `deserialization` | `PythonDeserializationRoot` | `load`, `loads`, `decode`, `load_all`, `unsafe_load`, `unsafe_load_all`, `full_load`, `full_load_all` |
| `sql` | `PythonSQLRoot` | `execute`, `executemany`, `executescript`, `sql` |
| `xss` | `PythonPageRoot` | `render`, `render_template`, `HTMLResponse`, `HttpResponse`, `Response` |
| `ssrf` | `PythonNetworkRoot` | `urlopen` |

`gopls references` finds two production reads of `dangerousNames`,
both in `pythonSet.dangerousName`. The first uses the local name after the existing variable and
attribute handling. The second uses the resolved name. `dangerousFunctions` calls the predicate
on calls and aliased imports. Preserve the other recognition paths,
including client, redirect and connection tests.

### Search by use

Search non-test `*.go` and `*.txt` directly under `scan/internal/langpy`,
`parse` and `analysispacks`. Use `rg -i --max-depth 1 -g '*.go' -g '*.txt' -g '!*_test.go'` with
all 34 names joined by `|` inside parentheses. For the second count
put `\b` on both sides of that group. The case-insensitive union of the 34 names
including substrings matched 2,410 lines in the parent. With word
boundaries it matched 755, including comments, patterns and ordinary
words. Search qualified and saved names separately. For each word
`TestReaderNames` counts a place once per file and declaration, even
if separate literals contain it. It is whole if any occurrence is whole.
In `langpy` and `parse` together the 79 whole places include 70 to move and nine to retain. The 70
represent 72 uses including the two repeats of `render` and `load`.

| Python file | Use beyond the index |
| --- | --- |
| `binding_index.go` | `buildPythonBindingIndex` checks `eval` and `exec`. |
| `summary_witness.go` | `pythonWitnessCompiler.expression` and `nativeCall` check the same two. Neither includes `compile`. |
| `code_redirect.go` | `pyCodeBuiltins` has precisely `eval`, `exec` and `compile`. The interpreter makes an extra comparison with `compile`. Keep the same three consumers in `interpreterOperation`, `hidesKnown` in `enclosing_names.go` and `nameOpen` in `rebound_names.go`. |
| `calls.go` | `pythonFlow.call` compares `from_string`, `execute`, `executemany`, `executescript` and twice `render`. Keep the SQLite driver check and separate template bindings. |
| `sql_named.go` | `sqlNameWords` includes all four SQL spellings. `sqlNamedArgument` checks the three execution words with `raw`. These are tests of words after splitting. Preserve both subsets. |
| `deserialization.go` | `deserializationOperation` checks `load` twice and `loads` once. `pickleSubclass` checks `load`. `deserializationYAML` checks the six load variants. `itsdangerousControl` checks `loads`. |
| `path.go` and `upload.go` | `pathOperation` checks `extractall` and `save`. `uploadCall` checks `save`. |
| `http_clients.go` | `clientMethods` assigns position zero to `urlopen`. Keep the other thirteen methods and the qualified client checks separate. |

Keep the [other meanings](../../../../scan/cli/testdata/reader-names-other-meanings.txt)
in nine precise declaration and word entries. Inspect each occurrence.
The exception applies throughout the declaration.

| File under `scan/internal` | Declaration | Word | Different role |
| --- | --- | --- | --- |
| `langpy/command.go` | `pythonFlow.supportedCommandGap` | `decode` | Conversion of subprocess output |
| `langpy/deserialization.go` | `pythonFlow.isDeserializationTransfer` | `decode` | A transfer of content from a stream or a buffer |
| `langpy/dynamic_mutations.go` | `pythonSet.indexStaticMutations` | `remove` | Removal from a collection |
| `langpy/http_clients.go` | `standardModules` | `copy` | The standard library module |
| `langpy/named_templates.go` | `pyWholeTags` | `load` | A template tag |
| `langpy/path.go` | `pythonFlow.sendRoot` | `send_from_directory` | The text of a gap |
| `langpy/path_guards.go` | `pyMutatingCollectionMethods` | `remove` | Removal from a collection |
| `langpy/wsgi_walk.go` | `wsgiCallback.call` | `copy` | A copy of an environment mapping |
| `parse/path_claims.go` | `guardDescription` | `send_from_directory` | A phrase in a guard description |

The five exception words and the `exec` and `execute` matches in the
statement pattern remain in the inventory. Keep the pattern intact.
The shared parser also holds `.sql` as a file extension and `render`
as part of a template pattern.

### Qualified names kept for separate review

A qualified call, the operation recorded for it and an unqualified
index key have distinct meanings. Do not compare an unqualified
name where the reader requires a qualified name. The search found
these other forms in the reader.

| Files | Qualified or saved spellings outside this move |
| --- | --- |
| `path.go` | `os.remove`, `shutil.copy`, `shutil.copy2`, `shutil.copyfile`, `shutil.move`, `tarfile.extractall` |
| `path.go` and `upload.go` | `werkzeug.FileStorage.save` |
| `path.go` and `frameworks.go` | `flask.send_file`, `flask.send_from_directory`, `starlette.responses.FileResponse` and `fastapi.responses.FileResponse`. `pathCall` also checks the directory form. |
| `deserialization.go` | `.load`, `jsonpickle.decode`, `django.core.signing.loads` and `itsdangerous.loads` |
| `code_redirect.go` | `jinja2.environment.Template` and `mako.template.Template`. It shares `jinja2.Template` with `frameworks.go` and `flask.render_template_string` with `calls.go`. |
| `calls.go` | `jinja2.Environment.from_string`. Shares `flask.render_template` with `frameworks.go` and `validation.go`. |
| `frameworks.go` | `aiohttp.web.Response`, `django.http.HttpResponse`, `pyramid.response.Response`, `starlette.responses.HTMLResponse` and `fastapi.responses.HTMLResponse`. `routes.go` also checks the last one. |
| `http_clients.go` | `urllib.request.urlopen` |

## Files and decisions

The ten Python reader files to edit are `dangerous_calls.go` and
the nine files in the search table that contain local comparisons.
`enclosing_names.go` and `rebound_names.go` only read the existing
map. Add `scan/internal/langpy/declared_final_names_test.go`.
Edit the Python rows file, its tests, the counts and the other
meanings fixture listed below. Update this contract, both specification
indexes, the plan and the declared facts section of the architecture.

1. Register six tables in `declared_facts_python.go`. Each row is
   empty and unverified. Its meaning is membership among the final
   names of one family used to select functions. Keep every member
   unqualified and case sensitive. Use constants for the keys shared
   by the existing narrower checks.
2. Read the six name lists once at package initialization, alongside
   the five existing sources. Keep the current index and both lookups.
   No reader dispatch by tag, new category or per-call rebuilding.
   Keep the three-key builtin subset separate from the template keys.
3. Preserve scoping, bindings, control flow, treatment of unknowns,
   records, reports, evidence and model inputs. Keep existing tests,
   exceptions, goldens, time limits, selection and collector intact.
   Update the plan, indexes and architecture.

## Acceptance and test strategy

1. In `scan/internal/langpy/declared_final_names_test.go`, before
   the move, pin the full index independently of the new
   declarations. Show all 34 additional names, the original five
   sources and the qualified-only exclusion. Check case and near misses.
   Check held functions and call sites for a written alias, a resolved
   name and a local aliased import alone. Only the calls add a site.
   Compare the three-key builtin subset with the two-key dynamic
   binding test. Use separate modules and check list stability and
   the earlier refusal to resolve a summary when bindings are unsafe.
   Preserve the special `compile` keyword case and shadowing. Check
   both summary switches by reversing their substitutions. Check
   SQL word recognition separately from the SQLite-only operation.
   `executemany` and `RawSQL` match the word check. `sql` alone does not.
   In `TestPythonFinalNameExecution` call `executescript` on
   connections for SQLite, psycopg and psycopg2. Only SQLite
   returns a cursor. On SQLite and psycopg check that `execute`
   and `executemany` return cursors and `sql` leaves the connection.
   Require the same driver throughout. A cursor as the starting
   value can hide a missed operation.
   Run the same focused tests twice on each build. Include `TestEachDangerousCallOfAFunction`,
   `TestDangerousNamesKnowEachRecordedOperation`, `TestPythonDestinationNames`,
   `TestPathPythonOperands`, `TestCodeRedirectPython`, `TestNamedTemplates`,
   `TestPythonSQLTextForms`, `TestDeserializationPython`,
   `TestPythonSummaryWitnessParity` and `TestPythonUploadFacts`.
   Reverse every changed constant in narrower comparisons and compare
   the original source. Prove that the index and the subsets are distinct
   by replacing `exec` with `compile` only in the binding index.
   Replace `executemany` with `sql` only in the argument test and
   `compile` with `Template` only in the builtin map in separate runs.
   Each substitution keeps the entire final-name index intact.
   Require the intended tests to fail and the unchanged cases to pass.
2. In `scan/internal/analysispacks/declared_facts_python_test.go`
   and `declared_facts_test.go` pin the six independent member
   lists, counts and zero-allocation hit and miss lookups.
   Extract the expected counts into a test helper to keep the count
   test under the function length limit. Preserve every prior entry.
   Run `TestDeclaredFactsCount` and all Python lookup tests. Compare
   `TestReaderNames` inventories via `ZAZZLES_READER_WORDS` and check
   the precise exception set. Expect Python to fall from 1,560 words at 6,744 places
   to 1,533 at 6,675. The 70 whole places leave the whole-word
   inventory. In `pythonFlow.deserializationOperation` the saved
   suffix `.load` leaves one place as a partial match. The net
   decrease is 69. Other inventories and the architecture golden
   stay unchanged. Require `TestArchitectureBaseline`. Inspect qualified and partial matches manually.
3. Follow the [agreed in-worktree evidence](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Rebuild both versions. Run `TestCompareApplications` and check
   direct and equal-mode report bytes for
   25 PHP, 16 JavaScript and 11 Python projects in the `testdata`
   directories of `scan/internal/langphp`, `scan/internal/langjs` and
   `scan/internal/langpy`. Measure the index and
   its enclosing call, allocations, elapsed and CPU time on the projects.
   Warm both builds and use at least 24 alternating pairs in isolation,
   with repeated runs of the same build. Investigate increases and report
   paired changes separately from standalone medians.
4. Check formatting, builds, vet, documentation, size with and without
   the body, full offline tests, affected race suites, CLI names and
   architecture under race and separate non-race proofs.

## Execution and delivery

After independent contract review, implement in this checkout against
the reviewed parent. Use the [execution standard](../../../standards/agent-execution.md#execution-records)
and initiative run log. Stop for an unresolved scope question, different
result or unexplained cost. The lead coordinates edits, verification,
one draft and [fresh independent reviews](../../../standards/pr-process.md#review-passes-run-in-series).
The lead promotes and verifies the live Ready state only after all gates
close. Michael retains approval and merge.

## Open questions

None. All six family tags already support Python.

## Implementation and review change log

2026-12-30 · Initial count of the additional final names and their other uses.

2026-12-30 · Independent contract review separated 72 uses from 70
collector places. It identified two checks that need different subsets
of the same names. Added the dynamic binding and SQL word controls,
the distinction between local and resolved names and their call sites,
and the exact exception and qualified-name inventory.

2026-12-30 · Compared the collector records by declaration. Corrected
the expected count of places from 6,674 to 6,675 because the saved
suffix still occupies one place after both whole literals move.
The collector and saved suffix stay unchanged.

2026-12-30 · [Review one](https://github.com/zazzcode/zazzles/pull/1010#issuecomment-8236140407)
found that the word test missed a change to the SQLite condition.
Added independent reader cases for the returned binding and driver.
