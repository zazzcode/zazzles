# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-11-29T12:00:00Z` · audit `dev` · evaluator `none`
Unit: advisory and package version. Audit does not count installed copies for Maven yet.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

No known advisories found. Not checked: what `osv-scanner.toml` tells OSV-Scanner to ignore. The limits in the run conditions give 1 more reason. Audit does not ask the publishers of Maven packages yet.

Publishers' own advisories: not checked. Audit does not ask the publishers of Maven packages yet. An advisory that only a package's publisher lists would be missing here.

## Run conditions

- Scope `all`. Target revision `93b401f0`.
- Project `.` (maven): tool `osv-scanner 2.7.1`, Maven packages resolved by Audit from `pom.xml` and 2 modules, inventory `sha256:c41f1567`; copies not computed (not built yet for Maven).
- Advisory sources: `osv` not fetched, `nvd` not fetched, `kev` not fetched, `epss` not fetched.
- Publisher advisories: not checked; Audit does not ask the publishers of Maven packages yet.
- Usage scan: not assessed.
- Vendored contents: not inspected; Audit does not inspect the archives of Maven packages yet.
- Limits: `repository discovery skipped 1 build, cache, metadata or output directories`; `. (maven): osv-scanner.toml beside pom.xml can suppress advisories`; `. (maven): 1 module that only a profile lists has no file and was not read`.
- Names behind the limits: `raw/projects/1/inventory.json`, in `limits[].subjects`.
- Other units, not used below: 0 affected package versions; 0 advisories; 0 advisory ID sets; 0 occurrences.

## Support ends within twelve months or is unknown

Information only: it changes no target. All dates: `projects[].support` in `findings.json`.

- `.` (maven): Audit does not look up support dates for Maven packages yet. Unknown does not mean supported.

## Left open

No known advisories found. Not checked: what `osv-scanner.toml` tells OSV-Scanner to ignore. The limits in the run conditions give 1 more reason. Audit does not ask the publishers of Maven packages yet.

## Not shown

- Nothing collapsed by the overflow rules.
