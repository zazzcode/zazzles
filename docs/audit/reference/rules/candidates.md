# Choosing candidate releases

[Dependency Audit](../../README.md) · [Rules index](../../rules.md)

Start with the [recommendations guide](../../guides/recommendations.md) for the report workflow.

[Candidate recommendations](#candidate-recommendations) · [How targets are chosen on real graphs](#how-targets-are-chosen-on-real-graphs) · [Default registry](#default-registry) · [Evidenced routes first](#evidenced-routes-first) · [Projected trees](#projected-trees) · [Peers](#peers) · [Overrides](#overrides) · [pnpm overrides](#pnpm-overrides) · [Yarn resolutions](#yarn-resolutions) · [Every published advisory](#every-published-advisory) · [Advisory bounds](#advisory-bounds) · [Composer relations](#composer-relations) · [Release age](#release-age) · [Deprecated releases](#deprecated-releases) · [Registry evidence and replay](#registry-evidence-and-replay)

## Candidate recommendations

Enable `--remediation-facts` to compare published releases with the selectors and
advisories evidenced in the audit. Audit first checks whether the current declarations
can clear the known copies with a refresh. It then checks exact controller releases.
A shared-parent recommendation names the required child and intermediate resolutions,
their selectors, and any manifest edits. A missing edge can hold a completeness claim
while an independently evidenced candidate remains visible. The summary shows how many copies are
covered and remain, and `remediation.json` holds the locations and the evidence.
Use a verified package-manager preview and a new audit to establish installed clearance.

| Input | Recommendation evidence |
| --- | --- |
| npm lockfile v2 and v3 | Manifest roots, nested and hoisted copies, known peer selectors, and public npm registry metadata. An entry without `resolved` comes from the configured default registry. A single declared project OS or CPU can rule out an optional locked package with matching platform evidence. |
| pnpm lockfile v9 | Importers and peer-qualified snapshots. An integrity-only resolution comes from the configured default registry. When a snapshot omits a selector, Audit can recover it from the exact installed public release if it admits the locked resolution. |
| `uv.lock` v1, revisions through 3 | Public registry source, a matching `pyproject.toml`, exact locked references, and captured marker bindings. Workspace members require their own matching declaration. [uv project configuration ↗](https://docs.astral.sh/uv/concepts/projects/config/) |
| `poetry.lock` 2.1 | Matching `pyproject.toml`, package groups, selectors, and captured marker bindings. |
| `pdm.lock` 4.5.0 and 4.6.0 | Matching `pyproject.toml`, recorded groups, one recorded target, and dependency selectors. [PDM lock targets ↗](https://pdm-project.org/latest/usage/lock-targets/) |
| `Pipfile.lock` spec 6 | Published fixes on public pins in the default and develop groups. A flat pin keeps its parent and directness unknown. |
| `pylock.toml` 1.0 | Published fixes and marker-aware inventory. Controller coverage requires captured roots and dependency references. A missing original selector can leave the minimum unknown. |
| Flat Python requirements | Public pinned requirements and the saved pip-audit response establish published fixes with unknown parent and directness. |
| Composer 2 lock with manifest | Production and development declarations, numeric stable releases and Composer constraints, Packagist release metadata including `conflict`, `provide` and `replace`, and evidenced PHP, extension and plugin API versions. Symfony uses this adapter. Ambiguous aliases, platform conflicts, or unbound runtimes hold the affected paths. [Composer repository metadata ↗](https://getcomposer.org/doc/05-repositories.md#metadata-url-available-packages-and-available-package-patterns) |

Python uses normalized PyPI identities, PEP 440 versions and selectors, and the marker
values the saved inputs establish. When `pyproject.toml` of the project or of a folder above it names
another package index, for example for uv or pip-tools, a package without a recorded index is not looked
up on PyPI. Its name can be private. Unknown extras, groups, platform variants, and
unbound markers hold the affected path. Yanked files are ineligible. Audit can use a
public portable artifact to establish release availability. Clearance through new
dependencies needs release metadata tied to the applicable artifact. A pip-audit
fix list supplies its exact fixed versions, unless that advisory's own OSV interval covers the
listed fix. Any other release clears a pip-audit advisory only through that advisory's own
captured OSV interval; an advisory without a decidable interval leaves the release unknown. For
Python, an OSV commit range is dropped only beside a version range: commit ranges with only an
explicit version list leave the release unknown, because a list taken from repository tags can
miss a published release. Captured OSV intervals can also supply additional affected-version evidence.

## How targets are chosen on real graphs

These rules model package-manager behavior and, where the project shows the tool, framework,
plugin and runtime conventions. [Rule layers](../../how-it-works.md#rule-layers)

Use [runtime constraints](runtime.md) to check the evaluation environment.
For the resulting actions, see [planning and digest rules](planning.md).

## Default registry

An npm entry without `resolved`, or a pnpm integrity-only entry, counts
as a public copy only when no registry other than the public npm registry is configured in
the environment, user, global or project `.npmrc`, or in `pnpm-workspace.yaml`. A scope
registry also holds the project.

## Evidenced routes first

Audit first looks for a plan whose every dependency route is in
the lockfile. When none exists because a changed release declares dependencies the lockfile
cannot route, or a refreshed child has dependencies of its own, Audit searches again and lets
the package manager resolve those dependencies afresh. That plan lists each such dependency
as a `dependency-resolution` action and always requires resolution. Its coverage stays
partial. A resolved dependency is expected at a locked copy that already satisfies every
selector, because package managers keep it; otherwise at the highest admitted release, which
must not be one that captured advisories mark as affected. An affected kept copy stays in
`remaining`. An affected copy that an evidenced route no longer reaches remains with
`requires_resolution`, unless no changed release declares its package and every
dependency resolved afresh is a terminal release. Then the copy leaves the install and is
covered as `removed_by_target`.

**In-range refresh before a breaking route.** When the evidenced plan crosses a breaking
boundary (a major, or a 0.x minor) and the in-place trial, with the controller where it is, was
held only by `child_routes_unverified`, Audit runs the resolution pass on that trial too. For
each dependency of a refreshed child that no locked copy serves, the pass needs the
package's registry document and published advisories, resolves it to the release the package
manager would install and requires that release to be clear; a live run fetches and saves them
with the candidate inputs, and a bundle without them keeps the hold. A refresh that then
clears every copy the breaking plan covers is the recommendation: its `child-refresh`
actions carry `resolves_to` and join the refresh set, and the breaking release stays listed as
the `full_coverage` alternative. A refresh that clears only some of those copies loses to the
plan that covers more. The digest no longer notes `no_within_line_evaluated` when the in-place
trial ran; it notes `no_within_line_candidate` when that trial found nothing.

## Projected trees

When a newer controller release declares dependencies the lockfile
cannot route, the search above stops one level deep. After the search, Audit therefore
projects the tree such a release would install from captured registry metadata: the newest
eligible stable release of the installed line, of each of the three nearest later breaking
lines and of the newest line, and the minimum alternative, when that release's trial holds
`changed_dependency_route`, `child_routes_unverified` or `requires_resolution` (a release
held only by a peer it cannot route is not projected and keeps `changed_dependency_route`).
A dependency reuses a locked copy where the package manager would: for npm the dependent's
own copy or the nearest admitted copy in an enclosing `node_modules`, for pnpm an admitted
copy already reachable from the controller, for Composer and Python lockfiles the locked
version when every selector, old and new, admits it. A reused copy keeps its locked subtree.
Any other dependency is resolved to the highest stable release its selector admits, as the
package manager would pick it, and expanded in turn. The projected trial replaces the
release's entry in `evaluated[]` (`projected`, `remaining`). An affected copy the projected
tree keeps at its location, because the release or a package it resolves afresh reuses it,
is judged by the member rule on the selector that reuses it; a copy another declared dependency
reaches stays `separate_controller`; otherwise the copy is `removed_by_target` when the tree
holds no package of its name, `replaced_by_target` (with `target`, and `becomes` when the
clean version is a reused locked copy) when it holds the name only at unaffected versions, and
`projected_affected` when it holds an affected version. A vendored copy follows the [vendored copy rules](planning.md#vendored-copies). A projected target replaces the target the search found only when it clears strictly
more copies and crosses no more breaking boundaries; among projected targets the lowest breaking distance wins, then the most copies
cleared, then the highest version. A projection that installs afresh a version captured
advisories affect (`introduces`), or whose advisory capture is incomplete, is never selected
and clears nothing in the second case; it is listed as an alternative with reason
`introduces_affected` or `advisory_scope_partial`. A breaking projection that clears more
than the selected target is the `full_coverage` alternative. Unmet peers of projected
packages are listed and do not hold; a peer whose provider the projection changes holds with
`projection_peer_unresolved`. A projection stops, leaving the trial `unknown`, with
`projection_limit` (more than 2,000 package versions, the controller's visit allowance, or
120 seconds of projection fetches in the run), `projection_metadata_incomplete` (a missing or
incomplete packument, or the projection's own run-wide allowance of 2,000 lookups, separate
from the capture's), `projection_opaque_dependency`, `projection_selector_unknown` or
`projection_conflict`. A stop with `dependency_too_new` holds the release
as [too new](#release-age). `limits` names `projection_lookups` or `projection_time` when the run
reached them. Every stop is saved with the candidate inputs, so a raw replay stops at the same
package. A selected projection is a forecast: it keeps `requires_resolution` and the
package manager's preview remains the proof. Why: a later line that drops a deprecated
package was reported `unknown`, although the captured metadata showed which copies leave.

## Peers

An optional peer the project does not install constrains nothing. An optional
peer the dependent would resolve to an installed copy of must admit that copy. An installed
peer stays in place while the new peer selector still admits it.

## Overrides

npm and pnpm apply overrides only from the project's root manifest, so the
overrides a dependency release publishes are ignored. A root override that Audit does not
model, such as `lru-cache@^11` or an override scoped to one parent, holds only the packages
it can pin. A `$name` value follows the root declaration. A root override of the form
`name: range` that the locked copy satisfies replaces the ranges its dependents declare:
every check treats a release the override admits as admitted for every dependent, and a
refresh forecast (`resolves_to`) is the highest release of the override's range, subject to
the release age, not of the dependents' ranges. A copy it governs is therefore cleared by a
refresh of the package, and `audit query release` answers `clears` for a release of its range
that the dependents exclude. A release outside the override's range still needs the override
changed: the recommendation lists `remove-override` and holds the copy
`override_removal_requires_resolution`. The first-pass candidate list keeps its own hold,
`override_unverified`, for every copy that carries an override. Why: a copy kept outside its
parents' ranges by an override was credited to a parent upgrade that npm does not act on.

## pnpm overrides

pnpm overrides are read from the lockfile, `pnpm-workspace.yaml` and the
member manifests. A plain `name: range` override is the selector for its package exactly as
an npm one is (above): a copy the range admits is cleared by a refresh, the forecast is the
range's highest release, and `audit query release` answers by the range. The same name with
two different ranges, or also pinned by a scoped key, is held. Any other key (`name@range`,
`parent>name`) is not modelled: the package it pins, the last name of a `parent>name` chain,
is held as an unverified override (`override_unverified`; Audit names no route for its copies)
and the rest of the project is assessed. A key of another shape, or an unreadable declaration,
holds the project (`overrides_incompletely_captured`, `declarations_unavailable`).

## Yarn resolutions

Yarn applies `resolutions` only from the root `package.json`. A key that is a
package name, or `**/name`, is a plain override of that name exactly as an npm one is (above).
It binds the dependencies declared under that name, so `ms: 2.1.3` does not change an alias such
as `my-ms: npm:ms@2.0.0`: the alias keeps its own range, and a refresh the alias excludes is not
planned. A next step never proposes an override for an alias; an alias that no parent release
admits a fix for holds the copy as `upgrade-blocked` (`parent_selector_excludes`). A resolution
that pins the affected release, on a direct dependency too, holds the copy as `upgrade-blocked`
with `override_removal_requires_resolution` until the resolution changes. Any other key
(`parent/child`, `name@range`) is not modelled: the project's candidates are held with
`overrides_incompletely_captured`, and the copies it may resolve make the assessment `partial`.
A member's `resolutions` change nothing, as in Yarn, and add a
[limit](ecosystems.md#yarn-drift-and-resolutions).

## Every published advisory

When OSV is a selected source, Audit also asks OSV for every
advisory published for each package whose releases it looks up, and saves the answer with
the release evidence for replay. Every target, next step and resolved release is checked
against those advisories as well as the ones found on installed copies, so Audit never names
a release that a known advisory covers. Withdrawn advisories are ignored. A published Python
advisory with commit ranges and only an explicit version list leaves a release it does not list
unknown. When the lookup
is offline or fails, Audit checks only the advisories found on installed copies.

## Advisory bounds

An npm OSV bound written as `13.0` is read as `13.0.0`. A Composer
pre-release bound such as `6.0.0-BETA1` orders every stable release as its base release does.

## Composer relations

A release that conflicts with a locked version is ineligible, and so
is a release that a locked package declares a conflict with. A
release that changes the packages its installed release provides or replaces stays unknown.

## Release age

By default, Audit waits one day before recommending a new npm, pnpm, Yarn, Maven or Gradle
release, including a security fix. This waiting period, sometimes called a dependency
cooldown, gives registries time to withdraw compromised releases. It cannot
guarantee that a release is safe. Audit measures age from registry publication
to the saved assessment time.

The effective minimum is the longer of Audit's floor and the project's minimum.
Use `--min-release-age` in whole minutes. For example, `72h` raises the floor
to three days and `0` disables only Audit's floor. Composer and Python releases
have no floor. Maven and Gradle projects have the floor alone, also without
`--remediation-facts`: Audit reads no minimum from their files.
[The age of a Maven fix target](ecosystems.md#age-of-a-fix-target) says how Audit reads the time and
what the reports show.

| Project setting | Unit |
|---|---|
| pnpm `minimumReleaseAge` in `pnpm-workspace.yaml` | Minutes |
| pnpm `minimum-release-age` in `.npmrc` before pnpm 11 | Minutes |
| pnpm 11 default | 1,440 minutes |
| npm `min-release-age` in `.npmrc` | Days |
| Yarn 4.10 or later `npmMinimalAgeGate` in `.yarnrc.yml` | Minutes, or a number with `ms`, `s`, `m`, `h`, `d` or `w` |
| Yarn 4.15 or later default | 1,440 minutes |

See the [supported configuration locations](execution.md#pinned-package-manager).
The project's `minimumReleaseAgeExclude` entries can relax its own minimum,
including the pnpm 11 default. Audit's floor still applies. In an exclusion
pattern, `*` matches any characters.

Audit reads `npmMinimalAgeGate` from the nearest `.yarnrc.yml` that sets it in
the project or a parent directory inside the repository, and rounds it up to whole minutes. A
value Yarn refuses, such as `3D` or `-1`, or a file that cannot be read or holds more than one
YAML document, is `declared unknown` with a limit, never `none`. A positive gate in `npmScopes`
raises the minimum to the longest gate for every package; any per-scope gate adds a limit.

A Yarn 2 or later project without a top-level key gets Yarn's default of 1,440 minutes when
Audit can tell that Yarn 4.15 or later installs it. The source names the evidence, checked in
this order:

1. `yarn-yarnpath-default`: `yarnPath` in the nearest `.yarnrc.yml` inside the repository names
   a release file of 4.15 or later, such as `.yarn/releases/yarn-4.19.0.cjs`. Yarn runs that file.
2. `yarn-packagemanager-default`: `packageManager` in the project's own `package.json` pins Yarn
   4.15 or later, such as `yarn@4.19.0`. A pin in a parent directory's `package.json` is not read.
3. `yarn-lockfile-default`: there is no readable pin, and `yarn.lock` is at metadata version 10
   or later, which only Yarn 4.15 or later writes.

A readable pin to an earlier Yarn decides on its own, whatever the lockfile's metadata version:
the project is `declared none`, with the limit
`Yarn's default release age is not applied; the project pins a Yarn earlier than 4.15`. A pin
with no exact version, such as `yarn@4` or a release file named `yarn-berry.cjs`, is skipped and
the next evidence decides. So is a prerelease of 4.15.0 or earlier, such as `yarn@4.15.0-rc.1`;
a prerelease of a later line, such as `yarn@4.16.0-rc.1`, counts as 4.15 or later. A Yarn 1 pin
is skipped too, because Yarn 1 cannot write a Berry lockfile. With no readable pin and an older
lockfile, the project is `declared none`, unless a per-scope gate sets it, with the limit
`Yarn's default release age is not applied; the Yarn version is not known from yarn.lock`.
Audit's floor still applies. A longer per-scope gate replaces the default.

A gate or `yarnPath` in a `.yarnrc.yml` outside the repository, such as in the home directory,
is not read; a gate there is named in a limit, and such a file that cannot be read gets the
limit `a .yarnrc.yml outside the repository could not be read; a release-age gate there is not known`.
A gate set only in `YARN_NPM_MINIMAL_AGE_GATE` is not seen. Yarn 1 has no such setting.

If the lowest release that fixes a finding is too new, Audit marks the step
`upgrade-blocked` with `release_too_new` and the publish time. `digest.md` also says when the
wait ends, for example "`next 16.3.1` was published `2026-12-22T09:00:00Z` and can be installed from
`2026-12-23T09:00:00Z`". Rerun after that time. A missing publish time leaves the release's
age unknown. The age check never blocks an already installed version.

Every npm command in the plan that chooses versions carries the limit as `--before`, for example
`npm install next@16.2.9 --before=2026-12-22T12:00:00Z`. It is the saved assessment time minus the
effective minimum. Without it, a package that the new version needs could come in too young. On the command
line it replaces `min-release-age` of `.npmrc`; the effective minimum is never shorter. Yarn commands carry no
limit: Yarn 1 has no such setting, and Yarn 4 reads it from `YARN_NPM_MINIMAL_AGE_GATE` only since 4.10. pnpm
rows have [no commands](planning.md#pnpm-commands).

The same limit applies to the packages an upgrade brings in. When a release needs a new package,
and every version that fits is too new, npm, pnpm and Yarn refuse the install under this limit. Audit then treats
the release as if it were too new itself: it takes an older release, or marks the step
`upgrade-blocked` with `dependency_too_new`, the package and its publish time. `digest.md` lists it
with the other fixes that are too new, with the time from which that package can be installed. It names one waiting package for each fix; another one
can hold the fix longer, so run Audit again at that time. A package that fits
and is already locked is kept, whatever its age. An optional package never holds a release: npm
and pnpm leave out one they cannot install. Audit checks the packages a release names, and
in a [projected tree](#projected-trees) also the packages below them. A [joint upgrade](planning.md#joint-rows) is checked with
what the run has already read, and a package it has not read is named as below.

New packages are not checked in a project that sets any root override: npm or pnpm `overrides`, or Yarn
`resolutions`. An override can decide which release is installed, and Audit does not follow every form
of it. The recommendations then ignore the age of new packages. The run conditions of
`summary.md` and `digest.md` say it in one line, and `candidates[].release_age` has
`new_packages_unchecked`. After the upgrade, look up when each new package in the lockfile was
published. The same applies when the overrides could not be read. [Issue 620](https://github.com/zazzcode/zazzles/issues/620) tracks the exact check.

If the publish time of a new package is unknown, or its releases could not be read, Audit does not treat it as too new. It names the
package in `undated_dependencies`, and its row in `dependencies.jsonl` has the note `dependency_undated`. A table of `digest.md` names it beside
the upgrade. For a project with steps on the plan's page, `digest.md` and `summary.md` name it under **Check before you follow the page**.

Every run saves the project declaration in
[`projects[].release_age_policy`](../../findings-schema.md#projects).
With `--remediation-facts`, it also records the floor and effective minimum.

The run conditions of the report, `summary.md` and `digest.md`
state it for each npm, pnpm and Yarn project before any finding, in the same words: `Release age:
declared 60 minutes (pnpm-workspace.yaml); effective 1440 minutes (zazzles-floor).`, with
`declared none`, `declared disabled (.npmrc)` for an explicit zero, `declared unknown` when the
pnpm version is unknown, or `effective: not applied (candidate evaluation off)`. A bundle saved
before the record has no captured policy; when its companion records the minimum the
candidates applied (`candidates[].release_age`), the line reads `Release age: declared not
captured; effective 1440 minutes (zazzles-floor).` from that record, and otherwise `Release age:
not captured.` Replay never infers a policy that was not captured.

For pnpm's own settings and defaults, see [pnpm supply-chain security ↗](https://pnpm.io/supply-chain-security)
and the [pnpm 11 release notes ↗](https://pnpm.io/blog/releases/11.0); for Yarn's, see
[Yarn settings ↗](https://yarnpkg.com/configuration/yarnrc#npmMinimalAgeGate).

## Deprecated releases

A deprecated npm release is never named as a new target or step. A copy
whose clearing releases are all deprecated, or whose package's newest release is deprecated
with none clearing, gets a `replace` step with `no_clearing_release_deprecated`. An installed
release can stay even when deprecated; a controller's flag is reported as
`installed_deprecated`. Packagist's `abandoned` flag covers every release of a
package, so it does not hold a Composer upgrade.

## Registry evidence and replay

Public registry requests require evidence of the locked dependency's origin. Private,
direct-URL, VCS, local, and ambiguous dependencies can leave candidate evidence unavailable.
Offline evaluation uses eligible cached inputs. Raw replay uses only the evidence captured
at the saved assessment time. OSV contributes affected-version evidence where captured.
NVD, CISA KEV, and FIRST EPSS availability describes advisory enrichment and prioritization.
Those sources do not supply package selectors or published dependency releases.
