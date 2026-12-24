# Dependency audit summary

`monorepo` · generated `2026-11-29T12:00:00Z`

## Verdict

Not audited: `services/ml` (python): `requirements.txt: requirements not pinned; use pip-compile or uv pip compile (requirements.txt line 1)`; `tools/gen` (go): `unsupported ecosystem: go`. This is not a clean result.

4 affected copies in computed projects (3 production, 1 development); `services/ml` not computed (unsupported: ecosystem); `tools/gen` not computed (unsupported: ecosystem).
Planned: 0 cleared by 0 rows. Left: 4 in 4 lines. Code change likely: 0 rows.
Decision set: rows `clients/web` 1; `services/api` 1, 2, 3. Open their records; every other row is complete here.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 1 | 1 | 1 | 0 | 3 |
| dev | 0 | 1 | 0 | 0 | 1 |

## Run conditions

- Scope `all`.
- Project `clients/web` (pnpm): tool `pnpm 11.25.0`, lockfile `clients/web/pnpm-lock.yaml` `sha256:55d6a65b`. Candidate evaluation: off. Release age: declared 1440 minutes (`pnpm-11-default`); effective: not applied (candidate evaluation off).
- Project `services/api` (npm): tool `npm 12.2.0`, lockfile `services/api/package-lock.json` `sha256:3c370179`. Candidate evaluation: off. Release age: declared none; effective: not applied (candidate evaluation off).
- Project `services/ml` (python): tool `pip-audit`; copies not computed (unsupported: ecosystem).
- Project `tools/gen` (go): tool ``; copies not computed (unsupported: ecosystem).
- Advisory sources: `osv` not fetched, `nvd` not fetched, `kev` not fetched, `epss` not fetched.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: `clients/web` complete, 4 files, 7 categories; `services/api` complete, 3 files, 7 categories.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: `repository discovery skipped 2 build, cache, metadata or output directories`; `services/ml (python): only listed packages were audited; transitive dependencies not listed are outside coverage`; `services/ml (python): directness is unknown from flattened requirements pins`; `services/ml (python): 1 requirements line not audited: requirements.txt line 1 (requests, no exact version)`.
- Other units, not used below: 4 affected package versions; 4 advisories; 4 advisory ID sets; 5 occurrences. Not every project was audited.

Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.

## Actions in order: `clients/web` (pnpm, `clients/web/package.json`)

| # | ID | Subject | Declared | Installed | Scope | Used | Affected C/H/M/L/U | Action | Target | Alone | Clears | Leaves | Open | Runtime | Flags |
| ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 1 | `dep:clients/web/package.json:semver` | `semver` | `7.3.7` | `7.3.7` | prod | ? | 0/1/0/0/0 | none | `-` | 0 | 0 | 1 | 1 | `-` | `usage?` |

## Actions in order: `services/api` (npm, `services/api/package.json`)

| # | ID | Subject | Declared | Installed | Scope | Used | Affected C/H/M/L/U | Action | Target | Alone | Clears | Leaves | Open | Runtime | Flags |
| ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 1 | `dep:services/api/package.json:mkdirp` | `mkdirp` | `0.5.1` | `0.5.1` | prod | config | 1/0/0/0/0 | none | `-` | 0 | 0 | 1 | 3 | `-` |  |
| 2 | `dep:services/api/package.json:semver` | `semver` | `7.3.7` | `7.3.7` | dev | config | 0/1/0/0/0 | none | `-` | 0 | 0 | 1 | 3 | `-` |  |
| 3 | `dep:services/api/package.json:yargs` | `yargs` | `4.8.1` | `4.8.1` | prod | config | 0/0/1/0/0 | none | `-` | 0 | 0 | 1 | 3 | `-` |  |

## Left open

Not audited: `services/ml` (python): `requirements.txt: requirements not pinned; use pip-compile or uv pip compile (requirements.txt line 1)`; `tools/gen` (go): `unsupported ecosystem: go`. This is not a clean result.

| ID | Left copies | Controllers | Copies | Worst band | Scope | Route |
| --- | --- | --- | ---: | --- | --- | --- |
| `dep:services/api/package.json:mkdirp#not_evaluated` | `minimist` `0.0.8` | `mkdirp` | 1 | critical | prod | none `minimist` |
| `dep:clients/web/package.json:semver#not_evaluated` | `semver` `7.3.7` | `semver` | 1 | high | prod | none `semver` |
| `dep:services/api/package.json:yargs#not_evaluated` | `yargs-parser` `2.4.1` | `yargs` | 1 | moderate | prod | none `yargs-parser` |
| `dep:services/api/package.json:semver#not_evaluated` | `semver` `7.3.7` | `semver` | 1 | high | dev | none `semver` |

## Coverage

- `services/ml` (python): failed, `requirements.txt: requirements not pinned; use pip-compile or uv pip compile (requirements.txt line 1)`.
- `tools/gen` (go): unsupported, `unsupported ecosystem: go`.

## Run evidence

- Affected copies by scope: all null `detector_not_complete` (2/4 projects) · prod null `detector_not_complete` (2/4 projects) · dev null `detector_not_complete` (2/4 projects) · unknown null `detector_not_complete` (2/4 projects).
- Excluded member locks: none.
- Sources not final: 36: `clients/web` epss, all pass: `missing_input` (`skipped_offline`); `clients/web` kev, all pass: `missing_input` (`skipped_offline`); `clients/web` nvd, all pass: `missing_input` (`skipped_offline`); and 33 more.
- Open disagreements: 0.
- Inconsistent lock edges: 0.
- Evidence complete: no, 6 limits.
- Full evidence: `report.html` (Run evidence) and `audit query evidence --bundle <this folder>`.

## Support dates

Until when each version line gets security fixes. This is information: it changes no recommended version. The source page of each date is in `findings.json`.

- `clients/web` (pnpm): Status on 2026-11-29, from dates read on or after 2026-11-29.
  - `semver` `7.3.7`: end unknown (no source has a date for this package). Fix target `7.5.2`: end unknown (no source has a date for this package). Newest release: not known.
- `services/api` (npm): Status on 2026-11-29, from dates read on or after 2026-11-29.
  - `mkdirp` `0.5.1`: end unknown (no source has a date for this package). Fix target `0.5.6`: end unknown (no source has a date for this package). Newest release: not known.
  - `semver` `7.3.7`: end unknown (no source has a date for this package). Fix target `7.8.6`: end unknown (no source has a date for this package). Newest release: not known.
  - `yargs` `4.8.1`: end unknown (no source has a date for this package). Fix target `18.2.0`: end unknown (no source has a date for this package). Newest release: not known.
- `services/ml` (python): Status on 2026-11-29, from dates read on or after 2026-11-29.
  - The installed versions could not be read from a lockfile or requirements file, so the dates are unknown. 1 requirements line was not audited. The end of any package that it installs is unknown. That does not mean supported.
- `tools/gen` (go): Status on 2026-11-29, from dates read on or after 2026-11-29.
  - The installed versions could not be read from a lockfile or requirements file, so the dates are unknown.

## Runtime lifecycle

- Runtime status: `node` `unknown` (2 `unknown` of 2 rows); `python` `unknown` (1 `unknown` of 1 row).
- Lifecycle assessed `2026-11-29T12:00:00Z`, `fresh`, on schedule `runtime-schedules-harness` `sha256:37d8fbb8`, 0 days old.
- Not available: recommendations not requested; package freshness not requested.
- Full lifecycle: `report.html` (Runtime lifecycle) and `audit query runtime --bundle <this folder>`.

Rows needing attention (`eol`, `ending` or `unknown`): 3 of 3 rows.

- `clients/web` `node` `project`: `unknown` (`no_declaration`); end not listed; no suggested line; not evaluated; missing `deployment_unobserved`.
- `services/api` `node` `project`: `unknown` (`no_declaration`); end not listed; no suggested line; not evaluated; missing `deployment_unobserved`.
- `services/ml` `python` `project`: `unknown` (`no_declaration`); end not listed; no suggested line; not evaluated; missing `deployment_unobserved`.

Detail: `digest.md` (commands and notes), `report.html` (evidence) and `audit query <subcommand> --bundle <this folder>`. Omitted to fit 60,000 bytes: none.
