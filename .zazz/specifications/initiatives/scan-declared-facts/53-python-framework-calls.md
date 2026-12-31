# 53 — Qualified Python framework calls

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-30

[Purpose and scope](#purpose-and-scope) · [Decisions and inventory](#decisions-and-inventory) · [Which decision supplies the result](#which-decision-supplies-the-result) · [Acceptance and tests](#acceptance-and-tests) · [Execution and delivery](#execution-and-delivery) · [Open questions](#open-questions) · [Implementation and review change log](#implementation-and-review-change-log)

## Purpose and scope

The Python reader in `scan/internal/langpy` recognizes qualified names after it resolves imports.
A call to `fastapi.responses.HTMLResponse` and one to
`fastapi.responses.JSONResponse` both produce rendered values
from the same request input. Only
the former records an HTML response. Keep that distinction and every
other current result. Move the 29 remaining qualified names of
`pythonFlow.frameworkCall` and the existing comparisons of the same
names in this reader.

Michael owns this T1-10 deliverable. No other feature or milestone applies.
One branch `scan-declared-facts-53-python-framework-calls` starts on
`stage` at `2bd04ea82`, with the inventory and Python file from [contract 52](52-python-final-names.md),
[#1010](https://github.com/zazzcode/zazzles/pull/1010).
The parent works independently. Recheck the submitted comparison at
integration. The 104 final names used to select functions stay unchanged.

Read the [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design),
[scoped names](22-js-module-operations.md#d-6--the-names-test-and-a-name-of-one-word),
[architecture](../../../architecture/analysis-packs.md#declared-facts)
and the applicable [standards](../../../standards/index.yaml).

## Decisions and inventory

Use the original spelling and an exported constant for each key in
`scan/internal/analysispacks/declared_facts_python.go`. Keep the
constant in both the registered table and the compiled comparisons.
A row states that this qualified name participates in this family
of framework calls. The reader keeps its current branches, operands
and saved words. Only string constants cross from `analysispacks` to `langpy`.
The tables are private. The row types are distinct
and exported. No new categories, runtime dispatch, flag or claim of
verification. The 29 names do not match any existing registered key.

| Existing category | Row type | Qualified keys |
| --- | --- | --- |
| `input` | `PythonFrameworkInput` | `flask.request.get_json` |
| `sql` | `PythonConnectionCall` | `sqlite3.connect`, `psycopg.connect`, `psycopg2.connect`, `pymysql.connect`, `mysql.connector.connect` |
| `path` | `PythonFileResponse` | `flask.send_file`, `flask.send_from_directory`, `starlette.responses.FileResponse`, `fastapi.responses.FileResponse` |
| `code` | `PythonTemplateSource` | `jinja2.Environment`, `jinja2.environment.Environment`, `jinja2.sandbox.SandboxedEnvironment`, `jinja2.Template` |
| `xss` | `PythonFrameworkOutput` | `flask.jsonify`, `flask.render_template`, `markupsafe.escape`, `html.escape`, `markupsafe.Markup`, `django.utils.safestring.mark_safe`, `django.utils.safestring.SafeString`, `django.template.defaultfilters.safe`, `fastapi.responses.HTMLResponse`, `starlette.responses.HTMLResponse`, `django.http.HttpResponse`, `pyramid.response.Response`, `aiohttp.web.Response`, `fastapi.responses.JSONResponse`, `starlette.responses.JSONResponse` |

The template source table names the constructors that bind a template
or an environment for later source operations. It does not imply
that a call to an environment constructor runs a template. The output
table includes JSON responses so the reader can distinguish them from
HTML. The SQL table binds the driver. It does not turn the connection
into a query.

### Search by meaning

Run a fixed-string case-insensitive search for every listed key in
top-level non-test `*.go` and `*.txt` in `langpy`, `langphp`, `langjs`,
`langjava`, `parse` and `analysispacks` under `scan/internal`.
Count a line once per key, even when the key appears twice. Count
distinct lines separately. The parent has 64 line and key pairs
on 39 lines. There are 48 exact string literals, in 44 places as
counted by `TestReaderNames`. They all belong to `langpy`.
The following table gives the nine files, all the uses and the
distinctions they must retain.

| Python file | Literals | Location and meaning |
| --- | ---: | --- |
| `frameworks.go` | 32 | All 29 listed names in `pythonFlow.frameworkCall`. Three second comparisons distinguish `markupsafe.escape`, `html.escape` and `aiohttp.web.Response`. Preserve the registered Flask redirect, the nested option values `True` and `False` and every return. |
| `calls.go` | 1 | `pythonFlow.call` handles `flask.render_template` early and returns before the generic switch. |
| `code_redirect.go` | 1 | `pythonFlow.interpreterOperation` handles `jinja2.Template`. |
| `html_responses.go` | 1 | `pythonFlow.jinjaFileTemplate` checks only `jinja2.Environment` here. |
| `path.go` | 6 | `pythonFlow.pathOperation` checks all four file keys and checks `flask.send_file` again for the operand. `pythonFlow.pathCall` checks `flask.send_from_directory`. |
| `routes.go` | 1 | `pythonSet.routeFromRegistration` recognizes `fastapi.responses.HTMLResponse`. Keep the single spelling at this site. |
| `summary_witness.go` | 2 | `pythonWitnessCompiler.nativeCall` includes both escape calls. |
| `validation.go` | 1 | `pythonSet.formPolicies` checks `flask.render_template`. |
| `values.go` | 3 | `pythonFlow.madeObject` checks all three environment constructors. |

The other 16 pairs have different roles. Keep the longer names
`flask.render_template_string` in `calls.go` and `code_redirect.go`,
`jinja2.Environment.from_string` in `calls.go`, and
`jinja2.environment.Template` in `code_redirect.go`. Keep two
comments in `html_responses.go`, Go's `html.EscapeString` in
`twig_layout.go` and `twig_write.go` and the two Django redirect
names in the Python rows file. Leave the six model reference and
semantics matches in `analysispacks/code_redirect.go` and `path.go`.

`gopls references -d scan/internal/langpy/frameworks.go:13:22`
finds the declaration, the production call in `calls.go` and a test
of the existing redirect in `destination_names_test.go`.
`gopls references -d scan/internal/langpy/calls.go:14:22`
finds the declaration and the production caller in `values.go` and a test
in `declared_final_names_test.go`.
Recheck both positions before editing.

Leave the request normalization and short `get_json` checks in
`values.go` and `general_entries.go` intact. Keep the final-name
wrapper checks in `calls.go` and suffix extraction for `.connect`.

## Which decision supplies the result

- For the early Flask return pass `extra=request.args.get('e')`
  directly. Require a template render with the extra dependency,
  HTML content and the existing Python HTML contract. A saved
  local may also reach that result through a different path.
- For route registration, return plain request data. Only the
  FastAPI HTML response class selects an HTML return. Exclude
  the Starlette class and a registration without a class option.
- Use a module assignment for each environment constructor
  without a previously bound value. Require the environment and
  evidence of its constructor. The template constructor must miss.
  Separately check the file loader and its literal filename.
- Include positional and keyword-only template source calls,
  imported and locally bound escape roots, and HTML quote options.
  Distinguish the output of each escape before rendering.
- Verify the filename operand and the guard for a settled directory
  and a directory read from the request. Exercise the form policy
  comparison separately.

## Acceptance and tests

1. Add `scan/internal/langpy/declared_framework_calls_test.go`
   before moving the names. Check every qualified name directly
   against the original switch. Check that a short name, wrong case
   and longer spelling miss. Compare all five database driver
   values, request JSON, four file responses, JSON and HTML
   responses, the role of content type, the encoder options,
   trusted wrappers, three environment names and each template
   escape option. For the Flask template call, test the switch
   directly and also exercise its earlier production return.
   Verify exact reversal of all 48 literals with a named comparison
   for every narrower site. Keep the path, route, validation,
   assignment, interpreter and summary rules. Try swapping two
   different response names and changing one narrower comparison
   without altering the full set. Reverse any added imports too.
   Require the corresponding result
   to change and an unrelated neighbor to stay the same.
   Run the same tests twice on both readers. Include
   `TestPythonDestinationConsumers`,
   `TestPathPythonOperands`,
   `TestPythonInputFacts`,
   `TestPythonDBAPIBindings`,
   `TestPythonFrameworkHTMLResponses`,
   `TestPythonResponseContexts`,
   `TestPythonTrustedHTMLDoesNotEscape`,
   `TestJinjaEnvironmentAutoescape`,
   `TestJinjaEnvironmentFromString`,
   `TestPythonFormPolicyIsNotEnforcement`,
   `TestKnownRenderGuessedValue`,
   `TestPageCallOfFlask`,
   `TestCodeRedirectPython`,
   `TestPythonSummaryWitnessParity`,
   `TestPythonRoutes`, `TestPythonFinalNames`,
   `TestPythonFinalNameKeywords` and `TestPhase2PythonFileAPIs`.
2. In `scan/internal/analysispacks/declared_facts_python_test.go`
   require five independent member lists and allocation-free
   lookups on hits and misses. In `declared_facts_test.go` add only
   the five counts. Expect 57 tables and 556 rows. Run
   `TestDeclaredFactsCount` and all Python lookup tests. Require
   `TestReaderNames` and compare `ZAZZLES_READER_WORDS`. Expect
   Python to fall from 1,533 words at 6,675 places to 1,504 at
   6,631 places. Keep other inventories, exception scopes, package
   checks and `TestArchitectureBaseline` unchanged.
3. Rebuild the reader and CLI against the submitted parent and the
   change. Follow the [in-worktree agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Require matching bytes with direct and equal-mode
   `TestCompareApplications` on 25 PHP, 16 JavaScript and 11 Python
   projects in the corresponding reader `testdata` directories.
   Measure the dispatch, enclosing call and project workloads
   including allocations for the reader and elapsed and CPU time
   per project group. Warm both builds. Alternate for at least
   24 pairs in isolation with same-build repetitions. Investigate
   every increase. Report paired changes and percentages separately
   from standalone medians.
4. Update this contract, both specification indexes, the plan and
   the declared facts section of the architecture. Verify formatting,
   builds, vet, documentation, both size counts, offline tests,
   affected race runs, CLI names and architecture with race, and
   separate non-race proofs. Preserve all prior tests, selections,
   timeouts, collectors, goldens, output and model inputs.

## Execution and delivery

After independent contract review, implement and verify in this checkout.
Follow the [execution standard](../../../standards/agent-execution.md#execution-records)
and initiative log. Stop for unresolved scope, output differences or
unexplained costs. One branch, one draft and
[fresh independent reviews](../../../standards/pr-process.md#review-passes-run-in-series).
The lead promotes and verifies Ready only after all checks and decisions
close. Michael retains approval and merge.

## Open questions

None proposed. Each category is already in use.

## Implementation and review change log

2026-12-30 · Initial inventory of qualified framework names.
Independent review identified early returns and required observations
for the narrower comparisons. Added these controls, updated the
reference count and made import reversal explicit. Rechecked the
search and both caller lists on the merged parent. The scope is unchanged.
