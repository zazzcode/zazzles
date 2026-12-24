# Dependency audit summary

`vuln-nextjs` · generated `2026-11-29T12:00:00Z`

## Verdict

7 affected copies in 1 project: 6 production, 1 development.
Planned: 0 cleared by 0 rows. Left: 7 in 3 lines. Code change likely: 0 rows.
Decision set: rows 1, 2, 3. Open their records; every other row is complete here.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 2 | 4 | 0 | 0 | 6 |
| dev | 0 | 1 | 0 | 0 | 1 |

## Run conditions

- Scope `all`.
- Project `.` (pnpm): tool `pnpm 11.25.0`, lockfile `pnpm-lock.yaml` `sha256:bbff30fb`. Candidate evaluation: off. Release age: declared 1440 minutes (`pnpm-11-default`); effective: not applied (candidate evaluation off). Runtime: `node` lifecycle `supported` (worst of 1 row), suggested `26` (`newest_maintained`), fallback `24` until `2028-04-30`; no runtime baseline.
- Advisory sources: `osv` not fetched, `nvd` not fetched, `kev` not fetched, `epss` not fetched.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: complete, 5 files, 7 categories.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: none.
- Other units, not used below: 7 affected package versions; 63 advisories; 71 advisory ID sets; 99 occurrences.

## Workspace members of `.` (pnpm)

| Member | Prod C/H/M/L/U | Dev C/H/M/L/U | Exclusive |
| --- | --- | --- | ---: |
| `.` | 1/2/0/0/0 | 0/1/0/0/0 | 4 |
| `targets/react2shell` | 1/2/0/0/0 | 0/0/0/0/0 | 3 |

Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.

## Actions in order: `.` (pnpm, `package.json`)

| # | ID | Subject | Declared | Installed | Scope | Used | Affected C/H/M/L/U | Action | Target | Alone | Clears | Leaves | Open | Runtime | Flags |
| ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 1 | `dep:package.json:next` | `next` | `13.4.19` | `13.4.19` | prod | script | 1/2/0/0/0 | none | `-` | 0 | 0 | 3 | 7 | `-` |  |
| 2 | `dep:targets/react2shell/package.json:next` | `next` | `15.0.4` | `15.0.4` | prod | script | 1/2/0/0/0 | none | `-` | 0 | 0 | 3 | 7 | `-` |  |
| 3 | `dep:package.json:eslint-config-next` | `eslint-config-next` | `13.4.19` | `13.4.19` | dev | ? | 0/1/0/0/0 | none | `-` | 0 | 0 | 1 | 7 | `-` | `usage?` |

## Left open

| ID | Left copies | Controllers | Copies | Worst band | Scope | Route |
| --- | --- | --- | ---: | --- | --- | --- |
| `dep:package.json:next#not_evaluated` | `next` `13.4.19`, `postcss` `8.4.14`, `zod` `3.21.4` | `next` | 3 | critical | prod | none `next` |
| `dep:targets/react2shell/package.json:next#not_evaluated` | `next` `15.0.4`, `postcss` `8.4.31`, `sharp` `0.33.5` | `next` | 3 | critical | prod | none `next` |
| `dep:package.json:eslint-config-next#not_evaluated` | `minimatch` `9.0.3` | `eslint-config-next` | 1 | high | dev | none `minimatch` |

## Run evidence

- Affected copies by scope: all 7 (1/1 projects) · prod 6 (1/1 projects) · dev 1 (1/1 projects) · unknown 0 (1/1 projects).
- Excluded member locks: none.
- Sources not final: 8: `.` epss, all pass: `missing_input` (`skipped_offline`); `.` kev, all pass: `missing_input` (`skipped_offline`); `.` nvd, all pass: `missing_input` (`skipped_offline`); and 5 more.
- Open disagreements: 0.
- Inconsistent lock edges: 0.
- Evidence complete: no, 6 limits.
- Full evidence: `report.html` (Run evidence) and `audit query evidence --bundle <this folder>`.

## Support dates

Until when each version line gets security fixes. This is information: it changes no recommended version. The source page of each date is in `findings.json`.

- `.` (pnpm): Status on 2026-11-29, from dates read on or after 2026-11-29.
  - `next` `13.4.19`: warning, security fixes ended on 2024-12-21. Fix target `15.5.29`: warning, security fixes end on 2027-01-31, within twelve months. Newest release: not known.
  - `next` `15.0.4`: warning, security fixes end on 2027-01-31, within twelve months. Fix target `15.5.29`: warning, security fixes end on 2027-01-31, within twelve months. Newest release: not known.
  - 13 other direct dependencies: the end is unknown. That does not mean supported.

## Runtime lifecycle

- Runtime status: `node` `supported` (1 `supported` of 1 row).
- Lifecycle assessed `2026-11-29T12:00:00Z`, `fresh`, on schedule `runtime-schedules-harness` `sha256:37d8fbb8`, 0 days old.
- Not available: recommendations not requested; package freshness not requested.
- Full lifecycle: `report.html` (Runtime lifecycle) and `audit query runtime --bundle <this folder>`.

Detail: `digest.md` (commands and notes), `report.html` (evidence) and `audit query <subcommand> --bundle <this folder>`. Omitted to fit 60,000 bytes: none.
