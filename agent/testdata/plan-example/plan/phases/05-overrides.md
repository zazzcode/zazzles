# Phase 05: Overrides

## Goal

`tough-cookie` and `word-wrap`, both reached only through dev tools, are pinned past their parents' ranges.

## Depends on

Phase 04.

## Audit rows and copies

| Row or group | Copies | Class | Cleared here or open |
| --- | ---: | --- | --- |
| `set:.:override` (#6) | 2 | `override` | cleared |
| `dep:package.json:jsdom` (#7) | 0 | `override` | cleared by #6 |

## Steps

### Step 1: Write the overrides and refresh the lockfile

Working directory: `.`

```text
npm pkg set 'overrides[tough-cookie@4.0.0]=4.1.4'
npm pkg set 'overrides[word-wrap@1.2.3]=1.2.5'
npm install --package-lock-only
```

Expected result: `package.json` gains an `overrides` object with the two keys, and the lockfile holds
`tough-cookie` 4.1.4 and `word-wrap` 1.2.5.
Evidence: digest row 6, commands from `### Commands and notes`; [dry run](../../evidence/dry-run/dry-run-05.txt).

## Verify

Dry run: passed, see [output](../../evidence/dry-run/dry-run-05.txt).

| Check | Command | Expected result |
| --- | --- | --- |
| Versions | `npm ls tough-cookie word-wrap` | 4.1.4 and 1.2.5 only |
| Install | `npm ci` | exit 0 |
| Unit tests | `npm test` | same as baseline: 148 passing |

Audit result after this phase: rows cleared #6, #7; copies open 1.

## If a step fails

If a Verify check fails, stop and report. Never widen an override key to a package-wide key.

## Undo

Run after the phase commit; before it, `git checkout -- .` does the same. Either leaves the previous phase commit in place.

```text
git reset --hard HEAD~1
```

## Checkpoint

Branch: `zazzles/2026-12-09-1`. Commit message: Pin tough-cookie and word-wrap past their dev-tool parents.
The pull request or saved checkpoint description states: the two overrides with the parents they
cover, the Verify results and 1 copy open.
