# Dependency audit summary

`probe` · generated `2026-11-29T12:00:00Z`

## Verdict

27 advisories found in 10 package versions: 14 high, 12 moderate, 1 low. This report has no step-by-step plan for Maven. All 27 are still open. Audit does not build recommendations for Maven yet. 10 packages have a fix target, which clears the known advisories of the installed version. The advisories and the fix targets are in `report.html` and `findings.json`.

Publishers' own advisories: not checked. Audit does not ask the publishers of Maven packages yet. An advisory that only a package's publisher lists would be missing here.

## Run conditions

- Scope `all`.
- Project `.` (maven): tool `osv-scanner 2.7.1`, Maven packages resolved by Audit from `pom.xml` and 2 modules, inventory `sha256:8886dd33`; copies not computed (not built yet for Maven). Release age: declared none; effective 1440 minutes (`zazzles-floor`).
- Advisory sources: `osv` not fetched, `nvd` not fetched, `kev` not fetched, `epss` not fetched.
- Publisher advisories: not checked; Audit does not ask the publishers of Maven packages yet.
- Usage scan: not assessed.
- Vendored contents: not inspected; Audit does not inspect the archives of Maven packages yet.
- Limits: `. (maven): 1 package has the scope 'provided' or 'system': the build expects the server to supply it. It is reported as production`; `. (maven): 1 package was moved by its publisher; the inventory names the new coordinates`; `. (maven): 1 profile of the project's 'pom.xml' files was not active; a build that activates it can install other packages`; `. (maven): 10 fix targets were checked only against the advisories of the installed versions; a target can have advisories of its own`; `. (maven): 3 profiles in the POMs of dependencies depend on the build: its computer, its Java version or a property; a build can install other packages`; `. (maven): profiles that a JDK activates were evaluated for Java 17`.
- Names behind the limits: `raw/projects/1/inventory.json`, in `limits[].subjects`. The packages behind the counts of fix targets are in `findings.json`.
- Other units: 10 affected package versions; 27 advisories; 27 advisory ID sets; 27 occurrences.

## Left open

27 advisories found in 10 package versions: 14 high, 12 moderate, 1 low. This report has no step-by-step plan for Maven. All 27 are still open. Audit does not build recommendations for Maven yet. 10 packages have a fix target, which clears the known advisories of the installed version. The advisories and the fix targets are in `report.html` and `findings.json`.

## Run evidence

- Affected copies by scope: all null `copies_not_computed` (0/1 projects) · prod null `copies_not_computed` (0/1 projects) · dev null `copies_not_computed` (0/1 projects) · unknown null `copies_not_computed` (0/1 projects).
- Excluded member locks: none.
- Sources not final: 8: `.` epss, all pass: `missing_input` (`skipped_offline`); `.` kev, all pass: `missing_input` (`skipped_offline`); `.` nvd, all pass: `missing_input` (`skipped_offline`); and 5 more.
- Open disagreements: 0.
- Inconsistent lock edges: 0.
- Evidence complete: no, 7 limits.
- Full evidence: `report.html` (Run evidence) and `audit query evidence --bundle <this folder>`.

## Support dates

Until when each version line gets security fixes. This is information: it changes no recommended version. The source page of each date is in `findings.json`.

- `.` (maven): Audit does not look up support dates for Maven packages yet. Unknown does not mean supported.

Detail: `digest.md` (commands and notes), `report.html` (evidence) and `audit query <subcommand> --bundle <this folder>`. Omitted to fit 60,000 bytes: none.
