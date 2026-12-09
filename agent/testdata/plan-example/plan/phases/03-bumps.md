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

### Step 1: Move axios

Working directory: `.`

```text
npm install axios@1.7.9
```

Expected result: `package.json` declares `"axios": "^1.7.9"`, and the lockfile holds `axios` 1.7.9.
`git diff --name-only` lists `package-lock.json` and `package.json`.
Evidence: digest row 4 (code change unlikely: within the installed line); [dry run](../../evidence/dry-run/dry-run-03.txt).

## Verify

Dry run: passed, see [output](../../evidence/dry-run/dry-run-03.txt).

| Check | Command | Expected result |
| --- | --- | --- |
| Version | `npm ls axios` | one entry, 1.7.9 |
| Build | `npm run build` | exit 0 |
| Unit tests | `npm test` | same as baseline: 148 passing |

Audit result after this phase: rows cleared #4; copies open 5.

## If a step fails

If a check fails, stop and report; the row is within the installed line, so a failing test is a
finding to report, not to repair here.

## Undo

Run after the phase commit; before it, `git checkout -- .` does the same. Either leaves the previous phase commit in place.

```text
git reset --hard HEAD~1
```

## Checkpoint

Branch: `zazzles/2026-12-09-1`. Commit message: Move axios to 1.7.9.
The pull request or saved checkpoint description states: the version move, the Verify results and 5
copies open.
