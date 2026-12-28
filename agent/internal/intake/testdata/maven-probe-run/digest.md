# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-11-29T12:00:00Z` · audit `dev` · evaluator `none`
Unit: advisory and package version. Audit does not count installed copies for Maven yet.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

27 advisories found in 10 package versions: 14 high, 12 moderate, 1 low. This report has no step-by-step plan for Maven. All 27 are still open. Audit does not build recommendations for Maven yet. 10 packages have a fix target, which clears the known advisories of the installed version. The advisories and the fix targets are in `report.html` and `findings.json`.

Publishers' own advisories: not checked. Audit does not ask the publishers of Maven packages yet. An advisory that only a package's publisher lists would be missing here.

## Run conditions

- Scope `all`. Target revision `fd0a6c20`.
- Project `.` (maven): tool `osv-scanner 2.7.1`, Maven packages resolved by Audit from `pom.xml` and 2 modules, inventory `sha256:8886dd33`; copies not computed (not built yet for Maven). Release age: declared none; effective 1440 minutes (`zazzles-floor`).
- Advisory sources: `osv` not fetched, `nvd` not fetched, `kev` not fetched, `epss` not fetched.
- Publisher advisories: not checked; Audit does not ask the publishers of Maven packages yet.
- Usage scan: not assessed.
- Vendored contents: not inspected; Audit does not inspect the archives of Maven packages yet.
- Limits: `repository discovery skipped 1 build, cache, metadata or output directories`; `. (maven): 1 package has the scope 'provided' or 'system': the build expects the server to supply it. It is reported as production`; `. (maven): 1 package was moved by its publisher; the inventory names the new coordinates`; `. (maven): 1 profile of the project's 'pom.xml' files was not active; a build that activates it can install other packages`; `. (maven): 10 fix targets were checked only against the advisories of the installed versions; a target can have advisories of its own`; `. (maven): 3 profiles in the POMs of dependencies depend on the build: its computer, its Java version or a property; a build can install other packages`; `. (maven): profiles that a JDK activates were evaluated for Java 17`.
- Names behind the limits: `raw/projects/1/inventory.json`, in `limits[].subjects`. The packages behind the counts of fix targets are in `findings.json`.
- Other units: 10 affected package versions; 27 advisories; 27 advisory ID sets; 27 occurrences.

## Support ends within twelve months or is unknown

Information only: it changes no target. All dates: `projects[].support` in `findings.json`.

- `.` (maven): Audit does not look up support dates for Maven packages yet. Unknown does not mean supported.

## Left open

27 advisories found in 10 package versions: 14 high, 12 moderate, 1 low. This report has no step-by-step plan for Maven. All 27 are still open. Audit does not build recommendations for Maven yet. 10 packages have a fix target, which clears the known advisories of the installed version. The advisories and the fix targets are in `report.html` and `findings.json`.

## Not shown

- Nothing collapsed by the overflow rules.
