# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2034-01-01T00:00:00Z` · audit `dev` · evaluator `11`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

1 affected copies in 1 project: 1 production, 0 development.
Planned: 0 cleared by 0 rows. Left: 1 in 1 line. Code change likely: 0 rows.
Decision set: rows 1. Open their records; every other row is complete here.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 0 | 1 | 0 | 0 | 1 |
| dev | 0 | 0 | 0 | 0 | 0 |

## Run conditions

- Scope `all`.
- Project `.` (npm): tool `npm 12.2.0`, lockfile `package-lock.json` `sha256:c0097006`. Candidate evaluation: on. Release age: declared none; effective 0 minutes (`zazzles-floor`). Runtime: `node` `18.19.0` (eol).
- Advisory sources: `OSV` `not_applicable`.
- Usage scan: complete, 6 files, 7 categories.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: none.
- Other units, not used below: 1 affected package version; 1 advisory; 1 advisory ID set; 1 occurrence.

## Actions in order: `.` (npm, `package.json`)

| # | ID | Subject | Declared | Installed | Scope | Used | Affected C/H/M/L/U | Action | Target | Alone | Clears | Leaves | Open | Runtime | Flags |
| ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 1 | `dep:package.json:zz-server` | `zz-server` | `1.0.0` | `1.0.0` | prod | config | 0/1/0/0/0 | replace | `-` | 0 | 0 | 1 | 1 | `-` |  |

### Commands and notes

1. `dep:package.json:zz-server`: No package-manager command. Used at `all.json:10` and 1 more. Leaves 1 (see Left open).

## Left open

| ID | Left copies | Controllers | Copies | Worst band | Scope | Route |
| --- | --- | --- | ---: | --- | --- | --- |
| `dep:package.json:zz-server#runtime_incompatible` | `zz-server` `1.0.0` | `zz-server` | 1 | high | prod | none `zz-server` |

## Not shown

- Nothing collapsed by the overflow rules.
