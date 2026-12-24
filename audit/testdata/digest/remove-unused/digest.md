# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-12-08T00:00:00Z` · audit `dev` · evaluator `5`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

9 affected copies in 1 project: 5 production, 4 development.
Planned: 6 cleared by 4 rows. Left: 3 in 3 lines. Code change likely: 1 row.
Decision set: rows 5, 6, 7; left-open groups `res:.:shared:zz-shared`. Open their records; every other row is complete here.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 1 | 2 | 2 | 0 | 5 |
| dev | 1 | 1 | 0 | 2 | 4 |

## Run conditions

- Scope `all`.
- Project `.` (npm): tool `npm 12.2.0`, lockfile `package-lock.json` `sha256:abababab`. Candidate evaluation: on. Release age: not captured.
- Advisory sources: none selected.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: complete, 12 files, 7 categories.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: none.
- Other units, not used below: 0 affected package versions; 9 advisories; 0 advisory ID sets; 0 occurrences.

## Support ends within twelve months or is unknown

- Support dates were not recorded in this bundle. That does not mean that the versions are supported.

## Actions in order: `.` (npm, `package.json`)

| # | ID | Subject | Declared | Installed | Scope | Used | Affected C/H/M/L/U | Action | Target | Alone | Clears | Leaves | Open | Runtime | Flags |
| ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 1 | `dep:package.json:zz-gone` | `zz-gone` | `^1.0.0` | `1.0.0` | prod | no | 1/2/1/0/0 | remove-unused | `-` | 2 | 2 | 1 | 7 | `-` |  |
| 2 | `dep:package.json:zz-gone-too` | `zz-gone-too` | `^2.0.0` | `2.0.0` | dev | no | 0/1/0/1/0 | remove-unused | `-` | 1 | 2 | 0 | 5 | `-` |  |
| 3 | `set:.:refresh` | refresh set | `-` | `-` | dev | n/a | 0/0/0/1/0 | refresh-in-range | `-` | 1 | 0 | 0 | 5 | `-` |  |
| 4 | `dep:package.json:zz-kept` | `zz-kept` | `^3.0.0` | `3.0.0` | prod | code | 0/1/1/0/0 | bump | `3.1.0` | 1 | 1 | 1 | 4 | `-` |  |
| 5 | `dep:package.json:zz-held` | `zz-held` | `^1.0.0` | `1.0.0` | dev | ? | 1/0/0/0/0 | major | `2.0.0` | 1 | 1 | 0 | 3 | `-` | `code-change` `usage?` |
| 6 | `dep:package.json:zz-multi` | `zz-multi` | `^1.0.0` | `1.0.0` | prod | code | 0/0/1/0/0 | none | `-` | 0 | 0 | 1 | 3 | `-` |  |
| 7 | `dep:package.json:zz-tool` | `zz-tool` | `^1.0.0` | `1.0.0` | dev | script | 0/0/0/1/0 | none | `-` | 0 | 0 | 1 | 3 | `-` |  |

### Commands and notes

1. `dep:package.json:zz-gone`: `npm uninstall zz-gone`. No reference found in any of 7 categories. If a reference is found: bump to `1.0.5` (`npm install zz-gone@1.0.5`). Leaves 1 (see Left open).
2. `dep:package.json:zz-gone-too`: `npm uninstall zz-gone-too`. No reference found in any of 7 categories. If a reference is found: refresh-in-range.
3. `set:.:refresh`: `npm update zz-tp`.
4. `dep:package.json:zz-kept`: `npm install zz-kept@3.1.0`. Used at `src/a.js:1` and 1 more. Code change unlikely: within the installed line. Leaves 1 (see Left open).
5. `dep:package.json:zz-held`: `npm install --save-dev zz-held@2.0.0`. Usage inconclusive: `mention_only`, `convention_loaded`. Mentioned at `README.md:3`. Code change likely: crosses a breaking boundary (lines `2`); usage inconclusive. Notes: `usage_inconclusive`, `no_within_line_evaluated`.
6. `dep:package.json:zz-multi`: No package-manager command. Used at `src/a.js:2` and 7 more. Leaves 1 (see Left open).
7. `dep:package.json:zz-tool`: No package-manager command. Used at `package.json:5`. Leaves 1 (see Left open). Notes: `referenced_by_tooling_only`.

## Refresh set

- `zz-tp` `1.0.0` to `1.0.1`, 1 location

## Left open

| ID | Left copies | Controllers | Copies | Worst band | Scope | Route |
| --- | --- | --- | ---: | --- | --- | --- |
| `dep:package.json:zz-multi#not_evaluated` | `zz-mc` `1.0.0` | `zz-multi` | 1 | moderate | prod | none `zz-mc` |
| `res:.:shared:zz-shared` | `zz-shared` `1.0.0` | `zz-gone`, `zz-kept` | 1 | moderate | prod | none `zz-shared` |
| `dep:package.json:zz-tool#not_evaluated` | `zz-tc` `1.0.0` | `zz-tool` | 1 | low | dev | none `zz-tc` |

## Not shown

- Nothing collapsed by the overflow rules.
