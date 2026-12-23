# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-12-08T00:00:00Z` · audit `dev` · evaluator `5`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

5 affected copies in 1 project: 2 production, 2 development, 1 of unknown scope.
Planned: 3 cleared by 2 rows. Left: 2 in 2 lines. Code change likely: 1 row.
Decision set: rows 3, 4. Open their records; every other row is complete here.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

| Scope | Critical | High | Moderate | Low | Unknown | Total |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| prod | 1 | 1 | 0 | 0 | 0 | 2 |
| dev | 0 | 0 | 1 | 1 | 0 | 2 |
| unknown | 0 | 0 | 0 | 0 | 1 | 1 |

## Run conditions

- Scope `all`.
- Project `.` (npm): tool `npm 12.2.0`, lockfile `package-lock.json` `sha256:abababab`. Candidate evaluation: on. Copies: partial (route_limit). Copies of unknown status: 1. Release age: not captured. Runtime: `node` not bound by the project; targets assume `24.x`.
- Advisory sources: none selected.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: not assessed.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: none.
- Other units, not used below: 0 affected package versions; 5 advisories; 0 advisory ID sets; 0 occurrences.

## Support ends within twelve months or is unknown

- Support dates were not recorded in this bundle. That does not mean that the versions are supported.

## Actions in order: `.` (npm, `package.json`)

| # | ID | Subject | Declared | Installed | Scope | Used | Affected C/H/M/L/U | Action | Target | Alone | Clears | Leaves | Open | Runtime | Flags |
| ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 1 | `rt:.:node` | `node` | `-` | `-` | prod | n/a | 0/0/0/0/0 | runtime-prerequisite | `24.x` | 0 | 0 | 0 | 5 | `-` |  |
| 2 | `set:.:refresh` | refresh set | `-` | `-` | prod | n/a | 1/1/0/0/0 | refresh-in-range | `-` | 2 | 2 | 0 | 3 | `-` |  |
| 3 | `dep:package.json:zz-ctl-b` | `zz-ctl-b` | `^2.0.0` | `2.0.0` | prod | n/a | 0/1/1/1/0 | major | `3.0.0` | 1 | 1 | 1 | 2 | `-` | `code-change` `step` |
| 4 | `dep:package.json:zz-ctl-a` | `zz-ctl-a` | `^1.0.0` | `1.0.0` | prod | n/a | 1/1/0/0/1 | parent-led | `1.2.0` | 2 | 0 | 1 | 2 | `-` |  |

### Commands and notes

1. `rt:.:node`: No package-manager command. Bind the runtime to `24.x` (supported until `2028-04-30`). No installed package's declared runtime range excludes it.
2. `set:.:refresh`: `npm update zz-priv-a zz-shared`.
3. `dep:package.json:zz-ctl-b`: `npm install --save-dev zz-ctl-b@3.0.0`. Code change likely: crosses a breaking boundary (lines `3`); usage not assessed. Leaves 1 (see Left open). Notes: `partial_replace`, `no_within_line_evaluated`.
4. `dep:package.json:zz-ctl-a`: `npm install zz-ctl-a@1.2.0`. Code change unlikely: within the installed line. Leaves 1 (see Left open).

## Refresh set

- `zz-priv-a` `1.0.0` to `1.0.5`, 1 location
- `zz-shared` `1.0.0` to `1.0.3`, 1 location

## Left open

| ID | Left copies | Controllers | Copies | Worst band | Scope | Route |
| --- | --- | --- | ---: | --- | --- | --- |
| `dep:package.json:zz-ctl-b#no_clearing_release` | `zz-left-b` `1.0.0` | `zz-ctl-b` | 1 | low | dev | replace `zz-left-b` |
| `dep:package.json:zz-ctl-a#not_evaluated` | `zz-unknown-scope` `1.0.0` | `zz-ctl-a` | 1 | unknown | unknown | none `zz-unknown-scope` |

## Not shown

- Nothing collapsed by the overflow rules.
