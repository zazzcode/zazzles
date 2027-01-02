# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-12-12T00:00:00Z` · audit `dev` · evaluator `15`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

1 affected copy in 1 project: 1 production, 0 development.
Planned: 1 cleared by 1 row. Left: 0 in 0 lines. Code change likely: 1 row.
What to do, and in which order: `remediation-plan.html`. For a program: `audit query plan --bundle <this folder>`.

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

## Left open

The plan covers the 1 affected copy. Nothing has been changed yet. Run Audit again after the work to confirm. The packages' own publishers were not asked.

## Not shown

- Nothing collapsed by the overflow rules.
