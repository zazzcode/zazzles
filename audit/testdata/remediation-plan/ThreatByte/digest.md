# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2027-01-02T04:08:12.948031Z` · audit `dev` (`255e5e5`) · evaluator `16`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it, except where the text counts advisories and package versions.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

22 advisories found in 4 package versions: 2 critical, 8 high, 11 moderate, 1 low. This report has no step-by-step plan for Python. All 22 are still open. Audit's recommendations are in `remediation.json`.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

## Run conditions

- Scope `all`. Target revision `ede28f27`.
- Project `.` (python): tool `pip-audit 2.10.1`; copies not computed (unsupported: ecosystem). Runtime: `python` `3.13.3` (supported), from `Dockerfile`; images declare `python:3.13.3-alpine`. Next line with enough support: `3.14.x` (until 2030-10). No change is planned.
- Advisory sources: `FIRST EPSS` `fetched, not_applicable`, `CISA KEV` `fetched, not_applicable`, `NVD` `fetched, not_applicable`, `OSV` `fetched`.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: not assessed.
- Vendored contents: inspected, 0 archives (`--inspect-artifacts`).
- Limits: `repository discovery skipped 1 build, cache, metadata or output directories`; `. (python): only listed packages were audited; transitive dependencies not listed are outside coverage`; `. (python): directness is unknown from flattened requirements pins`.
- Other units: 4 affected package versions; 22 advisories; 22 advisory ID sets; 22 occurrences.

## Support ends within twelve months or is unknown

- Support dates were not recorded in this bundle. That does not mean that the versions are supported.

## Left open

22 advisories found in 4 package versions: 2 critical, 8 high, 11 moderate, 1 low. This report has no step-by-step plan for Python. All 22 are still open. Audit's recommendations are in `remediation.json`.

## Not shown

- Nothing collapsed by the overflow rules.
