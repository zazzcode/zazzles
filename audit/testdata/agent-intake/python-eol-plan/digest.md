# Dependency audit digest

`zazzles.audit.digest/v1` · generated `2026-12-12T00:00:00Z` · audit `dev` · evaluator `13`
Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.
Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.
Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.

## Verdict

0 affected copies in computed projects (0 production, 0 development); `.` not computed (unsupported: ecosystem).
Planned: 0 cleared by 0 rows. Left: 0 in 0 lines. Code change likely: 0 rows.
Decision set: none.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 0 | 0 | 0 | 0 | 0 |
| dev | 0 | 0 | 0 | 0 | 0 |

## Run conditions

- Scope `all`.
- Project `.` (python): tool `osv-scanner`; copies not computed (unsupported: ecosystem). Runtime: `python` `3.9.18` (eol); target `3.15.x` (`newest_maintained`; fallback `3.12.x`).
- Advisory sources: `OSV` `not_applicable`.
- Usage scan: not assessed.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: `. (python): TOML lockfiles report all packages as production; development dependencies were not told apart`; `external audit evidence provenance is supplied by the caller; target revision is checkout metadata`; `. (python): historical audit tool version is unknown`.
- Other units, not used below: 3 affected package versions; 3 advisories; 3 advisory ID sets; 3 occurrences.

## Support ends within twelve months or is unknown

Information only: it changes no target. All dates: `projects[].support` in `findings.json`.

- `.` (python): Status on 2026-12-12, from dates read on or after 2026-11-29. No known end within twelve months.
  - The end of the installed, a proposed or the newest version is unknown, which does not mean supported: `zz-easy`, `zz-tool`, `zz-web`.

## Left open

Nothing is left open.

## Not shown

- Nothing collapsed by the overflow rules.
