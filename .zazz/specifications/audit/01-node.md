# Dependency Audit 01: npm and pnpm — Deliverable Specification

**Worktree / branch:** `audit-mvp` (a sibling worktree cut from `stage` after the documentation PR that adds this specification merges)
**Feature:** Dependency Audit (`audit/`)
**Milestone:** [Dependency Audit series](README.md), specification 01 of 5
**Deliverable:** The `audit` command for npm and pnpm projects, its findings file and its HTML report
**Project Owner:** zazzles owner
**Deliverable Owner:** zazzles owner
**Delivery topology:** single-deliverable branch
**Review artifact:** one draft PR into `stage`
**Approved review shape:** one PR
**Decomposition rationale:** npm and pnpm share the run, model and report code, so splitting them
would review the same code twice. Python and PHP are separate specifications because they need
tools not installed here; advisory enrichment is separate because it adds the network.
**Integration branch:** `stage`
**Merge policy:** PR review required — agents commit/push feature branches only
**Drafted:** 2026-11-28
**Shared run log:** `.zazz/ephemeral/dependency-audit-run-log.md` (section `01 npm and pnpm`)
**Execution tracking:** local run log only
**Implementation coordination:** Lead Agent, with Sonnet Contributor Agents allowed for the phases in §5
**Companion skills for implementation:** `spec-driven`, `doc-check`

---

## 0. Capability

A new command, `audit`, audits the dependencies of npm and pnpm projects in a target directory.
Pointed at any repository, it works out the repository's shape: one project, or a monorepo of
several services and clients in several languages. It reports one organized section per project,
under a repository overview (D-16). Projects in languages a later specification supports are found
and listed as not yet audited, never ignored. `audit run` finds each project's lockfile, runs the user's installed `npm audit` or `pnpm audit`
twice (all dependencies, then production only), and saves the raw JSON. `audit ingest` does the
same from saved JSON files. Both normalize the output into one findings file, `findings.json`
(schema `zazzles.audit/v1`), which Zazzles Agent consumes, and write `report.html`, a standalone
report in the Code Scan visual style, and `summary.md`, a short Markdown summary for CI job
summaries and pull-request comments. `audit tools` reports whether each supported audit tool is
installed, its version, and whether it is a tested version, and `run` makes the same check before
it audits anything. Each vulnerable library is recorded with its installed
version, its advisories, whether it is direct or arrives through another package, the dependency
paths to it, whether it is production or development-only, and the fix version the tool names
with its patch, minor or major size. `audit report` re-renders the HTML from a run directory. The
command never installs, upgrades or edits anything in the target.

---

## 1. Required Reading For The Implementor

### 1.a This Specification

Read this specification end to end first.

### 1.b Feature / Milestone Context

- [Series index](README.md) — the shared rules for every Dependency Audit specification.
- [SCA design](../../architecture/sca-design.md) — §Adapter boundary and §Findings and graph
  correlation. This specification is milestones SCA-1 and SCA-2 for npm and pnpm.
- [Implementation plan](../../project/implementation-plan.md#next-up) — order 2 and order 3 (the
  Agent is this findings file's consumer).

### 1.c Prior Specifications In This Delivery Effort

N/A. This is the first specification in the series.

### 1.d Standards

| Standard | What it governs here |
| --- | --- |
| [code-structure.md](../../standards/code-structure.md) | Package layout (§1, read `scan/` as "a module" and apply the same shape to `audit/`), file size (§2), anti-slop (§4), determinism (§6) |
| [testing.md](../../standards/testing.md) | Table-driven tests, golden files, no network in unit tests, PR evidence |
| [pr-process.md](../../standards/pr-process.md) | Draft PR into `stage`, bracketed scope labels (`[AUDIT]`, `[DOC]`, `[CI]`) |
| [docs-hygiene.md](../../standards/docs-hygiene.md) | `.zazz/` documents edited by this specification |
| [spec-hygiene.md](../../standards/spec-hygiene.md) | Updates to this specification during implementation |

**Verification step before writing code:** run the standards lookup yourself against the file list
in §3. The standards index names `scan/` and `cmd/` paths but not `audit/`; apply code-structure
and testing to `audit/` as written for `scan/`, and record that reading in the run log.

### 1.e Existing Code References

- `scan/cmd/scan/main.go` — the thin `main` that calls `cli.Run(args, stdout, stderr)`; mirror it, adding
  standard input and a terminal check so tests can drive the D-11 prompt.
- `scan/cli/main.go` — `Run` with a `flag.FlagSet` and returned exit codes; mirror the shape, not
  the flags.
- `scan/internal/report/report.html` and `report-sort.js` — the visual style and sort behavior to
  copy (they cannot be imported across `internal/`). Keep the Content Security Policy pattern: no
  external resources and the script allowed by hash.
- `scan/internal/report/sarif_test.go`, `html_test.go` — report test patterns.
- `vuln-nextjs` (sample catalog in `.zazz/project/vulnerable-sample-apps.md`): its
  `tests/expected-audit.json` is the committed `pnpm audit --prod --json` snapshot, and
  `docs/vulnerabilities/dependencies.md` describes it.

### 1.f Project Orientation

- [AGENTS.md](../../../AGENTS.md) — worktree, branch, credentials and verification rules.
- [Contributor guide](../../../docs/contributing.md) — build, test, vet and format commands.
- [Sample reference policy](../../../docs/samples/reference-policy.md) — samples are read-only; run
  audits on copies.

---

## 2. Invariants

### INVARIANT 1 — The target is changed only with the user's yes at a terminal

`audit` executes only `npm audit --json`, `npm audit --json --omit=dev`, `npm --version`,
`npm audit --help`, `pnpm audit --json`, `pnpm audit --json --prod`, `pnpm --version` and
`pnpm audit --help`, each with its working
directory set to a project directory, with no shell, and with no other arguments. It never runs a
fix, a script or any other program, and it never installs an audit tool: when one is missing it
prints the command for the user to run. It writes only under the `--out` directory.

Every npm and pnpm command runs with the user's environment plus `COREPACK_ENABLE_NETWORK=0` and
`COREPACK_ENABLE_DOWNLOAD_PROMPT=0`, so that when `pnpm` or `npm` is corepack's shim, corepack can
never download a package-manager version (D-19).

The one exception is the D-11 lockfile command (`npm install --package-lock-only --ignore-scripts`
or `pnpm install --lockfile-only --ignore-scripts`), run in a project with no lockfile only after
the user answers yes to a prompt shown on a terminal (D-11). It writes only that project's
lockfile. Without a terminal, in CI, or with `--no-input`, it is never run.

### INVARIANT 2 — A failure is never a clean result

A missing tool, a missing lockfile, a tool error object (such as npm's `ENOLOCK` or pnpm's
`ERR_PNPM_AUDIT_NO_LOCKFILE`), output that is
not JSON, or a JSON shape the reader does not recognize gives that project a non-`audited` status
with the reason, appears in the report, and makes the exit code 3. No project with that status is
counted as having zero vulnerabilities. The one non-`audited` status that does not set exit code 3
is `excluded`, which only the user's own `--ecosystems` choice produces (D-16).

### INVARIANT 3 — Facts come from the tool

Every advisory field (identifiers, title, severity, CWE, CVSS, ranges, patched versions, fix
target) is copied from the tool output when the tool gives it, mapped by the D-8 table; a field the
tool does not give is absent, never filled in or set to zero. `audit` adds only: the production or development label,
the patch/minor/major classification, the installed version read from the lockfile (npm), the split into one record per name and version, hashes,
and run metadata. It makes no network request of its own.

### INVARIANT 4 — Pure Go, no cross-module imports

`audit/` uses the Go standard library only, builds with `CGO_ENABLED=0`, and imports nothing from
`scan/` or any other module directory.

### INVARIANT 5 — Deterministic output

The same inputs produce a byte-identical `findings.json` apart from `generated_at`, and
byte-identical `report.html`, `summary.md` and `raw/run.json` apart from the rendered time. Time
comes only from the clock in `cli.Env`, so tests pass a fixed time and compare golden files byte for
byte, with no masking. Projects, libraries, advisories and paths are sorted by documented keys.

### INVARIANT 7 — No absolute paths in output

No output file holds an absolute file path or the user's home directory. `target` is the target
directory's base name (`"vuln-nextjs"`); project directories are relative to the target and input
paths relative to the run folder. Tool paths appear only on standard error and in `audit tools`
output, and in `raw/run.json` with the home directory written as `~`. URLs are not file paths.

### INVARIANT 6 — Third-party text is data

Advisory titles and package names are stripped of control, invisible and bidirectional characters
and limited to 200 characters in `findings.json`. The report renders them through `html/template`
escaping only, and links advisories rather than copying their text.

---

## 3. Scope

### Approved Review Shape

This specification is approved for one PR. If implementation surfaces a need to split, stack or
combine it differently, stop for Deliverable Owner sign-off, update the affected sections in place,
and record the change in §13 before continuing.

**Rationale.** One reviewer can follow one command from runner to report in one PR. The roadmap,
module pages and this specification land first in their own documentation PR.

### Strict Scope Constraint

Every code change lives under `audit/`. Documentation changes are limited to the files listed
below. If implementation surfaces a need to modify anything else, stop and surface it.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `audit/cmd/audit/main.go` | New | Thin entry point |
| `audit/cli/` (`main.go`, `run.go`, `ingest.go`, `report.go`, `tools.go`, tests) | New | Subcommands, flags, exit codes, wiring |
| `audit/internal/model/` (`findings.go`, `scope.go`, `version.go`, `clean.go`, tests) | New | The `zazzles.audit/v1` types, scope labelling, version-change classification, text cleaning |
| `audit/internal/run/` (`detect.go`, `exec.go`, `tools.go`, tests) | New | Project detection, the tool check, and running the tools |
| `audit/internal/parse/npm/` (`npm.go`, `lockfile.go`, tests) | New | npm audit report version 2 reader; installed versions from `package-lock.json` |
| `audit/internal/parse/pnpm/` (`pnpm.go`, tests) | New | pnpm audit JSON reader |
| `audit/internal/report/` (`json.go`, `html.go`, `summary.go`, `report.html`, `report-sort.js`, tests) | New | Findings writer, HTML report, Markdown summary |
| `audit/testdata/` (`npm/`, `pnpm/`, `golden/`, `fake-tools/`) | New | Captured outputs, lockfiles, golden files, fake tool scripts |
| `audit/README.md` | Modified | Module page: from planned to the implemented npm and pnpm boundary |
| `docs/audit/README.md` | Modified | User guide: running an audit, scope, exit codes, reading the report |
| `docs/audit/findings-schema.md` | New | The `zazzles.audit/v1` field reference for Zazzles Agent and other consumers |
| `docs/audit/rules.md` | New | How `audit` reads results, what it recommends and why (D-13) |
| `docs/audit/install-tools.md` | New | Installing and checking the audit tools, and creating a lockfile (D-14) |
| `docs/audit/how-it-works.md` | New | How `audit` works, for users: the design in plain terms (D-18) |
| `docs/README.md` | Modified | A "Run and read an audit" table linking every `docs/audit/` page (D-15) |
| `docs/contributing.md` | Modified | `go build -o bin/audit ./audit/cmd/audit` and the `audit/` format and test commands |
| `.github/workflows/ci.yml` | Modified | A `CGO_ENABLED=0 go build ./audit/...` step |
| `.zazz/architecture/README.md` | Modified | The `audit/` packages in the package map |
| `.zazz/architecture/sca-design.md` | Modified | Kept in step with what 01 builds, if implementation changes any design point |
| `.zazz/project/implementation-plan.md` | Modified | Order 2 state |
| `.zazz/specifications/spec-index.md`, `.zazz/specifications/audit/README.md` | Modified | State of this specification |
| `.zazz/specifications/audit/01-node.md` | Modified | This specification's state and §13 change log |

### Out Of Scope

- `pip-audit` (specification 03) and `composer audit` (specification 04).
- Advisory lookups (OSV, NVD, KEV, EPSS) and any network request made by `audit` itself
  (specification 02).
- Yarn and Bun (specification 06, through OSV-Scanner) and Python lockfiles (specification 03); in
  01 a project with only `yarn.lock` or `bun.lock` is recorded as `unsupported`.
- SARIF output.
- Parsing `pnpm-lock.yaml`; pnpm's audit output already carries versions and paths.
- Reachability, remediation plans, and anything under `agent/`.
- Ignore lists of any kind, beyond what the tools apply themselves.
- Release workflow, published binaries and promotion to `main` (the separate first-release
  specification described in the [series index](README.md)).

---

## 4. Decisions

### D-1 — A separate `audit/` module and `audit` binary

**Decision.** `audit/` with `audit/cmd/audit`, built as `./bin/audit`, beside `scan/`.
**Why.** It produces findings as Code Scan does, can run in CI with no agent, and keeps tree-sitter
and judge code out of a pure-Go binary.
**Rejected alternative.** An `audit` subcommand of `scan` — lost because `scan` links CGo grammars
and its report model is built around source entries.

### D-2 — Development-only by difference, pnpm's flag as a cross-check

**Decision.** `run` audits all dependencies and production dependencies. A library is `dev` when it
appears in the first result and not the second. pnpm's per-finding `dev` field is compared with
that label, and for npm so is the lockfile's `dev` flag on the record's node (`"dev": true` in
`package-lock.json` `packages`); a disagreement is listed under `limits` and the difference result
is kept.
**Why.** npm's audit report has no development marker, so the difference is the one rule that works
for both tools and for Python and PHP (specifications 03 and 04). pnpm's flag and npm's lockfile flag
catch a wrong difference.

### D-3 — `--out` is required, and a run folder is self-contained

**Decision.** `run` and `ingest` refuse to start without `--out`, and refuse an `--out` that
already holds a `findings.json` unless `--replace` is given. `--replace` first removes the folder's
`raw/`, `findings.json`, `report.html` and `summary.md`, so no stale file from an earlier run is read
as new evidence; it removes nothing else.

A run folder holds everything needed to rebuild its findings without the target or any tool:

```text
<out>/findings.json, report.html, summary.md
<out>/raw/run.json            target, scope, --ecosystems, each tool's name, version and path
                              (home directory as `~`, INVARIANT 7),
                              detection results (projects, members, skipped directories, statuses
                              and reasons), and lockfiles created at the D-11 prompt
<out>/raw/<dir>/<tool>-all.json, <tool>-prod.json     raw audit output for the project at <dir>
<out>/raw/<dir>/<lockfile>    a byte copy of the lockfile audit read for that project
```

`<dir>` mirrors the project's directory relative to the target, and the root project's files sit
directly in `raw/`, so nested projects never overwrite each other (`raw/pnpm-all.json`,
`raw/services/api/npm-all.json`). Each `Input.Path` in `findings.json` is one of these paths with its
SHA-256, and `Project.Lockfile` records the target path and its SHA-256. `run.json` is documented in
`docs/audit/findings-schema.md` beside `findings.json` and is versioned with it.
**Why.** A default inside the target would write into pinned samples and into the user's tree
without being asked. Zazzles Agent passes `.zazzles/runs/<id>` explicitly. A self-contained folder
lets `ingest`, `report` and, from specification 02, `enrich` work from the evidence alone, in CI
artifacts or on another machine, and lets a reviewer check every fact against the raw file.

### D-17 — `ingest` and `report` work from saved evidence and never run a tool

**Decision.**

- **`audit ingest --raw <run>/raw --out <dir>`** rebuilds `findings.json`, `report.html` and
  `summary.md` from a folder laid out as D-3 describes: tool versions and detection from
  `run.json`, lockfiles from their copies. It runs no tool and reads nothing outside `--raw`.
- **`audit ingest --target <repo> --npm-all [dir=]file ... --out <dir>`** reads audit output saved
  by someone else, such as an `npm audit --json` from another CI job. It walks `--target` for
  projects, members and lockfiles (D-6, D-16), reads but never changes it, and runs no tool.
  `--tool-version npm=12.2.0` records the version; without it the version is `unknown` and `limits`
  says so. A `[dir=]file` whose `dir` is not a detected project is a usage error (exit 2).
- **`audit report --out <dir>`** re-renders `report.html` and `summary.md` from that folder's
  `findings.json` alone: no tool, no target, no network. It never changes `findings.json`.

**Why.** CI jobs and Zazzles Agent often have the audit output but not the tools, and a report
should be rebuildable from its evidence. Not running a tool keeps INVARIANT 1 trivially true for
these subcommands.

### D-4 — npm versions and dependency paths come from `package-lock.json`

**Decision.** For npm, read only the `packages` map of `package-lock.json` (lockfile versions 2
and 3): the `version` at each `nodes` path the audit names, each entry's `dev` flag (D-2), and each
entry's declared dependencies for the paths below.
**Why.** npm's audit JSON names the vulnerable range and the `node_modules` paths but not the
installed version, which the plan and the Agent need. npm groups its report by package name, so
the reader splits each name's `nodes` by the version the lockfile gives for each one, one record per
name and version (D-5). A lockfile version 1, or a node missing from the map, puts those nodes in a
record with `version: ""` and a `limits` entry rather than a guess.

**Paths.** npm's `nodes` are install locations, and npm hoists packages to the top level, so
`node_modules/minimist` does not show that `mkdirp` brought it in. `effects` and `via` name only
vulnerable parents, so a safe package in between (`app > express > body-parser > qs`) would leave a
gap. `audit` therefore builds npm paths from the lockfile graph:

1. Start at each workspace member's root entry (`""` for the root, `packages/foo` for an npm
   workspace member), and follow every name in its `dependencies`, `devDependencies`,
   `optionalDependencies` and `peerDependencies`; for other entries, `dependencies`,
   `optionalDependencies` and `peerDependencies`.
2. Resolve each name as Node.js does: the nearest `node_modules/<name>` from the current entry's
   location upward, ending at the top-level `node_modules/<name>`. A name that resolves to no entry
   is skipped and counted in `limits`.
3. Walk breadth-first, visiting names in sorted order and each entry once per start, so the chains
   are the shortest ones, deterministic, and free of cycles.

Each record keeps its **5 shortest paths**, sorted by length then by chain, and `path_count` holds
the total number found. The same cap and count apply to pnpm's `findings[].paths`. A record is
`direct` when its node is a direct dependency of any member root; npm's `isDirect` is compared with
that, and a disagreement adds a `limits` entry.

When the lockfile cannot give paths (lockfile version 1, or a node missing from the map), the path
is joined from npm's `effects` chain through the vulnerable parents, and `limits` says "path from
the audit report, may skip safe intermediate packages".
**Why (paths).** Zazzles Agent needs the route from the app to a vulnerable package to know which
package to raise and where. Only the lockfile holds that route; npm's report gives the vulnerable
end of it. The cap keeps a popular package reached by thousands of routes from flooding the file,
and the count says how many there are.

### D-5 — Advisories belong to the library that has them; parents become paths

**Decision.** A library record is one package name at one installed version: `next` 13.4.19 and
`next` 15.0.4 are two records, each with its own advisories, paths, scope and fix. A record holds
only advisories the tool attaches to it directly. pnpm lists an advisory once with one `findings`
entry per affected version; the reader gives that advisory to each of those version records. npm entries
whose `via` lists only names (a parent affected through a child) are not separate records: they
appear in the dependency path (D-4) and, when `fixAvailable` names them, as the fix target. npm's
`fixAvailable` is tree-aware: for `minimist` 0.0.8 it names `mkdirp` 0.5.6, and the path
`mkdirp > minimist` shows why. pnpm paths come from `findings[].paths`.
**Why.** An upgrade acts on one version in one place, versions of the same package differ in
advisories, fix and scope, and a parent record would double-count. The parent the user may need to
raise is still shown in the path and the fix.

**Counts.** A project's `counts` hold distinct advisory IDs by severity, so each advisory counts
once however many versions it affects, and `libraries` holds the number of records. For pnpm, the
advisory counts must equal the tool's `metadata.vulnerabilities`; a mismatch adds a `limits` entry.
For `vuln-nextjs` production that is 67 advisories (critical 6, high 24, moderate 30, low 7) across
6 records; listed per record they are 95 rows, which is the per-library table, not a count.
Records are sorted by name, then by version in semantic-version order.

### D-6 — One project per lockfile; workspaces belong to it; markers and build output are not projects

**Decision.** A project is a directory holding `package-lock.json` or `pnpm-lock.yaml`. Its
workspace members are covered by its lockfile, not separate projects:

- **pnpm:** the keys under `importers:` in `pnpm-lock.yaml` (`.` and `targets/react2shell` in
  `vuln-nextjs`). pnpm writes that section in a fixed shape, so `audit` reads only those keys, line
  by line in Go, as D-4 reads only the `packages` map of `package-lock.json`; it does not parse YAML.
  If the section cannot be read, every `package.json` below the lockfile is treated as a member and
  `limits` says so.
- **npm:** the `workspaces` field of the root `package.json`, an array or `{"packages": [...]}`,
  matched as `path.Match` patterns against directories.

The project records its members (`workspaces: [".", "targets/react2shell"]`), and each dependency
path records the member it starts from (pnpm writes `targets__react2shell>next`; `__` becomes `/`,
`.` is the root).

A `package.json` that declares none of `dependencies`, `devDependencies`, `optionalDependencies`
and `peerDependencies` is not a project: build tools write such marker files (`vuln-nextjs` has
three `.next/package.json` files holding only `{"type": "commonjs"}`). Detection also skips
`node_modules`, `.git` and these build and cache directories: `.next`, `.nuxt`, `.svelte-kit`,
`.turbo`, `.cache`, `dist`, `build`, `out`, `coverage`. Each skipped directory is counted in
`limits`. Any other `package.json` with dependencies, outside every project's members and without
a lockfile, is its own project with status `no_lockfile` (D-11).
**Why.** pnpm and npm audit a whole workspace from the root lockfile, and the Agent upgrades per
member. Without these rules our own golden sample would report four phantom `no_lockfile` projects
and exit 3.

### D-7 — Fix target and change size only when exact

**Decision.** Each record (one name and version, D-5) has one fix.

- **npm:** the target is npm's `fixAvailable.version` when `fixAvailable.name` is the same package,
  or the parent named otherwise. npm computes it per package name across the tree, so every version
  record of that name takes the same fix.
- **pnpm:** each advisory's `patched_versions` of the form `>=X` gives a minimum. The record's
  target is the highest of those minimums, the lowest version that clears every such advisory. An
  advisory whose patched range has another form, or none, does not count toward the target, and its
  ID goes into `fix.unresolved`. When no advisory gives a minimum, the target is empty.

The change compares the target with the installed version as semantic versions: `patch`, `minor` or
`major`. Below 1.0 a change in the minor number is `major` (`sharp` 0.33.5 to 0.35.5), because
semantic versioning allows breaking changes there and npm's `^` ranges treat it so. An empty
target, `fixAvailable: true` or `false`, or an unparseable version gives `unknown`. Each advisory
keeps its own `patched` range, so a smaller first step stays visible.
**Why.** A wrong size would misgroup PRs downstream; `unknown` makes the Agent look. The highest
minimum is the one version that clears everything the tool states exactly, and `fix.unresolved`
says what it leaves open instead of hiding it. Calling a pre-1.0 minor step `minor` would put a
breaking upgrade in the Agent's safe batch.

### D-8 — Strict format recognition

**Decision.** npm output is read only when `auditReportVersion` is `2`; pnpm output only when it
has `advisories` and `metadata.vulnerabilities`. Anything else gives the project status `failed`
with reason `unrecognized format`.

Both tools' advisories map to the same model fields, so the same advisory gets the same IDs
whichever tool reported it (checked during review against the `vuln-nextjs` pnpm snapshot and an
npm 12.2.0 report):

| Model field | npm (`vulnerabilities.*.via[]` objects) | pnpm (`advisories.*`) |
| --- | --- | --- |
| `ids` | GHSA taken from `url` only when it is exactly `https://github.com/advisories/GHSA-…`; then `npm-advisory:<source>` | `github_advisory_id`; then each of `cves`; then `npm-advisory:<id>` |
| `cwe` | The `cwe` list as given | The `cwe` string split on commas, trimmed, in order, empty entries dropped (`"CWE-285, CWE-863"`, `""`) |
| `cvss` | `cvss.score` and `cvss.vectorString`; a score of 0 or an empty vector is absent | Absent: pnpm gives no CVSS (all 67 in the snapshot); specification 02 adds it |
| `title`, `url`, `severity` | As given | As given |
| `affected` | `range` | `vulnerable_versions` |
| `patched` | Absent (npm gives none; the fix comes from `fixAvailable`, D-7) | `patched_versions` |

IDs are ordered GHSA, then CVEs, then the registry number, which both tools take from the same npm
registry advisory list, hence the shared `npm-advisory:` prefix.
**Why.** A half-read report would look like fewer vulnerabilities. One mapping keeps npm and pnpm
findings comparable, and an absent field tells the reader and the Agent that the tool did not say,
where a zero score would look like a safe advisory.

### D-9 — The HTML report copies Code Scan's style

**Decision.** Copy the stylesheet rules and the sort script the audit report needs from
`scan/internal/report` into `audit/internal/report`, and note the copy in a comment.
**Why.** `internal/` forbids importing them, and a shared style package belongs with the planned
report-outputs standard. The copy is small and the two reports look like one product.

### D-10 — Exit codes

**Decision.** `0` report written; `1` `--fail-on` threshold met; `2` usage error; `3` at least one
project not `audited` (other than `excluded`, D-16). When `1` and `3` both apply, `3` wins.

`--fail-on <severity>` takes `critical`, `high`, `moderate`, `low` or `info`, each meaning that
severity or worse; any other value is a usage error. Without the flag, findings never set exit 1.
The threshold is met when any advisory in the run's findings is at or above it:

- **Severity used:** the advisory's tool severity in 01. Specification 02 replaces it with the CVSS
  band of its D-3 ordering score where one exists.
- **`unknown` meets every threshold**, so an advisory nobody has rated cannot pass a gate unseen.
- **Scope:** every finding the run reports counts. With the default `--scope all`, development-only
  findings count as well as production ones; `--scope prod --fail-on high` gates on production only,
  and the report then shows production only.
- **Projects:** every audited project in the repository counts; `excluded` projects do not.

`summary.md` and standard error list each advisory that met the threshold, with its library,
project and severity, and say when an `unknown` severity was the reason.
**Why.** CI needs to tell "found vulnerabilities" from "could not audit". Counting `unknown` keeps
the "never falsely green" rule for unrated advisories, common from `pip-audit` and Composer before
enrichment. Counting everything in the run's scope keeps the gate equal to what the report shows,
with one flag to explain; a vulnerable build tool still runs on CI machines and laptops.

### D-11 — Install hints are printed, never run

**Decision.** For a missing tool, `audit tools` and `run` print the install commands from a fixed
table in `audit/internal/run/tools.go`, chosen by operating system, for the user to run:

| Tool | macOS | Linux | Anywhere |
| --- | --- | --- | --- |
| `npm` | `brew install node` | the distribution's `nodejs` package | install Node.js from nodejs.org |
| `pnpm` | `corepack enable pnpm` | `corepack enable pnpm` | `npm install -g pnpm` |

Specifications 03 and 04 add rows for `pip-audit` and `composer`. No hint pipes a download into a
shell. Every hint ends with the path of the install guide (D-14), `docs/audit/install-tools.md`,
for the full steps.

Both tools refuse to audit without a lockfile (npm `ENOLOCK`, pnpm `ERR_PNPM_AUDIT_NO_LOCKFILE`,
each a JSON error object with exit code 1). For a project with no lockfile, `audit run` walks the
user through creating one, as a setup script does, using the command for the project's package
manager from a second fixed table:

| Tool | Lockfile command |
| --- | --- |
| `npm` | `npm install --package-lock-only --ignore-scripts` |
| `pnpm` | `pnpm install --lockfile-only --ignore-scripts` |

Each writes only the lockfile; neither downloads packages into `node_modules` nor runs scripts. The
package manager is pnpm when `package.json` names `pnpm` in `packageManager` or a
`pnpm-workspace.yaml` is present, otherwise npm.

**At a terminal** (standard input and standard error are terminals, `CI` is unset, and
`--no-input` is not given), `run` stops before auditing that project and prints to standard error:

```text
targets/api has a package.json but no lockfile, so it cannot be audited.

audit can create one by running, in targets/api:
  npm install --package-lock-only --ignore-scripts

This writes only package-lock.json. It pins the newest versions package.json allows today,
which may differ from what is deployed. Review and commit it afterwards.

Create the lockfile now? [Y/n]
```

Enter or `y` runs that one command with no shell, then audits the project as usual and adds a
`limits` entry that `audit` created the lockfile at the user's request. `n` skips the project. Each
project is asked separately. If the command fails, the project is `failed` with the tool's message.

**Otherwise** (CI, no terminal, `--no-input`, or the user said no), the project is `no_lockfile`,
and the same text without the question is printed to standard error and shown in the report, ending
"Run that command, commit the lockfile, then run `audit run` again."
**Why.** Installing software on someone's machine is their decision, and an agent running `audit`
must not do it silently. A fixed table keeps the hints reviewable. The owner wants a missing
lockfile handled the way a setup script handles a missing step: show exactly what will run and let
the user accept or decline. Asking only at a terminal keeps CI and Zazzles Agent runs from ever
changing the target, and in CI the right fix is still to commit the lockfile.

### D-12 — Built for CI as well as local use

**Decision.** `audit` prompts only for the D-11 lockfile question and only at a terminal; with
`CI` set, no terminal, or `--no-input`, it never prompts or waits for input. It needs no terminal,
prints no color or progress when standard output is not a terminal, and needs no credentials. Every run writes `summary.md` beside
`findings.json` and `report.html`: the counts by severity and scope, project statuses, the
critical and high libraries with their fix versions, and the note that `report.html` holds the
detail. A CI job can append it to the job summary or post it as a pull-request comment, and upload
the run directory as a build artifact.
**Why.** The same binary then works on a laptop, for the Agent, and in GitHub Actions or any other CI
with no extra mode. A standalone `report.html` cannot be shown inside a pull request, so a short
Markdown summary is what reviewers see first.

### D-13 — The rules are documented for users: what is recommended and why

**Decision.** `docs/audit/rules.md` explains, for users, every rule that decides what `audit`
reports. Each section has the same three parts: **what `audit` does**, **what we recommend**, and
**why**. It covers:

| Section | Rule | Recommendation it gives |
| --- | --- | --- |
| Where findings come from | [Series: where OSV is used](README.md#where-osv-is-used) | Each ecosystem's tool and advisory data, and what OSV-Scanner and the OSV API add, in one table; read it before comparing `audit` with another scanner |
| Repository layout | D-16 | Point `audit` at the repository root; read the overview first, then each project; use `--ecosystems` only when you mean to leave an ecosystem out |
| Projects and workspaces | D-6 | Keep one lockfile per service or workspace root; members are audited through it; build output is skipped |
| Projects and lockfiles | D-6, D-11 | Commit the lockfile; let `audit` create one only at a terminal, then review it |
| Production and development | D-2, `--scope` | Fix production first; development-only flaws still matter on build and developer machines |
| One record per version | D-5 | Read each version as its own upgrade; a parent in the path may be the package to raise |
| Dependency paths | D-4 | Read the first path as the main route; raise the top-level package the fix names; `path_count` shows how widely the package is used |
| Counting advisories | D-5 Counts | Compare counts with the audit tool's own totals; rows in the table are not a count |
| Fix target and change size | D-7 | Batch patch and minor fixes; review major ones, including pre-1.0 minor steps, one at a time; check `unresolved` |
| Severity | INVARIANT 3 | Severity is the tool's label in 01; specification 02 adds CVSS ordering |
| Timeouts and cancellation | D-20 | A timed-out or canceled project is a broken audit, not a clean one; raise `--timeout` for a slow registry |
| Failures and exit codes | INVARIANT 2, D-10 | In CI use `--fail-on high`, and add `--scope prod` to gate on production only; an unrated (`unknown`) advisory fails any gate until it is rated; treat exit 3 as a broken audit, never as clean |
| Tool versions | AC15 | Use a tested version; an `untested` one works but is flagged in `limits` |
| Pinned package manager | D-19 | Keep `packageManager` pinned and run `corepack install` once; `audit` uses the pinned version and never downloads one |
| What `audit` never does | INVARIANT 1 | Install tools and upgrade dependencies yourself or through Zazzles Agent |
| Run folders | D-3, D-17 | Keep the whole run folder as the CI artifact; rebuild a report with `audit report`, never by editing `findings.json` |
| Limits | AC8 | An empty report is not a safety verdict; reachability is not assessed |

The page links each rule to its field in `docs/audit/findings-schema.md`. The report's scope and
limits section and `summary.md` link to it. Later specifications add or change a section in the same
change that adds or changes the rule.
**Why.** The owner wants every rule that shapes the findings explained to users with a
recommendation and its reason, so a reader can trust and act on the report without reading the code
or this specification.

### D-14 — An install guide for the audit tools

**Decision.** `docs/audit/install-tools.md` takes a user from nothing to a working `audit`. It has
two parts:

1. **Every user**: building or getting `audit`, checking the setup with `audit tools`, and the tools
   every project type uses. Specification 03 adds OSV-Scanner here as a standard install, because it
   serves Python lockfiles there and Yarn and Bun in specification 06.
2. **By ecosystem**: for Node.js, npm and pnpm, the install steps on macOS, on Linux and in GitHub
   Actions; the tested versions (AC15); a pinned `packageManager` in `package.json` and how pnpm and
   corepack honor it, with `corepack install` to get a pinned version (D-19); and the D-11 lockfile
   commands with their caveat. Specifications 03 and 04 add
   sections for Python and PHP.
**Why.** The D-11 hints are one line each; users need the full setup, including CI, in one place,
and the hint points there.

### D-16 — Any repository shape, reported in an organized way

**Decision.** `audit run --target <repo>` walks the whole repository once and finds every project
of every ecosystem by its marker files:

| Ecosystem | Markers | In 01 |
| --- | --- | --- |
| npm, pnpm | `package-lock.json`, `pnpm-lock.yaml`, `package.json` (D-6) | Audited |
| Yarn, Bun | `yarn.lock`, `bun.lock` | `unsupported`, reason "Yarn and Bun are supported from specification 06" |
| Python | `requirements*.txt`, `pyproject.toml`, `setup.py`, `Pipfile`, the 03 lockfiles | `unsupported`, reason "Python is supported from specification 03" |
| PHP | `composer.json`, `composer.lock` | `unsupported`, reason "PHP is supported from specification 04" |
| Other | `go.mod`, `Cargo.toml`, `Gemfile`, `pom.xml`, `build.gradle`, `*.csproj` | `unsupported`, reason names the ecosystem; no specification yet |

Later specifications change their rows from `unsupported` to audited; the walk, the model and the
report stay the same.

Each project records:

- `name`: the `name` in its `package.json` (or the ecosystem's equivalent in later specifications),
  else its directory;
- `language`: a display label from markers, `TypeScript` when a `tsconfig.json` is in the project
  root or a member, else `JavaScript` (later: `Python`, `PHP`); it changes nothing else;
- `ecosystem`, `tool`, `status`, `workspaces` and its counts as before.

`findings.json` records `layout`: `single` for one project with no members other than `.`,
`workspace` for one project with members, `monorepo` for more than one project; and `ecosystems`,
the sorted list found.

`report.html` and `summary.md` open with a **repository overview**: the layout, then one row per
project, sorted by directory, with its directory, name, language, tool, status, counts by severity
and how many records have a fix. In the report, each row links to that project's section, which
holds its member list and its library table. A project that is not audited still has a row and a
section that says why and what to do.

`--ecosystems npm,pnpm` limits the run to those ecosystems. Projects of other ecosystems are then
listed with status `excluded` and the reason "excluded by --ecosystems", and do not cause exit 3.
Without the flag, every `unsupported` or `no_lockfile` project causes exit 3 (D-10), so a broken or
partial audit is never green.
**Why.** The owner wants `audit` pointed at any repository, a single service or a monorepo with,
say, a Node.js service, a TypeScript client and a Python service, and an organized report. One walk
and one per-project model let 03, 04 and 06 add ecosystems without changing the report. Listing
unsupported projects keeps a Python service from silently looking clean; `--ecosystems` lets a team
choose that knowingly in CI.

### D-18 — "How audit works" for users, beside the design

**Decision.** `docs/audit/how-it-works.md` explains, for users, what
[the Dependency Audit design](../../architecture/sca-design.md) says, in plain terms and in this
order: what `audit` does and does not do; the pipeline from detection to report; how it finds
projects and reads a single service, a workspace or a monorepo; which tool audits each ecosystem and
where OSV is used, with the series table; what leaves the machine; the run folder and what each file
holds; `run`, `ingest`, `report` and `tools`, with when to use each; and local, CI and Zazzles Agent
use with the exit codes. Each step links to its rule in `rules.md` instead of repeating the
recommendation. The design document and this page change together.
**Why.** The owner wants both a design document and a user explanation of how `audit` works. The
design states the rules for contributors with `MUST`; users need the same picture without the
specification language, and `rules.md` stays the single home of recommendations.

### D-19 — A pinned package manager is followed, never downloaded

**Decision.** When `pnpm` on `PATH` is corepack's shim, corepack runs the version a project pins in
`package.json` `packageManager` (checked during review: in a folder pinning `pnpm@11.25.0` it ran
11.25.0, and for a pinned version not installed it tried to download it). `audit` follows the pin
and never lets it download:

- Commands run with corepack's network off (INVARIANT 1). A pinned version that is not installed
  makes the project `failed` with the reason "`packageManager` pins pnpm@X, which is not installed",
  and the hint "run `corepack install` in `<dir>`", printed, never run, like D-11's install hints.
- The version check runs in each project's directory, so `Tool.Version` is the version that
  audited that project, and `Tool.Pinned` records the `packageManager` value. `tested` or
  `untested` applies per project. `audit tools`, which has no project, reports the default version
  and says a project may pin another.
- When `packageManager` names a different manager from the project's lockfile (`npm@…` with
  `pnpm-lock.yaml`, or `pnpm@…` with `package-lock.json`), the project is `failed` with that reason,
  instead of the tool's own refusal.
- `npm` is not a corepack shim by default and ignores the pin; when the pinned npm version differs
  from the one that ran, `limits` says so.

**Why.** Real repositories pin their package manager, as `vuln-nextjs` does, and its version can
change the audit output and the lockfile format it reads. Following the pin audits the project with
the tool it was built with; downloading one would install a tool on the user's machine, which
INVARIANT 1 forbids. `audit` does not use corepack itself; it only stays safe when it is present.

### D-20 — Timeouts and cancellation

**Decision.** Each tool command runs with a timeout, `--timeout <duration>` (Go duration syntax,
default `5m`). On timeout `audit` stops the tool, records that project `failed` with "`<command>`
timed out after <duration>", and continues with the next project. On an interrupt (Ctrl-C, or
`SIGTERM` in CI) it stops the running tool, records that project and every project not yet audited
`failed` with reason `canceled`, still writes `findings.json`, `report.html`, `summary.md` and
`raw/run.json`, and exits 3.
**Why.** A hung registry call must not hang CI, and an interrupted run must say it is incomplete
rather than leave no files or look finished (INVARIANT 2).

### D-21 — The `audit` version

**Decision.** `audit version` prints the version, and `findings.json` records it as
`audit_version`. It is set at build time with `-ldflags "-X …version=<v>"` and is `dev` otherwise;
the first-release specification sets real versions. Specification 02's User-Agent is
`zazzles-audit/<audit_version>`. Golden files use `dev`.
**Why.** A findings file should say which build produced it, and 02 needs a version string that
carries no user details.

### D-15 — User documentation layout

**Decision.** User documentation for `audit` lives in the repository's root `docs/audit/`, beside
`docs/scan/`, `docs/agent/` and `docs/probe/`, never under `audit/` or `.zazz/`.
`docs/audit/README.md` is the module index, shaped like `docs/scan/README.md`: what `audit` does,
first steps, and a table of the module's pages (`how-it-works.md`, `install-tools.md`, `rules.md`,
`findings-schema.md`, and later pages). The root `docs/README.md` index gains a "Run and read an
audit" table, as it has "Run and read a scan", linking the same pages. A specification that adds a
page adds it to both indexes.
**Why.** The repository already keeps one user-docs index with a folder per module; audit's pages
follow it so users find them where they find Code Scan's.

---

## 5. Agent Implementation Rules

### Team Integration

Commit and push only to `audit-mvp`. Do not merge to `stage`; integration happens through human PR
review. Verify `git config user.name` is `zazzcode` before committing.

### Command Working Directory

Run every command from the worktree root:

```bash
go test ./audit/... -count=1
CGO_ENABLED=0 go build ./audit/...
gofmt -l audit
go vet ./audit/...
go run ./tools/mdlint -base "$(git merge-base stage HEAD)"
```

### Commit And Push

One coherent green commit per phase is allowed as a recovery point. Push when the specification is
complete or at an explicit handoff.

### Scope Verification

`git diff stage --stat` lists exactly the files in §3.

### Autonomy Boundaries

Hard constraints: §2 invariants, §3 scope, the `zazzles.audit/v1` fields in §8, the subcommands,
flags and exit codes in §4 D-10 and §8, the standards in §1.d, the ACs in §6, and the halt
conditions below. Adaptive guidance: helper names, file splits inside a package, test organization,
skeleton bodies, report layout details that keep the listed sections.

### Run Log

Maintain `.zazz/ephemeral/dependency-audit-run-log.md`, section `01 npm and pnpm`. Append after OQ
answers, each phase, deviations, manual evidence and QA findings.

### Execution Tracking

Local run log only. Fallback: none needed.

### Lead Agent / Contributor Agent Coordination

| Phase / task | Responsible agent | Allowed scope | Required evidence |
| --- | --- | --- | --- |
| 1 Fixtures | Lead Agent | `audit/testdata/` | Capture commands and tool versions in the run log |
| 2 Model | Lead Agent | `audit/internal/model/` | Unit tests green |
| 3 npm reader, 4 pnpm reader | Sonnet Contributor Agents, one each, after phase 2 | Their own `parse/` package and its testdata | Tests green; changed-file list |
| 5 Runner | Sonnet Contributor Agent, after phase 2 | `audit/internal/run/` | Tests green |
| 6 Report, 7 CLI, 8 docs and CI | Lead Agent | Remaining §3 files | Tests, golden files, lint |

Phases 3, 4 and 5 own disjoint directories and may run at once. The Lead Agent reviews each diff
and runs the gates.

### Independent QA / Verification Agents

One fresh-context verifier for functionality and invariants (§9).

### Halt Conditions

1. An Open Question in §10 is unresolved.
2. The same test fails 3 iterations in a row.
3. `gofmt`, `go vet` or the Markdown lint fails for a reason not fixed in 2 iterations.
4. Scope verification shows a file outside §3.
5. A needed change outside `audit/` and the listed documents.
6. A standard not in §1.d matches the file list.
7. The installed npm or pnpm writes a JSON shape the captured fixtures do not cover.
8. Any step would run a command other than those in INVARIANT 1 against a target, or the D-11
   lockfile command without the user's yes at a terminal.

---

## 6. Acceptance Criteria

- **AC1 — npm reader.** From npm report version 2 fixtures, the reader produces one library record
  per vulnerable package name and installed version with its own advisories, and covers: a direct library (`semver` 7.3.7,
  GHSA-c2qf-rxjj-qqgw); a transitive library reached through a parent (`minimist` through
  `mkdirp` 0.5.1, two advisories, fix target `mkdirp` 0.5.6 with change `patch`); several advisories
  on one library; `fixAvailable` as an object, `true` and `false`; CVSS score and vector and the CWE
  list copied, and a score of 0 treated as absent; `ids` per D-8, with the GHSA from the URL, an
  advisory whose URL is not a GitHub advisory URL keeping no GHSA, and `npm-advisory:<source>`; one name installed at two versions in nested `node_modules` giving two records; installed
  versions read from the lockfile, and `version: ""` with a `limits` entry for lockfile version 1.
  Paths follow D-4: `minimist` 0.0.8 at `node_modules/minimist` has path `mkdirp > minimist` and is
  not direct; `yargs-parser` 2.4.1 has `yargs > yargs-parser`; a package reached through a safe
  intermediate has the full chain including it; a package with more than 5 routes keeps the 5
  shortest in order with the true `path_count`; a lockfile-version-1 variant gets the `effects`
  chain with its `limits` entry; a forced disagreement between the difference label and the
  lockfile `dev` flag, and between the computed direct label and `isDirect`, each add a `limits`
  entry. Verified by `TestNPMReader` and `TestNPMPaths` in `audit/internal/parse/npm`.
- **AC2 — pnpm reader.** From the `vuln-nextjs` fixtures, the reader produces exactly seven records,
  one per name and version: `next` 13.4.19 and 15.0.4, `postcss` 8.4.14 and 8.4.31, `sharp` 0.33.5,
  `zod` 3.21.4 and `minimatch` 9.0.3 (six in the production file, without `minimatch`). Distinct
  advisory IDs number 71 in the all-dependencies file and 67 in the production file, and the
  production counts by severity are critical 6, high 24, moderate 30, low 7, equal to the tool's
  `metadata.vulnerabilities`. In the production file, `next` 15.0.4 holds 42 advisories and 13.4.19
  holds 39 (95 advisory rows across records), with paths rooted
  at `.` and `targets/react2shell`, and fix targets per D-7: `next` 13.4.19 to 15.5.29 `major`,
  `next` 15.0.4 to 15.5.29 `minor`, `postcss` 8.4.14 and 8.4.31 to 8.5.23 `minor`, `sharp` 0.33.5 to
  0.35.5 `major`, `zod` 3.21.4 to 4.6.6 `major`, each with an empty `unresolved`. Advisory fields
  follow D-8: `"CWE-400, CWE-502, CWE-1395"` gives three CWEs in that order, `""` gives none, no
  advisory has `cvss`, and `ids` are the GHSA then `npm-advisory:<id>`. Verified by
  `TestPNPMReader`.
- **AC3 — Scope labels.** With paired all and production results, a library in both is `prod`, one
  only in all is `dev` (`minimatch` 9.0.3; `semver` 7.3.7 in the npm fixture), and a pnpm `dev` flag
  that disagrees adds a `limits` entry. `--scope prod` and `--scope dev` filter `findings.json` and
  the report; `--scope prod` runs only the production audit. Verified by `TestScopeLabels` and
  `TestRunScopeFlag`.
- **AC4 — Runner.** With fake `npm` and `pnpm` executables on `PATH` that record their arguments and
  working directory: only the INVARIANT 1 commands run, each in its project directory; a non-zero
  exit with valid JSON is read normally; `ENOLOCK`, output that is not JSON, an unrecognized shape and
  a missing executable each give the project a non-`audited` status with the reason and exit code 3.
  Verified by `TestRunCommands` and `TestRunFailures` in `audit/cli`.
- **AC5 — Detection.** Nested projects are found; `node_modules`, `.git` and the D-6 build
  directories are skipped and counted; a pnpm workspace is one project whose members come from
  `importers:` (`vuln-nextjs`: one project, members `.` and `targets/react2shell`, no `no_lockfile`
  entry, and its three `.next/package.json` markers ignored); an npm `workspaces` array and object
  each give members; a `package.json` with no dependency fields is not a project; a directory with
  only `yarn.lock` or `bun.lock` is recorded `unsupported`; a
  `package.json` with no lockfile is recorded `no_lockfile` when nobody is asked, with the D-11
  text and the npm or pnpm command chosen by the D-11 rule on standard error and in the report.
  Verified by `TestDetectProjects` and `TestNoLockfileSteps`.
- **AC6 — Ingest matches run.** For the `vuln-nextjs` and `layouts/monorepo` fixtures,
  `ingest --raw <run>/raw` writes a `findings.json` equal to `run`'s apart from `generated_at`, with
  the fake tools recording no call and the target absent. `ingest --target` with the per-file flags
  and `--tool-version` gives the same file; without `--tool-version` it differs only in
  `tool.version: "unknown"` and the `limits` entry; a `dir=` naming no detected project exits 2. Two
  nested projects' raw files sit at their own paths. `--replace` removes an earlier `raw/` file that
  the new run does not write. Verified by `TestIngestMatchesRun`, `TestIngestExternal`,
  `TestRunFolderLayout` and `TestReplaceClearsRaw`.
- **AC7 — Findings file contract.** With a fixed clock, every golden file in §7 equals its output
  byte for byte, and two runs give identical files; every field in the file is documented in
  `docs/audit/findings-schema.md`. Verified by `TestFindingsGolden`, `TestDeterministic` and
  `TestSchemaDocumented` (the last walks the golden file's keys and checks each appears in the
  document).
- **AC8 — HTML report.** `report.html` holds: header (target, time, scope, tools and versions);
  the D-16 repository overview;
  summary counts by severity, by production and development-only, and fix available or not; one
  sortable table per project with expandable advisory rows; a "No fix available" section; a project
  status section listing every non-`audited` project; and a scope and limits section stating that
  reachability was not assessed and an empty report is not a safety verdict. It loads no external
  resource. A title and a package name holding `<script>`, a bidirectional override and a 5,000
  character string are escaped, cleaned and cut. Verified by `TestReportSections`,
  `TestReportNoExternalResources` and `TestReportHostileText`.
- **AC9 — Target unchanged.** After `run` against a temporary copy of the npm fixture project, a
  hash of every file in the copy is unchanged, with no terminal and with a terminal whose user
  answers `n`. Verified by `TestRunLeavesTargetUnchanged`.
- **AC10 — Pure Go.** `CGO_ENABLED=0 go build ./audit/...` succeeds, and `go list -deps ./audit/...`
  lists no `github.com/zazzcode/zazzles/scan` or tree-sitter package. Verified by the CI step and
  `TestNoForbiddenImports`.
- **AC11 — Exit codes and flags.** Missing `--out`, an existing `findings.json` without `--replace`,
  an unknown scope, an unknown flag and an unknown `--fail-on` value exit 2. A table over the D-10
  rules: each `--fail-on` value against fixtures holding critical, high, moderate, low, info and
  `unknown` advisories (each value met by its own severity and worse, and `unknown` meeting both
  `low` and `high`); no `--fail-on` exits 0 with findings; a development-only high advisory exits 1
  under `--scope all --fail-on high` and 0 under `--scope prod --fail-on high`; a high advisory only
  in an `excluded` project exits 0; a met threshold with a non-`audited` project exits 3. Verified by
  `TestCLIExitCodes` and `TestFailOn`.
- **AC12 — Live check on sample copies.** `./bin/audit run` on a copy of `vuln-nextjs` reports 67
  production advisories, matching the lab's `tests/expected-audit.json`, and the 4 `minimatch`
  advisories as development-only; on a copy of `nodejs-goof` it writes a report the owner reviews.
  These runs call the npm registry through the tools and cost nothing. The registry publishes new
  advisories, so the live count may differ from the snapshot: every advisory ID added or missing
  relative to the snapshot at the lab's pinned commit is listed and explained in the run log, and a
  difference not caused by a newly published or withdrawn advisory fails the check. If the lab's
  all-dependencies snapshot exists by then, the all-dependencies run is checked the same way.
  Verified by the run log's manual evidence entry with the report paths.
- **AC13 — Clean.** `gofmt -l audit` prints nothing; `go vet ./audit/...`, `go test -race ./...`
  and the Markdown lint pass. Verified by those commands.
- **AC14 — Scope clean.** `git diff stage --stat` matches §5 Scope Verification.
- **AC15 — Tool check.** `audit tools` prints one row per supported tool (`npm`, `pnpm`) with: found
  or not, its path, its version, `tested` when the version is one the fixtures were captured with
  (npm 12.2.0; pnpm 12.23.0 and 11.25.0, the version `vuln-nextjs` pins; phase 1 records the version
  each fixture actually ran with), `untested` otherwise, and whether `audit --help` lists every flag
  INVARIANT 1 uses. It exits 0 when every tool is found and accepts the flags, otherwise 3. `run`
  performs the same check for each project's tool before auditing: a missing tool or a missing flag
  gives the project status `failed` with the reason and the D-11 install commands for the current
  operating system, printed to standard error and recorded in `findings.json` and the report, and
  runs nothing else for it; an `untested` version adds a `limits` entry and continues. No install
  command is ever executed. Verified by `TestToolsCommand` and `TestRunToolPreflight` with fake
  executables that report tested, untested, missing-flag and absent, and by `TestInstallHints`,
  which checks each D-11 row for macOS and Linux and that no hint contains a pipe into a shell.
- **AC16 — CI use.** With standard input closed, no terminal and `CI=true`, `run` completes without
  waiting for input, prints no color or progress codes, and writes `summary.md` holding the severity
  and scope counts, every non-`audited` project with its reason, each critical and high library
  with its fix version, and, with `--fail-on`, each advisory that met the threshold and whether
  `unknown` severity was the reason. The summary for the `vuln-nextjs` fixture equals
  `audit/testdata/golden/vuln-nextjs.summary.md`. Verified by `TestRunNonInteractive` and
  `TestSummaryGolden`.
- **AC17 — Lockfile prompt.** With a simulated terminal: Enter and `y` run exactly the D-11 command
  for that tool in that project directory, then audit it, with a `limits` entry; `n` records
  `no_lockfile` and runs nothing; a failing command gives `failed` with its message; two projects
  without lockfiles are asked separately. With `CI=true`, `--no-input`, or standard input not a
  terminal, no prompt is shown, no input is read and the fake tools record no lockfile command.
  Verified by `TestLockfilePrompt`.
- **AC18 — User documentation.** Every `docs/audit/` page is linked from `docs/audit/README.md`
  and from the root `docs/README.md` "Run and read an audit" table (D-15). `docs/audit/how-it-works.md`
  covers every D-18 topic in order and agrees with `.zazz/architecture/sca-design.md`.
  `docs/audit/rules.md` has every section in the D-13 table, each
  with "What audit does", "What we recommend" and "Why" headings, and the `vuln-nextjs` fix and
  count examples match the golden file. `docs/audit/install-tools.md` covers npm and pnpm on macOS,
  Linux and GitHub Actions and names the tested versions; each D-11 hint names its path. The report
  and `summary.md` link to `rules.md`. Verified by `TestRulesDocumented` (headings per section) and
  `TestInstallHints`, and by the verifier reading both pages against D-2 to D-19.
- **AC19 — Repository layout and organization.** A synthetic monorepo fixture holding an npm Node.js
  service (`services/api`), a pnpm TypeScript client with a `tsconfig.json` (`clients/web`), a
  Python service with `requirements.txt` (`services/ml`) and a `go.mod` tool (`tools/gen`) gives
  `layout: monorepo`, `ecosystems` sorted, four projects with the D-16 names and languages, the two
  Node projects `audited`, the Python and Go ones `unsupported` with the D-16 reasons, and exit 3.
  With `--ecosystems npm,pnpm` the same run lists those two `excluded` and exits 0 (no `--fail-on`).
  `vuln-nextjs` gives `layout: workspace`; the npm `mixed` fixture gives `layout: single`. The
  report and `summary.md` open with the overview, one row per project in directory order, each
  report row linking to its section. Verified by `TestRepositoryLayout`, `TestEcosystemsFlag` and
  `TestReportOverview`.
- **AC20 — Report from findings.** `audit report --out <dir>` on a run folder with the target and
  every tool removed rewrites `report.html` and `summary.md` equal to the originals apart from the
  rendered time, and leaves `findings.json` byte-identical. Verified by `TestReportCommand`.
- **AC21 — Pinned package manager.** With a fake corepack-style `pnpm` that reports the version a
  project pins: every npm and pnpm command receives `COREPACK_ENABLE_NETWORK=0` and
  `COREPACK_ENABLE_DOWNLOAD_PROMPT=0`; a project pinning an installed version records it as
  `tool.version` and `tool.pinned`; a project pinning a version the fake cannot supply is `failed`
  with the D-19 reason and `corepack install` hint, and nothing is downloaded; a `packageManager`
  naming the other manager from the lockfile is `failed` with that reason; an npm pin that differs
  from the npm that ran adds a `limits` entry. Verified by `TestPinnedPackageManager`.
- **AC22 — No absolute paths; target revision.** For a target in a temporary directory, no output
  file (`findings.json`, `report.html`, `summary.md`, `raw/run.json`) contains the temporary
  directory's path, the home directory, or any other absolute file path; `run.json` writes tool paths
  with `~`; `target` is the base name. A target that is a Git checkout records `target_revision`, the
  commit SHA read from `.git/HEAD` and its loose or packed ref without running `git`; a detached
  `HEAD` gives its SHA; a target that is not a checkout, or whose ref cannot be read, has no
  `target_revision`. Verified by `TestNoAbsolutePaths` and `TestTargetRevision`.
- **AC23 — Timeouts and cancellation.** With a fake tool that sleeps past `--timeout 1s`, the tool
  is stopped, its project is `failed` with "`<tool> audit` timed out after 1s", the other projects
  are audited, and the run exits 3. An unparseable `--timeout` exits 2. With the run's context
  canceled while a fake tool sleeps (as on Ctrl-C), the tool is stopped, that project and every
  project not yet audited are `failed` with reason `canceled`, all three output files are written,
  and the run exits 3. Verified by `TestTimeout` and `TestCancel`.

---

## 7. Test Strategy

Reference data, all created in phase 1 and committed under `audit/testdata/`:

- `pnpm/vuln-nextjs/`: `package.json`, `pnpm-workspace.yaml`, `targets/react2shell/package.json`,
  `pnpm-lock.yaml` copied from `vuln-nextjs` at commit `335a717`, and `all.json` and `prod.json`
  from `pnpm audit --json` and `pnpm audit --json --prod` run on a copy through its pin (pnpm
  11.25.0 by corepack; record the version `pnpm --version` reports in the copy).
- `npm/mixed/`: a synthetic project with `mkdirp` 0.5.1, `yargs` 4.8.1 and dev dependency
  `semver` 7.3.7 (checked during review: npm 12.2.0 reports `minimist`, `mkdirp`, `semver`, `yargs`
  and `yargs-parser`, hoisted to the top level), its
  `package-lock.json` from `npm install --package-lock-only --ignore-scripts`, and `all.json` and
  `prod.json` from npm 12.2.0. Plus hand-trimmed variants for `fixAvailable: true` and `false` and a
  lockfile version 1, each with a one-line note of what was trimmed.
- `npm/paths/`: a synthetic project whose vulnerable package sits behind a package that is not
  itself reported vulnerable, and one vulnerable package reached by more than 5 routes, with its
  lockfile and audit output.
- `layouts/monorepo/`: the AC19 tree, with an npm service and a pnpm client each holding a real
  lockfile and captured audit output, a `requirements.txt`, a `go.mod`, a `.next/package.json` marker
  and a `dist/` directory.
- `npm/errors/`: the `ENOLOCK` error object captured from npm, a non-JSON file, and a JSON file with
  `auditReportVersion: 1`.
- `pnpm/errors/`: the `ERR_PNPM_AUDIT_NO_LOCKFILE` error object captured from pnpm (exit code 1).
- `fake-tools/`: small scripts installed on a temporary `PATH` by the tests, which print a named
  fixture, record argv and working directory to a file, and exit with a chosen code.
- `golden/`, all made with a fixed clock, regenerated only with `go test ./audit/... -update`, and
  reviewed by eye on change:

  | Fixture | Golden files |
  | --- | --- |
  | `pnpm/vuln-nextjs` | `vuln-nextjs.findings.json`, `.report.html`, `.summary.md`, `.run.json` |
  | `layouts/monorepo` | `monorepo.findings.json`, `.summary.md` |
  | `npm/mixed` | `mixed.findings.json` |

Automated tests:

- `TestNPMReader`, `TestNPMPaths` — AC1. Table over the `npm/` fixtures; asserts library names, versions, advisory
  IDs, paths, fix target and change.
- `TestPNPMReader` — AC2. Asserts the record set, advisory counts, workspace roots and fix targets,
  plus a trimmed variant where one advisory's patched range is not `>=X` and lands in
  `fix.unresolved`.
- `TestScopeLabels` — AC3. Paired inputs, including a forced pnpm `dev` disagreement.
- `TestVersionChange` — D-7. Table: patch, minor, major, a minor change below 1.0 as `major`,
  prerelease, highest of several `>=X` minimums, other range forms, unparseable.
- `TestCleanText` — INVARIANT 6. Control, zero-width and bidirectional characters, length cut.
- `TestDetectProjects` — AC5. Temporary directory trees.
- `TestRepositoryLayout`, `TestEcosystemsFlag`, `TestReportOverview` — AC19, on `layouts/monorepo/`,
  `pnpm/vuln-nextjs/` and `npm/mixed/`.
- `TestNoLockfileSteps` — AC5. An npm project and a pnpm project without lockfiles, with no
  terminal: the text names the right command, and the fake tools record no call.
- `TestLockfilePrompt` — AC17. The terminal check and standard input are injected into `cli.Run`,
  so the test feeds Enter, `y` and `n` without a real terminal.
- `TestRunCommands`, `TestRunFailures`, `TestRunScopeFlag` — AC3, AC4 through the CLI with fake tools.
- `TestIngestMatchesRun`, `TestIngestExternal`, `TestRunFolderLayout`, `TestReplaceClearsRaw` — AC6.
- `TestReportCommand` — AC20.
- `TestFindingsGolden`, `TestDeterministic`, `TestSchemaDocumented` — AC7, over every §7 golden.
- `TestNoAbsolutePaths`, `TestTargetRevision` — AC22.
- `TestTimeout`, `TestCancel` — AC23, with a fake tool that sleeps.
- `TestReportSections`, `TestReportNoExternalResources`, `TestReportHostileText` — AC8, parsing the
  HTML rather than comparing whole strings, plus the HTML golden.
- `TestRunLeavesTargetUnchanged` — AC9.
- `TestNoForbiddenImports` — AC10, from `go list -deps` output.
- `TestCLIExitCodes`, `TestFailOn` — AC11, tables.
- `TestToolsCommand`, `TestRunToolPreflight`, `TestInstallHints` — AC15, with fake executables.
- `TestPinnedPackageManager` — AC21, with a fake corepack-style `pnpm`.
- `TestRulesDocumented` — AC18. Reads `docs/audit/rules.md` and checks each D-13 section has its
  three headings.
- `TestRunNonInteractive`, `TestSummaryGolden` — AC16.

Intentionally not tested: npm report version 1 parsing (rejected by D-8, covered by the error
fixture), and network failures inside the tools (they surface as tool errors, covered by AC4).

Manual verification: AC12 on sample copies, recorded in the run log.

---

## 8. TDD Entry Point + Prescriptive Execution Sequence

### TDD Entry Point

```go
func TestPNPMReader(t *testing.T) {
	// The vuln-nextjs production audit is the lab's committed ground truth: 67 distinct
	// advisories across 6 name-and-version records.
	libs, _, err := pnpm.Read(readFixture(t, "pnpm/vuln-nextjs/prod.json"))
	if err != nil {
		t.Fatal(err)
	}
	if n := len(libs); n != 6 {
		t.Fatalf("records = %d, want 6", n)
	}
	if n := countDistinctAdvisoryIDs(libs); n != 67 {
		t.Fatalf("distinct advisories = %d, want 67", n)
	}
}
```

### Prescriptive Execution Sequence

**Phase 1: Fixtures.** Capture §7 reference data on copies, never in the samples. This is a manual
step the Lead Agent performs on copies in the scratchpad, running the package-manager commands §7
names (such as `npm install --package-lock-only --ignore-scripts` for a synthetic project, and the
audits through each copy's pinned tool). It is not `audit` running them: halt condition 8 and
INVARIANT 1 govern the commands `audit` executes. Record each command, its directory and the tool
version that ran in the run log. Run `go test ./audit/...` (no packages yet is fine).

**Phase 2: Model.** Write `audit/internal/model` from the skeleton below: types, sorting, scope
labelling, version change, text cleaning, with `TestScopeLabels`, `TestVersionChange`,
`TestCleanText`.

**Phase 3: npm reader** and **Phase 4: pnpm reader**, in parallel. Each returns
`[]model.Library` plus `[]string` limits, or an error for an unrecognized shape.

**Phase 5: Runner.** `run.CheckTool(ctx, name)` for the tool check, then `run.Detect(root)` and
`run.Audit(ctx, project, scope)`, using
`exec.CommandContext` with an argument list, the project directory as `Dir`, and the D-20
timeout and cancellation.

**Phase 6: Report.** `report.WriteFindings`, `report.WriteHTML` and `report.WriteSummary`, golden
files, hostile-text tests.

**Phase 7: CLI.** `run`, `ingest`, `report`, `tools` and `version` subcommands; `--timeout <duration>`
(run; default `5m`, D-20); flags `--target` (run, and
ingest with per-file flags), `--raw` (ingest), `--npm-all`, `--npm-prod`, `--pnpm-all`, `--pnpm-prod`
each as `[dir=]file` and repeatable (ingest), `--tool-version tool=version` (ingest), `--out`,
`--replace`, `--scope all|prod|dev` (default `all`), `--fail-on <severity>`, `--no-input` (run),
`--ecosystems <list>` (run and ingest; default every ecosystem).
Exit codes per D-10.

**Phase 8: Documentation and CI.** `docs/audit/findings-schema.md` from the golden file,
`docs/audit/rules.md` (D-13), `docs/audit/install-tools.md` (D-14), `docs/audit/how-it-works.md`
(D-18),
`docs/audit/README.md`, `audit/README.md`, contributing commands, the CI step, architecture package
map, plan and index state. Then AC12 on sample copies.

### Skeleton: `audit/internal/model/findings.go`

```go
// Package model holds the zazzles.audit/v1 findings file and the labels audit computes.
package model

const Schema = "zazzles.audit/v1"

type Findings struct {
	Schema      string    `json:"schema"`
	GeneratedAt  string   `json:"generated_at"`
	AuditVersion string   `json:"audit_version"` // set at build with -ldflags; "dev" otherwise (D-21)
	Target         string `json:"target"`                    // base name only (INVARIANT 7)
	TargetRevision string `json:"target_revision,omitempty"` // commit SHA from .git files, no git run
	Scope       string    `json:"scope"` // all | prod | dev
	Layout      string    `json:"layout"`     // single | workspace | monorepo (D-16)
	Ecosystems  []string  `json:"ecosystems"` // every ecosystem found, sorted
	Projects    []Project `json:"projects"`
	Limits      []string  `json:"limits"`
}

type Project struct {
	Dir        string    `json:"dir"`        // relative to target, "." for the root
	Name       string    `json:"name"`       // package.json name, else the directory (D-16)
	Language   string    `json:"language"`   // display label: TypeScript | JavaScript (D-16)
	Ecosystem  string    `json:"ecosystem"`  // npm
	Workspaces []string  `json:"workspaces"` // member directories, "." first (D-6)
	Tool       Tool      `json:"tool"`
	Status     string    `json:"status"` // audited | failed | no_lockfile | unsupported | excluded
	Reason    string    `json:"reason,omitempty"`
	Lockfile  *File     `json:"lockfile,omitempty"`
	Inputs    []Input   `json:"inputs"`
	Counts    Counts    `json:"counts"`
	Libraries []Library `json:"libraries"`
}

// Tool is the audit tool that ran for one project (json tags lower-case).
type Tool struct {
	Name    string `json:"name"`             // pnpm
	Version string `json:"version"`          // 11.25.0, as run in the project (D-19)
	Pinned  string `json:"pinned,omitempty"` // "pnpm@11.25.0" from packageManager
	Path    string `json:"-"`                // never in findings.json (INVARIANT 7)
}
type File struct{ Path, SHA256 string }
type Input struct{ Path, SHA256, Scope string }        // raw/services/api/npm-all.json, all (D-3)
// Counts are distinct advisory IDs by severity, plus the number of library records (D-5).
type Counts struct{ Critical, High, Moderate, Low, Info, Unknown, Libraries int }

type Library struct {
	Name       string     `json:"name"`
	Version    string     `json:"version"` // installed; "" only when the lockfile cannot say (D-4)
	Scope      string     `json:"scope"` // prod | dev
	Direct     bool       `json:"direct"`
	Paths      []Path     `json:"paths"`      // the 5 shortest (D-4)
	PathCount  int        `json:"path_count"` // every path found
	Advisories []Advisory `json:"advisories"`
	Fix        Fix        `json:"fix"`
}

type Path struct {
	Workspace string   `json:"workspace"` // ".", "targets/react2shell"
	Chain     []string `json:"chain"`     // ["next", "postcss"]
}

type Advisory struct {
	IDs      []string `json:"ids"` // GHSA, then CVEs, then npm-advisory:<n> (D-8)
	Severity string   `json:"severity"` // critical | high | moderate | low | info | unknown
	CVSS     *CVSS    `json:"cvss,omitempty"`
	CWE      []string `json:"cwe"`
	Title    string   `json:"title"`
	URL      string   `json:"url"`
	Affected string   `json:"affected"`
	Patched  string   `json:"patched,omitempty"`
	Source   string   `json:"source"` // the tool that reported it
}

type CVSS struct{ Score float64; Vector string }

type Fix struct {
	Available bool   `json:"available"`
	Package   string `json:"package,omitempty"` // the package to raise; a parent for D-5
	Target    string `json:"target,omitempty"`
	Change    string `json:"change"` // patch | minor | major | unknown | none
	Source    string `json:"source"` // who stated the target: "tool" in 01; "osv" from specification 02
	// Unresolved lists advisory IDs the target does not clear because the tool gave no exact fix.
	Unresolved []string `json:"unresolved"`
}
```

Exact JSON tags for the short structs follow the lower-case `snake_case` style above; the golden
file and `docs/audit/findings-schema.md` are the contract once written.

### Skeleton: `audit/cli/main.go`

```go
// Package cli owns argument handling, wiring and exit codes for the audit command.
package cli

const (
	exitOK       = 0
	exitFailOn   = 1
	exitUsage    = 2
	exitNotClean = 3
)

// version is set at build time: -ldflags "-X github.com/zazzcode/zazzles/audit/cli.version=<v>" (D-21).
var version = "dev"

// Env carries standard input and the terminal check so tests can answer the D-11 prompt.
type Env struct {
	Stdin      io.Reader
	IsTerminal func() bool      // standard input and standard error are terminals, CI unset
	Now        func() time.Time // the only clock; tests pass a fixed time (INVARIANT 5)
}

func Run(args []string, env Env, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return exitUsage
	}
	switch args[0] {
	case "run":
		return runCommand(args[1:], env, stdout, stderr)
	case "ingest":
		return ingestCommand(args[1:], env, stdout, stderr)
	case "report":
		return reportCommand(args[1:], env, stdout, stderr)
	case "tools":
		return toolsCommand(args[1:], env, stdout, stderr)
	case "version":
		fmt.Fprintln(stdout, version) // D-21
		return exitOK
	}
	usage(stderr)
	return exitUsage
}
```

---

## 9. Definition Of Done

- [ ] §1 required reading consumed; standards-index verification recorded.
- [ ] §10 Open Questions resolved and logged.
- [ ] `go test -race ./... -count=1` green.
- [ ] AC12 live check on sample copies recorded with report paths.
- [ ] `gofmt -l audit` prints nothing; `go vet ./...` and the Markdown lint pass.
- [ ] `git diff stage --stat` matches §5 Scope Verification.
- [ ] One PR, as approved in §3.
- [ ] AC1–AC23 verified, with evidence cited.
- [ ] Run log section `01 npm and pnpm` up to date, including Contributor Agent outcomes.
- [ ] Verifier sub-agent returned all-pass.
- [ ] Draft PR body links this specification and lists each AC's verification.

---

## 10. Open Questions

Each has a recommended answer; confirm or change before code is written.

- **OQ-1** — Binary name in the repository: `./bin/audit`, as `scan` is `./bin/scan`? The installed
  release name (`zazzles-audit`) is decided in the first-release specification. Recommended: yes.
- **OQ-2** — `--out` required (D-3), rather than a default under the target? Recommended: required.
- **OQ-3** — Default `--scope all`, with each library labelled? Recommended: yes.

---

## 11. Run Log Protocol

Run log: `.zazz/ephemeral/dependency-audit-run-log.md`, shared by the series, section
`01 npm and pnpm`. It is ignored by Git. Append only. Required sections: Standards Verification, OQ
Resolutions, Phase Completions, Deviations, Manual Evidence Locations, QA Findings & Rework, Issues &
Recoveries, Verifier Sub-Agent Report.

Session start: read this specification, read the run log, confirm the next phase from the latest
Phase Completion entry, resolve open questions, then begin.

---

## 12. Agent Implementation Prompt

```text
You are starting fresh in the zazzles worktree `audit-mvp` (branch audit-mvp). Verify pwd,
branch, status and `git worktree list` per AGENTS.md before editing.
Your task is to implement Dependency Audit 01: the audit command for npm and pnpm.

Specification: .zazz/specifications/audit/01-node.md
Shared run log: .zazz/ephemeral/dependency-audit-run-log.md (section "01 npm and pnpm")
Execution tracking: local run log only
Implementation coordination: Lead Agent; Sonnet Contributor Agents allowed for phases 3, 4 and 5
Companion skills to load: spec-driven, doc-check

Read the specification end to end, then the run log. Resolve §10 open questions with the owner.
Verify standards via .zazz/standards/index.yaml against §3 and record the result.

LEAD AGENT / CONTRIBUTOR AGENTS
- Work only in this worktree. Contributor Agents share it and own the disjoint directories in §5.
- Give each Contributor Agent its phase, scope, ACs, evidence and the §5 halt conditions. Review
  every diff and run the gates yourself before accepting it.

NON-NEGOTIABLE RULES
1. Follow §5. Never run any command against a target other than those in INVARIANT 1.
2. Samples are read-only: capture fixtures and run AC12 on copies.
3. No network requests from audit itself. The tools contact the npm registry; that is expected.
4. Every AC needs evidence.

ORDER OF WORK
1. Read; resolve OQs; verify standards.
2. Phase 1 fixtures; then the TDD entry point in §8.
3. Phases 2 to 8.
4. DoD in §9; dispatch the verifier; prepare the draft PR into stage. Do not merge.

VERIFIER SUB-AGENT
"You are verifying Dependency Audit 01 in the audit-mvp worktree. Read
.zazz/specifications/audit/01-node.md and .zazz/ephemeral/dependency-audit-run-log.md.
For each AC, run the cited test or command and check the result yourself. Read docs/audit/rules.md
and install-tools.md against D-2 to D-19 and report any rule they omit or misstate. Check INVARIANTs 1 to 7
against the code, including every exec call. Check `git diff stage --stat` against §5. Do not modify
code or the run log. Return PASS or FAIL per AC with evidence."

Only declare done after the verifier reports all-pass.
```

---

## 13. Implementation And Review Change Log

### 2026-11-28 — Lockfile prompt for projects without one

**Source.** Deliverable Owner review.

**Changed Sections.** INVARIANT 1, INVARIANT 2, D-11, D-12, AC5, AC9, AC17, §1.e, §5 halt
condition 8, §7, §8 phase 7 and the `cli` skeleton, §9.

**Rationale.** npm and pnpm both refuse to audit without a lockfile (checked with npm 12.2.0 and
pnpm 12.23.0: a JSON error object and exit code 1). The owner wants `audit` to handle this as a
setup script does: show the command, and run it when the user accepts with Enter or `y`.

**Summary.** At a terminal, `run` asks per project before running the D-11 lockfile command, then
audits the project. In CI, without a terminal or with `--no-input`, it never asks and records
`no_lockfile` with the steps. This is the one command allowed to write into the target. `cli.Run`
takes an `Env` with standard input and the terminal check. pnpm's error object is a fixture.

**Verification Impact.** New `TestNoLockfileSteps`, `TestLockfilePrompt` (AC17) and a `pnpm/errors/`
fixture; AC9 also covers a declined prompt.

### 2026-11-28 — One record per name and version; counts are distinct advisories

**Source.** Deliverable Owner review.

**Changed Sections.** INVARIANT 3, D-4, D-5, AC1, AC2, §8 TDD entry point and model skeleton.

**Rationale.** "One record per vulnerable package" was ambiguous. pnpm lists each advisory once
across the versions it affects, so `vuln-nextjs` production has 67 distinct advisories but 95
advisory rows across records, and the earlier entry point would have counted 95.

**Summary.** A library record is one name at one installed version; `Library.Installed []string`
becomes `Library.Version string`. npm's per-name entries are split by lockfile version. Counts are
distinct advisory IDs by severity plus a record count, checked against pnpm's
`metadata.vulnerabilities`.

**Verification Impact.** AC1 adds a two-version npm case; AC2 asserts seven records, distinct counts
and per-severity totals; the entry point checks 6 records and 67 distinct advisories.

### 2026-11-28 — One fix target per record

**Source.** Deliverable Owner review.

**Changed Sections.** D-7, AC2, §7, §8 model skeleton.

**Rationale.** A record's advisories name different patched minimums (`next` 13.4.19: from
`>=13.5.11` to `>=15.5.29`), and D-7 did not say which becomes the record's fix.

**Summary.** For pnpm, the target is the highest `>=X` minimum among the record's advisories;
advisories without an exact fix are listed in the new `fix.unresolved`. npm keeps its own
`fixAvailable`. A minor change below 1.0 is `major`. Each advisory keeps its own `patched` range.

**Verification Impact.** AC2 asserts the six `vuln-nextjs` fix targets; `TestVersionChange` adds the
pre-1.0 and highest-minimum cases; `TestPNPMReader` adds an unresolved case.

### 2026-11-28 — User documentation of the rules, and an install guide

**Source.** Deliverable Owner review.

**Changed Sections.** §3 In Scope, D-11, D-13 (new), D-14 (new), AC18 (new), §8 phase 8, §9, §12
verifier prompt.

**Rationale.** The owner wants the rules that shape the findings explained to users as "what is
recommended and why", and a guide for installing each ecosystem's tools.

**Summary.** New `docs/audit/rules.md` with a what, recommendation and why section per rule, linked
from the report and summary. New `docs/audit/install-tools.md` for Node.js, npm and pnpm, linked from
every install hint. 03 and 04 extend both pages.

**Verification Impact.** New AC18 with `TestRulesDocumented`; the verifier reads both pages.

### 2026-11-28 — User documentation layout

**Source.** Deliverable Owner review.

**Changed Sections.** §3 In Scope, D-15 (new), AC18.

**Rationale.** User docs belong in the repository's root `docs/`, separated by module with an index.

**Summary.** Audit pages live in `docs/audit/`, indexed by `docs/audit/README.md` and by a new "Run
and read an audit" table in `docs/README.md`.

**Verification Impact.** AC18 checks both indexes link every page.

### 2026-11-28 — Install guide in two parts; Yarn and Bun later

**Source.** Deliverable Owner review.

**Changed Sections.** D-14, §3 Out Of Scope, AC5.

**Rationale.** OSV-Scanner becomes a standard install for every user, and Yarn and Bun come in a
later specification through it.

**Summary.** `install-tools.md` has an "Every user" part and per-ecosystem parts. `bun.lock`-only
projects are `unsupported` in 01, like `yarn.lock`, until specification 06.

**Verification Impact.** AC5 adds a `bun.lock`-only directory.

### 2026-11-28 — Where OSV is used

**Source.** Deliverable Owner review.

**Changed Sections.** D-13.

**Rationale.** The owner asked for OSV's use to be stated for every language with its purpose.

**Summary.** The series index has a "Where OSV is used" table; `rules.md` opens with a section that
carries it for users.

**Verification Impact.** AC18 and `TestRulesDocumented` cover the new section.

### 2026-11-28 — Workspaces, stray package.json files, and any repository shape

**Source.** Deliverable Owner review.

**Changed Sections.** §0, D-6, D-13, D-16 (new), AC5, AC8, AC19 (new), §7, §8 phase 7 and the
model skeleton, §9.

**Rationale.** In `vuln-nextjs`, the workspace member `targets/react2shell` and three `.next`
build markers would each have been `no_lockfile`, making the golden run exit 3. The owner also wants
`audit` pointed at any repository, single service or multi-language monorepo, with an organized
report.

**Summary.** Members come from pnpm's `importers:` keys or npm's `workspaces`; `package.json` files
without dependency fields, and build directories, are not projects. One walk finds projects of every
ecosystem; ecosystems not yet supported are listed `unsupported` with the specification that adds
them. `findings.json` records `layout` and `ecosystems`; each project has a name and language label.
The report and summary open with a repository overview. `--ecosystems` excludes ecosystems
knowingly, without exit 3.

**Verification Impact.** AC5 extended; new AC19 with `TestRepositoryLayout`, `TestEcosystemsFlag`,
`TestReportOverview` and a synthetic monorepo fixture.

### 2026-11-28 — Timeouts, fixture capture, AC order, scope, live check, version

**Source.** Deliverable Owner review.

**Changed Sections.** §3 In Scope, §6 order, D-13, D-20 and D-21 (new), AC12, AC23 (new), §7, §8
phases 1, 5 and 7, the model and `cli` skeletons, §9.

**Rationale.** The remaining review items: no status for a timeout or interrupt; phase 1 read as
breaking halt condition 8; ACs out of order; this specification missing from §3; AC12 assumed a
live count could not change; 02 needed `fix.source` and a version string.

**Summary.** `--timeout` and cancellation give `failed` projects and complete files. Fixture capture
is a manual step outside `audit`. ACs are listed in numeric order, numbers unchanged. AC12 explains
every live difference from the snapshot. `Fix.Source` (`"tool"`) and `audit_version` (`dev` unless
set at build) are in the model, and `audit version` prints it.

**Verification Impact.** New AC23 with `TestTimeout` and `TestCancel`.

### 2026-11-28 — Golden files, a fixed clock and no absolute paths

**Source.** Deliverable Owner review.

**Changed Sections.** INVARIANT 5, INVARIANT 7 (new), D-3, AC7, AC22 (new), §7, §8 model and `cli`
skeletons, §9.

**Rationale.** The golden list left out the summary, the monorepo and `run.json`; masking times in
HTML and Markdown is fragile; and absolute target and tool paths would leak the user's home
directory into shared artifacts and break golden files on other machines.

**Summary.** Time comes only from `Env.Now`, so goldens compare byte for byte. `target` is a base
name, with `target_revision` read from `.git` files; tool paths stay out of `findings.json` and use
`~` in `run.json`. The §7 golden table covers three fixtures.

**Verification Impact.** AC7 uses the fixed clock over every golden; new AC22 with
`TestNoAbsolutePaths` and `TestTargetRevision`.

### 2026-11-28 — One advisory field mapping for npm and pnpm

**Source.** Deliverable Owner review, checked against the `vuln-nextjs` snapshot and npm 12.2.0.

**Changed Sections.** INVARIANT 3, D-8, AC1, AC2, §8 model skeleton.

**Rationale.** pnpm gives CWE as one comma-separated string and no CVSS or CVE; npm gives a CWE
list and CVSS, and its GHSA only inside the URL.

**Summary.** A D-8 table maps both tools to the same fields; IDs are GHSA, CVEs, then a shared
`npm-advisory:` number; a field the tool does not give is absent, never zero.

**Verification Impact.** AC1 and AC2 assert the mapping; `docs/audit/findings-schema.md` documents
the ID prefixes.

### 2026-11-28 — `--fail-on` values, unknown severity and scope

**Source.** Deliverable Owner review.

**Changed Sections.** D-10, D-13, AC11, AC16.

**Rationale.** `--fail-on` had no defined values, no rule for `unknown` severity, and no rule for
development-only findings.

**Summary.** Values `critical` to `info`, each meaning that severity or worse; `unknown` meets every
threshold; every finding in the run's scope counts, so `--scope prod` gates on production only;
`excluded` projects do not count. The summary lists what met the threshold.

**Verification Impact.** AC11 becomes a table test with new `TestFailOn`; AC16 checks the summary
lines.

### 2026-11-28 — Pinned package manager

**Source.** Deliverable Owner review, after a check with corepack 0.36.0.

**Changed Sections.** INVARIANT 1, D-13, D-14, D-19 (new), AC15, AC21 (new), §7, §8 model skeleton.

**Rationale.** On the owner's machine `pnpm` is corepack's shim, so in `vuln-nextjs` it runs the
pinned 11.25.0, not 12.23.0, and for an uninstalled pin it would download one.

**Summary.** Commands run with corepack's network off; an uninstalled pin fails the project with a
printed `corepack install` hint; `Tool` records the version as run and the pin; a pin naming the
other manager fails clearly. pnpm 11.25.0 joins the tested versions, and fixtures record the version
they actually ran with.

**Verification Impact.** New AC21 with `TestPinnedPackageManager`.

### 2026-11-28 — npm dependency paths from the lockfile graph

**Source.** Deliverable Owner review, after a check with npm 12.2.0.

**Changed Sections.** D-2, D-4, D-5, D-13, AC1, §7, §8 model skeleton.

**Rationale.** npm's `nodes` are hoisted install locations and its `effects` name only vulnerable
parents, so the report alone cannot give the route from the app to a vulnerable package.

**Summary.** npm paths come from a breadth-first walk of `package-lock.json` from each member root,
resolving names as Node.js does; each record keeps the 5 shortest paths and a `path_count`, for npm
and pnpm. `direct` is computed and checked against `isDirect`. The lockfile `dev` flag cross-checks
the scope. Lockfile version 1 falls back to the `effects` chain with a limit.

**Verification Impact.** AC1 extended; new `TestNPMPaths` and the `npm/paths/` fixture.

### 2026-11-28 — Design document and "How audit works"

**Source.** Deliverable Owner review.

**Changed Sections.** §3 In Scope, D-15, D-18 (new), AC18, §8 phase 8.

**Rationale.** The owner asked for the design to be recorded in the design docs and explained to
users.

**Summary.** `.zazz/architecture/sca-design.md` is rewritten as the Dependency Audit design:
principles, pipeline, repository model, adapters, findings model, run folder, network, CI and
correlation. New `docs/audit/how-it-works.md` explains it for users and links to `rules.md`.

**Verification Impact.** AC18 checks the new page against D-18 and the design.

### 2026-11-28 — Self-contained run folders; ingest and report from evidence

**Source.** Deliverable Owner review.

**Changed Sections.** D-3, D-13, D-17 (new), AC6, AC20 (new), §3, §7, §8 phase 7 and the model
skeleton, §9.

**Rationale.** `ingest` could not reproduce `run`'s findings: it had no tool versions, target,
lockfiles or detection results, and raw files of nested projects would have overwritten each other.
`audit report` had no flags or acceptance criterion.

**Summary.** A run folder mirrors project directories under `raw/` and holds `run.json` and lockfile
copies. `ingest --raw` rebuilds from it exactly; `ingest --target` with per-file flags reads outside
output, with `--tool-version`. `audit report` re-renders from `findings.json` alone. `--replace`
clears stale raw files. The design is recorded in `.zazz/architecture/sca-design.md`.

**Verification Impact.** AC6 rewritten with four tests; new AC20 with `TestReportCommand`.

---

*End of specification. Implementation proceeds from this specification and the run log; no
separate execution document is created.*
