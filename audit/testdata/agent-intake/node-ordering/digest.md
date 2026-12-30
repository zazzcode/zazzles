# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-12-12T00:00:00Z` · audit `dev` · evaluator `15`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

1 affected copy in 1 project: 1 production, 0 development.
Planned: 1 cleared by 1 row. Left: 0 in 0 lines. Code change likely: 1 row.
Decision set: rows 2. Open their records; every other row is complete here.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 0 | 1 | 0 | 0 | 1 |
| dev | 0 | 0 | 0 | 0 | 0 |

## Run conditions

- Scope `all`.
- Project `.` (npm): tool `npm 12.2.0`, lockfile `package-lock.json` `sha256:c0097006`. Candidate evaluation: on. Release age: declared none; effective 0 minutes (`zazzles-floor`). Runtime: `node` `18.19.0` (eol), from `.nvmrc`; evaluated on `24.x`; target `24.x` (`enough_support`).
- Runtime support, `.` (npm): Node 18 has had no security fixes since 2025-04-30. The plan has the upgrade to 24.x.
- Advisory sources: `OSV` `not_applicable`.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: complete, 6 files, 7 categories.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: none.
- Other units, not used below: 1 affected package version; 1 advisory; 1 advisory ID set; 1 occurrence.

## Support ends within twelve months or is unknown

Information only: it changes no target. All dates: `projects[].support` in `findings.json`.

- `.` (npm): Status on 2026-12-12, from dates read on or after 2026-11-29.
  - The end of the installed, a proposed or the newest version is unknown, which does not mean supported: `zz-server`.

## Actions in order: `.` (npm, `package.json`)

| # | ID | Subject | Declared | Installed | Scope | Used | Affected C/H/M/L/U | Action | Target | Alone | Clears | Leaves | Open | Runtime | Flags |
| ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 1 | `rt:.:node` | `node` | `-` | `-` | prod | n/a | 0/0/0/0/0 | runtime-prerequisite | `24.x` | 0 | 0 | 0 | 1 | `-` |  |
| 2 | `dep:package.json:zz-server` | `zz-server` | `1.0.0` | `1.0.0` | prod | config | 0/1/0/0/0 | major | `2.0.0` | 1 | 1 | 0 | 0 | `node >=20` | `code-change` `needs:#1` |

### Commands and notes

1. `rt:.:node`: No package-manager command. Bind the runtime to `24.x` (supported until `2028-04-30`), the target: `enough_support`. No installed package's declared runtime range excludes it.
2. `dep:package.json:zz-server`: `npm install --save-exact zz-server@2.0.0`. Used at `all.json:10` and 1 more. Code change likely: crosses a breaking boundary (lines `2`); referenced. Notes: `no_within_line_candidate`.

## Left open

The plan covers the 1 affected copy. Nothing has been changed yet. Run Audit again after the work to confirm. The packages' own publishers were not asked.

## Not shown

- Nothing collapsed by the overflow rules.
