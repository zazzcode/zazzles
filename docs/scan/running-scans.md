# Running scans and exporting reports

[Code Scan documentation](README.md) · [Getting started](getting-started.md) · [Interpreting results](interpreting-results.md) · [Decision models](decision-models.md)

This page covers running a scan, choosing what to scan, keeping and checking the result, and working
offline. [All flags](#flags) and [family names](#analyzer-families) are at the end. Providers, keys, speed
limits and failed requests are in [decision models](decision-models.md).

Run the commands from the scanner checkout root. Code Scan reads the target as source. It does not
install, build or start it.

## Run

[Build the scanner](getting-started.md#compile) and
[set the key of one provider](decision-models.md#credentials-and-local-environment). Then:

```bash
./bin/scan --analyze --judge gemini --output-dir "$HOME/zazzles-findings" /path/to/app
```

The scan judges every finding that needs it. Without `--judge` you get the evidence and what the
scanner's own rules settle ([work offline](#offline-development-and-troubleshooting)).

With an output root, each scan writes a new folder and prints its location. It never overwrites
another run:

```text
zazzles-findings/
  app/
    run-<id>/
      findings.html    for people
      findings.json    all evidence, for tools and coding agents
      findings.sarif   for tools that read SARIF 2.1.0
```

Open `findings.html` in a browser. [How to read it](interpreting-results.md#read-one-result)

Each file appears in the run folder only when it is complete. A scan that is stopped part way may leave a hidden partial file,
such as `.findings.json.partial`, and that run is not published: delete its folder.

**Where the folders go.** `--output-dir` sets the root for one scan, and the variable
`SCAN_FINDINGS_DIR` sets it for all. **There is no default folder:** without both, the result is only
printed and no file is saved, also after a scan with paid requests. `--output-dir ""` writes no files. A relative path starts at
the working directory. The folder `app` is the name of the scanned directory, so two checkouts with
the same name share it. Keep the root outside the target, and protect it like the source: reports
contain excerpts of it.

**Keep scan results out of repositories.** Keep the whole bundle in a local folder or in a shared
folder that only your team can open. Do not store scan results in a repository, and never in a public
one: a report lists known vulnerabilities that are not fixed yet, with the exact file and line.

**Output on the terminal.** `--json` or `--sarif` prints that format to stdout, and the files are written as
well when an output root is set. You can use one of the two.

**Exit codes.** 0: the scan ran to the end, also when single assessments are incomplete. 1: the scan
could not start or write its files, a [selection](#choose-what-to-scan) had no match, or [the judge
stopped](decision-models.md#judged-scan-reliability). 2: a wrong argument or an invalid setting, such as
`JUDGE_RPM`. An exit code never says
that the application is safe.

For development, `go run ./scan/cmd/scan` takes the same flags as `./bin/scan`.

<a id="common-entry-selection-and-tagged-checks"></a><a id="common-entry-selection"></a>

## Choose what to scan

Without a selection, Code Scan analyzes every entry it finds. To scan less, select entries. Every
finding in the selected entries is judged.

| Select | Effect |
| --- | --- |
| `--entry server.ts` | Entries registered in this file. The path is relative to the target root. Imported code is still read. For a Java file, see [Java scan scope and coverage](#java-scan-scope-and-coverage) |
| `--route '/orders/:id'` | Entries with exactly this HTTP path pattern, [as a report shows it](#route-paths). Several methods can share it |
| `--entry-kind graphql` | `http`, `browser`, `graphql`, `grpc` or `function` entries |
| `--entry-id "$id"` | One entry, by its ID in a report of the same source. An edit can change the ID |

<a id="route-paths"></a>**The path for `--route`.** Take it from a report of `--analyze` with the same `--entry`. The path of a mounted
router has the prefix of each mount that is read, as in `app.use('/api', r)`, also for a router in the same file
([which mounts are read](analysis/node-inputs.md#values-of-a-route)). With `--entry` on the router's own file it has
no prefix. `--routes` always shows the path without the prefix.

Selections combine: an entry has to match all of them. `--route`, `--entry-kind` or `--entry-id`
without a match exits 1, and so does an `--entry` file that does not exist. **An `--entry` file that
registers nothing exits 0 with no entries,** so check the number of entries. A route, kind or ID is applied after the source was read, so it saves model requests but little local
work.

```bash
./bin/scan --analyze --entry server.ts --route /login --judge gemini /path/to/app
./bin/scan --analyze --entry-kind browser --json --output-dir "" /path/to/app
```

With `--entry` on a JS/TS server file, the JS/TS reader can still analyze browser code in the target.
Add `--entry-kind http` to leave it out. A Java, Python or PHP file selection runs only its own reader.
See [mixed web projects](#mixed-web-projects).

<a id="route-to-string-use-analysis"></a>

**Select weaknesses.** `--only-family sql,nosql` judges only these [families](#analyzer-families),
and `--skip-family input-validation,outbound` leaves families out. Both need `--judge`, and you can
use one of them in a scan. `JUDGE_ONLY_FAMILY` and `JUDGE_SKIP_FAMILY` set defaults; a flag together
with the default of the other one is an error, so unset it. Records of the other families stay in
the report without an assessment, and findings from the scanner's own rules stay findings.

**Find routes that the scanner does not recognize.** `--discover-routes` asks the model for possible
routes in Node.js code. They are proposals, not entries. [Model-assisted
discovery](analysis/node-inputs.md#opt-in-model-assisted-discovery)

### See the files and routes first

```bash
./bin/scan --list /path/to/app
./bin/scan --routes --json /path/to/app > routes.json
```

`--list` prints the source files it recognizes and a count for each language. It lists both Go and Java files.
Folders such as `node_modules`, `vendor`, `dist` and `build` are left out.

`--routes` prints `METHOD path file:line` for each route, then the gaps. It is a quick list and not
the list of entries of a scan:

- It covers Express-style registrations in JavaScript and TypeScript, Next.js route handlers and `pages/api`, Flask, Quart,
  RESTX and FastAPI, PHP files, Symfony routes and annotated Java handlers. Next.js pages and Server
  Actions, Hapi routes, Fastify `route({...})`, Django, Falcon,
  Bottle, Pyramid, aiohttp, WSGI, browser, GraphQL and gRPC entries appear only with `--analyze`.
- An Express path has to be a text in the code that starts with `/`, `'*'`, or a list of such texts. A path
  from a constant, an expression or a regular expression gives a `dynamic_path` gap and no route. Another
  text that does not start with `/` gives neither. A handler from another file gives an `unresolved_handler`
  gap. A file that cannot be parsed gives `parse_error`.
- It does not check that the object is an Express application, so it can list a route that
  [`--analyze`](analysis/node-inputs.md#supported-http-boundary) does not analyze. For the same reason it leaves out `app.head(...)`
  and `app.options(...)`, which `--analyze` reads.

The JSON has `schema_version` 1 with `root`, `routes` and `gaps`. A route has `id`, `method`,
`path_pattern`, `framework`, `registration`, `handler` and `steps`. Positions are the file, lines from
1 and byte offsets. It says nothing about protection.

### Rescan one caller during a repair

Find the registration file and the caller in the saved report. After an edit, run the behavior test for
that caller and scan it again. Keep the original goal and the other callers on your list.

This example runs offline on a fixture of this repository and needs `jq`. It finds the ID of the
GraphQL field `Query.bound` and stops when there is not exactly one match:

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

- When an edit changes the registration, look the ID up again. A selection that matches nothing is not a
  repair.
- To verify a repair, scan a committed revision with the `--repository-id` of the first scan and the
  same checks and assessment settings, and keep an [independent run
  record](../agent/code-scan-evidence.md#bind-a-retained-run). A worktree whose state is `unknown`
  cannot be bound to a commit.
- A scan with `--entry` records `entry_inventory_unrecorded`, because it did not list the entries of
  other files. If that or an unread file prevents the binding, use the route or the entry ID alone.
- At the end, scan the integrated revision for the whole original goal.
  [Batch verification](../agent/code-scan-evidence.md#batch-on-a-selected-repair) ·
  [Final verification](../agent/code-scan-evidence.md#final-on-the-integrated-tree)

## Mixed web projects

Scan the common project root to include both the backend and external browser scripts. For a single-page
application (SPA) with `api/` and `ui/`, scanning just `api/` leaves the UI outside the scan. Use a browser
filter on the common root to keep only browser entries after discovery.

```bash
./bin/scan --analyze --json --output-dir "" /path/to/project
./bin/scan --analyze --entry-kind browser --json --output-dir "" /path/to/project
```

The same JavaScript and TypeScript reader handles scripts in an MVC project and in a separate UI module.
Examples include Java static resources, Python static directories, Drupal theme scripts and Symfony assets.
Selecting a Java, Python or PHP backend file with `--entry` omits the separate JS/TS runner. The Python reader
can also [read supported inline scripts in templates](python-support.md#entries-and-request-values).

Finding an external script does not establish that a template loads it or that its requests reach a particular
server route. The layout examples cover external source files. They make no claim about Drupal library manifests,
Twig rendering, Java view engines or links across separate repositories.

## Java scan scope and coverage

For a project with `A.java`, `B.java`, `app.js` and `main.go`, these commands save the findings and run manifest.

```bash
./bin/scan --analyze --entry A.java --run-manifest --output-dir "$HOME/zazzles-findings" /path/to/app
./bin/scan --analyze --run-manifest --output-dir "$HOME/zazzles-findings" /path/to/app
```

- With `--entry A.java`, only Java runs and only `A.java` supplies [callables](detection-capabilities.md) and HTTP entries.
  The manifest excludes `B.java` with `entry_not_selected`. With `--entry app.js`, both Java files get `runner_not_selected`.
- The full scan lists `java` and `javascript` in `scope.applied.runners` in `scan-run.json`. Both Java files have
  `java_source` evidence in `findings.json`, even if `B.java` declares only abstract methods. Go stays excluded
  with `runner_unsupported`.
- For a named query or header string, the `path` family follows `Files.readString(Path.of(value))`
  directly or through one same-class helper. Both Java types must resolve. See the
  [path analysis limits](analysis/path-traversal.md#coverage-and-limits).
- With `--only-family sql` in a judged scan, Java contributes [calls with SQL statement text](detection-capabilities/sql-injection.md#java-handlers).
  The reader distinguishes a request value inside the statement from one in a separate argument.
  Whether the call executes SQL is a separate question.
- The `command` family follows [Java process arguments](analysis/command-injection.md#java-process-arguments)
  in one inline string array. The report separates the executable from each argument. Platform
  assumptions and unresolved earlier calls limit what the scanner can conclude.
- The `code` family follows [Java script source](analysis/code-injection.md#java-script-source)
  into `ScriptEngine.eval(String)` and [inline template source](analysis/code-injection.md#java-inline-templates)
  into `Handlebars.compileInline(String)`. The receiver and argument distinguish the two
  operations. A template resource name or render value alone produces neither claim.
- The `deserialization` family follows a named HTTP string into
  [XStream.fromXML(String)](analysis/deserialization.md#java-http-strings).
  The record stays in Review because the installed version and type permissions remain unknown.
- The `outbound` family records a [fixed Java destination](analysis/ssrf.md#java-fixed-destinations)
  passed to `RestOperations.headForHeaders(String)`, including in a handler with no request parameters.
  The observation has no questions.
- The `redirect` family follows a named HTTP field to the single destination of
  [a Java servlet redirect](analysis/open-redirect.md#java-servlet-destinations). The handler can
  pass the field and the response object separately to one same-class helper.
- A [supported Java handler](detection-capabilities/sensitive-data-logging.md#java-handlers) has its own HTTP entry.
  A class with `@WebServlet` has one for `doGet` and one for `doPost`. Only the `sql` family reads
  [servlets](detection-capabilities/sql-injection.md#java-servlets). The other families record nothing in them and leave no gap that says so.
  Adding `--route /one` keeps callables referenced by matching entries. If only `app.js` registers `/one`, Java source
  evidence stays and the Java definitions drop out.
- The scan can also save [a Java method handed to another object](how-it-works/middleware-by-language.md#java)
  in `shared_code.registrations`. A registration alone adds no route, check or judgment.
- A selected Java HTTP entry gives the `java` coverage event state `partial`. Its row is `unknown` with reason
  `partial_analysis`. With no selected Java entry, the event is `syntax_only` and the row is `unsupported` with reason
  `syntax_only`. Both rows are incomplete. Neither event carries an entry, invocation or check ID.
- A syntax error or syntax traversal limit leaves a gap and no definitions for that file. A file over 2 MiB
  stops the Java run. Exhausting the helper budget leaves a gap and retains entries already discovered.
- Older saved runs can still show `runner_unsupported` for Java with no Java runner. Validate the original pair
  with `--validate-run` and read the coverage recorded at the time.

<a id="explicit-route-validation-checks"></a>

## Declare your own requirements

The scanner does not guess a business rule from a name or a missing pattern. Declare the rule in a JSON
file and pass it with `--checks`:

```json
[{"id":"login-sql","selector":{"kind":"http","method":"POST","path":"/login"},"kind":"sql_query","fields":["email"],"validation":"Apply only the application's declared email requirements","protection":"Keep email separate from SQL syntax"}]
```

```bash
./bin/scan --analyze --judge gemini --entry server.ts --route /login --checks checks.json /path/to/app
```

- The file holds a list of 1 to 20 checks and at most 64 KiB. An unknown field is an error.
- `kind` is `sql_query`, `nosql_query`, `account_creation` or `logging_privacy`.
- A selector names an HTTP `method` and `path` ([as a report shows it](#route-paths)), a GraphQL `type` and `field`, a gRPC `service` (full
  name) and `method`, or a browser `category` and `name` with an optional `event`.
  `registration_file` narrows any of them to one file. In place of `selector`, an HTTP check can
  have `method` and `path` directly.
- `fields` are the names of request fields, such as `email`, `args.email` or `request.email`.
- A check never creates an entry or an operation. Each match is listed in `check_matches` with its
  entry and the number of uses. No match, or a match without a supported operation, is a gap and not
  protection.

Two checks for Juice Shop are in
[validation-checks.json](../../.zazz/evaluation/juice-shop/validation-checks.json).

### Record a declared logging regression

A `logging_privacy` check looks at one direct log call in one JavaScript, TypeScript, Python or PHP handler.
It shows either that the declared fields reach the log, or that the log holds exactly the approved text.

```json
[{
  "id": "logging-privacy:login",
  "selector": {"kind": "http", "method": "POST", "path": "/login", "registration_file": "routes/auth.js"},
  "kind": "logging_privacy",
  "fields": ["login_name", "secret"],
  "logging_privacy": {"approved_event": "[auth] login attempt user=[REDACTED] password=[REDACTED]"}
}]
```

- The ID starts with `logging-privacy:`. The method, path and registration file are required. For a
  PHP file, use the method `FILE` and the path of the file with a leading slash.
- `fields` are 1 to 12 request field names. A name alone does not say how sensitive the data is.
- `approved_event` is the only argument of the log call: a fixed text of at most 128 characters,
  with no values in it.
- The check stays incomplete when the log is missing, conditional or ambiguous. The evidence is in
  `check_matches`.
- Keep passwords, tokens, and government or tax IDs out of logs. A raw user name in a log is a poor practice
  when the login policy does not need it.

## Save and verify a run bundle

Add `--run-manifest` when you want to use a report for remediation or prove later what was scanned.
It adds `scan-run.json`, which records the source that was read, the selection, the coverage, the
judgments and the hash of `findings.json`. It needs an output root.

```bash
./bin/scan --analyze --judge gemini --run-manifest --repository-id my-app \
  --output-dir "$HOME/zazzles-findings" /path/to/app
./bin/scan --validate-run /path/to/saved/run-directory
```

- **`--repository-id`** is a name that you choose and use for every scan of the repository. Without
  it a run is valid, but cannot be [bound](../agent/code-scan-evidence.md#bind-a-retained-run) to a
  later one.
- **`scan-run.json` is written last.** A folder without it is incomplete for verification. A folder
  with it can still hold findings that were not judged.
- **Keep the bundle private and outside the target checkout.** `findings.json` and `scan-run.json`
  together can be moved and checked offline, without the target, a key, HTML or SARIF.
- **`--validate-run`** prints one line of JSON, or exits 1 with a diagnostic code. It shows that the
  two files belong together. Someone who can write both can still make a matching pair, so keep a
  separate record of the job.

**What stderr says.** With the manifest, a judged scan prints how many uses were completed, reused,
skipped, failed and not run, and the number of requests it sent (`transport_attempts`, with retries
and discovery).
`skipped_by_reason[family_filter=4]`, for example, says that your family selection left out four
uses. These totals cover the whole run. The result of one use is in `judgment.uses`. An operation
that the scanner did not find is in none of these counts.

Every scan that writes files also prints one line about
[shared code and middleware](interpreting-results.md#shared-code): the places and the rows (cards)
they stand on, the problems to check there and in the whole report, each counted once, and the facts
listed after the rows. Its last number counts the
[registered functions](interpreting-results.md#registered-functions) with the marks and base classes that
the scan saves in the same way. One entry alone can reach a
place on a card. Without a card the line begins with the problems:

```text
scan: shared code and middleware: 2 places on 2 cards, each card reached by 2+ entries, hold 2 problems to check (vulnerable=0 exposed=0 poor-practice=0 review=2); problems to check in all 4 (settings 0, single entries 2); 1 function the input passes through and 0 wrappers listed as facts; other functions or classes recorded as facts: 0; see Shared code and middleware in findings.html
```

[Fields and diagnostic codes](findings-schema.md#run-manifest) ·
[Use a saved run for remediation](../agent/code-scan-evidence.md)

<a id="offline-development-and-troubleshooting"></a>

## Work offline

Without `--judge` no request is sent and no key is needed. Assessments are `not_run`.

```bash
./bin/scan --analyze --json --output-dir "" --entry server.ts /path/to/app > findings.json
./bin/scan --export-html findings.json > findings.html
./bin/scan --export-sarif findings.json > findings.sarif
```

The two exports need only the saved JSON: no target, no key and no request. They do not follow later
changes of the JSON, so export again.

### Open a saved run in HTML

To keep the origin of the run in the page, name both files of the same run folder. Use paths without `..`:

```bash
./bin/scan --export-html path/to/run/findings.json \
  --run-manifest-file path/to/run/scan-run.json > review.html
```

The command checks the pair first. A missing or changed file exits 1 and prints no page. Without
`--run-manifest-file` the page says that the origin of the run is unavailable; the command never
looks for the manifest itself. The saved files stay as they are.

<a id="sarif-output"></a>

### SARIF

SARIF holds the route, the status, the source evidence, the gaps and example repairs. The examples
are suggestions that nobody tested, so the SARIF field `fixes` is never used. [How a result looks in
SARIF](interpreting-results.md#why-sarif-has-fewer-results)

The level follows the result, so a host that lists or gates on errors sees what is confirmed:

| Result | `kind` | `level` |
|---|---|---|
| Confirmed vulnerability, Confirmed data exposure | `fail` | `error` |
| Poor practice | `fail` | `warning` |
| Review | `review` | `note` |
| Protected | `pass` | `none` |
| Not applicable | `notApplicable` | `none` |

SARIF has one result for each problem, as the page shows it: one operation, one type, one home.
Its worst record represents it and gives its rule, level and location. `properties.scan.members`
lists every record of the problem with its own entry, use, finding, status and rule, so each caller
and its own result stay visible. An outbound request record also has its own `outboundProof`: the
digest of the destination claim it was grouped by. Two callers with different proofs keep their
own values in one result. `scan.home` names the home (`settings`, `shared` or `route`); a result in shared
code has `scan.cardId`, and one at a page that includes the file has `scan.ownerEntryId` and
`scan.directEntryId`. A member whose semantic assessment did not complete has that status,
`not_run` or `failed`, in its own `assessmentStatus`; the field is left out when the assessment
completed. The result also gets one note for each such status, which names the problem as the
message does and counts the members, such as "SQL Injection at lib/store.php:9: semantic
assessment not_run on 1 of 3 records". A failed member makes `executionSuccessful` false.

The key `partialFingerprints["zazzlesProblem/v1"]` is the problem key: a SHA-256 of the file,
the start and end byte and the type, with the entry for a problem at one entry or page, or the
target for a setting. A problem in shared code has no entry in its key. The key stays when a
caller joins or leaves, when a status changes or when another record becomes the worst. It
changes when the operation moves, its type changes, or the problem gets another home, such as a
problem that becomes shared. A record without a byte range has no key.
[The fields](findings-schema.md#shared-code)

`--export-sarif` reads the saved findings and the saved cards, as the page does. A report whose
shared code was saved under another rule than this build writes asks for a rescan:
`--validate-run`, `--export-html` and `--export-sarif` stop with one message that names the rule
and asks for a rescan with this build. A report of another version gets the same kind of message
first ([reports of another version](#analysis-naming-and-saved-report-compatibility)).

<a id="sarif-migration"></a>

#### SARIF from an earlier build

Builds before 2026-12-18 wrote one result for each record or saved fold. A fold of records with
one status at one operation had `zazzlesSinkGroup/v1` and listed the others in
`scan.groupedUseIds`; an outbound observation had `zazzlesOutboundGroup/v1`. Now:

- A result has one key, `zazzlesProblem/v1`. Keys of an earlier build are not carried, so a
  host that tracks alerts by fingerprint sees each alert as new once.
- A confirmed vulnerability has the level `error`. Builds before 2026-12-20 wrote `warning`, so a
  host that gates on errors can fail on a report that passed before. The message names the result in
  full, such as "Confirmed vulnerability on /a.php".
- `scan.groupedUseIds` is gone: read `scan.members`. `grouped_use_ids` and `grouped_into` stay in
  the saved JSON.
- A host that keys alerts by rule, file and line can close and reopen an alert once, such as
  where a Confirmed vulnerability and a Review record at one line were two results and are now one. A problem
  whose records have two rules shows the worst record's rule. No code scanning host was tested.

<a id="analysis-naming-and-saved-report-compatibility"></a>

### Reports of another version

The exports and `--validate-run` read the report that this build writes: `schema_version` 4 and
`presentation_version` 7. A report of another version is not converted. They exit 1 before any
other check, leave stdout empty, and print one message that names the version found and asks for
a rescan:

```text
scan: this report has presentation_version 6; this build reads presentation_version 7: rescan the application with this build
```

Scan the application again with this build. [The saved format](findings-schema.md)

`--strings` is an old name of `--analyze`.

## Scan speed

Measured on 2026-11-18 with OpenAI `gpt-6-luna` on an Apple M6 with 12 cores. Later versions can send a
different number of requests.

| Application | Requests | Offline analysis | Judged scan, default settings | Judged scan, one request at a time |
|---|---:|---:|---:|---:|
| OWASP Juice Shop | 157 | 9.5 s | 19.0 s | 43.0 s |

More requests at the same time change only the duration, not the requests or the answers that are
used. A low request or token rate makes a scan slower
([rates](decision-models.md#rate-and-spending-configuration)). In Python and PHP, a handler with 26
independent optional conditions takes more than a minute, and each further one multiplies the time
([code that takes long](how-it-works/bounds-and-gaps.md#slow-code)). [How it was
measured](../../.zazz/evaluation/architecture-baseline.md) · [Requests of newer
scans](../automation.md#cost)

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
| `--entry` | `string` | relative JS/TS/Python/PHP/Java entry file for --analyze |
| `--entry-id` | `string` | select an exact snapshot entry ID for --analyze |
| `--entry-kind` | `string` | select http, browser, graphql, grpc or function entries for --analyze |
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
| `code` | JS/TS, Python, PHP, Java | [Code injection](detection-capabilities/code-injection.md), [Server-side template injection](detection-capabilities/template-injection.md) |
| `command` | JS/TS, Python, PHP, Java | [OS command injection](detection-capabilities/command-injection.md), [Argument injection](detection-capabilities/argument-injection.md) |
| `configuration` | JS/TS, PHP | [Insecure configuration](detection-capabilities/insecure-configuration.md) |
| `deserialization` | JS/TS, Python, PHP, Java | [Unsafe deserialization](detection-capabilities/unsafe-deserialization.md) |
| `exposure` | JS/TS, PHP | [Information exposure](detection-capabilities/information-exposure.md) |
| `input-validation` | JS/TS, Python, PHP | [Standalone input validation](detection-capabilities/input-validation.md), a practice check |
| `logging` | JS/TS, Python, PHP, Java | [Sensitive data in logs](detection-capabilities/sensitive-data-logging.md) |
| `mass-assignment` | JS/TS, PHP | [Mass assignment](detection-capabilities/mass-assignment.md) |
| `nosql` | JS/TS | [NoSQL injection](detection-capabilities/nosql-injection.md) |
| `outbound` | JS/TS, Python, PHP, Java | [Outbound calls](analysis/ssrf.md#destination-origin), an observation without model questions |
| `path` | JS/TS, Python, PHP, Java | [Path traversal](detection-capabilities/path-traversal.md) |
| `pollution` | JS/TS | [Prototype pollution](detection-capabilities/prototype-pollution.md) |
| `redirect` | JS/TS, Python, PHP, Java | [Open redirect](detection-capabilities/open-redirect.md) |
| `sql` | JS/TS, Python, PHP, Java | [SQL injection](detection-capabilities/sql-injection.md) |
| `ssrf` | JS/TS, Python, PHP | [Server-side request forgery](detection-capabilities/server-side-request-forgery.md) |
| `upload` | JS/TS, Python, PHP | [Unrestricted file upload](detection-capabilities/file-upload.md) |
| `xss` | JS/TS, Python, PHP | [Cross-site scripting](detection-capabilities/cross-site-scripting.md) |

<!-- end generated analyzer-families -->

<a id="bounded-apollo-graphql-analysis"></a><a id="bounded-nodejs-unary-grpc-analysis"></a>

### GraphQL and gRPC entries

What is read of Apollo GraphQL servers and Node.js gRPC services, and the limits, is in
[GraphQL](analysis/node-inputs.md#bounded-apollo-graphql-analysis) and
[gRPC](analysis/node-inputs.md#bounded-nodejs-unary-grpc-analysis). Select them with
`--entry-kind graphql` or `--entry-kind grpc`.
