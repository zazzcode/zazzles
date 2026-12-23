# Dependency Audit 26: reports say what is open

**Branch:** `audit-report-open-findings`, from `stage`; one draft pull request.
**Decided by the owner:** 2026-12-23. The report texts below are the owner's.

## Problem

Audit counts installed copies only for npm, pnpm and Yarn. For a Python or Composer project,
`digest.md` and `summary.md` printed a table of zeros and "Nothing is left open.", also with
hundreds of advisories. A clean project, a planned project and a project that was never audited
looked alike.

## What the reports say

`digest.md`, `summary.md` and `report.html` carry the same paragraphs, built once from the digest
(`audit/internal/digest/outcome.go`). They stand in the verdict and at the start of `Left open`;
`report.html` also shows them at the top of the page.

| Case | Text |
|---|---|
| Advisories, no counted copies | "306 advisories found in 50 package versions: 26 critical, 134 high, … This report has no step-by-step plan for Python. All 306 are still open. Audit's recommendations are in `remediation.json`." |
| The plan covers every counted copy | "The plan covers all 182 affected copies. Nothing has been changed yet. Run Audit again after the work to confirm." Only in `Left open` and at the top of the page: the verdict has the numbers. |
| The plan leaves copies | The table of `Left open`, as before. |
| Not audited | "Not audited: `<recorded reason>`. This is not a clean result." |
| Clean | "No known advisories found." |

Where a sentence would not be true, another one takes its place:

- **Several projects:** each paragraph names its projects, five at most and then a count. An advisory
  of two projects counts once. Clean projects beside others are counted in one sentence.
- **npm, pnpm or Yarn without counted copies:** the text adds why, such as `no companion`.
- **No recommendation recorded:** the text says so and names `findings.json`. When a recorded
  `remediation.json` is missing or was changed, the text says that instead.
- **Incomplete count of copies:** "… that Audit could count. The count is incomplete: …" with the reason.
- **Partly audited project:** "Not fully audited", beside the advisories that were found and apart
  from the projects that were not audited at all.
- **Repository not covered completely, or no project:** the text points to the recorded limits, such
  as a member with its own lockfile, and says "This is not a clean result."
- **Production or development scope, or projects left out with `--ecosystems`:** the clean text says so,
  also beside a project that is not clean. Every other text names the scope that was not requested.
- **Recommendations for some of the projects:** the text names those projects.
- **Advisories in pnpm's own packages, or an imported image report:** the clean text speaks of the projects' packages and gives the number
  of the other advisories or findings, or says that the image check is incomplete.
- **A limit of a clean project that leaves packages or advisories unchecked** (owner, 2026-12-23):
  "Not checked: …" follows, with the most important reason, its projects when several were requested,
  and the number of further reasons with a pointer to the limits (a link in `report.html`).
  `model.NotChecked` holds the closed list and its order. Other limits do not appear: skipped build and
  cache directories, unknown directness, tool versions, and the package manager's own lockfile
  document, whose advisories have their own sentence. A project with unaudited requirement lines or
  incomplete Composer evidence is not audited, so no clean text stands for it. An unknown scope appears
  only with `--scope dev`: Audit reports such packages as production, so that result leaves them out.
  The dependencies of Yarn git and URL packages appear only with `--scope prod`: Audit does not follow
  them, so one that otherwise only development packages need counts as development and is left out.
- **A member selection:** it has its own sentence, with the number of open copies outside it.
- **`report.html` with package recommendations:** the page does list proposed changes, so it says
  "This page lists Audit's assessment of each package, without a count of installed copies."
  instead of "This report has no step-by-step plan for …". It names the projects when it lists only some.

## Rules

- "No known advisories found." stands alone only when every requested project was audited and the
  search for projects was complete.
- No zero for something that was not counted. The sentences and the table of copy counts appear
  only when there is an affected copy. When a project was not
  audited and nothing was found, `report.html` shows "Unknown" or "unavailable" and the other
  units say "none counted".
- No zero for a scope that was not requested, in the sentences, the tables, the failure threshold
  of `summary.md` and `report.html`. One function words the counts per scope. The threshold also names
  the projects without counted copies. The workspace member table keeps both columns, because one
  member can need a production package for development; a sentence under it says so.
- `report.html` names the projects that its counts of affected, covered and remaining instances leave
  out. Its refactor and package figures can include them. When no copy was counted beside such a
  project, it shows no plan figures.
- Advisories count by primary ID, each at its strongest severity, as "Other units" counts them.
- `findings.json`, `remediation.json`, `dependencies.jsonl`, `raw/run.json`, their schemas and the
  output of `audit query` keep their form. `audit query summary` reads the counts from `digest.md` and
  accepts one without the table. An older `audit` that reads a new digest without a table reports
  an invalid file; it reads every other digest.

Not part of this change: the verdict line on the console, and the remediation skill (the owner
decided that a correct report needs no warning there).

## Acceptance

| ID | Check | Test |
|---|---|---|
| AC1 | Every case without counted copies has its text in the verdict and in `Left open`, and no zero | `TestOutcomesWithoutCopies` |
| AC6 | A clean text names a coverage limit, counts further ones, and is unchanged without one | `TestOutcomesWithoutCopies`, `TestReportsSayWhatWasFound`, `TestCleanNamesLimits`, `TestNotChecked` |
| AC2 | A covered plan, an incomplete count, a mixed repository and a plan that leaves copies | `TestOutcomesWithCopies` |
| AC3 | Many projects and long reasons stay short | `TestOutcomesNameFewProjects` |
| AC4 | `report.html` and `summary.md` say the same, and the page has no zero for an unaudited project | `TestReportsSayWhatWasFound`, `TestPageNamesProjectsWithAssessments`, `TestPlanFiguresLeaveOutUncountedProjects`, `TestPageShowsRequestedScopes`, `TestThresholdCountsWhatWasCounted` |
| AC5 | `audit query summary` reads a digest without the table | `TestOutcomesWithoutCopies` (reads every digest back) |
