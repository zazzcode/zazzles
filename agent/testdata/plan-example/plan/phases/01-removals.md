# Phase 01: Removals

## Goal

`left-pad`, which nothing in the repository references, is removed and its two affected copies are gone.

## Depends on

Phase 00.

## Audit rows and copies

| Row or group | Copies | Class | Cleared here or open |
| --- | ---: | --- | --- |
| `dep:package.json:left-pad` (#1) | 2 | `remove-unused` | cleared |

## Steps

### Step 1: Confirm nothing references the package

Working directory: `.`

```text
grep -rn "left-pad" . --exclude-dir=node_modules --exclude-dir=.git --exclude-dir=.zazzles --exclude=package-lock.json
```

Expected result: one line, `package.json:14` (the declaration).
Evidence: digest row 1 (`Used` is `no`), and the planner's search in [evidence](../../evidence/search-left-pad.txt).

### Step 2: Remove the dependency

Working directory: `.`

```text
npm uninstall left-pad
```

Expected result: `package.json` loses the `left-pad` line and `package-lock.json` loses the package.
`git diff --stat` lists exactly those two files.
Evidence: digest row 1, command from `### Commands and notes`.

## Verify

Dry run: passed, see [output](../../evidence/dry-run/dry-run-01.txt).

| Check | Command | Expected result |
| --- | --- | --- |
| Install | `npm ci` | exit 0 |
| Build | `npm run build` | exit 0 |
| Unit tests | `npm test` | same as baseline: 148 passing |
| Not installed | `npm ls left-pad` | `(empty)`, exit 1 |

Audit result after this phase: rows cleared #1; copies open 10.

## If a step fails

If step 1 prints another line, stop and report it: the dependency is referenced and the row's
`fallback` route applies, which is a plan change. If step 2 fails, stop and report.

## Undo

Run after the phase commit; before it, `git checkout -- .` does the same. Either leaves the previous phase commit in place.

```text
git reset --hard HEAD~1
```

## Checkpoint

Branch: `zazzles/2026-12-09-1`. Commit message: Remove the unused left-pad dependency.
The pull request or saved checkpoint description states: the search result, the lockfile diff
stat, the Verify results and 10 copies open.
