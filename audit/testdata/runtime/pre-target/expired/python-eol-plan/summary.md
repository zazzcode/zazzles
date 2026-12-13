# Dependency audit summary

`python-eol-plan` · generated `2034-01-01T00:00:00Z`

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
- Project `.` (python): tool `osv-scanner`; copies not computed (unsupported: ecosystem). Runtime: `python` `3.9.18` (eol).
- Advisory sources: `OSV` `not_applicable`.
- Usage scan: not assessed.
- Vendored contents: not inspected (`--inspect-artifacts` off).
- Limits: `. (python): TOML lockfiles report all packages as production; development dependencies were not told apart`; `external audit evidence provenance is supplied by the caller; target revision is checkout metadata`; `. (python): historical audit tool version is unknown`.
- Other units, not used below: 3 affected package versions; 3 advisories; 3 advisory ID sets; 3 occurrences.

Order: canonical (runtime-prerequisite, remove-unused, refresh-in-range, bump, major, parent-led, override, replace, none). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row.

## Left open

Nothing is left open.

## Coverage

- `.` (python): candidate coverage partial (candidate evidence incomplete, inconclusive search, runtime unbound).

## Run evidence

- Affected copies by scope: all null `copies_not_computed` (0/1 projects) · prod null `copies_not_computed` (0/1 projects) · dev null `copies_not_computed` (0/1 projects) · unknown null `copies_not_computed` (0/1 projects).
- Excluded member locks: none.
- Sources not final: none.
- Open disagreements: 0.
- Inconsistent lock edges: 0.
- Evidence complete: no, 3 limits.
- Full evidence: `report.html` (Run evidence) and `audit query evidence --bundle <this folder>`.

## Runtime lifecycle

- Runtime status: `python` `eol` (3 `eol` of 3 rows).
- Lifecycle assessed `2034-01-01T00:00:00Z`, `fresh`, on schedule `runtime-schedules-harness` `sha256:c63ea0ad`, 2590 days old, stale (over 90 days); recommendations assessed `2034-01-01T00:00:00Z` on schedule `runtime-schedules-harness` `sha256:c63ea0ad`.
- Not available: package freshness not requested.
- Full lifecycle: `report.html` (Runtime lifecycle) and `audit query runtime --bundle <this folder>`.

Rows needing attention (`eol`, `ending` or `unknown`): 3 of 3 rows.

- `.` `python` `project`: `eol` (`no_line_with_twelve_months`); end `3.9: 2025-10-31`; no suggested line; source `pyproject.toml:4 project.requires-python (requires_python, direct)`; evaluated `python 3.9.18 (current 3.9.18, exact)`; no blockers; missing `deployment_unobserved`.
- `.` `python` `local`: `eol` (`no_line_with_twelve_months`); end `3.9: 2025-10-31`; no suggested line; source `.python-version:1 (python_version_file, direct)`; evaluated `python 3.9.18 (current 3.9.18, exact)`; no blockers.
- `.` `python` `lock`: `eol` (`no_line_with_twelve_months`); end `3.9: 2025-10-31`; no suggested line; source `uv.lock:3 requires-python (lock_requires_python, direct)`; evaluated `python 3.9.18 (current 3.9.18, exact)`; no blockers.

Detail: `digest.md` (commands and notes), `report.html` (evidence) and `audit query <subcommand> --bundle <this folder>`. Omitted to fit 60,000 bytes: none.
