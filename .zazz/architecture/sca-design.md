# Dependency Audit design

[Architecture overview](README.md#overview)

Dependency Audit is the software composition analysis (SCA) module: the `audit` command under
`audit/`. It finds known-vulnerable dependencies in a repository and writes a findings file for
Remediation Skills and other tools, an HTML report for people, and a Markdown summary for CI. It is separate from Code
Scan and does not replace it. This document owns the design. The
[specification series](../specifications/audit/README.md) owns the delivery order and the exact
acceptance criteria. The user guide `docs/audit/how-it-works.md`, written by specification 01,
explains the same design for users.

## Principles

- `audit` MUST NOT find vulnerabilities itself. Established tools find them; `audit` orchestrates
  them, normalizes their output, adds advisory detail, labels what it can compute exactly, and
  reports.
- Audit passes MUST be read-only and MUST NOT resolve or build packages. The only target-write
  action in 01 is generating a missing npm or pnpm lockfile after the user explicitly approves
  the exact command and disclosed project write scope at a terminal
  ([01 D-11](../specifications/audit/01-node.md#d-11--install-hints-are-printed-never-run)).
- A failure MUST NOT look like a clean result. A missing tool, missing lockfile, tool error,
  unrecognized output or unsupported ecosystem gives the project a non-`audited` status, appears in
  the report, and sets exit code 3. The only exception is a project the user excluded with
  `--ecosystems`.
- Every advisory fact MUST come from a tool or a named advisory source. `audit` adds only labels it
  computes exactly: scope, direct or transitive, paths, fix target and change size, hashes, layout.
- `audit/` MUST use the Go standard library only, build with `CGO_ENABLED=0`, and import nothing
  from `scan/` or `agent/`. Lockfile formats the standard library cannot read are reported with a
  stated limit; one pinned parser is the only allowed exception, and only with owner approval.
- Output MUST be deterministic apart from timestamps.

## Pipeline

```text
detect ─▶ check tools ─▶ audit each project ─▶ normalize ─▶ enrich (02) ─▶ report
  │            │                 │                 │             │            │
 walk the    found, version,   native tool or    one record    OSV, NVD,     findings.json
 repository  flags; install    OSV-Scanner; raw  per name and  KEV, EPSS;    report.html
 by marker   hints printed     output saved to   version;      ordering by   summary.md
 files                         the run folder    labels        CVSS
```

`ingest` starts at "normalize" from saved output, and `report` re-renders from `findings.json`.
Neither runs a tool.

## Repository walk and project model

`audit run --target <repo>` walks the repository once and finds projects of every ecosystem by
their marker files ([01 D-16](../specifications/audit/01-node.md#d-16--any-repository-shape-reported-in-an-organized-way)).

- **A project is one lockfile root**: the directory holding `package-lock.json`, `pnpm-lock.yaml`,
  a Python lockfile or requirements files, or `composer.lock`. Workspace members belong to their
  root's project (pnpm `importers:`, npm `workspaces`) and are listed as its `workspaces`.
  Every pnpm lockfile reader selects the same project document. A package-manager document
  contributes neither inventory nor copies. The evidence hash covers both documents.
- **Not projects**: `package.json` files with no dependency fields (build markers) and build or
  cache directories (`node_modules`, `.next`, `dist`, `build`, `coverage` and similar). Skips are
  counted in `limits`.
- **Ecosystems not yet supported** are recorded `unsupported` with the reason, never ignored.
- **Layout**: `single` (one project), `workspace` (one project with members) or `monorepo` (more
  than one project, in any mix of languages).
- Each project carries a `name`, a display `language`, its `ecosystem`, `tool`, `status`, counts and
  library records. The report and summary open with a repository overview, one row per project,
  then one section per project.

For workspace graphs with member roots, copy assessment records full graph reach and the
closure of each member's links. The digest applies an optional saved member selection after
canonical plan placement. The selection is persisted in the raw run manifest so replay can
reproduce decision outputs while the findings and companion remain whole-lockfile evidence.

## Adapter boundary

Go owns orchestration, normalization, identity, reporting and correlation. Each ecosystem's audit
tool is an external program behind an adapter. Native tools come first where one reads the lockfile
safely; OSV-Scanner covers lockfiles no native tool reads. The
[series' OSV table](../specifications/audit/README.md#where-osv-is-used) owns the per-language
mapping:

| Ecosystem | Detection tool | Why that tool |
| --- | --- | --- |
| npm, pnpm | `npm audit`, `pnpm audit` | Tree-aware fixes, exact production and development split |
| Python requirements files | `pip-audit` with `--no-deps --disable-pip` | The PyPA tool; audits pinned files without resolving |
| Python lockfiles | OSV-Scanner | No native audit reads `uv.lock`, `poetry.lock`, `Pipfile.lock`, `pdm.lock` or `pylock.toml` |
| PHP | `composer audit --locked --no-plugins` | Exact development split, abandoned packages |
| Yarn (v1 and Berry) | OSV-Scanner with `--all-packages`, cross-checked against Audit's own `yarn.lock` reader | No safe native audit in the series; the reader supplies scope, paths and the packages OSV-Scanner must have examined ([Audit 06](../specifications/audit/06-yarn.md)) |
| Bun (planned) | OSV-Scanner | No safe native audit in the series |

Yarn is its own ecosystem (`yarn`) and shares the Node path through the helpers of
`audit/internal/model/ecosystems.go`. The path is chosen by ecosystem before tool name, so a Yarn
project never reaches the Python OSV-Scanner path. The run saves the lockfile, one pass with
scope `all` and `yarn-declarations.json` (members' declarations with unsafe ranges as digests,
root `resolutions`, `registry_public`), from which replay recomputes scope, drift and the
cross-check. Affected copies, candidates, runtime lifecycle and drivers are stated as not
computed for Yarn until Audit 06 slices 3 and 4.

Every adapter MUST:

- run only an exact, listed argument list, with no shell, in the project directory, with a timeout;
- check the tool is installed, report its version as tested or untested, and confirm it accepts
  every flag the adapter uses, before running it;
- print, never run, the install command when the tool is missing;
- follow a project's pinned package-manager version and never let a version manager such as
  corepack download one ([01 D-19](../specifications/audit/01-node.md#d-19--a-pinned-package-manager-is-followed-never-downloaded));
- recognize its output strictly and reject an unknown shape as `failed`;
- record the raw output and its hash.

## Findings model

The findings file, `zazzles.audit/v1`, is a versioned contract documented in
`docs/audit/findings-schema.md`. A change to a field's meaning bumps the version; added fields do
not.

- **One library record per package name and installed version.** Each holds only its own
  advisories, its dependency paths (each rooted at a workspace member), its scope (`prod` or
  `dev`), whether it is direct, and one fix.
- **Scope** comes from the difference between an all-dependencies and a production-only audit, from
  the lockfile where it states the split, or is stated as unknown.
- **Counts** distinguish repository advisory IDs, affected package-version records, and
  record-and-advisory occurrences. The saved repository totals drive both rendered overviews.
  Existing project counts retain the audit tool's severity labels.
- **Fix**: the target is the highest exact patched minimum among the record's advisories, the
  lowest version that clears them all. Advisories with no exact fix are listed in
  `fix.unresolved`. The change is `patch`, `minor` or `major`; a minor change below 1.0 is `major`.
- **Advisory enrichment** (specification 02) adds an `enrichment` object per advisory with each
  source's answer and status, source-attributed mechanism text, named affected symbols when
  supported by the advisory, direct NVD detail links for known CVEs, an ordering score by CVSS with
  its source, and each library's `rank`, critical and high first.

## Run folder

A run folder MUST be self-contained, so findings can be rebuilt and checked without the target or
any tool ([01 D-3](../specifications/audit/01-node.md#d-3----out-is-required-and-a-run-folder-is-self-contained)):

```text
<out>/findings.json, report.html, summary.md
<out>/evidence.json                         run evidence companion, rebuilt from the folder
<out>/remediation-plan.json                 record of the remediation plan, rebuilt from the folder
<out>/remediation-plan.html                 page of the remediation plan, drawn from that record alone
<out>/raw/run.json                          run manifest, project keys and evidence digests
<out>/raw/projects/<key>/<tool>-<scope>.json raw output from each attempted audit pass
<out>/raw/projects/<key>/<lockfile>          exact lockfile copy
<out>/advisories/                  enrichment cache (specification 02)
```

`--out` is required, except for a `run` of a project whose settings name a [root folder for reports](../specifications/audit/39-default-report-folder.md). Inside the target that root lies below `.zazzles`. `--replace` validates input before replacing managed
files. `ingest --raw` verifies and replays the saved evidence. `report` reads the findings
alone. Raw evidence can contain paths and private registry URLs and should be reviewed before sharing.
The raw manifest and findings carry the same original run options and subsequent enrichment
steps. Replay reproduces the evidence snapshot and preserves that provenance.

`evidence.json` ([18A](../specifications/audit/18a-run-evidence.md)) is a pure function of the
validated folder: exposure by labelled unit and scope with the projects covered, the state of
every source, disagreements between sources, lock consistency, excluded member locks and the
evidence Audit does not observe. The manifest does not bind it, so adding it changes no side ID;
`audit query validate` rebuilds it instead. A source that did not complete yields a null with a
reason, never 0, and no figure adds two units. `report.html` and `summary.md` render the struct
written to the file and compute nothing of their own. The run records an excluded member lock
and a project's manifest drift in `raw/run.json` only when they occur.

`remediation-plan.json` ([planner 02](../specifications/initiatives/audit-remediation-planner/02-record-in-the-bundle.md))
holds the steps, places and planned pull requests of each project, or the reason why it has none. `run`, `ingest`,
`enrich` and `report` make it through one function (`plan` in `audit/cli/plan_output.go`) from `raw/run.json`,
`findings.json`, `remediation.json` and `dependencies.jsonl`. The manifest does not name it. `audit query validate` builds
it again and compares the bytes, and asks which build wrote it only when they differ
([the order of its checks](../specifications/initiatives/audit-remediation-planner/02-record-in-the-bundle.md#d-4--how-validate-proves-it)).
`audit compare` does not read it.

## Network

Database and container declaration assessment uses bounded static source reads and copies
only normalized evidence into the run bundle. Driver and server compatibility uses
versioned tables. It does not connect to a database or start a container.

Container OS assessment imports caller-supplied Trivy v2 image reports. It binds each report hash
to an inventoried declaration, concrete manifest digest and OCI platform. If a declared or reported
digest names an index, the index bytes must match that digest and its descriptor must name the
child manifest and platform. OS inventory and vendor revision matches remain scoped to that
subject. The run bundle keeps normalized evidence and hashes for offline replay. Audit treats
missing or partial image evidence as a coverage gap. OS assessment uses separate counts and leaves
application dependency gates unchanged.

The tools contact their own advisory services with package names and versions, as each tool does
when run by hand. Audit enrichment sends advisory and CVE identifiers to the four advisory
hosts specified in [Audit 02](../specifications/audit/02-enrichment.md#2-invariants). The opt-in
package freshness check sends eligible package names to the public npm registry without
credentials. `--offline` stops every request Audit makes.

## Local, CI and Agent use

The same binary runs everywhere. It prompts only for the lockfile question and only at a terminal;
with `CI` set, no terminal or `--no-input`, it never waits for input. Exit codes: 0 report written,
1 `--fail-on` threshold met, 2 usage error, 3 incomplete coverage or operational failure.
An empty run exits 3, and exit 3 takes precedence over 1. A coding agent
with Remediation Skills reads `findings.json` and fixes every finding.

## Bundle comparison

`audit compare` ([Audit 15](../specifications/audit/15-bundle-comparison.md)) answers what a
dependency change proved, from two saved run folders and nothing else. It is a read command: it
runs no tool, opens no network connection, reads neither target and writes nothing, and it is
deterministic so that a planner, a reviewer and a verifier replay the same bytes.

- **Capture.** Opt-in `audit run --comparison-context` saves a declared lineage, baseline
  revision, roots, resolver, runtime and evidence origin beside what the audit observed and a
  before/after inventory of the regular inputs, digest-bound from `raw/run.json`. Without the flag
  the writer is unchanged.
- **Binding.** CLI glue (`loadSide`) validates each folder with the query validator and reads only
  digest-checked evidence; the filesystem-independent `compare.Bind` pairs projects by
  directory and ecosystem under a proven lineage. An unbound pair still compares, but a unit that
  is merely absent afterwards earns no clear.
- **Identity.** npm and pnpm copies match by non-fallback anchor plus peer and bundle context,
  then by a unique reciprocal declaring-edge lineage; Python and Composer compare at record
  precision. There is no nearest-version pairing and no count subtraction.
- **Claims.** An upgrade clears, for copies and records alike, only on a predicate evidenced on
  both sides or a frozen feed source whose fixture digest Audit observed; a removal clears only
  from a complete graph of a bound pair with no reappearance of the package under another parent.
  An advisory absent at an unchanged version is always inconclusive, and a lineage conflict
  earns no clear. Copy and record totals are never added, and advisory
  transitions are counted apart from distinct units.
- **Projection.** Objectives (`all`, `threshold`, `bounded`) project the computed delta through
  Audit 14 member reach; whole totals do not change. Output is a capped summary plus addressable
  detail rows with domain-tagged SHA-256 identities and published schemas.

The comparison reports what the compared folders show. It is not an approval of changed files,
and `audit run --fail-on` remains the whole-project gate.

`audit compare --format evidence|html` ([18B](../specifications/audit/18b-comparison-evidence.md))
is the comparison's evidence companion. `evidence.BuildComparison` reads the bound pair, the
delta, the rendered rows, both lock inventories and each side's run evidence through read-only
comparator accessors and named reason constants, and decides nothing: every count names its
basis, inconclusive rows map to the evidence that would resolve them, and per-advisory and
per-library tracking groups the comparator's rows with the weakest clear as its strength. Aliases
serve display and lookup only. `--parent` runs the comparator three times on freshly loaded
sides, and no field adds across those comparisons. The HTML page in `audit/internal/report`
renders the built struct and computes only its own order and list caps. Existing compare outputs
keep their bytes.

## Runtime lifecycle reporting

The ecosystem adapter described [above](#adapter-boundary) integrates an external
tool. Runtime declarations and dated schedules supply inputs to a separate lifecycle
calculation. This is the Audit example of [shared decisions and readers](../standards/code-structure.md#shared-decisions-and-readers).
The [Java review](../learnings/audit-java/shared-decisions.md) illustrates
why an unread declaration and a support status answer different questions. A minimum
compiler level and an exact deployed release have different meanings even if they
name the same line. The [mapping example](../learnings/audit-java/shared-decisions.md#one-mapping-with-two-callers)
shows how two consumers can keep that distinction while sharing the interpretation.

Runtime lifecycle ([Audit 19](../specifications/audit/19-runtime-lifecycle.md)) is derived once,
into `findings.runtimes`, from the inline `runtime_lifecycle` and `runtime_schedules` objects of
`raw/run.json`; [19F](../specifications/audit/19f-lifecycle-reporting.md) only renders it. The
report and `summary.md` reuse the first-screen pipeline: a block of at most four lines after the
run evidence block and a `Runtime lifecycle` section built in `audit/internal/report` from
`findings.runtimes`, the companion's runtime baseline and the manifest's
`lifecycle_replayed_by` and `candidate_assessed_at`. Below its block, `summary.md` lists up to
10 rows needing attention (`eol`, `ending` or `unknown`) in summary order, each with the
section's fields in short form, and points to the query for the rest; block and rows collapse to one line under the 60,000-byte cap. The digest states
every project's runtime baseline in its run conditions, and adds a lifecycle condition for every
project with runtime declarations and no runtime baseline, in both cases including a Composer or
pinned Python project whose copies were not computed. `audit query runtime` reads
the same rows through the query bundle reader and derives them again from `raw/run.json` first,
as `audit query validate` does; a saved object of an older lifecycle algorithm is accepted only
when `findings.runtimes` names the same algorithm. The report section and the query share
the model's assessment marker, declaration index and baseline lookup. No view computes a status,
and `evidence.json` and `audit compare` gain no field, so a lifecycle-only difference between two
folders clears and transitions nothing.

## Findings and graph correlation

Dependency findings are reported independently of route reachability. Later, imported package
symbols and source call paths may be correlated with a vulnerable API when advisory and library
facts support that mapping, using reachable, not proven reachable, and unknown states with their
evidence. Unknown or apparently unused code MUST NOT dismiss a known vulnerable installed
dependency, and Remediation Skills upgrade every vulnerable dependency whatever its reachability
(owner, 2026-12-01). A model may help interpret or prioritize, but advisory data and resolved versions
establish the match; a model's opinion MUST NOT override an advisory or claim a version is fixed.

`audit` retains functions explicitly named by OSV or NVD with package applicability and source
provenance, as specified by [02 D-10](../specifications/audit/02-enrichment.md#d-10--show-the-advisorys-mechanism-affected-functions-and-nvd-link).
Source-code inspection and call correlation belong to the downstream analysis. How
the app's use of a package is found, and remediation that replaces a dependency with built-in
features or in-app code, belong to the Remediation Skills specifications.

## Documentation

Every rule that decides what `audit` reports is explained to users in `docs/audit/rules.md` as what
`audit` does, what we recommend and why. `docs/audit/how-it-works.md` explains this design's
pipeline, tools, repository model and run folder for users. A change to this design updates both in
the same pull request.

## Milestones

| Milestone | Delivered by |
| --- | --- |
| SCA-1: one ecosystem, pinned output schema, normalized success and failure outputs | Specification 01 |
| SCA-2: bounded runner and dependency report with exact provenance, no automatic upgrades | Specification 01, extended by 02 to 04 and 06 |
| SCA-3: optional route and call-graph correlation with unknown reachability | Not planned for remediation: Remediation Skills upgrade every vulnerable dependency instead of assessing reachability (owner, 2026-12-01) |
