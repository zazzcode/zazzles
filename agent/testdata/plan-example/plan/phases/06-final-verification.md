# Phase 06: Final verification

## Goal

The audit of the result matches the plan's predictions, row by row.

## Depends on

Phases 01 to 05.

## Audit rows and copies

| Row or group | Copies | Class | Cleared here or open |
| --- | ---: | --- | --- |
| All rows | 12 | none | 11 cleared, 1 open |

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
```

Expected result: `zazzles/2026-12-09-1`, no output, and `e0a1b49`. The export and `test -x` print nothing, and the tools pass phase 00's tool check (the same commands and rule). Expected results assume phases 00 to 05 applied. This step changes nothing.
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-00.txt).

### Step 2: Audit the result

Working directory: `.`

```text
test -n "$NVD_API_KEY" && echo set
"$ZAZZLES_AUDIT" run --target . --scope all --package-freshness --remediation-facts --no-input --out .zazzles/ephemeral/2026-12-09-1/audit-final
"$ZAZZLES_AUDIT" query summary --bundle .zazzles/ephemeral/2026-12-09-1/audit-final
```

Expected result: `set`; the audit exits 0 with `NVD_API_KEY` read from the environment; the summary shows
`total` 1 and `left` 1.
Evidence: the audit command in the plan's Run section.

### Step 3: Compare with the dry-run digest

Working directory: `.`

```text
grep -v -e ' · generated ' -e '^- Scope ' -e '^- Limits' .zazzles/runs/2026-12-09-1/evidence/dry-run/digest.md > .zazzles/ephemeral/2026-12-09-1/predicted.txt
grep -v -e ' · generated ' -e '^- Scope ' -e '^- Limits' .zazzles/ephemeral/2026-12-09-1/audit-final/digest.md > .zazzles/ephemeral/2026-12-09-1/final.txt
diff .zazzles/ephemeral/2026-12-09-1/predicted.txt .zazzles/ephemeral/2026-12-09-1/final.txt
```

Expected result: `diff` prints nothing and exits 0. The ignored lines are run-specific: the header line with
`generated`, the `Scope` condition with the target revision and the `Limits` condition, which carries the skipped-directory count.
Evidence: the saved dry-run digest in the plan's Run section.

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
| Open copies | `"$ZAZZLES_AUDIT" query summary --bundle .zazzles/ephemeral/2026-12-09-1/audit-final` | `total` 1 |
| Default branch untouched | `git rev-parse --short main` | `4be1f20` |
| Pull requests | `gh pr list --repo OWNER/REPO --state open --json number,isDraft,baseRefName,headRefName` | Not run: this example has no hosted repository; otherwise one open draft per phase with a pull request, with the base and head the Pull requests table names |
| Keyed audit | `grep -c '"keyed": *true' .zazzles/ephemeral/2026-12-09-1/audit-final/raw/run.json` | `1` |
| Same as predicted | `diff .zazzles/ephemeral/2026-12-09-1/predicted.txt .zazzles/ephemeral/2026-12-09-1/final.txt` | no output |
| Left-open line | `"$ZAZZLES_AUDIT" query residual --by owner --bundle .zazzles/ephemeral/2026-12-09-1/audit-final` | one line, `res:.:shared:glob` |

Audit result after this phase: rows cleared none; copies open 1.

## If a step fails

A difference from the prediction stops the phase. Report both numbers and the rows that differ;
never explain a difference away.

## Undo

This phase changes no tracked file. Check first that `git status --short` prints nothing, otherwise stop and report. Move the output folder aside so the retry's audit starts fresh:

```text
mv .zazzles/ephemeral/2026-12-09-1/audit-final .zazzles/ephemeral/2026-12-09-1/audit-final-attempt-1
```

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
