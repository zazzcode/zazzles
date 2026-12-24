# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-11-29T12:00:00Z` · audit `dev` · evaluator `14`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

3 affected copies in 1 project: 3 production, 0 development.
Planned: 3 cleared by 2 rows. Left: 0 in 0 lines. Code change likely: 0 rows.
Decision set: none.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 0 | 3 | 0 | 0 | 3 |
| dev | 0 | 0 | 0 | 0 | 0 |

## Run conditions

- Scope `all`.
- Project `.` (npm): tool `npm 12.2.0`, lockfile `package-lock.json` `sha256:6dc58e8e`. Candidate evaluation: on. Copies: partial (unresolved_dependency). Release age: declared none; effective 0 minutes (`zazzles-floor`). Runtime: `node` not bound by the project; evaluated on `26.x`; target `26.x` (`newest_maintained`; fallback `24.x`).
- Advisory sources: `OSV` `not_applicable`.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: not assessed.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: `. (npm): npm dependency graph skipped 1 missing or unsupported edges`.
- Other units, not used below: 3 affected package versions; 3 advisories; 3 advisory ID sets; 3 occurrences.

## Support ends within twelve months or is unknown

Information only: it changes no target. All dates: `projects[].support` in `findings.json`.

- `.` (npm): Status on 2026-11-29, from dates read on or after 2026-11-29.
  - The end of the installed, a proposed or the newest version is unknown, which does not mean supported: `zazzles-fixture-direct`, `zazzles-fixture-parent`.
  - 1 other direct dependency: the end is unknown. That does not mean supported.

## Actions in order: `.` (npm, `package.json`)

| # | ID | Subject | Declared | Installed | Scope | Used | Affected C/H/M/L/U | Action | Target | Alone | Clears | Leaves | Open | Runtime | Flags |
| ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 1 | `rt:.:node` | `node` | `-` | `-` | prod | n/a | 0/0/0/0/0 | runtime-prerequisite | `26.x` | 0 | 0 | 0 | 3 | `-` |  |
| 2 | `set:.:refresh` | refresh set | `-` | `-` | prod | n/a | 0/1/0/0/0 | refresh-in-range | `-` | 1 | 1 | 0 | 2 | `-` |  |
| 3 | `dep:package.json:zazzles-fixture-direct` | `zazzles-fixture-direct` | `^1.0.0` | `1.0.0` | prod | n/a | 0/1/0/0/0 | refresh-in-range | `-` | 0 | in #2 | 0 | 2 | `-` |  |
| 4 | `dep:package.json:zazzles-fixture-parent` | `zazzles-fixture-parent` | `1.0.0` | `1.0.0` | prod | n/a | 0/2/0/0/0 | parent-led | `1.0.2` | 2 | 2 | 0 | 0 | `-` |  |

### Commands and notes

1. `rt:.:node`: No package-manager command. Bind the runtime to `26.x` (supported until `2029-04-30`), the target: `newest_maintained`. Fallback `24.x` (supported until `2028-04-30`), only for a recorded reason. No installed package's declared runtime range excludes it.
2. `set:.:refresh`: `npm update zazzles-fixture-direct`.
3. `dep:package.json:zazzles-fixture-direct`: No package-manager command. Its copies are cleared by row 2 (`set:.:refresh`).
4. `dep:package.json:zazzles-fixture-parent`: `npm install --save-exact zazzles-fixture-parent@1.0.2`. Code change unlikely: within the installed line.

## Refresh set

- `zazzles-fixture-direct` `1.0.0` to `1.1.0`, 1 location

## Left open

The plan covers all 3 affected copies that Audit could count. The count is incomplete: some copies could not be checked (`unresolved_dependency`). Nothing has been changed yet. Run Audit again after the work to confirm. The packages' own publishers were not asked.

## Not shown

- Nothing collapsed by the overflow rules.
