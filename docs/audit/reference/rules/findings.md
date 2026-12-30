# Versions, paths, counts and severity

[Dependency Audit](../../README.md) · [Rules index](../../rules.md)

[One record per version](#one-record-per-version) · [Dependency paths](#dependency-paths) · [Counting advisories](#counting-advisories) · [Fix target and change size](#fix-target-and-change-size) · [Severity](#severity)

## One record per version

Audit displays a [record per installed version](../../findings-schema.md#libraries-and-paths). npm
reads the versions from the lockfile and attaches advisories by their affected ranges. It retains
indeterminate matches with a limit and withholds precise version-specific fix claims. pnpm supplies versions per advisory finding. npm's indirect-only
parent entries contribute paths and can supply a fix target.

**What we recommend.** Review each installed version and check the package named in its fix.

**Why.** Two installed versions can carry different advisories, and a transitive upgrade may require a
change to a direct parent.

## Dependency paths

npm paths come from a breadth-first walk through lockfile dependencies with nearest package
resolution. The walk tracks one shortest candidate per member, first hop and affected install
location. Lockfile version 1 and missing entries use a fallback path with a limit. pnpm supplies its
own paths. The report retains the five shortest distinct candidates and the full
[path candidate count](../../findings-schema.md#libraries-and-paths).

A peer that the declaring package marks optional in `peerDependenciesMeta` and that nothing
installs is excluded (`optional_peer_absent`), because npm installs it only on demand. Any other
dependency the lockfile cannot resolve is a graph gap, and the run conditions count each such edge
once: `npm dependency graph skipped N missing or unsupported edges`.

**What we recommend.** Read the first path as a starting point and check whether the fix names a top-level package.
Use the candidate count to see whether the version occurs through several routes.

**Why.** An install path can hide a hoisted package's parent. The displayed chains show how dependency
edges reach that package.

## Counting advisories

The repository headline counts distinct advisory IDs across projects and uses the strongest
observed severity for each ID. The report also gives the affected package-version record count
and the number of record-and-advisory occurrences. Project rows report their own counts. The
same advisory can occur in both production and development-only scope totals.
[Repository totals](../../findings-schema.md#repository-totals)

An affected installed copy is one lockfile location or snapshot. Several copies can share a
package-version record. Audit publishes a repository copy total when that unit is fully
covered. [Installed copy evidence](../../findings-schema.md#installed-copy-evidence)

**What we recommend.** Compare like units and severity sources between runs. Review any coverage limit before
interpreting a change in totals.

**Why.** One advisory can affect several versions and appear in multiple projects. The exposed advisory
records in a tool's output can also differ from its own metadata totals.

## Advisory names

One weakness can have two advisory records with different affected ranges. For Yarn, Audit joins them into
one advisory and matches results by its first ID. When the record of that ID does not cover the installed
version and the other record does, Audit shows the other record: its name, link, title and description. The
first ID stands under "Aliases".

Example: `path-to-regexp` 1.2.1. `GHSA-37ch-88jc-xwx2` covers versions below 0.1.13, and
`GHSA-9wv6-86v2-598j` also covers 0.2.0 to 1.9.0. The report shows `GHSA-9wv6-86v2-598j`. In
`findings.json` the first ID stays, and `url` names the shown record. `audit query advisories` prints both,
as `id` and `shown_id`.

**What we recommend.** Read the shown record. Search the data by either ID.

**Why.** A reader who opens a record that does not name the installed version takes the finding for an error.
An ID that changes with the version would break comparisons between runs.

## Fix target and change size

npm supplies a candidate package and version when its fix is exact. A parent fix is compared
against the installed parent version where it can be established. A boolean npm fix records
whether the tool knows of a fix. Both boolean values leave the target unspecified and list the
unresolved IDs. An explicit false reports change size `none`.

pnpm takes the highest exact `>=X` lower bound and lists advisories without one as
[unresolved](../../findings-schema.md#advisories-and-fixes). A record can have both a candidate and
unresolved entries. The report labels such a version as a candidate and shows the number of
unresolved advisories. Downgrades, same-version targets, prerelease targets and unavailable
versions have unknown change size. A minor change below 1.0 is reported as major.

In the pnpm example, PostCSS 8.4.14 and 8.4.31 have candidate 8.5.23 (minor). sharp 0.33.5 has candidate
0.35.5 (major), and zod 3.21.4 has candidate 4.6.6 (major). For Next.js 13.4.19 and 15.0.4 the candidate is
16.5.2 (major). It comes from the publisher's own advisories, not from pnpm.

**What we recommend.** Batch compatible patch and minor changes after review. Check major and pre-1.0 breaking
changes individually, and inspect every unresolved advisory.

**Why.** A candidate reflects the exact fix evidence the tool gave. Change size and unresolved items
help teams plan and test the upgrade.

## Severity

The [severity](../../findings-schema.md#advisories-and-fixes) is the tool's label. npm can supply CVSS
and CWE. pnpm supplies CWE when present. When enrichment is enabled, the report applies the [CVSS ordering](advisories.md#cvss-ordering-and-the-ci-gate).

**What we recommend.** Use severity to prioritize review and inspect the advisory details before acting.

**Why.** Severity helps order work. Each tool supplies a different amount of advisory context.
