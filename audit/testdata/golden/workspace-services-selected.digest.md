# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-11-29T12:00:00Z` · audit `dev` · evaluator `none`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

Selection for `.` (pnpm): **2 affected copies** (1 production, 1 development). Whole project: **3 affected copies** (2 production, 1 development), 1 outside selection.
2 affected copies in 1 project: 1 production, 1 development.
Planned: 0 cleared by 0 rows. Left: 2 in 2 lines. Code change likely: 0 rows.
Decision set: left-open groups `res:.:shared:zz-private`, `res:.:shared:zz-shared`. Open their records; every other row is complete here.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 0 | 1 | 0 | 0 | 1 |
| dev | 0 | 0 | 1 | 0 | 1 |

## Run conditions

- Scope `all`.
- Project `.` (pnpm): tool `pnpm 11.25.0`, lockfile `pnpm-lock.yaml` `sha256:1f31f197`. Candidate evaluation: off. Release age: declared 1440 minutes (`pnpm-11-default`); effective: not applied (candidate evaluation off). Selection: `apps/a`. Closure: `apps/a`, `libs/common`.
- Advisory sources: `osv` not fetched, `nvd` not fetched, `kev` not fetched, `epss` not fetched.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: complete, 7 files, 7 categories.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: `. (pnpm): package manager's own packages: 1 advisories, not attributed to the project`; `. (pnpm): package-manager lockfile document present; its packages are not audited`.
- Other units, not used below: 3 affected package versions; 3 advisories; 3 advisory ID sets; 3 occurrences.

## Selected copies of `.` (pnpm)

| Copy | Package | Scope | Reach | Other members |
| --- | --- | --- | --- | --- |
| `c-1e8ed4f0d5` | `zz-private 1.0.0` | prod | exclusive | `.` |
| `c-a19ebc142a` | `zz-shared 1.0.0` | dev | shared | `apps/b`, `libs/common` |

## Support ends within twelve months or is unknown

Information only: it changes no target. All dates: `projects[].support` in `findings.json`.

- `.` (pnpm): Status on 2026-11-29, from dates read on or after 2026-11-29.
  - The end of the installed, a proposed or the newest version is unknown, which does not mean supported: `zz-dev`, `zz-private`, `zz-shared`.
  - 1 other direct dependency: the end is unknown. That does not mean supported.

## Actions in order: `.` (pnpm, `package.json`)

| # | ID | Subject | Declared | Installed | Scope | Used | Affected C/H/M/L/U | Action | Target | Alone | Clears | Leaves | Open | Runtime | Flags |
| ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- | --- |

### Commands and notes


## Left open

| ID | Left copies | Controllers | Copies | Worst band | Scope | Route |
| --- | --- | --- | ---: | --- | --- | --- |
| `res:.:shared:zz-private` | `zz-private` `1.0.0` | `zz-private`, `zz-private` | 1 | high | prod | none `zz-private` |
| `res:.:shared:zz-shared` | `zz-shared` `1.0.0` | `common`, `common`, `zz-shared` | 1 | moderate | dev | none `zz-shared` |

## Not shown

- Nothing collapsed by the overflow rules.
