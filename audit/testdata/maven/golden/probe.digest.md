# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-11-29T12:00:00Z` · audit `dev` · evaluator `none`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it, except where the text counts advisories and package versions.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

27 advisories found in 10 package versions: 14 high, 12 moderate, 1 low. This report has no step-by-step plan for Maven. All 27 are still open. Audit does not build recommendations for Maven yet. The advisories and the fix targets are in `report.html` and `findings.json`.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

## Run conditions

- Scope `all`.
- Project `.` (maven): tool `osv-scanner 2.7.1`, Maven packages resolved by Audit from `pom.xml` and 2 modules, inventory `sha256:e6ae6b2a`; copies not computed (not built yet for Maven).
- Advisory sources: `osv` not fetched, `nvd` not fetched, `kev` not fetched, `epss` not fetched.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: not assessed.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: `. (maven): 1 package has the scope 'provided' or 'system': the build expects the server to supply it. It is reported as production`; `. (maven): 1 package was moved by its publisher; the inventory names the new coordinates`; `. (maven): 1 profile of the project's 'pom.xml' files was not active; a build that activates it can install other packages`; `. (maven): 10 fix targets were checked only against the advisories of the installed versions; a target can have advisories of its own`; `. (maven): 3 profiles in the POMs of dependencies depend on the build: its computer, its Java version or a property; a build can install other packages`; `. (maven): profiles that a JDK activates were evaluated for Java 17`.
- Other units: 10 affected package versions; 27 advisories; 27 advisory ID sets; 27 occurrences.

## Support ends within twelve months or is unknown

Information only: it changes no target. All dates: `projects[].support` in `findings.json`.

- `.` (maven): Audit does not look up support dates for Maven packages yet. Unknown does not mean supported.

## Left open

27 advisories found in 10 package versions: 14 high, 12 moderate, 1 low. This report has no step-by-step plan for Maven. All 27 are still open. Audit does not build recommendations for Maven yet. The advisories and the fix targets are in `report.html` and `findings.json`.

## Not shown

- Nothing collapsed by the overflow rules.
