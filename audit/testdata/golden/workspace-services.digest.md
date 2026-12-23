# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-11-29T12:00:00Z` · audit `dev` · evaluator `none`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

3 affected copies in 1 project: 2 production, 1 development.
Planned: 0 cleared by 0 rows. Left: 3 in 3 lines. Code change likely: 0 rows.
Decision set: rows 1, 2, 3, 4, 5, 6; left-open groups `res:.:shared:zz-private`, `res:.:shared:zz-shared`. Open their records; every other row is complete here.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 0 | 1 | 1 | 0 | 2 |
| dev | 0 | 0 | 0 | 1 | 1 |

## Run conditions

- Scope `all`.
- Project `.` (pnpm): tool `pnpm 11.25.0`, lockfile `pnpm-lock.yaml` `sha256:1f31f197`. Candidate evaluation: off. Release age: declared 1440 minutes (`pnpm-11-default`); effective: not applied (candidate evaluation off).
- Advisory sources: `osv` not fetched, `nvd` not fetched, `kev` not fetched, `epss` not fetched.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: complete, 7 files, 7 categories.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: `. (pnpm): package manager's own packages: 1 advisories, not attributed to the project`; `. (pnpm): package-manager lockfile document present; its packages are not audited`.
- Other units, not used below: 3 affected package versions; 3 advisories; 3 advisory ID sets; 3 occurrences.

## Workspace members of `.` (pnpm)

| Member | Prod C/H/M/L/U | Dev C/H/M/L/U | Exclusive |
| --- | --- | --- | ---: |
| `.` | 0/1/0/0/0 | 0/0/0/0/0 | 0 |
| `apps/a` | 0/1/0/0/0 | 0/0/1/0/0 | 1 |
| `apps/b` | 0/0/1/0/0 | 0/0/0/0/0 | 0 |
| `libs/common` | 0/0/1/0/0 | 0/0/0/1/0 | 1 |

## Support ends within twelve months or is unknown

Information only: it changes no target. All dates: `projects[].support` in `findings.json`.

- `.` (pnpm): Status on 2026-11-29, from dates read on or after 2026-11-29.
  - The end of the installed, a proposed or the newest version is unknown, which does not mean supported: `zz-dev`, `zz-private`, `zz-shared`.
  - 1 other direct dependency: the end is unknown. That does not mean supported.

## Actions in order: `.` (pnpm, `package.json`)

| # | ID | Subject | Declared | Installed | Scope | Used | Affected C/H/M/L/U | Action | Target | Alone | Clears | Leaves | Open | Runtime | Flags |
| ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 1 | `dep:apps/a/package.json:zz-private` | `zz-private` | `1.0.0` | `1.0.0` | prod | ? | 0/1/0/0/0 | none | `-` | 0 | 0 | 1 | 3 | `-` | `usage?` |
| 2 | `dep:package.json:zz-private` | `zz-private` | `1.0.0` | `1.0.0` | prod | ? | 0/1/0/0/0 | none | `-` | 0 | 0 | 1 | 3 | `-` | `usage?` |
| 3 | `dep:apps/a/package.json:common` | `common` | `workspace:*` | `-` | prod | ? | 0/0/1/0/0 | none | `-` | 0 | 0 | 1 | 3 | `-` | `usage?` |
| 4 | `dep:apps/b/package.json:common` | `common` | `workspace:*` | `-` | prod | ? | 0/0/1/0/0 | none | `-` | 0 | 0 | 1 | 3 | `-` | `usage?` |
| 5 | `dep:libs/common/package.json:zz-shared` | `zz-shared` | `1.0.0` | `1.0.0` | prod | ? | 0/0/1/0/0 | none | `-` | 0 | 0 | 1 | 3 | `-` | `usage?` |
| 6 | `dep:libs/common/package.json:zz-dev` | `zz-dev` | `1.0.0` | `1.0.0` | dev | ? | 0/0/0/1/0 | none | `-` | 0 | 0 | 1 | 3 | `-` | `usage?` |

### Commands and notes

1. `dep:apps/a/package.json:zz-private`: No package-manager command. Usage inconclusive: `mention_only`, `workspace_sibling`. Mentioned at `all.json:5`, `all.json:7`, `all.json:14`. Leaves 1 (see Left open). Notes: `usage_inconclusive`.
2. `dep:package.json:zz-private`: No package-manager command. Usage inconclusive: `mention_only`, `workspace_sibling`. Mentioned at `all.json:5`, `all.json:7`, `all.json:14`. Leaves 1 (see Left open). Notes: `usage_inconclusive`.
3. `dep:apps/a/package.json:common`: No package-manager command. Usage inconclusive: `bin_unknown`, `workspace_sibling`. Leaves 1 (see Left open). Notes: `usage_inconclusive`.
4. `dep:apps/b/package.json:common`: No package-manager command. Usage inconclusive: `bin_unknown`, `workspace_sibling`. Leaves 1 (see Left open). Notes: `usage_inconclusive`.
5. `dep:libs/common/package.json:zz-shared`: No package-manager command. Usage inconclusive: `mention_only`. Mentioned at `all.json:22`, `all.json:24`, `all.json:31`. Leaves 1 (see Left open). Notes: `usage_inconclusive`.
6. `dep:libs/common/package.json:zz-dev`: No package-manager command. Usage inconclusive: `mention_only`. Mentioned at `all.json:38`, `all.json:40`, `all.json:47`. Leaves 1 (see Left open). Notes: `usage_inconclusive`.

## Left open

| ID | Left copies | Controllers | Copies | Worst band | Scope | Route |
| --- | --- | --- | ---: | --- | --- | --- |
| `res:.:shared:zz-private` | `zz-private` `1.0.0` | `zz-private`, `zz-private` | 1 | high | prod | none `zz-private` |
| `res:.:shared:zz-shared` | `zz-shared` `1.0.0` | `common`, `common`, `zz-shared` | 1 | moderate | prod | none `zz-shared` |
| `dep:libs/common/package.json:zz-dev#not_evaluated` | `zz-dev` `1.0.0` | `zz-dev` | 1 | low | dev | none `zz-dev` |

## Not shown

- Nothing collapsed by the overflow rules.
