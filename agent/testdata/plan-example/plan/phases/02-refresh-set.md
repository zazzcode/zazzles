# Phase 02: Refresh set

## Goal

`qs`, `minimist` and `semver` move inside their declared ranges to the releases the digest names.

## Depends on

Phase 01.

## Audit rows and copies

| Row or group | Copies | Class | Cleared here or open |
| --- | ---: | --- | --- |
| `set:.:refresh` (#2) | 3 | `refresh-in-range` | cleared |
| `dep:package.json:express` (#3) | 0 | `refresh-in-range` | cleared by #2 |

## Steps

### Step 1: Refresh the named packages

Working directory: `.`

```text
npm update qs minimist semver
```

Expected result: `package-lock.json` is the only changed file, and only `qs` 6.11.0 to 6.13.1,
`minimist` 1.2.5 to 1.2.8 and `semver` 7.3.5 to 7.6.3 change.
Evidence: digest row 2, command from `### Commands and notes`; [dry run](../../evidence/dry-run/dry-run-02.txt).

## Verify

Dry run: passed, see [output](../../evidence/dry-run/dry-run-02.txt); the dry run also ran this phase's Undo and applied the phase a second time, which proves the retry path of this plan.

| Check | Command | Expected result |
| --- | --- | --- |
| Only the lockfile changed | `git diff --name-only` | `package-lock.json` |
| Versions | `npm ls qs minimist semver` | 6.13.1, 1.2.8, 7.6.3 and no other version |
| Build | `npm run build` | exit 0 |
| Unit tests | `npm test` | same as baseline: 148 passing |

Audit result after this phase: rows cleared #2, #3; copies open 7.

## If a step fails

If a version differs from the expected one, stop and report the installed versions. Do not add
`--force` or an override.

## Undo

Run after the phase commit; before it, `git checkout -- .` does the same. Either leaves the previous phase commit in place.

```text
git reset --hard HEAD~1
```

## Checkpoint

Branch: `zazzles/2026-12-09-1`. Commit message: Refresh qs, minimist and semver inside their ranges.
The pull request or saved checkpoint description states: the three version moves, the Verify
results and 7 copies open.
