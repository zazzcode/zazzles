# Phase 00: Baseline

## Goal

The run's branch exists with the plan and the framework install committed, the project installs with
its own policy, and the build and test results before any change are recorded.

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
git status --short
git rev-parse --short HEAD
export PATH="/opt/zazzles/bin:$PATH"
command -v audit
sha256sum /opt/zazzles/bin/audit | cut -c1-12
audit run -h 2>&1 | grep -c -e '-target' -e '-scope'
npm --version
node --version
test -n "$NVD_API_KEY" && echo set
```

Expected result, one per line: no output, `4be1f20`, `/opt/zazzles/bin/audit`, `d41f0c9a77e2`, `2`,
`12.2.0`, `v22.11.0` and `set`. Accepted: npm with the same major and minor (`12.2.*`), node exactly
`v22.11.0`, the audit binary exactly the recorded SHA-256; otherwise stop and report, never Undo. The
executor exports the `PATH` line above in every later session. This step changes nothing.
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-00.txt).

### Step 2: Create the branch and commit the plan

Working directory: `.`

```text
git switch -c zazzles/2026-12-09-1 4be1f20
git add .agents .claude .zazzles
git add -f .zazzles/runs/2026-12-09-1/plan.md .zazzles/runs/2026-12-09-1/plan
git commit -m "Add the framework install and the remediation plan"
```

Expected result: the branch has one commit; `git status --short` prints nothing.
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
```

Expected result: both exit 0; the test output reports 148 passing. The commands come from the
`build` and `test` scripts in `package.json` and from `.github/workflows/ci.yml`. The
`test:integration` script needs a MongoDB service that the project's `compose.yaml` provides; it is
not run in the dry run because no container runtime exists there, and the executor runs
`docker compose up -d --wait mongo` before `npm run test:integration` when one does.
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-00.txt).

## Verify

Dry run: passed, see [output](../../evidence/dry-run/dry-run-00.txt); `test:integration` is not run there (no container runtime).

| Check | Command | Expected result |
| --- | --- | --- |
| Tools | `command -v audit` | `/opt/zazzles/bin/audit` |
| Clean tree | `git status --short` | no output |
| Install | `npm ci` | exit 0 |
| Build | `npm run build` | exit 0 |
| Unit tests | `npm test` | 148 passing, 0 failing |

Audit result after this phase: rows cleared none; copies open 12.

## If a step fails

Stop and report. A failing baseline check is recorded as failing and every later phase expects the
same failure; never repair it in this run.

## Undo

Check first that nothing but the plan's own changes is present: `git status --short` prints nothing, otherwise stop and report. Then:

```text
git switch main
git branch -D zazzles/2026-12-09-1
```

## Checkpoint

Pull request branch `zazzles/2026-12-09-1`, base `main`; expectations: serial. Commit message: Add the framework install and the remediation plan.
The pull request or saved checkpoint description states: the starting commit, the install policy, and
each baseline result.
