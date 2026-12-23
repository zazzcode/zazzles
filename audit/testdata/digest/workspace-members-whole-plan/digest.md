# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-12-08T00:00:00Z` · audit `dev` · evaluator `5`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

4 affected copies in 1 project: 3 production, 1 development.
Planned: 3 cleared by 2 rows. Left: 1 in 1 line. Code change likely: 2 rows.
Decision set: rows 2, 3, 4. Open their records; every other row is complete here.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 1 | 1 | 1 | 0 | 3 |
| dev | 0 | 0 | 0 | 1 | 1 |

## Run conditions

- Scope `all`.
- Project `.` (npm): tool `npm 12.2.0`, lockfile `package-lock.json` `sha256:abababab`. Candidate evaluation: on. Release age: not captured. Runtime: `node` `20.0.0` (supported); targets assume `24.x`.
- Advisory sources: none selected.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: not assessed.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: none.
- Other units, not used below: 0 affected package versions; 4 advisories; 0 advisory ID sets; 0 occurrences.

## Workspace members of `.` (npm)

| Member | Prod C/H/M/L/U | Dev C/H/M/L/U | Exclusive |
| --- | --- | --- | ---: |
| `.` | 0/0/0/0/0 | 0/0/0/0/0 | 0 |
| `apps/a` | 1/0/1/0/0 | 0/0/0/1/0 | 2 |
| `apps/b` | 1/1/0/0/0 | 0/0/0/0/0 | 1 |

## Support ends within twelve months or is unknown

- Support dates were not recorded in this bundle. That does not mean that the versions are supported.

## Actions in order: `.` (npm, `package.json`)

| # | ID | Subject | Declared | Installed | Scope | Used | Affected C/H/M/L/U | Action | Target | Alone | Clears | Leaves | Open | Runtime | Flags |
| ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 1 | `rt:.:node` | `node` | `-` | `-` | prod | n/a | 0/0/0/0/0 | runtime-prerequisite | `24.x` | 0 | 0 | 0 | 4 | `-` |  |
| 2 | `dep:apps/b/package.json:zz-host` | `zz-host` | `^1.0.0` | `1.0.0` | prod | n/a | 1/1/0/0/0 | major | `2.0.0` | 1 | 1 | 0 | 3 | `node >=24` | `code-change` `joint:#3` `needs:#1` |
| 3 | `dep:apps/a/package.json:zz-kit` | `zz-kit` | `^1.0.0` | `1.0.0` | prod | n/a | 1/0/1/0/0 | major | `2.0.0` | 1 | 2 | 0 | 1 | `-` | `code-change` `joint:#2` |
| 4 | `dep:apps/a/package.json:zz-solo` | `zz-solo` | `^1.0.0` | `1.0.0` | dev | n/a | 0/0/0/1/0 | replace | `-` | 0 | 0 | 1 | 1 | `-` |  |

### Commands and notes

1. `rt:.:node`: No package-manager command. Bind the runtime to `24.x` (supported until `2028-04-30`). No installed package's declared runtime range excludes it.
2. `dep:apps/b/package.json:zz-host`: No command (`template_unverified`). Code change likely: crosses a breaking boundary (lines `2`); usage not assessed. Notes: `no_within_line_evaluated`, `joint_clears_counted_at_last`.
3. `dep:apps/a/package.json:zz-kit`: No command (`template_unverified`). Code change likely: crosses a breaking boundary (lines `2`); usage not assessed. Notes: `no_within_line_evaluated`, `joint_clears_counted_here`.
4. `dep:apps/a/package.json:zz-solo`: No package-manager command. Leaves 1 (see Left open).

## Left open

| ID | Left copies | Controllers | Copies | Worst band | Scope | Route |
| --- | --- | --- | ---: | --- | --- | --- |
| `dep:apps/a/package.json:zz-solo#range_excludes` | `zz-sp` `1.0.0` | `zz-solo` | 1 | low | dev | none `zz-sp` |

## Not shown

- Nothing collapsed by the overflow rules.
