# Dependency audit summary

`shop` · generated `2026-11-29T12:00:00Z`

## Verdict

9 advisories found in 5 package versions: 1 critical, 1 high, 7 moderate. This report has no step-by-step plan for Gradle. All 9 are still open. Audit does not build recommendations for Gradle yet. 5 packages have a fix target, which clears the known advisories of the installed version. The advisories and the fix targets are in `report.html` and `findings.json`.

Publishers' own advisories: not checked. Audit does not ask the publishers of Gradle packages yet. An advisory that only a package's publisher lists would be missing here.

## Run conditions

- Scope `all`.
- Project `.` (gradle): tool `osv-scanner 2.7.1`, Gradle packages from the supplied inventory `bom.json` `sha256:874e0e31`; copies not computed (not built yet for Gradle). Release age: declared none; effective 1440 minutes (`zazzles-floor`).
- Advisory sources: `osv` not fetched, `nvd` not fetched, `kev` not fetched, `epss` not fetched.
- Publisher advisories: not checked; Audit does not ask the publishers of Gradle packages yet.
- Usage scan: not assessed.
- Vendored contents: not inspected; Audit does not inspect the archives of Gradle packages yet.
- Limits: `. (gradle): 1 package is not reached from the project through the packages of the supplied inventory; it has no path, and whether the project itself needs it is not known`; `. (gradle): 5 fix targets were checked only against the advisories of the installed versions; a target can have advisories of its own`; `. (gradle): the inventory 'bom.json' was supplied by the owner, SHA-256 '874e0e313bd31bd080bc95cf3959a5313d8b811d85c1d88a48f70824e2448101'; Audit cannot tell whether it belongs to this revision`; `. (gradle): the packages that the build marked with 'cdx:maven:package:test' in the supplied inventory are reported as development, and all others as production`.
- Names behind the limits: `raw/projects/1/inventory.json`, in `limits[].subjects`. The packages behind the counts of fix targets are in `findings.json`.
- Other units: 5 affected package versions; 9 advisories; 9 advisory ID sets; 9 occurrences.

## Left open

9 advisories found in 5 package versions: 1 critical, 1 high, 7 moderate. This report has no step-by-step plan for Gradle. All 9 are still open. Audit does not build recommendations for Gradle yet. 5 packages have a fix target, which clears the known advisories of the installed version. The advisories and the fix targets are in `report.html` and `findings.json`.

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

- `.` (gradle): Audit does not look up support dates for Gradle packages yet. Unknown does not mean supported.

Detail: `digest.md` (commands and notes), `report.html` (evidence) and `audit query <subcommand> --bundle <this folder>`. Omitted to fit 60,000 bytes: none.
