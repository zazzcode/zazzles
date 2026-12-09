# <target> remediation plan

Run `<run-id>`. Write every cell; rules for each section are in `process/03-plan.md`.

## Summary

### Owner or committer input needed

| # | Question | Options | Recommended | Blocks |
| --- | --- | --- | --- | --- |
| <n> | <refactor size question> | <options with sizes> | <recommended option> | <phase numbers> |

### Counts

Affected copies: <n>. Cleared by this plan: <n>. Left open: <n>.

| Scope | Critical | High | Moderate | Low | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| prod | <n> | <n> | <n> | <n> | <n> |
| dev | <n> | <n> | <n> | <n> | <n> |

### Left open

| Group | Copies | Worst severity | Reason code | Route or re-check condition |
| --- | ---: | --- | --- | --- |
| <group id> | <n> | <severity> | <reason code> | <route or condition> |

### Phases

| # | Phase | What it does | Audit rows | Clears | Open after | Depends on | Delivery |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| 00 | [<name>](plan/phases/00-<slug>.md) | <one line> | <row numbers> | <n> | <n> | <phase numbers> | <parallel, stacked on nn, or none> |

### Pull requests

Base branch: <base>. Branch names: <rule>. Parallel: <phases, and the files they share>. Stacks, bottom to top: <phases or none>. Merge order: <phases and why>.

## Run

| Item | Value |
| --- | --- |
| Bundle | <path and sha256 of digest.md, findings.json, dependencies.jsonl> |
| Plan time | <date and time with offset> |
| Audited revision | <commit> |
| Starting commit and base branch | <commit and the branch it came from> |
| Audit binary | <path, version line and sha256 of the audit build> |
| Coverage and run conditions | <skipped sources, partial copies, usage scan, vendored contents, uncovered projects> |
| Audit command | <command, with the NVD key read from the environment> |
| Tool and runtime versions | <package manager, node, versions used> |
| Release-age policy | <effective minimum and source> |
| Installed framework revision | <revision> |
| Request mode and publication | <just do it or review the plan first; draft grant given or not, quoting the request> |
| Writes outside the checkout | <caches, images, temporary files, and what teardown leaves> |
| Dry-run audit | <path of the saved dry-run digest.md, or why the audit could not be run> |

## Decisions taken on a default

Decided by the Lead on <date> unless a row names the committer.

| Decision | Default taken | Reason |
| --- | --- | --- |
| <decision> | <default> | <reason> |

## Copy ledger

| Line | Kind | Copies | Disposition |
| --- | --- | ---: | --- |
| <digest row, set member or left-open group id> | <kind> | <n> | <phase number or left open> |

## Revisions

| Date | Change | Reason |
| --- | --- | --- |
| <date> | <change> | <reason> |
