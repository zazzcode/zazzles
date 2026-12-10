# <target> remediation plan

Run `<run-id>`. Write every cell; rules for each section are in `process/03-plan.md`.

## Summary

### Owner or committer input needed

| # | Question | Options | Recommended | Blocks |
| --- | --- | --- | --- | --- |
| <n> | <refactor size or code weakness?> | <options with sizes> | <recommended> | <phase numbers> |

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

### Target line

| Package | Candidate | Target | Copies cleared | Overrides left | Deprecated left | Refactor size | Support end | Chosen |
| --- | --- | --- | ---: | ---: | ---: | --- | --- | --- |
| <package> | <candidate> | <version> | <n> | <n> | <n> | <size> | <date> | <yes or no> |

### Phases

| # | Phase | What it does | Audit rows | Clears | Open after | Depends on | Delivery |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| 00 | [<name>](plan/phases/00-<slug>.md) | <one line> | <row numbers> | <n> | <n> | <phase numbers> | <parallel, stacked on nn, or none> |

Review status: Self-check: <date>, <n> corrected.

- Round <n>: <verdict>, material <n>, minor <n>, plan SHA-256 <digest>.

### Pull requests

Base branch: <base>. Branch names: <rule>. Shared files: <pairs of parallel phases and the files they share>. Merge order: <phases and why>. `Clears` and `Open after` above hold for the serial run branch only.

| Phase | Delivery | Branch | Cut on | Reason | Expectations | Copies open | Files changed |
| --- | --- | --- | --- | --- | --- | ---: | --- |
| <nn> | <parallel, stacked on nn, or none> | <branch> | <base or parent branch> | <why> | <alone, stacked or serial folder> | <n> | <files> |

## Run

| Item | Value |
| --- | --- |
| Bundle | <path and sha256 of digest.md, findings.json, dependencies.jsonl> |
| Expected results hold for | <registry and advisory data as of the plan time> |
| Plan time | <date and time with offset> |
| Audited revision | <commit> |
| Starting commit and base branch | <commit and the branch it came from> |
| Audit binary | <path, version line and sha256 of the audit build> |
| Coverage and run conditions | <skipped sources, partial copies, usage scan, vendored contents, uncovered projects> |
| Audit command | <command, with the NVD key read from the environment> |
| Tool and runtime versions | <package manager, node, versions used> |
| Release-age policy | <effective minimum and source> |
| Upgrade posture | <living or frozen; config or default> |
| Installed framework revision | <revision; the SHA-256 of each rule file used when rules are read from elsewhere; a planner that finds a rule file changed since it started finishes on the revision it started with and says so> |
| Request mode and publication | <just do it or review the plan first; draft grant given or not, quoting the request> |
| Writes outside the checkout | <caches, images, temporary files, and what teardown leaves> |
| Dry-run audit | <path of the saved dry-run digest.md, or why the audit could not be run> |

## Decisions taken on a default

Decided by the Lead on <date> unless a row names the committer. An audit gap is a row whose Decision starts with `Audit gap:`.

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
