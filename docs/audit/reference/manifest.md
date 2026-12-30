# Saved run manifest

[Dependency Audit](../README.md) · [Data formats](../findings-schema.md)

[Run manifest schema](#run-manifest-schema) · [Layout and saved inputs](#layout-and-saved-inputs) · [Replay inputs](#replay-inputs) · [Runtime capture](#runtime-capture) · [Digest availability](#digest-availability) · [Comparison context](#comparison-context) · [Publisher advisories](#publisher-advisories)

## Run manifest schema

[Excluded locks](#excluded-locks-and-manifest-drift) · [Timings](#timings-and-cache) · [Project passes](#project-passes-and-raw-evidence)

When a run selects workspace members, `raw/run.json` adds `selection.projects[]`.
Each entry identifies a project by `dir` and `ecosystem`, records the selected
project-relative `members` and linked-workspace `closure`, and gives `counts.prod`,
`counts.dev`, `counts.exclusive` and `affected_outside`. The counts describe affected
copies and use each copy's strongest scope across the selected members. Whole-project
totals are retained in `findings.json` and displayed alongside the selection in the
digest.

## Layout and saved inputs

`raw/run.json` uses `zazzles.audit.run/v1`, described by
[`zazzles.audit.run.v1.schema.json`](../schema/zazzles.audit.run.v1.schema.json). It shares the
findings metadata fields and records `mode` (`run` or `external`) and `ecosystem_filter`. Its
`limits` records pre-normalization limits. Their parser-derived counterparts are reconstructed
from evidence during replay.

A bundle holds each file once: `findings.json` and `remediation.json` at the top level, and
under `raw/` the manifest, tool evidence, `remediation-inputs.json.gz` and, with
`--evaluation-trace`, `evaluation-trace.jsonl.gz`. `raw/run.json` names neither `evidence.json` nor
[`remediation-plan.json`](records.md#remediation-plan): `audit query validate` builds both again to
check them, and `report.html` and `digest.md` show the plan as before. It does not name
[`remediation-plan.html`](../guides/remediation-plan.md) either, and `validate` does not check the page. When a runtime baseline was evaluated or a
project was recognized, the manifest holds the schedule snapshot inline as `runtime_schedules`:
the `snapshot` object and the `sha256` of its canonical bytes. The snapshot
([`zazzles.audit.runtime-schedules.v1.schema.json`](../schema/zazzles.audit.runtime-schedules.v1.schema.json))
lists each runtime's `boundary` rule, the `interpretation` of its source's end dates, its
`sources` (`url`, `revision`, `sha256`, `retrieved`) and its `lines`: each `line` with its
`release`, `prerelease_start`, `lts_start` when recorded for a Node.js line, `active_end` and
`security_end` (the first unsupported day or
month) and `provisional`. `runtime_upgrade` holds `months_before_eol`, the
[setting for the upgrade of a runtime](../guides/maintenance.md#when-audit-plans-an-upgrade-of-the-runtime) from the target.
Every run has it. A replay reads it here and never in the target, `ingest --raw --reevaluate` keeps it, and a run of an older
build without it gets 6 there. The manifest also holds the support dates of libraries inline as
`support_dates`: `assessed_at`, the time every status is computed for, the `snapshot`, its `sha256`,
and `public_defaults`, the directories of the Python projects whose settings and `pyproject.toml` lead
only to the public index. The snapshot
([`zazzles.audit.support-dates.v1.schema.json`](../schema/zazzles.audit.support-dates.v1.schema.json))
has an `id`, its `retrieved` date and `products`, each with its source `url`, the day it was `checked`,
its `packages` (`purl`, and the `lines` a package has when it lacks some) and its `lines` (`line`,
`until`, `ended`, and an own `source` when the publisher states the date). A bundle without
`support_dates` gets no support fields on replay. Bundles written before this layout also kept
`raw/enrichment.json`, `raw/remediation.json` and an uncompressed `raw/remediation-inputs.json`;
they are still read, and a bundle that shows both layouts is rejected. For such a bundle,
replay verifies the saved companion against its digest and compares it with the re-derived one
as decoded values, without the `id`, `copy`, `covered_copies`, `anchor` and `anchor_fallback`
fields the newer build adds and the `ledger` it no longer writes.

## Replay inputs

`audit ingest --raw` accepts the bundle directory or its `raw/` child; it reads `run.json` from
`raw/` and `findings.json` and `remediation.json` from the bundle directory. A `raw/` folder
copied alone replays only when its manifest names neither file; otherwise ingest fails naming
the missing file. `reevaluated_from` and `evaluation_trace` appear only on bundles that
`--reevaluate` and `--evaluation-trace` wrote.

## Runtime capture

For every recognized project the manifest holds `runtime_lifecycle` inline
([`zazzles.audit.runtime-lifecycle.v1.schema.json`](../schema/zazzles.audit.runtime-lifecycle.v1.schema.json)):
its `schema`, `algorithm`, `assessed_at`, `captured_by` (`run` or `external`), the `schedule`
`id` and `sha256` it is read against, the recognized `projects`, the `declarations` and the
discovery `limits` (`runtime_declaration_cap`, `runtime_declaration_unreadable:<file>`,
`runtime_discovery_limit`, `runtime_project_excluded:<dir>`). `lifecycle_replayed_by` is
`ingest_raw` or `enrich` when that command derived the rows again from a saved object; fresh
runs and external ingests omit it. A `reevaluated_from` written for an older lifecycle algorithm
records it as `lifecycle_algorithm`, and omits `candidate_evaluation_version` when the bundle
has no saved candidate assessment. A `--runtime-evidence` record follows
[`zazzles.audit.runtime-observation.v1.schema.json`](../schema/zazzles.audit.runtime-observation.v1.schema.json);
the bundle keeps its digest, not the file.

## Digest availability

`digest` records `digest.md` as `path` and `sha256`, with `over_cap` when the file still
exceeds 32 KB after the overflow rules and was written whole, and `dependencies` records
`dependencies.jsonl`. Both are absent when a covered location or remaining entry could not be
placed in any row, or when a record still exceeds its byte budget after every cut: then neither
file is written, `limits` gains `digest_unbalanced` or `digest_record_over_cap`, the console
prints one line saying so, and the exit code is unchanged. Both codes describe the publish,
not the evidence, and are dropped when a bundle is read again.

## Comparison context

`comparison_context` is present only on a run given `--comparison-context`. It records the path
`raw/comparison-context.json` and its SHA-256. That file (`kind` `capture`) keeps the caller's
`declared` context apart from what the audit `observed`: audit version and evaluator, assessment
time, scope, threshold, ecosystem filter, release-age floor, discovery, each project's tool,
version and pass results, and the inventory of regular inputs (`path`, `role`, `state`
`present`, `absent` or `unsupported`, `size`, `sha256`) hashed before and after the audit, with
`inputs_stable`. Validation, ingest and replay check the file against its digest; `audit
compare` uses it to bind two run folders. See
[Compare two saved audits](compare.md#compare-two-saved-audits).

## Excluded locks and manifest drift

`excluded_locks` is present only when discovery excluded a workspace member's own lock. Each
entry has the `owner` project directory, the `member` directory, the target-relative `path`, and
the lock's `size` and `sha256` as read at run time, with `declared_not_locked`: the names the
member's `package.json` declares that the lock's root entry lacks. A project's
`manifest_drift`, present only when not empty, lists the declarations of the project's manifests
(`manifest`, `name`, and `range` for a plain range) that the saved lock's root or importer entry
lacks. For a Yarn project it lists the declarations no `yarn.lock` entry resolves, computed from
the saved lockfile and `yarn_declarations`. Neither records file content.

## Publisher advisories

`publisher_advisories` is present only on a run or external ingest given `--publisher-advisories`. It
records the path `raw/publisher-advisories.json` and its SHA-256. That file holds what Audit asked
and got. A replay makes the same findings from it without a request; see
[Publisher advisories](../findings-schema.md#publisher-advisories) for the findings.

| Field | Meaning |
| --- | --- |
| `keyed` | Whether `ZAZZLES_AUDIT_GITHUB_TOKEN` was set. The token is never saved. When GitHub refuses it, the rows left open for that reason have the `cause` `HTTP 401, token refused`. The `cause` `npm registry` with the state `rate_limited` names the npm registry's limit; without a cause it was GitHub's |
| `packages[]` | Each public package with the `repositories` asked and its `state`: `checked`, or the reason why not, with a short `cause` for a failure. When no advisory of its repositories names it, Audit asks GitHub's Advisory Database where the known advisories were published and asks there too; `published_elsewhere` means that the database has advisories for it, but no repository that was asked names it |
| `repositories[]` | Each repository with `state`, `fetched_at` and the published advisories that concern the installed packages, with ranges and fixes as the publisher wrote them |
| `not_public[]` | Installed versions not proven to come from a public registry. No request was made for them |
| `gaps[]` | Projects that were not audited, or whose lockfile or requirements hold entries that were not checked |

Without the token GitHub answers 60 requests an hour. Give a token without any permission. Audit
sends it to `api.github.com` only, and does not read `GITHUB_TOKEN` or `GH_TOKEN`.

## Timings and cache

`timings` and `cache` describe the run that wrote the manifest. They are not evidence: a raw
replay writes its own `timings` and omits `cache`, because it consults no source.

| Field | Meaning |
| --- | --- |
| `timings.total_ms` | Milliseconds from the start of the command until the manifest was written |
| `timings.phases[]` | `name` and `ms` for each phase that ran, in this order: `discover`, `native_audit`, `copy_graph`, `advisories`, `freshness`, `candidate_capture`, `candidate_evaluation`, `usage_scan`, `digest`, `projection`, `render`, `publish`. `candidate_capture` is time inside registry and package advisory fetches, prefetch included; `candidate_evaluation` is the rest of evaluation |
| `cache.dir` | How the shared cache directory was chosen: `user-cache`, `env` (`ZAZZLES_AUDIT_CACHE`) or `flag` (`--cache-dir`). The path is never recorded |
| `cache.enabled`, `cache.disabled_reason` | Whether the cache was used; when not, `flag` (`--no-cache`) or `unwritable` |
| `cache.sources[]` | One entry for each source the run consulted, from `osv`, `nvd`, `epss`, `kev`, `registry`, `schedules`, `publisher`, `repository` and `deps_dev`, with network `requests`, cache `hits`, `oldest_hit_age_s` when there were hits, the age limit `limit_s` applied in this run, and for `nvd` whether requests were `keyed`. For the repository addresses of npm packages, `deps_dev` counts the requests to deps.dev and `repository` those to npm. The saved addresses of both count as `repository` hits |

## Project passes and raw evidence

Each `projects` entry holds the discovered `project` and any coverage decision made before parsing,
the computed `outcome` with optional `outcome_reason`, and the attempted `passes`. A pass has
`scope`, tool `exit` (`-1` for an abnormal invocation or `-2` for an externally supplied file),
an optional process `reason`, and an `input` describing stdout. A missing pass has no entry.
`lock_evidence` identifies the captured lockfile and uses `scope` equal to `lockfile`.
`lockfile_consent` and `lockfile_action` record the response and any approved action.

Evidence lives under `raw/projects/<key>/`, with a numeric key assigned in project order.
A digest covers the exact file bytes. Replay checks the manifest and every declared digest.
Revision metadata from external ingest describes the checkout that was read. It cannot
establish the origin of evidence supplied by the caller.

A Yarn project has one pass with scope `all`, `lock_evidence` for the exact `yarn.lock`, and
`yarn_declarations`, an input for `raw/projects/<key>/yarn-declarations.json`. That file is
canonical JSON holding, for each workspace member, its directory, package name and dependency
maps; the root `resolutions` Audit understands and whether any was not understood;
`default_protocol_changed`, true when the protocol is changed or not known; and
`registry_public`, whether the project's registry settings name only the public registry. A
range that is not a plain version range, such as a URL, a git reference or a path, is saved as
the SHA-256 of `name@range`. A dependency key or a member name that is not a package name is not
saved; the project's limits count the keys. So the file holds no URL or path. Replay reads only
this file, the lockfile and the pass; a changed file, or one whose members differ from the
project's `workspaces`, is rejected.

A project whose ecosystem has no lockfile names an `inventory` instead of `lock_evidence`: an input
for `raw/projects/<key>/inventory.json`, with the `scope` `inventory`
([`zazzles.audit.inventory.v1.schema.json`](../schema/zazzles.audit.inventory.v1.schema.json)). Only
the ecosystems `maven` and `gradle` have one. `audit run` writes it, and `audit ingest --raw` rebuilds the findings from it
and the one pass.

| Field of the file | Meaning |
| --- | --- |
| `level` | Where the packages come from: `resolved`, `locked`, `built` or `shipped` |
| `modules[]` | The root with the `path` `.`, then every other module, sorted by `path`. Each has its `name` and `version`, and the `manifest` it was read from with its `manifest_sha256` |
| `modules[].packages[]` | `name`, `version`, the build tool's own `scope`, `dev` for development only, `direct` when the module declares it, and `missing` for a document that the registry does not hold |
| `modules[].edges[]` | `from` and `to` as `name@version`, with the `requirement` and `scope` of the declaration. An empty `from` is the module itself. An empty `to` means that a package needs the module's own coordinates. At least one end is a package |
| `limits[]` | What was not read or not applied: a `kind` and its `subjects`. For an inventory that the owner supplied, the kind `supplied` has two subjects: the name of the file and its SHA-256 |
| `files[]` | The paths of the target that were read, or looked for, to find the packages, and that are no module's manifest, such as a parent: `path`, `state` and `sha256`, sorted by `path`. The state is `read` for a file that was read, `absent` where nothing was, and `unreadable` for something that was not read, such as a link or a file over a bound. `sha256` is there exactly for `read`. A BOM of the target is read only when it is a module. Absent when there is none |
| `files_not_named` | How many such paths `files[]` cannot hold, for example because of a colon in the path. Absent when there is none |
| `releases[]` | The versions that the registry listed for a package when Audit asked: `name` and `versions` in the registry's order, at most 20,000. Absent when nothing was asked. `audit run` asks for each package with an advisory. `changed` is when the list last changed, a time at or after the publication of each version. `published[]` has the `version` and the time `at` of each version that was asked for by itself, at most ten ([age of a fix target](rules/ecosystems.md#age-of-a-fix-target)). Either is absent when it is not known |
| `releases_at` | The time against which the age of a release is measured, that of the run. Absent when no publish times were asked, as with `--min-release-age 0` or without a vulnerable package |

The list lets a reader compare the saved run with a commit. The commit must hold every manifest and every
file with the state `read` with the same digest, and nothing at a path with the state `absent`. With another
file there, the packages can be others. A path with the state `unreadable`, and one that only
`files_not_named` counts, cannot be compared, so such a run cannot be shown to match a commit.

A project with an inventory has at most one pass, with the scope `all`. A project that was read and
not scanned has an inventory and no pass. One that was excluded, or failed before, has neither. Without a
pass, the `status` of the project says why.
When OSV-Scanner used an `osv-scanner.toml` beside the root manifest, the project holds it in `sources` as
one entry: the `source` `osv-scanner.toml` and its saved copy as `raw`, in the form of the `sources` of a
Python input. Without `sources`, the pass used none. The file can hide advisories, so a
reader that compares the run with a commit compares it too.
Replay and `audit query validate` refuse a file that is missing, larger than 64 MiB, changed or of another shape, and one whose
modules differ from the project's `workspaces`.

Composer projects retain the exact `composer.json` as `composer_manifest` with scope
`manifest`, alongside `lock_evidence` for the exact `composer.lock`. Live Composer passes
include a separate `stderr` reference and digest, even when stderr is empty. The stdout
and exit are recorded separately. Replay validates those inputs and results without
Composer or the checkout.

Python projects in the manifest carry a `python` array. Each entry stores the project-relative
`source`, `scope`, prepared `snapshot`, original files in `sources` with their `raw` evidence
references, the tool `pass` with its exit status and stdout digest, and optional `diagnostics`
with the stderr digest. Raw replay checks these digests, then reads the saved JSON and snapshot
without invoking either tool. Raw evidence can contain paths and other private input details.
