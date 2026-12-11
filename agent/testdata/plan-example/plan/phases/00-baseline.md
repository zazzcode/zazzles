# Phase 00: Baseline

## Goal

The run's branch exists at the starting commit, the project installs with its own policy, and the
build and test results before any change are recorded. No tracked file changes.

## Depends on

None.

## Audit rows and copies

| Row or group | Copies | Class | Cleared here or open |
| --- | ---: | --- | --- |
| All rows | 12 | none | open |

## Steps

### Step 1: Check the preconditions and the tools

Working directory: `.`

```text
mkdir -p .zazzles/runs/2026-12-09-1/evidence/run/phase-00
date -u +%Y-%m-%dT%H:%M:%SZ > .zazzles/runs/2026-12-09-1/evidence/run/phase-00/start.txt
git status --short
git rev-parse --short HEAD
git branch --list 'zazzles/2026-12-09-1*'
git tag --list 'zazzles/2026-12-09-1/*'
cmp .zazzles/runs/2026-12-09-1/evidence/comparison-context.json .zazzles/ephemeral/2026-12-09-1/comparison-context.json
export ZAZZLES_AUDIT=/opt/zazzles/bin/audit
test -x "$ZAZZLES_AUDIT"
sha256sum "$ZAZZLES_AUDIT" | cut -c1-12
"$ZAZZLES_AUDIT" run -h 2>&1 | grep -c -e '-target' -e '-scope'
sha256sum .zazzles/runs/2026-12-09-1/evidence/harness/copies.sh .zazzles/runs/2026-12-09-1/evidence/harness/compare.sh .zazzles/runs/2026-12-09-1/evidence/harness/bind-objective.sh .zazzles/runs/2026-12-09-1/evidence/harness/check-effect.sh .zazzles/runs/2026-12-09-1/evidence/harness/attempt.sh | cut -c1-12
npm --version
node --version
test -n "$NVD_API_KEY" && echo set
```

Expected result, one per line: no output, `4be1f20`, no output from the branch and tag lists (the run's names are free; no remote is used), nothing from the export and `test -x`, `d41f0c9a77e2`,
`2`, `6ae644b04db3`, `950fc3647ff0`, `0e01ce808153` and `e014ff8010bb`, `62dd8029c724` (the harness scripts), `12.2.0`, `v22.11.0` and `set`. Accepted: npm with the same major and minor (`12.2.*`), node exactly
`v22.11.0`, the audit binary exactly the recorded SHA-256; otherwise stop and report, never Undo. The
executor exports the `ZAZZLES_AUDIT` line above in every later session; its value is recorded in `context.md` and `## Run`. This step changes nothing.
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-00.txt).

### Step 2: Create the branch

Working directory: `.`

```text
git switch -c zazzles/2026-12-09-1 4be1f20
git rev-parse --short HEAD
git status --short
```

Expected result: `4be1f20`, then no output.
Evidence: starting commit and base branch in the plan's Run section.

### Step 3: Install with the project's own policy

Working directory: `.`

```text
npm ci
```

Expected result: exit 0 with the lockfile unchanged (`git status --short` prints nothing).
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-00.txt).

### Step 4: Record the build and test results

Working directory: `.`

```text
npm run build > .zazzles/ephemeral/2026-12-09-1/baseline-build.txt 2>&1
npm test > .zazzles/ephemeral/2026-12-09-1/baseline-test.txt 2>&1
date -u +%Y-%m-%dT%H:%M:%SZ > .zazzles/runs/2026-12-09-1/evidence/run/phase-00/end.txt
```

Expected result: both exit 0; the test output reports 148 passing. The commands come from the
`build` and `test` scripts in `package.json` and from `.github/workflows/ci.yml`. The
`test:integration` script needs a MongoDB service that the project's `compose.yaml` provides; it is
not run in the dry run because no container runtime exists there, and the executor runs
`docker compose up -d --wait mongo` before `npm run test:integration` when one does.
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-00.txt).

No commit: this phase changes no tracked file.

## Verify

Dry run: passed, see [output](../../evidence/dry-run/dry-run-00.txt); `test:integration` is not run there (no container runtime).

| Check | Command | Expected result |
| --- | --- | --- |
| Tools | `test -x "$ZAZZLES_AUDIT" && echo ok` | `ok` |
| Clean tree | `git status --short` | no output |
| Install | `npm ci` | exit 0 |
| Build | `npm run build` | exit 0 |
| Unit tests | `npm test` | 148 passing, 0 failing |

Baseline: 12 affected copies. No objective: starting observation, no change or clear.

## If a step fails

Stop and report. A failing baseline check is recorded as failing and every later phase expects the
same failure; never repair it in this run.

## Undo

Check first that `git status --short` prints nothing, otherwise stop and report. Then:

```text
git switch main
git branch -D zazzles/2026-12-09-1
```

## Checkpoint

Tag: `zazzles/2026-12-09-1/00` on the starting commit. No pull request (Delivery `none`): this phase changes no tracked file, and the framework install is committed before planning. The saved description states: the starting commit, the install policy, and
each baseline result.

End state: the checkout is on `zazzles/2026-12-09-1` with a clean tree.

```text
git rev-parse --abbrev-ref HEAD
git status --short
```

Expected result: `zazzles/2026-12-09-1`, then no output.
