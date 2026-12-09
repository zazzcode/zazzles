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

### Step 1: Check the preconditions

Working directory: `.`

```text
git rev-parse --abbrev-ref HEAD
git status --short
git log -1 --format=%h
```

Expected result: `zazzles/2026-12-09-1`, no output, and `9e1f4a2`. Expected results assume phases 00 applied. This step changes nothing.
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-01.txt).

### Step 2: Confirm nothing references the package

Working directory: `.`

```text
grep -rn "left-pad" . --exclude-dir=node_modules --exclude-dir=.git --exclude-dir=.zazzles --exclude=package-lock.json
```

Expected result: one line, `package.json:14` (the declaration).
Evidence: digest row 1 (`Used` is `no`), and the planner's search in [evidence](../../evidence/search-left-pad.txt).

### Step 3: Remove the dependency

Working directory: `.`

```text
npm uninstall left-pad
```

Expected result: `package.json` loses the `left-pad` line and `package-lock.json` loses the package.
`git diff --stat` lists exactly those two files.
Evidence: digest row 1, command from `### Commands and notes`.

### Step 4: Commit the phase's files

Working directory: `.`

```text
git add package.json package-lock.json
git commit -m "Remove the unused left-pad dependency"
git log -1 --format=%s
```

Expected result: the last command prints `Remove the unused left-pad dependency`.
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-01.txt).

## Verify

Dry run: passed, see [output](../../evidence/dry-run/dry-run-01.txt).

| Check | Command | Expected result |
| --- | --- | --- |
| Install | `npm ci` | exit 0 |
| Build | `npm run build` | exit 0 |
| Unit tests | `npm test` | same as baseline: 148 passing |
| Not installed | `npm ls left-pad` | `(empty)`, exit 1 |
| Key present | `test -n "$NVD_API_KEY" && echo set` | `set` |
| Audit run | `audit run --target . --scope all --package-freshness --remediation-facts --no-input --out .zazzles/ephemeral/2026-12-09-1/audit-01-attempt-1` | exit 0 |
| Audit of this commit | `grep -v -e ' · generated ' -e '^- Scope ' -e '^- Limits' .zazzles/ephemeral/2026-12-09-1/audit-01-attempt-1/digest.md > .zazzles/ephemeral/2026-12-09-1/audit-01-attempt-1/compare.txt && diff .zazzles/ephemeral/2026-12-09-1/audit-01-attempt-1/compare.txt .zazzles/runs/2026-12-09-1/evidence/dry-run/digest-01.md` | no output |

Audit result after this phase: rows cleared #1; copies open 10.

## If a step fails

Step 1 changes nothing: a mismatch means stop and report, never Undo. If step 2 prints another line, stop and report it: the dependency is referenced and the row's
`fallback` route applies, which is a plan change. If step 3 fails, stop and report. The checkout has changed from the first changing step on; if Verify fails after the commit, run Undo, then stop and report.

## Undo

Check that the changes are the phase's own before the destructive command:

```text
git status --short
git diff --name-only HEAD~1 HEAD
```

Expected result: no output, then exactly `package.json`, `package-lock.json`, one per line; otherwise stop and report. Then:

```text
git reset --hard HEAD~1
if git rev-parse -q --verify refs/tags/zazzles/2026-12-09-1/01 >/dev/null; then git tag -d zazzles/2026-12-09-1/01; fi
git log -1 --format=%h
```

Expected result: the last command prints `9e1f4a2`, the previous phase's commit.

## Checkpoint

Tag: `zazzles/2026-12-09-1/01`. Pull request branch `zazzles/2026-12-09-1-01-removals`, base `main`; expectations: the alone-run, `evidence/dry-run/alone-01/`. The saved description states: the search result, the lockfile diff
stat, the Verify results and 10 copies open.
