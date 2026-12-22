# Dependency Audit 06: Yarn (classic and Berry) — Deliverable Specification

**Worktree / branch:** `audit-reports-refined`; slices 1 to 5 on the stacked branches `audit-yarn`
to `audit-yarn-agent`, based on `stage`, and AC22 on `audit-yarn-capital-sample`
**Feature:** Dependency Audit (`audit/`), with the Agent's Audit intake (`agent/internal/intake/`)
**Milestone:** [Dependency Audit series](README.md), specification 06
**Deliverable:** Yarn projects audited from `yarn.lock`, in the v1 (classic) and the Berry (v2 and
later) format, through every output an npm or pnpm project has
**Deliverable Owner:** zazzles owner
**Delivery topology:** single-lane stack of five branches, one draft PR each ([§3](#3-scope))
**Integration branch:** `stage`
**Merge policy:** PR review required. Agents commit and push feature branches only
**Drafted:** 2026-12-20, from the owner's request after the `capital` sample showed its `frontend`
as `unsupported`
**Run log:** `.zazz/ephemeral/audit-yarn-run-log.md` (local, not committed)
**Execution tracking:** local run log and the PR evidence
**Companion skills for implementation:** `spec-driven`, `doc-check`, `pr-builder`
**Evaluator change:** none. npm, pnpm, Python and PHP results and goldens keep their bytes.

---

## 0. Capability

`audit` audits a Yarn project from its `yarn.lock`. A reader of our own reads both lockfile
formats and gives every locked package its name, version, dependency edges and source.
OSV-Scanner, on a scratch copy of the lockfile, finds the vulnerable packages. `audit` joins the
two: each vulnerable name and version becomes one record with a production or development scope,
its dependency paths and whether it is declared directly, all computed from the lockfile and the
`package.json` of each workspace member.

A Yarn project then has what an npm or pnpm project has: findings, enrichment, the SBOM, installed
copies, candidate recommendations, the digest, the HTML report, `audit query`, `audit compare`,
`audit ingest` and the Agent's intake. Three things differ and are stated to the reader. A copy is
one locked resolution (name and version), not a folder in `node_modules`. A recommendation has
prose next steps and no fix command. The Agent binds a Yarn project and holds its
recommendations until Yarn commands are verified.

Yarn itself is never run and need not be installed.

---

## 1. Required reading

### 1.a Series and standards

- [Series index](README.md): the shared rules and [where OSV is used](README.md#where-osv-is-used).
- [01 npm and pnpm](01-node.md): invariants 1 to 7, D-2 (scope), D-4 (paths from the lockfile),
  D-6 (one project per lockfile), D-8 (strict format recognition), D-10 (exit codes),
  D-11 (install hints are printed, never run).
- [03 Python](03-python.md): INVARIANT 1 (the OSV-Scanner invocation and its scratch directory)
  and D-10 (OSV-Scanner output, exit codes and `osv-scanner.toml`).
- [08b installed copies](08b-installed-copies.md) and [08c candidate evidence](08c-candidate-evidence.md).
- [12 release-age settings](12-npm-release-age-settings.md): invariants and location rules.
- [14 workspace members](14-workspace-members.md) step 2, and [16 member lockfiles](16-member-lockfiles.md).
- [17 optional peers](17-optional-peers.md).
- [General detection: the general rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first);
  D-2 below gives its two answers.
- [Spec hygiene](../../standards/spec-hygiene.md), [PR slices](../../standards/pr-slices.md#plan-the-slices-before-implementation),
  [testing](../../standards/testing.md), [project preferences](../../standards/project-preferences.md)
  and [AGENTS.md](../../../AGENTS.md).
- [Saved results](../../architecture/saved-results.md#what-must-not-break): it is written for Code
  Scan; this specification applies its rules to Audit's files in D-12.

### 1.b Code to trace

Function names are the stable reference; line numbers move.

| Topic | Where |
| --- | --- |
| Discovery | `detectNode`, `nodeLockNames`, `LockName`, `project` in `audit/internal/run/detect.go`; `workspaceMembers` in `run/workspace.go` |
| OSV-Scanner run | `checkPythonTool`, `AuditPython`, `pythonInvoke` in `run/python_tool.go`; `CheckTool` in `run/tools.go`; `PythonTool` in `run/python.go` |
| OSV-Scanner JSON | `Read`, `severity`, `fixEvidence` in `audit/internal/parse/osvscanner/osvscanner.go` |
| Run and replay | `runProject` in `audit/cli/run.go`; `normalize`, `libraries`, `parsePass` in `cli/manifest.go`; the tool and project validation in `cli/ingest.go` that calls `run.LockName(tool)` and compares `Tool.Name` with `Ecosystem` |
| Copy graph | `facts.Graph`, `Node`, `Edge` in `audit/internal/facts/graph.go`; `CopyGraph`, `resolveRegistry`, `copySelector` in `audit/internal/parse/pnpm/copies.go` and `publicRegistry` in `parse/pnpm/inventory.go` (the model: one node per snapshot, keyed by name and version, with `Public` decided apart) |
| Copies | `nodeCopies`, `nodeLockGraph`, `assessProjectCopies`, `captureCopyDeclarations` in `cli/copy_evidence.go`; `Assess`, `assessCopy` in `facts/copies.go` |
| Inventory | `Inventory` in `parse/npm` and `parse/pnpm`; its callers in `sbom/cyclonedx.go`, `cli/freshness.go`, `platform/inventory.go` |
| Recommendations | `versionPolicy`, `recommendationNodeGraph` in `cli/recommendation_inputs.go`; the `"pnpm"` branches in `facts/projection.go`, `facts/recommendation_routes.go`, `facts/candidates.go`; `cli/recommendation_node_overrides.go` |
| Commands | `installCommand` and its siblings in `audit/internal/digest/commands.go`; the reason `template_not_implemented` is `commandNotImpl` in `digest/ids.go` |
| Drift | `lockDrift`, `lockedNames` in `cli/lock_drift.go` |
| Agent intake | `inventory.go`, `coverage.go`, `versions.go`, `selectors.go`, `binding.go`, `recommendations.go` in `agent/internal/intake/`; the lockfile list of `validatePlan` in `agent/internal/control/work.go` |
| Saved-field validators | `releaseAgeSources` in `audit/internal/model/release_age.go`; the project checks of `Valid` in `audit/internal/report/json.go` |
| Registry settings | `PublicRegistryDefaults` in `audit/internal/freshness/registry_config.go` |

### 1.c Measured before drafting (2026-12-20)

- **Inline checks.** `"npm"` or `"pnpm"` appears on 155 lines in 66 non-test Go files under
  `audit/` and `agent/`. On 110 of those lines, in 50 files, it is compared (`==`, `!=` or a
  `case`). This is the reason for D-2 and for the five slices.
- **The `capital` lockfile** (`Checkmarx/capital` at `70c0bfd9`, `frontend/yarn.lock`): v1 format
  as npm writes it, with every field name and value quoted and sorted and the block names
  `dependencies:` and `optionalDependencies:` bare. 1,502 entries, 2,002 specifiers, 1,466
  distinct name and version pairs, every `resolved` on `registry.npmjs.org`, no alias, no
  workspaces, no `packageManager`, no `osv-scanner.toml`. All 33 declarations of its
  `package.json` (15 production, 18 development) have a lockfile key.
- **Scope on `capital`**, by the roots and edges of D-7: of the 1,466 copies, 75 are reached from
  a production root, 1,370 only from development roots and 21 from no root (76, 1,405 and 21 of
  the 1,502 entries). The 21 are peers that npm installed itself, for example `typescript`,
  `node-notifier` and `sockjs-client`. D-7 decides their scope.
- **OSV-Scanner on `capital`**, version `2.7.1` (OSV-SCALIBR `0.5.3`), one run on a scratch copy:
  `osv-scanner scan source --lockfile <scratch>/yarn.lock --format json --no-resolve --all-packages`.
  It reads the npm-written quoted file ("found 1502 packages"), exits 1, and its JSON has one
  result with 1,466 package rows, every one `npm`. The rows are exactly the lockfile's 1,466 name
  and version pairs, with none missing and none extra. 95 rows carry `vulnerabilities` (272
  records in 271 groups); the other rows have only `package`. `--all-packages` is listed by
  `scan source --help`. AC1 repeats this with the reader.
- **Yarn settings**, on Yarn `4.19.0`, offline, with `yarn config get` in an empty project:
  - `npmMinimalAgeGate` exists and its default is 1,440 minutes (source `<default>`).
  - A bare number is minutes, whole or decimal, quoted or not (`4320`, `"4320"`, `1.5`).
  - A number with a unit is a duration. The units are `ms`, `s`, `m`, `h`, `d` and `w`, in lower
    case, with a decimal allowed and no space: `3d` is 4,320, `1.5d` is 2,160, `1w` is 10,080,
    `45s` is 0.75.
  - Yarn refuses `-1`, `3D`, `3days`, `"3 days"`, `"1d 2h"`, `abc`, `true` and `null`
    ("Couldn't parse … as a duration").
  - `YARN_NPM_MINIMAL_AGE_GATE` applies and wins over `.yarnrc.yml`. `YARN_NPM_REGISTRY_SERVER`
    applies the same way.
  - `npmScopes.<scope>.npmMinimalAgeGate` is accepted and parsed with the same forms.
  - `npmPreapprovedPackages` is a list of descriptors or name globs; a single string becomes a
    list of one; the default is empty.
  - Measured in phase 0 and stated in [D-9](#d-9--registry-and-release-age-settings): the first
    Yarn release that has the key, the default and the per-scope value, and what an install does
    with the per-scope value.
- **Berry lockfile versions**, measured in phase 0 from `LOCKFILE_VERSION` at each Yarn release
  tag: 4.0.0 to 4.13.x write `__metadata.version: 8`, 4.14.0 writes 9 and 4.15.0 and later,
  4.19.0 included, write 10. The two bumps mark changed defaults (scripts off by default, a
  one-day release-age gate by default), not a grammar change: a metadata 8 file that Yarn
  4.19.0 writes with `YARN_LOCKFILE_VERSION_OVERRIDE=8` has the same body as its metadata 10 file.

---

## 2. Invariants

1. **Nothing of the target runs or changes.** `audit` executes only `osv-scanner --version`,
   `osv-scanner scan source --help` and
   `osv-scanner scan source --lockfile <scratch>/yarn.lock --format json --no-resolve --all-packages`,
   on a run-owned copy outside the target, with the environment of
   [03 INVARIANT 1](03-python.md#invariant-1--the-target-is-never-changed-and-nothing-is-built).
   No `yarn` command, no `.pnp.cjs`, no plugin and no script of the project is run or loaded.
2. **A failure is never a clean result.** A lockfile the reader cannot read, a lockfile that
   changed during the run, an OSV-Scanner failure and a registry copy the reader found that
   OSV-Scanner did not examine each end with the project not `audited`, and the run exits 3. A
   registry copy is every entry that names a registry package and version, on a public or a
   private registry or with no source written (D-5). None is dropped before the cross-check.
3. **Advisory facts come from OSV-Scanner.** `audit` computes only what the lockfile and the
   manifests state exactly: scope, paths, directness, copies and hashes.
4. **One Node code path.** Yarn joins npm and pnpm through the shared helpers of D-2. No function
   is copied for Yarn where a predicate lets the existing one serve it.
5. **Existing output keeps its bytes.** Every golden of an npm, pnpm, Python or PHP project and
   every saved bundle replays unchanged.
6. **No fix command for Yarn.** Until D-10's verification exists, a Yarn action has
   `command_reason: template_not_implemented` and no `commands`.
7. Deterministic output, third-party text as data and no absolute path in any output, as
   [01 §2](01-node.md#2-invariants).

---

## 3. Scope

### Review shape

Five stacked draft PRs, split by review concern. The owner asked for pull requests under
`warn_files_per_pr` counted files; one PR would hold about 135. Each count below is the sum of
its slice's file table, tests and this specification's change-log edit included.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
| --- | --- | --- | ---: | --- | --- |
| 1. Readers and helpers | `audit-yarn` | `audit-samples-python` (PR 385) until it merges, then `stage` | 20 | none | Reader and record tests pass on the fixtures; no command's output changes; a Yarn project is still `unsupported` |
| 2. Detect, run, replay and render | `audit-yarn-run` | `audit-yarn` | 42 | The reader, the helpers and the record builder of slice 1 | A Yarn fixture is `audited` with scoped records; its whole bundle validates and renders with stated limits; npm and pnpm goldens unchanged |
| 3. Copies and compare | `audit-yarn-copies` | `audit-yarn-run` | 26 | The declarations input of slice 2 | Copies are `computed`; `audit compare` decides Yarn copies |
| 4. Candidates, settings and runtime | `audit-yarn-candidates` | `audit-yarn-copies` | 32 | The copy graph of slice 3 | Candidate coverage is not `unsupported (ecosystem)`; no Yarn action has a command; release age, runtime rows and drivers are reported |
| 5. Agent intake | `audit-yarn-agent` | `audit-yarn-candidates` | 14 | The saved bundle of slice 4 | The intake binds a Yarn project and holds its recommendations |

Fixtures under `audit/testdata/` are counted apart (about 50 files, under `warn_fixtures_per_pr`),
and the copies in `docs/audit/schema/` are mirrors. Slice 1 owns the reader's public types and
the helpers. Slice 2 owns every published contract change: the `yarn` ecosystem as an audited
value, the `yarn_declarations` input and all schema edits of D-12, those for values that slices
3 and 4 start to write included. The later slices only read them.

**While only part of the stack is on `stage`:**

| Merged through | A Yarn project on `stage` |
| --- | --- |
| Slice 1 | `unsupported`, as today. Nothing a user sees has changed |
| Slice 2 | `audited`, enriched and in the SBOM, with drift reported. Its copies say `unsupported: ecosystem` and its candidate coverage `unsupported (ecosystem)`, as today. Two project limits say that runtime lifecycle and database drivers are not evaluated for Yarn yet. The Agent's intake refuses it, as today |
| Slice 3 | Copies are `computed` and `audit compare` decides them. Candidates, runtime and drivers as after slice 2 |
| Slice 4 | Candidates, release age, runtime rows and drivers are reported; the two limits of slice 2 are gone. The intake still refuses it |
| Slice 5 | The intake binds it and holds its recommendations (D-11) |

Each state is consistent, says what it does not cover, and reports no less than `stage` does now.

Each branch gets one independent review and its fixes before the next branch is opened
([PR process](../../standards/pr-process.md#review-before-stacking)).

### Strict scope constraint

Code under `internal/yarnlock/`, `audit/`, `agent/internal/intake/` and
`agent/internal/control/`; documentation in the files below. Nothing under `scan/`.

### In scope

**Slice 1 — readers and helpers (20 counted)**

| Path | New / Modified | Counted | Reason |
| --- | --- | ---: | --- |
| `internal/yarnlock/` (`yarnlock.go`, `v1.go`, `berry.go`, `declarations.go`, a test file for each) | New | 8 | The one reader of both formats, shared by `audit` and the Agent (D-4) |
| `audit/internal/model/ecosystems.go`, test | New | 2 | The Node helpers (D-2). Nothing calls them yet |
| `audit/internal/parse/osvscanner/` (`osvscanner.go`, `npm.go`, both tests) | Modified / New | 4 | OSV-Scanner JSON for the npm ecosystem, sharing the record decoding with Python (D-6) |
| `audit/internal/parse/yarn/` (`yarn.go`, test) | New | 2 | Records with scope, paths and directness; the cross-check; `Inventory` |
| This specification, the series index, `.zazz/project/implementation-plan.md`, `.zazz/specifications/spec-index.md` | New / Modified | 4 | State. `spec-index.md` stops saying 06 is not written |
| `audit/testdata/yarn/`, `audit/testdata/osv-scanner/README.md` | New / Modified | fixtures | [§7](#7-test-strategy) |

**Slice 2 — detect, run, replay and render (42 counted)**

| Path | New / Modified | Counted | Reason |
| --- | --- | ---: | --- |
| `audit/internal/run/` (`detect.go`, `workspace.go`, `tools.go`, `python_tool.go`, new `yarn.go`; `detect_test.go`, `python_test.go`, new `yarn_test.go`) | Modified / New | 8 | Discovery, members, the OSV-Scanner check keyed by ecosystem and the Yarn run (D-3) |
| `audit/cli/` (`run.go`, `manifest.go`, `ingest.go`, `replay.go`, `sbom.go`, `lock_drift.go`, new `yarn.go`; new `yarn_test.go` and `yarn_replay_test.go`, `python_test.go`) | Modified / New | 10 | Run, the declarations input, `--osv-yarn`, replay, the path chosen by ecosystem (D-3), the drift limit (D-8) |
| `audit/internal/sbom/cyclonedx.go`, `audit/internal/report/json.go`, `audit/internal/enrich/enrich.go`, a test for each | Modified | 6 | Package URL type, the `failed` project that keeps records, OSV ecosystem (D-2, D-12) |
| `audit/internal/freshness/registry_config.go`, test | Modified | 2 | Yarn registry settings, saved as `registry_public` (D-9, AC18) |
| `audit/internal/digest/header.go`, one report rendering test | Modified | 2 | The bundle renders for a Yarn project (AC23) |
| `audit/schema/zazzles.audit.v1.schema.json`, `zazzles.audit.run.v1.schema.json`, `zazzles.audit.runtime-lifecycle.v1.schema.json` | Modified | 3 | Every schema edit of D-12. Their copies in `docs/audit/schema/` are mirrors |
| `docs/audit/rules.md`, `reference/rules/discovery.md`, `reference/rules/ecosystems.md`, `how-it-works.md`, `install-tools.md`, `findings-schema.md`, `reference/manifest.md`, `reference/commands.md`, `guides/running.md` | Modified | 9 | D-13 |
| `.zazz/architecture/sca-design.md`, this specification's change log | Modified | 2 | State |

**Slice 3 — copies and compare (26 counted)**

| Path | New / Modified | Counted | Reason |
| --- | --- | ---: | --- |
| `audit/internal/parse/yarn/copies.go`, test | New | 2 | `CopyGraph` (D-5, D-7) |
| `audit/cli/` (`copy_evidence.go`, `query_copies.go`, `member_selection.go`, `usage_evidence.go`, `compare_capture.go`; two tests) | Modified | 7 | Yarn joins through the helpers; drift makes the assessment `partial` |
| `audit/internal/evidence/` (`exposure.go`, `consistency.go`, `declared.go`, `members.go`, `comparison_delta.go`, `comparison_lookup.go`; one test) | Modified | 7 | Exposure, consistency and comparison for a Node project of any manager |
| `audit/internal/compare/` (`bind.go`, `decide.go`, `coverage.go`; one test) | Modified | 4 | Yarn units are installed copies |
| `docs/audit/reference/records.md`, `query.md`, `reference/rules/evidence.md`, `reference/compare.md`, `reference/rules/ecosystems.md` | Modified | 5 | D-13 |
| This specification's change log | Modified | 1 | State |

**Slice 4 — candidates, settings and runtime (32 counted)**

| Path | New / Modified | Counted | Reason |
| --- | --- | ---: | --- |
| `audit/cli/` (`recommendation_inputs.go`, `recommendation_node_overrides.go`, `recommendation_release_age.go`, `recommendation_runtime.go`, `recommendation_report.go`, `freshness.go`, `query_release.go`, `digest_output.go`, `candidate_evidence.go`; three tests) | Modified | 12 | Candidates, `resolutions` as overrides, release age |
| `audit/internal/facts/` (`projection.go`, `recommendation_routes.go`, `candidates.go`; one test) | Modified | 4 | The keyed-layout predicate replaces the `"pnpm"` checks that mean it |
| `audit/internal/run/release_age.go`, `audit/internal/model/release_age.go`, `audit/internal/model/runtimes.go`, two tests | Modified | 5 | `npmMinimalAgeGate`, the source `.yarnrc.yml`, the Node runtime (D-9, D-12) |
| `audit/internal/platform/` (`inventory.go`, `compatibility.go`), `audit/internal/digest/header.go`, `audit/internal/report/` (`release_age.go`, `json.go`), two tests | Modified | 7 | Drivers, headers and the release-age policy check; the two limits of slice 2 are removed |
| `docs/audit/reference/rules/candidates.md`, `reference/rules/planning.md`, `rules.md` | Modified | 3 | D-13 |
| This specification's change log | Modified | 1 | State |

**Slice 5 — Agent intake (14 counted)**

| Path | New / Modified | Counted | Reason |
| --- | --- | ---: | --- |
| `agent/internal/intake/` (`inventory.go`, `coverage.go`, `versions.go`, `selectors.go`, `binding.go`, `recommendations.go`; three tests) | Modified | 9 | The intake reads and binds a Yarn project and holds its recommendations (D-11) |
| `agent/internal/control/work.go`, `work_test.go` | Modified | 2 | The lockfile list stays as it is; a comment and a test row say why `yarn.lock` is not on it (D-11) |
| `agent/assets/remediate/references/recommendations.md`, `docs/agent/running-a-remediation.md` | Modified | 2 | The hold and its reason, for the agent and the user |
| This specification's change log | Modified | 1 | State |

A file that an inline `"npm"`/`"pnpm"` check forces into a slice and that is not listed MAY be
added when the change is only the helper substitution of D-2; the run log names it. A slice that
such additions bring to `warn_files_per_pr` is re-planned (halt condition 6).

### Out of scope

- **Bun.** `bun.lock` stays `unsupported`; it is a later row of the [series index](README.md).
- **Native `yarn audit` and `yarn npm audit`**, as a detector or as a cross-check.
- **Fix commands for Yarn**, the verification they need (D-10), and with them any Yarn work by
  the Agent: its recommendations are held (D-11).
- **Generating a missing `yarn.lock`.** The D-11 prompt of 01 is not offered; the hint is printed.
- **Simulating `node_modules` placement** for v1 or for Berry's `node-modules` linker.
- **Reading inside `link:`, `portal:`, `file:`, `exec:`, git and URL dependencies.** They are named
  as gaps (D-5). [Audit 23](23-yarn-local-deps.md) later followed `file:`, `portal:` and `link:`
  packages and listed git and URL ones (#400).
- **Peer resolution.** Which copy satisfies a peer is not in either lockfile (D-5).
- **`npmPreapprovedPackages`**, Yarn's own default release age, and Yarn constraints, plugins and
  `packageExtensions` (D-9). Yarn's default was added later by #402 (2026-12-21, D-9).
- **`resolutions` in a workspace member's manifest.** Yarn reads them from the root only (D-8).
- **Republishing the `capital` sample** and the user-page sentences that say its run excludes the
  Yarn frontend, in `docs/audit/README.md`, `docs/audit/guides/sbom.md` and
  `docs/samples/dependency-audit/README.md`. The change that reruns `capital` after this stack
  carries them.
- The sweep of all 50 files as a goal. A check is replaced only where Yarn must join (D-2).

---

## 4. Decisions

Decisions the owner made on 2026-12-20 are marked **(owner)**. The others are lead defaults by the
documented rules, open to the owner's revision.

### D-1 — One specification, both formats (owner)

**Decision.** v1 and Berry are both delivered by this specification. All five slices are in
scope for the next implementation.
**Why.** The formats differ only inside the reader; everything after it is one path. Two
specifications would review the shared path twice.

### D-2 — Yarn is its own ecosystem and shares the Node path through helpers (owner)

**Decision.** A Yarn project has `ecosystem: "yarn"` and `tool.name: "osv-scanner"`.
`audit/internal/model/ecosystems.go` owns these helpers, and they are the only place that lists
the Node managers:

| Helper | True or value for | Replaces |
| --- | --- | --- |
| `NodeEcosystem(e)` | npm, pnpm, yarn | `e == "npm" \|\| e == "pnpm"` where the meaning is "a Node project" |
| `KeyedLayout(e)` | pnpm, yarn | `e == "pnpm"` where the meaning is "a location is a name and version, not a folder" |
| `NodeLockName(e)` | `package-lock.json`, `pnpm-lock.yaml`, `yarn.lock` | lockfile names keyed by tool name |
| `OSVEcosystem(e)`, `PackageURLType(e)` | `npm` for all three | the pnpm-to-npm mappings |

A check is replaced only where Yarn must join. A check that means "the `npm` command" or "a
pnpm lockfile detail" (the configuration gate, `npm audit` output, `unavailable_range` recovery,
the pnpm boot document, importer settings) stays as it is.

The two answers [general detection](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first)
asks for:

- **Which pattern, and which rule finds it without the name?** A Node project whose lockfile maps
  each requested name and range to one resolution. pnpm and both Yarn formats share it. The rule
  is the keyed copy graph: one node per name and version, edges by resolved key. It is tested on
  three lockfile grammars (pnpm 9, Yarn v1, Yarn Berry).
- **What does the name add?** Only the grammar of the lockfile and the names of the settings
  files, both inside the reader and the capture. No status, scope or recommendation rule reads
  the manager's name to decide.

**Why.** A parallel Yarn path would copy the copy assessment, the evaluator branches and the
readers of every output, and each copy would drift.
**Rejected alternative.** Reporting Yarn as `npm` with another lockfile: lost because the
ecosystem value names the manager in every output, and a reader must see that Yarn locked the
project.

### D-3 — The path is chosen by ecosystem first, and so is every tool-name key

**Decision.** `normalize`, `runProject`, the ingest validation and replay choose a project's path
by `Ecosystem` before they look at `Tool.Name`. A Yarn project never enters the Python path,
although both use OSV-Scanner. The rule `Tool.Name == Ecosystem` holds for npm and pnpm only; a
Yarn project is valid with `osv-scanner`.

Four keys are tool names today and each gets an ecosystem:

| Today | Why it fails for Yarn | Change |
| --- | --- | --- |
| `run.LockName(tool)` gives the lockfile name; `cli/ingest.go` uses it for the tool versions, the supplied inputs, the lockfile path and the passes | It returns `""` for `osv-scanner`, so a Yarn project has no lockfile name and is invalid | The lockfile name of a Node project comes from `NodeLockName(ecosystem)`. `LockName` keeps its meaning for a manager's name |
| `CheckTool` sends a tool to `checkPythonTool` when `PythonTool(name)` | It cannot tell a Yarn project's `osv-scanner` from a Python one | The check takes the ecosystem. One OSV-Scanner check serves both and differs only in the required flags |
| The required flags are one list per tool in `checkPythonTool` | Adding `--all-packages` there would fail every Python project on an OSV-Scanner that lacks it | The list is per tool and ecosystem: Python keeps `--lockfile`, `--format`, `--no-resolve`; Yarn adds `--all-packages`. A run with both checks each once |
| `AuditPython` refuses a lockfile that is not a Python lock | `yarn.lock` is refused | `run/yarn.go` has the Yarn invocation, which shares `pythonInvoke`'s scratch directory and environment and takes only a validated `yarn.lock` snapshot |

**Why.** Today `run.PythonTool(tool)` selects the Python path by tool name, so a Yarn project with
`osv-scanner` would be read as Python inputs and fail.

### D-4 — Our own reader: standard library for v1, `yaml.v3` for Berry (owner)

**Decision.** `internal/yarnlock` reads both formats. It is a top-level internal package, so
`audit` and the Agent's intake use the same reader. It imports the standard library and
`gopkg.in/yaml.v3`, which `audit` already uses.

Format recognition is strict ([01 D-8](01-node.md#d-8--strict-format-recognition)):

| Input | Result |
| --- | --- |
| The comment line `# yarn lockfile v1` | v1 |
| A YAML mapping with `__metadata.version` an integer from 4 to 10 | Berry. Versions 6, 8 and 10 are tested by fixtures; another one adds the limit `yarn.lock metadata version N is untested` |
| Anything else, a merge-conflict marker, a duplicate key, a tab, an indentation other than 0, 2 or 4 spaces in v1, an unknown block in v1, an entry without a version | The project is `failed` with `yarn.lock could not be read: <reason>`. OSV-Scanner is not run |

**Specifiers.** A v1 specifier and a Berry descriptor split at the first `@` after index 0. The
name is before it and the range is everything after it, further `@` included.

| Specifier | Name | Range |
| --- | --- | --- |
| `left@^1.0.0` | `left` | `^1.0.0` |
| `@scope/left@^1.0.0` | `@scope/left` | `^1.0.0` |
| `foo@npm:bar@^1.0.0` | `foo` | `npm:bar@^1.0.0` |
| `@a/b@npm:@c/d@1` | `@a/b` | `npm:@c/d@1` |
| `x@git+ssh://git@host/owner/x.git#v1` | `x` | `git+ssh://git@host/owner/x.git#v1` |

**v1.** An entry header is a comma-separated list of specifiers ending in `:`. A field is
`name value` at two spaces; `dependencies:` and `optionalDependencies:` open a block of
`name range` pairs at four spaces. A field name, a value, a block's package name and a specifier
may each be double-quoted or bare; a quoted string is decoded as a JSON string. The form Yarn
writes and the form npm writes, with every field name and value quoted and sorted and the block
names bare, are the same data. `version`, `resolved` and `integrity` are read; any other scalar
field is ignored.

**Berry.** Each key is a comma-separated list of descriptors. `version`, `resolution`,
`dependencies`, `peerDependencies`, `dependenciesMeta`, `peerDependenciesMeta`, `conditions`,
`checksum` and `linkType` are read; `bin` and `languageName` are ignored.

- A dependency with `dependenciesMeta.<name>.optional: true` is an optional edge.
- A `resolution` may end in parameters after `::`, for example
  `name@npm:1.0.0::__archiveUrl=https%3A%2F%2Fhost%2Fname-1.0.0.tgz`. The version is the part
  before `::`. An `__archiveUrl` is the entry's tarball URL and is classed as a v1 `resolved` is
  (D-5).
- `conditions` are terms joined by `&`. `os=` fills the node's platforms and `cpu=` its
  architectures; `libc=` is accepted and not kept, because the copy graph has no field for it.
  A condition with any other term or operator fills nothing.

**OSV-SCALIBR was considered and not chosen**, which closes the series index's measurement
question for Yarn. Its Yarn extractor gives a list of names and versions with no dependency edge
and no specifier key, as OSV-Scanner's own output shows
([03 D-10](03-python.md#d-10--osv-scanner-output-versions-scope-and-config) and
[§1.c](#1c-measured-before-drafting-2026-12-20)). Scope, paths, copies and the Agent's selector
check all need the edges, so a second reader would be written anyway, and the library would bring
a large module tree into `audit` for nothing it would use. The module count and build size were
therefore not measured.

### D-5 — Entries, edges and gaps

**Decision.** The reader classes each entry by where it resolves, and `CopyGraph` treats them so:

| Entry | v1 evidence | Berry evidence | In the graph |
| --- | --- | --- | --- |
| Registry copy, public | `resolved` is a registry tarball on `registry.npmjs.org` or `registry.yarnpkg.com` | `resolution` is `name@npm:version`, and the registry settings name no other registry (D-9) | A node `name@version`, `Public` true |
| Registry copy, private | `resolved` is a registry tarball on any other host | `resolution` is `name@npm:version`, and the settings name another registry or an `__archiveUrl` names another host | A node `name@version`, `Public` false |
| Registry copy, source not written | No `resolved` (an offline mirror), with an `integrity` or a plain version | does not occur | A node `name@version`, `Public` false, and the limit `N locked packages have no resolved URL; their registry is not known` |
| Workspace member | none (v1 writes no entry) | `resolution` is `name@workspace:path` | A member node, as pnpm's importer node |
| Patch | none | `resolution` is `name@patch:…` | The same copy as its base entry (below) |
| Anything else | `resolved` is a git, file or link URL, or a URL that is not a registry tarball | `portal:`, `link:`, `file:`, `exec:`, git, URL | No node. Each edge to it has the reason `unsupported_resolution`. The project has the limit `N locked packages are not registry copies (git, file, link, a patch without its base or an unrecognized URL); they are not in the inventory` |

- **A registry tarball** is an `http` or `https` URL whose path ends
  `/<name>/-/<unscoped name>-<version>.tgz`, whatever the host. The host decides only `Public`:
  `https`, one of the two public hosts, no user and no query. The `#<hash>` fragment Yarn writes
  is allowed. The reader has its own check, because `internal/yarnlock` cannot import
  `audit/internal/model`, whose `IsPublicNPMTarball` allows one host and no fragment. pnpm
  separates the two questions the same way: `CopyGraph` in `parse/pnpm/copies.go` makes a node of
  every snapshot and sets `Public` from `publicRegistry` apart. A private or unsourced copy is
  examined, matched for advisories and counted like any other; only the candidate lookup, which
  would send its name to the public registry, is withheld.
- **`Public` in Berry.** A Berry `resolution` names no registry, so the entry cannot show where it
  came from. The capture records `registry_public` in the declarations input (D-8, D-9), and
  `CopyGraph` sets `Public` from it.
- **Name.** A copy's name is the real package name: from the `npm:` alias range, the `resolved`
  path or the Berry `resolution`, not from the alias.
- **Edge lookup.** A dependency `(name, range)` resolves, in this order: by the lockfile key
  `name@range`, or in Berry the key Yarn bound to the declarer with `::locator=` (a `file:`,
  `link:`, `portal:` or relative `patch:` range), matched by the declarer's locator: a member's
  `<name>@workspace:<dir>`, an entry's resolution; when the declarer's locator is not known (a
  member name that was not kept) the bare range resolves only if every parent binds it to one
  entry; in Berry also `name@npm:range` when the range has no protocol and
  `defaultProtocol` is unchanged (D-8); by a `resolutions` entry of an understood form (D-8), as
  the key of its value; in v1, to the member whose package name it is, when no key exists. If
  none applies, the edge is a gap: `overrides_incompletely_captured` when the manifest has a
  resolution that was not understood, else `missing_snapshot`.
- **Ranges.** A leading `npm:` is removed from a plain range so the existing matchers read it. An
  alias, a `workspace:` range and anything else pass through `copySelector`'s rule: kept when
  safe, otherwise empty.
- **Patches.** A Berry `patch:` entry is the same installed copy as the entry it patches. Lookups
  that reach the patch entry reach the base node, and the patch adds no node. A built-in patch
  (`builtin<…>`), which Yarn applies to every project, changes nothing else. A project patch marks
  the copy not public, so no candidate is proposed for it, and adds the limit
  `N patched copies: advisories are matched on the unpatched version`. A patch whose base entry is
  absent adds no node, and each edge to it is `unsupported_resolution`.
- **Peers are not edges.** v1 lists no peer and Berry lists the request without the copy that
  satisfies it. A peer that some package also depends on is reached through that edge. A peer
  that the package manager installed itself is reached by no edge: `capital` has 21 such copies
  ([§1.c](#1c-measured-before-drafting-2026-12-20)). D-7 gives their scope. `peerDependenciesMeta`
  is read only to keep an optional peer from being reported as a gap
  ([Audit 17](17-optional-peers.md)).

**Why.** These are the reasons and node kinds pnpm already uses, so `facts.Assess` and every
reader of its output need no Yarn case. Dropping a private or unsourced copy would let a
vulnerable package of a private registry end as a clean result, against invariant 2.

### D-6 — Detection by OSV-Scanner, cross-checked against the reader (owner: OSV-Scanner)

**Decision.** One OSV-Scanner run per Yarn project, on a scratch copy named `yarn.lock`, with the
tested version of 03 (`TestedOSVScanner`); [OSV-Scanner setup](../../../docs/audit/install-tools.md#osv-scanner)
is the user's page for it. The saved evidence is one pass with scope `all`, whatever `--scope`
is: OSV-Scanner has no production mode, and scope is computed (D-7).

- **Flags.** `--all-packages` is required for a Yarn project and is part of its flag check, not of
  Python's (D-3). It makes the JSON list every package OSV-Scanner extracted, one row per name
  and version ([§1.c](#1c-measured-before-drafting-2026-12-20)).
- **Cross-check.** Two sets are checked against OSV-Scanner's rows, by name and version:
  1. every registry copy the reader found, public, private or unsourced, must have a row;
  2. every row with `vulnerabilities` must be a registry copy of the reader, or it is handled as
     the bullet on other vulnerable packages says.

  A row without vulnerabilities that the reader classes otherwise (a workspace member, a `link:`
  or git entry) is not compared: OSV-Scanner may list such rows and the reader gives them no
  node. If a registry copy has no row, the project is `failed` with
  `OSV-Scanner did not examine N locked packages`, and the records that were found are kept.
- **`osv-scanner.toml`.** A file beside the lockfile is copied and named in `limits`, as
  [03 D-10](03-python.md#d-10--osv-scanner-output-versions-scope-and-config). `audit` does not
  read it. If it makes OSV-Scanner leave a package out of its rows, the cross-check fails as for
  any missing copy, and the reason ends `; osv-scanner.toml may exclude them`. An ignored
  advisory on a listed package changes no row and passes. Phase 0 measures on a fixture whether
  a package ignore removes the row at all.
- **Records.** A vulnerable row must have ecosystem `npm`, a valid npm name (legacy names with
  capitals included) and a semantic version, or be a git dependency (below); anything else fails
  the project. A row without vulnerabilities is only compared, so it is not checked. Each
  vulnerable package gives one library record with `source: "osv-scanner"`. IDs, aliases and
  severity follow the Python reader, and vulnerabilities of one OSV group are one advisory.
  `affected` is the npm range built from the record's `SEMVER` events for that package
  (`>=introduced <fixed`, `<=last_affected`, an `introduced` of `0` left out, joined with `||`),
  empty when an event cannot be written so (another range type, a `limit`, a version that is not
  semantic). `patched` is `>=fixed` of the interval that holds the locked version, empty when that
  interval has no `fixed` event or `affected` is empty. `title` is the record's `summary`.
- **Git dependencies.** OSV-Scanner `2.7.1` reports a git dependency as a row of ecosystem `GIT`,
  named by its repository URL and carrying its commit (measured in phase 0). A vulnerable `GIT`
  row must carry a 40-hex commit; it is matched by that commit to the lockfile entry, whose name
  and version name the record, and the URL is not kept.
- **A vulnerable row the reader did not class as a registry copy** (for example a git dependency
  OSV-Scanner matched by commit) is recorded with scope `prod`, no path, `directness_unknown` and
  the limit `N vulnerable packages are not registry copies; their scope and paths are not known`.
- **Exit codes** as 03: 0 and 1 are complete scans; 128 is `audited` with no record only when the
  reader also found no registry copy, else `failed`; anything else is `failed`.

**Why.** OSV-Scanner without the cross-check can skip an entry it does not parse and still exit
0. The reader knows what the lockfile holds, so the skipped part is caught instead of shown clean.
**Rejected alternative.** Dropping the cross-check when the flag is missing: lost because a
detector that cannot say what it examined cannot support a clean result.

**If OSV-Scanner cannot read a lockfile the reader can** (halt conditions 1 and 2), the lead stops
and puts these two options to the owner; neither is built without the owner's word:

- (a) Write the scratch copy in canonical v1 from the reader's entries, so OSV-Scanner sees a
  form it reads. The saved lockfile stays the project's own bytes. It works only for what v1 can
  express.
- (b) Ask OSV directly for each name and version, extending the OSV client `enrich` already has,
  and drop OSV-Scanner for Yarn. It needs no cross-check and changes `tool.name`.

### D-7 — Scope, paths and copies come from the lockfile and the manifests (owner: copies)

**Decision.**

- **Roots.** For each workspace member, its `package.json`: `dependencies` are production roots,
  `optionalDependencies` optional, `devDependencies` development. A member's own
  `peerDependencies` are not roots.
- **Scope of a record** is `prod` when a production or optional root reaches the copy, `dev` when
  only development roots do. The project records `scope_rule: "manifest roots and lockfile graph"`.
- **A copy no declared root reaches** keeps scope `prod` (recall first), with the limit
  `N locked packages are reached from no declared root, likely installed peers; their scope is not known and they are reported as production`.
  Such a copy is an installed peer (D-5), a stale entry or the result of drift (D-8), and the
  lockfile does not say which. npm and pnpm never meet this case: their scope comes from the
  paired audits and the lockfile's development flags, not from a walk.
- **`direct`** is true when a root resolves to the copy. **Paths** are the shortest routes from
  the roots, per member, with the existing cap. An unreached copy has no path.
- **A copy is one locked resolution** (owner). Its location is `name@version`. v1 hoisting and
  Berry's `node-modules` linker can place one resolution in several folders; `audit` counts it
  once and does not read `nodeLinker`, because the count does not depend on it. The user pages
  state this limit.
- **Affected copies.** `facts.Assess` gets the exact map from D-6 (location to advisory IDs) and
  the npm range matcher, so another version of the same package is decided by the range and is
  not left unknown.
- **Members.** v1: the `workspaces` patterns of the root `package.json`, in the array form or the
  `packages` form, matched as npm's. Berry: the `@workspace:` entries of the lockfile, which name
  every member, as pnpm's importers do. Membership that cannot be established fails the project
  as today. A claimed member that keeps a lockfile of its own follows
  [Audit 16](16-member-lockfiles.md). Member attribution and `--member` follow
  [Audit 14](14-workspace-members.md) step 2 with no Yarn rule.

**Why.** Neither lockfile marks development packages, and v1 does not hold the root declarations
at all, so the manifests are the only source of the split. A lockfile-only reader would report
every package as production. An unreached copy stays production because calling it development
would hide it from `--scope prod` on no evidence.

### D-8 — Declarations are captured; drift is reported; `resolutions` are overrides (owner: resolutions)

**Decision.** Every run of a Yarn project saves `raw/projects/<n>/yarn-declarations.json`,
referenced by the run manifest's `yarn_declarations`. It is canonical JSON: for each member its
directory, package name and the four dependency maps; the understood `resolutions`; whether any
resolution was not understood; `default_protocol_changed`; and `registry_public` (D-9). Replay
and `audit ingest --raw` read only this file and the saved lockfile.

- **No raw text that can hold a secret.** A range is saved as written when `copySelector` admits
  it. Any other range (a URL, a git reference, a path, a patch descriptor) is saved as the
  SHA-256 of `name@range`, and the reader matches it against the digest of each lockfile key.
- **Drift (slice 2).** A declaration with no lockfile key is listed in `manifest_drift`, as for
  npm and pnpm, and adds the limit `N package.json declarations are not in yarn.lock`. Its root
  is lost, and the limit says so; nothing it would have reached is silently rescoped, because an
  unreached copy stays `prod` (D-7). The project stays audited from the lockfile. From slice 3
  its copy assessment is `partial` through the drifted edge, whose reason is `missing_snapshot`,
  or `overrides_incompletely_captured` when the root `package.json` also has a resolution that
  was not understood (D-5's order). `audit` never resolves
  the missing declaration.
- **`resolutions`** are read from the root `package.json` only, as Yarn reads them; a member's
  `resolutions` field is ignored and adds the limit `resolutions in a workspace member are not applied by Yarn`.
  Understood forms: a bare package name, and v1's `**/name`, whose value is a plain version or
  range, with or without `npm:`. Each becomes an override, as an npm override does, on the copies
  that a dependency declared under that name reaches: Yarn matches a resolution on the declared
  name, so `ms: 2.1.3` leaves the alias `my-ms: npm:ms@2.0.0` alone (slice 4). The capture marks
  the copies of a Yarn project (`facts.Node.OverridesByEdgeName`), and the shared rules read that
  mark, not the manager: the override replaces the range of the edges of its own name only, an
  alias keeps its range in every refresh and target check, and no next step proposes an override
  for an alias selector (slice 4 review r1). Any other form (a parent path, a descriptor with a range, a `patch:`, alias or
  URL value) holds the project's candidates with the existing reason
  `overrides_incompletely_captured`.
- **`defaultProtocol`.** Read as Yarn reads it: `YARN_DEFAULT_PROTOCOL`, else the nearest
  `.yarnrc.yml` that sets it among the files D-9 reads (project, ancestors, home). When it is
  other than `npm:`, `default_protocol_changed` is true. The Berry lookup `name@npm:range` for a
  range without a protocol is then not tried, an edge it would have resolved is
  `missing_snapshot`, and the project has the limit
  `.yarnrc.yml changes defaultProtocol; ranges without a protocol are not resolved`. A
  `.yarnrc.yml` that cannot be read also sets `default_protocol_changed` (the lookup is not
  tried), with the limit `.yarnrc.yml could not be read; defaultProtocol is not known` instead.
- **Names.** A dependency key that is not a package name (it may be a URL or a path) is not
  saved and adds the limit `N package.json dependency names are not package names; they are not read`;
  a member `name` that is not a package name is omitted. A saved file holding either is invalid.
- **`packageManager`.** A `yarn@1` pin with a Berry lockfile, or a pin of 2 or later with a v1
  lockfile, adds the limit `packageManager names Yarn N and yarn.lock is in the <format> format`.
  A `yarn@` pin whose major cannot be read adds
  `packageManager pins Yarn without an exact version; the Yarn line is not known`, without the
  pin's text. Neither fails the project: the lockfile is what is audited.

**Why.** Scope needs the declarations in every run, replay must not read the target, and a
manifest can carry a tokened URL that must not reach a saved file.

### D-9 — Registry and release-age settings

**Decision.**

- **Public registry.** The check that decides for npm and pnpm whether a package name may be
  sent to the public registry (`PublicRegistryDefaults`, now `PublicRegistryFor` with the
  ecosystem) also reads, for a Yarn project only, Yarn's settings: `.yarnrc`
  (`registry`, `@scope:registry`) and `.yarnrc.yml` (`npmRegistryServer`, `npmScopes`), in the
  project, its ancestors and the user's home; any `YARN_*` variable that names a registry, such
  as `YARN_NPM_REGISTRY_SERVER`; and the `.npmrc` rules that exist. A setting that names another
  host, or anything unreadable, means not public. The result is saved as `registry_public`
  (D-8), without the URL. A v1 copy is public only when its own `resolved` says so and
  `registry_public` is true; a Berry copy is public only when `registry_public` is true and no
  `__archiveUrl` or project patch says otherwise (D-5).
- **Release age.** Berry's `npmMinimalAgeGate` in `.yarnrc.yml` is the project's declared minimum,
  with the source `.yarnrc.yml` and the location and invalid-value rules of
  [Audit 12](12-npm-release-age-settings.md). The accepted forms are the ones Yarn `4.19.0`
  accepts ([§1.c](#1c-measured-before-drafting-2026-12-20)): a non-negative number of minutes, or
  a non-negative number with one of the units `ms`, `s`, `m`, `h`, `d`, `w`, quoted or not,
  decimals allowed. The value is converted to minutes and rounded up to a whole minute, so it is
  never laxer than Yarn's. Zero is `disabled`. A form Yarn refuses, a file that cannot be read and
  a file of more than one YAML document are invalid and are not treated as absent. Where Audit
  12 fails the gate, a Yarn project instead records `declared unknown` (source `unknown`) with the
  limit `.yarnrc.yml npmMinimalAgeGate could not be read; the release age is not known`: Yarn is
  never run, so there is no gate to fail, and the project stays audited (slice 4). v1 has no such
  setting and records `none`.
- **Per-scope gates.** When `npmScopes.<scope>.npmMinimalAgeGate` is set, the declared minimum is
  the largest of the top-level value and every positive per-scope value, with the limit
  `.yarnrc.yml sets a release age per scope; the longest is applied to every package`. A per-scope
  zero sets nothing: without a top-level value or Yarn's default the project records `none` with
  the default limit below (slice 4 review r1).
- **Yarn's default** (#402, 2026-12-21, owner decision in §10; until then not read). A Berry
  project without the top-level key records Yarn's default of 1,440 minutes (Yarn 4.15.0 and
  later) when it is known to use Yarn 4.15 or later. The evidence is taken in this order, and
  the source names it: `yarnPath` in the nearest `.yarnrc.yml` inside the repository, whose
  release file name gives the version (`.yarn/releases/yarn-4.19.0.cjs`), source
  `yarn-yarnpath-default`, because Yarn runs that file in place of itself; then the
  `packageManager` pin in the project's `package.json` (`yarn@4.19.0`, with or without
  Corepack's `+<hash>`), source `yarn-packagemanager-default`; then, with no readable pin, a
  lockfile at metadata 10 or later, source `yarn-lockfile-default`. Only the project's own
  `package.json` is read for the pin; a `packageManager` in an ancestor `package.json` is not.
  A readable pin to an earlier Yarn wins over the metadata and records `none` with the limit
  `Yarn's default release age is not applied; the project pins a Yarn earlier than 4.15`
  (review r1). A pin whose exact version cannot be read (a range, a URL, a release file such as
  `yarn-berry.cjs`, a prerelease of 4.15.0 or earlier) is skipped; a prerelease of a later line
  (`4.16.0-rc.1`, `5.0.0-rc.1`) applies the default. A Yarn 1 pin is skipped as well, since
  Yarn 1 cannot have written a Berry lockfile: the metadata rule decides, and the existing
  format-mismatch limit stays. The key itself, zero included, wins over every pin; a longer
  per-scope gate replaces the default with source `.yarnrc.yml`. Otherwise (no readable pin and
  a lockfile below metadata 10) the project records `none` with the limit
  `Yarn's default release age is not applied; the Yarn version is not known from yarn.lock`.
  Audit's floor still applies. A `yarnPath` outside the repository is not read, as a gate
  there is not; `YARN_YARN_PATH` is not read either.
- **Outside the repository.** A `.yarnrc.yml` that Yarn reads in the home directory or above the
  target is not read for the policy, as Audit 12 reads no user `.npmrc`. One that sets a gate adds
  `npmMinimalAgeGate is set in a .yarnrc.yml outside the repository; it is not read`; one that
  cannot be read (not a regular file, over 1 MiB, invalid) adds
  `a .yarnrc.yml outside the repository could not be read; a release-age gate there is not known`.
- **Not read, and why it is safe or stated:**
  - `YARN_NPM_MINIMAL_AGE_GATE`, as Audit 12 does not read `npm_config_min_release_age`. The
    user page says that a gate set only in the environment is not seen.
  - `npmPreapprovedPackages`. Ignoring an exemption can only make Audit stricter than Yarn for
    those packages, never propose a release Yarn refuses.
- **Measured in phase 0** (Yarn's releases and one install on 4.19.0): `npmMinimalAgeGate` first
  shipped in 4.10.0 with no default; the default became `1d` in 4.15.0; the per-scope value first
  shipped in 4.17.0. On install, a scope's own gate replaces the top-level gate for that scope's
  packages, in both directions. Taking the longest of all values stays at least as strict.
  A metadata 10 lockfile shows that Yarn 4.15 or later wrote it; whether that lets Audit apply
  Yarn's default was decided later: yes, built by #402 ([§10](#10-open-questions)).
- **Linker:** `nodeLinker` and Plug'n'Play are not read (D-7).

**Why.** Each rule keeps Audit at least as strict as the Yarn that will install the project, with
what Audit can read from files it may open.

### D-10 — No fix commands; prose next steps (owner)

**Status (2026-12-21).** Superseded for commands by
[22 Yarn fix commands](22-yarn-commands.md): Yarn 1 and Yarn 4 commands are printed where a
recorded run of real Yarn confirms them (22 D-6 to D-10); the rest keep their reasons.

**Decision.** A Yarn recommendation has its target, its change size and its prose next step, and
no `commands`. The command templates stay keyed on the `npm` and `pnpm` tools, so a Yarn project
gets `template_not_implemented` (`commandNotImpl` in `digest/ids.go`) with no new code; a test
holds it. `audit query release` and the candidate evaluation work for Yarn.
**Verification a later specification needs before any Yarn command is written:** for Yarn 1.22
and one Yarn 4 release, each template (install a declared dependency, refresh in range, remove,
`resolutions` entry) run on a fixture project in a scratch directory with scripts off, showing
that the lockfile moves exactly the named package to the target, that no other resolution
changes, and how each behaves in a workspace member. The result is recorded as confirmations in
the table `digest/commands.go` already reads.
**Why.** A wrong command changes a project. The two Yarn lines differ in almost every command,
and none of them has been run against these templates.

### D-11 — Agent intake binds a Yarn project and holds its recommendations

**Status (2026-12-21).** The binding stands; the hold is superseded by
[22 D-11 to D-13](22-yarn-commands.md#d-11--the-agents-recommendation-gate): a Yarn project on a
confirmed line without a zero-install layout is admitted, `yarn.lock` joins the plan list, and
the rest stay held with a second reason.

**Decision.** The intake accepts a project with exactly one `yarn.lock`: its inventory entry has
the ecosystem `yarn` and the members of D-7; `lockVersions` and the selector reconciliation use
`internal/yarnlock`; the binding roles add `.yarnrc.yml` and `.yarnrc` as registry policy; and
coverage knows the lockfile name. `bun.lock` and competing lockfiles are refused as today.

The Agent does no Yarn work until a later specification verifies Yarn commands (D-10):

- **The recommendation gate** in `recommendations` (`intake/recommendations.go`) does not admit
  `yarn`. A Yarn project's recommendation evidence has status `unsupported`, recovery
  `review_capability` and the reasons `yarn_commands_unverified` followed by the assessment's
  own. Its recommendations are not passed on as work.
- **`validatePlan`** in `agent/internal/control/work.go` keeps its list of `package.json`,
  `package-lock.json` and `pnpm-lock.yaml`. A plan that changes `yarn.lock` without a design is
  refused as a source change, as today. A comment and a test row hold that on purpose.
- The agent's reference page and the user's page name the hold and what lifts it.

**Why.** One unreadable project fails the whole intake today, so a repository with a Yarn
frontend cannot be remediated at all. Binding it lets the npm, pnpm, Python and PHP projects of
that repository proceed. Admitting Yarn at the gate would hand the Agent recommendations that
have no verified command and a lockfile it is not allowed to change.

### D-12 — Saved fields, schemas and their validators

**Decision.** No schema version changes, and nothing is converted. Slice 2 makes every schema
edit but two descriptions of the usage scan, which slice 3 makes with the scan; the Go validator
of a value changes in the slice that first writes it.

| File | Change | Slice |
| --- | --- | ---: |
| `findings.json` | No new field. `ecosystem: "yarn"` becomes an audited value; `tool.name` is `osv-scanner`; `lockfile.path` ends in `yarn.lock`; `scope_rule` is used as it is | 2 |
| `zazzles.audit.v1.schema.json` | The descriptions that list the ecosystems (project `ecosystem`, runtime row `ecosystem`). The runtime row's `ecosystem` enumeration gains `yarn`. The release-age `source` enumeration, which is closed, gains `.yarnrc.yml`, and its description names it | 2 |
| `zazzles.audit.runtime-lifecycle.v1.schema.json` | The same `ecosystem` enumeration gains `yarn`. It is a second copy of the enumeration in the main schema, and both change together | 2 |
| `zazzles.audit.run.v1.schema.json`, `raw/run.json` | One optional key per project, `yarn_declarations`; the ecosystem description. A project of another ecosystem that carries the key is invalid | 2 |
| `Valid` in `report/json.go` | A `failed` project may keep libraries when it is a Yarn project, as Python and PHP may (the cross-check of D-6) | 2 |
| `Valid` in `report/json.go` | A release-age policy is accepted for `NodeEcosystem`, not only for npm and pnpm | 4 |
| `releaseAgeSources` in `model/release_age.go` | Gains `.yarnrc.yml` | 4 |
| `findings.runtimes` | A Yarn project's rows have `ecosystem: "yarn"` and runtime `node` | 4 |
| `projects[].release_age_policy.declared` | No new field or value. `source` may be `.yarnrc.yml`; `state: unknown` also means that Yarn's `npmMinimalAgeGate` could not be read (D-9), beside its pnpm meaning (the pnpm version that supplies the default is unknown). The descriptions of `ReleaseAgePolicy` and its `declared` in `zazzles.audit.v1.schema.json` and its mirror say so | 4; schema descriptions 5 |
| `raw/projects/<n>/declarations.json` (`copy_declarations`), `validYarnRun` in `cli/yarn.go` | A Yarn project also saves the copy declarations npm and pnpm save (public registry, release age); the Yarn run check accepts them. No new field | 4 |
| `remediation.json`, `dependencies.jsonl`, `evidence.json`, comparison files | No new field; `yarn` appears where an ecosystem is named; `comparison_lookup` accepts it | 3, 4 |
| `zazzles.audit.run.v1.schema.json` (`usage_evidence`), `zazzles.audit.usage.v1.schema.json` (top description) | Descriptions only: the usage scan covers npm, pnpm and Yarn projects with affected copies | 3 |
| `sbom.cdx.json` | Yarn components with package URL type `npm` | 2 |
| The Agent's recommendation evidence | One new reason, `yarn_commands_unverified`, with the existing status `unsupported` and recovery `review_capability` | 5 |

Published schemas change only in descriptions, the one optional key and the three enumeration
values. Both readers accept what the writer writes: a saved Yarn bundle is tested through
`audit ingest --raw` and through the Agent's intake. A bundle saved before this change has no
audited Yarn project, so no older bundle changes meaning. A schema that accepts a value one or
two slices before any writer writes it rejects nothing that was valid.

### D-13 — User pages

**Decision.** Each slice documents what it makes true, as what `audit` does, what we recommend
and why ([01 D-13](01-node.md#d-13--the-rules-are-documented-for-users-what-is-recommended-and-why)).

- **Slice 1:** none; nothing a user sees changes.
- **Slice 2** moves Yarn from planned to supported in `docs/audit/rules.md`,
  `reference/rules/discovery.md` (the tool table and the lockfile rules), `how-it-works.md` and
  `guides/running.md`; adds a Yarn section to `reference/rules/ecosystems.md` (formats, scope from
  manifests, unreached copies, private registries, patches, the cross-check, drift, and what is
  not evaluated yet); extends the [OSV-Scanner section](../../../docs/audit/install-tools.md#osv-scanner)
  of `install-tools.md` (OSV-Scanner is the only tool for Yarn, `--all-packages` is needed, Yarn
  need not be installed, how to create a lockfile); and documents `--osv-yarn` and
  `yarn_declarations`.
- **Slice 3** adds one copy per resolution, gaps and compare to the records, query, evidence and
  compare pages.
- **Slice 4** adds resolutions, release age and "no command" to the candidate and planning pages
  and removes the "not evaluated yet" lines.
- **Slice 5** updates the Agent pages with the hold.

Bun stays "planned" on every page.

---

## 5. Agent implementation rules

As [01 §5](01-node.md#5-agent-implementation-rules), with these changes:

- **Branches.** `audit-yarn`, `audit-yarn-run`, `audit-yarn-copies`, `audit-yarn-candidates`,
  `audit-yarn-agent`, in the assigned checkout. No other worktree. Draft PRs. The bottom one
  targets `audit-samples-python` while PR 385 is open and `stage` once it has merged; the lead
  checks which before opening the draft.
- **Scope check.** `go run ./tools/prsize -base <parent-tip>` before each draft is opened and
  after each push. A slice at or over `warn_files_per_pr` is re-planned before it is opened.
- **Coordination.** An Opus lead. Sonnet contributors MAY write the v1 reader, the Berry reader
  and the OSV-Scanner npm reader after phase 0, each owning its files. The lead writes the shared
  helpers and every file two slices touch. Every agent's model is shown.
- **Review.** One independent review per branch, on Fable, its findings and fixes posted on the
  PR, before the next branch is opened.
- **Fixtures.** Lockfiles are written by real Yarn (1.22 and one Yarn 4 release) from synthetic
  manifests, outside the repository, and the fixture README names the versions. An entry real
  Yarn cannot write offline (a private host, an offline mirror, a `git+ssh` source) is a
  hand-edited copy of a written one, and the README says which. No name from a sample application
  enters a fixture or the code.
- **Hard constraints:** the invariants, D-2's helper rule, D-3, the saved-field table and the
  acceptance criteria. **Adaptive:** type and helper names, file splits inside a package, the
  skeleton bodies.

**Halt conditions**, beyond those of 01:

1. OSV-Scanner `2.7.1` lacks `--all-packages`, or its JSON for a `yarn.lock` differs from D-6.
2. OSV-Scanner does not list every registry copy the reader finds, in AC1 or in any fixture
   capture of phase 0: the Yarn-written v1, the npm-written v1, an alias, a private host, a
   patch, or Berry at metadata 6 or 8. The lead reports which entries are missing and the two
   options of D-6; the cross-check is not loosened to pass.
3. OSV-Scanner is not installed. Halt only phase 0 and the real-target run; fixture work continues.
4. A scan would contact a service other than OSV.
5. A golden of an npm, pnpm, Python or PHP project changes.
6. A slice cannot stay under `warn_files_per_pr` without cutting a cohesive change.

---

## 6. Acceptance criteria

Numbers are identifiers and stay with their criterion; AC23 and later were added by the first
review and sit in the slice they belong to.

**Phase 0**

- **AC1 — OSV-Scanner reads the npm-written v1 lockfile (measurement, first).** On the `capital`
  frontend lockfile, OSV-Scanner `2.7.1` with the D-6 flags lists all 1,466 name and version
  pairs the reader finds, and contacts only OSV. [§1.c](#1c-measured-before-drafting-2026-12-20)
  has the drafting measurement; this one uses the reader and is recorded in the run log with the
  command and both counts. A failure is halt condition 2.

**Slice 1**

- **AC2 — v1 reader.** For `v1-basic` and `v1-npm-written`, which lock the same packages, the
  reader returns equal entries: specifiers, name, version, source class, `dependencies` and
  `optionalDependencies`. An entry with several specifiers is one entry. The five specifier rows
  of D-4 split as its table says, and the alias rows give the real package name. Each rejected
  input of D-4 returns its error. (`TestReadV1`, `TestSplitSpecifier`, `TestReadRejects`)
- **AC3 — Berry reader.** For `berry-basic` (metadata 10, as Yarn 4.19.0 writes it) and its
  metadata 8 and metadata 6 copies: registry
  entries, `@workspace:` entries, an optional dependency from `dependenciesMeta`, an optional
  peer, an alias, a `resolution` with `::__archiveUrl=`, whose version has no suffix, and
  `conditions` `os=linux & cpu=x64 & libc=glibc`, which give the platform and the architecture.
  A lockfile with metadata 4, 7 or 9 is read and returns the limit
  `yarn.lock metadata version N is untested`; metadata 3 and 11 are rejected. (`TestReadBerry`)
- **AC24 — Sources.** `v1-sources`: an entry resolved on a private host is a registry copy with
  `Public` false; an entry with no `resolved` is a registry copy with `Public` false and the
  "no resolved URL" limit; a public tarball with Yarn's `#<hash>` fragment is public; a git URL
  and a tarball URL that is not of registry shape are `other`. (`TestSourceClass`)
- **AC6 — Scope, directness and paths.** In `v1-basic` and `berry-basic` a package reached only
  from `devDependencies` is `dev`, one reached from both is `prod`, an optional root counts as
  production, and `--scope prod` omits `dev` records. A copy no root reaches, which the fixture
  has as an installed peer, is `prod`, has no path, and gives the D-7 limit with its count.
  `direct` and the shortest path per member match the fixture's expected table. (`TestYarnScope`)
- **AC7 — Cross-check.** An OSV-Scanner output that omits one locked package gives the D-6
  failure and keeps the records found. Omitting a private-host copy or an unsourced copy fails
  the same way. An output with an extra row for a workspace member or a `link:` entry passes.
  (`TestYarnCrossCheck`)
- **AC8 — Records.** From a captured output: IDs and aliases, severity, `affected` built from
  events, `patched`, `title`, an event that cannot be written leaves `affected` empty, and a
  non-`npm` ecosystem or invalid version fails. (`TestReadNPM`)
- **AC27 — A vulnerable package that is not a registry copy.** An output whose vulnerable row is
  a git dependency of the lockfile gives one record with scope `prod`, no path,
  `directness_unknown` and the D-6 limit; the project is not failed for it. (`TestYarnOtherVulnerable`)

**Slice 2**

- **AC4 — Discovery.** A directory with `yarn.lock` is a `yarn` project with `tool.name`
  `osv-scanner` and its lockfile path. `.yarnrc.yml` or a `yarn@` pin without a lockfile is
  `no_lockfile` with the hint. Competing lockfiles and a pin that names another manager fail as
  today. `bun.lock` stays `unsupported`. (`TestDetectProjects`, `TestDetectYarn`)
- **AC5 — Run.** With a fake `osv-scanner`, each fixture is `audited`; the invocation is exactly
  INVARIANT 1's; the lockfile is saved; one pass with scope `all` is saved for `--scope all` and
  for `--scope prod`. A lockfile changed during the run, exit 127 and unparseable JSON each give
  `failed`; exit 128 with an empty lockfile is `audited`; exit 128 with packages is `failed`.
  (`TestYarnRun`)
- **AC9 — Declarations and replay.** `yarn-declarations.json` is canonical, holds no URL, path or
  git reference (a fixture declares one of each), and `audit ingest --raw` reproduces
  `findings.json` byte for byte with the target removed. `audit ingest --osv-yarn dir=file`
  builds the same findings from a supplied output. (`TestYarnReplay`, `TestYarnIngest`)
- **AC10 — Not Python, and keyed by ecosystem.** A Yarn project and a Python lockfile project in
  one run are each read by their own path, and the run manifest validates with `tool.name`
  `osv-scanner` on both. With a fake `osv-scanner` whose help lacks `--all-packages`, the Python
  project is `audited` and the Yarn project is `failed` with the unverified-flags reason.
  (`TestYarnBesidePython`)
- **AC11 — Workspaces.** `v1-workspaces` and `berry-workspaces`: members listed, a dependency on
  another member is a member link, a member's development root does not make a shared copy `dev`
  when another member needs it in production, and a member lockfile gives the Audit 16 limit.
  (`TestYarnWorkspaces`)
- **AC12 — SBOM and enrichment.** `sbom.cdx.json` lists every registry copy once with a
  `pkg:npm/` URL, a non-affected one and a private one included; enrichment queries OSV with the
  ecosystem `npm`. (`TestSBOMYarn`, `TestEnrichYarn`)
- **AC23 — The whole bundle validates and renders.** `audit run --remediation-facts` on
  `v1-basic` and `berry-basic` writes every file of the bundle, each validates against its
  schema, and `report.html`, `summary.md` and the digest render without an npm or pnpm word for
  the Yarn project. Its copies say `unsupported: ecosystem`, its candidate coverage
  `unsupported (ecosystem)`, and its limits include `runtime lifecycle is not evaluated for Yarn projects yet`
  and `database drivers are not inventoried for Yarn projects yet`. No section is empty without
  one of these statements. (`TestYarnBundleRenders`)
- **AC30 — Drift is stated.** `v1-resolutions`, whose manifest declares one package the lockfile
  lacks: the declaration is in `manifest_drift`, the project has the limit
  `1 package.json declarations are not in yarn.lock`, it stays `audited`, and a stale entry
  that no remaining root reaches is `prod` with the unreached limit. The same for Berry.
  (`TestYarnDrift`)
- **AC18 — Registry settings.** The saved `registry_public` is false for each of: `.yarnrc.yml`
  with `npmRegistryServer` on another host; `npmScopes` with another host; a `.yarnrc` with
  `registry` on another host; `YARN_NPM_REGISTRY_SERVER` set to another host; an unreadable
  `.yarnrc.yml`. It is true with none of them. The declarations file holds no registry URL.
  (`TestYarnRegistry`)
- **AC25 — `packageManager` and `osv-scanner.toml`.** A `yarn@1.22.22` pin beside a Berry
  lockfile, and a `yarn@4.19.0` pin beside a v1 lockfile, each give the D-8 limit and an `audited`
  project. An `osv-scanner.toml` beside the lockfile is copied into the scratch directory beside
  the lockfile copy and named in `limits`; with an output that omits a package, the failure
  reason ends `; osv-scanner.toml may exclude them`. (`TestYarnPackageManager`, `TestYarnScannerConfig`)
- **AC13 — Nothing else moved.** `go test ./audit/... ./agent/... ./internal/...` passes with no
  golden of another ecosystem changed. It holds on every slice.

**Slice 3**

- **AC14 — Copies.** `remediation.json` has `copies: computed` for each fixture; locations are
  `name@version`; two versions of one package are two copies and only the affected one is
  `affected`; a private copy is a copy with `Public` false; with `registry_public` false no Berry copy is
  public, and with it true a Berry `npm:` copy is; members are attributed.
  (`TestYarnCopies`)
- **AC15 — Gaps.** `berry-protocols`: a `portal:`, a `link:`, a git and a `file:` dependency each
  give `unsupported_resolution` and a `partial` assessment; a built-in patch changes nothing; a
  project patch is one copy, not public, with its limit; a patch whose base entry is absent adds
  no node and its edge is `unsupported_resolution`. (`TestYarnProtocols`)
- **AC28 — `defaultProtocol`.** A Berry fixture whose `.yarnrc.yml` sets `defaultProtocol: "workspace:"`
  saves `default_protocol_changed: true`, does not resolve a range without a protocol through
  `name@npm:range`, reports that edge as `missing_snapshot` and has the D-8 limit. Without the
  setting the same lockfile resolves it. (`TestYarnDefaultProtocol`)
- **AC31 — Drift in the assessment.** For the fixture of AC30 the copy assessment is `partial`
  through the drifted edge: `missing_snapshot`, or `overrides_incompletely_captured` when the
  manifest also has a resolution that was not understood (D-5's order). (`TestYarnDrift`)
- **AC20 — Compare.** Two saved runs of a Yarn fixture, before and after one version change,
  compare with copy precision: the cleared copy is `cleared`, an untouched one `left`.
  (`TestCompareYarn`)

**Slice 4**

- **AC16 — Resolutions.** `v1-resolutions`: a bare-name resolution is an override on its copies;
  a parent-path resolution holds candidates with `overrides_incompletely_captured`. The same two
  cases pass for Berry. A `resolutions` field in a member's manifest changes no copy and gives
  the D-8 limit. (`TestYarnResolutions`)
- **AC17 — Candidates and no command.** With saved candidate inputs, a Yarn fixture has candidate
  coverage other than `unsupported`, a recommendation with a target, `command_reason:
  template_not_implemented` and no `commands` on every action; `audit query release` answers for
  it; the digest, summary and HTML report render it. With `registry_public` false no package name
  is sent to the registry and candidates are held as for npm. (`TestYarnRecommendations`)
- **AC26 — Release age.** `npmMinimalAgeGate` of `3d`, `"4320"` and `4320` each give 4,320
  declared minutes with the source `.yarnrc.yml`; `1.5d` gives 2,160; `45s` gives 1; `0` gives
  `disabled`; `-1`, `3D`, `"3 days"` and `abc` are invalid and not treated as absent. A per-scope
  gate longer than the top-level one becomes the declared minimum with its limit. A Berry project
  without the key records `none` with the default limit, and `YARN_NPM_MINIMAL_AGE_GATE` in the
  environment changes nothing. A v1 project records `none` with no limit. (`TestYarnReleaseAge`)
- **AC19 — Runtime and drivers.** A Yarn project has Node lifecycle rows with `ecosystem: "yarn"`,
  its locked database drivers are inventoried, and the two limits of AC23 are gone.
  (`TestYarnRuntime`)

**Slice 5**

- **AC21 — Agent intake.** The intake binds a v1 and a Berry project from a saved bundle, reads
  their locked versions, reconciles selectors and reports no `unsupported` reason for the
  ecosystem in coverage; a repository with `bun.lock` is still refused. (`TestIntakeYarn`)
- **AC29 — Recommendations are held.** For a bound Yarn project whose bundle has recommendations,
  the recommendation evidence has status `unsupported`, recovery `review_capability` and first
  reason `yarn_commands_unverified`, and carries no recommendation or plan; an npm project of the
  same bundle keeps its own. A plan that names `yarn.lock` without a design is refused by
  `validatePlan` with `source changes require design`. (`TestIntakeYarnHeld`, `TestValidatePlan`)

**Real target, after slice 5**

- **AC22 — `capital`.** `audit run --remediation-facts` on the sample at `70c0bfd9`:
  `frontend (yarn)` is `audited` with tool `osv-scanner 2.7.1`; copies are `computed` with 1,466
  locked copies; its limits include the unreached limit of D-7 with the count 21; candidate
  coverage for `frontend` is not `unsupported (ecosystem)`; the SBOM holds the frontend's
  packages; no action of `frontend` has a command; the Agent's intake binds the project and holds
  its recommendations. The run exits 0 without `--fail-on` (it exits 3 today, because `frontend`
  is not audited), and 1 with `--fail-on high` when an advisory meets it. Any other limit that
  leaves a project not `audited` is recorded with its cause, not worked around. A second run with
  `audit ingest --raw` gives the same `findings.json`.

---

## 7. Test strategy

**Fixtures**, one folder each under `audit/testdata/yarn/`: `package.json` (and member manifests),
`yarn.lock`, the trimmed OSV-Scanner output `all.json`, and an `expected.json` table of scope,
directness and paths. Outputs are captured with OSV-Scanner `2.7.1` and trimmed as
`audit/testdata/osv-scanner/README.md` describes.

| Fixture | Holds |
| --- | --- |
| `v1-basic` | Written by Yarn 1.22: several specifiers per entry, bare and quoted fields, an optional dependency, a plain alias and a scoped alias to a scoped package, two versions of one package, a development-only package, an installed peer no root reaches |
| `v1-npm-written` | The same packages, every field quoted and sorted, block names bare |
| `v1-sources` | Hand-edited from `v1-basic`: a private-host tarball, an entry with no `resolved`, a `git+ssh` entry whose specifier has a second `@`, a tarball URL that is not of registry shape |
| `v1-resolutions` | A bare-name and a parent-path resolution; one declaration not in the lockfile |
| `v1-workspaces` | Two members, one depending on the other; a member lockfile; `resolutions` in a member |
| `berry-basic` | Metadata 10 as Yarn 4.19.0 writes it: `npm:` ranges, `dependenciesMeta`, optional peer, `conditions` with `libc=`, a built-in patch, an archive URL on a private host, an installed peer no root reaches; plus metadata 8 and metadata 6 copies |
| `berry-workspaces` | `@workspace:` entries, a `workspace:` range, a nested member |
| `berry-protocols` | A project patch, a patch with no base entry, `portal:`, `link:`, `file:`, a git dependency, an alias, an `__archiveUrl` resolution, resolutions and `.yarnrc.yml` |

**Fake tool.** The inline `osv-scanner` script of `audit/cli/python_test.go`, generalized to take
the lockfile name and the help text; it records its arguments and returns a fixture's output and
exit code.

**Shape.** Reader tests are table-driven over the fixtures, the specifier table and a table of
rejected inputs. Scope, copies and gaps assert against `expected.json`, so a new case is a row.
Release-age forms, registry settings and the two `packageManager` mismatches are each one table.
One CLI test per behavior runs the whole command. Not tested apart: each replaced
`"npm"`/`"pnpm"` check; the helper's own table test and the end-to-end Yarn tests cover them, and
AC13 proves the others did not move. Commands for Yarn have one negative test (AC17). Metadata 4,
5, 7 and 9 share the one "untested" row of AC3.

---

## 8. TDD entry point and execution sequence

**First failing test:** `TestReadV1` on `v1-npm-written`, expecting the entries of `v1-basic`.

**Phase 0 — measure, before code.** Install nothing into the target. Write the results to the run
log and correct this specification through its change log if a fact differs.

1. Confirm the D-6 flags on OSV-Scanner `2.7.1` and run AC1.
2. Capture one output per fixture and compare its rows with the fixture's lockfile by hand:
   halt condition 2 covers every one.
3. Measure whether a package ignore in `osv-scanner.toml` removes the package's row under
   `--all-packages` (D-6).
4. Confirm the open Yarn facts of D-9: the first release with `npmMinimalAgeGate` and its
   default, and the per-scope gate on install.

| Phase | Slice | Work | Green when |
| --- | --- | --- | --- |
| 1 | 1 | Fixtures; `internal/yarnlock` | AC2, AC3, AC24 |
| 2 | 1 | Helpers of D-2; OSV-Scanner npm reader; records with scope and paths; the cross-check | AC6 to AC8, AC27, AC13; review; draft PR |
| 3 | 2 | Discovery; members; the tool check by ecosystem; run | AC4, AC5, AC10 |
| 4 | 2 | Declarations input, replay, ingest, drift, registry capture | AC9, AC11, AC18, AC25, AC30 |
| 5 | 2 | SBOM, enrichment, schemas, rendering, user pages | AC12, AC23, AC13; review; draft PR |
| 6 | 3 | `CopyGraph`; copies; gaps; `defaultProtocol` | AC14, AC15, AC28, AC31 |
| 7 | 3 | Compare; user pages | AC20, AC13; review; draft PR |
| 8 | 4 | Resolutions, release age | AC16, AC26 |
| 9 | 4 | Recommendations, digest, report, query, runtime, drivers, user pages | AC17, AC19, AC13; review; draft PR |
| 10 | 5 | Agent intake and the hold; pages | AC21, AC29, AC13; review; draft PR |
| 11 | — | Real target | AC22 |

```mermaid
sequenceDiagram
    participant A as audit run
    participant R as internal/yarnlock
    participant O as osv-scanner (scratch copy)
    A->>R: yarn.lock and member package.json files
    R-->>A: entries, edges, declarations (or a read error: failed)
    A->>O: scan source --lockfile yarn.lock --all-packages
    O-->>A: packages and vulnerabilities
    A->>A: cross-check, then scope, paths, records
    A->>A: save lockfile, declarations and the one pass; publish
```

### Skeleton: `internal/yarnlock/yarnlock.go`

```go
// Package yarnlock reads yarn.lock in the v1 and the Berry format.
package yarnlock

type Lock struct {
	Format  string   // "v1" or "berry"
	Version int      // 1, or Berry's __metadata.version
	Entries []Entry  // sorted by first descriptor
	Limits  []string // an untested metadata version, entries with no resolved URL
}

type Entry struct {
	Descriptors   []string          // every specifier of the entry, as written
	Name, Version string            // the real package name and its locked version
	Kind          string            // "registry", "workspace", "patch" or "other"
	Member        string            // directory, for a workspace entry
	Base          string            // the descriptor a patch entry patches
	BuiltinPatch  bool
	Source        string            // "public", "private" or "unknown", from the entry alone;
	                                // a Berry npm: entry is "unknown" (D-5, D-9)
	Dependencies  map[string]string // name to range
	Optional      map[string]string
	Peers         map[string]string
	OptionalPeers []string
	Platforms, Architectures []string
}

// Read recognizes the format strictly and returns an error for anything else.
func Read(data []byte) (Lock, error)

// SplitSpecifier splits at the first "@" after index 0.
func SplitSpecifier(spec string) (name, selector string)

// Declarations is the canonical content of yarn-declarations.json.
type Declarations struct {
	Members                []Member          `json:"members"`
	Resolutions            map[string]string `json:"resolutions,omitempty"`
	ResolutionsIncomplete  bool              `json:"resolutions_incomplete,omitempty"`
	DefaultProtocolChanged bool              `json:"default_protocol_changed,omitempty"`
	RegistryPublic         bool              `json:"registry_public"`
}

// Resolve returns the entry a dependency resolves to, or the reason it is a gap.
func (l Lock) Resolve(name, selector string, d Declarations) (entry int, reason string)
```

### Skeleton: `audit/internal/parse/yarn/`

```go
// Libraries joins OSV-Scanner's records with the lockfile graph and cross-checks them.
func Libraries(raw, lock, declarations []byte, scope string) ([]model.Library, []string, error)

// Inventory lists every registry copy with its scope, for the SBOM, freshness and drivers.
func Inventory(lock, declarations []byte, scope string) ([]model.LockedPackage, error)

// CopyGraph builds the keyed copy graph (slice 3).
func CopyGraph(lock, declarations []byte) (facts.Graph, error)
```

---

## 9. Definition of done

- [x] Phase 0 results are in the run log, and any corrected fact is in the change log.
- [ ] AC1 to AC31 each have their test or command and its result in the acceptance record.
- [x] `go vet`, `CGO_ENABLED=0 go build ./audit/...` and `go test -race ./audit/... ./agent/... ./internal/...` pass on each branch.
- [ ] Only changed Go files are formatted; `doc-check` passes on changed pages.
- [x] `tools/prsize` reports each slice under `warn_files_per_pr`, against its pinned base.
- [ ] Each draft PR has its independent review and the fixes as comments.
- [ ] The series index row, the implementation plan and `sca-design.md` state what merged.
- [ ] Each limit this specification names and does not fix (fix commands and the Agent's hold,
      Bun, peers, local protocols, `npmPreapprovedPackages`, Yarn's default release age (done
      by #402, 2026-12-21), the
      environment gate) has a Feature issue linked from its PR.

## 10. Open questions

None blocks implementation. The lead defaults of §4 stand unless the owner revises them. The
three most likely to be revised: the fail-closed cross-check when `osv-scanner.toml` excludes a
package (D-6); taking the longest per-scope release age for every package (D-9); and not applying
Yarn's own default release age (D-9, decided below).

Raised by phase 0, for slice 4: a Berry lockfile at metadata 10 was written by Yarn 4.15 or later,
whose default gate is 1,440 minutes. Should a metadata 10 lockfile without `npmMinimalAgeGate`
record Yarn's default instead of `none`? It is stricter and matches the Yarn that wrote the file,
but a later install may use another Yarn.

**Owner decision (2026-12-21): apply Yarn's default** when the project pins Yarn 4.15 or later
(`packageManager` in the root `package.json`, or `yarnPath` in `.yarnrc.yml`) or the lockfile is
metadata 10 or later; a pin to an earlier Yarn keeps `none`. The recorded source says which
evidence applied it. It is never laxer than the Yarn that wrote the file, unless a readable pin
names an earlier Yarn, and an older Yarn at
install only makes Audit stricter. This specification ships `none` with the limit; issue #402
builds the change. Built 2026-12-21 on `audit-yarn-default-age` (D-9).

Raised by slice 5 review r1 (2026-12-21): **a held Yarn project's affected copies stay in the
signed objective.** The intake puts every project's associations in `Keys`, so `init` needs a
path grant for each Yarn target, `verify` can clear the npm, pnpm, Python and PHP targets, and
`finish` is refused while a Yarn association remains: a repository with an affected Yarn project
cannot reach `finish` or `observed_zero` until the hold lifts. D-11's reason ("lets the npm,
pnpm, Python and PHP projects of that repository proceed") holds for planning and verification,
not for finishing. Two answers:

- **Keep the targets in the objective** (current behaviour, as every other hold does: the
  evaluator-mismatch and `unsupported_assessment` holds also leave their associations in it).
  The run stays open and its outcome lists the Yarn associations. Documented in the Agent's
  `recommendations.md` and `running-a-remediation.md`.
- **Leave held targets out of the bounded objective and the `finish` residual check** while
  still reporting them, so the other projects' work can finish. This needs a place in the signed
  record and the outcome that names held targets (a new saved field or outcome value), which D-12
  does not list, so it is not built until the owner decides.

**Owner decision (2026-12-21): keep the targets in the objective.** `finish` keeps its meaning:
nothing in the objective is still affected, and a capital-style frontend keeps critical and
high copies. No saved field is added. The hold is lifted by verifying Yarn commands and admitting
Yarn at the gate (issue #397), not by narrowing the objective.

## 11. Run log protocol

`.zazz/ephemeral/audit-yarn-run-log.md`, local and append-only: phase 0 measurements with their
commands, phase completions with commit and test result, deviations, files added under the D-2
substitution rule, and the model of each agent. Evidence of the real-target run stays with the
session's test findings, outside the repository.

## 12. Agent implementation prompt

```text
You are the Opus lead for Dependency Audit 06 (Yarn).
Checkout: the assigned audit-reports-refined worktree. Verify pwd, branch, status and
`git worktree list` first. Branch for slice 1: audit-yarn. Its base is audit-samples-python while
PR 385 is open, and stage once it has merged; check which.

Read .zazz/specifications/audit/06-yarn.md end to end, then its §1 reading for the phase at hand.
Load the skill spec-driven. Keep the run log named in §11.

Order: phase 0 measurements (halt conditions 1 to 4 apply), then the phases of §8 test-first.
Each slice ends with the scope count, an independent Fable review with fixes, and a draft PR.
Only then cut the next branch: audit-yarn-run, audit-yarn-copies, audit-yarn-candidates,
audit-yarn-agent. Run AC22 last.

Rules that do not bend: the invariants of §2; Yarn joins through the helpers of D-2 and no Yarn
copy of an existing function; paths and tool checks are chosen by ecosystem (D-3); no registry
copy is dropped before the cross-check; no fix command for Yarn and no Yarn work by the Agent; no
golden of another ecosystem changes; no absolute path and no sample name in code, fixtures or
tracked documents; no merge, no push to stage.

You MAY give the v1 reader, the Berry reader and the OSV-Scanner npm reader to Sonnet contributors
with disjoint files. Pass an explicit model to every agent, begin its description with the model,
and show an agent, role and model table when you start agents and in every report.

Verifier (fresh context, Fable): "Check branch <name> against
.zazz/specifications/audit/06-yarn.md. For each acceptance criterion of its slice, run the named
test and say pass or fail with the output. Then look for: a Yarn-only copy of an existing
function, an npm/pnpm check that Yarn should have joined and did not, a saved field, enumeration
value or reason code not in D-12, a path where a Yarn project reaches Python code or a Python
project needs --all-packages, a locked package that is in neither a record, the SBOM nor a limit,
and any way a lockfile the reader misreads ends as a clean result. Report findings with file and
line."

Deliver: five draft PRs with passing tests, the acceptance record in this specification's change
log, and the run log.
```

## 13. Implementation and review change log

2026-12-20 — Drafted.

2026-12-20 — Review r1 of the draft, before any code. Changed:

- **Reader.** Specifiers split at the first `@` after index 0 (D-4). Berry: `::__archiveUrl=`,
  `libc=` conditions, `resolutions` from the root only.
- **Sources.** A v1 copy on a private registry or with no `resolved` is a node with `Public`
  false, not dropped (D-5, invariant 2). Berry's `Public` comes from the saved registry settings.
- **Unreached copies.** The claim that peers are always reached was wrong: `capital` has 21
  unreached copies. They stay `prod` with a named limit (D-7).
- **Keys by ecosystem.** The lockfile name, the tool check, the required flags and the invocation
  (D-3).
- **Cross-check.** Compares reader copies and vulnerable rows only; states the
  `osv-scanner.toml` rule; the halt covers every fixture capture and names two options (D-6).
- **Agent.** The intake binds a Yarn project and holds its recommendations (D-11).
- **Schemas.** Every enumeration and validator that changes is listed with its slice (D-12).
- **Slices.** Five, each recounted from its file table. The first changes nothing a user sees;
  the second ships detection with a bundle that validates, renders and states its limits.
- **Settings.** `npmMinimalAgeGate` forms measured on Yarn `4.19.0` (§1.c, D-9).
- **Measured.** OSV-Scanner `2.7.1` on the `capital` lockfile (§1.c).
- **Criteria.** AC23 to AC31 added; AC3, AC6, AC7, AC10, AC15, AC16, AC18 and AC22 extended.

2026-12-20 — Phase 0 and slice 1 (readers and helpers), on `audit-yarn`. Facts measured in phase 0
that differ from the draft, corrected in place:

- **Berry metadata versions** ([§1.c](#1c-measured-before-drafting-2026-12-20), D-4, AC3, §7).
  Yarn 4.19.0 writes `__metadata.version: 10`; 4.14 writes 9 and 4.0 to 4.13 write 8, with one
  grammar. The reader accepts 4 to 10 and tests 6, 8 and 10; 3 and 11 are rejected.
- **Git rows** (D-6). OSV-Scanner reports a git dependency as a `GIT` row named by its URL with
  its commit. Only vulnerable rows are checked as records; a vulnerable `GIT` row is matched to
  its lockfile entry by commit, which names the record (AC27).
- **Ranges** (D-6). `affected` also writes `last_affected` as `<=`; `patched` is `>=fixed` of the
  interval that holds the locked version; one OSV group is one advisory.
- **Release age** (D-9). Key since Yarn 4.10.0, default `1d` since 4.15.0, per-scope value since
  4.17.0; a scope's gate replaces the top-level one on install. The metadata 10 question is in
  §10.
- **`osv-scanner.toml`.** A package ignore removes the row under `--all-packages`; an ignored
  vulnerability keeps it. D-6 stands.

Slice 1 adds `internal/yarnlock`, the D-2 helpers (`audit/internal/model/ecosystems.go`, called by
nothing yet), the OSV-Scanner npm reader `ReadNPM` (sharing the envelope and advisory decoding with
the Python reader) and `audit/internal/parse/yarn` (`Libraries`, `Inventory` and the cross-check
error `NotExamined`). One file outside the slice table: `audit/cli/safety_test.go`, whose list of
shared packages Audit may import gains `internal/yarnlock` (D-4). `osvscanner_test.go` needed no
change. A record's `fix` is not set yet: pnpm's `fixFor` moves to a shared helper in slice 2, where
records first reach `findings.json`, rather than being copied. Counted files: 20 for the slice,
plus `docs/audit/install-tools.md` from an earlier commit on the branch.

Acceptance record, slice 1 (2026-12-20):

| AC | Evidence | Result |
| --- | --- | --- |
| AC1 | OSV-Scanner 2.7.1 on a scratch copy of the AC1 lockfile: 1,466 rows, exit 1, one peer address (OSV's front end). The reader: 1,502 entries, all public registry copies, 1,466 name and version pairs; none missing, none extra. With its manifest: 75 copies production, 1,370 development, 21 unreached, 95 records, no cross-check failure | pass |
| AC2 | `TestReadV1`, `TestReadV1Forms`, `TestSplitSpecifier`, `TestReadRejects` | pass |
| AC3 | `TestReadBerry`, `TestReadBerryMetadata`, `TestConditions`, `TestBerryKinds` | pass |
| AC24 | `TestSourceClass` | pass |
| AC6 | `TestYarnScope`: v1-basic, v1-npm-written and berry-basic at metadata 10, 8 and 6 against `expected.json` | pass |
| AC7 | `TestYarnCrossCheck` | pass |
| AC8 | `TestReadNPM`, `TestReadNPMRanges`, `TestReadNPMRejects`, `TestReadNPMGroups` | pass |
| AC27 | `TestYarnOtherVulnerable` | pass |
| AC13 | `go test -race ./internal/... ./audit/... ./agent/...`, `go vet ./...`, `go build ./...`, `CGO_ENABLED=0 go build ./audit/...`; no golden changed | pass |
| — | `TestDeclarations`, `TestResolve`, `TestNodeEcosystems`, `TestYarnReadFailure` | pass |

2026-12-20 — Slice 1 review r1 (Fable verifier, fresh context). Every slice 1 criterion passed; no
blocker. Four should-fix findings and six nits, all addressed:

- **Path count.** A package declared twice by one member (in `dependencies` and
  `devDependencies`) counted two routes. Roots are now one per name and copy
  (`TestYarnPathCountDeclaredTwice`).
- **Entries that are no copy.** A git, file, link or unrecognized-URL entry, and a patch without
  its base, was in no record, inventory row or limit. It now adds the D-5 limit above
  (`TestYarnUnlisted`).
- **Versions.** Every registry entry must lock a semantic version, or the lockfile cannot be read
  (D-4; `TestReadRejects`).
- **Berry strictness.** A second YAML document and a second `__metadata` are rejected, and so is
  a key whose descriptors are joined by a comma with no space (`TestReadRejects`).
- **v1 strictness.** One entry whose specifiers name two packages, a specifier with no range, a
  scalar `dependencies` field and a field after a blank line are rejected (`TestReadRejects`).
- **Key and tarball name differ.** Still fails closed by the cross-check; the reason now ends
  `; N of them resolve to a package other than the name in yarn.lock` (`TestYarnRenamedKey`).
- **OSV events.** SEMVER events are ordered by version before they are read, as OSV evaluates
  them (`TestReadNPMRanges`). `patched` is documented as D-6's lower bound, not the safe set: the
  shared fix helper of slice 2 chooses against `affected`.
- **One commit check.** `yarnlock.ValidCommit` serves the reader and the npm reader.
- **Not changed:** `Inventory` marks a copy direct only from the requested scope's roots, as
  pnpm's `Inventory` does.

2026-12-20 — Slice 2 (detect, run, replay and render), on `audit-yarn-run`. A directory with
`yarn.lock` is now a `yarn` project read by OSV-Scanner with `--all-packages`; the run saves the
lockfile, one pass with scope `all` and `yarn-declarations.json`; replay, `ingest --raw` and
`ingest --osv-yarn` rebuild the records from those files; the SBOM, enrichment, schemas, report
and user pages know Yarn. Four new fixtures (`v1-resolutions`, `v1-workspaces`,
`berry-workspaces`, `berry-resolutions`) were written by real Yarn and captured with OSV-Scanner
2.7.1; every registry copy has a row (no halt 2). No golden of another ecosystem changed.
Departures and choices, with reasons:

- **Shared fix helper.** pnpm's `fixFor` moved to `model.NodeFix` (a D-2 helper), which picks the
  highest exact `patched` minimum and leaves unresolved any advisory whose `affected` range still
  holds that target. pnpm calls it with the same matcher; its goldens did not change.
- **Files outside the table:** `audit/internal/model/ecosystems.go` and its test (`NodeFix`);
  `audit/internal/parse/pnpm/pnpm.go` (calls it) and `copies.go` (`CopySelector` exported, the
  rule D-8 applies to saved ranges); `audit/cli/copy_evidence.go`, which writes the companion
  entry of a Yarn project so its copies read `unsupported: ecosystem` instead of
  `no companion`. That one replaces `audit/internal/digest/header.go`, which needed no change:
  the digest already names `package.json` and states no release age outside npm and pnpm.
  `audit/cli/replay.go` needed no change either; replay goes through `normalize` in
  `manifest.go`.
- **The affected-copies unit text.** The run evidence defines the unit `affected_copies` as
  copies `(npm, pnpm)` for the whole bundle. It is not about the Yarn project and changing it
  would change every npm and pnpm golden (invariant 5), so it stays; `TestYarnBundleRenders`
  ignores that one definition and finds no other npm or pnpm word.
- **Pin-only manifests.** A `package.json` holding only a `yarn@` pin and no dependency field is
  not a Node project, as for npm and pnpm today; a `.yarnrc.yml` alone is one. AC4's pin case
  is tested with a manifest that declares a dependency.
- **Limits computed in slice 2.** D-8's `resolutions in a workspace member are not applied by Yarn`
  and `.yarnrc.yml changes defaultProtocol; ranges without a protocol are not resolved` are
  stated now, from the saved declarations, as are drift and the `packageManager` limit. A
  `.yarnrc.yml` that cannot be read counts as a changed protocol and a non-public registry.
- **Registry settings.** The public registry for Yarn's own settings is `registry.npmjs.org` or
  `registry.yarnpkg.com`; any other key whose name mentions a registry, and `YARN_RC_FILENAME`,
  is not public. npm's rules are unchanged. AC18 is tested twice: the settings in
  `freshness.TestYarnRegistry`, the saved field in `TestYarnRegistrySaved`.
- **Bun.** A `bun@` pin or `bun.lock` keeps `unsupported`, with the reason
  `Bun is not supported yet` instead of naming specification 06.
- **Counted files:** 43 (32 code and schema files, 9 user pages, the architecture page and this
  specification); the schema copies in `docs/audit/schema/` are mirrors and the fixtures count
  apart.

Acceptance record, slice 2 (2026-12-20):

| AC | Evidence | Result |
| --- | --- | --- |
| AC4 | `TestDetectProjects`, `TestDetectYarn`, `TestYarnMembersFailClosed`, `TestPrepareYarn` | pass |
| AC5 | `TestYarnRun` (eight fixtures, `--scope all` and `prod`), `TestYarnRunFailures` | pass |
| AC9 | `TestYarnReplay`, `TestYarnIngest`, `TestYarnDeclarationsCanonical` | pass |
| AC10 | `TestYarnBesidePython`, `TestOSVScannerCheckByEcosystem` | pass |
| AC11 | `TestYarnWorkspaces` | pass |
| AC12 | `TestSBOMYarn`, `TestEnrichYarn` | pass |
| AC18 | `TestYarnRegistry` (freshness), `TestYarnRegistrySaved` | pass |
| AC23 | `TestYarnBundleRenders`, `TestSafeYarnProject` | pass |
| AC25 | `TestYarnPackageManager`, `TestYarnScannerConfig` | pass |
| AC30 | `TestYarnDrift` (v1 and Berry) | pass |
| AC13 | `go test -race ./internal/... ./audit/... ./agent/...`, `go vet ./...`, `go build ./...`, `CGO_ENABLED=0 go build ./audit/...`, `go test ./tools/docguard ./tools/mdlint`; no golden changed | pass |
| — | `TestNodeFix`, `TestYarnDefaultProtocol` | pass |

2026-12-20 — Slice 2 review r1 (Fable verifier, fresh context). Sixteen findings; fifteen fixed,
one deferred. Each fix has a regression test written first:

- **1. Raw names in `yarn-declarations.json`.** A dependency key that is not a package name is
  not saved and is counted in the limit
  `N package.json dependency names are not package names; they are not read`; a member name that
  is not one is omitted; a saved file holding either, or such a `resolutions` key, is invalid
  (D-8; `TestYarnDeclarationsCanonical`).
- **2. `--package-freshness` was silent for Yarn.** The project gets the limit
  `package freshness is not evaluated for Yarn projects yet` (from the saved run options, so
  replay rebuilds it) and a maintenance entry whose notice says the same in the Runtime &
  platform tab (`TestYarnPackageFreshness`). Slice 4 removes it with the runtime and driver limits.
- **3. "Version to patch" per package name.** A record whose `patched` is per locked version
  (OSV-Scanner's, `model.PerVersionPatched`) adds its own audit-tool statement, and when one
  name's copies differ each statement names its versions (`TestYarnBundleRenders`). Departure:
  the review assumed pnpm's values are advisory-wide; `pnpm/vuln-nextjs` shows `next 13.4.19` and
  `15.0.4` with different ranges, so splitting for every record would change that golden
  (invariant 5). pnpm records keep the first-occurrence line.
- **4. Yarn settings gated npm and pnpm.** `freshness.PublicRegistryFor(project, ecosystem)`
  reads `.yarnrc`, `.yarnrc.yml` and `YARN_*` only for a Yarn project; `PublicRegistryDefaults`
  is the npm and pnpm check as before slice 2 (`TestYarnSettingsIgnoredForNPM`, D-9).
- **5. `NodeFix` never raised the target.** For per-version records, a target inside an
  advisory's affected interval is raised to that interval's exclusive end and checked again,
  bounded by the number of affected intervals (at least the number of advisories); `<=X`, an
  open end or an unparsable interval leaves the advisory unresolved. pnpm records get exactly
  the old `fixFor` result (`TestNodeFix`, `TestNodeFixPNPMUnchanged`).
- **6. Pin-only wording.** `discovery.md` says a `yarn@` pin without `yarn.lock` is a
  `no_lockfile` project only in a `package.json` that declares dependencies or workspaces.
- **7. `audit tools`.** A second row, `osv-scanner (yarn)`, uses the run's Yarn check; its flag
  failure names `--all-packages` (`TestYarnTools`). The Python row is unchanged; the fake
  OSV-Scanner's default help gains `--all-packages` (2.7.1 has it) and `TestToolsOSVScanner`
  counts the extra check. No golden changed.
- **8. Parallel validator.** `validDeclaration` keys the lockfile name by `NodeLockName` and checks
  a Yarn project's lockfile, workspaces and passes with npm's and pnpm's; `validYarnRun` keeps
  the tool, scope rule and declarations input. `safeProject` keys the lockfile and tool by
  ecosystem (`TestYarnManifestValidation`, `TestSafeYarnProject`).
- **9. Python words in Yarn reasons.** The shared invocation names Yarn for a Yarn project;
  Python's text is unchanged (`TestYarnScratchWording`).
- **10. Unreadable `.yarnrc.yml`.** `defaultProtocol` is read from the same files as the registry
  check and `YARN_DEFAULT_PROTOCOL`, nearest winning; an unreadable file keeps the lookup off with
  the limit `.yarnrc.yml could not be read; defaultProtocol is not known`. No new saved field
  (D-8; `TestYarnDefaultProtocol`).
- **11. Non-numeric pins.** `yarn@^4`, `yarn@berry` and `yarn@` add
  `packageManager pins Yarn without an exact version; the Yarn line is not known`
  (`TestYarnPackageManager`).
- **12. Yarn member lockfile.** `model.NodeLockEcosystem` names the manager of a member lockfile,
  and a member `yarn.lock` lists the member's declarations it does not resolve in
  `declared_not_locked` (`TestYarnMemberLockDrift`, `TestNodeEcosystems`).
- **13. Stale link text** in `reasons.md`.
- **14. Deferred to slice 3:** the bundle-wide affected-copies unit `(npm, pnpm)`.
- **15. Members not cross-checked on replay.** A declarations file whose members are not the
  project's `workspaces` fails the replay as other tampering does (`TestYarnReplayMembers`).
- **16. `.yarnrc.yml` presence.** Only a regular file marks a Yarn project (`TestDetectYarn`).

2026-12-20 — Slice 3 (copies and compare) implemented on `audit-yarn-copies`, stacked on slice 2.

- **Copy graph.** `parse/yarn.CopyGraph` builds one node per `name@version`, member nodes with
  pnpm's `importer:` prefix (so the evidence and member readers need no Yarn case), root and
  entry edges from the declarations, and the D-5 gap reasons. A copy no declared root reaches is
  an inventory node with production scope (D-7), so the assessment stays `computed` when nothing
  else is missing. The exact map comes from the OSV-Scanner records by name and version; the
  npm range matcher decides the rest. `yarn.go` now records each resolved link once and derives
  scope, roots and edges from it, so the scope reader and the copy graph cannot disagree.
- **Bound Berry descriptors (departure, outside the slice table).** Yarn 4.19.0 writes a
  `file:`, `link:`, `portal:` or relative `patch:` key with `::locator=<parent>`, which the parent's
  bare range does not name. `internal/yarnlock` now also indexes such a key by its bare
  descriptor when exactly one parent binds it; two parents binding one bare range resolve
  neither (`TestResolve`, `TestResolveBoundAmbiguous`). Without it AC15's local and patch edges
  were `missing_snapshot`.
- **Joining through D-2.** `readNodeGraph` is the one reader by manager; `copy_evidence.go`,
  `query_copies.go`, `query_evidence.go`, `member_selection.go`, `usage_evidence.go`,
  `compare.go`, `digest_output.go`, the evidence package and the comparator use
  `model.NodeEcosystem` where Yarn must join. `nodeCopies` keeps its npm and pnpm meaning for copy
  declarations, release age and the release query (slice 4). `compare_capture.go` captures
  `yarn.lock`, `.yarnrc.yml` and `.yarnrc`. `query_bundle.go` reads the saved
  `yarn-declarations.json` with the other raw inputs (outside the table: without it `compare`
  and the queries had no Yarn graph).
- **Candidates stay `unsupported (ecosystem)`.** With copies computed, the companion's candidate
  entry for a Yarn project says so, and the digest's run conditions read
  `Candidate evaluation: unsupported (ecosystem)` instead of `limited: legacy_evaluator`
  (`digest/header.go`, a slice 4 file, one case). Slice 4 removes both.
- **Evidence.** The affected-copies unit reads `(npm, pnpm, yarn)` only in a bundle with a Yarn
  project; every other bundle's text is unchanged (review r1 finding 14). A Yarn lock is
  checked against the ranges the copy graph keeps (`declared.go` reads no Yarn lock), and a root
  `resolutions` name is an override, so a resolved edge is unchecked rather than
  `range_unsatisfied` (`query_evidence.go`). `comparison_lookup.go` accepts `@yarn`.
- **Usage scan.** A Yarn project with affected copies is scanned like npm and pnpm; the
  description of `usage.json` and of `usage_evidence` names Yarn (schemas and mirrors, wording
  only).
- **AC31 (departure).** The AC30 fixtures also hold the parent-path resolution
  `mkdirp/minimist`, which Audit does not apply, so by D-5 the drifted declaration's edge is
  `overrides_incompletely_captured`, not `missing_snapshot`. `TestYarnDriftGraph` proves both:
  `missing_snapshot` when the resolutions are complete, `overrides_incompletely_captured` with
  the fixture as written; the run's assessment is `partial` with that reason.
- **AC20 wording (departure).** The comparator's outcome for an untouched copy is `remaining`;
  the criterion's `left` is the digest's word. Yarn release age is not captured until slice 4,
  so `release_evidence` coverage is `unavailable`, which is true.
- **Fixture.** `berry-protocols` (Yarn 4.19.0; hand edits in `audit/testdata/yarn/README.md`):
  OSV-Scanner 2.7.1 listed every registry copy (11 rows), so halt 2 did not apply.

Acceptance record, slice 3 (2026-12-20):

| AC | Evidence | Result |
| --- | --- | --- |
| AC14 | `parse/yarn.TestYarnCopies`, `TestYarnCopyMembers`; `cli.TestYarnCopies` (seven fixtures, queries), `TestYarnMemberSelection`, `TestYarnBundleRenders` | pass |
| AC15 | `parse/yarn.TestYarnProtocols`, `cli.TestYarnProtocolCopies`, `yarnlock.TestResolve` | pass |
| AC28 | `parse/yarn.TestYarnDefaultProtocolGraph`, `cli.TestYarnDefaultProtocol` | pass |
| AC31 | `parse/yarn.TestYarnDriftGraph`, `cli.TestYarnDriftCopies` | pass (reason per the departure above) |
| AC20 | `cli.TestCompareYarn` (two saved runs), `compare.TestCompareYarnCopies` | pass |
| AC13 | `go test -race ./internal/... ./audit/... ./agent/...`, `go vet ./...`, `go build ./...`, `CGO_ENABLED=0 go build ./audit/...`, `go test ./tools/docguard ./tools/mdlint`; no golden changed | pass |
| — | `evidence.TestEvidenceYarn`, `parse/yarn.TestYarnUsageFacts`, `yarnlock.TestResolveBoundAmbiguous` | pass |

2026-12-20 — Slice 3 review r1 (independent review), fixed on `audit-yarn-copies`.

- **1. A relative range bound by two parents (should-fix).** Yarn 4.19.0 writes one key per
  declarer for a `link:`, `file:`, `portal:` or relative `patch:` range, `::locator=` naming the
  declarer URL-escaped (`a%40workspace%3Apackages%2Fa`, `%40scope%2Fb%40workspace%3Apackages%2Fb`,
  root `name%40workspace%3A.`; measured in a scratch project). Two members declaring the same range
  made every such edge `missing_snapshot`, left the patched copy unattributed and listed all of
  them in `manifest_drift`. `yarnlock.Lock.Resolve` now takes the declarer's locator
  (`Member.Locator`, `Entry.Resolution`) and matches the key's unescaped locator exactly; with no
  locator (a member whose name was not kept) the earlier rule applies. The copy graph and
  `yarnDrift` pass it, so the link edges are `unsupported_resolution`, the patch edges reach the
  base copy, `minimist@1.2.5` is attributed to both members, and nothing is drift. D-5's edge
  lookup states the rule. New fixture `berry-two-parents`, written by Yarn 4.19.0
  (`yarnlock.TestResolveBoundAmbiguous`, `TestResolveTwoParents`; `parse/yarn.TestYarnTwoParentsGraph`;
  `cli.TestYarnTwoParents`, which checks `manifest_drift` is empty).
- **2. Install-script guard for Yarn (should-fix).** `usage.InstalledPackage` reads the bin names
  and a `preinstall`, `install` or `postinstall` script from one installed `package.json`;
  `InstalledBins` is now that read's bins, so pnpm is unchanged. `yarn.UsageFacts` sets
  `InstallScript` from it; an unreadable package stays `bin_unknown`. A `scripts` field that is
  not an object counts as a script (`usage.TestInstalledPackage`, `parse/yarn.TestYarnUsageFacts`,
  `cli.TestYarnUsageInstallScript`).
- **3. AC31 text.** D-8 and AC31 name the drifted edge's reason as D-5 orders it:
  `missing_snapshot`, or `overrides_incompletely_captured` with a resolution not understood.
- **4. Alias edge counted as an override.** For a Yarn project the consistency check keys an
  override on the declared name, as Yarn matches a resolution, so `my-ms: npm:ms@2.0.0` with
  `resolutions: {ms: 2.1.3}` is `alias_spec`. npm and pnpm keep keying on the resolved package
  (`evidence.TestEvidenceYarn`; `TestEvidenceGraphConsistency` pins npm's alias-target override).
- **5. User pages.** `ecosystems.md`: an unreached copy names no member; a relative range is
  followed to the declarer's entry; where Yarn's bins and install scripts come from.
  `compare.md`: an unreached copy's `unattributed>name@version` anchor is never matched by anchor,
  only by shared lineage. `recommendations.md` and `terms.md` include Yarn for the usage scan
  and copies.
- **6. D-12** lists the two usage-scan schema descriptions of slice 3.
- **7. `compare.TestCompareYarnCopies`** leaves the node ecosystem empty, as `yarn.CopyGraph` does.

No golden or saved-bundle replay of npm, pnpm, Python or PHP changed.

2026-12-20 — Slice 4, candidates, settings and runtime, on `audit-yarn-candidates`.

A Yarn project now goes through the npm and pnpm path for copies, candidates, recommendations,
release age, runtime, drivers and package freshness, joined through `NodeEcosystem` and
`KeyedLayout` (D-2); no Yarn copy of an existing function was added. The slice 2 limits for
runtime, drivers and freshness and the slice 3 stand-ins (`unsupported (ecosystem)` in
`deriveCopies` and the digest header) are removed.

Lead decisions:

- **An unreached copy stays visible.** A Yarn copy no declared root reaches is inventory-only in
  a keyed layout. It does not get the `published-fix` plan that a Python pin gets, and no release
  is looked up for it: its one `range-refresh` result is `unknown` with `selectors_unavailable`,
  the assessment is `unknown`, and no recommendation or plan counts it as planned or cleared
  (`facts.candidateSearch.publishedFix`; `TestYarnUnreachedCopy`, an affected unreached
  `minimist@1.2.5` in v1 and Berry).
- **Resolutions bind the declared name.** A Yarn resolution becomes an override on the copies an
  edge of that name reaches, so `{ms: 2.1.3}` does not override `my-ms: npm:ms@2.0.0`; npm and
  pnpm still key on the package name. The recommendation graph verifies the override against
  the resolution of its selector, which is the same check for npm. D-8 is amended
  (`TestYarnResolutions`, the alias case).
- **D-2 kept.** The command templates stay keyed on the npm and pnpm tools; a Yarn project's
  tool, `osv-scanner`, gets `template_not_implemented` with no new code (`TestYarnNoCommand`).

Departures:

- **Copy declarations for Yarn.** Yarn now saves the npm and pnpm copy declarations
  (`declarations.json`: public registry, release age), and `validYarnRun` accepts them; D-12 gains
  the row. Yarn's own declarations (`yarn-declarations.json`) still hold the resolutions; the
  helper `nodeOverrides` in `copy_evidence.go` reads either, so the planned
  `recommendation_node_overrides.go` was not needed.
- **Release-age limits are stated when the lockfile is saved.** The copy declarations are written
  after the findings are normalized, so a limit added there reached the replay and not the first
  run. `prepareYarn` reads the gate for its limits; the copy declarations save the policy.
- **A gate outside the repository.** A `.yarnrc.yml` outside the target that sets
  `npmMinimalAgeGate` is not read, as Audit 12 reads no user `.npmrc`; it adds the limit
  `npmMinimalAgeGate is set in a .yarnrc.yml outside the repository; it is not read`.
- **An invalid gate is `unknown`** (`declared unknown`, source `unknown`) with the limit
  `.yarnrc.yml npmMinimalAgeGate could not be read; the release age is not known`, so it is never
  read as absent. A positive value below one minute rounds up to one; a value above Audit 12's cap
  is invalid.
- **The Python and PHP freshness notice is unchanged.** It still reads
  `Package freshness covers npm and pnpm.`; changing it would move Python and PHP goldens
  (invariant 5). The user pages say freshness covers Yarn.
  *Amended 2026-12-21:* #453 changed the notice to `Package freshness covers npm, pnpm and Yarn.`;
  no golden moved (only `cli.TestMaintenanceRuntimeRowsPythonPHP` pins it).
- **`yarn.lock` records no `engines`.** A Yarn project's lock-wide runtime impact is not read
  (`nodeLockRequirements` returns none); the root `engines.node` and the registry's `engines`
  still apply.
- **Files outside the §3 table.** `cli/copy_evidence.go` (the Yarn branch joins the common copy
  path; `nodeExact`, `nodeOverrides`), `cli/yarn.go` (limits, `validYarnRun`), `cli/ingest.go`
  (the copy-declarations validator, and one call), `cli/run.go` (one call) and `cli/platform.go`
  (drivers read the saved Yarn declarations); tests `cli/yarn_copies_test.go` (candidates are
  evaluated; compare's release evidence is complete), `cli/yarn_replay_test.go` (the stand-ins
  are gone; the release source "npm registry" is not another manager), `platform/inventory_test.go`
  (a Yarn row). User pages beyond D-13's three, each a statement this slice made false:
  `ecosystems.md`, `how-it-works.md`, `compare.md`, `query.md`, `findings-schema.md`,
  `candidate-data.md`, `reasons.md`, `commands.md`, `guides/maintenance.md`,
  `rules/maintenance.md`, `install-tools.md`.
- **The capital gallery page.** Its saved bundle holds a Yarn project marked `unsupported` from
  before this series; the page now renders that project's `Release age: not captured.` line and
  its Node deployed-version row. Only those two Yarn lines changed; its Python content did not.
  The page is regenerated here; AC22 refreshes the whole sample.

Acceptance record, slice 4 (2026-12-20):

| AC | Evidence | Result |
| --- | --- | --- |
| AC16 | `cli.TestYarnResolutions` (v1 and Berry: parent path holds with `overrides_incompletely_captured`; bare name is an override on `ms` only; alias untouched; member `resolutions` give the limit and no override) | pass |
| AC26 | `run.TestYarnReleaseAge` (forms, units, rounding, invalid values, scopes, bad files); `model.TestReleaseAgePolicyValid` rows; `cli.TestYarnReleaseAgeCLI` (3d, "4320", 4320, 1.5d, 45s, 0, invalid forms, per scope, absent, v1; `YARN_NPM_MINIMAL_AGE_GATE` set and ignored; summary line; replay byte-equal) | pass |
| AC17 | `cli.TestYarnRecommendations` (v1, Berry: coverage, target 1.2.6, no commands, digest/summary/HTML, `audit query release` clears; private `.yarnrc` and `.yarnrc.yml`: no registry request, `registry_ineligible`); `cli.TestYarnNoCommand` | pass |
| AC19 | `cli.TestYarnRuntime` (runtime row `yarn`/`node`, `mongodb` driver from `yarn.lock`, freshness rows, replay byte-equal); `model.TestRuntimeOfEcosystem`; `platform.TestDriverCoverageByStack` (Yarn v1 row) | pass |
| — | `cli.TestYarnUnreachedCopy` (lead decision); `cli.TestYarnPackageFreshness`, `TestYarnBundleRenders`, `TestYarnCopies`, `TestCompareYarn` updated | pass |
| AC13 | `go test -race ./internal/... ./audit/... ./agent/...`, `go vet ./...`, `go build ./...`, `CGO_ENABLED=0 go build ./audit/...`, `go test ./tools/docguard ./tools/mdlint`; no npm, pnpm, Python or PHP golden or replay changed | pass |

2026-12-20 — Slice 4 review r1 ([fable] independent review; fixes by [opus] slice 4 review fixer).

| # | Finding | Fix | Test |
| --- | --- | --- | --- |
| 1 | BLOCKER: a Yarn resolution was captured per edge name but evaluated per package, so a same-name resolution admitted a release for an alias that pins the copy (planned `range-refresh`, Left 0), and an alias-only copy was planned through an `override` step no resolution reaches | `facts.Node.OverridesByEdgeName`, set by the Yarn capture in `assessProjectCopies`. `checkSelector` replaces an edge's range with the override's only when `edge.Name == override.Selector`; `overrideRange` gives no package-wide range for such an override, so `resolvesTo` keeps the alias edges; `clearingSteps` offers the `override` step only for parent selectors of the copy's own name, and an alias selector that no parent release admits holds the copy with `upgrade-blocked` (`parent_selector_excludes`) and no other step. npm and pnpm, whose nodes do not carry the mark, are unchanged | `cli.TestYarnResolutions` (A: the plan edits `mini2`, no refresh, `planned 1 left 0`; B: one `upgrade-blocked` step, `planned 0 left 1`) |
| 2 | A direct dependency its own resolution pins was planned as a bump Yarn will not honour | `clearingSteps`: a verified override that admits no clearing release gives one `upgrade-blocked` step with `override_removal_requires_resolution` and no edit, upgrade or override step. In the shared path: no npm or pnpm golden changed (npm's override has the same effect, so the rule holds there too) | `cli.TestYarnResolutions` (C: `planned 0 left 1`) |
| 3 | An unreached copy was left with `separate_controller` | `candidateSearch.unreachedRemaining` gives a plan remaining entry of an unreached copy (`facts.Unreached`: inventory-only in a keyed layout) `selectors_unavailable` | `cli.TestYarnUnreachedCopy` (plan remaining, digest group `by_reason`, HTML) |
| 4 | A per-scope gate of 0 with no top-level gate gave `disabled` | Only a positive per-scope value sets the minimum; the project records `none` with the default and per-scope limits. D-9 amended | `cli.TestYarnReleaseAgeCLI` (`scope zero`, `scope only`) |
| 5 | Schema and D-12 descriptions | D-12 row for `declared` (`.yarnrc.yml`, Yarn's `unknown`); `findings-schema.md` lists both. **Deferred to slice 5 for size:** the `ReleaseAgePolicy` and `declared` descriptions in `audit/schema/zazzles.audit.v1.schema.json` and `docs/audit/schema/` | — |
| 6 | `records.md` and `guides/recommendations.md` still say npm and pnpm only | **Deferred to slice 5 for size** | — |
| 7 | The gate outside the repository was untested; an unreadable outside file was skipped or worded as "is set" | `yarnGateOutside` returns limits: a gate set there, or `a .yarnrc.yml outside the repository could not be read; a release-age gate there is not known` for a file that is not regular, over 1 MiB, invalid or refused | `cli.TestYarnReleaseAgeOutside` (`HOME` with set, scope set, no gate, invalid, refused value, too large, not a file) |
| 8a | The prefetch asked the registry for an unreached copy | The copies `facts.Unreached` names are not prefetched | `cli.TestYarnUnreachedCopy` (the registry is not asked for `minimist`) |
| 8b | A second YAML document was ignored | `run.YarnReleaseAge` decodes one document; a second makes the file invalid. **Deferred to slice 5 for size:** reading `.yarnrc.yml` once for `prepareYarn` and `captureCopyDeclarations` needs a `bundle` field in `cli/manifest.go` | `run.TestYarnReleaseAge`, `cli.TestYarnReleaseAgeCLI` (`two documents`) |
| 8c | `--min-release-age` help says npm or pnpm | **Deferred to slice 5 for size** (`cli/enrich.go`; no help golden holds the text) | — |
| 8d | `candidates.md` dated the key to Yarn 2 | Yarn 4.10 or later | — |
| 8e | D-9 body | Amended: the invalid and unreadable cases record `unknown`, two documents, per-scope zero, the outside limits | — |

Not changed, the owner's call: the Python and PHP freshness notice still reads
`Package freshness covers npm and pnpm.`, because changing it would move Python and PHP goldens.
*Amended 2026-12-21:* #453 changed the notice to `Package freshness covers npm, pnpm and Yarn.`;
no golden moved (only `cli.TestMaintenanceRuntimeRowsPythonPHP` pins it).

Pre-existing, not fixed here (npm and pnpm behaviour must not change in this slice):

- npm and pnpm likely bind an override by the declared name too (npm's override set appears to
  match the edge name, pnpm's overrides the dependency key; not measured here), while Audit binds
  an npm or pnpm alias by its package. Only Yarn nodes carry the mark until that is measured.
- When a plan picks no recommendation, the remaining entries are not reconciled, so a
  `manifest-edit` step whose copy a parent still pins carries no `remaining_selectors`, and the
  digest can count it as clearing the copy alone. Seen with Yarn's alias case before the fix;
  the shape exists for npm and pnpm.

No golden or saved-bundle replay of npm, pnpm, Python or PHP changed. `prsize` 49.

2026-12-21 — Slice 5, Agent intake, on `audit-yarn-agent`.

The intake binds a Yarn project and holds its recommendations (D-11). `Inventory` accepts a
directory with exactly one `yarn.lock` as ecosystem `yarn`, with the members of D-7: Berry's
workspace entries, or for v1 the root manifest's `workspaces` patterns. `bun.lock`, competing
lockfiles, a `packageManager` pin of another manager and a `yarn.lock` the reader cannot read are
refused. Coverage expects the detector `osv-scanner` and the lockfile `yarn.lock`, and reads the
one `all` pass for both scopes (D-6). The binding roles add `.yarnrc.yml` and `.yarnrc` as
`registry_policy`, as the comparison capture of slice 3 records them. Locked versions and the
selector check use `internal/yarnlock`. The recommendation gate holds every Yarn project with
`unsupported`, `review_capability` and `yarn_commands_unverified`; `validatePlan` keeps its list.

Lead decisions and departures:

- **No D-2 helper in the Agent.** `audit/internal/model` sits under `audit/internal/`, which Go
  does not let `agent/` import. The intake keeps one table, `nodeManagers` in `inventory.go`
  (lockfile, detector, the scope of a one-pass detector), and the four switches that named npm
  and pnpm read it. No Yarn-only copy of a function was added.
- **Selector reconciliation for Yarn.** Every declared selector of every member must resolve
  with `yarnlock.Lock.Resolve`, by the member's locator (v1 may resolve to a member). Berry
  records each member's declarations in its workspace entry; that entry must declare the same
  names with the same ranges, Yarn's default `npm:` aside. v1 records none, so a declaration
  removed from a v1 manifest is not seen. The root manifest's `resolutions` are applied as
  Audit's capture reads them (corrected by review r1: v1 keys a resolved package by its declared
  range, but Berry keys a package a resolution pins by the resolution's value).
- **The hold comes first.** A Yarn project is held whichever evaluator wrote its companion, so no
  `reevaluate_copy` or `recapture` recovery is offered for work the Agent will not do.
- **Bundles.** As the npm intake tests do, the AC21 and AC29 bundles are real `audit run` output
  in the test: the fixtures are committed into a repository with an npm project and captured
  offline with the comparison context, a fake `osv-scanner` that answers each `yarn.lock` with
  its fixture's saved output, and a fake `npm`. Offline, the Yarn companion is `partial` with two
  recommendations (status `unknown`, `metadata_missing`) and a runtime plan; the hold passes on
  neither.
- **Pages beyond D-13's two,** each a statement this slice made false: `docs/agent/how-it-works.md`
  (the intake reconciles npm and pnpm only) and `agent/assets/remediate/references/dependencies.md`
  (inventory and inspect for npm and pnpm).
- **Slice 4 review carry-overs landed here** (review r1 items 5, 6, 8b and 8c): the
  `ReleaseAgePolicy` and `declared` schema descriptions and their mirror name Yarn; `records.md`
  no longer says a Yarn record has action `none`; `guides/recommendations.md` names Yarn for the
  direct-dependency table, release age and `audit query release`; the `--min-release-age` help
  names Yarn; and `.yarnrc.yml` is read once: `prepareYarn` keeps the reading per project in an
  unsaved `bundle` field and `captureCopyDeclarations` saves it (`TestYarnReleaseAgeReadOnce`: a
  gate changed while OSV-Scanner runs reaches neither the policy nor the limits; replay
  byte-equal).

Acceptance record, slice 5 (2026-12-21):

| AC | Evidence | Result |
| --- | --- | --- |
| AC21 | `intake.TestIntakeYarn` (v1, Berry and both with members, beside an npm project: inventory, `Inspect` qualified with no ecosystem reason, `Bind`, `BoundVersions`; refused: `bun.lock`, `yarn.lock` with `package-lock.json` or `bun.lock`, a pnpm pin, an unreadable lockfile; a drifted selector fails `Bind`); `TestYarnLockSelectors`; `TestLockVersionsYarn` | pass |
| AC29 | `intake.TestIntakeYarnHeld` (both scopes: `unsupported`, `review_capability`, `yarn_commands_unverified` then the assessment's reasons, no recommendation, plan or group; the npm project keeps its own; `recommendations_available` false); `control.TestValidatePlan` (`yarn.lock` and a nested one refused with `source changes require design`; `package.json`, `package-lock.json`, `pnpm-lock.yaml` accepted) | pass |
| AC13 | `go test -race ./internal/... ./audit/... ./agent/...`, `go vet ./...`, `go build ./...`, `CGO_ENABLED=0 go build ./audit/...`, `go test ./tools/docguard ./tools/mdlint`, `mdlint -base audit-yarn-candidates`; no golden or saved bundle changed | pass |
| — | `cli.TestYarnReleaseAgeReadOnce` (carry-over 8b) | pass |

2026-12-21 — Slice 5 review r1 ([fable] independent review; fixes by [opus] slice 5 review fixer).

1. **A held Yarn project's advisories stay in the signed objective, so `finish` is refused**
   (should-fix). No existing mechanism keeps a target out of the bounded objective and the
   `finish` residual check while still reporting it: `init` requires a path grant for every
   original association, `finish` requires no remaining key, and every existing hold
   (evaluator mismatch, `unsupported_assessment`) leaves its associations in the objective
   (`how-it-works.md`: neither presence nor absence of recommendations changes the signed
   objective). Doing otherwise needs a saved field or outcome value outside D-12, so the
   behaviour is kept: the Agent's `recommendations.md` and `running-a-remediation.md` state that
   a run with an affected held Yarn project cannot reach `finish` or `observed_zero` until the
   hold lifts, and §10 holds the owner question with both options.
2. **Held candidates reached `strategy[].candidates`** (should-fix). `decodeCompanion` withholds
   a held ecosystem's candidates as an evaluator recovery does and keeps its assessment for the
   hold's reasons; `heldEcosystem` names the hold once for both. `TestIntakeYarnHeld` asserts no
   Yarn strategy row carries candidates and the npm row keeps its own. `recommendations.md`
   reads the plan "for the projects not held"; `how-it-works.md` says the strategy row omits
   candidate details.
3. **Berry `resolutions` pinning a direct dependency failed `Bind`** (should-fix). Audit's
   resolutions reader moved into `internal/yarnlock` (`ReadResolutions`, with the `keep` rule as a
   parameter: Audit passes its own, the Agent passes none, since it saves nothing and the lockfile
   key is the check); Audit's capture and drift call it, and the Agent passes the root manifest's
   resolutions to `Resolve`. `TestReadResolutions`; `TestYarnLockSelectorsSettings` (the
   berry-resolutions fixture with its drift undone and `"ms": "2.1.2"` declared and in the
   workspace entry binds; the fixture as committed, the pin missing from the workspace entry and
   the resolution removed are refused). The slice 5 entry's sentence on resolutions is corrected.
4. **Exit 128 refused a valid project** (should-fix). The intake reads the pinned saved lockfile
   of a one-pass detector that exited 128 and accepts the pass only when the lockfile has no
   registry copy (`lockVersions` empty) and Audit recorded the project `audited` with no library,
   as Audit reads that exit. `TestIntakeYarnEmptyLock` (an empty v1 lockfile with no dependencies:
   exit 128 saved, `Inspect` qualified in both scopes, `Bind`).
5. **`inspect --require-recommendations` always exits 2 with a Yarn project** (docs). Both pages
   say that exit 2 whose only rows that are not ready are Yarn rows with
   `yarn_commands_unverified` is the expected state, and that the other projects are planned
   from their own rows.
6. **A v1 dependency named like a member binds whatever its range** (nit, recorded). The range
   matcher is `matchRange` in `audit/internal/parse/npm`, which `internal/yarnlock` and the Agent
   cannot import, and a member's `version` is not in the declarations; applying it would need a
   second matcher or a move of the npm range reader. Known edge: in v1, a declaration whose name
   is a member's binds that member even when its range excludes the member's version, in Audit
   and in the Agent alike.
7. **`validatePlan` accepts a no-design plan editing a Yarn project's `package.json`** (nit,
   recorded). `validatePlan` sees file names, not ecosystems; `Bind` is the backstop (a
   `package.json` that no longer matches `yarn.lock` fails selector reconciliation), and the
   recommendations it would follow are held. Known edge.
8. **`nodeManagers` was not the only list** (nit). The stack-size lockfile names are derived from
   `nodeManagers` plus the Python and Composer names, so `yarn.lock` is a lockfile there (npm and
   pnpm unchanged); `TestLockfilesAreDetectedByName` moves `yarn.lock` from the ordinary names to
   the lockfiles, since the README now lists Yarn, and `bun.lock` stays ordinary. The inventory
   message names npm, pnpm and Yarn discovery.
9. **Fail-closed reasons named no cause** (nit). The Agent reads the project's committed
   `.yarnrc.yml` with `yarnlock.DefaultProtocol` (Audit's reader, moved from `audit/cli`): a
   setting other than `npm:`, or one that cannot be read, stops a bare range from reading as
   `npm:`, as in Audit, and a Berry reconciliation failure names that cause.
   `TestDefaultProtocol`; `TestYarnLockSelectorsSettings` (no setting and `npm:` bind; a changed
   or unreadable setting fails naming `defaultProtocol`). Known edge: Audit also reads ancestor
   and home settings and `YARN_DEFAULT_PROTOCOL`, which a committed-tree check cannot see.
10. **Docs** (nit). `findings.go` names Yarn for the release-age policy; `--remediation-facts` and
    `--package-freshness` name Yarn on both Agent pages; the root README lists Yarn as an
    ecosystem Audit supports and states the hold for signed promotion.

Also: `TestIntakeYarnProductionCapture` (a `--scope prod` capture serves the production scope:
its one OSV-Scanner pass has scope `all`, the row qualifies with `capture_scope` `prod`, and the
hold is intact). No golden or saved-bundle replay of npm, pnpm, Python or PHP changed; no new
saved field, enumeration value or reason code.

2026-12-21 — AC22, `capital`, on `audit-yarn-capital-sample` (stacked on `audit-yarn-agent`).
`audit run --scope all --remediation-facts --inspect-artifacts --no-input` with a comparison
context, Audit build `ccab346`, OSV-Scanner `2.7.1`, pip-audit `2.10.1`, target `70c0bfd9`:

| Check | Result | pass |
| --- | --- | --- |
| `frontend (yarn)` | `audited`, tool `osv-scanner 2.7.1`, lockfile `frontend/yarn.lock`, 95 libraries (7 production) | pass |
| Copies | `computed`; `yarn.lock` has 1,502 entries and 1,466 distinct registry copies, which the SBOM lists as 1,466 `pkg:npm` components beside the 16 Python ones; `remediation.json` saves the 102 copies with an advisory record (95 affected, 7 clear) | pass |
| Limits | `frontend (yarn): 21 locked packages are reached from no declared root, likely installed peers; …` | pass |
| Candidate coverage | `frontend` is `partial`, not `unsupported (ecosystem)`; 95 assessments (38 candidate found, 54 unknown, 3 none available), 18 recommendations | pass |
| Commands | No recommendation of `frontend` has a `commands` field | pass |
| Exit codes | 0 without `--fail-on`; 1 with `--fail-on high` (a second all-scope run: 165 advisories meet it, in `frontend` first `axios 0.21.4`) | pass |
| Replay | `audit ingest --raw` gives the same `findings.json` apart from `generated_at`, and a byte-identical `remediation.json` | pass |
| Agent intake | `inspect` on the run binds `yarn:frontend` (271 associations, 95 strategy libraries) and holds it: `unsupported`, `review_capability`, `yarn_commands_unverified` first, no recommendation | pass |

The Agent result is not `qualified`, for two causes outside this specification, recorded and not
worked around: the bundle holds the Python project `.`, which the Node inventory does not expect
(`inventory` refuses `requirements.txt` as outside automatic npm, pnpm and Yarn discovery), and
there is no production bundle, since only the `all` scope was run. Python remediation stays
`unsupported (ecosystem)`, as before. Both projects are `audited`, so no limit leaves one
otherwise. The intake and exit-code results are in the local run log; the run folders hold the
`--fail-on` stderr and the replay.

The sample is refreshed from this run: `findings.json` and `remediation.json` unchanged, the
report, inventory and JSON views regenerated. `TestSBOMGallery` builds capital's Yarn input
from the pinned `frontend/package.json` as a run on the public registry saves it, and its 1,482
components equal the run's SBOM. `TestAuditPlanningGallery` counts change to 98 records, 236
advisory sets and 287 occurrences. capital leaves `TestAuditRecommendationsWithoutInstallationDigest`,
since its frontend's installations are now counted, for `TestAuditPythonBesideYarnSample`,
which keeps its Python explanations and adds the Yarn plan. The Python recommendation's runtime
target is now `3.15.x` (the run's date), and `results.md` says so. The pages that said capital's
Yarn frontend is not audited (`docs/audit/README.md`, `guides/sbom.md`, the sample README) now
describe it, as does the hosted index `docs/samples/index.html`. Review r1 (independent,
fable): the landing page, this record's exit-code row and the moved test's assertions fixed;
`galleryYarnDeclarations` keeps its single-member, public-registry shape, stated in its comment,
until a second Yarn sample needs more.

2026-12-21 — Yarn's default release age (#402), on `audit-yarn-default-age`, from `stage`. A
Berry project without `npmMinimalAgeGate` records 1,440 minutes when `yarnPath`, the
`packageManager` pin or, with no pin, a metadata 10 lockfile shows Yarn 4.15 or later (D-9, §10).
Three source codes join the `release_age_policy` enumeration and the saved declaration:
`yarn-yarnpath-default`, `yarn-packagemanager-default` and `yarn-lockfile-default`; like
`pnpm-11-default`, a default is never `disabled`. `yarnPath` is read with the gate
(`run.YarnReleaseAge`). Choices: `yarnPath` before `packageManager`, since Yarn runs the
`yarnPath` file; an unreadable pin falls through to the next evidence; the limit text of the
`none` case is unchanged. Tests: `TestYarnReleaseAgeCLI` (the #402 cases), `TestYarnDefaultSource`,
`TestYarnDefaultYarnPathNearest`, `TestYarnDefaultGate`, `TestYarnReleaseAge` and
`TestReleaseAgePolicyValid`. Every Berry fixture is metadata 10, so the tests whose subject is not
the default (`TestYarnRecommendations` berry-basic, `TestYarnReleaseAgeOutside` and the AC26
`absent` and per-scope cases) use the fixture's metadata 8 lockfile. No golden changed;
`candidate_evaluation_version` stays 11. The `capital` sample is Yarn v1 and does not change.

2026-12-21 — #402 review r1 (independent, fable; no blocker), fixed on `audit-yarn-default-age`:
a readable pin to a Yarn before 4.15 now has its own limit,
`Yarn's default release age is not applied; the project pins a Yarn earlier than 4.15`, and the
unknown case keeps its text; a Yarn 1 pin with a Berry lockfile is skipped, so the metadata rule
decides; a prerelease of a line past 4.15 applies the default, one of 4.15.0 or earlier stays
unknown; D-9 states that only the project's own `package.json` is read for the pin; the findings
check ties each default source to its 1,440 minutes (`pnpm-11-default` included). New test
`TestYarnDefaultReleaseAgeCandidates`: with Audit's floor off, a metadata 10 lockfile and a
`yarn@4.19.0` pin each make the default the effective minimum of the policy and of
`candidates[].release_age`, a clearing release two hours old is held as `release_too_new`, and
the raw replay is byte-identical. It reuses the `berry-basic` fixture and the saved registry of
the Yarn candidate tests, now with publish times.
