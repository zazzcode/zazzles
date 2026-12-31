# Dependency Audit data formats

[Dependency Audit](README.md)

Use [`audit query`](query.md) for targeted answers. For direct readers, start with
[schemas and encoding](#schemas-and-encoding) and check project coverage before using totals.

| File or topic | Fields |
|---|---|
| `findings.json` | [Root](#findings-schema) · [Provenance](#run-provenance) · [Totals](#repository-totals) · [Copies](#installed-copy-evidence) |
| Project inputs | [Projects](#projects) · [Python](#python-inputs) · [Composer](#composer-inputs) · [Libraries](#libraries-and-paths) |
| Advisories | [Fixes](#advisories-and-fixes) · [Enrichment and ordering](#enrichment-and-ordering) |
| Platform | [Declarations](#database-and-image-declarations) · [OS evidence](#container-os-evidence) · [Lifecycle](#runtime-lifecycle) · [Maintenance](#runtime-and-package-maintenance) |
| `remediation.json` | <a id="candidate-evidence"></a>[Candidate evidence](reference/candidate-data.md#candidate-evidence) · [Trace](reference/candidate-data.md#evaluation-trace) · [Inputs](reference/candidate-data.md#saved-candidate-inputs) |
| `digest.md` and `dependencies.jsonl` | <a id="digest-and-dependency-records"></a>[Record fields](reference/records.md#digest-and-dependency-records) · [When files are absent](reference/manifest.md#digest-availability) |
| Saved evidence | <a id="run-evidence"></a>[Run evidence](reference/records.md#run-evidence) · <a id="usage-evidence"></a>[Usage](reference/records.md#usage-evidence) · <a id="comparison-evidence"></a>[Comparison](reference/records.md#comparison-evidence) |
| `raw/run.json` | <a id="run-manifest-schema"></a>[Run manifest](reference/manifest.md#run-manifest-schema) · [Replay inputs](reference/manifest.md#replay-inputs) |

## Findings schema

`findings.json` uses schema identifier `zazzles.audit/v1`, described by
[`zazzles.audit.v1.schema.json`](schema/zazzles.audit.v1.schema.json). Consumers should inspect
project status and discovery coverage before interpreting counts.

| Key | Meaning |
|---|---|
| `schema` | Findings schema identifier |
| `generated_at` | RFC 3339 time at which this findings file was generated |
| `audit_version` | Original producer version, or `dev` for a local build |
| `target` | Base name of the repository |
| `target_revision` | Checkout commit SHA, when available |
| `scope` | Requested scope, `all`, `prod` or `dev` |
| `fail_on` | Saved severity threshold, when configured |
| `discovery_incomplete` | True when discovery left part of the repository unwalked or unaudited; `limits` names what |
| `layout` | `empty`, `single`, `workspace` or `monorepo` |
| `ecosystems` | Sorted ecosystems detected, including excluded projects |
| `limits` | Run and project limitations |
| `projects` | Sorted by target-relative directory, then ecosystem |
| `advisory_details` | [Enrichment state](#enrichment-and-ordering) when recorded. Check each advisory for the evidence available to it. |
| `run` | The [identity of the run](#run-provenance), effective options, producer and tool provenance, and subsequent enrichment steps |
| `totals` | Repository counts with each unit identified |
| `remediation` | Installed copy assessment states and the optional companion reference |
| `platform` | Database driver, server, container declarations and bound image OS evidence when present |
| `runtimes` | The runtime lifecycle of every recognized project, derived from the saved declarations; absent from bundles written before lifecycle capture |

The `run` and `totals` fields are optional for older bundles. Older audit binaries that
strictly validate fields may reject newer bundles.

### Schemas and encoding

The [schema directory](schema/) contains draft 2020-12 schemas for saved and exchanged data.
See [`audit query schema`](query.md#schema-kind) for the kinds available from the binary.

| File | Schema |
|---|---|
| `findings.json` | [`zazzles.audit.v1.schema.json`](schema/zazzles.audit.v1.schema.json) |
| `remediation.json` | [`zazzles.audit.remediation.v1.schema.json`](schema/zazzles.audit.remediation.v1.schema.json) |
| `raw/run.json` | [`zazzles.audit.run.v1.schema.json`](schema/zazzles.audit.run.v1.schema.json) |
| `raw/remediation-inputs.json.gz`, decompressed | [`zazzles.audit.candidate-inputs.v1.schema.json`](schema/zazzles.audit.candidate-inputs.v1.schema.json) |
| `runtime_schedules.snapshot` in `raw/run.json` | [`zazzles.audit.runtime-schedules.v1.schema.json`](schema/zazzles.audit.runtime-schedules.v1.schema.json) |
| `support_dates.snapshot` in `raw/run.json` | [`zazzles.audit.support-dates.v1.schema.json`](schema/zazzles.audit.support-dates.v1.schema.json) |
| Each line of `dependencies.jsonl` | [`zazzles.audit.dependency.v1.schema.json`](schema/zazzles.audit.dependency.v1.schema.json) |
| `raw/comparison-context.json`, and the `--comparison-context` declaration | [`zazzles.audit.comparison-context.v1.schema.json`](schema/zazzles.audit.comparison-context.v1.schema.json) |
| `audit compare` summary and detail records | [`zazzles.audit.comparison.v1.schema.json`](schema/zazzles.audit.comparison.v1.schema.json) |
| The `audit compare --objective` file | [`zazzles.audit.comparison-objective.v1.schema.json`](schema/zazzles.audit.comparison-objective.v1.schema.json) |
| `evidence.json` | [`zazzles.audit.evidence.v1.schema.json`](schema/zazzles.audit.evidence.v1.schema.json) |
| [`remediation-plan.json`](reference/records.md#remediation-plan) ([`remediation-plan.html`](guides/remediation-plan.md) is drawn from it) | [`zazzles.audit.remediation-plan.v1.schema.json`](schema/zazzles.audit.remediation-plan.v1.schema.json) |
| [`remediation-work.json`](reference/records.md#the-record-of-the-work), and the list of pull requests at the beginning of `remediation-plan.html` | [`zazzles.remediation.plan-work.v2.schema.json`](schema/zazzles.remediation.plan-work.v2.schema.json) |
| `audit compare --format evidence`, and its `--advisory` or `--library` lookup | [`zazzles.audit.comparison-evidence.v1.schema.json`](schema/zazzles.audit.comparison-evidence.v1.schema.json) |
| Each saved `inventory.json` | [`zazzles.audit.inventory.v1.schema.json`](schema/zazzles.audit.inventory.v1.schema.json) |
| Each saved `usage.json` | [`zazzles.audit.usage.v1.schema.json`](schema/zazzles.audit.usage.v1.schema.json) |
| `runtime_lifecycle` in `raw/run.json` | [`zazzles.audit.runtime-lifecycle.v1.schema.json`](schema/zazzles.audit.runtime-lifecycle.v1.schema.json) |
| `--runtime-evidence` input | [`zazzles.audit.runtime-observation.v1.schema.json`](schema/zazzles.audit.runtime-observation.v1.schema.json) |

An inventory names the files of the target that decided it: the manifests with their digests, and in `files`
every other path that was read or looked for, with what was found there. A path that no saved run can hold is
not in the list; `files_not_named` counts those.
[How a reader compares them with a commit](reference/manifest.md) is in the reference of the run manifest.

The schemas use only `$schema`, `$id`, `$defs`, local `$ref`, `type`, `properties`, `required`,
`additionalProperties`, `items`, `enum`, `const`, `oneOf` discriminated by a `const` property,
`minimum`, `minItems`, `maxItems`, `pattern` and `description`. Most objects are closed
(`additionalProperties: false`). The `Input`, `PythonInput` and `PythonMarkers` definitions
allow extra properties in both the findings and run schemas. The dependency schema
also leaves `ecosystem_detail` open for tool-specific fields.
Fields that are deprecated keep their schema entry, and the
entry's description begins with or contains `Deprecated:`.

A bundle is validated in one of two modes chosen from its own `raw/run.json`. It is **current**
when it uses the [single-copy layout](reference/manifest.md#layout-and-saved-inputs) and its `candidate_evaluation_version` equals the
build's evaluator or is absent. Otherwise it is **legacy**: every object accepts unknown
properties and only the top-level `schema` is required, while the types, enums and patterns of
known properties still apply. A valid legacy record can still require [evaluator migration](guides/saved-audits.md#compatibility) for a particular command.

`findings.json` and `remediation.json` are compact: `encoding/json` without indentation and one
trailing newline. `--pretty` on `run`, `ingest` and `enrich` indents both by two spaces and is
recorded as `run.options.pretty`; `ingest --raw` writes a bundle the way its record says.
`raw/run.json` stays indented.

### Run provenance

`findings.json` and `raw/run.json` carry the same `run` record when raw evidence exists.

| Key | Meaning |
|---|---|
| `id` | The ID of the run that collected the data, a UUIDv7. IDs in order are runs in order. A replay, `report` and `enrich` keep it |
| `generated_at` | When the run collected the data. The `generated_at` at the top of the file says when the file was written, so a replay changes only that one |
| `worktree` | Whether `target_revision` is all that was audited: `clean`, `dirty`, `no_git` or `unknown`. See [the state of the checkout](guides/saved-audits.md#the-state-of-the-checkout) |
| `command` | Original `run` or external-file `ingest` command |
| `options` | Effective `scope`, `ecosystems` filter, `fail_on`, `sources`, `offline`, `max_age`, `remediation_facts`, `min_release_age` (with remediation facts, and for a run with a Maven or Gradle project, also one that failed), `inspect_artifacts`, `package_freshness`, `package_freshness_include` and `pretty`. Live runs also record `timeout` and `no_input`. Durations use Go duration syntax. |
| `args` | Equivalent normalized option tokens. Supply target, output and external input arguments separately. The same options can produce updated results when sources change. |
| `build` | Binary `audit_version`, and `vcs_revision` and `vcs_modified` when carried by the build |
| `tools` | Version evidence for tools with captured passes. `origin` is `observed` or `supplied`. Optional `runtime` has a `name` and `version` when the audit has existing runtime evidence. |
| `prompt_allowed` | Whether the audit could offer the lockfile prompt after CLI and environment checks |
| `steps` | Completed `enrich` operations in order. Each step records its own `build`, `args` and advisory `options`. |

`id`, `generated_at` and `worktree` are all there, or none of them is. A run of an earlier build has none, and no command adds them.

The provenance object excludes paths, raw command arguments and environment values. A record
with enrichment steps only means the original settings are unknown. Raw replay preserves the
saved provenance and rebuilds totals from the applicable evidence.

### Repository totals

| Key | Unit |
|---|---|
| `records`, `records_prod`, `records_dev` | Project-specific affected package-version records and their scope |
| `records_with_fix`, `records_without_fix` | Affected records partitioned by `fix.available` |
| `copies` | Count of affected installed copies when the selected findings have complete copy evidence |
| `advisories` | Repository-distinct advisory IDs by display severity |
| `advisories_prod`, `advisories_dev` | Distinct IDs within each scope. The same ID can occur in both scopes. |
| `advisories_by_tool_severity` | Repository-distinct IDs by tool label; use `advisories` when quoting one severity split, since it applies `band_source` |
| `occurrences` | One count by display severity for each record and advisory ID pair |
| `project_advisory_sum` | Sum of project-distinct advisory counts by display severity |
| `band_source` | `ordering` when advisory details are enabled, with per-advisory tool fallback. Otherwise `tool`. |

Severity groups have integer `critical`, `high`, `moderate`, `low`, `info` and `unknown`
counts. Duplicate IDs use the strongest band for the unit being counted. The ID is the npm
registry advisory ID when present or the first original tool ID. Enrichment aliases do not merge
IDs. The per-project `counts` field retains the tool labels. Abandoned-only package records
appear in maintenance reporting.

### Installed copy evidence

For supported npm, pnpm and Yarn lockfiles, the `remediation.json` companion can enumerate all
locked instances of flagged package names. The findings `remediation` record uses a fixed
`path`, `sha256` and `schema` when the companion exists. Each entry under `projects` records
the `dir`, `ecosystem`, copy coverage in `copies` and, when applicable, `reasons`.
Coverage is `computed`, `partial`, `unsupported` or `not_requested`. A package-version
record has `affected_copies` when its affected copy count is established. The companion is
described by [`zazzles.audit.remediation.v1.schema.json`](schema/zazzles.audit.remediation.v1.schema.json).

The `zazzles.audit.remediation/v1` companion preserves `location`, `scope`, version and
assessment (`affected`, `clear`, or `unknown`). A `record` links an affected copy to its
library, `dependents` describe resolving edges, and `paths` show short routes from controlling
manifests. Unresolved or excluded copies include a reason. The optional `bundle_owner` and
`override` properties carry only supported evidence. A declared override's `verified` flag
distinguishes a projected constraint from evidence it produced the lockfile. The raw manifest
references a bounded `copy_declarations` projection when captured, and the project's usage
scan as `usage_evidence` ([Usage evidence](reference/records.md#usage-evidence)). Raw replay checks the
companion digest and the original evidence used to produce the copy assessment.

Each copy carries a version-free `id` and the `anchor` it is built from, so a copy keeps its ID
when it is upgraded. The anchor is the repository-relative manifest path followed by the
dependency names along the copy's shortest path, joined by `>`, for example
`package.json>express>body-parser>qs`. A name is the one the parent uses, so an alias
(`"b": "npm:a@1"`) has its own anchor. Among equally short paths the byte-first is used. When
two copies of a project share an anchor, each appends `#` and its location; a copy without a
path uses `unattributed>` and its location; both carry `anchor_fallback: true` and change ID
when the location does. The `id` is `c-` and the first 10 hex digits of the SHA-256 of `dir`,
`ecosystem` and the anchor, separated by newlines, or 16 digits for copies whose 10 digits
collide. A copy's ID also changes when the path its anchor uses disappears or a shorter or
byte-earlier path appears.

Each copy's optional `members` array records the members that reach it as `{dir, scope}`,
sorted by directory. Directories are relative to the project and include the root as `.`.
Each assessed project records `member_closures` with the member and the linked members it
reaches. When the graph cannot distinguish member reach, the project may record
`member_attribution_unavailable` with the reason.

### Database and image declarations

`platform` records the assessment date (`as_of`) and compatibility table digest
(`table_sha256`). Its `images` list keeps each declaration's `id`, `file`, `line`, `source`,
`environment`, `role`, image `reference`, repository, tag, digest, platform and evidence state.
A floating or unresolved declaration supplies a coverage reason.

`services` links a database `product`, declared version and lifecycle evidence to its `image_id`.
The `checked` date records when the vendor table was verified. The `drivers` list holds locked
package evidence with project, ecosystem, scope, role, version constraints and a
repository-relative input. When publication evidence exists, `release_age_days` and
`old_locked_release` show release age independently of vendor support. Composer overrides are declared solver inputs
(`runtime_override` and `extension_override`). `php_runtimes` holds validated caller-supplied
`php` and `ext_mongodb` versions bound to a project, environment and digest.

`compatibility` compares a known `driver_version` against the declared database server.
`candidate` identifies a proposed version. `association` distinguishes a linked configuration
from a possible association.
`runtime_status` and `extension_status` are assessed separately from the server `status`,
with separate `runtime_source` and `extension_source` evidence where available.
`runtime_basis` distinguishes a repository declaration from a supplied environment version.
`connections` preserves sanitized association evidence. `platform_evidence` in the raw
manifest binds the sanitized platform assessment for replay. Platform results have their
own count units.

### Container OS evidence

`platform.image_os` holds the vendor lifecycle table digest and check date, image declarations,
bound image subjects, and any association issues. Each entry in `declarations` references an
existing `platform.images[].id`. `declared` records the lifecycle and release when an image tag
includes an explicit distro version. `no-report` means observed coverage is unknown.

`subjects` is keyed by `manifest_digest` and `platform`. The `associations` array references every
verified declaration and captures the binding hash, checks performed, and index digest when
present. `observed` holds the distribution, release and lifecycle independently of the declared
hint. `report` records the Trivy export hash, scanner version, scan time, optional database
update time and the producer's completeness assertion. `packages` keeps the inventoried name,
revision and architecture. `findings` keeps the exact installed package, advisory ID, available
fixed revision, severity and source. `finding_count` can be zero only when the supported result
was assessed with matching complete evidence. An incomplete result may still retain validated
positive findings. Invalid associations, unsupported distributions and missing or incomplete
evidence are explicit coverage states.

The image assessment is part of the digest-bound `platform_evidence` replay snapshot. Raw
Trivy inputs and their image configuration are excluded from the run bundle. The repository
`totals` and CI gate still measure application dependencies. [Image report binding](image-os-evidence.md)

### Runtime lifecycle

`runtimes` is derived only from the `runtime_lifecycle` object in `raw/run.json`, the schedule
snapshot saved beside it and its `assessed_at`, so replay with a later clock or binary
reproduces it. It is never a finding. [Rules](reference/rules/lifecycle.md#runtime-lifecycle)

| Key | Meaning |
|---|---|
| `algorithm` | Derivation rules, `audit-lifecycle-2` |
| `assessed_at` | The assessment's single clock read, RFC 3339 UTC; equal to `generated_at` of the run that captured it |
| `schedule` | The snapshot's `id`, `sha256`, `retrieved` date and `age_days` at `assessed_at` |
| `summary` | One row per project, runtime, environment and context, plus a `project` row for every recognized project |
| `declarations` | The saved declarations the rows are derived from |
| `limits` | Discovery limits and the snapshot's runtime limits |

A `summary` row records `project`, `ecosystem`, `runtime`, `environment` (`project`,
`platform`, `local`, `lock`, `ci`, `build`, `runtime`, `audit_tool` or
`observed:<environment>`) and `context` (`<workflow>#<job>`, a Dockerfile, or
`<compose file>#<service>`; empty otherwise). `governing` is `exact` when exact releases or
lines govern, `floor` when floors or ranges govern and `none` without a governing line. `lines`
lists every governing line with its `status` (`supported`, `ending`, `eol` or `unknown`),
`end`, `precision` (`day` or `month`) and `provisional`; the row's `status` is the most severe.
`listed` holds declared lines that do not govern, each with its `kind`. `conflict` is true when
two single-valued governing pins name different lines. Setup matrices retain all known lines
as a set and expose floating alternatives with `floating_tag`. A floating alternative makes
an otherwise supported row unknown. A row names no
line to move to. The one target of a project is in the companion's
[runtime baseline](reference/candidate-data.md#where-the-version-comes-from). `reasons` explains the status, such as
`no_declaration`, `detector_interpreter` or `older_than_oldest_listed_eol`, and `limits` adds
`deployment_unobserved` to a project without a `runtime` or `observed:*` row. A Java `project`
row also has `image_java_not_read`. A Java row has `vendor` (`not_read`) and `sources`: the `url` of each
page that the status rests on and the day it was `retrieved`.
[The Java line](reference/rules/lifecycle.md#the-java-line)

The report's `Runtime lifecycle` section, the lifecycle block of the report and `summary.md`, the
digest's run condition and `audit query runtime` render these rows, the companion's runtime
baseline and the `lifecycle_replayed_by` and `candidate_assessed_at` fields of `raw/run.json`;
they add no field to `findings.json`, `evidence.json` or a comparison.
[Query lines](query.md#runtime)

Each declaration has an `id` (`rd:` and a SHA-256), `project`, `runtime`, `source`, `file`,
`line`, `field`, `environment`, `context` and `binding` (`direct`, `inherited`, `indirect`,
`observed` or `detector`). `declaration` is the cleaned text, with nonprinting runes such as a
byte order mark or a zero-width space and local paths removed; `kind` and `normalized` are read
from that text. Text longer than 256 bytes after cleaning is cut to 256 bytes, with `kind`
`unresolved` and the limit `declaration_oversized`. `kind` is
`floor`, `range`, `missing_minimum`, `exact`, `line`, `floating`, `unsupported_syntax`,
`unsupported_implementation`, `disabled`, `unresolved` or `file_reference`, and `normalized`
lists the line keys it names, with up to four digits per component. A declaration outside that
bound keeps its text with `unsupported_syntax` and no line. A container stage adds `stage_role` (`final`, `build` or
`undetermined`), `server_role` (`server`, `cli` or `none`) and `ref`, `img:` and the
`platform.images[].id` it was read from. `resolves_to` is what a declared name stands for: the image of the
stage that `FROM` names, or the only version of the matrix key that a setup step names. A lock target adds its environment `marker`, and a
measured release its `record_sha256`, the SHA-256 of the record file. No declaration holds both
a `path` and a `sha256`, so tools that copy a bundle's bound files find no new reference.
Saved findings must use target-relative declaration files and safe display text. A row's
declaration IDs must match its project, runtime, environment and context. Inherited
declarations are attributed to their owning project even when the source file is elsewhere
in the target.

### Projects

- `dir` is target-relative. The root is `.`. `name` is the package name or directory, and
  `language` is a display label. `ecosystem` controls tool selection.
- `workspaces` lists project-relative member directories with `.` first.
- `tool` identifies the manager by `name`. `version` records the observed or supplied version
  when known. `pinned` holds the package manager pin when present.
- `status` is `audited`, `failed`, `no_lockfile`, `unsupported` or `excluded`. `reason`
  explains non-audited outcomes. An array of zero libraries in a non-audited project represents
  missing coverage.
- `lockfile` records its target-relative `path` and `sha256`. The hash is empty when discovery
  found a lockfile but the audit did not capture it.
- `inputs` lists audit passes with bundle-relative `path`, `sha256` and `scope`.
- `counts` holds distinct advisories by `critical`, `high`, `moderate`, `low`, `info` and
  `unknown` severity. The `libraries` count is the number of package-version records.
- The `libraries` array holds those records in package name and version order. Python uses PEP 440.
- `release_age_policy` (`declared`, `floor_minutes`, `effective`) is the captured minimum
  release age of an npm, pnpm or Yarn project, written from the saved declaration and the saved
  floor, so raw replay and `audit report` reproduce it. It is omitted when the declaration was
  not captured, as in a bundle written before this field whose saved declaration records no
  release age; replay never infers one. The run conditions then name the companion's
  `candidates[].release_age`, when present, as the effective minimum. It holds no raw
  configuration text. [Release age](reference/rules/candidates.md#release-age)

| Field | Meaning |
|---|---|
| `release_age_policy.declared` | The project's own setting: `minutes` and `source` (`.npmrc`, `pnpm-workspace.yaml`, `pnpm-11-default`, `.yarnrc.yml`, or Yarn's default named by its evidence: `yarn-packagemanager-default`, `yarn-yarnpath-default` or `yarn-lockfile-default`); or `state` `none` when no supported file sets it and no pnpm 11 or Yarn default applies; `state` `disabled` with `source` for an explicit zero; `state` `unknown` when the pnpm version that supplies the default could not be determined and nothing is set, or when Yarn's `npmMinimalAgeGate` could not be read |
| `release_age_policy.floor_minutes` | Audit's floor in minutes (`options.min_release_age`), `0` when turned off. Present only with candidate evaluation |
| `release_age_policy.effective` | `minutes` and `source` of the minimum candidate evaluation applies, the larger of the floor and the declaration (sources above plus `zazzles-floor`; `0` minutes with `zazzles-floor` when the floor is off and nothing is declared); or `state` `not_applied` when candidate evaluation is off |

### Pins that have to move

`projects[].requires_moves` lists, for each recommended release of a pin in a Python requirements file
or `Pipfile.lock`, the other pins that exclude what the release requires. It needs
`--remediation-facts`. When it is absent, it was not collected. That does not mean that no pin has to
move. [How Audit compares the pins](reference/rules/ecosystems.md#pins-that-have-to-move)

| Field | Meaning |
|---|---|
| `inputs` | The files that pin the package this way |
| `package`, `version`, `extras`, `target` | The pin with its requested extras, and the recommended release: the record's own fix or the plan's target |
| `python` | The project's Python version or line on which conditions were decided. Absent when it is unknown |
| `status` | `known`: every requirement was compared. `partial`: some could not be. `unknown`: the requirements of the release are not known. Only `known` without `moves` says that no listed pin has to move |
| `reason` | Why the requirements are unknown: `not_public`, `target_limit`, `target_time`, `requirements_not_stated`, `requirements_unreadable`, `release_identity_unverified` or a `metadata_` reason. With `partial`, `input_incomplete`: the file has a line whose package, version or condition Audit cannot read for certain |
| `moves` | One row for each requirement that a pin excludes: `package`, `range`, `pinned`, and `constraint` when a constraints file holds the pin. `marker` is the condition PyPI states |
| `moves[].reason` | Why it is unknown whether the pin has to move: `condition_unknown`, `pin_condition_unknown`, `no_exact_version` or `not_comparable`. Absent when it has to |

### One set of versions for the pins

`projects[].pin_set` is one set of versions for the pins of a project's requirements files that takes
the fixes and fits together. It needs `--remediation-facts`. It is absent when no pin has a fix, for a
lockfile, and when Audit did not search. That does not mean that no set exists. Nothing was installed or
tested. [How Audit finds the set](reference/rules/ecosystems.md#one-set-of-versions-for-a-requirements-file)

| Field | Meaning |
|---|---|
| `inputs` | The requirements files |
| `python` | The Python version or line on which the releases fit together. It is a newer line than the project's when only that one has a set. Absent when it is unknown |
| `apart` | Each `package` with different versions in several `files`, because of which these files are not installed together. Then each file that no other one includes has to fit by itself, with its includes. `changes` has the changes of all of them, and can have a package more than once, with another `from` or `to`. The line can stand in a file that one of `files` includes. Absent when the files are one environment |
| `status` | `found`: the changes fit together, as far as Audit could read what each release needs. pip can refuse them because of what is in `not_checked`. `none`: a complete search found no set with any of the fixes. `not_known`: neither can be said. After a limit or a missing answer the status is still `found` when other fixes fit |
| `reason` | With `none`, `no_fix_fits`. With `not_known`, what is missing: a possible other index (`not_public`), the Python version, a file or line, something that Audit cannot decide (`condition_unknown`), an answer or a limit. `address` says that another line installs the package from an address. `two_versions` is one file that states two versions of a package, with what it includes. `line_continued` is a line that ends with a backslash, which Audit does not read yet. `package`, `release`, `file` and `line` name the place |
| `changes` | The pins that get another version: `package`, `from`, `to` and `why`. `fix` is a release for the package's own advisories, `needed` a move for another package |
| `changes[].at` | The lines with today's version: `file`, `line` and `hashes`, when the line has hashes that the new version makes wrong. Hashes on continued lines are not read. Absent in a run of an older build |
| `changes[].clear`, `changes[].reason` | `clear` is `true` when Audit compared the new version with the published advisories of its package and none names it. Otherwise `reason` says why that is not known: `advisory_not_compared`, `advisories_offline`, `advisories_unavailable` or `advisories_limit` |
| `changes[].by` | What today's version does not meet, or what the fix that Audit names does not meet when the set has a later one. Absent when Audit could not read it |
| `left_out` | The fixes with which no set was found, with what stands in the way in `by`. A release between today's and the fix was not tried, so another release can still help. When the files are not installed together, `at` has the lines that keep today's version, and `changes` can have the same package for the lines of another file. An entry with an empty `to` and `by` is a version with an advisory that nothing in its file asks to change, while another file changes it. With a `reason`, Audit does not know whether the fix fits, and `by` can be empty: `condition_unknown` (only something that Audit cannot decide keeps it out, such as a condition, a range, an age or an advisory), `address` (another line installs the package from an address or a path), a limit (`set_tries`, `set_limit`, `set_time`) or an answer that is missing |
| `not_checked` | What pip can refuse the set for. With `no_wheel_for_python` and `source_needs` Audit read what the release needs and used it, but pip has to build it on this Python, which can fail. `source_needs` is a release without any wheel: its needs come from its source archive, and a build can need others. With the other reasons Audit does not know what it needs: `no_wheel` (`source` says why its [source archive](reference/rules/ecosystems.md#needs-from-a-source-archive) does not tell), `address` (a line that installs from an address or a path), `no_exact_version` (a line whose package Audit did not look up) or `no_pins` (a file without an exact version). The packages that no file lists are not checked for advisories, and no entry says so |

An entry of `by` is a requirement or a problem. A requirement has `package` and `release`, or `file` and
`line`, with the accepted `range`; `of` names what the range is for when that is another package or
`Python`, and `condition` is one that Audit could not decide. A `problem` is `no_wheel`,
`no_wheel_for_python`, `withdrawn`, `too_new`, `age_unknown`, `known_advisory` (a published advisory names
the release) or `no_release`.

### Support dates

`projects[].support` says until when each direct dependency's version line gets security fixes that
are free for everyone, and the same for the versions Audit proposes. It is information: it changes no
target, order, count or exit code. The dates come from a snapshot built into Audit, so the run sends no
request for them. Replay uses the snapshot and the time saved in the
[run manifest](reference/manifest.md#layout-and-saved-inputs). When `support` is absent, the bundle did
not record it. That does not mean that the versions are supported.

| Field | Meaning |
|---|---|
| `as_of` | Day for which every status was computed, in UTC |
| `snapshot`, `retrieved`, `stale` | The snapshot's identifier, the oldest day on which one of its sources was read, and `true` when it was more than 90 days old |
| `reason` | `no_lockfile`, or `lockfile_not_readable` when the lockfile or an input was not saved or its format is not supported. A Maven or Gradle project always has this value: Audit does not look up support dates for its packages yet, and the reports say so. Without `packages`, no dependency could be listed; with them, a Python project has another input that could not be read |
| `packages` | One row for each direct dependency and installed version: `name` (the real one, also for an npm alias), `version`, `scope` and `support`. A declared dependency without an installed version has no `version` |
| `directness_unknown` | `true` when the input does not say which packages are direct, such as a requirements file, or when a Python lockfile's `pyproject.toml` was not saved, which needs `--remediation-facts`. Every installed package is then listed |
| `proposed` | Versions Audit proposes for this package: `version`, `role` (`fix` from the record, `recommended` and `alternative` from `remediation.json`) and `support`. An npm fix that updates a direct parent is listed under the parent; with several installed versions of it, under those below the fix |
| `newest` | The newest release that is stable, not deprecated, yanked or without files, and old enough, when it is on another line than the target: `version`, `published`, `support` and `affected` (whether a known advisory covers it; absent when that was not checked). Its line can end before the target's. For Python and PHP `published` is absent, because Audit checks no release age there |
| `newest_reason` | Why there is no `newest`: `not_captured` (the run did not read the package's releases, which needs `--remediation-facts` and a finding), `list_incomplete` or `no_eligible_release`. Without both fields, the target is on the newest line |

A `support` object has these fields:

| Field | Meaning |
|---|---|
| `status` | `supported`: a stated end more than twelve months away. `ending`: a stated end within twelve months. `ended`: the last day has passed, or the source says so without a date. `unknown`: everything else |
| `reason` | Why the status is `unknown`: `no_policy` (no source names the package), `line_not_listed`, `no_end_date` (listed as supported, without an end), `prerelease`, `not_a_release` (git, URL, path or workspace), `source_not_public` or `not_pinned` |
| `line` | The release line, such as `15` or `5.4` |
| `until` | The last day (`YYYY-MM-DD`) or month (`YYYY-MM`) with security fixes, as the source states it. The runtime schedules record the first day without support instead |
| `source`, `checked` | The page that states the date, and the day it was read. A publisher's own date replaces the one of [endoflife.date](https://endoflife.date) |

Paid support is not counted. A package gets a date only when a source names it, so `react-dom` is
`unknown` although `react` has a policy.

### Python inputs

The `python` ecosystem uses tool name `pip-audit` or `osv-scanner`. The `scope_rule` field
records how Python labels production and development. Live pip-audit records `python_markers`
with interpreter `version`, `platform`, and `machine`. Version can be `unknown` when the
tool launcher exposes no version information. When only a major and minor version are available,
the interpreter patch version is unknown. Machine can fall back to Audit's architecture when the
interpreter executable does not identify it. External ingest records historical coverage
without assuming the current interpreter ran the saved audit.

Each `python_inputs` item has a project-relative `source`, `scope` (`prod`, `dev`, or `all`
for a lockfile), and `status` (`audited`, `partial`, `unpinned`, or `failed`). Incomplete inputs carry a
`reason`. `partial` means that Audit checked the exact pins and left out the lines in `not_audited`.
Each of these has a `file`, a `line`, a `kind` (`vcs`, `url`, `path`, `unpinned`, `constraint`, `include` or
`unsupported`) and, when known, the `package` and a public code `host`. These fields never copy a URL or path. The original file
stays complete under `raw/`, so review raw evidence before sharing it.
An `unpinned` or `failed` input can list lines too. The `snapshot` is the exact payload prepared for the tool, and `output` points to its
saved JSON when available. Both references use evidence `path`, `sha256`, and `scope`.
A failed Python project can still have findings from completed inputs. The run exits 3 when
coverage is incomplete.

Python and Java library records set `directness_unknown` when the evidence gives no reliable direct
dependency status. pip-audit advisories can carry exact `fix_versions`. The library candidate
uses PEP 440 and, for OSV-Scanner, checks known affected intervals.

### Composer inputs

The `php` ecosystem uses the `composer` tool. The `lockfile` identifies `composer.lock`, and
the lockfile supplies each package's exact installed version and scope. A failed project can
retain supported findings from either pass. Exit 3 indicates incomplete coverage.

### Yarn inputs

The `yarn` ecosystem uses the `osv-scanner` tool, and the `lockfile` identifies `yarn.lock`.
`scope_rule` is `manifest roots and lockfile graph`: each record's scope comes from the members'
`package.json` declarations and the lockfile, and `inputs` holds one pass with scope `all`. Advisory
`source` is `osv-scanner`, and each advisory's `affected` and `patched` are npm ranges built from
the OSV record. A failed Yarn project keeps the records found, as Python and PHP do. Records with
no path (a package no declared root reaches, or a vulnerable entry that is not a registry copy)
are production. The SBOM lists every registry package of `yarn.lock` once with a `pkg:npm/`
package URL. [Yarn rules](reference/rules/ecosystems.md#yarn)

### Libraries and paths

Each entry has a `name`, installed `version`, `scope` (`prod` or `dev`), `direct` flag,
`advisories` and `fix`. An empty installed version means the lockfile could not supply an exact
version. `paths` holds up to five distinct paths ordered by length, chain and member. Each has a
`workspace` and a package-name `chain`. `path_count` is the number of distinct candidates before
the cap.

PHP records may carry an `abandoned` object. Its optional `replacement` names the publisher's
reported replacement. `packagist` is the current status there: `abandoned`, `not_abandoned`, or
`unknown` when there is no answer, for example after a failed request or in an offline run. Without
the field, Packagist was not asked. If the status is `unknown` or absent, the mark comes from
`composer.lock`. `not_in_lock` is true when only Packagist marks the package. An omitted `abandoned` field carries no abandonment evidence. Abandonment-only entries have an empty `advisories`
array and contribute to the package-version count. They contribute no advisories, rank, fix,
or threshold hits.

### Advisories and fixes

An advisory's `id` is its primary ID: the first GHSA ID in `ids`, else the first CVE, else the
first entry. `ids` lists its GHSA, CVE aliases and registry number when given. Registry numbers
use the shared `npm-advisory:` prefix. The count uses the registry number first and the first ID
when no registry number exists. Advisory rows sort by their ID lists.

The tool provides `title`, `url`, `severity`, `affected`, `patched`, and `cwe` when available.
`cvss` has an optional nonzero `score` and `vector` when supplied. `source` identifies the tool.
The pnpm reader splits comma-separated CWE names and preserves their order. Advisory links allow
HTTP and HTTPS URLs without credentials.

A record's `fix` gives `available`, the affected `package` to update when named, and the exact
version `target` when known. The proposed package may be a parent. `change` is `patch`, `minor`,
`major`, `unknown` or `none`. Fix `source` is `tool`, or `publisher` when an advisory of the
package's publisher set the target or left no release. `unresolved` lists the first identifiers
of advisories without an exact tool target for the record, and of publishers' advisories that the
target does not clear, for a parent upgrade also those of the parent. A publisher's advisory that
settles no version at all is only in `publisher_advisories.undecided`. The Composer reader preserves
`affectedVersions` as affected-version evidence and leaves each advisory unresolved for
enrichment.

### Publisher advisories

With `--publisher-advisories`, Audit also reads the advisories that each installed public package's
own GitHub repository publishes. An advisory that the audit tool does not report for the installed
version is added to the record with `source` `publisher`. Its `publisher` object gives the
`repository`, `published_at` and the `entries` with the range and fix as written. `affected` and
`patched` or `fix_versions` hold what Audit read from them. When the audit tool reports the same
advisory for another version or project, `ids` is the tool's list, which can lack the GHSA ID; `url`
always ends with it.

`publisher_only` is true when OSV does not have the advisory's GHSA ID and false when it has. It is
absent when OSV was not asked or did not answer. `totals.publisher_only` counts the advisories that
OSV does not have, by band, and `totals.publisher_not_compared` those without a comparison. Both are
also part of the other totals.

| `publisher_advisories` | Meaning |
| --- | --- |
| absent | The publishers were not checked |
| `state` | `done` only when every installed package was checked and every advisory decided; else `partial`, `rate_limited`, `failed`, `offline`, or `nothing_to_ask` when no installed package is proven public |
| `from`, `to` | Times of the oldest and newest answer |
| `packages`, `packages_checked` | Installed packages from a public registry, and those whose repositories all answered, without the ones that are `published_elsewhere` |
| `repositories`, `repositories_answered` | Repositories to ask, and those that answered |
| `not_checked[]` | Packages and projects that were not checked, with `reason` and, after a failure, `cause` |
| `undecided[]` | Advisories whose text does not settle whether they affect an installed version. They are not findings. `every_version` marks a text that settles no version at all |

A request that carried `ZAZZLES_AUDIT_GITHUB_TOKEN` and got HTTP 401 has the reason `no_access`
and the cause `HTTP 401, token refused`: GitHub refused the token, so renew it or unset the variable
and run Audit again. After the first such answer Audit sends no further request to GitHub, and what
it then does not ask has the same reason and cause. Any other `no_access` has the HTTP status alone as
its cause.

A package with the reason `rate_limited` and the cause `npm registry` was left open by the limit of the
npm registry. Without a cause it was GitHub's limit. Older files name no cause for npm either.

Do not call a project clean while `not_checked` or `undecided` has rows.

### Enrichment and ordering

Check `advisory_details` in `findings.json` before interpreting severity totals.
Older files can omit the field.

| State | Advisory lookups |
|---|---|
| `enabled` | Online enrichment was enabled. Check each source's status for failures. |
| `offline` | Lookups were disabled and no cached answers were used. |
| `cached` | The shared cache answered every offline lookup. |
| `partial` | The shared cache answered only some offline lookups. |

For `enabled`, `cached` and `partial`, totals, the summary and `--fail-on` use the
ordering band where available. An advisory without ordering evidence keeps its
tool band. Use `totals.band_source` to identify how a saved run counted severities.

The run manifest retains `advisory_details` and, for enriched output, an `advisory_evidence` declaration
with the `path` and `sha256` of `findings.json` itself (`raw/enrichment.json`, a copy, in
bundles written before the single-copy layout). Replay verifies that digest and compares
the snapshot’s unaugmented tool facts against the raw audit evidence before restoring the
enriched findings, including failed or skipped lookups.

| Field | Meaning |
| --- | --- |
| `rank` | One-based run-wide library order. In HTML, each project and dependency scope displays its applicable rows in rank order. |
| `ordering` | The advisory's optional CVSS `score`, `source`, and display `band`. A tool label remains available when a score is missing. |
| `enrichment` | `aliases`, optional `osv`, `nvd`, `kev`, and `epss` records, plus `status` and optional `cve_status`. |
| `status` | One field for each source. Values are `fetched`, `not_found`, `not_applicable`, `failed`, or `skipped`, and `cached` for a lookup an offline run answered from the shared cache. The optional `reasons` map names a failed source or source and public identifier. |
| `cve_status` | Per-`cve` status for `nvd`, `kev`, and `epss`. |
| `tool_fix` | Original tool fix object when enrichment removes an unresolved advisory or changes the selected target. The enriched `fix.source` shows `tool`, `osv`, or `nvd`. |
| `fix.above_last_affected` | Advisories without a fixed release that the target settles, because it is above the last version their OSV ranges affect: `id` and that version as `last_affected`. They are no longer in `fix.unresolved`. |
| `fix.too_new` | For Maven and Gradle: the releases that were left out because they are younger than the [minimum release age](reference/rules/ecosystems.md#age-of-a-fix-target). Each clears an advisory that none before it clears, and has `target`, `change`, `published`, `installable_at` when it has that age, and `clears` with the first identifier of each advisory that names a fixed version and whose ranges do not hold the release. With a target, an advisory in both `clears` and `fix.unresolved` is one that the target leaves open. Without one, every advisory is in `fix.unresolved`. One exception with a target: when its ranges end partly in a fixed and partly in a last affected version, it stays in `fix.unresolved` also for a target outside of them |
| `fix.age_reason` | For Maven and Gradle: `release_age_unknown` when Audit could not tell whether the target has the minimum release age, or, without a target, whether a release that this depends on has it. Absent when the age is known, and when `options.min_release_age` is absent or `0s` |

| Source fields | Meaning |
| --- | --- |
| OSV `id`, `affected`, `ecosystem`, `package`, `versions` | Public OSV ID and matching package entries. Each `ranges` entry has a `type`, optional `repo`, and `events` with `introduced`, `fixed`, `last_affected`, or `limit`. When the record names no fixed release for the installed version, Audit also reads the records of the aliases: `alias_records` lists them, and an entry from one names it in `record`. |
| NVD `cve`, `url`, `analysis_status`, `published`, `last_modified`, `fixed_release` | The matched CVE, its canonical detail link, status and dates. An explicit release can carry `version` and `source_field`. |
| `mechanism`, `affected_symbols` | Source description `text` and `source_field`, and explicitly named functions with `name`, `source_field`, and optional NVD `provider`. |
| `cvss`, `cwe`, `references` | Score entries have `version`, `base_score` when available, `severity`, `vector`, and `source`. Reference entries contain `url` and optional `type` or `tags`. |
| KEV `listed`, `catalog_version`, `date_added`, `due_date`, `ransomware_use`, `required_action` | Membership and catalog version, plus what CISA reported for a listed `cve`. |
| EPSS `cve`, `score`, `percentile`, `date` | Probability and percentile on a 0–1 scale with their score date. |

The tool's original severity and project counts stay in the saved findings. Reports count the
ordering bands and `--fail-on` uses the CVSS band when a score exists. See
[Advisory enrichment](reference/rules/advisories.md#advisory-enrichment) for precedence and the gate semantics.

### Runtime and package maintenance

With `--package-freshness`, the project's optional `maintenance` records the reference date
(`as_of`), `packages`, `runtime` and any inventory `notice`. npm, pnpm and Yarn projects get
package and runtime rows. Python and PHP projects get runtime rows only, with `packages: []` and the
notice `Package freshness covers npm, pnpm and Yarn.`; they send no registry request.

Package rows include direct dependencies and any explicitly selected transitive dependencies.
Each row records `name`, `version`,
`scope`, `direct` and `metadata` lookup status. Raw replay preserves the recorded inventory.
Optional `published` and `release_age_days` use `publication_source` (`npm_registry` or
`pnpm_lockfile`). `stale_locked_version` flags a locked release that is at least 365 days old.
`last_published` and `last_published_version` identify the most recent dated release in the
public registry response, including prereleases. `no_recent_release` flags a last known release
at least 365 days old. Stable updates record `latest`, `update_since`, `within_range`, `update_status`
and `overdue` when applicable. Publisher-provided `deprecated` is attached to the exact
installed version. Runtime rows cite `file` (relative to the project), `declaration`, and
`source` (the runtime's schedule source in the bundle's saved snapshot), with the `version`,
`status` and `eol` date when known. `eol` is the first unsupported day (`YYYY-MM-DD`) or, when
the schedule states only the month, the month (`YYYY-MM`), as for Python lines. `status` is `supported`, `ending` (support ends within
twelve months), `eol`, `missing_minimum` or `unknown`. Rows list the project's own manifest
declaration, version files, `Dockerfile` stages and `.github/workflows` setup steps, in that
order. Python and PHP rows come from the project's [runtime lifecycle](#runtime-lifecycle)
declarations in those files; a floor's `version` is its lowest admitted line. Inherited, lock,
measured (`observed:*`) and detector declarations stay in `findings.runtimes` only. Absence of a
date or age represents unknown evidence.

The manifest's optional `package_freshness` flag indicates that the digested enrichment snapshot
contains maintenance results. The replay snapshot supplies the evaluated findings. Older bundles
may hold a `package-metadata.json`, `candidate-metadata.json` or `advisories/` cache; a
replacement run or refresh removes them, and new bundles never write them.
