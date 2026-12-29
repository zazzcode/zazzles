# Runtime constraints on recommendations

[Dependency Audit](../../README.md) · [Rules index](../../rules.md)

For the status of declared and observed runtimes, see [runtime lifecycle](lifecycle.md#runtime-lifecycle).

[Runtime floor](#runtime-floor) · [Packages above the floor](#packages-above-the-floor) · [Runtime target and fallback](#runtime-target-and-fallback) · [Baseline evidence](#baseline-evidence) · [Python projection](#python-projection) · [Python wheels](#python-wheels) · [Impact by line](#impact-by-line) · [Prerequisite links](#prerequisite-links) · [Runtime schedule boundary](#runtime-schedule-boundary) · [Schedule provenance](#schedule-provenance)

## Runtime floor

Without an exact pin, Node binds to the lowest version the root
`engines.node` admits, and PHP to the lowest version the root `require.php` admits.
Extensions bind to that PHP version, and `composer-plugin-api` to the lock's
`plugin-api-version`. The declared floor binds the current runtime; only the runtime
baseline below can evaluate on a newer supported line. A nested
Node project without its own pin or `engines.node` inherits the nearest `.nvmrc`,
`.node-version` or `engines.node` in a parent directory up to the target root, and the
companion records where the binding came from. Container files and CI do not change the
binding. The run conditions of the digest name the runtime's images beside the floor, such as
``Runtime: `node` `20.0.0` (eol); images declare `node:22-slim`; evaluated on `26.x`;
target `26.x` (`newest_maintained`; fallback `24.x`).``, from
the image declarations the platform inventory records (a Dockerfile, a Compose file or a
workflow container, at or under the project's directory). A Composer or pinned Python project
whose copies were not computed gets the same runtime clause after its "copies not computed"
clause. The binding never uses the Node
version a CI step sets (`actions/setup-node`), so the line names no CI version. Maintenance
rows and the [runtime lifecycle](lifecycle.md#runtime-lifecycle) do read that step.

## Packages above the floor

`digest.md` and the report warn when locked production packages do not support the lowest Node or Python that
the project declares. For Python, that is the lower bound of `requires-python`, else the exact bound version. A
bound line, such as `3.9` in `.python-version`, counts with its newest patch.
Example: "Node floor, `.` (npm): the project declares Node `18.0.0`, but locked production packages do not
support it: `undici 7.1.0` needs `>=20.18.1`".

Node requirements come from the npm or pnpm lockfile. `yarn.lock` records none, so a Yarn project has no such
warning, and that says nothing about its packages. For Python, Audit knows the requirement of affected
packages only. The warning counts what it could not check.

**What we recommend.** Raise the declared version to one that every package supports.

**Why.** A person who follows the declaration gets an application that does not install or start. It is a
warning: it changes no recommendation, count or exit code.

## Runtime target and fallback

At the assessment time, Audit starts with the newest
maintained Node.js LTS line, Python stable line or PHP supported branch at or above the
current line. Node.js and PHP step down when a locked range excludes a newer line.
Audit records the target in `recommended` and explains it in `recommended_reason`.
The project manifest and PHP platform pin appear as impact because an upgrade can edit them.
Audit uses the saved root `engines.node` for npm and pnpm impact, preferring it to the npm
root lock mirror. The npm root and its declared workspace members are editable. A locked
local dependency outside those members participates in admission. The fallback is the earliest
compatible maintained line with at least twelve months of security support and has its
own impact. If no maintained line is compatible, the target explains the blockers on the
newest line. With no maintained line at or above the current one, the target is absent.
When the Node.js or PHP binding is end-of-life or ending, or when it is unbound, Audit
evaluates on the target if that moves it forward and puts the runtime action first. A
supported binding stays. Python keeps its current assessment and evaluates prospective
lines through projections.

## Baseline evidence

`current_basis` names the kind of the bound Node.js or PHP value: an
`.nvmrc`, `.node-version`, `config.platform.php` or lock `platform-overrides.php` pin is
`exact`; an `engines.node` or `require.php` lower bound is a `floor`, never the running
release; nothing bound is `unbound`. A `config.platform.php: false` keeps a visible PHP
baseline with `current_source: platform-disabled`, unknown status, `unbound` and no move;
Composer still holds its paths as `runtime_incompatible`. Audit reports the target and
fallback with the locked PHP requirements it can assess. `conflicts` lists the project's
[runtime lifecycle](lifecycle.md#runtime-lifecycle) rows whose pins disagree, and `observed` the releases
measured with `--runtime-evidence` or `--php-runtime-evidence`, each with its line's status.
Neither changes the binding, so a server and a CLI release are both listed and never
conflict. Python binds an exact or line `.python-version` first, then an exact or line lock
record (`Pipfile.lock` `python_full_version` or `python_version`), then the project's
`requires-python` floor as written: `>=3.9.2` is `3.9.2`, `>=3.9` is the line `3.9`, never a
padded patch; its `current_basis` is `exact` for a release, `line` for a major or minor
line and `floor` for the floor. A `.python-version` and a lock record on different lines leave Python
`unbound` with the limit `python_current_conflict:<local>|<lock>`. A Python current that is a
line is met by a target's `Requires-Python` only when it admits the whole line.

## Python projection

When the bound Python line is end-of-life, ending or unbound and a
target exists and the project has a recommendation, Audit projects the newest maintained
line. If it has blockers, Audit tries the next maintained line and the fallback. The newest
tried line without blockers becomes the target. If every tried line has blockers, Audit
retains the newest with its blockers. Audit projects at most three lines. A projected
fallback keeps its own assessment, including any blockers and uncertainty. A forward
target or an unbound scenario can add projected plan actions. A same-line target for bound
Python reports `no_forward_runtime_target` and keeps the current plan actions. The current
assessment, its copies, counts and coverage stay bound
to the original environment. The projection evaluates `Requires-Python` and
`python_version` or `python_full_version` markers over every final release of the line
(`3.12.0` up to `3.13`), never one invented patch: admitted on the whole line is
`conditional`, on part of it `conditional` with `patch_dependent`, on none `blocked` (with
`requires_newer_than_recommended:<line>` when only newer lines are admitted,
`requires_unscheduled_line:<specifier>` when no line the schedule lists is admitted, else
`excludes_recommended:<specifier>`), and an unreadable specifier `unknown`. A release the
line admits that something other than the line holds, such as release age or a peer, is
`unknown` with that reason. It records in
`runtime.projections` the recommendations whose outcome differs, the project, lock, locked
release and candidate `Requires-Python` that exclude the line, the marker edges the line
activates or removes (an affected copy behind a removed edge keeps its finding; a
`requirements` or `Pipfile.lock` entry compares its marker using the input's bound environment,
even if that environment selects no packages. Package variant markers participate in the
same comparison. A matching lock copy of a root declaration is folded into its manifest row,
and independent transitive edges keep their own source and predicate. An activated edge has
a locked location only when its selector resolves in the projected graph), the input files
to regenerate, and its limits: `metadata_unavailable:<package>` when registry
metadata could not be read (that change is `unknown`; the finding stays),
`marker_unbound:<variable>`, `implementation_unknown`, `patch_dependent` and
`group_not_evaluated:<group>` for an optional-dependency group, `marker_change_unverified`
for an edge whose marker the line leaves open (`unknown`), and `extras_unbound:<package>` for
a dependency requested with extras: extras are not bound, so that edge is `unknown` and the
projection is never `compatible` behind it. The project's and the
locks' `Requires-Python` come from the [runtime lifecycle](lifecycle.md#runtime-lifecycle) capture:
`requires-python` and Poetry `python` for the project; `uv.lock` and `pylock.toml`
`requires-python`, `poetry.lock` `python-versions`, `pdm.lock` target `requires_python` and
the `Pipfile.lock` interpreter for the locks. Intersect the project constraints to derive both
its tested range and any project blocker. A lock admits the union of its recorded alternatives.
Partial admission by a lock or locked release adds `patch_dependent`. Unreadable or truncated
declarations add `project_requires_python_unknown` or `lock_requires_python_unknown:<file>`.
Missing locked artifacts and unreadable locked-release constraints add package-specific
limits. The plan then
starts with `runtime-upgrade`, keeps the current actions in order and appends each action only the
projection finds with `basis: projected` and `prerequisite: runtime-upgrade`, keeping its
recommendation's original advisories. A current recommendation is matched by its
controller, or by an affected copy when the line links a controller the current graph left
open. A copy only the line reaches gets a separate `changes` entry with current status
`absent` and its original `advisory_ids`, including when the controller already appears in
the current evidence. Blocked and unknown projected outcomes are recorded even without an
action. Projected actions link to the evidence for newly reached copies. An action that names no advisory is not appended, with the
limit `projected_action_unlinked:<package>`. An input whose graph cannot be built adds
`projected_graph_unavailable:<file>`, and a reason or run-wide limit the projected assessment
reaches that the current one does not, such as an evidence budget stop or an edge gap, is kept
among the limits. The projection is `blocked` when the project's own `Requires-Python`
excludes the line, `unknown` when no recommendation could be judged on it, `compatible` when
nothing changes or limits it, else `conditional`. An appended action's target needs the
recommended runtime in the digest (`needs_recommended`). Nothing is resolved: a case that needs a fresh resolution is
`unknown`.

## Python wheels

A wheel is a ready-built package file. A package with native code has one per Python version. Without one, pip
builds the package from source, which needs a compiler and can fail.

When Audit proposes a newer Python, `digest.md` and the report name each affected package that has no wheel for
that Python, at the version that the plan or a next step moves it to. They also name the first later stable
release that has one. Example: "no wheel for Python 3.15: `gevent 22.10.2` (first stable release with one:
`26.9.0`)".

- A wheel for every Python 3 counts. So does one with the stable ABI (`abi3`) of the same or an earlier Python,
  and one without native code for an earlier Python, such as `py311-none`.
- Audit reads the file list of affected packages only. The warning counts the packages it could not check.
- A release without any wheel counts as not known: it is built from source on every Python.
- Audit does not check the operating system or processor. A wheel for Windows alone counts as a wheel.
- A folder from an earlier Audit build has no file list, so it gives no warning.

**What we recommend.** Move the package to the named release together with the Python upgrade, or build it in
your image and test it.

**Why.** Such an upgrade otherwise fails at install time. It is a warning and holds no recommendation back.

## Impact by line

Impact is also computed on the current bound value, so a row for
the current line appears even when nothing moves. Each row names its `line` and `reason`:
`requires_newer` when every release the range admits is newer than that line;
`requires_newer_patch` when the range admits the current line, but only from a later patch
than the bound value (`^24.15.0` against an `engines` floor of 24.0.0); else `excludes_line`,
when an upper bound or exclusion removes the line. On a floor, a `requires_newer_patch` row on
the current line shows the floor is stale within its line, and a `requires_newer` row that the
floor's whole line is too old for a locked package. A locked `requires_newer` row on the
target adds `recommended_below_locked_minimum`. Audit includes the impact of newer lines
it stepped over and records which lines have no compatible destination. Composer uses
numeric constraint boundaries to distinguish a later patch from a newer line, including a
minimum beyond the saved schedule.

## Prerequisite links

When the plan moves Node.js or PHP, each package action's target
release is matched against the current value with the eligibility matching
(`engines.node` or the Packagist release's PHP and extension requirements against the
pre-move Composer platform). The requirement comes from the release evidence of the
recommendation. When that states none, Audit reads the saved registry answers, and the project in
`raw/run.json` then says [`release_requirements`](../manifest.md#project-passes-and-raw-evidence).
An action whose target release declares no runtime requirement works on any runtime and stays independent, even when the current
runtime is unbound. An action admitted on the current bound value stays independent; a
floor is matched as its own release (18.0.0 for `>=18`), so a release that needs a later
patch of the floor's line links. One admitted only on the moved line gets `basis: runtime`
and `prerequisite: runtime-upgrade`; one whose requirement was not read or
cannot be matched gets the same link with
`prerequisite_reason: release_requirement_unknown`. An unbound current runtime links every
other package action, with `prerequisite_reason: current_runtime_unknown`. Actions, their
order and eligibility do not change.

## Runtime schedule boundary

Every schedule end date is the first unsupported day, at
00:00 UTC. A line is end-of-life from that instant and ending when it falls within a year of
the assessment. When a source states only the month, the line is ending from the month's
first day and end-of-life from the next month's first day, and the status says
`end_month_precision`. A line not yet released, still in prerelease, or missing from the
schedule has unknown status. A maintained target has been released and is still supported.
For Node.js, it must also have reached LTS. A snapshot with no Node.js LTS dates uses its
fallback as the target with `stepped_down:lts_unrecorded`. With less than a year of support
left on every maintained line, Audit reports `no_line_with_twelve_months` and has no fallback.

## Schedule provenance

A bundle whose runtime baseline was evaluated saves the schedule
snapshot inline in `raw/run.json`, and each baseline names its identity.
Replay, `audit query` and `audit report` read the saved snapshot, never the one built into
Audit. The snapshot must satisfy its schema, match its recorded digest and stay within 1 MiB
of canonical bytes in a manifest of at most 16 MiB. Each baseline's ID, digest and any
recorded retrieval date must match. A
bundle saved before schedules were saved is read and re-evaluated on `legacy-2026-12-07`, the
conversion of the earlier built-in tables, with the limit
`schedule_assumed:legacy-2026-12-07`. An assessment more than 90 days after the snapshot's
retrieval date has the limit `schedule_stale:<runtime>`; one before it, `schedule_future`.

A snapshot saved before Java was recorded has no Java lines and stays valid. A Java line has the state
that OpenJDK gives it and the page that says so, and an end date only by
[the six-month rule](lifecycle.md#the-java-line). The retrieval date of the snapshot is that of its oldest source.
