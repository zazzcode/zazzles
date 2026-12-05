# Dependency Audit 05: service, container image and base OS lifecycle and advisories — Deliverable Specification

**Worktree / branch:** assigned by the owner at launch (OQ-1). Proposed: the Audit worktree, one
branch per slice (`audit-05a-services`, `audit-05b-images`, `audit-05c-os-advisories`), each cut
from the fetched `origin/stage` tip once [04 PHP](04-php.md) has merged.
**Feature:** Dependency Audit (`audit/`)
**Milestone:** [Dependency Audit series](README.md), an addition outside the numbered branch stack
**Deliverable:** static discovery of service and container image declarations, lifecycle evidence
for services and base operating systems, image/OS package advisories, and an upgrade
recommendation for each, in `findings.json`, `report.html` and `summary.md`
**Project Owner:** zazzles owner
**Deliverable Owner:** zazzles owner
**Delivery topology:** three slices in order (A, B, C), one branch and one draft PR per slice
**Review artifact:** one draft PR per slice into `stage`, or into the preceding slice's branch
while that PR is open
**Approved review shape:** not yet approved; three PRs proposed (OQ-1)
**Decomposition rationale:** Slice A answers the gap the pilot observed and needs only local files
and one data table. Slice B adds an inventory and an evidence input. Slice C adds advisory
matching with distribution version rules. Each is reviewable and useful without the next, and the
owner may split B and C into their own specifications.
**Integration branch:** `stage`
**Merge policy:** PR review required — agents commit/push feature branches only
**Drafted:** 2026-12-05. Nothing in this specification is implemented.
**Shared run log:** `.zazz/ephemeral/dependency-audit-run-log.md` (sections `05A services`,
`05B images`, `05C OS advisories`)
**Execution tracking:** local run log only
**Implementation coordination:** Lead Agent; Sonnet contributors for scoped readers (§5)
**Companion skills for implementation:** `spec-driven`, `doc-check`

---

## 0. Capability

`audit` reads a repository's own files and reports which database services, container images and
base operating systems the project declares, in which environment, and whether each is still
supported. It reads Compose files, GitHub Actions workflows, Travis configuration, Dockerfiles and
`package.json` scripts as text; it runs none of them. Each declaration keeps its file, line and
environment, so a CI database and a development database stay separate rows. A declaration `audit`
cannot resolve is reported as unknown coverage, never as clean. With an SBOM tied to an image
digest, `audit` also identifies the distribution release and matches installed OS packages to that
distribution's advisories. Results are additive to `zazzles.audit/v1` and are counted apart from
npm, Python and Composer findings.

`audit` also recommends what to move to, as it gives a fix target for a vulnerable library. Each
service declaration and image stage gets a recommended supported release, the ordered steps to
reach it when the vendor does not support skipping releases, and the constraints the project's
own dependencies put on those steps: the installed database driver, the runtime range the project
declares, and locked packages whose `engines` exclude the recommended runtime. A recommendation is
dated, names the facts it rests on, and is not a tested change. The Remediation Agent Framework
decides, tests and carries it out.

**What was observed and what is proposed.** The requirement comes from the
[NodeGoat remediation pilot](../../project/nodegoat-remediation-pilot.md#p0--detect-the-service-and-qualify-the-driver)
(item 1). The pilot observed one gap: the audit recommended a MongoDB driver upgrade and said
nothing about the end-of-life MongoDB Server the project runs. Slice A closes that gap. The pilot
did not establish an Alpine release or any base-OS CVE; base OS lifecycle (Slice B) and OS package
advisories (Slice C) are proposed coverage with no pilot evidence behind them. Recommendations
are likewise proposed: the pilot produced none, and its driver and server facts enter here only
after phase 1 confirms them from vendor pages.

---

## 1. Required Reading For The Implementor

### 1.a This Specification

Read this specification end to end first. An implementor of one slice reads §2, §3, the slice's
decisions and criteria, the cross-cutting decisions D-1 to D-5 and the recommendation decisions
D-14 to D-19.

### 1.b Feature / Milestone Context

- [Series index](README.md) — the shared rules for every Audit specification.
- [NodeGoat remediation pilot](../../project/nodegoat-remediation-pilot.md) — item 1 is the source
  requirement; item 2 describes the consumer's use of the result.

### 1.c Prior Specifications In This Delivery Effort

- [01 npm and pnpm](01-node.md) — invariants 2 to 7, exit codes
  ([D-10](01-node.md#d-10--exit-codes)), the repository walk
  ([D-16](01-node.md#d-16--any-repository-shape-reported-in-an-organized-way)) and the report.
- [02 advisory enrichment, D-12](02-enrichment.md#d-12--opt-in-npm-package-freshness-and-nodejs-support)
  — the Node.js lifecycle check this specification uses as its design reference, and the OSV
  client, cache and `--offline` behavior Slice C reuses.
- [04 PHP, D-3](04-php.md#d-3--abandoned-packages-are-recorded-not-counted-as-vulnerabilities) —
  the pattern for an additive record that stays out of advisory counts.
- Consumer: [Remediation Skills 03-1, D-7](../agent/03-1-parent-upgrades-and-closeout.md#d-7--service-and-image-coverage-fallback)
  (not yet merged to `stage`; no PR yet). It reads the D-4 fields, including each record's
  `recommendation`, to qualify driver and runtime upgrades.

### 1.d Standards

The same as [01 §1.d](01-node.md#1d-standards).

### 1.e Existing Code References

- `audit/internal/freshness/runtime.go` and `node-schedule.json` — today's only lifecycle check.
  It covers Node.js alone, runs only with `--package-freshness`, reads `engines.node`, `.nvmrc`,
  `.node-version`, `FROM node:` lines of the project's root `Dockerfile`, and `actions/setup-node`
  inputs, and compares them with an embedded release schedule pinned to an upstream commit. It
  records the file but no line, stage or environment. There is no PHP or other runtime lifecycle
  check. The schedule holds each line's start and end dates and no LTS marker. The file imports
  `gopkg.in/yaml.v3` to read workflows (OQ-9).
- `audit/internal/model/findings.go` (`Fix`) and `audit/internal/parse/npm/` — the library fix
  target and the lockfile reader that D-16 joins to a recommendation.
- `audit/internal/model/maintenance.go` (`RuntimeHealth`) and `audit/internal/report/maintenance.go`
  — the `supported`, `eol`, `unknown` vocabulary and its rendering.
- [Findings schema: runtime and package maintenance](../../../docs/audit/findings-schema.md#runtime-and-package-maintenance).
- `audit/internal/enrich/` — the HTTP client, cache and per-source status for Slice C.

### 1.f Project Orientation

As [01 §1.f](01-node.md#1f-project-orientation).

---

## 2. Invariants

### INVARIANT 1 — Declarations are read, never run

`audit` opens declaration files as bounded regular files inside the target and parses them. It
never runs a package script, `docker`, `docker compose`, a CI step or a container, and it starts
no new child process for this feature. The target is not changed.

### INVARIANT 2 — Static evidence by default

A default run makes no network request for this feature. A registry request happens only under
the explicit flag in D-2, and installed-package evidence enters only as a file the user supplies.
The findings record which evidence each result rests on.

### INVARIANT 3 — Unknown is a result

An unresolved tag, an unreadable file, an image with no supplied inventory and an advisory source
that is missing or stale each produce a record with status `unknown` and a reason. None of them
is omitted, and none is counted as supported or clean.

### INVARIANT 4 — Each declaration stays visible

Two declarations of the same service in different files, environments or lines are two records.
Records are never merged into a single "project version".

### INVARIANT 5 — Lifecycle, freshness, mutability and advisories are separate facts

End of life, tag mutability and advisory applicability are separate fields with separate counts.
None changes another, and no combined score is computed.

### INVARIANT 6 — A recommendation is dated evidence, not a verified change

Every recommendation is derived only from recorded facts: a declaration, an embedded table row
with its source and date checked, supplied evidence, or the library audit's own records. It
carries `basis`, `confidence`, `as_of` and `verified: false`. `audit` never states that a
recommended change is compatible with the application, never tests one and never applies one. A
fact it lacks leaves the affected part `unknown`; nothing is guessed. Upgrade paths and
compatibility ranges are table data, never rules written in code.

### INVARIANTs 7 to 12

Invariants 2 to 7 of [01 §2](01-node.md#2-invariants) apply unchanged.

---

## 3. Scope

### Approved Review Shape

Three PRs, one per slice, pending OQ-1. Stop for owner sign-off if a different shape is needed.

### Strict Scope Constraint

Code changes live under `audit/`. Documentation changes are limited to the files below. YAML
declaration files are parsed with `gopkg.in/yaml.v3`, which `audit` already requires; no other
module is added (OQ-9).

### In Scope

| Path | New / Modified | Slice | Reason |
| --- | --- | --- | --- |
| `audit/internal/platform/` (`discover.go`, `compose.go`, `ci.go`, `scripts.go`, `imageref.go`, tests) | New | A | Declaration discovery and image-reference parsing |
| `audit/internal/platform/lifecycle/` (`services.json`, `lifecycle.go`, tests) | New | A | Embedded service lifecycle table with upgrade-path rules, and its evaluation |
| `audit/internal/platform/lifecycle/drivers.json`, `audit/internal/platform/recommend.go`, `constraints.go`, tests | New | A, B, C | Driver compatibility table; recommended target, path, constraints and rank (D-14 to D-19) |
| `audit/internal/freshness/node-schedule.json`, `runtime.go` | Modified | B | Add each line's LTS date from the same pinned upstream schedule; expose the schedule to `recommend.go` |
| `audit/internal/parse/npm/`, `audit/internal/parse/pnpm/` | Modified | B | Read each locked package's `engines` for D-16 |
| `audit/internal/platform/` (`dockerfile.go`, `sbom.go`), `lifecycle/distros.json` | New | B | Stage inventory, SBOM reader, distribution lifecycle table |
| `audit/internal/platform/` (`osadvisory.go`, `apkver.go`, `dpkgver.go`, tests) | New | C | OS package advisory matching and distribution version ordering |
| `audit/internal/model/` | Modified | A, B, C | The optional top-level `platform` object (D-3) |
| `audit/internal/report/` | Modified | A, B, C | Report and summary sections, separate counts |
| `audit/internal/enrich/` | Modified | C | OSV queries for distribution ecosystems |
| `audit/cli/` | Modified | A, B, C | `--no-platform`, `--image-sbom`, `--image-registry`; manifest and replay |
| `audit/testdata/platform/`, `audit/testdata/golden/` | New / Modified | A, B, C | §7 fixtures; existing goldens gain `platform` |
| `docs/audit/findings-schema.md`, `docs/audit/rules.md`, `docs/audit/how-it-works.md`, `docs/audit/README.md` | Modified | A, B, C | The `platform` fields, the rules in the [01 D-13](01-node.md#d-13--the-rules-are-documented-for-users-what-is-recommended-and-why) form, and the workflow |
| `.zazz/architecture/sca-design.md` | Modified | A, B | Record the new evidence boundary |
| `.zazz/specifications/audit/05-services-images-os.md`, `.zazz/specifications/audit/README.md`, `.zazz/specifications/spec-index.md`, `.zazz/project/implementation-plan.md` | Modified | A, B, C | Contract, change log, state, and the shared-rule wording for YAML (OQ-9) |

### Out Of Scope

- Deciding on, testing or applying a change, and editing any target file. Dependency Audit owns
  discovery, normalized observations, lifecycle evidence, applicable advisories, rendering and the
  recommendation (target, path, constraints). The Remediation Agent Framework (§1.c consumer)
  chooses among recommendations, qualifies each step with tests and carries it out.
- Any statement that a recommended change works with the application. `audit` reports what the
  vendor tables document for a driver and server pair (D-16); source-level API changes between
  driver or runtime versions are not assessed.
- Data migration steps, backup advice and downtime planning for a service upgrade.
- Running or pulling an image, reading a local Docker daemon, and generating an SBOM.
- Kubernetes manifests, Helm charts, Terraform and cloud-managed databases.
- Services other than MongoDB in the first delivery of Slice A, and distributions other than
  Alpine and Debian in the first delivery of Slices B and C. More are data additions (D-7, D-11).
- Any change to `--fail-on` or to exit codes in Slices A and B (OQ-3).
- Changing the existing `maintenance.runtime` rows or the `--package-freshness` behavior.

---

## 4. Decisions

### Cross-cutting

#### D-1 — Static discovery is on by default

**Decision.** `run` and external-file `ingest` perform discovery on every run, with no flag.
`--no-platform` turns it off and records coverage `not_requested`.
**Why.** Discovery reads local files and uses no network, so it is safe in CI and under
`--offline`. A default-on check lets a consumer tell "looked and found nothing" from "did not look".
The Node.js runtime check is opt-in only because it ships with the registry lookups of
`--package-freshness`; this check has no such cost.

#### D-2 — Registry access and image inspection need an explicit choice

**Decision.** The first delivery makes no registry request. Installed-package and distribution
evidence enters through `--image-sbom [REF=]FILE`, repeatable, where `FILE` is SPDX JSON or
CycloneDX JSON and `REF` or the document's own subject names an image digest. An optional
`--image-registry` flag, built only if the owner approves it (OQ-2), resolves a tag to its digest
and platform list with unauthenticated manifest requests to public registries, sends no
credentials, and pulls no layers. Every image record carries `evidence` (`static`, `sbom` or
`registry`), and `platform.evidence_mode` records the strongest mode the run was allowed to use.
**Why.** Naming an image to a registry discloses what the project runs, and a private registry
needs credentials `audit` must not hold. A supplied SBOM keeps the run offline and reproducible.

#### D-3 — One additive `platform` object in `zazzles.audit/v1`

**Decision.** Add an optional top-level `platform` object. The schema identifier stays
`zazzles.audit/v1`; no existing field changes meaning.

| Field | Meaning |
| --- | --- |
| `as_of` | Evaluation date, the same date rule as `maintenance.as_of` |
| `evidence_mode` | `static`, `sbom` or `registry` (D-2) |
| `coverage` | `services`, `images` and `os_packages`, each one of the D-4 coverage states, with an optional `reasons` list |
| `services` | Slice A records (D-6), each with a `recommendation` (D-14) |
| `images`, `runners` | Slice B records (D-10, D-12); each image has a `recommendation` |
| `os_advisories`, `counts` | Slice C records and their own severity counts (D-13); each advisory has a `recommendation` (D-18) |
| `tables` | For each embedded table used: `name`, `source`, `checked` |

Records sort by file, line, then image reference. The run manifest and raw replay carry the read
declaration files and supplied SBOMs as digested evidence, as other inputs are.
**Why.** Services and images belong to the repository, not to one package project, so they do not
fit under `projects[].maintenance`. One object keeps older readers working and gives newer readers
one key to test.

#### D-4 — Coverage states and the consumer contract

**Decision.** Each of the three coverage fields holds one state:

| State | Meaning |
| --- | --- |
| `complete` | Every discovered declaration resolved to a result |
| `partial` | At least one declaration is `unknown`; `reasons` names each |
| `none_found` | The walk completed and found no declaration |
| `not_requested` | Turned off, or the slice's evidence was not supplied |
| `unknown` | The walk was incomplete, or a declaration file could not be read |

A findings file with no `platform` key was written before this feature. A consumer MUST treat it
as coverage `unknown` for all three, and MUST treat an absent field inside `platform` the same
way. The fields the framework reads to qualify a driver or runtime upgrade are `coverage.services`
and `coverage.images`; per service or image record, `service` or `repository`, `declared_version`,
`environment`, `status`, `eol`, `file` and `line`; and from the record's `recommendation`,
`action`, `rank`, `recommended`, `newest`, `path` (with each step's `line` and `status`),
`path_rule`, `constraints`, `basis`, `confidence`, `as_of` and `verified`. A record with no
`recommendation` field was written by a producer that did not compute one; the consumer MUST read
that as "no recommendation available", not as "no change needed". A consumer MUST NOT treat a
recommendation as qualified: `verified` is always `false` from `audit`, and every `unknown`
constraint is a check the framework still owes.
**Why.** The framework must stop and inspect the repository when the audit did not look. Absence
therefore has to mean unknown, and "looked and found nothing" needs its own state. The same holds
for a recommendation, which is an input to the framework's plan and never its result.

#### D-5 — Lifecycle results stay outside the advisory gate

**Decision.** Service and distribution lifecycle results do not change `--fail-on`, advisory
counts, `rank`, a project's `status` or the exit code. Coverage `partial` or `unknown` adds a
`limits` entry and a summary line. Slice C advisories have their own counts and do not gate in
the first delivery (OQ-3). Recommendations never gate.
**Why.** This is the rule for `maintenance` today. Many repositories use floating tags, and
exit 3 on each would make the existing gate unusable.

### Slice A — service lifecycle

#### D-6 — What is discovered, and the service record

**Decision.** Discovery follows the [01 D-16](01-node.md#d-16--any-repository-shape-reported-in-an-organized-way)
walk and reads these sources:

| Source | Read | `environment` |
| --- | --- | --- |
| `docker-compose*.y*ml`, `compose*.y*ml` | `services.<name>.image` | `deploy` when the file name contains `prod` or `deploy`, else `dev` |
| `.github/workflows/*.y*ml` | `jobs.<job>.services.<name>.image`, `jobs.<job>.container`, and literal `docker run` commands in `run:` steps | `ci` |
| `.travis.yml` | literal `docker run` commands in script phases | `ci` |
| `package.json` | literal `docker run` commands in `scripts` | `helper` |

A `docker run` command is tokenized as text; the image is the first argument after the options
that does not begin with `-`. A shell variable, command substitution or Compose `${VAR}` with no
literal default leaves the reference unresolved. A Compose default (`${TAG:-7.0}`) is recorded as
the declared version with `confidence: default`.

Each record holds `service`, `file`, `line`, `environment`, `source` (`compose`, `github_actions`,
`travis`, `package_script`), `image` (the reference as written), `declared_version`,
`observed_version` (only from D-2 evidence), `status` (`supported`, `eol`, `unknown`), `reason`
when unknown (`floating_tag`, `no_tag`, `variable`, `unlisted_release`, `unreadable`), `eol`,
`lifecycle_source`, `checked` (the date the lifecycle table was verified) and `confidence`
(`declared`, `default`, `observed`, `none`). An image whose repository is in no service table is
not a service record; from Slice B it appears in `images`.
**Why.** The pilot repository declares its CI database in a `run:` step, not under `services:`, so
reading only structured service keys would miss the declaration that mattered. Reading text keeps
INVARIANT 1.

#### D-7 — Lifecycle data is an embedded, dated table

**Decision.** `lifecycle/services.json` is embedded in the binary, as `node-schedule.json` is. Each
service entry has a display name, its image repositories (`mongo`, `docker.io/library/mongo`,
`mongodb/mongodb-community-server`), the rule that maps a tag to a release line (`major.minor` for
MongoDB), the vendor `source` URL, the `checked` date, client package names per ecosystem (D-9),
one end-of-life date per release line, and an `upgrade_path` rule with its own `source` URL and
`checked` date (D-15). MongoDB's lifecycle source is the
[MongoDB Software Lifecycle Schedules](https://www.mongodb.com/legal/support-policy/lifecycles).
`audit` never fetches the table. A maintainer updates it by PR against the vendor page and changes
`checked`. A release line absent from the table is `unknown` with reason `unlisted_release`. When
`as_of` is more than 180 days after `checked`, the run adds a `limits` entry naming the table's age.
PostgreSQL, MySQL and Redis are each added as one table entry plus fixture rows, with no new code
unless the tag rule differs (`major` for PostgreSQL). The same file rules, staleness limit and
`checked` date apply to `drivers.json` and `distros.json`; `platform.tables` records the source and
date of each table a run used. Table upkeep is OQ-8.
**Why.** An embedded table makes the result the same offline, in CI and in replay, which is how the
Node.js schedule already behaves. A vendor page has no commit to pin, so the table records the date
it was checked instead.

#### D-8 — Rendering

**Decision.** `report.html` gains a **Service maintenance** section after the project sections: one
sortable row per declaration with service, environment, file and line, image, declared version,
status, end-of-life date, source link, date checked and the recommended target. `eol` and
`unknown` rows sort first. `summary.md` gains one line with counts of `eol`, `unknown` and
`supported` declarations. The ranked recommendation list is D-19. Labels
follow the [shared maintenance terminology](../../../docs/audit/rules.md#shared-maintenance-terminology).
**Why.** A reader must see that CI and development run different end-of-life servers.

#### D-9 — The declared server and the documented driver range are shown beside the driver finding

**Decision.** A library record whose `name` or `fix.package` is a client package of a service in
the table (for MongoDB on npm: `mongodb`, `mongoose`) gains `related_services`, a list of service
names. The report row for that library lists each matching service declaration with its
environment, declared version and status, and, from D-16, whether the driver table documents the
installed version and the audit's fix target as `supported`, `unsupported` or `unknown` for that
server, with the table row's source link. Where the fix target is `unsupported` for a declared
server, the row names the first path step that the fix target supports.
**Why.** The pilot's audit proposed `mongodb` 7.10.0 while CI ran MongoDB 4.0; the pilot records
that driver 7.6 dropped Server 4.2 and earlier. A fix target that cannot connect to the declared
server is a fact the vendor documents, so the audit reports it with its source. Whether the
application's code works with that driver remains the framework's question.

### Slice B — container images and base OS

#### D-10 — Every stage and service image is inventoried

**Decision.** Read every `Dockerfile`, `Dockerfile.*` and `*.Dockerfile` in the walk. Each `FROM`
gives one image record with `file`, `line`, `stage_index`, `stage_name`, `role` (`build` or
`final`), `registry`, `repository`, `tag`, `digest`, `platform` (from `--platform` when literal),
`mutability` (`digest_pinned`, `versioned_tag`, `floating_tag`, `unresolved`) and `evidence`.
Service images from Slice A sources get records with `role: service`. `FROM scratch` and a `FROM`
naming an earlier stage are recorded with `role` and no registry fields and are not counted as
unknown. An `ARG` is substituted only from its default in the same file; with no default the
record is `unresolved`. Docker Hub defaults (`docker.io`, `library/`) are normalized, and the
reference as written is kept. `floating_tag` covers `latest`, no tag, and a tag with no version
number. An image of a known language runtime (first: `node`) carries a `runtime` result evaluated
with the existing Node.js schedule.
**Why.** A multi-stage build ships only its final stage but builds with every stage, so each needs
its own row. Build arguments supplied at build time are not in the repository.

#### D-11 — Distribution and release come from evidence tied to a digest

**Decision.** An image record's `os` object holds `distribution`, `release`, `status`, `eol`,
`lifecycle_source`, `checked` and `evidence`. `release` is filled only from an SBOM supplied for
that record's digest (its operating-system component or `os-release` data). With a tag that names
a release (`alpine:3.12`, `node:12-alpine3.15`), the release is recorded as `declared_release`
and evaluated with `confidence: declared`. Otherwise `status` is `unknown` with reason
`no_os_evidence`. An SBOM whose digest matches no inventoried image, or that names no digest, is
rejected with a `limits` entry. `lifecycle/distros.json` follows D-7 and starts with Alpine and
Debian.
**Why.** `node:12-alpine` moves between Alpine releases as the tag is rebuilt, so only evidence
bound to a digest says what a given image contains. Evaluating a release the tag does name matches
Slice A's treatment of `mongo:4.0`; OQ-4 lets the owner choose the stricter reading.

#### D-12 — CI runners are recorded separately

**Decision.** `runs-on` values in GitHub Actions and `dist` in `.travis.yml` are recorded under
`platform.runners` with file, line and the label as written. They are not image records and are
not evaluated for lifecycle in the first delivery.
**Why.** A runner label is a hosted environment the project does not build. Mixing it with images
would overstate what the project controls.

### Slice C — image and OS package advisories

#### D-13 — Match an installed package to a distribution advisory

**Decision.** For each image record with an SBOM, read the OS packages (name, installed version,
distribution and release). Look each up in OSV under the distribution's ecosystem, through the
Audit 02 client, cache and `--offline` rules. An advisory applies when the installed version is
inside an affected range by that distribution's own ordering (`apk` for Alpine, `dpkg` for
Debian), compared locally. A version at or above the distribution's `fixed` version does not
apply, whatever the upstream version number suggests. Each `os_advisories` record names the image
digest, platform, package, installed version, advisory IDs, fixed version and source.
`platform.counts` holds these advisories by severity, apart from every project's `counts`. An image
with no SBOM has `os_packages` coverage `unknown` with reason `no_inventory`; an offline run with
no cached answer, and a cache older than `--max-age`, are `unknown` with reason
`advisory_source_unavailable` or `advisory_source_stale`.
**Why.** Distributions backport fixes without changing the upstream version, so only the
distribution's fixed version and ordering give a true answer. Two digests under one tag can hold
different packages, so the match is per digest.

### Recommendations (all slices)

#### D-14 — Every service declaration and image stage gets a recommendation

**Decision.** Each service record (Slice A) and image record (Slice B) carries a `recommendation`
object, computed offline from the tables and the run's own records:

| Field | Meaning |
| --- | --- |
| `action` | `upgrade`, `pin_tag`, `supply_evidence`, `rebuild` (D-18) or `none` (supported, pinned, nothing newer required) |
| `recommended` | The lowest release line that is supported on `as_of` and at or above the declared line: `line`, `eol`, `lifecycle_source`, `tag`, `tag_verified` |
| `newest` | The newest supported line, same fields; equal to `recommended` when they coincide |
| `pin_digest` | `true` with a `pin_note` when the declared or suggested reference is a tag with no digest |
| `path`, `path_rule` | D-15 |
| `constraints` | D-16 |
| `basis` | The facts used, each as `kind` (`declaration`, `lifecycle_table`, `path_table`, `driver_table`, `lockfile`, `manifest`, `sbom`, `library_finding`) with `file` and `line` or table `source` and `checked` |
| `confidence` | The weakest basis: `observed`, `declared`, `default` or `none`; `constraints_complete` is `false` when any constraint is `unknown` |
| `as_of`, `verified` | The evaluation date; always `false` |
| `rank` | D-19 |

`tag` keeps the declared repository and variant suffix and replaces only the version
(`mongo:<line>`, `node:<line>-alpine`). `tag_verified` is `false` unless D-2 registry evidence
confirmed the tag exists. A declaration that is `unknown` for `floating_tag` or `no_tag` gets
`action: pin_tag`, with `recommended` set to the newest supported line as the tag to pin and no
`path`, because the running version is not known. `variable` and `unreadable` get
`action: supply_evidence` naming what to resolve. A declaration that is `unknown` for `unlisted_release`
gets no target and keeps that reason. For a language runtime image, `recommended` is
the lowest supported LTS line at or above the declared one, from the Node.js schedule with its LTS
dates.
**Why.** The owner set the rule on 2026-12-05: the audit gives a target for a service or image as
it does for a library. The lowest supported line is the smallest move that leaves end of life; the
newest shows how far the vendor has moved. Without registry evidence a suggested tag is a naming
pattern, and the record says so.

#### D-15 — The upgrade path is table data

**Decision.** Each product's `upgrade_path` in `services.json` holds a `rule`, an optional
`step_note`, a `source` URL and a `checked` date:

| `rule` | Data | Path produced |
| --- | --- | --- |
| `sequential` | `sequence`: the ordered release lines | Every line in `sequence` after the declared line, up to `recommended` |
| `direct` | none | One step, declared line to `recommended` |
| `direct_from` | `ranges`: for each target line, the oldest line the vendor supports upgrading from | The fewest steps the ranges allow |
| `unknown` | none | No steps; `path_rule.rule` is `unknown` |

Each `path` step has `order`, `line`, `status` and `eol` of that line, `tag`, and `note` (the
row's `step_note`). `path_rule` copies `rule`, `source` and `checked`. `recommend.go` contains no
product name and no version number. MongoDB is the first row. Its rule, sequence and step note
(the pilot handoff expects one release line at a time, with the feature compatibility version
raised at each) are written only after phase 1 confirms them in MongoDB's upgrade documentation
(§5 halt condition 9). A PostgreSQL row would use `direct` if its documentation supports upgrading
across major versions in one step, and MySQL or Redis rows would use `sequential` or `direct_from`
according to theirs; each is confirmed from the vendor page when its row is added, not here. The
same path is computed to `newest` and stored as `path_to_newest` only when it differs.
**Why.** Whether a release may be skipped is a vendor policy that changes per product and over
time. As data with a source and date it can be reviewed, corrected and extended without code.

#### D-16 — Constraints join the recommendation to the project's own dependencies

**Decision.** `constraints` holds facts the library audit already has, joined to the path. Nothing
here is a compatibility verdict on application code.

*Database service.* `lifecycle/drivers.json` rows give `ecosystem`, `package`, a driver version
range, the server lines that range documents as supported, `source` and `checked`. For every
audited library that is a client package of the service (D-9), `constraints.clients` records
`project`, `ecosystem`, `package`, `installed_version`, `fix_target` (the library's `fix.target`
when present), and for the declared line and each `path` step: `line`, `installed` and
`fix_target`, each `supported`, `unsupported` or `unknown`, with the matched row's `source` and
`checked`. `first_step_supporting_fix_target` names the earliest path step, or the declared line,
that the fix target supports; it is absent when none does or any earlier answer is `unknown`. A
driver version or server line outside every row is `unknown`.

*Runtime base image.* `constraints.runtime` records `declared_range` (the project's `engines`
value or version-file content, with `file`), `declared_range_allows` (`yes`, `no`, `unknown`) for
the recommended line, and from the project's lockfile `engines_excluding` (`count`, and up to 20
`packages` as name, version and `engines` range, ordered by name) and `engines_unknown` (`count`
of locked packages with no readable `engines`). A lockfile format that records no `engines`
yields `engines_excluding: null` and a reason. The project is the nearest audited project at or
above the Dockerfile's directory; with none, the constraint is `unknown`.
**Why.** A server upgrade and a driver upgrade block each other, and a runtime upgrade can break a
locked package. The audit already holds the installed versions, so it can show the documented
conflict; testing the pair is the framework's work.

#### D-17 — Base OS recommendation needs a known release

**Decision.** When an image's `os.release` or `declared_release` is known, the recommendation
names the lowest supported and the newest release of the same distribution from `distros.json`,
and a `tag` that keeps the image family and variant (`-alpine`, `-slim`, a named Debian release
suffix) when the declared tag names the release. When the release is unknown, `action` is
`supply_evidence` and `needs` lists what would settle it (`sbom` for the digest, or
`registry` where D-2 allows). `pin_digest` follows D-14.
**Why.** Recommending a distribution release for an image whose release is unknown would be a
guess; the useful next step is the evidence.

#### D-18 — OS advisory recommendation

**Decision.** Each `os_advisories` record's `recommendation` gives `fixed_version` from the
distribution advisory. When the supplied inventories include another digest of the same tag, or a
newer tag of the same repository, whose installed version is at or above `fixed_version`, it
names that digest or tag with `evidence: sbom` and `action: upgrade`. Otherwise `action` is
`rebuild` with `unverified: true` and the text "rebuild on a current base", and `basis` holds only
the advisory.
**Why.** Only a supplied inventory shows that a given image carries the fix. Without one the
honest recommendation is generic and must be labelled as unverified.

#### D-19 — Recommendations are ranked and listed together

**Decision.** `rank` orders recommendations across services and images, 1 first: status `eol`
before `unknown` before `supported`; within a status, `deploy` declarations and `final` image
stages, then `ci`, `dev`, `build` stages, `helper`; then the earliest `eol` date; then file and
line. `action: none` is unranked. `report.html` gains a **Recommended platform upgrades** section
in rank order: what is declared and where, the recommended and newest targets with end-of-life
dates and sources, the path as a numbered list with each step's status, the constraints with
their `supported`, `unsupported` or `unknown` labels, the basis, the date, and the fixed sentence
"Recommendation as of DATE from the sources shown; not a tested change." `summary.md` lists the
same items in the same order, one line each. OS advisory recommendations appear with their
advisories, not in this list.
**Why.** An end-of-life service in a deployed environment is the first thing an owner should see;
a helper script's floating tag is the last.

---

## 5. Agent Implementation Rules

As [01 §5](01-node.md#5-agent-implementation-rules), with these changes:

- Work in the worktree and branch the owner assigns (OQ-1). Verify scope against §3 with
  `git diff <review-base>...HEAD --name-only`.
- Slices are implemented in order. Do not start a slice whose open questions are unanswered.
- Contributor Agents: after the model and `imageref.go` exist, Sonnet agents may each write one
  reader with its tests (`compose.go`, `ci.go`, `scripts.go`, `dockerfile.go`, `sbom.go`). The Lead
  Agent owns the model, lifecycle tables, report, CLI and goldens.
- Fixtures are small files written for the tests. Do not copy a sample repository's source.
- Additional halt conditions:
  7. A lifecycle date in §7 differs from the vendor page on the day the table is written.
  8. Slice C phase 1 finds that OSV does not return distribution-fixed versions for the fixture
     packages. Record the evidence and stop Slice C for a revised decision.
  9. MongoDB's upgrade documentation does not confirm the D-15 rule the fixture expects (one
     release line at a time, feature compatibility version raised at each step), or the driver
     compatibility page does not give server ranges for the fixture's driver versions. Record what
     the page says and stop the affected criteria; never write a path or range from memory.

---

## 6. Acceptance Criteria

Every test runs with no network; registry and OSV cases use captured files or a local stub.

### Slice A

- **AC-A1 — Discovery.** From the §7 `nodegoat-shape` fixture, discovery returns exactly four
  service records: Compose `mongo:4.4` (`dev`), workflow `mongo:4.0` (`ci`, source
  `github_actions`), Travis `mongo:4.0` (`ci`, source `travis`), package script `mongo:latest`
  (`helper`), each with the fixture's file and line; and the control fixture adds a
  `services:`-key workflow declaration. Verified by `TestDiscoverServices`.
- **AC-A2 — Lifecycle.** With `as_of` 2026-12-05, `mongo:4.0` is `eol` with `eol` 2022-04-30,
  `mongo:4.4` is `eol` with 2024-02-29, the supported control is `supported` with a later date,
  `mongo:latest` is `unknown` with reason `floating_tag`, `mongo:${MONGO_TAG}` is `unknown` with
  reason `variable`, `mongo:${MONGO_TAG:-8.0}` has `confidence: default`, and a release line absent
  from the table is `unknown` with reason `unlisted_release`. Every evaluated record carries the
  lifecycle source URL and `checked` date. Verified by the table-driven `TestServiceLifecycle`.
- **AC-A3 — Nothing runs.** Discovery over a fixture whose package scripts and CI steps would
  create a marker file leaves no marker, and a test seam asserts no process is started. A symlinked
  or oversized declaration file yields coverage `unknown` and a reason. Verified by
  `TestDiscoveryExecutesNothing`.
- **AC-A4 — Coverage states.** The five D-4 states are each produced by a fixture: all pinned and
  listed, one floating tag, no declaration files, `--no-platform`, and an unreadable Compose file.
  Verified by `TestPlatformCoverage`.
- **AC-A5 — Schema compatibility.** A `findings.json` written before this feature loads, reports
  and replays unchanged, and its HTML and summary state that service and image coverage is unknown
  for that file. Existing goldens differ only by the added `platform` object. Verified by
  `TestPlatformAbsentIsUnknown` and the golden tests.
- **AC-A6 — Report and summary.** The HTML has one **Service maintenance** row per record with the
  D-8 columns; the two CI declarations are separate rows; advisory totals, `rank`, `--fail-on` and
  the exit code equal those of the same run with `--no-platform`. Verified by
  `TestReportServiceMaintenance`.
- **AC-A7 — Driver row.** With a findings fixture holding an npm `mongodb` library whose fix target
  is 7.10.0, the record has `related_services: ["mongodb"]` and its report row lists the three
  environments with their declared versions and statuses. With no driver table row for the
  versions, each compatibility status reads `unknown`; no wording claims the application works
  or fails with a driver. Verified by `TestRelatedServiceOnDriverFinding`.
- **AC-A8 — Stale table.** With `as_of` 181 days after `checked`, `limits` names the table's age;
  at 180 days it does not. Verified by `TestLifecycleTableAge`.
- **AC-A9 — Replay and documentation.** Raw replay restores `platform` without the checkout and
  rejects altered declaration evidence. `docs/audit/findings-schema.md` documents every D-3, D-4
  and D-6 field, and `docs/audit/rules.md` has the service rules in the three-heading form.
  Verified by `TestReplayPlatform` and the new rows of `TestRulesDocumented`.
- **AC-A10 — Recommended target.** With `as_of` 2026-12-05 and the phase 1 table, the `mongo:4.0`
  (both CI records) and `mongo:4.4` records each have `action: upgrade`, a `recommended` line that
  is the lowest table line with an end-of-life date after `as_of`, a `newest` line, each with its
  `eol` and `lifecycle_source`, `tag` `mongo:<line>`, `tag_verified: false`, `pin_digest: true`,
  `verified: false`, `as_of`, and a `basis` naming the declaration's file and line and the table's
  source and `checked`. The supported control has `action: none` and no rank. Moving `as_of` past
  the recommended line's date changes `recommended` to the next line. Verified by
  `TestServiceRecommendation` against `expected.json` (§7).
- **AC-A11 — Path from data.** For `mongo:4.0` the `path` equals, in order, every line of the
  table's `sequence` after 4.0 up to `recommended`, each with `status`, `eol` and the table's
  `step_note`; for `mongo:4.4` it starts one line later. With a test table whose rule is `direct`
  the path is one step; with `direct_from` it is the fewest steps the ranges allow; with `unknown`
  it is empty and `path_rule.rule` is `unknown`. `path_rule` carries the rule's `source` and
  `checked`. A source scan finds no product name or version literal in `recommend.go`. Verified by
  the table-driven `TestUpgradePathRules` and `TestRecommendHasNoProductLogic`.
- **AC-A12 — Pin, not jump.** `mongo:latest` has `action: pin_tag`, a suggested tag for the newest
  supported line, no `path`, `confidence: none` and reason `floating_tag`. `mongo:${MONGO_TAG}` has
  `action: supply_evidence`. An unlisted release line has no `recommended` target and reason
  `unlisted_release`. Verified by `TestRecommendationForUnknown`.
- **AC-A13 — Driver constraints.** With the fixture findings (npm `mongodb` 2.2.36, fix target
  7.10.0) and the phase 1 driver table, each MongoDB service record's `constraints.clients` has one
  entry with `installed_version`, `fix_target`, and a status for the declared line and each path
  step for both versions, each citing the matched row's `source` and `checked`. For the CI record,
  the fix target is `unsupported` at the declared 4.0 line and `first_step_supporting_fix_target`
  equals the value in `expected.json`. A driver version outside every table row is `unknown` and
  sets `constraints_complete: false`. The library's report row shows the same statuses and the
  source link (D-9). Verified by `TestDriverConstraints` and `TestRelatedServiceOnDriverFinding`.
- **AC-A14 — Ranked list.** With one fixture holding an `eol` `deploy` declaration, the two `eol`
  `ci` declarations, the `eol` `dev` declaration, the `helper` floating tag and the supported
  control, ranks follow D-19 in that order, the control is unranked, and `report.html` and
  `summary.md` list the items in rank order with the fixed "not a tested change" sentence and the
  date. Advisory totals, `--fail-on` and the exit code are unchanged. Verified by
  `TestRecommendationRanking`.

### Slice B

- **AC-B1 — Stage inventory.** A Dockerfile with `FROM node:12-alpine` on lines 1 and 7 gives two
  image records (`stage_index` 0 `build`, 1 `final`), each with `mutability`
  `versioned_tag`, each with a Node.js `runtime` result of `eol` for line 12, and each with `os`
  status `unknown`, reason `no_os_evidence`. Verified by `TestDockerfileStages`.
- **AC-B2 — Reference forms.** Table-driven cases cover a digest-pinned image with
  `--platform=linux/arm64`, `FROM ubuntu` and `FROM node:latest` (`floating_tag`), `FROM scratch`,
  `FROM build AS final` referring to an earlier stage, an `ARG` with a default, an `ARG` without
  one (`unresolved`), a registry with a port, and a service image from Compose. Verified by
  `TestImageReference`.
- **AC-B3 — Distribution from evidence.** With an SBOM bound to the fixture digest that reports
  Alpine 3.12, the record's `os` is `alpine`, `3.12`, `eol`, `evidence: sbom`. The same image with
  no SBOM is `unknown`. `FROM alpine:3.12` with no SBOM has `declared_release` 3.12 and
  `confidence: declared`. An SBOM for a digest not in the inventory is rejected with a `limits`
  entry. Verified by `TestDistributionEvidence`.
- **AC-B4 — Multi-platform digest.** A digest-pinned index with SBOMs for `linux/amd64` and
  `linux/arm64` gives one image record per platform, each with its own `os` result. Verified by
  `TestImagePlatforms`.
- **AC-B5 — Runners.** `runs-on: ubuntu-latest` and Travis `dist: xenial` appear under `runners`
  with file and line and in no image count. Verified by `TestRunnersSeparate`.
- **AC-B6 — Evidence mode.** A default run records `evidence_mode: static` and the report says
  that only static evidence was used; with `--image-sbom` it records `sbom`. If `--image-registry`
  is built, a local stub proves that only manifest requests are sent, with no credentials. Verified
  by `TestEvidenceMode`.
- **AC-B7 — Runtime image recommendation.** Both `node:12-alpine` stage records have
  `action: upgrade`, a `recommended` line that is the lowest LTS line supported on `as_of`
  2026-12-05 in the embedded schedule, `tag` `node:<line>-alpine`, `tag_verified: false` and
  `pin_digest: true`; the `final` stage outranks the `build` stage. Verified by
  `TestRuntimeImageRecommendation` against `expected.json`.
- **AC-B8 — Runtime constraints.** With the fixture's `package.json` (no `engines`) and its
  hand-written `package-lock.json` holding one package whose `engines` exclude the recommended
  line, one that allows it and one with no `engines`, `constraints.runtime` has
  `declared_range_allows: unknown`, `engines_excluding.count` 1 with that package listed, and
  `engines_unknown.count` 1. A lockfile with 25 excluding packages lists 20, by name, with `count`
  25. A lockfile format with no `engines` data gives `engines_excluding: null` and a reason. A
  Dockerfile with no audited project above it gives an `unknown` constraint. Verified by
  `TestRuntimeConstraints`.
- **AC-B9 — Base OS recommendation.** The Alpine 3.12 SBOM record recommends the lowest supported
  and newest Alpine releases from `distros.json` and a tag keeping the image's family and variant.
  The `node:12-alpine` records, with no OS evidence, have an OS recommendation of
  `action: supply_evidence` with `needs: ["sbom"]` and no release. Verified by
  `TestBaseOSRecommendation`.

### Slice C

- **AC-C1 — Per-digest match.** Two digests under one tag, with SBOMs that hold different versions
  of one package, give one `os_advisories` record for the affected digest and none for the other.
  Verified by `TestOSAdvisoryPerDigest`.
- **AC-C2 — Distribution-fixed control.** A package whose installed version is below the upstream
  fix but at the distribution's fixed version produces no advisory record. Table-driven `apk` and
  `dpkg` ordering cases cover revisions, epochs and tildes. Verified by `TestDistroFixedSuppressed`
  and `TestDistroVersionOrder`.
- **AC-C3 — Missing evidence.** No SBOM, an offline run with an empty cache, and a cache older than
  `--max-age` each give `os_packages` coverage `unknown` with the D-13 reason, and no zero count
  presented as clean. Verified by `TestOSAdvisoryUnknown`.
- **AC-C4 — Separate counts.** `platform.counts` and the report's image section count OS
  advisories; every project's `counts`, the library `rank` order and the `--fail-on` result are
  unchanged by them. Verified by `TestOSAdvisoryCountsSeparate`.
- **AC-C5 — Advisory recommendation.** In the AC-C1 fixture the affected digest's advisory names
  `fixed_version` and, because the other digest's inventory holds a version at or above it,
  recommends that digest with `evidence: sbom`. With only the affected digest's SBOM supplied, the
  recommendation is `action: rebuild`, `unverified: true`. Verified by
  `TestOSAdvisoryRecommendation`.

### All slices

- **AC-X1 — Clean and in scope.** As 01 AC13 and AC14: `gofmt`, `go vet`, `go build` with
  `CGO_ENABLED=0`, `go test ./audit/...`, and a diff inside §3.

---

## 7. Test Strategy

Fixtures live under `audit/testdata/platform/` and are written by hand, a few lines each.

- `nodegoat-shape/` reproduces the declarations of the OWASP NodeGoat sample at commit `c5cb68a`
  and nothing else from it: `docker-compose.yml` line 14 `image: mongo:4.4`;
  `.github/workflows/e2e-test.yml` line 40 `docker run -d -p 27017:27017 mongo:4.0` inside a `run:`
  step, with `runs-on: ubuntu-latest` on line 7; `.travis.yml` line 30 the same command under
  `before_script`, with `dist: xenial` on line 2; `package.json` line 36 script `docker-mongo`,
  `docker run -p 27017:27017 --name mongo  mongo:latest`; and `Dockerfile` lines 1 and 7, both
  `FROM node:12-alpine`. The fixture keeps those line numbers. It adds a small hand-written
  `package-lock.json` (lockfile version 2, as the sample's is) for AC-B8, a findings fixture with
  the `mongodb` 2.2.36 library and its 7.10.0 fix target, and `expected.json`.
- `expected.json` holds every value that depends on a vendor page: the recommended and newest
  MongoDB lines, the path sequence, the first step the 7.10.0 driver supports, and the recommended
  Node.js LTS line. Phase 1 writes it from the confirmed tables with each source and date; tests
  compare against it. This specification asserts none of those versions.
- `tables/`: test-only path tables for the `direct`, `direct_from` and `unknown` rules, so rule
  behavior is tested without claiming any vendor's policy.
- `controls/`: a supported MongoDB pin declared under a workflow `services:` key, a Compose
  `${MONGO_TAG}` tag, a Compose tag with a default, and an unlisted release line. Phase 1 picks the
  supported line and records its date from the vendor page.
- `images/`: the AC-B2 Dockerfiles; SPDX and CycloneDX documents for an Alpine 3.12 image and for
  the two platforms of one index.
- `os-advisories/`: two SBOMs under one tag, captured OSV records for the affected package, and
  the distribution-fixed control.
- One table-driven test per behavior boundary (lifecycle status, reference forms, version order).
  Tag parsing for PostgreSQL, MySQL and Redis is not tested until their table entries exist.
- The planner integration fixture — a plan that keeps the driver findings visible and blocks a
  direct bump against MongoDB 4.0 — belongs to the consumer specification (§1.c). This
  specification owns only its input: AC-A7, AC-A11 and AC-A13.

---

## 8. TDD Entry Point + Prescriptive Execution Sequence

### TDD Entry Point

```go
func TestServiceLifecycle(t *testing.T) {
	// CI runs an end-of-life server; the record must say so with the vendor date.
	asOf := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	got := lifecycle.Service(platform.ParseImage("mongo:4.0"), asOf)
	if got.Service != "mongodb" || got.Status != "eol" || got.EOL != "2022-04-30" {
		t.Fatalf("got %+v; want mongodb, eol, 2022-04-30", got)
	}
}
```

### Prescriptive Execution Sequence

**Slice A.** Phase 1: confirm each MongoDB date on the vendor lifecycle page, the upgrade-path
rule in MongoDB's upgrade documentation, and the driver's server ranges on its compatibility
page (halt conditions 7 and 9). Write `services.json`, `drivers.json` and `expected.json` with
each `source` and `checked`, and the §7 fixtures. Phase 2: `imageref.go` and lifecycle
(`TestServiceLifecycle`, `TestLifecycleTableAge`). Phase 3: readers and coverage
(`TestDiscoverServices`, `TestDiscoveryExecutesNothing`, `TestPlatformCoverage`). Phase 4:
recommendation, path and driver constraints (AC-A10 to AC-A13). Phase 5: model, report, ranking,
replay, goldens and user pages (AC-A5 to AC-A9, AC-A14).

**Slice B.** Phase 1: answer OQ-2 and OQ-4; write `distros.json`. Phase 2: `dockerfile.go`
(`TestDockerfileStages`, `TestImageReference`). Phase 3: `sbom.go` and distribution results
(`TestDistributionEvidence`, `TestImagePlatforms`). Phase 4: add LTS dates to the Node.js schedule
from its pinned upstream file, lockfile `engines`, and the runtime and base OS recommendations
(AC-B7 to AC-B9). Phase 5: runners, evidence mode, report.

**Slice C.** Phase 1: with owner approval for the requests, capture OSV answers for the fixture
packages and confirm they carry distribution-fixed versions (halt condition 8). Phase 2: version
ordering. Phase 3: matching, unknown states, counts and the advisory recommendation. Phase 4:
report and user pages.

### Skeleton: `audit/internal/platform/discover.go`

```go
// Discover reads declaration files under root and returns service records and coverage.
// It starts no process and makes no network request.
func Discover(root *os.Root, asOf time.Time) (model.Platform, error)
```

---

## 9. Definition Of Done

As [01 §9](01-node.md#9-definition-of-done), per slice: the slice's criteria and AC-X1 pass, the
user pages in §3 are updated in the same PR, and the run log records the lifecycle sources and the
dates they were checked.

---

## 10. Open Questions

- **OQ-1 — Worktree, numbering and review shape.** The series index already reserves 05 for
  documentation and 06 for Yarn and Bun, so this file's number collides. **Recommended:** rename
  this file to `07-services-images-os.md` and title it "Dependency Audit 07" before
  implementation starts, updating the series index row, `spec-index.md` and the link in the
  consumer specification in the same commit. Deliver it as three PRs from a worktree cut from
  `stage` after 04 merges. The file is not renamed until the owner agrees.
- **OQ-2 — Registry access.** **Recommended:** ship Slice B with static evidence and supplied
  SBOMs only. Add `--image-registry` later, and only as unauthenticated manifest requests to
  public registries, off by default.
- **OQ-3 — Gating.** Should an end-of-life service or an OS advisory fail a CI job?
  **Recommended:** no in this delivery (D-5). Add a separate `--fail-on-eol` style option once
  users have seen the reports; do not overload `--fail-on`.
- **OQ-4 — A distribution release named only by a tag.** The source requirement says to report
  unknown without image evidence. **Recommended:** D-11 as written — evaluate the release a tag
  names, marked `confidence: declared`, and keep `release` for observed evidence. The stricter
  alternative reports `FROM debian:9` as unknown.
- **OQ-5 — OS advisory source.** **Recommended:** OSV's distribution ecosystems, because the
  client, cache and offline rules exist. Fall back to each distribution's own security tracker only
  if Slice C phase 1 shows OSV lacks fixed versions.
- **OQ-6 — SBOM formats.** **Recommended:** SPDX JSON and CycloneDX JSON, read with the standard
  library, since common image scanners and build tools write both.
- **OQ-7 — Deployed services.** Compose is the only deploy source in scope. **Recommended:** leave
  Kubernetes and Helm to a later specification and report nothing about them, so `none_found`
  means "none in the supported sources", which the user page must say.
- **OQ-8 — Who keeps the tables current, and the staleness limit.** `services.json`,
  `drivers.json`, `distros.json` and the Node.js schedule go stale as vendors publish.
  **Recommended:** the Dependency Audit maintainer owns them; each release of `audit` re-checks
  every table against its source and updates `checked`, recorded in the release checklist of the
  first-release specification; any contributor may update a row by PR with the source link. Keep
  the 180-day limit of D-7 for all tables: beyond it the run adds a `limits` entry, and
  recommendations stay but show the table's age. Do not fetch tables at run time.
- **OQ-9 — YAML and the "standard library only" rule.** The series index says `audit/` uses the
  standard library only, yet `audit` already requires `gopkg.in/yaml.v3` for the Node.js workflow
  check, and this specification reads more YAML. **Recommended:** state the exception in the
  series index: `gopkg.in/yaml.v3`, pinned, is the one permitted module, for reading YAML
  declaration files only; lockfile reading stays on the standard library. Slice A makes that
  wording change (§3).
- **OQ-10 — Which target leads.** D-14 reports both the lowest supported line and the newest.
  **Recommended:** lead with the lowest supported line, since it is the shortest path out of end
  of life, and show the newest beside it; let the framework choose with the owner.
- **OQ-11 — Driver tables beyond the first.** **Recommended:** ship only the npm `mongodb` row
  set in Slice A, and report `mongoose` and other clients as `unknown` until a row with a vendor
  source exists; add rows with each new service.

---

## 11. Run Log Protocol

As [01 §11](01-node.md#11-run-log-protocol), sections `05A services`, `05B images` and
`05C OS advisories`.

---

## 12. Agent Implementation Prompt

```text
Implement one slice of Dependency Audit 05 in the worktree and branch the owner assigned.
Verify pwd, git branch --show-current, git worktree list, and git status --short --branch per
AGENTS.md. Read .zazz/specifications/audit/README.md, 05-services-images-os.md, and the
sections of 01-node.md, 02-enrichment.md and 04-php.md that it links.
Slice: <A | B | C>. Run log: .zazz/ephemeral/dependency-audit-run-log.md, the slice's section.
Companion skills: spec-driven, doc-check.

Confirm the slice's open questions in §10 are answered; stop and ask if they are not. Follow
the slice's phases in §8. Read declaration files as text only: never run a project script,
docker, or a CI step, and make no network request in tests. Write the §7 fixtures by hand
with the stated line numbers; do not copy a sample repository's source. Confirm each lifecycle
date, upgrade-path rule and driver server range on its vendor page before writing it into a
table, record the source and date checked, and put the resulting expected values in the
fixture's expected.json; stop the affected criteria if a page does not confirm what §5 halt
conditions 7 and 9 describe. Keep product names and versions out of recommend.go. Slice C
needs the owner's word before any live OSV request.

Report an unresolved tag, a missing inventory or a stale source as unknown, never as clean.
Keep lifecycle results and recommendations out of advisory counts, library rank, --fail-on
and the exit code. A recommendation always carries its basis, date and verified: false.

Run every AC of the slice and AC-X1, then finish with the DoD. Ask an independent verifier:

"Verify Dependency Audit 05 slice <A | B | C>. Read the specification and the run log. Run each
AC's test. Confirm no process is started and no network is used. Load a findings file written
before this feature and confirm the report states unknown coverage. Check each table row and
each expected.json value against its cited source. Compare the diff with §3.
Make no edits. Return PASS or FAIL per AC with reproducible evidence."

Commit the verified work and prepare one draft PR for the slice. Do not merge.
```

---

## 13. Implementation And Review Change Log

### 2026-12-05 — Drafted

**Source.** NodeGoat remediation pilot follow-up, item 1, and the owner's request to extend
Dependency Audit to services, images and base operating systems.

**Summary.** First draft for owner review, in three slices. Nothing is implemented. Slice A
answers the observed MongoDB Server end-of-life gap. Slices B and C are proposed coverage.

**Verification Impact.** None yet. The open questions in §10 gate each slice's start.

### 2026-12-05 — The audit recommends upgrade targets and paths

**Source.** Deliverable Owner steer, 2026-12-05: Dependency Audit gives upgrade recommendations
for container images and database services, as it gives a fix target for a vulnerable library.

**Changed Sections.** Header, §0, §1.c, §1.e, INVARIANT 6 (new), §3 In Scope and Out Of Scope,
D-3, D-4, D-5, D-7, D-8, D-9, D-14 to D-19 (new), §5 halt condition 9, AC-A10 to AC-A14, AC-B7 to
AC-B9, AC-C5 (new), §7, §8, OQ-1, OQ-8 to OQ-11 (new), §12.

**Rationale.** This reverses part of the first draft's boundary. The draft left every proposed
change to the Remediation Agent Framework and had the audit state no driver-to-server
compatibility. Now the audit recommends a target, an ordered path and the constraints from the
project's own dependencies, each with its source, date and `verified: false`, and reports what
vendor tables document for a driver and server pair. The framework still decides, tests and
carries out every change.

**Summary.** A `recommendation` on every service, image and OS advisory record; upgrade-path
rules and driver server ranges as embedded, dated table data confirmed in phase 1; a ranked
report and summary section. Recommended answers recorded for the file-number collision (OQ-1) and
the existing YAML module (OQ-9).

**Verification Impact.** Nine new criteria. Vendor-dependent values live in the fixture's
`expected.json`, written in phase 1 from confirmed sources; a page that does not confirm the
expected rule halts the affected criteria.
