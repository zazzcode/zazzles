# Dependency Audit 33: Python pins that have to move

**Branch:** `audit-python-requires-moves`, from `stage`; one draft pull request.
**Requested by:** the lead of the end-to-end runs, 2026-12-23, from the gaps of those runs.
**Evaluator change:** none. Only information is added.

## Problem

Audit recommends Flask 3.1.3 for a file that also pins blinker 1.4. Flask 3.1.3 requires
blinker 1.9 or later, and Audit did not say so. The agent learned it from a failed install.

## Decisions

- **One more request for each recommended Python release.** The saved evidence mostly lacks its
  requirements: Audit reads them only for a release with a single file, and most have a wheel and an
  sdist. The project page states them for the newest release only. `targetRequirements` in
  `audit/cli/target_needs.go` is the one place that asks.
- **Limits:** only with `--remediation-facts`, only for packages proven public by the strict rule of the
  publisher check, at most 100 requests and two minutes in one run.
- **Kept apart.** The answers are saved as `target_requirements` beside the candidate releases, never in
  them, because the evaluator would otherwise use them. They are read after the evaluation.
- **Requirements files and `Pipfile.lock` only.** The tools of the other lockfiles resolve all versions
  together.
- **The project's Python decides conditions**, not the interpreter that ran the audit. It is the runtime
  baseline: the version file, or else the lockfile, and unknown when they differ. The reports name it. The platform is
  not known, except where a lockfile states it.
- **Unknown stays unknown.** PyPI's `null` can mean "requires nothing" or "not stated".
- **Constraints files count**, because pip obeys them.
- **Placement:** `projects[].requires_moves` in `findings.json`, and a section in `digest.md`,
  `summary.md` and `report.html`. Records in `dependencies.jsonl` stay as they are.

## Not included

- An installed package whose own requirements exclude the recommended release (issue #589).
- Required packages that the file does not list.

## Acceptance

| ID | Check | Test |
|---|---|---|
| AC1 | The Flask example names blinker with its range and pin in the data and all three reports, with one request for the release | `TestRequiresMoves` |
| AC2 | Conditions are decided on the project's Python; an unknown Python or platform is named; requested extras count, also through an extra that bundles others | `TestTargetNeeds`, `TestRequiresMoves` |
| AC3 | A failed, missing, empty or unreadable answer is unknown | `TestReadTargetRequirements`, `TestRequiresMoves` |
| AC4 | The number and time limits hold for the run; a release beyond them is unknown | `TestTargetRequirementLimits` |
| AC5 | No request without `--remediation-facts` or for a package not proven public, also when only another file names an index | `TestRequiresMoves`, `TestRequiresMovesOtherIndex` |
| AC6 | A replay gives the same list without a request, `audit compare` accepts the bundle, and `enrich` without the flag drops the list | `TestRequiresMoves` |
| AC7 | `remediation.json` is the same whatever the release requires | `TestRequiresMoves` |
| AC8 | Pins of includes and constraints files count; a line without an exact version is unknown, and a line that cannot be read for certain makes the list `partial` | `TestRequiresMovesFiles`, `TestRequiresMovesUncertain`, `TestTargetNeeds` |
| AC9 | `Pipfile.lock` is compared, the other lockfiles are not, a version file and a lockfile with different Python versions leave the Python unknown, and a bundle of an earlier build gets no list | `TestRequiresMovesPipfile`, `TestRequiresMovesPipfileUnread`, `TestRequiresMovesPythonConflict`, `TestRequiresMovesOlderBundle` |
| AC10 | Text of a bundle is never markup in the reports | `TestNeedsAreEscaped` |
