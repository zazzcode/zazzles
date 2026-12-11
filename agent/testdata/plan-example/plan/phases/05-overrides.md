# Phase 05: Overrides

## Goal

`tough-cookie` and `word-wrap`, both reached only through dev tools, are pinned past their parents' ranges.

## Depends on

Phase 00.

## Audit rows and copies

| Row or group | Copies | Class | Cleared here or open |
| --- | ---: | --- | --- |
| `set:.:override` (#6) | 2 | `override` | cleared |
| `dep:package.json:jsdom` (#7) | 0 | `override` | cleared by #6 |

## Code weaknesses in touched code

none

## Steps

### Step 1: Check the preconditions

Working directory: `.`

```text
mkdir -p .zazzles/runs/2026-12-09-1/evidence/run/phase-05
date -u +%Y-%m-%dT%H:%M:%SZ > .zazzles/runs/2026-12-09-1/evidence/run/phase-05/start.txt
export ZAZZLES_AUDIT=/opt/zazzles/bin/audit
test -x "$ZAZZLES_AUDIT"
git rev-parse --abbrev-ref HEAD
git status --short
git log -1 --format=%h
test "$(git rev-parse HEAD)" = "$(git rev-parse zazzles/2026-12-09-1/04^{commit})" || exit 1
ATTEMPT=$(sh .zazzles/runs/2026-12-09-1/evidence/harness/attempt.sh begin 05 serial) || exit 1
PARENT_AUDIT=$(sh .zazzles/runs/2026-12-09-1/evidence/harness/attempt.sh parent 04 serial) || exit 1
sh .zazzles/runs/2026-12-09-1/evidence/harness/bind-objective.sh "$PARENT_AUDIT" .zazzles/runs/2026-12-09-1/plan/phases/05-objective.json .zazzles/runs/2026-12-09-1/evidence/run/phase-05/attempt-"$ATTEMPT"/05-objective.json || exit 1
```

Expected result: `zazzles/2026-12-09-1`, no output, and `7d3e6c8`. The export and `test -x` print nothing, and the tools pass phase 00's tool check (the same commands and rule). Expected results assume phases 00 to 04 applied. This step changes nothing.
Deciding line: `zazzles/2026-12-09-1`, then no output and the commit; the tools are decided by phase 00's rule, not by a line here.
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-05.txt).

### Step 2: Write the overrides and refresh the lockfile

Working directory: `.`

```text
npm pkg set 'overrides[tough-cookie@4.0.0]=4.1.4'
npm pkg set 'overrides[word-wrap@1.2.3]=1.2.5'
npm install --package-lock-only
sha256sum package-lock.json | cut -c1-12
```

Expected result: the lockfile hash line prints `e2d94b18a7f0` (the dry run's; any other hash stops the phase before the checks), then `package.json` gains an `overrides` object with the two keys, and the lockfile holds
`tough-cookie` 4.1.4 and `word-wrap` 1.2.5.
Evidence: digest row 6, commands from `### Commands and notes`; [dry run](../../evidence/dry-run/dry-run-05.txt).

### Step 3: Commit the phase's files

Working directory: `.`

```text
git add package.json package-lock.json
git commit -m "Pin tough-cookie and word-wrap past their dev-tool parents"
git log -1 --format=%s
date -u +%Y-%m-%dT%H:%M:%SZ > .zazzles/runs/2026-12-09-1/evidence/run/phase-05/end.txt
```

The commit message is the text above plus the executing session's commit trailer, if its instructions require one, as a final paragraph.

Expected result: the last command prints `Pin tough-cookie and word-wrap past their dev-tool parents`.
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-05.txt).

## Verify

Dry run: passed, see [output](../../evidence/dry-run/dry-run-05.txt).

| Check | Command | Expected result |
| --- | --- | --- |
| Versions | `npm ls tough-cookie word-wrap` | 4.1.4 and 1.2.5 only |
| Install | `npm ci` | exit 0 |
| Unit tests | `npm test` | same as baseline: 148 passing |
| Key present | `test -n "$NVD_API_KEY" && echo set` | `set` |
| Audit run | `"$ZAZZLES_AUDIT" run --comparison-context .zazzles/ephemeral/2026-12-09-1/comparison-context.json --target . --scope all --package-freshness --remediation-facts --no-input --out .zazzles/ephemeral/2026-12-09-1/audit-05-attempt-"$ATTEMPT"` | exit 0 |
| Keyed audit | `grep -c '"keyed": *true' .zazzles/ephemeral/2026-12-09-1/audit-05-attempt-"$ATTEMPT"/raw/run.json` | `1` |
| Audit of this commit | `ZAZZLES_AUDIT=/opt/zazzles/bin/audit sh .zazzles/runs/2026-12-09-1/evidence/harness/compare.sh .zazzles/ephemeral/2026-12-09-1/audit-05-attempt-"$ATTEMPT" .zazzles/runs/2026-12-09-1/evidence/dry-run/copies-05.txt .zazzles/runs/2026-12-09-1/evidence/dry-run/digest-05.md .zazzles/runs/2026-12-09-1/evidence/run/phase-05/notes.txt` | three lines: `copies 1`, `copy set matches`, `recommendation drift: none`; the saved list is `copies-05.txt` |
| Effect objective | `"$ZAZZLES_AUDIT" compare --before "$PARENT_AUDIT" --after .zazzles/ephemeral/2026-12-09-1/audit-05-attempt-"$ATTEMPT" --objective .zazzles/runs/2026-12-09-1/evidence/run/phase-05/attempt-"$ATTEMPT"/05-objective.json --format summary > .zazzles/runs/2026-12-09-1/evidence/run/phase-05/attempt-"$ATTEMPT"/objective-summary.json` | exit 0, then check the saved summary |
| Decide objective | `sh .zazzles/runs/2026-12-09-1/evidence/harness/check-effect.sh .zazzles/runs/2026-12-09-1/evidence/run/phase-05/attempt-"$ATTEMPT"/objective-summary.json` | `met_in_compared_state`, zero regressions and zero inconclusive transitions |

Audit result after this phase: Worked synthetic comparison_id `x-0e089a982cae168e5237c16aa0d819c943fd26c304bf4edba93df91944f491b0`, complete and met; copies cleared 2, remaining 1, new 0. No record units. Save the execution's own IDs.


## If a step fails

Step 1 changes nothing: a mismatch means stop and report, never Undo. If a Verify check fails, stop and report. Never widen an override key to a package-wide key. The checkout has changed from the first changing step on; if Verify fails after the commit, run Undo, then stop and report.

Pull-request sequence (blocks cut, apply, verify, return, push, create). A failure in cut, apply or verify ends with the checkout back on the serial run branch at its tagged commit, the serial lockfile installed, and only this phase's own branch removed:

```text
git switch zazzles/2026-12-09-1
npm ci
test "$(git merge-base zazzles/2026-12-09-1-05-overrides main)" = "$(cat .zazzles/ephemeral/2026-12-09-1/cut-05.start)" && git branch -D zazzles/2026-12-09-1-05-overrides
git status --short
```

Expected result: `git status --short` prints nothing. The branch is deleted only when it is this phase's own (its name and the recorded start commit). A failure in return stops and reports. Once a branch is pushed or a draft is open, the executor never deletes the remote branch or closes the pull request: it stops and reports the branch and pull request. When the serial Verify passed, the serial commit stays: report "serial verified, pull request not opened", and continue with phases that do not stack on this one.

## Undo

Check that the changes are the phase's own before the destructive command:

```text
git status --short
git diff --name-only HEAD~1 HEAD
```

Expected result: no output, then exactly `package.json`, `package-lock.json`, one per line; otherwise stop and report. Then:

```text
if git rev-parse -q --verify refs/heads/zazzles/2026-12-09-1-05-overrides >/dev/null; then git branch -D zazzles/2026-12-09-1-05-overrides; fi
git reset --hard HEAD~1
if git rev-parse -q --verify refs/tags/zazzles/2026-12-09-1/05 >/dev/null; then git tag -d zazzles/2026-12-09-1/05; fi
git log -1 --format=%h
```

Expected result: the last command prints `7d3e6c8`, the previous phase's commit. When Undo runs before the tag exists, the tag command prints nothing (no tag to remove); when it runs before the pull request branch exists, the branch commands print nothing.

## Checkpoint

Before returning from the cut, repeat Verify with the actual cut-parent and branch audit,
a freshly bound objective and the branch-specific expectations; retain separate receipts.

Tag: `zazzles/2026-12-09-1/05`. Pull request branch `zazzles/2026-12-09-1-05-overrides`, base `main`; expectations: the alone-run, `evidence/dry-run/alone-05/`. After the serial commit, Verify and tag, cut the branch, apply the phase there, verify with those expectations, and return to the serial run branch:

```text
set -e
sh .zazzles/runs/2026-12-09-1/evidence/harness/attempt.sh record 05 serial "$ATTEMPT" || exit 1
git rev-parse main > .zazzles/ephemeral/2026-12-09-1/cut-05.start
git switch -c zazzles/2026-12-09-1-05-overrides main
test "$(git rev-parse HEAD)" = "$(git rev-parse --verify 4be1f20^{commit})" || exit 1
CUT_ATTEMPT=$(sh .zazzles/runs/2026-12-09-1/evidence/harness/attempt.sh begin 05 cut) || exit 1
test -n "$NVD_API_KEY" || exit 1
"$ZAZZLES_AUDIT" run --comparison-context .zazzles/ephemeral/2026-12-09-1/comparison-context.json --target . --scope all --package-freshness --remediation-facts --no-input --out .zazzles/ephemeral/2026-12-09-1/cut-05-attempt-"$CUT_ATTEMPT"-before || exit 1
grep -Eq '"keyed": *true' .zazzles/ephemeral/2026-12-09-1/cut-05-attempt-"$CUT_ATTEMPT"-before/raw/run.json || exit 1
sh .zazzles/runs/2026-12-09-1/evidence/harness/bind-objective.sh .zazzles/ephemeral/2026-12-09-1/cut-05-attempt-"$CUT_ATTEMPT"-before .zazzles/runs/2026-12-09-1/plan/phases/05-objective.json .zazzles/runs/2026-12-09-1/evidence/run/phase-05/cut-attempt-"$CUT_ATTEMPT"/05-objective.json || exit 1
npm pkg set 'overrides[tough-cookie@4.0.0]=4.1.4'
npm pkg set 'overrides[word-wrap@1.2.3]=1.2.5'
npm install --package-lock-only
git add package.json package-lock.json
git commit -m "Pin tough-cookie and word-wrap past their dev-tool parents"
git log -1 --format=%s
npm ci && npm run build && npm test || exit 1
test -n "$NVD_API_KEY" || exit 1
"$ZAZZLES_AUDIT" run --comparison-context .zazzles/ephemeral/2026-12-09-1/comparison-context.json --target . --scope all --package-freshness --remediation-facts --no-input --out .zazzles/ephemeral/2026-12-09-1/cut-05-attempt-"$CUT_ATTEMPT"-after || exit 1
grep -Eq '"keyed": *true' .zazzles/ephemeral/2026-12-09-1/cut-05-attempt-"$CUT_ATTEMPT"-after/raw/run.json || exit 1
"$ZAZZLES_AUDIT" compare --before .zazzles/ephemeral/2026-12-09-1/cut-05-attempt-"$CUT_ATTEMPT"-before --after .zazzles/ephemeral/2026-12-09-1/cut-05-attempt-"$CUT_ATTEMPT"-after --objective .zazzles/runs/2026-12-09-1/evidence/run/phase-05/cut-attempt-"$CUT_ATTEMPT"/05-objective.json --format summary > .zazzles/runs/2026-12-09-1/evidence/run/phase-05/cut-attempt-"$CUT_ATTEMPT"/summary.json || exit 1
sh .zazzles/runs/2026-12-09-1/evidence/harness/check-effect.sh .zazzles/runs/2026-12-09-1/evidence/run/phase-05/cut-attempt-"$CUT_ATTEMPT"/summary.json || exit 1
sh .zazzles/runs/2026-12-09-1/evidence/harness/copies.sh .zazzles/ephemeral/2026-12-09-1/cut-05-attempt-"$CUT_ATTEMPT"-after > .zazzles/runs/2026-12-09-1/evidence/run/phase-05/cut-attempt-"$CUT_ATTEMPT"/copies.txt || exit 1
diff -u .zazzles/runs/2026-12-09-1/evidence/dry-run/alone-05/copies.txt .zazzles/runs/2026-12-09-1/evidence/run/phase-05/cut-attempt-"$CUT_ATTEMPT"/copies.txt || exit 1
sh .zazzles/runs/2026-12-09-1/evidence/harness/attempt.sh record 05 cut "$CUT_ATTEMPT" || exit 1
git switch zazzles/2026-12-09-1
npm ci
git status --short
```

Expected result: the commit subject `Pin tough-cookie and word-wrap past their dev-tool parents` on the pull request branch, whose Verify results are those saved in the expectations folder; after the return, `git status --short` prints nothing. The pull request branch gets no tag. The saved description states: the two overrides with the parents they
cover, the Verify results and 1 copy open.

Pull request body: render `.zazzles/runs/2026-12-09-1/checkpoints/05-overrides.pr.md` from the description (relative repository paths only, no link to plan documents), then check it (the body ends with `attribution line of the executing session, if required`, and the check runs after it is added):

```text
grep -n -E "$HOME|/tmp/|/opt/zazzles" .zazzles/runs/2026-12-09-1/checkpoints/05-overrides.pr.md
```

Expected result: no output; the operator path `/opt/zazzles` is the one recorded in `context.md`.

End state: the checkout is on `zazzles/2026-12-09-1` with a clean tree.

```text
git rev-parse --abbrev-ref HEAD
git status --short
```

Expected result: `zazzles/2026-12-09-1`, then no output.
