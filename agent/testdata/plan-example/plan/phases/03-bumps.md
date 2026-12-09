# Phase 03: Bumps

## Goal

`axios` moves inside its installed line to the release that clears its two copies.

## Depends on

Phase 02.

## Audit rows and copies

| Row or group | Copies | Class | Cleared here or open |
| --- | ---: | --- | --- |
| `dep:package.json:axios` (#4) | 2 | `bump` | cleared |

## Steps

### Step 1: Check the preconditions

Working directory: `.`

```text
git rev-parse --abbrev-ref HEAD
git status --short
git log -1 --format=%h
```

Expected result: `zazzles/2026-12-09-1`, no output, and `c4d8e16`. Expected results assume phases 00 to 02 applied. This step changes nothing.
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-03.txt).

### Step 2: Move axios

Working directory: `.`

```text
npm install axios@1.7.9
```

Expected result: `package.json` declares `"axios": "^1.7.9"`, and the lockfile holds `axios` 1.7.9.
`git diff --name-only` lists `package-lock.json` and `package.json`.
Evidence: digest row 4 (code change unlikely: within the installed line); [dry run](../../evidence/dry-run/dry-run-03.txt).

### Step 3: Commit the phase's files

Working directory: `.`

```text
git add package.json package-lock.json
git commit -m "Move axios to 1.7.9"
git log -1 --format=%s
```

Expected result: the last command prints `Move axios to 1.7.9`.
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-03.txt).

## Verify

Dry run: passed, see [output](../../evidence/dry-run/dry-run-03.txt).

| Check | Command | Expected result |
| --- | --- | --- |
| Version | `npm ls axios` | one entry, 1.7.9 |
| Build | `npm run build` | exit 0 |
| Unit tests | `npm test` | same as baseline: 148 passing |
| Key present | `test -n "$NVD_API_KEY" && echo set` | `set` |
| Audit run | `audit run --target . --scope all --package-freshness --remediation-facts --no-input --out .zazzles/ephemeral/2026-12-09-1/audit-03-attempt-1` | exit 0 |
| Audit of this commit | `grep -v -e ' · generated ' -e '^- Scope ' -e '^- Limits' .zazzles/ephemeral/2026-12-09-1/audit-03-attempt-1/digest.md > .zazzles/ephemeral/2026-12-09-1/audit-03-attempt-1/compare.txt && diff .zazzles/ephemeral/2026-12-09-1/audit-03-attempt-1/compare.txt .zazzles/runs/2026-12-09-1/evidence/dry-run/digest-03.md` | no output |

Audit result after this phase: rows cleared #4; copies open 5.

## If a step fails

Step 1 changes nothing: a mismatch means stop and report, never Undo. If a check fails, stop and report; the row is within the installed line, so a failing test is a
finding to report, not to repair here. The checkout has changed from the first changing step on; if Verify fails after the commit, run Undo, then stop and report.

## Undo

Check that the changes are the phase's own before the destructive command:

```text
git status --short
git diff --name-only HEAD~1 HEAD
```

Expected result: no output, then exactly `package.json`, `package-lock.json`, one per line; otherwise stop and report. Then:

```text
git reset --hard HEAD~1
if git rev-parse -q --verify refs/tags/zazzles/2026-12-09-1/03 >/dev/null; then git tag -d zazzles/2026-12-09-1/03; fi
git log -1 --format=%h
```

Expected result: the last command prints `c4d8e16`, the previous phase's commit.

## Checkpoint

Tag: `zazzles/2026-12-09-1/03`. Pull request branch `zazzles/2026-12-09-1-03-bumps`, base `zazzles/2026-12-09-1-02-refresh-set`; expectations: serial (cut on the branch of phase 02). The saved description states: the version move, the Verify results and 5
copies open.
