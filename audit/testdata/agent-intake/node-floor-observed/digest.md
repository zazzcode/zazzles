# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-12-12T00:00:00Z` · audit `dev` · evaluator `16`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

2 affected copies in 1 project: 2 production, 0 development.
Planned: 2 cleared by 2 rows. Left: 0 in 0 lines. Code change likely: 1 row.
What to do, and in which order: `remediation-plan.html`. For a program: `audit query plan --bundle <this folder>`.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 0 | 2 | 0 | 0 | 2 |
| dev | 0 | 0 | 0 | 0 | 0 |

## Run conditions

- Scope `all`.
- Project `.` (npm): tool `npm 12.2.0`, lockfile `package-lock.json` `sha256:598ec0c9`. Candidate evaluation: on. Release age: declared none; effective 0 minutes (`zazzles-floor`). Runtime: `node` `18.0.0` (eol), from `package.json`; evaluated on `26.x`; target `26.x` (`enough_support`).
- Runtime support, `.` (npm): Node 18 has had no security fixes since 2025-04-30. The plan has the upgrade to 26.x.
- Node floor, `.` (npm): the project declares Node `18.0.0`, but locked production packages do not support it: `zz-modern 1.0.0` needs `>=26`.
- Advisory sources: `OSV` `not_applicable`.
- Publisher advisories: not checked (`--publisher-advisories` was not used).
- Usage scan: complete, 5 files, 7 categories.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: none.
- Other units, not used below: 2 affected package versions; 2 advisories; 2 advisory ID sets; 2 occurrences.

## Support ends within twelve months or is unknown

Information only: it changes no target. All dates: `projects[].support` in `findings.json`.

- `.` (npm): Status on 2026-12-12, from dates read on or after 2026-11-29.
  - The end of the installed, a proposed or the newest version is unknown, which does not mean supported: `zz-easy`, `zz-hard`.
  - 2 other direct dependencies: the end is unknown. That does not mean supported.

## Left open

The plan covers all 2 affected copies. Nothing has been changed yet. Run Audit again after the work to confirm. The packages' own publishers were not asked.

## Not shown

- Nothing collapsed by the overflow rules.
