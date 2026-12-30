# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-12-12T00:00:00Z` · audit `dev` · evaluator `15`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it, except where the text counts advisories and package versions.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

3 advisories found in 3 package versions: 3 of unknown severity. This report has no step-by-step plan for Python. All 3 are still open. Audit's recommendations are in `remediation.json`.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

## Run conditions

- Scope `all`.
- Project `.` (python): tool `osv-scanner`; copies not computed (unsupported: ecosystem). Runtime: `python` `3.9.18` (eol), from `.python-version`; target `3.13.x` (`enough_support`).
- Runtime support, `.` (python): Python 3.9 has had no security fixes since 2025-10-31. The plan has the upgrade to 3.13.x.
- Advisory sources: `OSV` `not_applicable`.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: not assessed.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: `. (python): TOML lockfiles report all packages as production; development dependencies were not told apart`; `external audit evidence provenance is supplied by the caller; target revision is checkout metadata`; `. (python): historical audit tool version is unknown`.
- Other units: 3 affected package versions; 3 advisories; 3 advisory ID sets; 3 occurrences.

## Support ends within twelve months or is unknown

Information only: it changes no target. All dates: `projects[].support` in `findings.json`.

- `.` (python): Status on 2026-12-12, from dates read on or after 2026-11-29.
  - The end of the installed, a proposed or the newest version is unknown, which does not mean supported: `zz-easy`, `zz-tool`, `zz-web`.

## Left open

3 advisories found in 3 package versions: 3 of unknown severity. This report has no step-by-step plan for Python. All 3 are still open. Audit's recommendations are in `remediation.json`.

## Not shown

- Nothing collapsed by the overflow rules.
