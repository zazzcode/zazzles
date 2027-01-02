# Review remediation recommendations

[Dependency Audit](../README.md)

The [first audit](../README.md#first-steps) checks installed versions. Request
candidate evaluation to see which changes could address the findings. Audit leaves
the proposed edits for you to review and apply. For before-and-after verification,
[capture a baseline](../reference/compare.md#capture-context) before making changes.

## Vulnerability coverage and upgrade guidance

Find the declaration you can change, called the **controller**. A transitive
dependency may need a refresh within the current constraints or an upgrade to a
direct parent. Follow the dependency path to identify that parent.

| Ecosystem | Where to check direct dependencies |
|---|---|
| npm, pnpm and Yarn | Compare `package.json` declarations and allowed ranges with the exact versions in the lockfile. |
| Python | Check maintained requirements or declared dependency groups. Lockfiles include transitive dependencies. Pinned requirements cover listed pins active in the marker environment, and a flat list may hide which are direct. |
| Composer | Check `require` and `require-dev` in `composer.json` against `composer.lock`. Review abandonment separately from advisories. |
| Maven and Gradle | Audit does not build recommendations yet. Follow the path of the package to the module's `pom.xml`, or to the `build.gradle` file, that declares its first step, and use the [fix target](../reference/rules/ecosystems.md#maven-fix-targets) of the package. |

## Read candidate recommendations

Add `--remediation-facts` to a run or to an external-file ingest. Audit checks eligible
public releases on npm, PyPI and Packagist using the manifests, lockfiles and advisory
evidence it captured. The flag adds nothing for a Maven or Gradle project; its report has
a fix target for each vulnerable package, or the reason why there is none.

```bash
./bin/audit run --target "$TARGET" --scope all --no-input \
  --remediation-facts --out ./audit-candidates
```

By default, Audit waits one day before recommending an npm, pnpm, Yarn, Maven or Gradle release.
This gives registries time to withdraw compromised releases.
A project's own longer minimum, such as pnpm 11's default, `minimumReleaseAge`, Yarn's `npmMinimalAgeGate` or Yarn 4.15's default, also applies.
A fix that is still too new is shown as blocked with its publish time. For Maven and Gradle it is named beside the
[fix target](../reference/rules/ecosystems.md#age-of-a-fix-target), also without `--remediation-facts`. Use
`--min-release-age 72h` to wait longer or `--min-release-age 0` to turn the floor off.
[Release-age rule](../reference/rules/candidates.md#release-age) ·
[What the pull request for such a fix looks like](../../remediation/audit/choosing-an-upgrade.md#wait-a-day-before-using-a-new-release)

## Read the proposed change

The same run writes [`remediation-plan.html`](remediation-plan.md), which puts the plan in pull
requests. When the plan has two phases, it says where you can stop.

For the example above, open `audit-candidates/remediation-plan.html`, and compare a step with the
[advisory fix](results.md#follow-one-finding) in `report.html`. The report has only the findings.
With `--remediation-facts`, `remediation.json` has what Audit recommends for every project whose
recommendations were evaluated, also for one without steps on that page:

| Evidence | How to read it |
|---|---|
| Controller and actions | The dependency declaration you can change. Audit checks refreshes within current declarations first, then looks for an eligible parent upgrade. |
| Child and intermediate targets | Exact versions and selecting constraints to check in a package-manager preview. A declared range can still admit an affected release. |
| Covered, conditional and remaining copies | Counts refer to locked locations. A conditional copy requires a named resolution. Remaining rows name the affected location and its reason. |
| Coverage and minimum | Complete coverage refers to the known graph under the listed actions. An earlier inconclusive release can leave the minimum unknown. |
| Edge gaps and sources | A missing selector, unresolved dependency, ambiguous provider or unbound runtime can hold coverage. `remediation.json` identifies the missing evidence, and the report names the advisory and registry sources. |

When coverage is partial, expand **lock edge details** in the report, in the section **Coverage and limits**, to find the missing
constraint or dependency. A published fix for a Python pin can be known even
when its parent is unknown. Check [input and source requirements](../reference/rules/candidates.md#candidate-recommendations).

## Check vendored dependencies

Copies vendored inside another package (npm bundled dependencies) are routed at the declared
dependency that brings their owner. Without archive inspection an owner upgrade or an owner
override stays a step marked `verify: "inspect-artifacts"`. Add `--inspect-artifacts`, which
requires `--remediation-facts`, to settle such steps: Audit downloads the published archives of
the owners at the considered releases (at most 50, 16 MiB each and 128 MiB in total,
compressed), verifies each against the registry's integrity digest before reading it, reads
only the packaged manifests and executes nothing. It is off by default.

```bash
./bin/audit run --target "$TARGET" --scope all --no-input \
  --remediation-facts --inspect-artifacts --out ./audit-inspected
```

[Vendored copy routes](../reference/rules/planning.md#vendored-copies)

## Investigate and refresh candidates

Keep the [whole bundle](saved-audits.md), including `findings.json`, `remediation.json`
when present and `raw/`. Choose the least disruptive way to answer your question.

- **Why was a release rejected?** For npm, pnpm and Yarn, try
  [`audit query release`](../query.md#release-name-version) on saved candidate inputs. For
  Composer and Python, and for a full evaluation trace, add `--evaluation-trace`
  at capture time and read `raw/evaluation-trace.jsonl.gz` with `gunzip -c`.
- **Are the release data stale?** Preserve a copy first. Running
  `audit enrich --out ./audit-candidates --remediation-facts` updates the bundle
  using saved inputs and [cache rules](../advisory-sources.md#shared-cache).
- **Are inputs missing?** If a required manifest or binding was never captured,
  run Audit again against the same pinned target.

## Usage scan

For npm, pnpm and Yarn projects with affected copies, `run` looks for references to
the direct dependencies that reach those copies. `usage` in the package's record of `dependencies.jsonl` is
a hint (`confidence: hint`) about references, and `report.html` lists the places under **Saved dependency records**. It cannot establish whether the
vulnerable code runs.

| Result | Interpretation |
|---|---|
| `referenced` | Check the reported surface, such as code or scripts, and the sample locations. |
| `not-found` (`no`) | A `remove-unused` row forecasts clearing copies only this dependency reaches. Check for missed references yourself before removal. The record preserves the other route as `fallback`. |
| `inconclusive` (`?`) | Read the reasons in the [usage record](../reference/records.md#usage-evidence). You cannot conclude the dependency is unused. |

Counts cover the whole project, including other workspace members. The scan reads
regular files without following symlinks, executing code or contacting services.
An incomplete scan cannot produce `not-found`. See the [scan rules and limits](../reference/rules/maintenance.md#usage-evidence)
for skipped directories, file budgets and how sample locations are chosen.

Use `--usage-scan=off` to skip the scan. Importing external tool output does
not scan files. `ingest --raw` replays the saved scan.

## Verify the result

Preview the proposed changes in the package manager. Review the resulting lockfile,
build and test the project, then [compare the baseline and changed state](../reference/compare.md).
Check both the remaining exposure and any new findings.
