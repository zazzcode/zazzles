# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-12-29T02:02:20.584979Z` · audit `dev` (`255e5e5`) · evaluator `14`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it, except where the text counts advisories and package versions.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

2 advisories found in 1 package version: 2 high. This report has no step-by-step plan for PHP. Both are still open. Audit's recommendations are in `remediation.json`.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

## Run conditions

- Scope `all`. Target revision `a1978a2f`.
- Project `vulnerabilities/api` (php): tool `composer 2.11.3`, lockfile `vulnerabilities/api/composer.lock` `sha256:589993ae`; copies not computed (unsupported: ecosystem). Runtime: `php` not bound by the project; evaluated on `8.6.x`; target `8.6.x` (`newest_maintained`; fallback `8.4.x`).
- Advisory sources: `FIRST EPSS` `fetched`, `CISA KEV` `fetched`, `NVD` `fetched`, `OSV` `fetched, unavailable (not_found)`.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: not assessed.
- Vendored contents: inspected, 0 archives (`--inspect-artifacts`).
- Limits: `repository discovery skipped 1 build, cache, metadata or output directories`.
- Other units: 1 affected package version; 2 advisories; 2 advisory ID sets; 2 occurrences.

## Support ends within twelve months or is unknown

- Support dates were not recorded in this bundle. That does not mean that the versions are supported.

## Left open

2 advisories found in 1 package version: 2 high. This report has no step-by-step plan for PHP. Both are still open. Audit's recommendations are in `remediation.json`.

## Not shown

- Nothing collapsed by the overflow rules.
