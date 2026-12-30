# Run folders, coverage and comparison evidence

[Dependency Audit](../../README.md) · [Rules index](../../rules.md)

[Container OS coverage](#container-os-coverage) · [What audit never does](#what-audit-never-does) · [Run folders](#run-folders) · [Limits](#limits) · [Run evidence](#run-evidence) · [Comparison evidence](#comparison-evidence)

## Container OS coverage

Image declarations carry source locations, repository references and any declared platform. A
concrete manifest and platform become eligible for observed OS findings when a caller supplies a
matching, hash-checked Trivy v2 report. An index digest needs the original index and a matching
child manifest descriptor. Audit imports OS package revisions from supported Debian and Alpine
results. The image assessment uses its own lifecycle and coverage states. A missing, invalid or
incomplete report provides a coverage reason. Application advisory totals and exit codes continue
to use application dependency evidence. [Container OS evidence](../../image-os-evidence.md)

## What audit never does

Audit invokes version and help checks and the audit forms required by each source. The sole
target-writing operation is the explicitly approved Node lockfile command recorded in the
[run manifest](../manifest.md#run-manifest-schema). Tool output is treated as data.
See [network activity](../../advisory-sources.md#network-activity) for enrichment, registry and archive requests. The package managers
contact their registries.

**What we recommend.** Install or update tools yourself. Apply dependency changes through your reviewed workflow.

**Why.** A report should preserve evidence and leave upgrade decisions under your control.

## Run folders

Audit stores findings, HTML, Markdown, and a [manifest and raw evidence](../manifest.md#run-manifest-schema).
`ingest` requires `--out`, and so does `run` without a [default folder](../../guides/running.md#set-a-default-folder-for-reports). Choose a fresh directory. If you need the previous
results, preserve the whole folder before using `--replace`.

`--replace` validates the destination and replaces managed outputs. These include
`raw/`, `findings.json`, `remediation.json`, `remediation-plan.json`, `remediation-plan.html`,
`evidence.json`, `sbom.cdx.json`, `report.html`, `summary.md`, `digest.md` and `dependencies.jsonl`. Even if both files existed before,
the new run can [omit the digest and dependency records](../manifest.md#digest-availability).
[`remediation-plan.json`](../records.md#remediation-plan) is for programs, and
[`remediation-plan.html`](../../guides/remediation-plan.md) shows it to you.

Replacement also removes older bundles' `advisories/`, `candidate-metadata.json`
and `package-metadata.json` caches. Responses now live in the
[shared cache](../../advisory-sources.md#shared-cache) outside the output directory.

A lockfile must retain the
same bytes for both audit passes. A change during the run fails that project.

Replay validates evidence roles, paths and digests before publishing, retaining the producer,
scope, gate, limits, advisory enrichment and coverage outcome. For separately captured JSON, historical tool versions
come from the caller, and the target revision describes the current checkout. `audit report` redraws
HTML and Markdown and reproduces the saved exit outcome. It exits 3 instead when it fails or cannot
make the [plan record](../records.md#remediation-plan) or draw its page. Keep the raw bundle to
[validate recommendations](../candidate-data.md#replay-and-registry-provenance). Raw files retain
exact bytes and can contain private paths or registry data.

New bundles record effective options, observed or supplied tool versions and enrichment steps.
Raw replay preserves that record. A fresh run using the equivalent flags can pick up updated
advisory data. [Run provenance](../../findings-schema.md#run-provenance)

**What we recommend.** Keep the complete folder in restricted storage for `audit report`. Follow the
[CI sharing guidance](../../guides/ci.md#sharing-results) before publishing any output.

**Why.** The complete folder supports independent verification after the target and tools are gone.

## Limits

The report shows [run limits](../../findings-schema.md#findings-schema), including unsupported
ecosystems, incomplete discovery, unknown historical versions and missing evidence. The
dependency audit does not assess source-code reachability. The usage scan is a hint about
whether project files reference a declared dependency, at three levels (`referenced`,
`not-found`, `inconclusive`); it does not show that vulnerable code is or is not reached.

**A clean result names what Audit could not check.** After "No known advisories found." the reports
add the most important of these reasons for the clean projects, and how many more there are:

1. With `--scope dev`: Audit does not know the scope of some packages, such as all packages of a
   `uv.lock`. It counts them as production packages, so their advisories are not in the result.
2. A file serves only as constraints of the requirements files. Audit does not check the packages that
   only it lists. The reason names the file, and each further file is a reason of its own.
3. A requirements file has no list of what its packages bring in. Audit checks only the listed ones.
4. An `osv-scanner.toml` can tell OSV-Scanner to ignore packages or advisories.
5. `yarn.lock` holds packages from a source that Audit does not read.
6. A Maven or Gradle project has a limit that leaves something out, in the order of the
   [table of its limits](ecosystems.md#limits-of-a-maven-or-gradle-project).
7. `package.json` declares packages that Audit does not find in `yarn.lock`.
8. Requirements files were skipped because a lockfile is present.
9. With `--scope prod`: Audit does not follow what a git or URL package in `yarn.lock` brings in. If
   otherwise only development packages need the same package, Audit counts it as a development
   package, so its advisories are not in the result.

Example, for a `requirements.txt` that lists only `flask`: "No known advisories found. Not checked:
the packages that the listed ones bring in, if the requirements files do not list them." Audit does
not know whether the file is complete, so a complete file gets the same sentence. Limits that are not
about coverage, such as an untested tool version, stay in the list of limits only.

**What we recommend.** Read coverage and limits before treating an empty report as evidence about the project.

**Why.** The advisory result covers the dependencies and tool data available to that run.

## Run evidence

Audit builds `evidence.json` from the saved folder. The report and summary show
the same values. If even the required sections exceed the size limit, Audit
omits the file and reports [`evidence_limit`](../records.md#run-evidence).
Check coverage and limits before treating counts as complete.

- **No zero from a failed source.** A count that a covered project cannot supply is null with a
  reason, never 0: a detector that failed, is missing or is stale (`detector_not_complete`),
  copies that were not computed (`copies_not_computed`), records in the unknown scope, which audit
  does not track (`record_scope_not_tracked`), and the scopes a `--scope prod` run did not audit
  (`scope_not_audited`). Each total names the projects it covers.
- **Units are never added.** Affected copies, advisory associations, affected records, distinct
  advisories and the native tool's own total are separate figures, each with its definition. The
  native total keeps the tool's unit: npm counts vulnerable packages and is reconciled against
  its advisory and derived entries; pnpm counts advisories and is not reconciled. Overlap facts
  relate units without summing them.
- **Source states.** Each source of each project and pass scope is `matches`, `no_matches`,
  `missing_input`, `failed`, `stale` or `partial`, with a reason and a next step, and the feed it
  read. The all and production passes keep separate rows even when their inputs are identical.
- **Disagreements.** A tuple where saved sources do not support one claim is an open row: a range
  that excludes the reported version, an invalid OSV interval, a bound the version policy cannot
  parse, an advisory a source does not know, two IDs with no captured alias, or fixed releases
  that disagree. Equal totals across sources are never read as agreement, and without OSV
  details there are no OSV claims.
- **Lock consistency.** An edge whose resolved version is outside its declared range is
  `range_unsatisfied`; a root declaration the lock lacks is `declared_not_locked`. Overrides,
  aliases, local, Git and tarball specs, bundled and excluded edges and unparseable ranges are
  counted as unchecked, never as inconsistent. For a Yarn project the declared range is the one
  `yarn.lock` records, and a package named in the root `resolutions` is an override. An edge the
  copy graph cannot resolve is counted under its gap reason (`unsupported_resolution`,
  `missing_snapshot`, `overrides_incompletely_captured`). This is lock-only evidence.
- **Excluded member locks.** A member lock audit did not audit is listed with its owner, member,
  path, size and digest, never changes the owner's counts, makes the evidence incomplete and
  adds the `deployment_context` need. `audit query evidence --link` relates it to a separate
  audit of that member by lock digest only, and the deployment gap stays open.

Installation, tests, hosted checks, an installed inventory and the deployment context are listed
as evidence audit does not observe. [Run evidence fields](../records.md#run-evidence)

**What we recommend.** Read the evidence block on the first screen before comparing totals, and audit an excluded
member lock separately before relying on the owner's counts for that member.

**Why.** A zero from a source that did not run, or a sum of two units, would look like a result. Keeping
units, states and gaps apart lets a reviewer check each figure against its source.

## Comparison evidence

`audit compare --format evidence|html` shows what a dependency change proved between two saved
folders, and `--parent` adds a third. It decides no outcome of its own and applies these rules:

- **Every count names its basis.** A figure is a comparator tally, a count of comparator rows,
  a count of distinct comparator units (`row_units`) or a count over the two lock inventories
  (`placement`). The placement table describes movement and is never lineage evidence.
- **Tracking status.** Each advisory key of each project is, by the first rule that applies,
  `new` (no unit had it before and a row is new), `partially_remediated` (a row cleared and
  another remains or is new), `open` (a row remains or is new, none cleared), `unverified` (a
  row is inconclusive, the project is on one side only, a unit of the package has an unknown
  status, or no comparator row decided it) or `remediated` (every row cleared). A library takes
  the same statuses from its advisories.
- **Never remediated without evidence.** A one-sided project, an unknown unit or a key no row
  decided is `unverified`, never `remediated`. A clear on a pair that is not bound carries
  `binding_not_bound`. Aliases such as CVE IDs are used to find entries, never to join them.
- **Versions follow the ecosystem.** PHP packages are compared by Composer's rules. For the range
  `>=1.0.0,<1.2.0|>=2.0.0,<2.3.0`, an upgrade from 1.1.0 to 1.2.0 is cleared and one to 2.1.0 is not.
  An upgrade to a PHP version with a suffix, such as `-beta1` or `-p3`, stays undecided, because Audit
  compares only plain releases. The row then says `predicate_unsupported`.
- **Strength.** `strength` is the weakest clear of an entry, from strongest to weakest:
  `frozen_source` (a frozen feed, or a removal on a frozen pair), `two_sided_predicate`,
  `removal` (on a live feed) and `live_feed_range` (the baseline's range alone). One entry's
  status never changes the comparison's clearance claim.
- **Clearance claim.** `complete_for_scope` needs both folders on one observed frozen feed, a
  bound and complete comparison with complete detection, at least one affected baseline unit,
  and no remaining, new or inconclusive transition. Otherwise a comparison with a clear is
  `partial` with each unmet condition, `none` without one, or `no_baseline_association` when the
  baseline has no affected unit.
- **No sums across comparisons.** A chain's `parent_step`, `immediate` and `full_stack` are
  three separate comparator runs. No field adds counts across them, across siblings or across
  units of different kinds.
- **A new runtime first, then new packages.** For Python and PHP, one comparison from the old
  runtime to the final state cannot tell what made an advisory disappear, so it stays undecided. Capture
  the state in the middle too. Give all three runs a `--comparison-context` with the same `lineage`
  and `baseline_revision`. Example: `acme/lib` 1.1.0 on PHP 8.1, the same lock on PHP 8.4, then
  1.2.0 on PHP 8.4. With the middle folder as `--parent`, the whole stack reads `cleared`, and its basis
  names `runtime_steps`. If a package, an advisory, a scope or the audit tool also changed in the first
  step, the row stays undecided and says which.

[Comparison evidence fields](../records.md#comparison-evidence)

**What we recommend.** Read the clearance claim and the tracking strength before reporting a CVE as remediated, and
replay both states on one frozen feed when the strength is `live_feed_range`. Compare two
candidates from one parent as two invocations. Run Audit right after a runtime upgrade, before any
package changes.

**Why.** Grouping rows the comparator already decided keeps one source of truth for each outcome, and a
weakest-clear strength shows how far each result can be trusted. A step-by-step sum would credit
a fix that a later step undid.
