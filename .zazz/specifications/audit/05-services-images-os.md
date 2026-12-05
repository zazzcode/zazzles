# Dependency Audit 05: service, container image and base OS lifecycle and advisories — Deliverable Specification

**Worktree / branch:** assigned by the owner at launch (OQ-1). Proposed: the Audit worktree, one
branch per slice (`audit-05a-services`, `audit-05b-images`, `audit-05c-os-advisories`), each cut
from the fetched `origin/stage` tip once [04 PHP](04-php.md) has merged.
**Feature:** Dependency Audit (`audit/`)
**Milestone:** [Dependency Audit series](README.md), an addition outside the numbered branch stack
**Deliverable:** static discovery of service and container image declarations, lifecycle evidence
for services and base operating systems, and image/OS package advisories, in `findings.json`,
`report.html` and `summary.md`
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

**What was observed and what is proposed.** The requirement comes from the
[NodeGoat remediation pilot](../../project/nodegoat-remediation-pilot.md#p0--detect-the-service-and-qualify-the-driver)
(item 1). The pilot observed one gap: the audit recommended a MongoDB driver upgrade and said
nothing about the end-of-life MongoDB Server the project runs. Slice A closes that gap. The pilot
did not establish an Alpine release or any base-OS CVE; base OS lifecycle (Slice B) and OS package
advisories (Slice C) are proposed coverage with no pilot evidence behind them.

---

## 1. Required Reading For The Implementor

### 1.a This Specification

Read this specification end to end first. An implementor of one slice reads §2, §3, the slice's
decisions and criteria, and the cross-cutting decisions D-1 to D-5.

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
- Consumer: `.zazz/specifications/agent/03-1-parent-upgrades-and-closeout.md` (unmerged draft,
  written in parallel on `agent-03-tier-1`; no PR yet). It reads the D-4 fields to qualify driver
  and runtime upgrades.

### 1.d Standards

The same as [01 §1.d](01-node.md#1d-standards).

### 1.e Existing Code References

- `audit/internal/freshness/runtime.go` and `node-schedule.json` — today's only lifecycle check.
  It covers Node.js alone, runs only with `--package-freshness`, reads `engines.node`, `.nvmrc`,
  `.node-version`, `FROM node:` lines of the project's root `Dockerfile`, and `actions/setup-node`
  inputs, and compares them with an embedded release schedule pinned to an upstream commit. It
  records the file but no line, stage or environment. There is no PHP or other runtime lifecycle
  check.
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

### INVARIANTs 6 to 11

Invariants 2 to 7 of [01 §2](01-node.md#2-invariants) apply unchanged.

---

## 3. Scope

### Approved Review Shape

Three PRs, one per slice, pending OQ-1. Stop for owner sign-off if a different shape is needed.

### Strict Scope Constraint

Code changes live under `audit/`. Documentation changes are limited to the files below.

### In Scope

| Path | New / Modified | Slice | Reason |
| --- | --- | --- | --- |
| `audit/internal/platform/` (`discover.go`, `compose.go`, `ci.go`, `scripts.go`, `imageref.go`, tests) | New | A | Declaration discovery and image-reference parsing |
| `audit/internal/platform/lifecycle/` (`services.json`, `lifecycle.go`, tests) | New | A | Embedded service lifecycle table and its evaluation |
| `audit/internal/platform/` (`dockerfile.go`, `sbom.go`), `lifecycle/distros.json` | New | B | Stage inventory, SBOM reader, distribution lifecycle table |
| `audit/internal/platform/` (`osadvisory.go`, `apkver.go`, `dpkgver.go`, tests) | New | C | OS package advisory matching and distribution version ordering |
| `audit/internal/model/` | Modified | A, B, C | The optional top-level `platform` object (D-3) |
| `audit/internal/report/` | Modified | A, B, C | Report and summary sections, separate counts |
| `audit/internal/enrich/` | Modified | C | OSV queries for distribution ecosystems |
| `audit/cli/` | Modified | A, B, C | `--no-platform`, `--image-sbom`, `--image-registry`; manifest and replay |
| `audit/testdata/platform/`, `audit/testdata/golden/` | New / Modified | A, B, C | §7 fixtures; existing goldens gain `platform` |
| `docs/audit/findings-schema.md`, `docs/audit/rules.md`, `docs/audit/how-it-works.md`, `docs/audit/README.md` | Modified | A, B, C | The `platform` fields, the rules in the [01 D-13](01-node.md#d-13--the-rules-are-documented-for-users-what-is-recommended-and-why) form, and the workflow |
| `.zazz/architecture/sca-design.md` | Modified | A, B | Record the new evidence boundary |
| `.zazz/specifications/audit/05-services-images-os.md`, `.zazz/specifications/audit/README.md`, `.zazz/specifications/spec-index.md`, `.zazz/project/implementation-plan.md` | Modified | A, B, C | Contract, change log and state |

### Out Of Scope

- Proposing a compatible driver, runtime, image or OS change, and the tests that qualify one. That
  belongs to the Remediation Agent Framework (§1.c consumer). Dependency Audit owns discovery,
  normalized observations, lifecycle evidence, applicable advisories and rendering.
- Driver-to-server compatibility judgments. `audit` shows the declared server beside the driver
  finding (D-9) and states no verdict.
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
| `services` | Slice A records (D-6) |
| `images`, `runners` | Slice B records (D-10, D-12) |
| `os_advisories`, `counts` | Slice C records and their own severity counts (D-13) |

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
and, per service record, `service`, `declared_version`, `environment`, `status`, `eol`, `file`
and `line`.
**Why.** The framework must stop and inspect the repository when the audit did not look. Absence
therefore has to mean unknown, and "looked and found nothing" needs its own state.

#### D-5 — Lifecycle results stay outside the advisory gate

**Decision.** Service and distribution lifecycle results do not change `--fail-on`, advisory
counts, `rank`, a project's `status` or the exit code. Coverage `partial` or `unknown` adds a
`limits` entry and a summary line. Slice C advisories have their own counts and do not gate in
the first delivery (OQ-3).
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
and one end-of-life date per release line. MongoDB's source is the
[MongoDB Software Lifecycle Schedules](https://www.mongodb.com/legal/support-policy/lifecycles).
`audit` never fetches the table. A maintainer updates it by PR against the vendor page and changes
`checked`. A release line absent from the table is `unknown` with reason `unlisted_release`. When
`as_of` is more than 180 days after `checked`, the run adds a `limits` entry naming the table's age.
PostgreSQL, MySQL and Redis are each added as one table entry plus fixture rows, with no new code
unless the tag rule differs (`major` for PostgreSQL).
**Why.** An embedded table makes the result the same offline, in CI and in replay, which is how the
Node.js schedule already behaves. A vendor page has no commit to pin, so the table records the date
it was checked instead.

#### D-8 — Rendering

**Decision.** `report.html` gains a **Service maintenance** section after the project sections: one
sortable row per declaration with service, environment, file and line, image, declared version,
status, end-of-life date, source link and date checked. `eol` and `unknown` rows sort first.
`summary.md` gains one line with counts of `eol`, `unknown` and `supported` declarations. Labels
follow the [shared maintenance terminology](../../../docs/audit/rules.md#shared-maintenance-terminology).
**Why.** A reader must see that CI and development run different end-of-life servers.

#### D-9 — The declared server is shown beside its driver finding

**Decision.** A library record whose `name` or `fix.package` is a client package of a service in
the table (for MongoDB on npm: `mongodb`, `mongoose`) gains `related_services`, a list of service
names. The report row for that library lists each matching service declaration with its
environment, declared version and status. `audit` adds no compatibility statement.
**Why.** The pilot's audit proposed `mongodb` 7.10.0 while CI ran MongoDB 4.0, and driver 7.6
dropped Server 4.2 and earlier. Showing the server beside the finding is the audit's part; judging
the pair is the framework's.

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
  environments with their declared versions and statuses, with no compatibility wording. Verified
  by `TestRelatedServiceOnDriverFinding`.
- **AC-A8 — Stale table.** With `as_of` 181 days after `checked`, `limits` names the table's age;
  at 180 days it does not. Verified by `TestLifecycleTableAge`.
- **AC-A9 — Replay and documentation.** Raw replay restores `platform` without the checkout and
  rejects altered declaration evidence. `docs/audit/findings-schema.md` documents every D-3, D-4
  and D-6 field, and `docs/audit/rules.md` has the service rules in the three-heading form.
  Verified by `TestReplayPlatform` and the new rows of `TestRulesDocumented`.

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
  `FROM node:12-alpine`. The fixture keeps those line numbers.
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
  specification owns only its input, AC-A7.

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

**Slice A.** Phase 1: confirm each MongoDB date on the vendor page, write `services.json` with
`checked`, and write the §7 fixtures. Phase 2: `imageref.go` and lifecycle (`TestServiceLifecycle`,
`TestLifecycleTableAge`). Phase 3: readers and coverage (`TestDiscoverServices`,
`TestDiscoveryExecutesNothing`, `TestPlatformCoverage`). Phase 4: model, report, replay, goldens
and user pages (AC-A5 to AC-A9).

**Slice B.** Phase 1: answer OQ-2 and OQ-4; write `distros.json`. Phase 2: `dockerfile.go`
(`TestDockerfileStages`, `TestImageReference`). Phase 3: `sbom.go` and distribution results
(`TestDistributionEvidence`, `TestImagePlatforms`). Phase 4: runners, evidence mode, report.

**Slice C.** Phase 1: with owner approval for the requests, capture OSV answers for the fixture
packages and confirm they carry distribution-fixed versions (halt condition 8). Phase 2: version
ordering. Phase 3: matching, unknown states and counts. Phase 4: report and user pages.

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
  documentation and 06 for Yarn and Bun. **Recommended:** keep this file name, deliver it as three
  PRs outside the numbered stack from a worktree cut from `stage` after 04 merges, and renumber
  only if the owner wants it inside the stack.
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
date on its vendor page before writing it into a table and record the date checked. Slice C
needs the owner's word before any live OSV request.

Report an unresolved tag, a missing inventory or a stale source as unknown, never as clean.
Keep lifecycle results out of advisory counts, rank, --fail-on and the exit code.

Run every AC of the slice and AC-X1, then finish with the DoD. Ask an independent verifier:

"Verify Dependency Audit 05 slice <A | B | C>. Read the specification and the run log. Run each
AC's test. Confirm no process is started and no network is used. Load a findings file written
before this feature and confirm the report states unknown coverage. Compare the diff with §3.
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
