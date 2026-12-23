# Dependency Audit 31: help, tools that are not used, and the last line

**Branch:** `audit-tool-lookup-help`, from `stage`; one draft pull request.
**Requested by:** the lead of the end-to-end runs, 2026-12-23, after a trial of the installed bundle.

## Problem

- `audit --help` answered "unknown audit command".
- A tool in a folder that a group can write to, which is Homebrew's default, was reported as not
  found, with the advice to install it with Homebrew.
- The message pointed to a file that an audited project does not have.
- The last line for Python and Composer said "0 affected copies" beside open advisories.

## Decisions

- **The check stays as it is.** `trustedTool` accepts what it accepted before. `skippedTool` only
  explains the first executable that it left out.
- **No local folder in saved output.** `reason` is saved in `findings.json`. The folder appears on
  standard error only.
- **Same start of the reason.** "… was not found on a trusted absolute PATH" stays, because run
  evidence recognizes the missing tool by it.
- **The last line** uses the reports' own sentences when no copies were counted. Beside counted
  projects it gives each other project its number of advisories.
- **Help** goes to standard output with exit 0. An unknown command stays exit 2.

## Acceptance

| ID | Check | Test |
|---|---|---|
| AC1 | `audit help`, `-h`, `--help` and `--help` after each command print help with exit 0 | `TestHelp` |
| AC2 | A tool left out by the check is refused as before and explained, without a local path in the reason; a missing tool keeps the install hint | `TestSkippedToolIsExplained`, `TestInstallHints` |
| AC3 | A blocked `php` or `node` is named when Composer or npm cannot start | `TestSkippedToolIsExplained` |
| AC4 | The guide's address works outside this repository | `TestInstallHints` |
| AC5 | The last line has no zero for copies that were not counted | `TestConsoleLineWithoutCopies`, `TestFinishPrintsVerdict` |
