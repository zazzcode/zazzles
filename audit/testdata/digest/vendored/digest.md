# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-12-08T00:00:00Z` · audit `dev` · evaluator `5`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

12 affected copies in 1 project: 8 production, 4 development.
Planned: 5 cleared by 5 rows. Left: 7 in 6 lines. Code change likely: 0 rows.
Decision set: rows 5, 6, 7, 8, 9, 10; left-open groups `res:.:vendored:zz-arc`, `res:.:vendored:zz-bind`, `res:.:vendored:zz-cov`, `res:.:vendored:zz-own`, `res:.:vendored:zz-pm`. Open their records; every other row is complete here.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 1 | 3 | 3 | 1 | 8 |
| dev | 1 | 3 | 0 | 0 | 4 |

## Run conditions

- Scope `all`.
- Project `.` (npm): tool `npm 12.2.0`, lockfile `package-lock.json` `sha256:abababab`. Candidate evaluation: on. Release age: not captured.
- Advisory sources: none selected.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: complete, 9 files, 7 categories.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: none.
- Other units, not used below: 0 affected package versions; 12 advisories; 0 advisory ID sets; 0 occurrences.

## Support ends within twelve months or is unknown

- Support dates were not recorded in this bundle. That does not mean that the versions are supported.

## Actions in order: `.` (npm, `package.json`)

| # | ID | Subject | Declared | Installed | Scope | Used | Affected C/H/M/L/U | Action | Target | Alone | Clears | Leaves | Open | Runtime | Flags |
| ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 1 | `dep:package.json:zz-old` | `zz-old` | `^1.0.0` | `1.0.0` | dev | no | 0/1/0/0/0 | remove-unused | `-` | 1 | 1 | 0 | 11 | `-` |  |
| 2 | `dep:package.json:zz-lib` | `zz-lib` | `^1.0.0` | `1.0.0` | prod | config | 0/1/1/0/0 | bump | `1.0.1` | 1 | 1 | 1 | 10 | `-` |  |
| 3 | `dep:package.json:zz-q` | `zz-q` | `^1.0.0` | `1.0.0` | prod | config | 0/1/0/0/0 | bump | `1.0.1` | 1 | 1 | 0 | 9 | `-` |  |
| 4 | `dep:package.json:zz-tool` | `zz-tool` | `^2.0.0` | `2.0.0` | prod | config | 0/0/1/1/0 | bump | `2.1.0` | 1 | 1 | 1 | 8 | `-` |  |
| 5 | `set:.:override` | override set | `-` | `-` | dev | n/a | 0/1/0/0/0 | override | `-` | 1 | 1? | 0 | 7 | `-` | `step` |
| 6 | `dep:package.json:zz-plugin` | `zz-plugin` | `^0.3.0` | `0.3.1` | dev | config | 1/2/0/0/0 | override | `-` | 0 | in #5 | 2 | 7 | `-` |  |
| 7 | `dep:package.json:zz-runner` | `zz-runner` | `^1.0.0` | `1.0.0` | prod | config | 1/0/0/0/0 | replace | `-` | 0 | 0 | 1 | 7 | `-` |  |
| 8 | `dep:package.json:zz-p` | `zz-p` | `^1.0.0` | `1.0.0` | prod | config | 0/2/0/0/0 | replace | `-` | 0 | 0 | 1 | 7 | `-` |  |
| 9 | `dep:package.json:zz-keep` | `zz-keep` | `^2.0.0` | `2.0.0` | prod | config | 0/0/1/0/0 | none | `-` | 0 | 0 | 1 | 7 | `-` |  |
| 10 | `dep:package.json:zz-watch` | `zz-watch` | `^1.19.1` | `1.19.1` | prod | ? | 0/0/1/0/0 | none | `-` | 0 | 0 | 1 | 7 | `-` | `usage?` |

### Commands and notes

1. `dep:package.json:zz-old`: `npm uninstall zz-old`. No reference found in any of 7 categories. If a reference is found: replace.
2. `dep:package.json:zz-lib`: `npm install zz-lib@1.0.1`. Used at `Gruntfile.js:111`. Code change unlikely: within the installed line. Leaves 1 (see Left open). Notes: `partial_replace`, `vendored_owner_kept`.
3. `dep:package.json:zz-q`: `npm install zz-q@1.0.1`. Used at `Gruntfile.js:111`. Code change unlikely: within the installed line.
4. `dep:package.json:zz-tool`: `npm install zz-tool@2.1.0`. Used at `Gruntfile.js:111`. Code change unlikely: within the installed line. Leaves 1 (see Left open).
5. `set:.:override`: `npm pkg set 'overrides[zz-pm@3.10.10]=6.14.18'`, then `npm install --package-lock-only`. Check after the install: `npm query '[name="zz-pm"]:not([version="6.14.18"])' --package-lock-only --expect-results=false`. A check lists every copy at a version that Audit does not know to be good. Such a copy can also be a newer one that no advisory names. Remove the entry of a listed copy from the lockfile, run the install again and repeat the check. A copy that is still listed counts as open until the next audit. Clears 1 is not confirmed. The package manager can leave an old copy of `zz-pm` and report success, so the count holds only when the check after the install lists none. Notes: `clears_unconfirmed`.
6. `dep:package.json:zz-plugin`: No package-manager command. Used at `Gruntfile.js:111`. Its copies not left open are cleared by row 5 (`set:.:override`). Leaves 2 (see Left open). Notes: `partial_replace`.
7. `dep:package.json:zz-runner`: No package-manager command. Used at `Gruntfile.js:111`. Leaves 1 (see Left open). Notes: `vendored_owner_no_later_release`.
8. `dep:package.json:zz-p`: No package-manager command. Used at `Gruntfile.js:111`. Leaves 1 (see Left open). Notes: `vendored_owner_no_later_release`.
9. `dep:package.json:zz-keep`: No package-manager command. Used at `Gruntfile.js:111`. Leaves 1 (see Left open). Notes: `vendored_owner_kept`.
10. `dep:package.json:zz-watch`: No package-manager command. Usage inconclusive: `mention_only`. Mentioned at `README.md:1`. Leaves 1 (see Left open). Notes: `usage_inconclusive`.

## Override set

- `zz-pm` `3.10.10` to `6.14.18`, 1 location

## Left open

| ID | Left copies | Controllers | Copies | Worst band | Scope | Route |
| --- | --- | --- | ---: | --- | --- | --- |
| `res:.:vendored:zz-cov` | 1 copy vendored in `zz-cov` `7.1.0` | `zz-runner` | 1 | critical | prod | replace `zz-runner` |
| `res:.:vendored:zz-own` | 1 copy vendored in `zz-own` `2.0.0` | `zz-p` | 1 | high | prod | replace `zz-p` |
| `res:.:vendored:zz-arc` | 1 copy vendored in `zz-arc` `1.0.0` | `zz-lib` | 1 | moderate | prod | replace `zz-lib` |
| `res:.:vendored:zz-bind` | 1 copy vendored in `zz-bind` `1.2.9` | `zz-keep`, `zz-watch` | 1 | moderate | prod | replace `zz-keep` |
| `res:.:vendored:zz-up` | 1 copy vendored in `zz-up` `2.0.0` | `zz-tool` | 1 | low | prod | major `zz-tool` |
| `res:.:vendored:zz-pm` | 2 copies vendored in `zz-pm` `3.10.10` | `zz-plugin` | 2 | critical | dev | override `zz-pm` |

## Not shown

- Nothing collapsed by the overflow rules.
