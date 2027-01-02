# Runtime constraints on recommendations

[Dependency Audit](../../README.md) · [Rules index](../../rules.md)

For the status of declared and observed runtimes, see [runtime lifecycle](lifecycle.md#runtime-lifecycle).

[The runtime of a project](#the-runtime-of-a-project) · [Packages above the floor](#packages-above-the-floor) · [Runtime target](#runtime-target) · [Baseline evidence](#baseline-evidence) · [Python projection](#python-projection) · [Python wheels](#python-wheels) · [Impact by line](#impact-by-line) · [Prerequisite links](#prerequisite-links) · [Runtime schedule boundary](#runtime-schedule-boundary) · [Schedule provenance](#schedule-provenance)

## The runtime of a project

A plan depends on the version of Node, PHP or Python that the project uses today. Audit asks these places in order. The first one
that states a version wins, and Audit never mixes two places. Apart from a release that somebody measured, it reads files only. It starts no container and asks no registry of
images.

| | Place | Node | PHP | Python | Java, not built |
|---|---|---|---|---|---|
| 1 | `measured` | a measured release | a measured release | a measured release | A measured release |
| 2 | `pin` | `.node-version` and `.nvmrc` | `config.platform.php`, then `platform-overrides` of the lock, then `.php-version` | `.python-version`, then a lock that names one version | The Gradle toolchain, version files |
| 3 | `image` | image `node` | image `php` | image `python` | Images |
| 4 | `ci` | `actions/setup-node` and image `node` | `setup-php` and image `php` | `actions/setup-python` and image `python` | `actions/setup-java`, Azure Pipelines |
| 5 | `floor` | `engines.node` | `require.php` | `requires-python` | The compiler level |

`image` is the images in Dockerfiles and Compose files. `ci` is GitHub Actions: a setup step or the image of a job. `measured` is a
release from `--runtime-evidence` or `--php-runtime-evidence`. It comes first, because it is what ran when somebody looked. Files that state a newer version come before it when no version file or image still names the release that runs, or an older one: that version is merged and not deployed yet. For Java, Audit [reads the declarations](lifecycle.md#the-java-line) and makes no plan.

**The rules** are the same for every language:

1. **Usable** is an exact release or one version line. `latest`, `lts/*`, `php:8`, `python:3`, a range and a variable without a
   value are not.
2. **Several files in one place** must name one line. When exactly one release is among them, it counts, else the line. When they
   name different lines, the place states nothing and Audit asks the next one. Of a version file with several lines, the first one
   counts. In a lock with several lines, all have to name one version line. The images of one directory must all name a
   version. With `node:22` beside `node:latest`, the place states nothing. The same rule holds for several measured releases, but of one line
   the lowest release counts, because each machine has the release that was measured there. It also holds for `.python-version` beside a
   lock. Composer obeys its platform value, so a `.php-version` beside that changes nothing.
3. **CI is one place.** It states a version only when every setup step and every job image for the runtime names the same line. A
   matrix with several lines, a variable, a step with several versions or a step without a version means that CI states nothing. So
   does a matrix whose `include` adds a version, or is an expression that can add one. A matrix with one version is that version.
4. **A range is a floor,** also with an upper end: `22 - 26` says from 22.0.0. When version files name different lines, the floor is not
   asked: the project uses one of those lines. When the newest line that the project names is due, each of them is. Then the oldest one
   counts, and the plan has the upgrade.
5. **`config.platform.php: false`** ends the search. The version is not known, also when a release was measured.
6. **What Audit did not read** can name any version. So that place and every later place state nothing. Only the floor is
   still asked. A version from an earlier place stays, and so does a measured release.
7. **Every other declaration** of the project that names another line, or no single one, is listed beside the result.

Version files and `engines.node` are read in the project's directory first, then in each one above it. The first directory that has a
version file decides, also when the file names no version. With `lts/*` in `web/.nvmrc`, the `.nvmrc` above it does not count for `web`.
When `.python-version` and a lock name different lines, Audit asks the next place, and the limit
`python_current_conflict` names both versions.

**The images of a project.** Each file gives its answer:

- A Dockerfile gives its last stage when that is an image of the runtime. Else it gives its earlier stages, which build.
- A Compose file gives the image of each service. A service that Compose builds gives none, because its Dockerfile does.

All answers of the nearest directory must name the same line. Audit starts in the project's directory and goes up. It takes the
first directory in which a file has an image of the runtime, and does not ask those above it. When one answer names another line or no
version, the images state nothing. Audit asks CI, and lists each image that does not name the line of the result.

**A file in another directory can differ.** With `Dockerfile.dev` in your project's directory and the production file in `docker/`, only
`Dockerfile.dev` counts. Name the version in `.nvmrc`, `.php-version` or `.python-version`, and that file decides.

For example, `Dockerfile` builds your page with `node:18` and serves it with nginx, and `Dockerfile.dev` has `node:24`. Audit takes
neither, because one version does not hold for both. Use the same line in both files, or name the version in `.nvmrc`.

An image states a version only when it is the official one. On any registry, its name is `node`, `php` or `python` alone, such as
`registry.example/php:8.4`, or its path ends with `library/` and that name, as in a mirror of Docker Hub. So keep your own images out of
these names. The tag of another image, such as `shop/php:1.2.0` or `registry.example/team/node:18`, can count the releases of that
image and states nothing. To get the version, name it in a version file.

| Case | Answer |
|---|---|
| `frontend/dockerfile`, and a `Dockerfile` in the root | `frontend` gets its own |
| No file of its own | The nearest one above |
| A file below the project | Listed, and not used. It can be for something else |
| Two files in one directory with different lines, also when one only builds with its image | Nothing |
| Two files in one directory with the same line | That line. When exactly one release is among them, that release |
| Several stages | The last one runs. `FROM base` has the image of the stage `base`, with its exact release |
| `node:18` in an earlier stage, then `node:24`, in one file | 24. 18 is listed |
| `node:24` in an earlier stage, then nginx or a distroless image | 24, from the stage that builds |
| `node:18` and `node:24` in earlier stages, then nginx | Nothing |
| `node:24` in an earlier stage, then `node:latest` or `shop/node:1` | Nothing |
| Compose `image: node:22`, also from a YAML alias or a merged block such as `<<: *common` | 22 |
| Compose `build:` | Not read. The Dockerfile is found by its place. An `image` beside it only names the result, so it does not count |
| `ARG V=18` before the first `FROM`, then `FROM node:$V` | 18, the default that the file states |
| `ARG V=18`, and a Compose file passes another `V` in `args` of a `build`, or a value that is not in the file | Nothing. An argument with another name or with the value `18` changes nothing. A number without quotes has the text that Compose writes: 8.4 stays 8.4, and 3.10 becomes 3.1 |
| `node:${V:-18}` | 18, the default that the file states |
| `FROM node:$V` without a default, `node:${V:?message}`, `node:${V:+18}`, `$REGISTRY/node:18` | Nothing, also beside an image that names a version |
| `node:18@sha256:…` | 18. A digest without a tag states nothing |
| `registry.example/node:18.5.0`, `public.ecr.aws/docker/library/node:18.5.0` | 18.5.0 |
| An image of your organization, `registry.example/team/node:18`, `ubuntu:24.04`, `gcr.io/distroless/…` | Nothing |

**What Audit did not read.** Rule 6 needs to know which project a file is for:

| Not read in full | Counts for | The run says |
|---|---|---|
| A version file, `composer.json` or `Pipfile.lock` that is a link, is larger than 1 MiB or has an error | The projects in its directory and below, unless a nearer file states a version | `runtime_declaration_unreadable:<file>` |
| A Dockerfile or Compose file that is a link, is too large, has an error or holds several documents. An image whose name is a variable, such as `${IMAGE}`, a local path or no text. In Compose also a merge key that names no block, and one that merges whole services | The same, unless a nearer directory has an image of the runtime | The same |
| A workflow with such a cause, with a YAML alias anywhere under `jobs`, or with a job whose name cannot be saved | Every project | The same |
| A setup step without a version that Audit can read | Every project of that runtime | A declaration with an empty text and the field `uses` |
| An image file or workflow whose name has a colon, a backslash or a control character, or that comes after a limit of the search | Images and CI of every project | `runtime_discovery_limit` or `runtime_declaration_cap` |

For example, `.nvmrc` is a link and the `Dockerfile` has `FROM node:24`. Audit does not follow the link and does not take 24. It takes the
floor of `engines.node`. To get the version, make `.nvmrc` a normal file.

Compose `args` count for each Dockerfile of the repository, because Audit does not follow the paths of a build. So `VERSION` for another
product also counts for `ARG VERSION` in your Dockerfile. A Compose file that was not read can pass any argument, so then no default of an
`ARG` counts for an image. This errs on the safe side: Audit can lose a version that is right, and does not take one that is wrong. An
image without a variable keeps its version.

A YAML key that stands twice in one block also means that the file was not read in full. A Compose service that gets its settings
from an alias or a merged block, such as `<<: *common`, is read as usual.

`composer.lock`, `uv.lock`, `pylock.toml`, `poetry.lock` and `pdm.lock` repeat what a manifest says, so an unread one closes no place.

**What Audit does not look for.** These give no version, and the run does not mention them:

- an image from which files are copied or mounted, such as `COPY --from=node:18` or `RUN --mount=from=node:18`
- an image file with another name, such as `Containerfile` or `Dockerfile-prod`
- the image of a service of a CI job, and an image that a command or a step starts, such as `docker run node:18` or
  `uses: docker://node:18`
- a setup step inside an action of your own, such as `uses: ./.github/actions/setup`
- a job that calls another workflow. A workflow of the same repository is read by itself
- the other settings of `build`, and `extends` and `include`, in a Compose file. Audit reads `args`, and takes the last stage as the one
  that runs, also when `target` names another one
- values from `.env`, `--build-arg` or a Bake file. A default in the file counts, although such a value can replace it
- another setup action, another CI system, and `.tool-versions` for Node, PHP and Python
- `mise.toml`, Volta, `runtime.txt` and dev containers

**A line and an exact release.** `current_basis` says which one it is. A line counts as its newest release, because a new build
gets that one. An image that was built long ago can have an older release. A floor counts as its lowest release, because every
release above it is allowed too.

| A step needs | `node:18.5.0` | `node:18`, or `.nvmrc` with `18` | `engines.node` with `>=18` |
|---|---|---|---|
| `>=16` | Enough | Enough | Enough |
| `>=18.12.0` | Not enough | Enough | Not enough |
| `>=20` | Not enough | Not enough | Not enough |

**In the results.** `remediation.json` names the file, its text and its place in
[`stated_by`](../candidate-data.md#where-the-version-comes-from). The run conditions of the digest name the file, and beside it the
images at or under the project's directory: ``Runtime: `node` `20` (eol), from `.nvmrc`; images declare `node:22-slim`; evaluated on
`24.x`; target `24.x` (`enough_support`).`` The target stands there only when an upgrade is planned. A Composer or pinned Python project whose copies were not computed
gets the same runtime clause after its "copies not computed" clause.

**PHP extensions** that have the version of the declared PHP move with PHP to the version found here. `composer-plugin-api` is the
lock's `plugin-api-version`.

## Packages above the floor

`digest.md` and the report warn when locked production packages do not support the lowest Node or Python that
the project declares. That is its pin or its floor, also when an image or CI states the version that the project uses. For Python,
it is the lower bound of `requires-python`, else the version that `.python-version` or the lock names. A line there, such as `3.9`,
counts with its newest patch. For Node, a line in `.nvmrc` is not checked, and the floor is checked instead.
Example: "Node floor, `.` (npm): the project declares Node `18.0.0`, but locked production packages do not
support it: `undici 7.1.0` needs `>=20.18.1`".

Node requirements come from the npm or pnpm lockfile. `yarn.lock` records none, so a Yarn project has no such
warning, and that says nothing about its packages. For Python, Audit knows the requirement of affected
packages only. The warning counts what it could not check.

**What we recommend.** Raise the declared version to one that every package supports.

**Why.** A person who follows the declaration gets an application that does not install or start. It is a
warning: it changes no recommendation, count or exit code.

## Runtime target

EOL, end of life, is the first day without security fixes. **The limit** is the assessment time plus the
[months of the setting](../../guides/maintenance.md#when-audit-plans-an-upgrade-of-the-runtime), 6 when you set none. The rule compares
dates and is the same for Node.js, PHP and Python.

| Today's line | `upgrade` | The plan |
|---|---|---|
| Its EOL has passed | `ended` | Has the upgrade of the runtime |
| Its EOL is on or before the limit | `within_limit` | Has the upgrade |
| Its EOL is after the limit, and a fixed release needs a newer line | `needed_by_step` | Has the upgrade |
| Its EOL is after the limit, or the schedule has no date for it | Absent | No upgrade |
| The version is not known | Absent | No upgrade. Audit judges the releases on the target, and each action that needs that line says `current_runtime_unknown` |

**The target** (`recommended`) is the smallest supported line above today's whose EOL is after the limit and that the locked packages
accept. `recommended_reason` is then `enough_support`. A supported line is released and has not ended, and for Node.js it has reached
long-term support. `recommended` is also given when no upgrade is planned. `digest.md`, `summary.md` and the plan's page then call it no target. `report.html` names no line to move to. The others say
"Next line with enough support: 26.x (until 2029-04-30)" and why there is no upgrade:

| Today's line | What they say |
|---|---|
| Supported | No change is planned |
| Support ends soon | The support ends soon, and the plan has no upgrade |
| Support has ended | The upgrade is needed, and the plan has no step for it. When Audit found no order, they say so |
| Not known | Whether an upgrade is needed is not known, so none is planned |
| Support ends soon or has ended, and no line has longer support | No supported line has longer support, so the plan has no upgrade |

**The upgrade does not need a vulnerable package.** A project in which nothing is affected gets a plan with the upgrade alone, also when
Audit does not read the packages of its lockfile. An affected package that gets no update stands in the plan as open, beside the upgrade.
When the plan cannot name each of them, as for pinned Python packages, or Audit could not audit the project, there is no plan, so the
upgrade has no step either. Then `upgrade` is absent, the limit `upgrade_without_order` stands beside the target, and `digest.md` and `summary.md` name the EOL and this reason. `report.html` names the EOL.
One [set of versions for the pins](ecosystems.md#one-set-of-versions-for-a-requirements-file) gives such a project an order. The
remediation plan then has the upgrade, and `digest.md` and `summary.md` say so.

- **A fix can need a larger line.** While a copy stays open only because its fixed release needs a newer line, Audit evaluates the plan
  on the next one. It evaluates at most three lines and keeps the smallest one that clears the most copies. The limit
  `projection_lines_bounded` says that a larger line was left.
- **No line has an EOL after the limit.** The target is the newest supported line, with the reason `newest_maintained`, and only when its
  EOL is later than that of today's line. Else there is no target, with the limit `no_line_with_longer_support`.
- **The locked packages refuse each line** that has enough support. The target is the newest of them, and the impact names the packages.
  The limit is `no_compatible_maintained_line`, or `recommended_below_locked_minimum` when a package needs a newer line than that one.
- **The schedule has no supported line at all.** There is no target, with the limit `no_maintained_line`.

`newest` has the newest supported line with its EOL when that is not the target. So the audit of the next night does not ask again: the
new line is not due on the day of the upgrade.

The locked packages count for Node.js and PHP. The requirements of the project itself, in its manifest and in the platform value of PHP,
appear as impact, because the upgrade can edit them. For npm and pnpm, Audit takes `engines.node` of the manifest before the copy of it
in the npm lock. The npm root and its declared workspace members can be edited. A locked local dependency outside them counts as a locked
package.

With an upgrade of Node.js or PHP, Audit evaluates the plan on the target and puts the action of the runtime first. Every other version
stays. Audit never plans a line that is older than the version of today. Neither is the target below a line that a version file, an image or the floor of the project names. An earlier stage of a Dockerfile does not count there, and neither does CI. A line that is newer than each supported one does not count either: no target can meet it, and it must hide no upgrade. Python is assessed on the version that the project has, and other lines are evaluated through projections.

The digest, the summary and the report name the EOL of a line that has ended or ends within a year. The digest and the summary also say whether
the plan has the upgrade. **Between a year and the limit** they say: "Python 3.11 gets security fixes until 2027-10. The plan has no upgrade
yet. Audit adds it 6 months before that month."

## Baseline evidence

`current` is the version that [the order](#the-runtime-of-a-project) found, and `current_basis` its kind: `exact` for one release,
`line` for a version line, `floor` for a declared lower bound, never the running release, and `unbound` when nothing states a
version. A platform value of Composer is always `exact`: Composer takes `8.1` for the release 8.1.0. A `config.platform.php: false` keeps a visible PHP
baseline with `current_source: platform-disabled`, unknown status, `unbound` and no move;
Composer still holds its paths as `runtime_incompatible`. Audit reports the target
with the locked PHP requirements it can assess. `conflicts` lists the project's
[runtime lifecycle](lifecycle.md#runtime-lifecycle) rows whose pins disagree, and `observed` the releases
measured with `--runtime-evidence` or `--php-runtime-evidence`, each with its line's status. A
server and a CLI release are both listed and never conflict. On different lines they state no version. The floor of Python is
`requires-python` as written: `>=3.9.2` is `3.9.2`, `>=3.9` is `3.9`, never a padded patch. A `.python-version` and a lock record on different lines state
nothing unless both are due, with the limit `python_current_conflict:<local>|<lock>`. A Python floor without a patch, such as `3.9`,
is enough for a target's `Requires-Python` only when that admits every release of 3.9.

## Python projection

With a lockfile, Audit assesses the project on `current`, the version that [the order](#the-runtime-of-a-project) found. The steps that
need no newer Python, the counts, what stays open and the severity at the end all come from this one assessment. A version without a patch release, such as `3.12` or the lowest version
`>=3.12`, stands for its whole line: a fixed release counts only when its `Requires-Python` admits every release of that line. When the
project names only the line, and the lockfile one release of it, that release counts. When the project names one release, the result is the same whether the lockfile has
`requires-python = ">=3.9"` or `"==3.12.4"`. Pinned packages without a lockfile are assessed on the Python that pip-audit ran on.

A lockfile can have vulnerable packages that this assessment does not reach. An example is a package for an older Python. The plan keeps each of them open and
names it. It says "Not installed on Python 3.12" only when the lockfile and the project file prove it. Otherwise it says that Audit did not assess the
package, for example when the package is for another platform or is part of an extra.
A package that is in several lockfiles counts once. It is fixed only when no lockfile keeps a vulnerable copy of it.

Audit projects the target when an upgrade of Python is due, when the version is not known, or when a fixed
release needs a newer line, and when the project has a recommendation. On a Python with enough support, where each fix can be installed,
there is no projection. While the projection has blockers, Audit tries the next larger
line, at most three lines. The smallest line with the fewest blockers becomes the target. The limits name every other line that was
tried (`projection_blocked:<line>`), and say when larger lines are left (`projection_lines_bounded`).

One copy of a package gets one release in the plan. When the assessment on `current` moves it, the projection adds no other release of it.

The projection does not change the current assessment, its copies, counts and coverage. It evaluates `Requires-Python` and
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
limits. With an upgrade the plan
starts with `runtime-upgrade`. It keeps the current actions in order and appends the projection's action for each copy that
none of them moves, with `basis: projected` and `prerequisite: runtime-upgrade`, keeping its
recommendation's original advisories. When the version is not known, the plan has no `runtime-upgrade`, and those
actions have `prerequisite_reason: current_runtime_unknown` instead of the prerequisite. A current recommendation is matched by its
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

When Audit proposes a newer Python, `digest.md` names each affected package that has no wheel for
that Python, at the version that the plan or a next step moves it to. It also names the first later stable
release that has one. Example: "no wheel for Python 3.14: `gevent 22.10.2` (first stable release with one:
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
target adds `recommended_below_locked_minimum`. Audit includes the impact of the smaller lines
that the locked packages refuse. Composer uses
numeric constraint boundaries to distinguish a later patch from a newer line, including a
minimum beyond the saved schedule.

## Prerequisite links

When the plan moves Node.js or PHP, each package action's target
release is matched against the current value with the eligibility matching
(`engines.node` or the Packagist release's PHP and extension requirements against the
pre-move Composer platform). The requirement comes from the release evidence of the
recommendation. When that states none, Audit reads the saved registry answers. A run that an older
build made without them does not replay when its plan differs: run the audit again.
An action whose target release declares no runtime requirement works on any runtime and stays independent, even when the current
runtime is unbound. An action admitted on the current bound value stays independent; a
floor is matched as its own release (18.0.0 for `>=18`), so a release that needs a later
patch of the floor's line links. One admitted only on the moved line gets `basis: runtime`
and `prerequisite: runtime-upgrade`; one whose requirement was not read or
cannot be matched gets the same link with
`prerequisite_reason: release_requirement_unknown`. When the current version is not known, the plan has no
upgrade to link to. Every other package action then gets `basis: runtime` and
`prerequisite_reason: current_runtime_unknown` without a prerequisite. Actions, their
order and eligibility do not change. A version line is matched as [its newest release](#the-runtime-of-a-project).

## Runtime schedule boundary

Every schedule end date is the first unsupported day, at
00:00 UTC. A line is end-of-life from that instant and ending when it falls within a year of
the assessment. When a source states only the month, the line is ending from the month's
first day and end-of-life from the next month's first day, and the status says
`end_month_precision`. A line not yet released, still in prerelease, or missing from the
schedule has unknown status. In a snapshot without LTS dates of Node.js, every line of Node.js that is
released and has not ended counts as supported.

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
