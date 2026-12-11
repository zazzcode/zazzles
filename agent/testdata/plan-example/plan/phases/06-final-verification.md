# Phase 06: Final verification

## Goal

The audit of the result matches the plan's predictions: its affected copies are the left-open line.

## Depends on

Phases 01 to 05.

## Audit rows and copies

| Row or group | Copies | Class | Cleared here or open |
| --- | ---: | --- | --- |
| All rows | 12 | none | 11 cleared, 1 open |

## Code weaknesses in touched code

none

## Steps

### Step 1: Check the preconditions

Working directory: `.`

```text
mkdir -p .zazzles/runs/2026-12-09-1/evidence/run/phase-06
date -u +%Y-%m-%dT%H:%M:%SZ > .zazzles/runs/2026-12-09-1/evidence/run/phase-06/start.txt
export ZAZZLES_AUDIT=/opt/zazzles/bin/audit
test -x "$ZAZZLES_AUDIT"
git rev-parse --abbrev-ref HEAD
git status --short
git log -1 --format=%h
ATTEMPT=$(sh .zazzles/runs/2026-12-09-1/evidence/harness/attempt.sh begin 06 serial) || exit 1
```

Expected result: `zazzles/2026-12-09-1`, no output, and `e0a1b49`. The export and `test -x` print nothing, and the tools pass phase 00's tool check (the same commands and rule). Expected results assume phases 00 to 05 applied. This step changes nothing.
Deciding line: `zazzles/2026-12-09-1`, then no output and the commit; the tools are decided by phase 00's rule, not by a line here.
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-00.txt).

### Step 2: Audit the result

Working directory: `.`

```text
test -n "$NVD_API_KEY" && echo set
"$ZAZZLES_AUDIT" run --comparison-context .zazzles/ephemeral/2026-12-09-1/comparison-context.json --target . --scope all --package-freshness --remediation-facts --no-input --out .zazzles/ephemeral/2026-12-09-1/audit-final-"$ATTEMPT"
"$ZAZZLES_AUDIT" query summary --bundle .zazzles/ephemeral/2026-12-09-1/audit-final-"$ATTEMPT"
```

Expected result: `set`; the audit exits 0 with `NVD_API_KEY` read from the environment; the summary shows
`total` 1 and `left` 1.
Evidence: the audit command in the plan's Run section.

### Step 3: Compare the copy set with the dry run's

Working directory: `.`

```text
export ZAZZLES_AUDIT=/opt/zazzles/bin/audit
sh .zazzles/runs/2026-12-09-1/evidence/harness/compare.sh .zazzles/ephemeral/2026-12-09-1/audit-final-"$ATTEMPT" .zazzles/runs/2026-12-09-1/evidence/dry-run/copies-final.txt .zazzles/runs/2026-12-09-1/evidence/dry-run/digest.md .zazzles/runs/2026-12-09-1/evidence/run/phase-06/notes.txt
```

Expected result, three lines: `copies 1`, `copy set matches`, `recommendation drift: none`. A drift block is copied to the notes file by the script and never stops the phase; this check establishes reproduction. The package manager's own audit is cross-checked below.
Evidence: the saved copy list `copies-final.txt` beside the dry-run digest in the plan's Run section.

### Step 4: Compare with the baseline

Working directory: `.`

```text
npm ci
npm run build
npm test
date -u +%Y-%m-%dT%H:%M:%SZ > .zazzles/runs/2026-12-09-1/evidence/run/phase-06/end.txt
```

Expected result: the same results as phase 00: exit 0 and 148 passing.
Evidence: [dry run](../../evidence/dry-run/dry-run-00.txt).

No commit: this phase changes no tracked file.

## Verify

Dry run: Not verified: the audit needs the network, which the dry run copy does not have.

| Check | Command | Expected result |
| --- | --- | --- |
| Open copies | `"$ZAZZLES_AUDIT" query summary --bundle .zazzles/ephemeral/2026-12-09-1/audit-final-"$ATTEMPT"` | `total` 1 |
| Default branch untouched | `git rev-parse --short main` | `4be1f20` |
| Pull requests | `gh pr list --repo OWNER/REPO --state open --json number,isDraft,baseRefName,headRefName` | Not run: this example has no hosted repository; otherwise one open draft per phase with a pull request, with the base and head the Pull requests table names |
| Keyed audit | `grep -c '"keyed": *true' .zazzles/ephemeral/2026-12-09-1/audit-final-"$ATTEMPT"/raw/run.json` | `1` |
| Copy set | `sh .zazzles/runs/2026-12-09-1/evidence/harness/compare.sh .zazzles/ephemeral/2026-12-09-1/audit-final-"$ATTEMPT" .zazzles/runs/2026-12-09-1/evidence/dry-run/copies-final.txt .zazzles/runs/2026-12-09-1/evidence/dry-run/digest.md .zazzles/runs/2026-12-09-1/evidence/run/phase-06/notes.txt` | `copies 1`, `copy set matches`, `recommendation drift: none` |
| Left-open line | `"$ZAZZLES_AUDIT" query residual --by owner --bundle .zazzles/ephemeral/2026-12-09-1/audit-final-"$ATTEMPT"` | one line, `res:.:shared:glob` |
| Bind objective | `sh .zazzles/runs/2026-12-09-1/evidence/harness/bind-objective.sh .zazzles/ephemeral/2026-12-09-1/audit-start .zazzles/runs/2026-12-09-1/plan/phases/06-objective.json .zazzles/runs/2026-12-09-1/evidence/run/phase-06/attempt-"$ATTEMPT"/06-objective.json` | exit 0 on the verified parent |
| Effect objective | `"$ZAZZLES_AUDIT" compare --before .zazzles/ephemeral/2026-12-09-1/audit-start --after .zazzles/ephemeral/2026-12-09-1/audit-final-"$ATTEMPT" --objective .zazzles/runs/2026-12-09-1/evidence/run/phase-06/attempt-"$ATTEMPT"/06-objective.json --format summary > .zazzles/runs/2026-12-09-1/evidence/run/phase-06/attempt-"$ATTEMPT"/objective-summary.json` | exit 0, then check the saved summary |
| Decide objective | `sh .zazzles/runs/2026-12-09-1/evidence/harness/check-effect.sh .zazzles/runs/2026-12-09-1/evidence/run/phase-06/attempt-"$ATTEMPT"/objective-summary.json` | `met_in_compared_state`, zero regressions and zero inconclusive transitions |
| Bind threshold | `sh .zazzles/runs/2026-12-09-1/evidence/harness/bind-objective.sh .zazzles/ephemeral/2026-12-09-1/audit-start .zazzles/runs/2026-12-09-1/plan/phases/06-threshold.json .zazzles/runs/2026-12-09-1/evidence/run/phase-06/attempt-"$ATTEMPT"/06-threshold.json` | exit 0 on the verified parent |
| Effect threshold | `"$ZAZZLES_AUDIT" compare --before .zazzles/ephemeral/2026-12-09-1/audit-start --after .zazzles/ephemeral/2026-12-09-1/audit-final-"$ATTEMPT" --objective .zazzles/runs/2026-12-09-1/evidence/run/phase-06/attempt-"$ATTEMPT"/06-threshold.json --format summary > .zazzles/runs/2026-12-09-1/evidence/run/phase-06/attempt-"$ATTEMPT"/threshold-summary.json` | exit 0, then check the saved summary |
| Decide threshold | `sh .zazzles/runs/2026-12-09-1/evidence/harness/check-effect.sh .zazzles/runs/2026-12-09-1/evidence/run/phase-06/attempt-"$ATTEMPT"/threshold-summary.json` | `met_in_compared_state`, zero regressions and zero inconclusive transitions |
| Native all | `npm audit --json --include=dev > .zazzles/runs/2026-12-09-1/evidence/run/phase-06/attempt-"$ATTEMPT"/npm-all.json` | exit 1; valid report, one moderate glob advisory and no high/critical entry |
| Native production | `npm audit --json --omit=dev > .zazzles/runs/2026-12-09-1/evidence/run/phase-06/attempt-"$ATTEMPT"/npm-prod.json` | exit 0; valid report, zero vulnerabilities |

Read both native reports. A detector error, missing scope or unexpected advisory stops the phase.

Audit result after this phase: Worked synthetic comparison_id `x-20530194bf9bfefe14f17550ab34fddb9c88a95878d952f20ecd896dff3e558f`, complete and met; copies cleared 11, remaining 1, new 0. No record units. Threshold comparison_id `x-d7e9f94d0bea0c62baf2a85528eaca4e544e1492f5ebd89254ecacba20b0b95e` is met. The moderate glob copy remains with its ledger reason. Save the execution's own IDs.


## If a step fails

A difference from the prediction stops the phase. Report both numbers and the rows that differ;
never explain a difference away.

## Undo

This phase changes no tracked file. Check first that `git status --short` prints nothing, otherwise stop and report. Keep every attempt's output. Reapply allocates a fresh number, so the earlier audit and receipts remain available.

## Checkpoint

No pull request (Delivery `none`). Branch: `zazzles/2026-12-09-1`. Commit message: none (no tracked file changes); the checkpoint is a tag.
The pull request or saved checkpoint description states: the prediction against the audit result for
every phase, and the baseline comparison.

End state: the checkout is on `zazzles/2026-12-09-1` with a clean tree.

```text
git rev-parse --abbrev-ref HEAD
git status --short
```

Expected result: `zazzles/2026-12-09-1`, then no output.
