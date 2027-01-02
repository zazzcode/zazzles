# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2027-01-02T04:08:12.718052Z` · audit `dev` (`255e5e5`) · evaluator `16`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it, except where the text counts advisories and package versions.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

2 advisories found in 1 package version: 2 high. Both are still open. `remediation-plan.html` says what the plan leaves open. The advisories are in `findings.json`.

What to do, and in which order: `remediation-plan.html`. For a program: `audit query plan --bundle <this folder>`.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

## Run conditions

- Scope `all`. Target revision `a1978a2f`.
- Project `vulnerabilities/api` (php): tool `composer 2.11.3`, lockfile `vulnerabilities/api/composer.lock` `sha256:589993ae`; copies not computed (unsupported: ecosystem). Runtime: `php` not bound by the project; evaluated on `8.4.x`. Line with enough support: `8.4.x` (until 2028-12-31). Whether an upgrade is needed is not known, so none is planned.
- Advisory sources: `FIRST EPSS` `fetched`, `CISA KEV` `fetched`, `NVD` `fetched`, `OSV` `fetched, unavailable (not_found)`.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: not assessed.
- Vendored contents: inspected, 0 archives (`--inspect-artifacts`).
- Limits: `repository discovery skipped 1 build, cache, metadata or output directories`.
- Other units: 1 affected package version; 2 advisories; 2 advisory ID sets; 2 occurrences.

## Support ends within twelve months or is unknown

- Support dates were not recorded in this bundle. That does not mean that the versions are supported.

## Left open

2 advisories found in 1 package version: 2 high. Both are still open. `remediation-plan.html` says what the plan leaves open. The advisories are in `findings.json`.

## Not shown

- Nothing collapsed by the overflow rules.
