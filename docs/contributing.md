# Contributor setup and notes

[Documentation index](README.md) · [Project introduction](../README.md)

<a id="contributing"></a>

## Development setup

Use Go 1.27.2 or newer, as declared in [go.mod](../go.mod), and a C compiler on `PATH` for the
Tree-sitter bindings. Check `go version` and `cc --version`. On macOS, install the Xcode command-line
tools if needed. Go downloads module dependencies during the first build or test run.

The preferred contributor setup is the project's `.bare/` repository with sibling worktrees. Use
an existing assigned feature checkout. Worktree setup and optional Worktrunk procedures are
[task references below](#branches-worktrees-and-review); consult them when those operations are needed.
From the feature checkout:

```bash
CGO_ENABLED=0 go build -o bin/audit ./audit/cmd/audit
go build -o bin/remediate ./agent/cmd/remediate
go build -o bin/scan ./scan/cmd/scan
go test ./...
```

The root compatibility entry point `go build -o bin/scan ./cmd/scan` builds the same `scan` binary.

Contributors may use another local layout and submit a feature-branch PR normally. The layout is a
shared working convention, not a PR acceptance requirement; contributors choosing another setup
are responsible for adapting paths and commands. Agents in the maintained workspace MUST use its
assigned sibling worktree and existing `.bare/` repository.

Run commands from the directory containing `go.mod`. Tests use fixtures and local HTTP stubs;
no API key, target-application server, or paid decision-model calls are required. User scans and
private environment configuration are covered in [getting started](scan/getting-started.md) and the
[decision-model guide](scan/decision-models.md). Local credentials live in each worktree's Git-ignored
`.env`; the tracked `.envrc` plus [direnv](https://direnv.net) auto-loads it on `cd` (one
`direnv allow` per worktree) — otherwise `set -a; . ./.env; set +a` in the invoking shell.

## Repository layout

The repository has one Go module (`go.mod` and `go.sum`), with separate directories for
Dependency Audit, the Remediation Framework and Code Scan.
Recurring security maintenance uses the Audit and remediation tools through operator-managed CI
or scheduled jobs. Go's `internal` package rule enforces the Code Scan boundary under
`scan/internal/`.

| Path | Responsibility |
|---|---|
| `audit/` | Dependency Audit CLI (`audit/cmd/audit/`), project discovery, package-manager adapters, evidence capture and replay |
| `agent/` | Remediation Framework CLI (`agent/cmd/remediate/`), signed workflow and evidence intake, installable skill assets and target installer |
| `scan/cmd/scan/` | Canonical `scan` CLI executable wrapper calling `scan/cli.Run` |
| `cmd/scan/` | Root compatibility `scan` CLI executable wrapper calling `scan/cli.Run` |
| `scan/cli/` | CLI flag parsing, pipeline wiring, request pacing, export modes, and CLI/baseline tests |
| `scan/internal/pipeline/` | Schedules the runners selected from one inventory, preserves error order and lists routes |
| `scan/internal/parse/` | Language core shared by the adapters: inventory, assembly, entry finalization, shared claim and guard engines (core API index in `core_api.go`) |
| `scan/internal/langjs/` | JavaScript/TypeScript adapter (Node, Express, Next.js, browser, GraphQL, gRPC) |
| `scan/internal/langpy/` | Python adapter built on the `scan/internal/parse` core API |
| `scan/internal/langphp/` | PHP adapter built on the `scan/internal/parse` core API |
| `scan/internal/langjava/` | Java callable inventory, annotated HTTP handlers, argument bindings and supported operations |
| `scan/internal/analysis/` | Shared evidence, candidate, entry, and report records |
| `scan/internal/analysispacks/` | Embedded interpretation components and API contracts |
| `scan/internal/guidelines/` | Embedded versioned language Analysis Guidelines |
| `scan/internal/judge/` | Provider requests, scheduling, replay, and evidence-based classification |
| `scan/internal/report/` | Findings, HTML, JSON, SARIF, and output bundles |
| `scan/internal/walk/`, `scan/internal/lang/` | Target file inventory and file-extension language registry |
| `scan/internal/lang*/testdata/`, `scan/internal/pipeline/testdata/` | Small source fixtures and regression repositories (multi-language fixtures in `pipeline`) |
| `audit/internal/parse/maven/testdata/` | The Maven resolver's fixtures: small projects, what real Maven gave for each, and the registry documents the resolver reads, so its tests run without network. [Refreshing them](#maven-resolver-fixtures) |
| `audit/testdata/maven/` | A saved Maven run, and what OSV-Scanner answered for the packages of the resolver's probe project; inventories that a build wrote; the reports of two such runs |
| `internal/sensitivefields/` | List of sensitive field names that Code Scan and the Remediation Framework share, with its foundation list |
| `internal/reportversion/` | Version marks of a saved report and the rescan messages, read by both tools |
| `internal/scanmeaning/` | The meanings the Remediation Framework reads from Code Scan's saved values; imports neither tool |
| `.github/workflows/` | Zazzles development CI and sample publication |
| `docs/` | Shared user guides, module guides (`docs/audit/`, `docs/agent/`, `docs/remediation/`, `docs/scan/`) and curated sample reports (`docs/samples/`) |
| `.zazz/` | Internal architecture, plans, implementation contracts, and evaluation evidence |

Read the [technical approach](technical-approach.md) for architecture. Load the relevant
[analysis guide](scan/analysis/README.md) before changing scanner evidence or judgment. Keep source
extraction, model assessment, and deterministic evidence validation distinct.

## Verification

For Dependency Audit changes, run the module checks from the repository root.

```bash
gofmt -l audit
go test ./audit/... -count=1
CGO_ENABLED=0 go build ./audit/...
```

CI checks new and edited Markdown lines on every pull request, stacked ones included, and on
every push to `stage` or `main`.
See the [Markdown lint guide](markdown-linting.md) for the local command and the checks it runs.

1. `check` classifies the Git diff with [`tools/testselect`](../tools/testselect/main.go) and runs
   Markdown lint. It also lints shipped `agent/assets` Markdown and checks installer shell syntax
   when those paths are selected. A documentation-only change to a page that a tool's
   documentation tests read, such as [`automation.md`](automation.md), runs those tests here.
   They need `jq` and `bash`, as do the same tests in `go test ./...`.
2. `build` runs Go formatting, vet and the application builds, including the CGo-free Audit
   build. It checks affected packages even when they have no tests.
3. `test (audit)`, `test (scan)`, `test (scan-judge)`, `test (agent)` and, when selected,
   `test (tools)` run side by side, one job per area, each with `go test -race` on its selected
   packages. `scan/internal/judge` has a job of its own because it is the slowest package. The
   test jobs set up Node.js 22 for the test of the HTML report's filter script. Locally `node` is
   optional: without it that test skips, and with `CI` set it fails.
4. `result` checks that every expected job passed and verifies any intentional skips.

On pull requests, the `size` job counts the change by file class with
[`tools/prsize`](../tools/prsize/main.go). It fails for a pull request at or over the cap of
counted files with no declared exception. `result` does not wait for it, so a red `size` check
flags the pull request without blocking the merge.

A verified documentation-only diff runs Markdown lint, the living-documentation guard
(`go test ./tools/docguard`), any narrowed reading tests from reviewed packages, and the result
gate without Go format, vet, builds or other tests. `tools/testselect` scans the repository's
`*_test.go` files directly without loading the Go package graph; if an unreviewed package or an
untraced test reads a changed page, it exits the documentation-only lane and falls back to the
normal Go lane so no reading test is skipped. This covers ordinary Markdown in repository prose
locations, including a top-level module README. It also covers data that no Go test reads:

- pages under `docs/samples`, and the saved results of Semgrep, OpenGrep, Bearer and CodeQL there;
- keys, scores and scripts directly in `.zazz/evaluation`, and JSON elsewhere in `.zazz`.

A change to those evaluation files runs their Python tests in `check`. Deleted paths and both paths of a rename count. Code Scan's
own saved reports, the Dependency Audit samples, the folders below `.zazz/evaluation`, runtime assets, fixtures, schema mirrors,
workflows, tools and file modes keep their usual checks.

Other pull requests test the packages that own a changed file, link affected code, or read a
changed path. The standalone CLI's Go files and README directly under `tools/context/`
follow this rule when the selector finds the package and its tests. Other changes under
`tools/`, changes to `go.mod`, `go.sum` or `.github/`, and files the selector cannot
place test every package. On pushes to `stage` or `main`, any change outside the
documentation lane or an unverifiable comparison triggers the full suite.

A package normally runs whole. A package on the reviewed list `reviewedNarrowing` in
`tools/testselect/select.go` runs only the tests that read the changed files — under the race
detector on mixed Go-lane pull requests, or in the `check` job for documentation-only diffs —
when the only reason it was selected is that its tests read changed files that are not Go files
and the list covers those files. The test steps run with `-timeout 20m` as a safety margin for
slow runners.

The selector finds the reading tests by following each path written in a package's test files
to the tests that use it, through helpers, variables and methods. That shows which tests name a
path. It does not show every test a file can affect. The selector does not see:

- a path a test takes from a file's content, such as a link checker that opens the pages a page
  links to;
- a read made outside the package's test files: by a helper in another package, by a file that
  is not a test file, or with a path built from `runtime.Caller` or `os.Getwd`;
- a test that depends on what another test stored or changed.

For this reason the list is what makes narrowing safe, not the trace. An entry is added only
after someone has read the package's tests and written in the entry why the tests that name the
paths are the only ones those files can affect. Every push to `stage` runs the full suite for
non-documentation-only changes, which catches a test that a narrowed pull request should have run.

Run `go run ./tools/testselect -base "$(git merge-base origin/stage HEAD)"` to preview selection
for a committed pull-request diff. Add `-push` and use the previous pushed commit as the base to
preview a push. Run `go run ./tools/testselect -reads` to list what tests read outside their own
directory.

A test that only builds and measures large data, with no goroutines of its own, may call its
package's `skipUnderRace` helper as its first statement. The race-detector run skips it, and the
same CI job runs it again without `-race`.

While developing, run the smallest relevant package or test:

```bash
go test ./scan/internal/judge ./scan/cli -count=1
```

Before submitting, format only changed Go files, then run:

```bash
gofmt -l audit agent scan cmd tools internal
go vet ./...
go build ./...
go test -race ./... -count=1
```

The race run skips `skipUnderRace` tests. `go run ./tools/testselect -all` ends with the
`go test -run` command for each such package; run it without `-race` to cover them. The format
check should print nothing. Use `gofmt -w path/to/changed.go` to format a changed file.

To compare two builds on whole applications without a model, run the comparison on each build and
name the file of the first run in the second. It writes one line for each record, entry and report
gap, and one with the digest of each report. A record, entry or gap line that is gone fails the run.
New lines and reports with another digest are listed and counted; with `ZAZZLES_COMPARE_EQUAL=1` any
difference fails. The three paths must be absolute, because the test runs in `scan/cli`.
When a change may add records in one language only, put the applications without that language in a
folder of their own and run them with `ZAZZLES_COMPARE_EQUAL=1`; for an application with several
languages, read the new lines by their language, which is that of the file with the operation.

```bash
ZAZZLES_COMPARE_APPS=<folder with one folder for each application> ZAZZLES_COMPARE_OUT=<file> \
  ZAZZLES_COMPARE_WITH=<file of the first run> \
  go test ./scan/cli -run 'TestCompareApplications$' -count=1 -timeout 60m -v
```

Keep test evidence proportional to the change: source and policy changes need vulnerable,
protected, and unresolved controls. Provider changes use local stubs; do not introduce live calls
into unit tests. Changes to request content must account for exact-replay compatibility.

Check documentation links, commands, formatting, and setup defaults when changing guides. Use the
repository's [doc-check workflow](../.agents/skills/doc-check/SKILL.md). Record the commands and
outcomes in the review description.

### Refresh the runtime schedules

The Node.js, Python, PHP and Java support schedules are built into Audit from pinned sources in
`audit/internal/freshness/testdata/schedule-sources/`. Python's `python-releases.toml` and
`pep-0790.rst` are committed as published; the Node.js schedule, the PHP pages and OpenJDK's pages are
transcribed as facts in `node-schedule-facts.json`, `php-facts.json` and `java-facts.json`. To refresh:

1. Replace the pinned Python files from a newer commit, and update the Node.js, PHP and Java
   transcriptions from the sources' current state.
2. Update `sources.json` with each file's SHA-256 and byte count, each source's commit and
   committer date, and the retrieval date. For verbatim Python files, update the matching
   upstream digest and byte count too. Record each Node line once and transcribe its
   `lts` date when published. Verify the generated `lts_start` on Node.js lines.
   For Java, add each new release of the JDK Project page, and set `upstream` from the lists of
   active and retired update releases, and for line 8 from the wiki page of its project.
3. Set a new snapshot `id` and `retrieved` date in `sources.json`, and the retrieval date in
   `php-facts.json` and `java-facts.json`. When you refresh one runtime only, change the `id` and
   keep `retrieved`: it is the date of the oldest source.
4. Regenerate the snapshot, then review the diff of `audit/internal/freshness/runtime-schedules.json` line by line:

   ```bash
   go test ./audit/internal/freshness -run TestRuntimeSnapshotGenerated -update -count=1
   ```

5. Copy the new snapshot without its Java part to `audit/testdata/runtime/schedules/harness.json`,
   keeping its `id` and `retrieved` values. Java tests use the snapshot that is built in. Copy it to `audit/testdata/runtime/schedules/replacement.json` too,
   keeping that file's `id` and its two changed ends: a Python line's `security_end` and a PHP
   line's `security_end`, each moved earlier so a fresh assessment at the replay instant
   sees other ends.
6. Move the tests pinned to the old retrieval date to the new one, and check what they assume
   still holds on the new snapshot:
   - `TestRuntimeScheduleSnapshotLines` states the snapshot `id`, the status of each listed line
     at the retrieval instant, the recommended lines, and the PHP year-end move.
   - `TestRuntimeScheduleReplayIdentity` captures at T1, the retrieval date, and replays at T2.
     It assumes that `replacement.json` shortens the PHP target at T1 (`8.3.x`). At T2 that line has no more
     than 6 months left, so a fresh target is `8.4.x`. The Python target stays `3.11.x`.
     Pick T1, T2 and the two changed lines together.
7. Run `go test ./audit/... -count=1`.

To check the transcriptions against local copies of the upstream files, set
`AUDIT_SCHEDULE_SOURCES` to their folder and run `TestRuntimeScheduleUpstreamSources`. The
check reads only that folder. A bundle saved before a refresh keeps replaying on its own saved
snapshot.

### Refresh the support dates of libraries

Until when a library's version line gets security fixes is built into Audit too, in
`audit/internal/support/support-dates.json`. Refresh it together with the runtime schedules. Its
sources are in `audit/internal/support/testdata/sources/`: `endoflife.json` is reduced from
endoflife.date, and `publishers.json` holds what publishers state themselves, which wins.

1. Download the full list into an empty folder outside the repository. The request names no package:

   ```bash
   curl -fsSL -o "$DIR/full.json" https://endoflife.date/api/v1/products/full
   ```

2. Reduce it. The test prints the document's digest and size, and a `curl` command for each
   package's registry document. With those documents in the folder, a second run lists each line whose
   latest release is not in the registry. If such a package is numbered differently from its product,
   add the lines to `leftOut` in `generate_test.go` with the reason.

   ```bash
   AUDIT_SUPPORT_DOWNLOAD="$DIR" go test ./audit/internal/support -run TestReduceDownload -update -count=1 -v
   ```

3. Read each page named in `publishers.json` again. Write the dates as the page states them, a month
   as a month, and the day in `checked`. A line that the page calls unsupported without a date gets
   `"ended": true`, and any other line without a stated end gets no entry. `end` is the last day with
   security fixes. For Symfony and Laravel, update the packages of each line from the
   `replace` section of its `composer.json`, only those at `self.version`, with the commit.
4. In `sources.json`, set a new `id`, the retrieval date, the document's generation time, digest and
   size, and the digest and size of both files.
5. Generate the snapshot and review its diff line by line:

   ```bash
   go test ./audit/internal/support -run TestSnapshotGenerated -update -count=1
   ```

   If it stops at an unknown phase name, find out whether that phase has security fixes that are free
   for everyone before you add the name to `securityPhases`.
6. Move the dates in `lookup_test.go` that the refresh changed, and run `go test ./audit/... -count=1`.

### Limit judging only to test the scanner

Scans judge every finding that needs it. End users and their agents never limit judging; to scan
less, they scan one route, GraphQL resolver or entry. When you test or debug scan functionality,
`--judge-limit N` caps primary assessment requests for one run. It is typed on the command line
only: no guide, example, installed file or workflow passes it, it is not listed in `--help`, and
the `JUDGE_LIMIT` environment variable is ignored with one warning. The console, `findings.json`,
the HTML report and SARIF say that the run was a limited test run and how many records were not
judged because of it, and the run manifest records the limit in `judgment.caps.use_limit`. Only those
records have the reason `judge request limit reached`; a scan that stops early names the stop instead
([judged-scan reliability](scan/decision-models.md#judged-scan-reliability)). When the
limit is never reached, the run is complete and says only "Test run with --judge-limit N; the limit
was not reached."

## Samples and findings

Treat pinned vulnerable applications as read-only references. Verify revision, local changes and
source expectations before comparing findings. Make repairs in an independent copy. Write Audit
bundles and Code Scan outputs outside both the target and the Zazzles checkout. Keep full Audit
run directories for replay and the original Code Scan artifacts for source evidence.
[Audit run folders](audit/rules.md#run-folders) · [Code Scan artifact layout](scan/running-scans.md#run)

The [sample guide](samples/README.md) explains saved-report provenance and offline presentation
refreshes. The [baseline policy](samples/reference-policy.md) explains hashes and remediation
copies. Model agreement and finding totals do not define the expected source-level result.

## Branches, worktrees, and review

`stage` integrates reviewed changes. `main` is reserved for human-operated releases. Submit a focused
draft pull request targeting `stage`, with the problem, resulting behavior, and verification evidence.
Follow the [PR process](../.zazz/standards/pr-process.md); humans approve and merge.

Keep each pull request small enough to review in one pass. Plan the slices of larger work before
writing code, and count a committed draft against the point where it branched:

```bash
go run ./tools/prsize -base "$(git merge-base origin/stage HEAD)"
```

The report puts every changed file in one class: counted files, fixtures, declared generated
output, mirrors, exact renames and excluded files. Its `settings:` line
shows the limits, which are set once in [`.zazz/settings.yaml`](../.zazz/settings.yaml). At the
warning limit, plan a split. At the cap, split the pull request or declare an exception in its
description; until then its review reports a blocking finding and the `size` check in CI is red. [PR slices and file counts](../.zazz/standards/pr-slices.md) explains the slice
plan, the limits, the `pr-size` block for exceptions and how stacked pull requests are counted.

The maintained workspace uses `.bare/` with direct sibling worktrees, and contributors are encouraged
to follow it for consistency. Reuse the assigned checkout. Nested tool worktrees and external fallback
checkouts are not permitted for agents working in this workspace.

Contributor references for the operation being performed:

- [Worktree setup](../.zazz/docs/worktree-setup.md) for creating, moving, removing or repairing
  worktrees, local layout, file copying and the optional Worktrunk recommendation.
- [Terminal cheat sheet](../.zazz/docs/terminal-cheat-sheet.md) to look up a command: Worktrunk and its hooks, plain
  Git, build and test, disk space, pull requests.
- [Agent orientation](../.zazz/docs/zazzles-agent-orientation.md) for the agent entry point and topic map.

For coding agents, [AGENTS.md](../AGENTS.md#start-here) owns startup and context-loading rules,
including opening the [orientation contents](../.zazz/docs/zazzles-agent-orientation.md#contents)
and selecting sections for the current task. The assigned implementation contract governs the work.
Keep transient execution notes in ignored `.zazz/ephemeral/`; preserve unrelated local changes and
private credentials. The maintained checkout uses the `zazzcode` Git identity and authentication
profile; verify that profile before publishing from it.

## Audit and remediation rules

### Is it a rule, and which layer?

The [three rule layers](dependency-remediation-flow.md#the-three-rule-layers) divide rules
between Audit and the Remediation Framework skill. A proposed rule qualifies only when all of
these hold:

1. **It models a real tool.** The behavior is documented or observable in the package manager,
   framework or plugin. Link the source in the rule's documentation.
2. **It applies only where the project shows it.** The lockfile, manifest or configuration
   evidences the tool. A Flex rule never touches a project without `symfony/flex`.
3. **It is tested from the pattern.** A fixture with invented package names reproduces the
   behavior. A sample application's package names never appear in the rule or its test.
4. **It stays deterministic.** Any new evidence is captured with the run so raw replay gives the
   same output. When any output for the same evidence has changed since the last raise of
   `candidate_evaluation_version`, raise it at least once before the next release.

Then place it:

- If the planner would otherwise have to look up a version, a range or an advisory, the rule
  belongs in Audit (layer 1 for the manager, layer 2 for a framework, plugin or runtime).
- If the version is known and the question is the command, the test, the tier or the review, the
  rule belongs in the framework skill (layer 3).
- If neither layer can decide, as when no release clears a copy, Audit says so (`replace`,
  `upgrade-blocked`) and the framework plans the replacement or refactor.

### When the planner still has to research

Each fresh remediation plan is a test of Audit. When a planner records a version, range or
advisory it had to look up, fix the pattern behind it in Audit, never the sample's package names.
Add a fixture test, regenerate the samples and confirm raw replay. When the planner had the
version but chose the wrong command, playbook or tier, the fix goes in the framework skill.
Record what was learned in the matching Audit rule or skill guide so the next run does not
repeat it.

## Documentation ownership

The root README introduces the workflow and quick start. `audit/`, `agent/` and
`scan/` hold module landing pages. `docs/` owns the documentation index, shared guides,
module guides and curated samples. `.zazz/` owns architecture, project plans, specifications,
evaluation records and process standards.

Use the owning setup guide for each step. [Audit tools](audit/install-tools.md) covers audit
executables and CI. [Remediation installation](agent/installing.md) covers target-local tools
and skill setup. [Code Scan setup](scan/getting-started.md) covers building and environment
configuration, with providers and credentials in the [decision-model guide](scan/decision-models.md).
The root [maintenance workflow](../README.md#recurring-security-maintenance) links periodic use to
supported commands and the draft review process.

## Maven resolver fixtures

The tests of `audit/internal/parse/maven` compare the resolver with **real Maven**, offline.

- `testdata/probe/`, `testdata/cases/<name>/` and `testdata/edits/` hold small Maven projects with made-up
  coordinates. Beside each `pom.xml` are the files that Maven 3.9.12 wrote for it: `tree-<module>.json` (packages,
  versions and scopes) and `bom-<module>.json` (a CycloneDX inventory, for the edges). A case that Maven does not
  build has the text of its failure instead.
- `testdata/oracle/` holds sets of projects with Maven's whole tree for each: three sets of random builds, the named
  cases of the reviews, the pins, and the sets of the later reviews: the project's own files, POMs that Maven
  calls invalid, shapes of a project, forms of a package's POM and of a project's file, real POMs with
  attributes, exact versions and paths to a parent. Its `README.md` says how a set is generated (`generate.py`) and how Maven is
  run on it offline (`run-maven.sh`).
- `documents.json.gz` files hold the documents of Maven Central that the resolver reads for those projects, and the
  "not found" answers, as one object from path to text.

To add a case, write the project, run Maven on it in a container, and record the documents once:

```sh
docker run --rm --cap-drop ALL -v <copy of the case>:/work -v <out>:/out -v <maven repository>:/m2 -w /work \
  maven:3.9.12-eclipse-temurin-25 mvn -B -ntp -Dmaven.repo.local=/m2 \
  org.apache.maven.plugins:maven-dependency-plugin:3.11.0:tree -DoutputType=json -DoutputFile=tree.json
go test ./audit/internal/parse/maven -run TestCases -record
```

The second Maven goal, for the inventory, is `org.cyclonedx:cyclonedx-maven-plugin:2.9.3:makeBom -DoutputFormat=json
-DincludeTestScope=true`; it needs the network. `-record` reads Maven Central and adds to the saved documents;
with `-repository <dir>` it reads a local Maven repository instead. Every other run of the tests reads only what
is saved. Expected values are always Maven's files, never the resolver's own output.
