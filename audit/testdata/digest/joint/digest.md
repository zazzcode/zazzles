# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-12-08T00:00:00Z` · audit `dev` · evaluator `5`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

4 affected copies in 1 project: 3 production, 1 development.
Planned: 4 cleared by 3 rows. Left: 0 in 0 lines. Code change likely: 2 rows.
Decision set: rows 1, 2, 3, 4. Open their records; every other row is complete here.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 1 | 1 | 1 | 0 | 3 |
| dev | 0 | 0 | 0 | 1 | 1 |

## Run conditions

- Scope `all`.
- Project `.` (npm): tool `npm 12.2.0`, lockfile `package-lock.json` `sha256:abababab`. Candidate evaluation: on. Release age: not captured.
- Advisory sources: none selected.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: not assessed.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: none.
- Other units, not used below: 0 affected package versions; 4 advisories; 0 advisory ID sets; 0 occurrences.

## Support ends within twelve months or is unknown

- Support dates were not recorded in this bundle. That does not mean that the versions are supported.

## Actions in order: `.` (npm, `package.json`)

| # | ID | Subject | Declared | Installed | Scope | Used | Affected C/H/M/L/U | Action | Target | Alone | Clears | Leaves | Open | Runtime | Flags |
| ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 1 | `dep:package.json:zz-host` | `zz-host` | `^1.0.0` | `1.0.0` | prod | n/a | 1/1/0/0/0 | major | `2.0.0` | 1 | 1 | 0 | 3 | `-` | `code-change` `joint:#2` |
| 2 | `dep:package.json:zz-kit` | `zz-kit` | `^1.0.0` | `1.0.0` | prod | n/a | 1/0/1/0/0 | major | `2.0.0` | 1 | 2 | 0 | 1 | `-` | `code-change` `joint:#1` |
| 3 | `set:.:override` | override set | `-` | `-` | dev | n/a | 0/0/0/1/0 | override | `-` | 1 | 1? | 0 | 0 | `-` | `step` |
| 4 | `dep:package.json:zz-solo` | `zz-solo` | `^1.0.0` | `1.0.0` | dev | n/a | 0/0/0/1/0 | override | `-` | 0 | in #3 | 0 | 0 | `-` |  |

### Commands and notes

1. `dep:package.json:zz-host`: `npm install zz-host@2.0.0`. Code change likely: crosses a breaking boundary (lines `2`); usage not assessed. Notes: `no_within_line_evaluated`, `joint_clears_counted_at_last`.
2. `dep:package.json:zz-kit`: `npm install zz-kit@2.0.0`. Code change likely: crosses a breaking boundary (lines `2`); usage not assessed. Notes: `no_within_line_evaluated`, `joint_clears_counted_here`.
3. `set:.:override`: `npm pkg set 'overrides[zz-sp@1.0.0]=1.0.1'`, then `npm install --package-lock-only`. Check after the install: `npm query '[name="zz-sp"]:not([version="1.0.1"])' --package-lock-only --expect-results=false`. A check lists every copy at a version that Audit does not know to be good. Such a copy can also be a newer one that no advisory names. Remove the entry of a listed copy from the lockfile, run the install again and repeat the check. A copy that is still listed counts as open until the next audit. Clears 1 is not confirmed. The package manager can leave an old copy of `zz-sp` and report success, so the count holds only when the check after the install lists none. Notes: `clears_unconfirmed`.
4. `dep:package.json:zz-solo`: No package-manager command. Its copies are cleared by row 3 (`set:.:override`).

## Override set

- `zz-sp` `1.0.0` to `1.0.1`, 1 location

## Left open

The plan covers all 4 affected copies. Nothing has been changed yet. Run Audit again after the work to confirm. The packages' own publishers were not asked.

## Not shown

- Nothing collapsed by the overflow rules.
