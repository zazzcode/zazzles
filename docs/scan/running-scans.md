# Running scans and exporting reports

[Documentation index](../README.md) · [Getting started](getting-started.md) · [Interpret results](interpreting-results.md)

All commands below run from the scanner checkout root. The target application is inspected as source;
it is not cloned, installed, or started by Code Scan.

This page covers running a scan, working offline, exporting SARIF, tuning scan speed and judge
spending, selecting entries, and reading the XSS and remediation view. Every flag, engine internals,
analysis scope and compatibility notes are in the [Reference](#reference) section at the end.

## Run

Build the scanner and configure a decision model. Run the security assessment with the matching
`--judge` flag. [Build instructions](getting-started.md#compile) · [Provider setup](decision-models.md#credentials-and-local-environment)

```bash
./bin/scan --analyze --judge openai --output-dir "$HOME/zazzles-findings" /path/to/app
```

For a scoped calibration run, use `--entry` or `--route`; every finding in that scope is judged. These examples write reports
outside the worktree.

```bash
export SCAN_FINDINGS_DIR="$HOME/zazzles-findings"
./bin/scan --analyze --entry server.ts \
  --judge openai --judge-model gpt-6-luna /path/to/juice-shop
./bin/scan --analyze --entry src/server.ts \
  --judge openai --judge-model gpt-6-luna /path/to/vulnerable-typescript-app
./bin/scan --analyze --entry server/routes.py \
  --judge openai --judge-model gpt-6-luna /path/to/ThreatByte
```

Decision-model assessment is core to security judgment. Inventory, evidence-only inspection
and saved-report rendering can run without calls, but do not complete model assessment.

Each command prints a new run folder. The layout keeps repositories and successive runs separate:

```text
_test-findings/
  juice-shop/
    run-<id>/
      findings.json
      findings.html
      findings.sarif
  vulnerable-typescript-app/
    run-<id>/
      findings.json
      findings.html
      findings.sarif
```

`SCAN_FINDINGS_DIR` is the output root, and `--output-dir <root>` overrides it for one analysis scan.
Use `--output-dir ""` to disable bundle output for one run. Paths are resolved relative to the working
directory; use an absolute path for shared storage. The repository folder is named from the target
root's basename, so clones sharing a basename share that folder but receive separate run folders.
No existing run is overwritten. This local directory is a configurable convention, not a hard-coded
scanner default. You may keep the variable in your ignored `.env`; load it in the invoking shell,
because the scanner does not automatically read `.env` (the tracked `.envrc` plus
[direnv](https://direnv.net) loads it on `cd` — see [getting started](getting-started.md#local-environment-file)).
It is a local filesystem path, not a URL.

Open the printed `findings.html` path in your browser (on macOS: `open /path/to/run/findings.html`).
Entry rows start with Findings, then Review, then Protected counts (highest first), followed by
entry label A–Z and method; blank rows appear last. Click
Entry to sort by entry label, or the grouped Findings / Review / Protected header to sort by
those counts together (highest first, then path A–Z; blank rows last). Click again to reverse.
Expanded rows remain open when reordered.
The **Declaration location** column points to the route declaration. Each expanded finding has its own
**Finding location**. Row-end type pills identify review areas such as SQL Injection, NoSQL Injection,
and Input Validation, alongside their poor-practice/review/protected status. Select a pill to open its
glossary side panel with a definition, coverage, and remediation guidance. A type label alone does
not mean an injection is confirmed. The complete glossary is also available below the grid.

Expand a source row to see the HTTP method and path, findings, validation and operation-protection
explanations, code evidence, unresolved analysis, and remediation recommendations. HTML embeds its
styles, content, and a small sorting script, with native disclosure and glossary controls. No server
or external assets are required; without JavaScript the default findings-first view remains usable. It presents Code Scan results only. JSON retains the richer evidence for agents; SARIF is
the standard interchange format for security-tool integrations. Generated reports contain source
excerpts, so keep them with the same access controls as that source.

## Save and verify a run bundle

For an end-to-end offline example, [build both Go tools and check every
reported caller](../agent/scan-remediation-iterative-improvment-guide.md).
For later binding, include the same approved opaque `--repository-id`
on each capture and keep an [independent job record](../agent/code-scan-evidence.md#bind-a-retained-run).
Validation can succeed without that identity. Binding requires it.

Add `--run-manifest` to an analysis run to save a manifest alongside the
report. This works with an explicit output directory or `SCAN_FINDINGS_DIR`.
An empty or unset effective output root, an incompatible mode, or an extra
target is a usage error and exits 2 before analysis. The `--strings` analysis
alias also accepts the opt-in. Other analysis options keep their usual
behavior, including judge selection and machine-readable stdout.

```bash
./bin/scan --analyze --run-manifest --repository-id my-app --output-dir "$HOME/zazzles-findings" /path/to/app
./bin/scan --validate-run /path/to/saved/run-directory
```

`--run-manifest` creates `scan-run.json` only after all three existing report
files finish successfully. The manifest binds the exact saved `findings.json`
bytes. Its absence marks a directory as incomplete for paired validation, even
when standalone reports are present. A completed publication can still have
unassessed findings, including an offline or stopped-judge run.

When judgment is enabled and the manifest is published, stderr shows
completed, reused, skipped, failed and unrun uses plus transport attempts.
Attempts include retries and discovery. These totals cover the run. Check
the specific `use_id` in `judgment.uses` and its reason before drawing a
conclusion. Zero completions mean no candidate assessment completed.
Discovery or failed requests may still have used the provider. A missing candidate
requires a separate check of caller coverage and behavior. For a skipped
use, resolve the recorded gate and repeat the authorized check when eligible.

After the bundle is saved, and after the judgment line when there is one, stderr
shows one shared code line, also when nothing is shared:

```text
scan: shared code: 2 operations and 1 function the input passes through, reached by 2+ entries, hold 2 findings; 0 wrappers; middleware not listed; see Shared code in findings.html
```

It counts the operations and the functions the input passes through that two or
more entries reach, the distinct findings at those places, and wrappers. It names
a place to read, not a repair; see [Shared code](interpreting-results.md#shared-code).
A run of selected entries (`--route`, `--entry`, `--entry-kind` or `--entry-id`)
adds that places are counted within the selected entries only and that shared use
outside them is not shown. A family selection adds that unjudged records are
counted with their unjudged status.

When uses were skipped, `skipped_by_reason` breaks down the `skipped` total.
For example, `skipped_by_reason[family_filter=4]` means the family selection
excluded four recorded uses from assessment. A missing candidate contributes
nothing to these counts. Check the caller and its declared check separately
before interpreting a disappearance.

Retain the bundle privately outside the target checkout. You can move the
manifest and JSON together and validate the pair offline without the target,
credentials, HTML or SARIF. The command prints one compact JSON summary on
success. Rejected pairs exit 1 with a diagnostic code and no stdout. Keep the
original pair and an independent execution record if you intend to use it for
remediation. Validation checks saved evidence and byte integrity. Qualification
requires observed scope, coverage and independently retained run pins.
[Run manifest fields and diagnostic codes](findings-schema.md#run-manifest) ·
[Import a saved run for remediation review](../agent/code-scan-evidence.md)

## Offline development and troubleshooting

Omit `--judge` to inspect evidence while developing or troubleshooting without paid requests.
The scanner marks semantic assessments `not_run`. You can write a local report bundle or use
stdout for JSON and render the saved evidence separately.

```bash
./bin/scan --analyze --json --output-dir "" --entry server.ts /path/to/app > findings.json
./bin/scan --export-html findings.json > findings.html
./bin/scan --export-sarif findings.json > findings.sarif
```

Exports work offline without the target checkout, credentials, or new model calls, and ignore
`SCAN_FINDINGS_DIR`. Regenerate HTML and SARIF after JSON changes; they are snapshots. If an output
root is configured, `--json` and `--sarif` retain machine-readable stdout and also write the bundle;
the folder location goes to stderr. Text mode prints only the bundle location and artifact names.

### Open a saved run in HTML

Use standalone export for a findings file without a run receipt. The view
shows that run provenance is unavailable. Native findings retain their saved
presentation. Historical reports render from their saved raw evidence and
assessments without rewriting the source file. To preserve recorded run
provenance, supply both fixed siblings from the same run directory explicitly.
Use paths without parent traversal.

```bash
./bin/scan --export-html path/to/run/findings.json \
  --run-manifest-file path/to/run/scan-run.json > review.html
```

The paired command validates the exact pair before writing HTML. It uses the
saved findings and manifest, including the original scanner identity when
available. The HTML renderer has its own identity. The export stays offline
and leaves the input files intact. The command never looks for an adjacent
manifest when the flag is omitted. A missing, unsafe or mismatched input
exits 1 with empty stdout. Invalid flag combinations exit 2. Paired export
uses the same native file safeguards as [run validation](#save-and-verify-a-run-bundle).

For development, `go run ./scan/cmd/scan` accepts the same flags as `./bin/scan`:

```bash
go run ./scan/cmd/scan --list [--json] <path>
go run ./scan/cmd/scan --routes [--json] <path>
```

`<path>` is the root of the application to scan. `--list` and `--routes` are separate modes.
Passing both, or omitting `<path>`, exits `2`. A missing directory exits `1`. Success exits `0`.

`--list` prints the supported source files and language counts. `--routes` prints one
`METHOD path file:line` line per route, then one gap line per gap. Add `--json` for indented
JSON on stdout.

```bash
go run ./scan/cmd/scan --routes --json /path/to/app > graph.json
```

## SARIF output

```bash
go run ./scan/cmd/scan --analyze --judge openai --sarif --entry server.ts <target-root> > findings.sarif
go run ./scan/cmd/scan --export-sarif saved-evidence.json > findings.sarif
```

The second command converts saved scanner JSON offline without a judge request. SARIF retains
route identity, scoped status, source evidence, gaps and illustrative remediation templates. Examples
are unverified suggestions, not applied fixes. `--sarif` and `--json` are mutually exclusive.
The same source JSON can be exported as [standalone HTML](interpreting-results.md).

## Scan speed

These figures were measured on a Mac mini with an Apple M6 (12 cores) and 32 GB of RAM, running macOS 27.0.1 and go1.27.3, on
2026-11-18. The decision model was OpenAI `gpt-6-luna` on an account allowing 5,000 RPM and
2,000,000 TPM, with `JUDGE_RPM=4500` and `JUDGE_TPM=0`. Each judged scan assessed every candidate.
Judging time is the wall clock minus offline analysis.

| Target | Run | Requests | Wall clock | Judging time |
|---|---|---|---|---|
| OWASP Juice Shop `f189f52` | Offline only (`--analyze`, no `--judge`) | 0 | 9.5 s | — |
| OWASP Juice Shop `f189f52` | Full scan, `--judge-concurrency 1` | 157 | 43.0 s | ~33.5 s |
| OWASP Juice Shop `f189f52` | Full scan, `--judge-concurrency 4` (default) | 157 | 19.0 s | ~9.5 s (≈3.5×) |
| OSS OopsSec Store `2d530ef` | Offline only | 0 | 1.3 s | — |
| OSS OopsSec Store `2d530ef` | Full scan, `--judge-concurrency 1` | 114 | 28.2 s | ~26.9 s |
| OSS OopsSec Store `2d530ef` | Full scan, `--judge-concurrency 4` (default) | 114 | 7.2 s | ~5.9 s (≈4.6×) |

For each target, the serial and concurrent scans sent identical requests and received identical
answers, finding statuses and input-token totals: 770,517 for Juice Shop and 483,076 for OopsSec
Store. Concurrency changes only the wall clock.

Transient provider failures are retried, and any other failure affects only its own candidate. Two
concurrent Juice Shop scans measured before this existed each stopped on one 503, at 124 and 148 of
157 requests. Now a scan stops early only when the account fails or the decision model stops
responding; see [judged-scan reliability](decision-models.md#judged-scan-reliability).

Set `JUDGE_RPM` and `JUDGE_TPM` just under the account's request and token limits. The scan judges
every finding that needs it. The local TPM estimate is one token per 3 request
bytes plus 512, about 7,200 for a typical Juice Shop request that the provider reports as about
4,900 input tokens. The timings above were measured with the earlier bytes-plus-4,096 estimate and
`JUDGE_TPM=0`.

## Judge rate and spending controls

`--judge-concurrency` / `JUDGE_CONCURRENCY` and the optional `--judge-rpm` / `JUDGE_RPM` and
`--judge-tpm` / `JUDGE_TPM` pacing settings apply to one scan. The scan judges every finding that
needs it; evidence gates can still settle a use without a request. To scan less, scan one route,
GraphQL resolver or entry. Each record gets at most one follow-up; discovery has its own allowance.
Discovery and assessment share the rate window, and flags override the process environment. Transient
failures are retried up to 3 times, through the same pacing.
Only an account failure or an unresponsive decision model stops new requests. With concurrency
above 1, requests already in flight still
finish and are counted. See the [settings and their interaction](decision-models.md#rate-and-spending-configuration).
Refusals leave incomplete records and a stderr warning. Spending is managed in the provider
account; the scanner has no dollar budget.

## XSS and remediation view

Current reports include bounded server response/template, stored-rendering and browser XSS analysis.
Server/API routes and Browser/client-side sources use separate headings; client rows identify
components/source files and output locations rather than HTTP methods/routes. Selecting an API entry
file limits server registrations; browser discovery still inspects supported scripts in the target.
See [the XSS analysis guide](analysis/xss.md) for protection gates and current limits.

Use **Hide protected results** to focus on Findings and Review. It hides protected records and
protected-only source entries; saved JSON/SARIF and total counts remain unchanged. A Protected result
is scoped to its exact output and evidence, never the entire route/application.

## Common entry selection and tagged checks

`--entry` keeps its registration-file scope. `--route` selects HTTP path patterns only.
Use `--entry-kind http|browser|graphql|grpc` and `--entry-id <exact-snapshot-id>` with
`--analyze`; filters intersect and an empty selection exits 1. An invalid kind exits 2.
IDs identify this source snapshot; portable requirements should use typed identities.
These evidence-only examples let you check entry selection before making paid requests.

```bash
./bin/scan --analyze --entry-kind browser --json --output-dir "" /path/to/app
./bin/scan --analyze --entry server.ts --entry-kind http --route /login --json /path/to/app
```

Checks remain a top-level array of 1–20 records, capped at 64 KiB. Each record uses
legacy `method`/`path` or a tagged `selector`, never both. Unknown fields and incompatible
selector fields are rejected. For example, a portable HTTP check is:

```json
[{"id":"login-sql","selector":{"kind":"http","method":"POST","path":"/login"},"kind":"sql_query","fields":["email"],"validation":"Apply only the application's declared email requirements","protection":"Keep email separate from SQL syntax"}]
```

Selector identities are HTTP `method`/`path`, GraphQL `type`/`field`, gRPC fully qualified
`service`/`method`, or browser `category`/`name` with optional `event`. Optional
`registration_file` narrows any selector to that relative registration file. Selection
never creates an adapter or an operation: discovery requires the supported source bindings in the
adapter subsets below. Existing check kinds are `sql_query`, `nosql_query`,
and `account_creation`. Field names retain their source roles, such as
`args.email` or `request.email`.

Every matched invocation context is evaluated separately. JSON `check_matches` records
entry/context IDs and use counts; `selected_scope` records CLI filters. Zero matches and
matched contexts without supported operations remain explicit gaps, never protection.

### Record a declared logging regression

Use `logging_privacy` to check a known direct logging call in a selected
JavaScript, TypeScript, Python or PHP caller. Give the check an ID beginning
with `logging-privacy:`. Require an exact HTTP method, path and registration
file. For a PHP file entry use `FILE` and the slash-prefixed file path.
Declare one to twelve distinct literal request field keys. The keys can
include local names for authentication secrets, Social Security numbers,
ITINs, EINs or other tax IDs. Their spelling alone supplies no data
classification. Where the login policy does not need usernames in logs,
emitting a raw username is poor practice. Omit authentication secrets
and government or tax ID values from logs.

The approved event is an exact one-argument string literal, up to 128
characters, with no interpolation, formatting arguments or dynamic content.
Use a fixed message or fixed redaction markers such as `[REDACTED]`.
This example contains only synthetic field names and no submitted values.

```json
[{
  "id": "logging-privacy:login",
  "selector": {"kind": "http", "method": "POST", "path": "/login", "registration_file": "routes/auth.js"},
  "kind": "logging_privacy",
  "fields": ["login_name", "secret"],
  "logging_privacy": {"approved_event": "[auth] login attempt user=[REDACTED] password=[REDACTED]"}
}]
```

A complete row identifies either the direct observed transfer of all
declared inputs to a verified logger or the exact approved literal event.
Additional arguments rule out the approved event. If those arguments carry
the declared inputs, the row can still show a complete transfer observation.
A missing log, conditional or ambiguous call, and unresolved provenance
leave the check incomplete. Inspect the saved witness under `check_matches`
to distinguish a direct source operation from unresolved middleware and log destinations.
Keep independent execution, behavior and review evidence for repair verification.

### Rescan one caller during a repair

Use the saved baseline to find the registration file and the caller you
intend to change. After an edit, run the behavior test for that caller
and collect fresh evidence for the same check. Keep the original objective
and the other callers in the work list.

| Select | What the scanner does |
| --- | --- |
| `--entry server.ts` | Restricts registration processing early, using the file relative to the target root. Imported helpers can still contribute evidence. |
| `--route '/orders/:id'` | Matches the exact registered HTTP pattern. Multiple verbs or registrations can share it. |
| `--entry-kind graphql --entry-id "$id"` | Selects a single resolver from the current snapshot. Use the corresponding kind for HTTP, gRPC or browser entries. |

Combine the registration file with the route or ID when you know both.
The scanner still walks the repository to inventory files and may read
shared code. A route, kind or ID alone filters the assembled static report
before model judgment. It can reduce model work while leaving most local
analysis unchanged.

This offline example uses the repository's GraphQL fixture and `jq`.
It resolves `Query.bound` in the current file and stops if the match is
absent or ambiguous. Use a private output directory outside the target.

```bash
target=scan/internal/langjs/testdata/javascript/graphql
output=$(mktemp -d) || exit 1
./bin/scan --analyze --entry server.js --entry-kind graphql \
  --output-dir "" --json "$target" > "$output/entries.json" || exit 1
id=$(jq -er '[.entries[] | select(.graphql.type == "Query" and
  .graphql.field == "bound")] | if length == 1 then .[0].id
  else error("Expected one Query.bound registration") end' "$output/entries.json") || exit 1
./bin/scan --analyze --entry server.js --entry-kind graphql --entry-id "$id" \
  --run-manifest --output-dir "$output" "$target"
```

Reuse a verified ID when it still identifies the intended caller. If an edit
changes the registration, resolve its identity again and review the mapping.
A missing selection exits 1. Never treat it as a successful repair. A
registration-file scan records `entry_inventory_unrecorded` because the
other files' entries were outside its inventory. This limit concerns which
callers were enumerated. The source tree can still qualify as clean when
the scanner has complete observations of every tracked file and directory.
An excluded registration file may have been read as a dependency. An
unread tracked file still prevents binding.

The fixture illustrates selection only. For verification, scan a pinned
Git revision, supply the same opaque `--repository-id` as the baseline
and keep an [independent run record](../agent/code-scan-evidence.md#bind-a-retained-run).
Preserve the baseline checks and assessment settings. A worktree marked
`unknown` cannot bind. If file selection prevents binding, retry with the
route or current entry ID alone and check input coverage again.

Use [batch verification](../agent/code-scan-evidence.md#batch-on-a-selected-repair)
for the selected work and independent behavior proof. A fresh scan of the
integrated revision covering the full original objective is required for
[final verification](../agent/code-scan-evidence.md#final-on-the-integrated-tree).

## Reference

<a id="flags"></a>

### Flags

Each flag of `scan` with the text that `scan -h` prints. A flag that takes a value shows its type.
Write a flag with one or two dashes. Usage forms and the family names are at the top of `scan -h`.

<!-- begin generated scan-flags: go test ./scan/cli -run TestGeneratedFlags -update -->

| Flag | Value | Meaning |
|---|---|---|
| `--analyze` | — | analyze bounded route/browser security evidence; select --judge for the security assessment |
| `--checks` | `string` | JSON file declaring route/method/field security requirements for --analyze |
| `--discover-routes` | — | opt-in model-assisted Node route proposals; unverified bindings remain provisional |
| `--discovery-limit` | `int` | maximum additional model discovery requests with --discover-routes; transient failures are retried up to 3 times (default 3) |
| `--entry` | `string` | relative JS/TS/Python/PHP registration file for --analyze |
| `--entry-id` | `string` | select an exact snapshot entry ID for --analyze |
| `--entry-kind` | `string` | select http, browser, graphql or grpc entries for --analyze |
| `--export-html` | `value` | render saved evidence JSON as HTML without API calls |
| `--export-sarif` | `string` | convert a saved canonical JSON report to SARIF without API calls |
| `--json` | — | emit machine-readable JSON instead of text |
| `--judge` | `string` | decision-model judge: openai, gemini or jev (transmits bounded source evidence) |
| `--judge-concurrency` | `string` | maximum assessment requests in flight; defaults to JUDGE_CONCURRENCY, else 4; 1 is serial |
| `--judge-model` | `string` | judge model; defaults to JUDGE_DECISION_MODEL, gpt-6-luna for openai or gemini-decision-1 for gemini; required for jev |
| `--judge-rpm` | `string` | shared requests per rolling minute; defaults to JUDGE_RPM; 0 disables pacing |
| `--judge-tpm` | `string` | shared estimated input tokens per rolling minute; defaults to JUDGE_TPM; 0 disables pacing |
| `--list` | — | list the source files under the target path and exit |
| `--only-family` | `string` | comma-separated analyzer families to judge exclusively |
| `--output-dir` | `string` | write JSON, HTML and SARIF in a fresh run folder; defaults to SCAN_FINDINGS_DIR |
| `--repository-id` | `string` | opaque, declared repository identity for a run manifest |
| `--route` | `string` | optional exact route path pattern for --analyze |
| `--routes` | — | emit supported route inventories and exit |
| `--run-manifest` | — | write an opt-in run integrity manifest with analysis output |
| `--run-manifest-file` | `value` | validate and render the explicit run manifest alongside --export-html |
| `--sarif` | — | emit SARIF 2.1.0 findings for --analyze |
| `--skip-family` | `string` | comma-separated analyzer families to exclude from judgment |
| `--strings` | — | compatibility alias for --analyze |
| `--trace-dir` | `string` | with --judge, save each exact request/response trace (contains transmitted source) as JSON under this directory for offline replay |
| `--validate-run` | `value` | validate the exact saved evidence pair in this directory |

<!-- end generated scan-flags -->

### What the graph contains

`scan --routes` parses supported JavaScript/TypeScript extensions, `.py` files and PHP. Python route
extraction covers a bounded Flask/Blueprint, Quart, RESTX and FastAPI subset. PHP routes are the
server-mapped files (`/index.php`) and Symfony routes. Django, Falcon, Bottle, Pyramid, aiohttp and
WSGI entries are found by `--analyze` and are not listed here; generated registration and
unresolved dispatch remain explicit coverage work. It skips `node_modules`, `vendor`, `dist`, `build`
and other dependency/output directories listed in `scan/internal/walk`. `--list` also recognizes Go and
Java files; those languages do not yet have route analysis. See [Python limits](python-support.md).

A route is a member call named `get`, `post`, `put`, `patch`, `delete`, `all`, or `use`
whose path is a string literal starting with `/`, or an array of such strings.
`receiver.route('/path').get(handler).put(handler)` is one route per verb, here and in
`--analyze`. Arguments after the path are recorded in order. A member call with one function
argument is unwrapped once, so `wrapper(handler())` keeps both names. An inline function in the
same file contributes its direct call statements. A name with no function body in that file
stays on the route and adds an `unresolved_handler` gap.

The JSON document is `schema_version` 1 with `root`, `routes`, and `gaps`. Each route has
`id`, `method`, `path_pattern`, `framework` (`express`), `registration`, `handler`, and
`steps`. Spans are the file, 1-based lines, and byte offsets. Gap kinds are `dynamic_path`,
`unresolved_handler`, and `parse_error`.

### What it does not follow

The graph is the registration written in the target's own source. It is not an execution
trace.

- Express itself is not parsed. `node_modules` is skipped, so `app.post` stops at the call
  in the application. Router dispatch, `next()`, and Express internals are not steps.
- Imported middleware and handlers are names and source spans only. `login` imported from
  another file is an `unresolved_handler` gap. The body of that file is not attached.
- User middleware defined in the same file is followed only for direct call statements in
  that function. Calls nested in `try`, `if`, `await`, or a `const` initializer are omitted.
- A wrapper is unwrapped one level. The implementation of the wrapper is not opened.
- `app.use(someMiddleware())` with no string path is not a route.
- A path that is not a string literal is a `dynamic_path` gap and creates no route.
- The graph does not decide whether a value was validated or sanitized.

### Route-to-string-use analysis

```bash
go run ./scan/cmd/scan --analyze --judge openai --json --entry server.ts <target-root>
```

Entry paths are relative to the target repository. Use `server.ts` for Juice Shop and
`src/server.ts` for the vulnerable TypeScript sample. Omit `--entry` to consider all selected JS/TS
registration files. Explicit selection avoids conflating training snippets with production scope.

The separate schema v4 evidence report contains typed `entries`, `registrations`,
`dispatch_bindings`, `callables`, `invocation_contexts`, `uses`, `files`, `gaps` and `limitations`.
Each use identifies its entry/invocation context, source fields, ordered local transfer evidence, candidate sink,
snapshot hashes and assessment state. Direct named relative ESM imports, imported handler factories,
local assignment, string expressions and simple object destructuring are supported. Branches,
unknown transformations, middleware, receiver ambiguity, unverified library bindings and external
response continuations remain explicit gaps. A SQL-shaped string logged to the console is not
reported as an SQL call; if it carries a hinted request field, it is a sensitive-data logging record. HTTP client registrations are excluded by the new receiver filter.

Use `--route /rest/user/login` to select an exact path pattern before model requests.
Offline assessment is `not_run`. For provider selection and key instructions, including personal-key
ownership and Jev configuration, see [decision-model setup](decision-models.md).
`--judge openai` uses the primary OpenAI Luna Decisions model and transmits bounded evidence;
The scan judges every finding that needs it. Transient failures are retried up
to 3 times. `--judge-concurrency`
caps how many run at once (default 4; `1` is serial). Manage spending in your API account. A failed assessment or a record whose required evidence alone is over the request limit (`evidence_too_large`) is kept in the
report with its reason and a stderr warning, and the scan exits 0. Only a stopped judge (account failure or unresponsive model) exits 1; see [judged-scan reliability](decision-models.md#judged-scan-reliability). Neither a successful judge call nor offline exit 0 certifies the target.
The graph design and full CFG/interprocedural analysis exceed this first implementation slice.

Use `--only-family deserialization` to assess CWE-502 alone, or `--skip-family input-validation,outbound`
to exclude those families with `--analyze --judge`. Use one of these flags per run. The
[analyzer families](#analyzer-families) list the names. Set defaults with
`JUDGE_ONLY_FAMILY` or `JUDGE_SKIP_FAMILY`.
Excluded model assessments remain unrun without an incompleteness warning. Existing deterministic practice
findings are retained.
Primary security sinks, including XSS and logging, run before standalone validation. Zero-call
observations use no request slots, though requested outbound assessment remains incomplete unless
explicitly excluded. Equivalent entry contexts share one completed decision while preserving each
entry's finding, exact request digest and `deduplicated_from` provenance; derived records carry no
additional usage. Report limitations show the scope and distinct/derived counts.

<a id="analyzer-families"></a>

### Analyzer families

`--only-family` and `--skip-family` take these names, separated by commas. A family assesses
the weakness classes in its row. Languages names the languages its adapters read; a class can be
read in fewer, as the [class table](detection-capabilities.md#vulnerability-families) shows.

<!-- begin generated analyzer-families: go test ./scan/internal/report -run TestGeneratedLists -update -->

| `--only-family` name | Languages | Assesses |
|---|---|---|
| `account` | JS/TS, PHP | [Account enumeration](detection-capabilities/account-enumeration.md), [Weak password recovery](detection-capabilities/weak-password-recovery.md), [Weak password hashing](detection-capabilities/weak-password-hashing.md) |
| `authorization` | JS/TS, PHP | [Credential response disclosure](detection-capabilities/information-exposure.md#credential-fields-in-related-response-records), [Missing authorization](detection-capabilities/missing-authorization.md) |
| `code` | JS/TS, Python, PHP | [Code injection](detection-capabilities/code-injection.md), [Server-side template injection](detection-capabilities/template-injection.md) |
| `command` | JS/TS, Python, PHP | [OS command injection](detection-capabilities/command-injection.md), [Argument injection](detection-capabilities/argument-injection.md) |
| `configuration` | JS/TS, PHP | [Insecure configuration](detection-capabilities/insecure-configuration.md) |
| `deserialization` | JS/TS, Python, PHP | [Unsafe deserialization](detection-capabilities/unsafe-deserialization.md) |
| `exposure` | JS/TS, PHP | [Information exposure](detection-capabilities/information-exposure.md) |
| `input-validation` | JS/TS, Python, PHP | [Standalone input validation](detection-capabilities/input-validation.md), a practice check |
| `logging` | JS/TS, Python, PHP | [Sensitive data in logs](detection-capabilities/sensitive-data-logging.md) |
| `mass-assignment` | JS/TS, PHP | [Mass assignment](detection-capabilities/mass-assignment.md) |
| `nosql` | JS/TS | [NoSQL injection](detection-capabilities/nosql-injection.md) |
| `outbound` | JS/TS, Python, PHP | [Outbound calls](analysis/ssrf.md#destination-origin), an observation without model questions |
| `path` | JS/TS, Python, PHP | [Path traversal](detection-capabilities/path-traversal.md) |
| `pollution` | JS/TS | [Prototype pollution](detection-capabilities/prototype-pollution.md) |
| `redirect` | JS/TS, Python, PHP | [Open redirect](detection-capabilities/open-redirect.md) |
| `sql` | JS/TS, Python, PHP | [SQL injection](detection-capabilities/sql-injection.md) |
| `ssrf` | JS/TS, Python, PHP | [Server-side request forgery](detection-capabilities/server-side-request-forgery.md) |
| `upload` | JS/TS, Python, PHP | [Unrestricted file upload](detection-capabilities/file-upload.md) |
| `xss` | JS/TS, Python, PHP | [Cross-site scripting](detection-capabilities/cross-site-scripting.md) |

<!-- end generated analyzer-families -->

### Explicit route validation checks

Use a requirements file to declare the method, path, fields and separate validation/protection
constraints. This avoids guessing business requirements from a helper's name or a missing regex.
This calibration example uses two checked-in Juice Shop cases, one route each.

```bash
for route in /rest/user/login /api/Users; do
  go run ./scan/cmd/scan --analyze --judge openai --json --entry server.ts --route "$route" \
    --checks .zazz/evaluation/juice-shop/validation-checks.json <target-root>
done
```

Checked output adds
relevant middleware/helpers/model context, local registration control edges, required evidence roles,
blocking vs coverage gaps, and a scoped finding status. `supported_potential` is an advisory finding
under the declared models, not runtime confirmation or completed independent review. See the
[results guide](interpreting-results.md). Dependency vulnerabilities are reported by
[Dependency Audit](../audit/README.md), not by Code Scan. Automatic claim assembly for
novel repositories remains incomplete; see [discovery design](../../.zazz/architecture/evidence-and-claims.md#discovery-on-novel-target-repositories).

### Analysis naming and saved-report compatibility

`--analyze` selects bounded security analysis of route and browser candidate uses. The previous
`--strings` flag remains a compatibility alias. Both perform the same analysis; add an explicitly
configured `--judge` for the required model-assessed security workflow.

Fresh analysis JSON uses `schema_version: 4`, `presentation_version: 7`, and
`analysis_guidelines` metadata. Route inventory stays on schema 1 and is a
separate document type. Offline HTML and SARIF exports accept saved analysis
schemas 1, 2, 3 and 4, subject to validation. Malformed or unsupported reports
exit 1 with a reason on stderr and empty stdout.

Saved v1 and v2 reports are converted once for rendering and preserve their
original `source_schema_version` and historical answers. Saved v3 reports keep
their v3 provenance. These files, including re-encoded historical reports,
support investigation only. The remediation reader requires native v4 with
presentation 7 and validates persisted identities and evidence before any
rendering. See the [saved findings contract and compatibility matrix](findings-schema.md).

### Bounded Apollo GraphQL analysis

`--analyze` discovers verified named `ApolloServer` imports from `@apollo/server` in JS/TS,
with immutable literal `typeDefs`/`resolvers` options and inline, local named or relative-imported
named resolver functions. Query, Mutation and explicitly bound object-field resolvers have separate
entries and invocation contexts. Use `--entry-kind graphql`, `--entry-id <snapshot-id>` or a typed
check selector such as `{"kind":"graphql","type":"Query","field":"search"}`. `--entry` scopes
registration files; `--route` remains HTTP-only. Reports label fields such as `Query.search`, with
schema, registration, callable and sink source locations, rather than inventing HTTP routes.

The SDL reader accepts object/input fields, arguments, list/non-null types, scalars, enums and
comments in unescaped literal strings/templates, or a default import of a local literal `.graphql`
file. Local SDL imports are read as source bytes inside the selected root, including symlink checks;
loaders and target code are never executed. Fixtures pin Apollo Server 4, GraphQL 16 and Sequelize 6;
other versions are unverified compatibility assumptions. No package installation is needed for scans.

Only declared argument projections have external input provenance. Parent, context and info remain
independent unknown origins; a schema edge does not prove a parent-result transfer. Existing SQL
library contracts, actual value transfers and completeness establish the evidence for each
claim. The judge assesses that evidence, and scanner policy validates the answers. SDL type/scalar/directive names establish neither SQL protection nor business validation.
Offline discovery is unassessed; a local-stub test result is not model accuracy or runtime validation.

Unsupported composition, SDL extensions/directives/default values/descriptions/custom roots,
subscriptions, federation, executable custom scalars, arbitrary wrappers/loaders, destructured/default
resolver parameters, additional Apollo options and default resolvers retain explicit gaps. Literal
maps with mutation, aliases escaping their construction or unresolved calls cannot establish binding.
Parent-result transitions are not modeled. Limits are 128 schema fields per constructor and a
conservative 10,000 derived-record budget per scan (five reserved records per field); SDL additionally
has 32,768 tokens, 4,096 object fields, 16 nested type levels and a 2 MiB source limit. Reached limits
retain located gaps and unexpanded remainder counts. Existing helper/value-flow limits still apply.

### Bounded Node.js unary gRPC analysis

`--analyze` discovers verified `@grpc/grpc-js` Server construction and `addService` calls in
JS/TS, joined to `@grpc/proto-loader` literal `loadSync` and `loadPackageDefinition` service
projections. Namespace/default/named imports and literal CommonJS namespace requires are supported.
Literal maps bind inline, local named or relative-imported named handlers. Original proto method
keys take precedence; ordinary lower/UpperCamel and snake_case names also support the loader's
lowerCamel alias. Acronym fallback names remain unresolved; their exact proto spelling is supported.
Each server instance and registration retains its own invocation context, even with a shared callable.

Use `--entry-kind grpc`, `--entry-id <snapshot-id>` or a tagged check selector such as
`{"kind":"grpc","service":"fixtures.search.SearchService","method":"Raw"}`. Reports label
`fixtures.search.SearchService/Raw` with registration, proto, callable and actual sink locations.
Zero-use and unsupported streaming methods remain visible; HTTP method/path values are not invented.

Proto paths are literal `.proto` paths under the selected root, assuming the application's process
working directory is that root. Absolute paths, root escapes and escaping symlinks are rejected.
The bounded syntax reader accepts proto3 packages, services, RPCs, local messages and ordinary
scalar/message fields, including optional/repeated fields and comments. `keepCase` may be a literal
boolean; default field projections use protobufjs 7's underscore/lowercase conversion, preserving the first
character. Colliding converted field names retain an unresolved-message gap. Types and
decoding establish neither application validation policy nor SQL protection. Only request fields
have request-data provenance; metadata, context and callback roles remain independent unknowns.
Supported aliases/helper transfers reuse existing SQL analysis and claim-completeness gates.

Imports/include paths, nested/enum/map/oneof declarations, options, generated stubs, dynamic
composition, interceptors, arbitrary wrappers and streaming execution retain explicit gaps.
Unknown mutation/escapes cannot establish immutable descriptor or handler bindings. Limits are
2 MiB/proto, 32,768 tokens, 4,096 parsed methods, 128 derived methods per registration and a
conservative 10,000 derived records per scan (five reserved per method, including prior GraphQL
records in either discovery order). Descriptor/alias expansion stops at 16; reached bounds retain located gaps and remainder
details. Existing helper depth/count and transfer limits also apply.

The [gRPC Node tutorial](https://grpc.io/docs/languages/node/basics/) describes the underlying API.
Source-only fixtures declare grpc-js 1.14.0, proto-loader 0.8.0, protobufjs 7.5.3 and Sequelize 6.37.7; installed target
versions remain unverified assumptions. Scanning never installs dependencies, executes handlers or
runs generators. Offline discovery remains unassessed; local-stub protection controls prove scanner
policy behavior, not model accuracy or application runtime behavior. Real gRPC application evaluation
has not been performed.

### Cross-entry verification evidence

The [acceptance results](../../.zazz/evaluation/common-entry-dispatch-results.md#cross-entry-acceptance-2026-11-05)
compare existing HTTP/browser samples with source-only event, dynamic HTTP, GraphQL, gRPC and mixed
fixtures. Fresh full real-judge runs now complete all1146 eligible assessments across seven example
apps. Paid results, offline discovery, synthetic policy controls and historical answers remain separate
evidence. Supported source-reference checks and format compatibility pass; model completion does not
establish exhaustive accuracy or runtime exploitability. Mandatory rendered report review is
complete through bounded inspection of the user-opened localhost HTTP tab; human review/merge remains pending.


Verified request-controlled outbound destinations may produce an SSRF claim. Grouped outbound
observations retain origin evidence and remain unassessed. Exporting a saved report preserves
its assessment state. [SSRF coverage](detection-capabilities/server-side-request-forgery.md) ·
[Decision-model scope](decision-models.md#outbound-observations)
