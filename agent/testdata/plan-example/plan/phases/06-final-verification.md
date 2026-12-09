# Phase 06: Final verification

## Goal

The audit of the result matches the plan's predictions, row by row.

## Depends on

Phase 05.

## Audit rows and copies

| Row or group | Copies | Class | Cleared here or open |
| --- | ---: | --- | --- |
| All rows | 12 | none | 11 cleared, 1 open |

## Steps

### Step 1: Audit the result

Working directory: `.`

```text
audit run --target . --scope all --package-freshness --remediation-facts --no-input --out .zazzles/ephemeral/2026-12-09-1/audit-final
audit query summary --bundle .zazzles/ephemeral/2026-12-09-1/audit-final
```

Expected result: the NVD key is read from the environment, and the result equals the saved dry-run digest; the summary shows `total` 1, `left` 1 and
the one open copy is `res:.:shared:glob`.
Evidence: the audit command in the plan's Run section.

### Step 2: Compare with the baseline

Working directory: `.`

```text
npm ci
npm run build
npm test
```

Expected result: the same results as phase 00: exit 0 and 148 passing.
Evidence: [dry run](../../evidence/dry-run-00.txt).

## Verify

Dry run: Not verified: the audit needs the network, which the dry run copy does not have.

| Check | Command | Expected result |
| --- | --- | --- |
| Open copies | `audit query summary --bundle .zazzles/ephemeral/2026-12-09-1/audit-final` | `total` 1 |
| Left-open line | `audit query residual --by owner --bundle .zazzles/ephemeral/2026-12-09-1/audit-final` | one line, `res:.:shared:glob` |

Audit result after this phase: rows cleared none; copies open 1.

## If a step fails

A difference from the prediction stops the phase. Report both numbers and the rows that differ;
never explain a difference away.

## Undo

Nothing to undo: this phase changes no tracked file.

## Checkpoint

Branch: `zazzles/2026-12-09-1`. Commit message: none (no tracked file changes); the checkpoint is a tag.
The pull request or saved checkpoint description states: the prediction against the audit result for
every phase, and the baseline comparison.
