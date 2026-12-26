# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-11-29T12:00:00Z` · audit `dev` · evaluator `none`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

No known advisories found. Not checked: what `osv-scanner.toml` tells OSV-Scanner to ignore, in each of `shop` (maven) and `shop/b` (maven). The packages' own publishers were not asked.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

## Run conditions

- Scope `all`. Target revision `90b932c7`.
- Project `shop` (maven): tool `osv-scanner 2.7.1`; copies not computed (no companion).
- Project `shop/b` (maven): tool `osv-scanner 2.7.1`; copies not computed (no companion).
- Advisory sources: `osv` not fetched, `nvd` not fetched, `kev` not fetched, `epss` not fetched.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: not assessed.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: `repository discovery skipped 1 build, cache, metadata or output directories`; `shop (maven): 1 module that only a profile lists has no file and was not read`; `shop (maven): osv-scanner.toml beside pom.xml can suppress advisories`; `shop/b (maven): osv-scanner.toml beside pom.xml can suppress advisories`.
- Other units, not used below: 0 affected package versions; 0 advisories; 0 advisory ID sets; 0 occurrences.

## Support ends within twelve months or is unknown

Information only: it changes no target. All dates: `projects[].support` in `findings.json`.

- `shop` (maven): Status on 2026-11-29, from dates read on or after 2026-11-29.
  - The installed versions could not be read from a lockfile or requirements file, so the dates are unknown.
- `shop/b` (maven): Status on 2026-11-29, from dates read on or after 2026-11-29.
  - The installed versions could not be read from a lockfile or requirements file, so the dates are unknown.

## Left open

No known advisories found. Not checked: what `osv-scanner.toml` tells OSV-Scanner to ignore, in each of `shop` (maven) and `shop/b` (maven). The packages' own publishers were not asked.

## Not shown

- Nothing collapsed by the overflow rules.
