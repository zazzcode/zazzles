# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-11-29T12:00:00Z` · audit `dev` · evaluator `15`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

3 affected copies in 1 project: 3 production, 0 development.
Planned: 3 cleared by 2 rows. Left: 0 in 0 lines. Code change likely: 0 rows.
What to do, and in which order: `remediation-plan.html`. For a program: `audit query plan --bundle <this folder>`.

Publishers' own advisories: not checked. An advisory that only a package's publisher lists would be missing here.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 0 | 3 | 0 | 0 | 3 |
| dev | 0 | 0 | 0 | 0 | 0 |

## Run conditions

- Scope `all`.
- Project `.` (npm): tool `npm 12.2.0`, lockfile `package-lock.json` `sha256:6dc58e8e`. Candidate evaluation: on. Copies: partial (unresolved_dependency). Release age: declared none; effective 0 minutes (`zazzles-floor`). Runtime: `node` not bound by the project; evaluated on `24.x`. Line with enough support: `24.x` (until 2028-04-30). Whether an upgrade is needed is not known, so none is planned.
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

## Left open

The plan covers all 3 affected copies that Audit could count. The count is incomplete: some copies could not be checked (`unresolved_dependency`). Nothing has been changed yet. Run Audit again after the work to confirm. The packages' own publishers were not asked.

## Not shown

- Nothing collapsed by the overflow rules.
