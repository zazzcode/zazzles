# Dependency Audit 08: remediation facts — Deliverable Specification

> **Superseded.** Retained from the `agent-03-2-pilot-round-fixes` branch so no decision is lost.
> The reviewed [08 plan](08-remediation-facts.md) and its contracts [08A](08a-run-record-and-totals.md),
> [08B](08b-installed-copies.md) and [08C](08c-candidate-evidence.md), merged into `stage` in PR #70,
> replace it. Consult this draft only for a decision those contracts do not carry.

**Worktree / branch:** assigned by the owner at launch (OQ-1). Proposed: the Audit worktree, one
branch per slice (`audit-08a-run-record`, `audit-08b-copies`, `audit-08c-candidates`), cut from the
fetched `origin/stage` tip once [04 PHP](04-php.md) has merged.
**Feature:** Dependency Audit (`audit/`)
**Milestone:** [Dependency Audit series](README.md), specification 08
**Deliverable:** a reproducible run record with defined count units; every installed copy of each
vulnerable package with its parents and controlling package; and, per copy, the computed
mechanism, candidate ledger and parent group, for npm and pnpm
**Project Owner:** zazzles owner
**Deliverable Owner:** zazzles owner
**Delivery topology:** three slices in order (A, B, C), one branch and one draft PR per slice
**Review artifact:** one draft PR per slice into `stage`, or into the preceding slice's branch
while that PR is open
**Approved review shape:** not yet approved; three PRs proposed (OQ-1)
**Decomposition rationale:** Slice A changes only what is recorded and counted. Slice B reads the
lockfile alone. Slice C adds registry metadata and the rules that judge a candidate. Each is
useful to the consumer without the next.
**Integration branch:** `stage`
**Merge policy:** PR review required — agents commit/push feature branches only
**Drafted:** 2026-12-05. Nothing in this specification is implemented.
**Shared run log:** `.zazz/ephemeral/dependency-audit-run-log.md` (sections `08A run record`,
`08B copies`, `08C candidates`)
**Execution tracking:** local run log only
**Implementation coordination:** Lead Agent; Sonnet contributors for scoped readers (§5)
**Companion skills for implementation:** `spec-driven`, `doc-check`

---

## 0. Capability

`audit` reports the facts a remediation plan is built from, so that no consumer has to work them
out again. For every vulnerable package it lists each installed copy, what depends on that copy
and with which range, and the package in a project manifest that controls it. For each copy it
states the mechanism that can clear it, the releases it examined to find the first one that does,
and the group of copies that one change clears. It also records the options and tool versions of
the run, so a later audit can be run the same way, and it defines what every total counts.

These facts are computed from the lockfile, the registry's published metadata and advisory data
only. They are the same on every run over the same inputs. Nothing about the application's code,
tests or the owner's preferences enters them; those stay with the Remediation Agent Framework.

---

## 1. Required Reading For The Implementor

### 1.a This Specification

Read this specification end to end first. An implementor of one slice reads §2, §3, D-1 to D-4,
the slice's decisions and criteria, and D-17.

### 1.b Feature / Milestone Context

- [Series index](README.md) — the shared rules for every Audit specification.

### 1.c Prior Specifications In This Delivery Effort

- [01 npm and pnpm](01-node.md) — invariants 2 to 7, the findings model, and
  [D-7](01-node.md#d-7--fix-target-and-change-size-only-when-exact) for change size.
- [02 advisory enrichment, D-12](02-enrichment.md#d-12--opt-in-npm-package-freshness-and-nodejs-support)
  — the registry request boundary, eligibility checks and metadata cache this specification
  extends, and `ordering` and `rank`.
- Consumers (not yet merged to `stage`; no PR yet):
  [Remediation Skills 03-1, D-2](../agent/03-1-parent-upgrades-and-closeout.md#d-2--parent-groups-and-investigations),
  whose triage and investigations D-17 replaces, and
  [03-2, D-2](../agent/03-2-pilot-round-fixes.md#d-2--the-starting-audit-is-the-first-step-of-a-run),
  which asks for the options to be recorded in `findings.json`.

### 1.d Standards

The same as [01 §1.d](01-node.md#1d-standards).

### 1.e Existing Code References

- `audit/internal/model/findings.go` — `Library`, `Path`, `Fix`, `Counts`. `SetPaths` sorts name
  chains by length, removes duplicates, sets `path_count` to the number of distinct
  workspace-and-name chains and keeps five. `path_count` therefore counts displayed chains, not
  installed locations. `Count` counts distinct advisories by the tool's severity; `CountByBand`
  counts them by display band.
- `audit/internal/parse/npm/lockfile.go` — `findPaths` walks `packages` breadth-first from each
  workspace member and keeps one route per location per direct dependency. `packageEntry` reads
  `version`, `dev`, `link`, `resolved` and the four dependency maps; it does not read `inBundle`,
  `bundleDependencies`, `optional`, `devOptional`, `peer` or `engines`. A version 1 lockfile has no
  `packages` map and yields no locations.
- `audit/internal/parse/npm/range.go` (`MatchRange`) and `audit/internal/model/version.go`
  (`VersionChange`, `CompareVersions`) — range and change-size evaluation to reuse.
- `audit/internal/parse/pnpm/pnpm.go` — pnpm paths come from the audit report's path strings, not
  from the lockfile. `inventory.go` reads `importers` and `snapshots` for package freshness only.
- `audit/internal/freshness/registry.go` and `registry_config.go` — one request per package name to
  the public npm registry, eligibility by tarball provenance, and `package-metadata.json`, which
  keeps only publication time and deprecation per release.
- `audit/internal/report/html.go` (`summarize`, `projectCounts`) and `summary.go` — the report
  totals: the sum over projects of band counts when advisory detail is on, else of `counts`.
- `audit/cli/manifest.go` — `raw/run.json` records `mode`, `scope`, `ecosystem_filter`,
  `package_freshness` and `advisory_details`. Neither file records `--sources`, `--max-age`,
  `--package-freshness-include` or `--timeout`.

### 1.f Project Orientation

As [01 §1.f](01-node.md#1f-project-orientation).

---

## 2. Invariants

### INVARIANT 1 — Facts are a function of recorded inputs

Every value this specification adds is computed from the lockfile bytes, the manifests read with
it, the advisory evidence and a recorded registry metadata snapshot. The same inputs give
byte-identical output, on any machine and in raw replay. No decision model is called (D-1).

### INVARIANT 2 — Nothing is installed, resolved or executed

`audit` runs no package-manager command beyond those of [01 INVARIANT 1](01-node.md#invariant-1--tool-execution-and-target-writes-are-bounded).
It does not run a resolver, install a package or run a script. A published artifact, when
inspection is requested (D-13), is read as bytes in memory and is never unpacked to disk or run.

### INVARIANT 3 — No claim about the application

`audit` states what the lockfile and registry show. It never states that a change is compatible
with the application, that tests exist or pass, how the application uses a package, or which
changes belong in one pull request.

### INVARIANT 4 — Unknown is a result

A missing metadata record, a range `audit` cannot read, a private registry, a lockfile format
without locations and a limit reached each give `unknown` with a reason code. Nothing is guessed,
and `unknown` is never shown as `none-available`.

### INVARIANT 5 — Absent means not computed

Every addition is optional and additive to `zazzles.audit/v1`. A consumer MUST read an absent
field or companion file as "not computed" and never as "nothing to report".

### INVARIANTs 6 to 11

Invariants 2 to 7 of [01 §2](01-node.md#2-invariants) apply unchanged.

---

## 3. Scope

### Approved Review Shape

Three PRs, one per slice, pending OQ-1. Stop for owner sign-off if a different shape is needed.

### Strict Scope Constraint

Code changes live under `audit/`. Documentation changes are limited to the files below. No module
is added.

### In Scope

| Path | New / Modified | Slice | Reason |
| --- | --- | --- | --- |
| `audit/internal/model/` (`run.go`, `totals.go`, `findings.go`) | New / Modified | A | The `run` and `totals` objects (D-5, D-6) |
| `audit/cli/` (`main.go`, `run.go`, `ingest.go`, `enrich.go`, `manifest.go`, `output.go`) | Modified | A, B, C | Record effective options; `--remediation-facts`, `--inspect-artifacts`; write and replay the companion file |
| `audit/internal/facts/` (`model.go`, `graph.go`, `copies.go`, tests) | New | B | Ecosystem-neutral copy, dependent and controlling-package model (D-8 to D-10) |
| `audit/internal/parse/npm/`, `audit/internal/parse/pnpm/` | Modified | B | Each implements the `facts.Graph` reader for its lockfile |
| `audit/internal/facts/` (`mechanism.go`, `ledger.go`, `groups.go`, tests) | New | C | Mechanism, candidate ledger and parent groups (D-11 to D-15) |
| `audit/internal/freshness/` (`registry.go`, `artifact.go`) | Modified / New | C | Keep dependency, bundle, engine and peer fields per release; opt-in artifact listing |
| `audit/internal/report/` | Modified | A, C | Totals with stated units; the **Remediation facts** view |
| `audit/testdata/facts/`, `audit/testdata/golden/` | New / Modified | A, B, C | §7 fixtures; goldens gain `run` and `totals` |
| `docs/audit/findings-schema.md`, `docs/audit/rules.md`, `docs/audit/how-it-works.md`, `docs/audit/README.md` | Modified | A, B, C | New fields, count units, the rules in the [01 D-13](01-node.md#d-13--the-rules-are-documented-for-users-what-is-recommended-and-why) form |
| `.zazz/architecture/sca-design.md` | Modified | C | The extended registry boundary and artifact inspection |
| `.zazz/specifications/audit/08-remediation-facts.md`, `.zazz/specifications/audit/README.md`, `.zazz/specifications/spec-index.md`, `.zazz/project/implementation-plan.md` | Modified | A, B, C | Contract, change log and state |

### Out Of Scope

- Predicting the lockfile a change produces. Running the package manager's resolver is the
  remediation agent's preview step (OQ-3).
- Application usage of a package, reachability, test readiness and behavior checks.
- Pull-request grouping, batching and ordering beyond severity and `rank`.
- Any statement that a candidate is compatible with the application.
- A decision model anywhere in `audit`, including extraction of breaking changes from release
  notes, which may be proposed later as a separate, optional enrichment (D-1).
- Python and Composer implementations of the facts model (D-16 says how they would map).
- Yarn and Bun, which wait for their own specification.
- Changing `paths`, `path_count`, `fix`, `rank` or `projects[].counts`.

---

## 4. Decisions

### Cross-cutting

#### D-1 — Facts in code, judgment with the agent; no decision model

**Decision.** Anything computable from the lockfile, the registry and advisory data is computed
in `audit`, by tested code, cached and identical on every run. Anything that depends on the
application's code, tests or the owner's preferences stays with the remediation agent. `audit`
calls no decision model for these facts.
**Why.** Owner decision, 2026-12-05. A measured remediation run on one application (npm, about
1,480 lock entries, 138 vulnerable records) spent about 25 minutes re-deriving such facts before
its first plan: it wrote its own lockfile walker because records list at most five chains, it used
six agents to walk registry metadata for the first parent release that clears each pinned or
bundled copy, and it could not reproduce the audit's options. Code gives the same answer each
time, needs no provider key and returns structured data that a test can check.

#### D-2 — A companion file holds the complete facts

**Decision.** Copies, ledgers and groups are written to `remediation.json` in the output folder,
schema `zazzles.audit.remediation/v1`. `findings.json` gains a top-level `remediation` object
with the file's `path`, `sha256`, `schema`, `status` (`computed`, `partial`, `not_requested`),
the per-part states of D-4 and the counts of copies and groups. Each library record gains only
`copies` (the number of affected installed copies), `mechanisms` (the distinct mechanisms of its
copies) and `groups` (the group IDs that cover it). The companion file is uncapped.
**Why.** `findings.json` is read whole by people, reports and agents, and a consumer that needs
one record should not pay for every copy of every package. A separate file keeps older readers
untouched, lets the complete data be as large as the lockfile requires, and the digest binds the
two. **Rejected:** raising the five-path cap in place, because `paths` are name chains for display
and cannot carry locations, ranges or bundles.

#### D-3 — When each part is computed

**Decision.** Slice A fields are written on every run. Slice B copies are computed on every run
for npm and pnpm, since they need only the lockfile. Slice C runs with `--remediation-facts` on
`run`, external-file `ingest` and `enrich`. It uses registry metadata under the eligibility
checks, request limits and cache of [02 D-12](02-enrichment.md#d-12--opt-in-npm-package-freshness-and-nodejs-support),
for the names D-12 needs and no others. With `--offline` it uses the cache only. Raw replay
restores all three from saved evidence with no network.
**Why.** Registry requests disclose package names and stay an explicit choice, as package
freshness is. Local facts cost nothing to give every user.

#### D-4 — Part states

**Decision.** `remediation.parts` holds `copies`, `mechanisms`, `ledgers` and `groups`, each
`computed`, `partial` (some entries `unknown`; `reasons` lists the codes with counts),
`not_requested` or `unsupported` (the ecosystem or lockfile format has no implementation).
**Why.** A consumer must know whether to trust the absence of an entry (INVARIANT 5).

### Slice A — run record and counts

#### D-5 — The run record

**Decision.** `findings.json` and `raw/run.json` gain a `run` object:

| Field | Meaning |
| --- | --- |
| `command` | `run`, `ingest` or `enrich` |
| `options` | Every effective option after defaults: `scope`, `ecosystems`, `fail_on`, `sources`, `offline`, `max_age`, `package_freshness`, `package_freshness_include`, `remediation_facts`, `inspect_artifacts`, `timeout`, `no_input` |
| `args` | The option arguments that reproduce `options`, in a fixed order, without `--target`, `--out` or `--replace` |
| `build` | `audit_version` plus the build's VCS revision and modified flag when the binary carries them |
| `tools` | For each tool run: `name`, `version`, and the `runtime` name and version it reported or that the tool check observed (Node.js for npm and pnpm) |
| `metadata_as_of` | The oldest and newest fetch times of the registry metadata used |

Paths, environment values and credentials are never recorded. `enrich` appends its own record
under `run.steps` and leaves the original untouched.
**Why.** A consumer comparing two audits must run the second as the first was run. In the
measured run the options behind the supplied report could not be recovered.

#### D-6 — Every total names its unit

**Decision.** `projects[].counts` keeps its meaning: distinct advisories in that project by the
audit tool's severity label, keyed by the registry number or else the first identifier, and
`libraries` as the number of package-version records. A top-level `totals` object adds:

| Field | Unit |
| --- | --- |
| `records`, `records_prod`, `records_dev` | Package-version records, across projects |
| `copies` | Affected installed copies (D-8), when computed |
| `advisories` | Distinct advisories across the whole repository, by band, with `band_source` (`ordering` when advisory detail is on, else `tool`) |
| `advisories_by_tool_severity` | The same advisories by the tool's label |
| `occurrences` | Record-and-advisory pairs, by band |
| `project_advisory_sum` | The sum of per-project distinct advisories, by band; it exceeds `advisories` when projects share one |

`report.html` and `summary.md` print each total with its unit ("12 distinct advisories", "31
occurrences in 19 package versions") and take every printed total from `totals`.
**Why.** The measured run found three severity totals that disagreed: the summary's, which sums
bands per project; `projects[].counts`, which uses the tool's label; and occurrence counts the
consumer computed itself. All three are correct for their unit and none said which it was.

### Slice B — every installed copy

#### D-7 — An ecosystem-neutral model

**Decision.** `audit/internal/facts` defines the model and imports no ecosystem package. A lockfile
reader implements `facts.Graph`: the manifests, the copies, and the dependency edges between them.
The terms are:

| Term | Definition |
| --- | --- |
| Copy | One installed instance of a package version at one lockfile location |
| Dependent edge | A copy or manifest that declares a dependency resolved to this copy, with the declared range and class (`prod`, `dev`, `optional`, `peer`) |
| Controlling package | The first package on a chain from a manifest to the copy, the one the manifest itself declares |
| Package to change | The package whose version must change to clear a copy |
| Candidate | One published release of the package to change, judged against the copy |
| Group | The copies one change to one package clears |

**Why.** npm and pnpm differ in layout, not in these ideas. A neutral model lets a later ecosystem
add a reader and reuse the rules and tests.

#### D-8 — What a copy record holds

**Decision.** `remediation.json` has one `packages[]` entry per vulnerable package name in a
project, with `copies[]` for every installed copy of that name, affected or not. Each copy has:

- `location` (the lockfile key), `version`, `state` (`affected`, `clear`, or `unknown` when the
  advisory range cannot be read), and `record` (the library record `name@version` when affected);
- `scope` (`prod`, `dev`), with `optional` and `peer` flags as the lockfile marks them;
- `bundled` and, when true, `bundle_owner` (the owning copy's location, name and version);
- `dependents[]`: every dependent edge, each with the dependent's `location`, `name`, `version`,
  the declared `range`, `class`, and `pin` (`true` when the range admits exactly one version);
- `controlling[]`: one entry per controlling package that reaches the copy, each with `name`,
  `manifest` (the target-relative file), `workspace`, `class`, `declared_range`,
  `installed_version`, and `chain`, the shortest chain of locations from that package to the copy,
  ties broken by name order;
- `override`, when a manifest or workspace override selected this copy: `selector`, `value`, `file`.

`dependents` is complete, so any other chain can be derived from the edges; chains are not
enumerated beyond one per controlling package.
**Why.** A fixed copy beside an affected one, a bundle and an exact pin are each visible only at
the level of a location. Complete edges are linear in the size of the lockfile; all chains are
not, and one shortest chain per controlling package is what a plan cites.

#### D-9 — npm

**Decision.** The npm reader uses the `packages` map of lockfile versions 2 and 3: the key is the
location; `inBundle` marks a bundled copy, and its owner is the nearest enclosing location whose
entry lists the name in `bundleDependencies`; `dev`, `optional`, `devOptional` and `peer` give
scope and flags; `overrides` come from the root `package.json`. A version 1 lockfile gives
`copies: unsupported` with reason `lockfile_v1`.
**Why.** These fields exist in the lockfile and are not read today (§1.e).

#### D-10 — pnpm

**Decision.** The pnpm reader uses `importers` (one manifest per workspace member), `packages`
and `snapshots`. The location is the snapshot key, so two peer-resolution variants of one version
are two copies, each with a `variant` holding the peer suffix. pnpm has no nested install
locations; whether its lockfile marks bundled children is confirmed in phase 1, and until then
`bundled` is `unknown` for pnpm. Overrides are read from the lockfile's `overrides` map, and
`file` names the manifest or workspace file that declares them.
**Why.** pnpm's audit report gives path strings only. The lockfile holds the edges, the importers
and the overrides that decide a copy.

### Slice C — mechanism, candidates and groups

#### D-11 — Mechanism per copy

**Decision.** A *clearing version* of a package is a published, non-prerelease version outside
every affected range of the advisories on the copy's record. Each dependent edge of an affected
copy gets the first mechanism in this table whose definition it meets. The copy takes the most
demanding mechanism among its edges, in the order `range-refresh`, `parent-bump`,
`intermediate-refresh`, `bundled-parent`, `parent-major`, `none-available`, and is `unknown` if
any edge is `unknown`; each edge keeps its own value in `dependents[]`:

| Mechanism | Definition | Package to change |
| --- | --- | --- |
| `bundled-parent` | The copy is bundled. Only a release of the bundle owner clears it | The bundle owner |
| `range-refresh` | The edge's declared range admits a clearing version | The copy's own package |
| `parent-bump` | The range admits none, and a release of the immediate dependent does (its range for the package admits a clearing version, or it drops the dependency). That release is admitted by the dependent's own dependents, or, for a controlling package, is a patch or minor change from the installed version | The immediate dependent |
| `intermediate-refresh` | No release of the immediate dependent qualifies, and a release of an ancestor between it and the controlling package, admitted by the range its own dependent declares, clears the copy by the chain rule below | That ancestor |
| `parent-major` | Only a release of the controlling package that is a major change, or a minor change in a `0.x` version, clears it | The controlling package |
| `none-available` | Every published release was examined and none clears it | none |
| `unknown` | A needed fact is missing; `reason` gives the code | none |

*Chain rule.* A release of an ancestor clears a copy when, walking the chain's names downward and
taking at each step the highest published version the step above admits, the walk ends at a
clearing version or the dependency is no longer declared. The result records
`evaluation: highest-admitted`. A vulnerable direct dependency is its own controlling package:
`range-refresh` when the manifest range admits a clearing version, `parent-bump` for a patch or
minor outside it, `parent-major` otherwise. A copy selected by an override is `range-refresh` when
the override's value admits a clearing version and otherwise `unknown` with reason
`override_excludes_fix`.
**Why.** The mechanism decides the kind of change, and each definition here can be checked against
a lockfile and a metadata file. Changing an override is an owner's choice, so `audit` reports it
and does not select it.

#### D-12 — The candidate ledger

**Decision.** For each group (D-14) the ledger lists the published, non-prerelease releases of
the package to change above the installed version, ascending, and stops at the first that clears.
Each entry has `version`, `result` (`clears`, `rejected`, `unknown`), a `reason` code and its
`detail`:

| Reason | Detail |
| --- | --- |
| `still_pins` | The package and the exact version still declared |
| `range_excludes` | The package, the declared range and the lowest clearing version it excludes |
| `below_fixed` | The release is itself inside an affected range |
| `chain_still_resolves` | The chain step and the affected version it still reaches |
| `bundle_contains` | The bundled child and version, with `evidence: artifact` |
| `bundle_unverified` | The declared range, with `evidence: metadata` (D-13) |
| `metadata_missing` | The package whose record is absent |

The ledger ends with `lowest_clearing` (the first clearing release, or absent), `examined`,
`truncated` when the limit of 500 releases was reached, and for the lowest clearing release:
`change` (the size from the installed version, `patch`, `minor`, `major`, with a `0.x` minor
counted as `major`), `manifest_edit` (whether the controlling manifest's range must change),
`engines` and `peer_dependencies` as that release publishes them. `resolver_would_select` is the
highest published, non-deprecated version admitted by every dependent range of a `range-refresh`
copy at `metadata_as_of`, with `basis: highest-in-range`. It is `unknown` when an override
applies, the ranges have no common version, a source is not the public registry, or the mechanism
is not `range-refresh`.
**Why.** The consumer needs the lowest release that works and why each earlier one does not. The
measured run found that the package manager's update often lands above the lowest clearing
version, so both are shown; what the resolver would actually write is not predicted (INVARIANT 2).

#### D-13 — Bundles need artifact evidence, and inspection is opt-in

**Decision.** Registry metadata names a release's `bundleDependencies` and declared ranges but
not the versions inside its published archive. From metadata alone a bundle candidate is never
`clears`: it is `unknown` with reason `bundle_unverified`. With `--inspect-artifacts`, which
requires `--remediation-facts`, `audit` downloads the candidate's archive from the URL in the
public registry's metadata, verifies the published integrity hash, reads the archive's entries in
memory within size and entry limits, and takes the name and version from each bundled child's
`package.json`. Nothing is written to disk except the result, cached by integrity hash in
`package-artifacts.json`. At most 50 archives are inspected per run, in ledger order; beyond that
the candidates stay `unknown` with reason `inspection_limit`.
**Why.** A release can change its declared range and still ship the old child, so metadata cannot
prove a bundle is fixed. Downloading archives is a larger disclosure and cost than metadata, so it
is a separate choice, and an archive is data, never code to run.

#### D-14 — Parent groups

**Decision.** A group is the set of affected copies in one project cleared by the same change:
the same package to change, at the same installed location, with the same mechanism. Each group
has `id`, `rg-` followed by the first ten hexadecimal digits of the SHA-256 of the project
directory, ecosystem, package to change, its location and the mechanism; `change` (package, from,
`lowest_clearing`, `change`, `manifest_edit`); `mechanism`; `worst_severity` (the highest band
among covered advisories); `scopes`; `covers[]` (each record with the copy locations covered);
`not_covered[]` (for each covered record, its other affected copies, each with the group that
does cover it or its mechanism); and `rank` (by `worst_severity`, then the lowest library `rank`
covered, then `id`). The ID does not include the target version, so it is the same across runs
while the lockfile is unchanged.
**Why.** One parent change often clears several records, and a record is often cleared only in
part. Both must be stated, or a consumer counts a record fixed while a nested copy remains.

#### D-15 — Rendering

**Decision.** With Slice C computed, `report.html` and `summary.md` gain a **Remediation facts**
view: groups in `rank` order, each with the change (package, from, to, size, whether a manifest
edit is needed), the mechanism, what it clears (records and copy counts), what remains uncovered,
and the count of `unknown` copies with their reason codes. The fixed line "Facts from the lockfile
and registry as of DATE; not a tested change" heads the view. Without Slice C the view states
which parts were not computed.
**Why.** An owner reading the report should see the same groups the agent plans from.

### Other ecosystems and the consumer

#### D-16 — How Python and Composer would map

**Decision.** Not implemented here. Composer: `composer.lock` lists one copy per package with its
`require` map, so copies, dependents and controlling packages can be read; there is no nesting
and no known bundle marker; Packagist metadata is not fetched by `audit` today, so ledgers would
need a new source. Python: a requirements file has no edges, so dependents and controlling
packages are `unknown`; the lockfiles that hold edges are TOML, which the series does not parse.
Their parts report `unsupported`.
**Why.** The model must not assume npm's layout, and stating what is unknown is better than a
guess.

#### D-17 — Consumer contract

**Decision.** The Remediation Agent Framework reads these fields in place of its own work:

| Agent work replaced | Field |
| --- | --- |
| Recovering the audit's options | `run.options`, `run.args`, `run.tools` |
| Walking the lockfile for locations, scopes, bundles and pins | `packages[].copies[]` with `dependents`, `bundled`, `bundle_owner` |
| Finding a fixed copy beside an affected one | copies with `state: clear` |
| Finding the application-declared package | `controlling[]` |
| Triage by mechanism | `mechanism` per copy |
| Investigating parent releases | the group's ledger and `lowest_clearing` |
| Forming parent groups | `groups[]` with `covers` and `not_covered` |

The agent verifies and does not rediscover: it spot-checks one copy per group against the lockfile
and one ledger entry per group against the registry, and investigates only entries that are
`unknown`. It still previews the real lockfile change, judges compatibility, chooses among
candidates and orders work. When `remediation` is absent or a part is `not_requested` or
`unsupported`, it falls back to its own triage.
**Why.** The split in D-1 only saves time if the consumer trusts the facts and checks them cheaply.

---

## 5. Agent Implementation Rules

As [01 §5](01-node.md#5-agent-implementation-rules), with these changes:

- Work in the worktree and branch the owner assigns (OQ-1). Verify scope against §3 with
  `git diff <review-base>...HEAD --name-only`.
- Slices are implemented in order.
- Contributor Agents: once `facts/model.go` and `graph.go` exist, Sonnet agents may each write one
  lockfile reader with its tests. The Lead Agent owns the model, mechanism, ledger, groups, CLI,
  report and goldens.
- `facts/` holds no package name and no ecosystem-specific rule.
- Additional halt conditions:
  7. The audit's output for the shared fixture (§7) differs from the planning fixture's answer
     key in more than vocabulary. Record both answers and ask the owner which is right.
  8. pnpm's lockfile does not carry a fact D-10 expects. Record what it carries and mark the part
     `unknown`.

---

## 6. Acceptance Criteria

Every test runs with no network. Registry metadata and archives come from files through a stub
transport.

### Slice A

- **AC-A1 — Options recorded.** A run with `--scope prod --ecosystems npm --sources osv,kev
  --max-age 1h --package-freshness --offline` writes `run.options` with those values and the
  defaults of every other option, and `run.args` that, passed to `audit run` with the same target,
  produce equal `run.options`. No path or environment value appears. Verified by `TestRunRecord`.
- **AC-A2 — Tools and build.** With fake tools on `PATH`, `run.tools` lists each tool run with its
  version and observed runtime version; an `enrich` step is appended under `run.steps`. Raw replay
  restores `run` unchanged. Verified by `TestRunRecordTools` and `TestReplayRunRecord`.
- **AC-A3 — Count units.** For a two-project fixture that shares one advisory, with one advisory
  on two records and one whose tool label and band differ, `totals.advisories`,
  `advisories_by_tool_severity`, `occurrences`, `project_advisory_sum` and `records` equal the
  hand-counted values in the fixture's note, and `projects[].counts` is unchanged. Verified by
  `TestTotalsUnits`.
- **AC-A4 — Totals agree.** Every number in the summary's findings line and the report's headline
  equals a `totals` field and is printed with its unit. Verified by `TestReportTotalsMatch`.
- **AC-A5 — Older files.** A findings file with no `run`, `totals` or `remediation` loads, reports
  and replays, and the report says these were not recorded. Verified by `TestOlderFindingsLoad`.

### Slice B

- **AC-B1 — Every copy.** For the shared fixture, each vulnerable name lists every installed copy:
  the nested affected copy and the hoisted `clear` copy of one package appear together, each with
  its location, version and state. Verified by `TestCopiesShared`.
- **AC-B2 — Uncapped.** For a fixture record with 18 installed locations, `copies[]` has 18
  entries while the library record's `paths` still has five. Verified by `TestCopiesUncapped`.
- **AC-B3 — Dependents and pins.** Each copy lists every dependent edge with its range and class;
  an exact range sets `pin`; a hoisted copy with three dependents lists three. Verified by
  `TestDependents`.
- **AC-B4 — Bundles and scope.** A copy with `inBundle` is `bundled` with the correct
  `bundle_owner`; `dev`, `optional` and `peer` flags match the lockfile. Verified by
  `TestBundleAndScope`.
- **AC-B5 — Controlling package.** Each copy lists one entry per controlling package with the
  manifest, class, declared range, installed version and the shortest chain; a copy reached from
  two workspace manifests lists both. Verified by `TestControlling`.
- **AC-B6 — pnpm.** For the pnpm fixture (two importers, one override, one package with two peer
  variants), copies are keyed by snapshot, the variants are two copies, each importer appears as a
  manifest, and the overridden copy carries `override`. Verified by `TestCopiesPnpm`.
- **AC-B7 — Unsupported and neutral.** A version 1 npm lockfile gives `copies: unsupported` with
  reason `lockfile_v1`. `audit/internal/facts` imports no `parse` package. Verified by
  `TestCopiesUnsupported` and `TestFactsIsNeutral`.
- **AC-B8 — Companion file.** `findings.json` carries the path and digest of `remediation.json`;
  replay rejects a changed file; each library record's `copies` equals its affected copy count.
  Verified by `TestRemediationFile`.

### Slice C

- **AC-C1 — Shared fixture.** For the shared fixture's lockfile and metadata, the audit's
  mechanisms, controlling packages, bundle owners, ledger entries (version and result, in order),
  lowest clearing releases and group membership equal the planning fixture's answer key under the
  vocabulary map of §7. Verified by `TestFactsMatchPlanningFixture`.
- **AC-C2 — Each mechanism.** Table-driven fixtures give one copy for each of the seven
  mechanisms, including `intermediate-refresh` by the chain rule, a vulnerable direct dependency,
  a copy whose two edges differ, and `unknown` for a missing metadata record and for an unreadable
  range. Verified by `TestMechanisms`.
- **AC-C3 — Ledger.** Entries ascend, stop at the first clearing release, and carry the D-12
  reason and detail; with no clearing release the mechanism is `none-available`; past 500 releases
  the ledger is `truncated` and the mechanism `unknown`. `change` counts a `0.x` minor as `major`.
  `engines` and `peer_dependencies` equal the metadata's. Verified by `TestLedger`.
- **AC-C4 — Lowest and resolver.** For a `range-refresh` copy whose range admits three clearing
  versions, `lowest_clearing` is the lowest and `resolver_would_select` the highest non-deprecated
  one; with an override, disjoint ranges or a non-registry source it is `unknown`. Verified by
  `TestResolverWouldSelect`.
- **AC-C5 — Bundle evidence.** Without `--inspect-artifacts`, a bundle candidate is `unknown`,
  `bundle_unverified`. With it, an archive served by the stub that still holds the old child is
  `rejected`, `bundle_contains`; the next is `clears`. A wrong integrity hash, an oversized archive
  and an entry path outside the package are each `unknown`, and no file other than the cache is
  written. A second run reads the cache and requests no archive. Verified by `TestArtifactEvidence`.
- **AC-C6 — Groups.** One change that clears two records forms one group naming both; a record
  with a covered and an uncovered copy lists the latter under `not_covered`; IDs are equal across
  two runs and differ when the package to change differs; `rank` follows D-14. Verified by
  `TestGroups`.
- **AC-C7 — Deterministic and offline.** Two runs over the same inputs give byte-identical
  `remediation.json`. With `--offline` and a full cache the result equals the online one; with an
  empty cache every ledger is `unknown`, `metadata_missing`. A counting transport sees no request
  outside the names D-12 needs. Verified by `TestFactsDeterministic` and `TestFactsOffline`.
- **AC-C8 — Size and time.** For a generated npm lockfile of 1,500 entries with 140 vulnerable
  records and cached metadata, Slice B and C together finish within 10 seconds in the test,
  `findings.json` grows by no more than 300 bytes per record plus 4 KiB, and `remediation.json` is
  under 4 MiB (OQ-5). Verified by `TestFactsBounds`.
- **AC-C9 — View.** The report and summary list groups in rank order with the D-15 content and
  fixed line; advisory totals, `--fail-on` and the exit code equal those of a run without
  `--remediation-facts`. Verified by `TestReportRemediationFacts`.

### All slices

- **AC-X1 — Clean and in scope.** As 01 AC13 and AC14.
- **AC-X2 — Documented.** `docs/audit/findings-schema.md` documents every field of D-2, D-5, D-6,
  D-8, D-12 and D-14 and the companion schema; `docs/audit/rules.md` has the count units and the
  mechanism definitions in the three-heading form. Verified by the new rows of
  `TestRulesDocumented` and the verifier's read.

---

## 7. Test Strategy

- **Shared fixture.** `agent/testdata/fixtures/npm-parent-chains/` is a hand-authored planning
  fixture with fictional packages: a fixed hoisted copy beside an affected nested copy, a parent's
  exact pin broadened by a later release, a bundle that keeps the old child after its metadata
  changed, one parent major that clears two records, an advisory with null aliases and a record
  with no fix target. Its `package.json`, `package-lock.json` and `registry/*.json` are copied
  under `audit/testdata/facts/npm-parent-chains/`, because `audit/` takes nothing from `agent/` at
  build time. `TestFactsMatchPlanningFixture` reads both folders, fails if the copied inputs
  differ, and compares the audit's output with the planning fixture's `expected.json`.
- **Vocabulary map.** The answer key's `transitive-refresh` is `range-refresh` and its
  `bundled-parent-refresh` is `bundled-parent`. Its `tier`, `disposition_if_only_tier1_executed`
  and run verdict are agent judgments and are not compared. Reason text is not compared; reason
  codes are.
- **Registry stub.** Tests install a transport that serves `registry/<name>.json` as the package's
  metadata. The fixture's `bundled` key, which is not a registry field, is the artifact stand-in:
  the stub builds a small archive in memory from it for `--inspect-artifacts` tests.
- **Further hand-written fixtures** under `audit/testdata/facts/`: one per mechanism not in the
  shared fixture, the 18-location record, the two-project totals case, and a pnpm workspace with
  two importers, an override and a peer variant.
- **Generated input** for AC-C8 is built in the test from a seed, not committed.
- One table-driven test per rule boundary. Range parsing is already tested in `parse/npm` and is
  not repeated.

---

## 8. TDD Entry Point + Prescriptive Execution Sequence

### TDD Entry Point

```go
func TestCopiesShared(t *testing.T) {
	// A fixed hoisted copy and an affected nested copy must both be listed.
	graph := readGraph(t, "facts/npm-parent-chains")
	copies := facts.Copies(graph, "fx-leaf")
	if len(copies) != 2 || copies[0].State == copies[1].State {
		t.Fatalf("copies = %+v; want one affected and one clear", copies)
	}
}
```

### Prescriptive Execution Sequence

**Slice A.** Phase 1: list every option of `run`, `ingest` and `enrich` and how the runtime
version is observed without a new probe. Phase 2: `run` object and replay (`TestRunRecord`,
`TestRunRecordTools`). Phase 3: `totals`, report and summary (`TestTotalsUnits`,
`TestReportTotalsMatch`, `TestOlderFindingsLoad`), goldens and user pages.

**Slice B.** Phase 1: copy the shared fixture; confirm what pnpm's lockfile carries (halt
condition 8). Phase 2: `facts` model and `Graph`. Phase 3: npm reader (AC-B1 to AC-B5). Phase 4:
pnpm reader (AC-B6). Phase 5: companion file, replay and user pages.

**Slice C.** Phase 1: extend the metadata cache and stub. Phase 2: mechanism (`TestMechanisms`).
Phase 3: ledger and resolver field. Phase 4: artifact evidence. Phase 5: groups, the shared
fixture comparison (halt condition 7), bounds, view and user pages.

### Skeleton: `audit/internal/facts/graph.go`

```go
// Graph is one project's installed packages as a lockfile records them.
type Graph interface {
	Manifests() []Manifest
	Copies(name string) []Copy
	Dependents(location string) []Edge
}
```

---

## 9. Definition Of Done

As [01 §9](01-node.md#9-definition-of-done), per slice: the slice's criteria, AC-X1 and AC-X2
pass, and the run log records the shared-fixture comparison.

---

## 10. Open Questions

- **OQ-1 — Worktree and review shape.** **Recommended:** three PRs from the Audit worktree, cut
  from `stage` after 04 merges; Slice A may go first on its own, since the framework already asks
  for it.
- **OQ-2 — One vocabulary.** The planning fixture and the framework use `transitive-refresh` and
  `bundled-parent-refresh`. **Recommended:** the framework adopts this specification's seven
  names when it starts reading these fields, and the map in §7 is then removed.
- **OQ-3 — A resolver preview mode.** Should `audit` offer `--resolve-preview`, running the
  package manager's resolver in a disposable copy to predict the lockfile change?
  **Recommended:** no. It would run the package manager on changed inputs, which INVARIANT 2
  forbids, and it is the agent's preview step. If wanted later, give it its own specification.
- **OQ-4 — Default for Slice C.** **Recommended:** opt-in with `--remediation-facts`, as package
  freshness is, because it sends package names to the registry. The framework's starting audit
  command turns it on.
- **OQ-5 — Bounds.** The 10 seconds, 300 bytes per record, 4 MiB, 500 releases per ledger and 50
  archives per run are estimates. **Recommended:** keep them as first limits, measure on the
  repository's samples in Slice C phase 5, and change the numbers here before review if the
  measurement disagrees.
- **OQ-6 — Unaffected copies.** D-8 lists every copy of a vulnerable name. **Recommended:** keep
  that, and do not list copies of packages with no advisory, which package freshness already
  inventories.
- **OQ-7 — Runtime version.** Recording the Node.js version may need a version probe the tool
  check does not run today. **Recommended:** record it only where an existing probe reports it,
  and leave `runtime` absent otherwise.
- **OQ-8 — Advisory ranges `audit` cannot read.** **Recommended:** `state: unknown` for the copy
  and `unknown` for its mechanism, never a fallback to the fix target alone.

---

## 11. Run Log Protocol

As [01 §11](01-node.md#11-run-log-protocol), sections `08A run record`, `08B copies` and
`08C candidates`.

---

## 12. Agent Implementation Prompt

```text
Implement one slice of Dependency Audit 08 in the worktree and branch the owner assigned.
Verify pwd, git branch --show-current, git worktree list, and git status --short --branch per
AGENTS.md. Read .zazz/specifications/audit/README.md, 08-remediation-facts.md, and the
sections of 01-node.md and 02-enrichment.md that it links.
Slice: <A | B | C>. Run log: .zazz/ephemeral/dependency-audit-run-log.md, the slice's section.
Companion skills: spec-driven, doc-check.

Follow the slice's phases in §8. Compute every fact from the lockfile, manifests, advisory
evidence and the recorded metadata snapshot. Call no decision model. Run no package-manager
command beyond those audit already runs, install nothing, and never unpack or run a published
archive. Keep audit/internal/facts free of ecosystem rules and package names. Make no network
request in tests; serve metadata and archives from fixture files through a stub transport.

Report a missing fact as unknown with its reason code, never as none-available. Leave paths,
path_count, fix, rank and projects[].counts as they are.

Run every AC of the slice, AC-X1 and AC-X2, then finish with the DoD. Ask an independent
verifier:

"Verify Dependency Audit 08 slice <A | B | C>. Read the specification and the run log. Run each
AC's test. For Slice C, check three ledger entries by hand against the fixture metadata and
confirm the output equals the planning fixture's answer key under the vocabulary map. Confirm
two runs give byte-identical output and that no test uses the network. Compare the diff with
§3. Make no edits. Return PASS or FAIL per AC with reproducible evidence."

Commit the verified work and prepare one draft PR for the slice. Do not merge.
```

---

## 13. Implementation And Review Change Log

### 2026-12-05 — Drafted

**Source.** Deliverable Owner decision, 2026-12-05, on the split between audit code and the
remediation agent, after a measured remediation run.

**Summary.** First draft for owner review, in three slices. Nothing is implemented. Facts
computable from the lockfile, the registry and advisory data move into `audit`; judgment about
the application stays with the agent.

**Verification Impact.** None yet. The shared-fixture comparison (AC-C1) is the main check that
the audit and the framework agree.
