# Phase 02: Refresh set

## Goal

`qs`, `minimist` and `semver` move inside their declared ranges to the releases the digest names.

## Depends on

Phase 00.

## Audit rows and copies

| Row or group | Copies | Class | Cleared here or open |
| --- | ---: | --- | --- |
| `set:.:refresh` (#2) | 3 | `refresh-in-range` | cleared |
| `dep:package.json:express` (#3) | 0 | `refresh-in-range` | cleared by #2 |

## Steps

### Step 1: Check the preconditions

Working directory: `.`

```text
git rev-parse --abbrev-ref HEAD
git status --short
git log -1 --format=%h
```

Expected result: `zazzles/2026-12-09-1`, no output, and `3b7c0d5`. Expected results assume phases 00 and 01 applied. This step changes nothing.
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-02.txt).

### Step 2: Refresh the named packages

Working directory: `.`

```text
npm update qs minimist semver
```

Expected result: `package-lock.json` is the only changed file, and only `qs` 6.11.0 to 6.13.1,
`minimist` 1.2.5 to 1.2.8 and `semver` 7.3.5 to 7.6.3 change.
Evidence: digest row 2, command from `### Commands and notes`; [dry run](../../evidence/dry-run/dry-run-02.txt).

### Step 3: Commit the phase's files

Working directory: `.`

```text
git add package-lock.json
git commit -m "Refresh qs, minimist and semver inside their ranges"
git log -1 --format=%s
```

Expected result: the last command prints `Refresh qs, minimist and semver inside their ranges`.
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-02.txt).

## Verify

Dry run: passed, see [output](../../evidence/dry-run/dry-run-02.txt); the dry run also ran this phase's Undo and applied the phase a second time, which proves the retry path of this plan.

| Check | Command | Expected result |
| --- | --- | --- |
| Only the lockfile changed | `git diff --name-only HEAD~1 HEAD` | `package-lock.json` |
| Versions | `npm ls qs minimist semver` | 6.13.1, 1.2.8, 7.6.3 and no other version |
| Build | `npm run build` | exit 0 |
| Unit tests | `npm test` | same as baseline: 148 passing |
| Key present | `test -n "$NVD_API_KEY" && echo set` | `set` |
| Audit run | `audit run --target . --scope all --package-freshness --remediation-facts --no-input --out .zazzles/ephemeral/2026-12-09-1/audit-02-attempt-1` | exit 0 |
| Audit of this commit | `grep -v -e ' · generated ' -e '^- Scope ' -e '^- Limits' .zazzles/ephemeral/2026-12-09-1/audit-02-attempt-1/digest.md > .zazzles/ephemeral/2026-12-09-1/audit-02-attempt-1/compare.txt && diff .zazzles/ephemeral/2026-12-09-1/audit-02-attempt-1/compare.txt .zazzles/runs/2026-12-09-1/evidence/dry-run/digest-02.md` | no output |

Audit result after this phase: rows cleared #2, #3; copies open 7.

## If a step fails

Step 1 changes nothing: a mismatch means stop and report, never Undo. If a version differs from the expected one, stop and report the installed versions. Do not add
`--force` or an override. The checkout has changed from the first changing step on; if Verify fails after the commit, run Undo, then stop and report.

## Undo

Check that the changes are the phase's own before the destructive command:

```text
git status --short
git diff --name-only HEAD~1 HEAD
```

Expected result: no output, then exactly `package-lock.json`, one per line; otherwise stop and report. Then:

```text
git reset --hard HEAD~1
if git rev-parse -q --verify refs/tags/zazzles/2026-12-09-1/02 >/dev/null; then git tag -d zazzles/2026-12-09-1/02; fi
git log -1 --format=%h
```

Expected result: the last command prints `3b7c0d5`, the previous phase's commit.

## Checkpoint

Tag: `zazzles/2026-12-09-1/02`. Pull request branch `zazzles/2026-12-09-1-02-refresh-set`, base `main`; expectations: the alone-run, `evidence/dry-run/alone-02/`. The saved description states: the three version moves, the Verify
results and 7 copies open.
