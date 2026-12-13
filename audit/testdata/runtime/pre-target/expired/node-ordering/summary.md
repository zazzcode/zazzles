# Dependency audit summary

`node-ordering` · generated `2034-01-01T00:00:00Z`

## Verdict

1 affected copies in 1 project: 1 production, 0 development.
Planned: 0 cleared by 0 rows. Left: 1 in 1 line. Code change likely: 0 rows.
Decision set: rows 1. Open their records; every other row is complete here.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | 0 | 1 | 0 | 0 | 1 |
| dev | 0 | 0 | 0 | 0 | 0 |

## Run conditions

- Scope `all`.
- Project `.` (npm): tool `npm 12.2.0`, lockfile `package-lock.json` `sha256:c0097006`. Candidate evaluation: on. Release age: declared none; effective 0 minutes (`zazzles-floor`). Runtime: `node` `18.19.0` (eol).
- Advisory sources: `OSV` `not_applicable`.
- Usage scan: complete, 6 files, 7 categories.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: none.
- Other units, not used below: 1 affected package version; 1 advisory; 1 advisory ID set; 1 occurrence.

Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.

## Actions in order: `.` (npm, `package.json`)

| # | ID | Subject | Declared | Installed | Scope | Used | Affected C/H/M/L/U | Action | Target | Alone | Clears | Leaves | Open | Runtime | Flags |
| ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| 1 | `dep:package.json:zz-server` | `zz-server` | `1.0.0` | `1.0.0` | prod | config | 0/1/0/0/0 | replace | `-` | 0 | 0 | 1 | 1 | `-` |  |

## Left open

| ID | Left copies | Controllers | Copies | Worst band | Scope | Route |
| --- | --- | --- | ---: | --- | --- | --- |
| `dep:package.json:zz-server#runtime_incompatible` | `zz-server` `1.0.0` | `zz-server` | 1 | high | prod | none `zz-server` |

## Run evidence

- Affected copies by scope: all 1 (1/1 projects) · prod 1 (1/1 projects) · dev 0 (1/1 projects) · unknown 0 (1/1 projects).
- Excluded member locks: none.
- Sources not final: none.
- Open disagreements: 0.
- Inconsistent lock edges: 0.
- Evidence complete: yes, 2 limits.
- Full evidence: `report.html` (Run evidence) and `audit query evidence --bundle <this folder>`.

## Runtime lifecycle

- Runtime status: `node` `eol` (2 `eol` of 2 rows).
- Lifecycle assessed `2034-01-01T00:00:00Z`, `fresh`, on schedule `runtime-schedules-harness` `sha256:c63ea0ad`, 2590 days old, stale (over 90 days); recommendations assessed `2034-01-01T00:00:00Z` on schedule `runtime-schedules-harness` `sha256:c63ea0ad`.
- Not available: package freshness not requested.
- Full lifecycle: `report.html` (Runtime lifecycle) and `audit query runtime --bundle <this folder>`.

Rows needing attention (`eol`, `ending` or `unknown`): 2 of 2 rows.

- `.` `node` `project`: `eol` (`no_line_with_twelve_months`); end `18: 2025-04-30`; no suggested line; source `package.json:8 engines.node (engines, direct)`; evaluated `node 18.19.0 (current 18.19.0, exact)`; no blockers; missing `deployment_unobserved`.
- `.` `node` `local`: `eol` (`no_line_with_twelve_months`); end `18: 2025-04-30`; no suggested line; source `.nvmrc:1 (nvmrc, direct)`; evaluated `node 18.19.0 (current 18.19.0, exact)`; no blockers.

Detail: `digest.md` (commands and notes), `report.html` (evidence) and `audit query <subcommand> --bundle <this folder>`. Omitted to fit 60,000 bytes: none.
